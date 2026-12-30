package tupliplib

import (
	"io"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/vladimirvivien/automi"
)

// Tuplip contains the parameters for the Docker tag generation.
type Tuplip struct {
	// ExcludeMajor excludes the major versions from the considered version variants.
	ExcludeMajor bool `short:"m" help:"excludes the major versions from the considered version variants"`
	// ExcludeMinor excludes the minor versions from the considered version variants.
	ExcludeMinor bool `short:"i" help:"excludes the minor versions from the considered version variants"`
	// ExcludeBase excludes the base alias without version suffix from the considered version variants.
	ExcludeBase bool `short:"b" help:"excludes the base alias without version suffix from the considered version variants"`
	// Filter excludes all tags without the given set of tag components from the output set.
	Filter []string `short:"f" help:"excludes all tags without the given set of tag components from the output set"`
	// Simulate prevents the execution of any Docker requests.
	Simulate bool `hidden:""`
	// AddLatest adds an additional 'latest' tag to the result set.
	AddLatest bool `short:"l" help:"adds an additional 'latest' root tag to the result set"`
	// ExclusiveLatest makes the `latest` product version an exclusive tag if given.
	// Then, the output will only contain `latest` if the input contains `latest` as product version.
	ExclusiveLatest bool `short:"e" help:"make the 'latest' product version an exclusive tag if given"`
}

// TuplipSource is the intermediary-built Tuplip stream containing only the source parsing steps.
type TuplipSource struct {
	tuplip *Tuplip
	stream automi.Stream[string]
	// Repository is the image repository, e.g., `organization/repository` on Docker Hub.
	Repository string
}

// FromReader builds a tuplip source from a io.Reader as scanner.
// The separator is used to split the tag components from the same row. It defaults to an empty space.
func (t *Tuplip) FromReader(src io.Reader, sep string) *TuplipSource {
	logger.Info("queueing read from reader", "separator", sep)
	stm := automi.FromLines(src).
		FlatMap(t.splitBySeparator(sep)).
		Filter(nonEmpty)
	return &TuplipSource{tuplip: t, stream: stm}
}

// FromSlice builds a tuplip source from a slice.
func (t *Tuplip) FromSlice(src []string) *TuplipSource {
	logger.Info("queueing read from slice")
	stm := automi.FromSlice(src).Filter(nonEmpty)
	return &TuplipSource{tuplip: t, stream: stm}
}

// FromFile builds a tuplip source from a Dockerfile.
// If overrideVersion is non-empty, it overrides the VERSION ARG in the given Dockerfile.
func (t *Tuplip) FromFile(src string, overrideVersion string) (source *TuplipSource, err error) {
	if src == "" {
		src = Dockerfile
	}
	logger.Info("queueing read from Dockerfile", "file", src)
	absSrc, err := filepath.Abs(src)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(absSrc)
	if err != nil {
		return nil, err
	}
	unixLines := strings.ReplaceAll(string(content), "\r\n", "\n")
	lines := resolveArguments(strings.Split(unixLines, "\n"), strings.TrimSpace(overrideVersion))
	if overrideVersion != "" {
		lines = append(lines, WildcardInstruction+strings.TrimSpace(overrideVersion))
	}
	repository, err := findRepository(lines)
	if err != nil {
		return nil, err
	}
	stm := automi.FromSlice(lines).
		Filter(nonEmpty).
		Map(transformRootVersion(overrideVersion != "")).
		Filter(hasPrefix(DockerFromInstruction)).
		FlatMap(func(inst string) iter.Seq[string] { return slices.Values(toTagVector(inst)) })
	source = &TuplipSource{tuplip: t, stream: stm, Repository: repository}
	return source, nil
}

// Build defines a tuplip stream that builds a complete set of Docker tags. The returned stream has no configured sink.
// requireSemver enables semantic version checks. Short versions are not allowed then.
func (s *TuplipSource) Build(requireSemver bool) automi.Stream[string] {
	logger.Info("queueing build", "require semantic version", requireSemver)
	s.stream = s.stream.
		TryMap(s.tuplip.splitVersion(requireSemver)).
		Through(gather).
		TryFlatMap(s.tuplip.combinations).
		Filter(s.tuplip.withFilter).
		FlatMap(s.tuplip.join).
		Filter(nonEmpty).
		Map(s.prefix)
	return s.stream
}

// Straight defines a tuplip stream that maps the input tag components straightly as output tags.
func (s *TuplipSource) Straight() automi.Stream[string] {
	logger.Info("straight channel enabled")
	s.stream = s.stream.
		Map(withoutWildcard).
		Map(withoutColons).
		Filter(nonEmpty).
		Map(s.prefix)
	return s.stream
}

// Tag extends the given stream by a stage that tags the local source image with all incoming tags.
func (s *TuplipSource) Tag(sourceTag string) (automi.Stream[string], error) {
	logger.Info("queueing tagging", "source tag", sourceTag)
	docker, err := s.connectDocker()
	if err != nil {
		return automi.Stream[string]{}, err
	}
	s.stream = s.stream.Each(s.dockerTag(docker, sourceTag))
	return s.stream, nil
}

// TagIn extends the given stream by a stage that tags the source image in its registry with all incoming tags.
// It needs no Docker daemon. If the source has no repository, the tags are added to the repository of the source image.
func (s *TuplipSource) TagIn(sourceImage string) (automi.Stream[string], error) {
	logger.Info("queueing tagging in registry", "source tag", sourceImage)
	source, err := name.ParseReference(sourceImage)
	if err != nil {
		return automi.Stream[string]{}, err
	}
	if s.Repository == "" {
		if s.Repository, err = repositoryOf(sourceImage); err != nil {
			return automi.Stream[string]{}, err
		}
	}
	s.stream = s.stream.Each(s.registryTag(source))
	return s.stream, nil
}

// Push extends the given stream by a stage that pushes the local images of all incoming tags.
func (s *TuplipSource) Push() (automi.Stream[string], error) {
	logger.Info("queueing push")
	docker, err := s.connectDocker()
	if err != nil {
		return automi.Stream[string]{}, err
	}
	s.stream = s.stream.Each(s.dockerPush(docker))
	return s.stream, nil
}

// Find defines a tuplip stream that finds an appropriate matching Docker tag in the given Docker repository.
// The returned stream has no configured sink.
func (s *TuplipSource) Find() automi.Stream[string] {
	logger.Info("queueing find")
	s.stream = s.stream.
		TryMap(s.tuplip.splitVersion(false)).
		Through(gather).
		TryMap(s.findTag)
	return s.stream
}
