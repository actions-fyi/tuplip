package tupliplib

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"iter"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/blang/semver/v4"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

// maxVectors is the number of distinct tag components up to which their combinations can be counted.
const maxVectors = 62

// shortPreRelease matches the pre-release versions that have no hyphen, e.g., 1.27rc1 of Go or 3.15.0b2 of Python.
// They are no semantic versions.
var shortPreRelease = regexp.MustCompile(`^v?\d+(\.\d+)*(a|b|alpha|beta|rc)\d+$`)

// buildTag parses a semantic version with the given version digits. Optionally, prefix an alias tag.
func (t Tuplip) buildTag(withBase bool, alias string, versionDigits ...uint64) string {
	digits := make([]string, len(versionDigits))
	for i, digit := range versionDigits {
		digits[i] = strconv.FormatUint(digit, 10)
	}
	tag := strings.Join(digits, VersionDot)
	if withBase {
		tag = alias + tag
	}
	return tag
}

// buildVersionSet parses all possible shortened version representations from a semantic version object.
// A pre-release version is only represented by itself since the shortened ones belong to the stable releases.
func (t Tuplip) buildVersionSet(withBase bool, alias string, versionArity int, version semver.Version) tagSet {
	result := newTagSet()
	if len(version.Pre) > 0 {
		// The build metadata is left out since Docker tags can't contain a plus sign.
		version.Build = nil
		tag := version.String()
		if withBase {
			tag = alias + tag
			result.alias = alias
		}
		result.preRelease = true
		result.add(tag)
		return result
	}
	if withBase && !t.ExcludeBase {
		result.add(alias)
	}
	if !t.ExcludeMajor {
		result.add(t.buildTag(withBase, alias, version.Major))
	}
	if versionArity >= 2 && !t.ExcludeMinor {
		result.add(t.buildTag(withBase, alias, version.Major, version.Minor))
	}
	if versionArity >= 3 {
		result.add(t.buildTag(withBase, alias, version.Major, version.Minor, version.Patch))
	}
	return result
}

// splitVersion takes a parsed semantic version string, builds a semantic version object and generates all possible
// shortened version strings from it.
// requireSemver enables semantic version checks. Short versions are not allowed then.
// If semantic version checks are not enabled, the latest tag is passed through for product versions
// or replaced by the alias for dependencies.
func (t Tuplip) splitVersion(requireSemver bool) func(ctx context.Context, inputTag string) (tagSet, error) {
	parse := semver.ParseTolerant
	if requireSemver {
		parse = semver.Parse
	}
	return func(_ context.Context, inputTag string) (tagSet, error) {
		alias, versionText, versioned := strings.Cut(inputTag, VersionSeparator)
		if !versioned {
			return newTagSet(inputTag), nil
		}
		alias = strings.TrimSpace(alias)
		versionText = strings.TrimSpace(versionText)
		withBase := alias != WildcardDependency
		if !requireSemver && versionText == DockerLatestTag {
			if withBase {
				return newTagSet(alias), nil
			}
			return newTagSet(DockerLatestTag), nil
		}
		version, err := parse(versionText)
		if err != nil && !requireSemver && shortPreRelease.MatchString(versionText) {
			result := newTagSet()
			result.preRelease = true
			tag := strings.TrimPrefix(versionText, "v")
			if withBase {
				tag = alias + tag
				result.alias = alias
			}
			result.add(tag)
			return result, nil
		}
		if err != nil {
			return tagSet{}, fmt.Errorf("the tag component '%s' has an invalid version: %w", inputTag, err)
		}
		versionArity := strings.Count(versionText, VersionDot) + 1
		return t.buildVersionSet(withBase, alias, versionArity, version), nil
	}
}

// splitBySeparator generates a function separates the input string by the given character and trims superfluous spaces.
func (t Tuplip) splitBySeparator(sep string) func(input string) iter.Seq[string] {
	if sep == "" {
		sep = VectorSeparator
	}
	return func(input string) iter.Seq[string] {
		return func(yield func(string) bool) {
			for el := range strings.SplitSeq(input, sep) {
				if !yield(strings.TrimSpace(el)) {
					return
				}
			}
		}
	}
}

// combinations generates all combinations of the given tag components, i.e., their power set without the empty set.
// If *Tuplip.AddLatest is true, an additional 'latest' tag is included.
// If *Tuplip.ExclusiveLatest is true and the tag components contain a 'latest' root version, 'latest' is the only result.
// Pre-release components are part of every combination, so that no tag of a stable release is generated.
// It fails if there is nothing to combine.
func (t Tuplip) combinations(_ context.Context, vectors []tagSet) iter.Seq2[combination, error] {
	return func(yield func(combination, error) bool) {
		latest := newTagSet(DockerLatestTag)
		vectors = distinct(vectors)
		hasLatest := slices.ContainsFunc(vectors, latest.Equal)
		if t.ExclusiveLatest && hasLatest {
			logger.Info("exclusive latest tag was found")
			yield(combination{latest}, nil)
			return
		}
		addLatest := t.AddLatest && !hasLatest
		if len(vectors) == 0 && !addLatest {
			yield(nil, errors.New("no input tags could be detected"))
			return
		}
		if len(vectors) > maxVectors {
			yield(nil, fmt.Errorf("%d tag components are too many to combine", len(vectors)))
			return
		}
		var required uint64
		for i, vector := range vectors {
			if vector.preRelease {
				required |= 1 << i
			}
		}
		for selection := uint64(1); selection < 1<<len(vectors); selection++ {
			if selection&required != required {
				continue
			}
			if !yield(pick(vectors, selection), nil) {
				return
			}
		}
		if addLatest {
			yield(combination{latest}, nil)
		}
	}
}

// join joins all vectors of the combination to all possible representations by building a cartesian product of them.
// The subtags are separated by the given Docker separator. The subtags are ordered alphabetically
// to ensure that a product version (i.e., a tag without an alias) is mentioned before alias tags.
func (t Tuplip) join(vectors combination) iter.Seq[string] {
	var tags []string
	for _, vector := range slices.SortedFunc(slices.Values(vectors), tagSet.compare) {
		subTags := vector.sorted()
		if tags == nil {
			tags = subTags
			continue
		}
		product := make([]string, 0, len(tags)*len(subTags))
		for _, tag := range tags {
			for _, subTag := range subTags {
				product = append(product, tag+DockerTagSeparator+subTag)
			}
		}
		tags = product
	}
	return slices.Values(tags)
}

// withFilter excludes all tags without the given set of tag components from the output set.
func (t Tuplip) withFilter(vectors combination) bool {
	for _, filterVector := range t.Filter {
		if !slices.ContainsFunc(vectors, func(v tagSet) bool {
			return v.contains(filterVector) || v.preRelease && v.alias == filterVector
		}) {
			logger.Info("filtering tag since the required filter component is missing",
				"tag", fmt.Sprint(vectors), "filter component", filterVector)
			return false
		}
	}
	return true
}

// getTags fetches the tags for the given Docker repository.
func (s *TuplipSource) getTags(ctx context.Context) ([]string, error) {
	if s.Repository == "" {
		return nil, errors.New("a Docker repository is required")
	}
	logger.Info("fetching tags for remote repository", "repository", s.Repository)
	if s.tuplip.Simulate {
		return nil, nil
	}
	repository, err := name.NewRepository(s.Repository)
	if err != nil {
		return nil, err
	}
	tags, err := remote.List(repository, remote.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	if len(tags) == 0 {
		return nil, errors.New("no Docker tags could be found on the given remote")
	}
	return tags, nil
}

// findTag finds the most precise remote tag that matches the given tag components with as little overhead as possible.
func (s *TuplipSource) findTag(ctx context.Context, vectors []tagSet) (string, error) {
	tags, err := s.getTags(ctx)
	if err != nil {
		return "", err
	}
	return bestMatch(tags, vectors)
}

// prefix adds the target repository as prefix to the output tags.
func (s *TuplipSource) prefix(inputTag string) (targetTag string) {
	if s.Repository == "" {
		return inputTag
	}
	return s.Repository + VersionSeparator + inputTag
}

// dockerTag tags all inputTags given the sourceTag.
func (s *TuplipSource) dockerTag(sourceTag string) func(ctx context.Context, inputTag string) error {
	return func(ctx context.Context, inputTag string) error {
		if err := s.docker(ctx, "tag", sourceTag, inputTag); err != nil {
			return err
		}
		logger.Info("tagged", "tag", inputTag)
		return nil
	}
}

// dockerPush pushes all inputTags to their registry and logs if a tag was already there.
func (s *TuplipSource) dockerPush() func(ctx context.Context, targetTag string) error {
	var once sync.Once
	var remoteTags []string
	return func(ctx context.Context, targetTag string) error {
		once.Do(func() {
			// The remote tags only affect the log message, so a repository that doesn't exist yet is no error.
			remoteTags, _ = s.getTags(ctx)
		})
		if err := s.docker(ctx, "push", targetTag); err != nil {
			return err
		}
		inputTag := targetTag[strings.LastIndex(targetTag, VersionSeparator)+1:]
		if slices.Contains(remoteTags, inputTag) {
			logger.Info("repushed", "tag", targetTag)
		} else {
			logger.Info("pushed", "tag", targetTag)
		}
		return nil
	}
}

// requireDocker ensures that docker is available in the PATH.
func (s *TuplipSource) requireDocker() error {
	return s.docker(context.Background())
}

// docker executes the docker cli with the given arguments unless the execution is only simulated.
func (s *TuplipSource) docker(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, "docker", args...)
	command := strings.Join(cmd.Args, " ")
	logger.Info("execute", "args", command)
	if s.tuplip.Simulate {
		return nil
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w: %s", command, err, cmp.Or(strings.TrimSpace(string(output)), "no output"))
	}
	return nil
}
