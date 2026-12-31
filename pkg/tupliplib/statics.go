package tupliplib

import (
	"cmp"
	"errors"
	"fmt"
	"math/bits"
	"slices"
	"strings"
	"unicode"

	"github.com/blang/semver/v4"
)

// distinct drops empty sets and keeps each set at its first position.
// A pre-release must stay in every combination even if an earlier alias produces the same tag.
func distinct(sets []tagSet) []tagSet {
	result := make([]tagSet, 0, len(sets))
	for _, set := range sets {
		if set.empty() {
			continue
		}
		if i := slices.IndexFunc(result, set.Equal); i < 0 {
			result = append(result, set)
		} else if set.preRelease && !result[i].preRelease {
			result[i] = set
		}
	}
	return result
}

// pick selects those vectors whose bit is set in the selection.
func pick(vectors []tagSet, selection uint64) combination {
	result := make(combination, 0, bits.OnesCount64(selection))
	for i, vector := range vectors {
		if selection&(1<<i) != 0 {
			result = append(result, vector)
		}
	}
	return result
}

// nonEmpty marks if a string is not empty.
func nonEmpty(input string) bool {
	return input != ""
}

// hasPrefix marks if a line has the given prefix.
func hasPrefix(prefix string) func(input string) bool {
	return func(input string) bool {
		return strings.HasPrefix(input, prefix)
	}
}

// withoutFrom removes the FROM instruction prefix.
func withoutFrom(input string) string {
	return strings.TrimSpace(strings.TrimPrefix(input, DockerFromInstruction))
}

// withoutWildcard removes vector-like colon concatenation from tags.
func withoutColons(input string) string {
	return strings.Replace(input, ":", "", 1)
}

// withoutWildcard removes the wildcard prefixes.
func withoutWildcard(input string) string {
	return strings.TrimSpace(strings.TrimPrefix(input, WildcardDependency+VersionSeparator))
}

// splitFromInstruction splits up a FROM instruction to the repository, the tag, and the alias.
// Flags such as --platform and the digest of the image are left out.
func splitFromInstruction(inst string) (repo string, version string, alias string) {
	fields := strings.Fields(withoutFrom(inst))
	for len(fields) > 0 && strings.HasPrefix(fields[0], dockerFlagPrefix) {
		fields = fields[1:]
	}
	if len(fields) == 0 {
		return
	}
	// Dockerfile keywords are not case-sensitive.
	if len(fields) > 2 && strings.EqualFold(fields[1], strings.TrimSpace(DockerAs)) {
		alias = fields[2]
	}
	repo, _, _ = strings.Cut(fields[0], digestSeparator)
	// A colon in front of the last slash belongs to the port of the registry.
	name := strings.LastIndex(repo, RepositorySeparator) + 1
	if tag := strings.Index(repo[name:], VersionSeparator); tag >= 0 {
		repo, version = repo[:name+tag], repo[name+tag+1:]
	}
	return
}

// transformRootArgument matches the product version from the Dockerfile's VERSION ARG
// and transforms it to a FROM instruction.
// If remove is true, the instruction will be removed instead of transformed.
func transformRootVersion(remove bool) func(inst string) string {
	return func(inst string) string {
		version, ok := strings.CutPrefix(inst, VersionInstruction+ArgEquation)
		if !ok {
			return inst
		}
		version = strings.TrimSpace(version)
		if remove || version == "" {
			return ""
		}
		return WildcardInstruction + version
	}
}

// toTagVector converts the given FROM instruction to a tag component.
func toTagVector(inst string) (vector []string) {
	vector = make([]string, 0)
	var firstVector string
	repository, version, alias := splitFromInstruction(inst)
	if repository == "" || repository == DockerScratch && version == "" && alias == "" {
		return
	}
	if repository == WildcardDependency {
		// The suffix of a full root version is its pre-release, e.g., 1.0.0-rc.1, and not another tag component.
		if _, err := semver.ParseTolerant(version); err == nil {
			return append(vector, strings.Join([]string{repository, version}, VersionSeparator))
		}
	}
	if strings.HasPrefix(alias, IgnoredAliasPrefix) {
		return
	} else if repository == DockerScratch && alias != "" {
		firstVector = alias
	} else {
		// Neither the registry nor the organization is part of the alias.
		firstVector = repository[strings.LastIndex(repository, RepositorySeparator)+1:]
	}
	parts := strings.Split(version, DockerTagSeparator)
	if repository != WildcardDependency && startsWithName(parts[0]) {
		// The image has no version of its own, e.g., golang:alpine.
		vector = append(vector, firstVector)
	} else {
		if parts[0] != "" {
			firstVector = strings.Join([]string{firstVector, parts[0]}, VersionSeparator)
		}
		vector = append(vector, firstVector)
		parts = parts[1:]
	}
	for _, p := range parts {
		// A part without a name, e.g., the date in bookworm-20240605, stays as it is.
		if versionIndex := strings.IndexAny(p, VersionChars); versionIndex > 0 {
			p = p[:versionIndex] + VersionSeparator + p[versionIndex:]
		}
		vector = append(vector, p)
	}
	return
}

// startsWithName marks if the first part of a Docker tag is the name of another tag component, e.g., alpine3.8.
// Versions such as v1.0, the latest tag, and variables such as $VERSION are no names.
func startsWithName(part string) bool {
	if part == "" || part == DockerLatestTag || !unicode.IsLetter(rune(part[0])) {
		return false
	}
	_, err := semver.ParseTolerant(part)
	return err != nil && !shortPreRelease.MatchString(part)
}

// findRepository checks if the given Dockerfile lines are from a valid Dockerfile and returns the REPOSITORY ARG
// if given.
func findRepository(lines []string) (repository string, err error) {
	var hasVectors bool
	for _, l := range lines {
		if hasPrefix(VersionInstruction + ArgEquation)(l) {
			hasVectors = true
		}
		if value, ok := strings.CutPrefix(l, RepositoryInstruction+ArgEquation); ok {
			repository = strings.TrimSpace(value)
		}
		if hasPrefix(DockerFromInstruction)(l) {
			hasVectors = true
		}
	}
	if !hasVectors {
		err = errors.New("the given Dockerfile does not contain any FROM instructions or VERSION ARG")
		return
	}
	return
}

// match describes how well a remote tag matches the given tag components.
type match struct {
	tag string
	// vectors is the number of given tag components that the tag contains.
	vectors int
	// overhead is the number of elements in the tag that belong to none of the given tag components.
	overhead int
	// precision sums up how precise the contained representations are, e.g., foo1.0 is more precise than foo1.
	precision int
}

// matchTag compares the elements of the remote tag with the given tag components.
func matchTag(tag string, vectors []tagSet) match {
	result := match{tag: tag}
	remaining := strings.Split(tag, DockerTagSeparator)
	for _, vector := range vectors {
		// Every representation starts with the less precise ones, so the alphabetical order is the order of precision.
		for precision, elem := range slices.Backward(vector.sorted()) {
			parts := strings.Split(elem, DockerTagSeparator)
			if index := indexOf(remaining, parts); index >= 0 {
				remaining = slices.Delete(remaining, index, index+len(parts))
				result.vectors++
				result.precision += precision
				break
			}
		}
	}
	result.overhead = len(remaining)
	return result
}

// indexOf finds the first position at which the parts appear consecutively in the elements, or -1.
func indexOf(elems []string, parts []string) int {
	for i := 0; i+len(parts) <= len(elems); i++ {
		if slices.Equal(elems[i:i+len(parts)], parts) {
			return i
		}
	}
	return -1
}

// compare orders the better match first. It contains more of the given tag components, has less overhead,
// or is more precise. The alphabetical order decides between equal ones.
func (m match) compare(other match) int {
	return cmp.Or(
		cmp.Compare(other.vectors, m.vectors),
		cmp.Compare(m.overhead, other.overhead),
		cmp.Compare(other.precision, m.precision),
		strings.Compare(m.tag, other.tag),
	)
}

// bestMatch finds the remote tag that contains as many of the given tag components as possible with as little overhead
// as possible, and prefers the most precise one of these.
// Fails if any of the tag components is not found in any remote tag.
func bestMatch(tags []string, vectors []tagSet) (string, error) {
	for _, vector := range vectors {
		if !slices.ContainsFunc(tags, func(tag string) bool { return matchTag(tag, []tagSet{vector}).vectors > 0 }) {
			return "", fmt.Errorf("the given tag component '%v' was not found in any remote tags", vector)
		}
	}
	if len(tags) == 0 {
		return "", nil
	}
	matches := make([]match, len(tags))
	for i, tag := range tags {
		matches[i] = matchTag(tag, vectors)
	}
	return slices.MinFunc(matches, match.compare).tag, nil
}
