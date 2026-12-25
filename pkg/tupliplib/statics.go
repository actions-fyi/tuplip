package tupliplib

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"strings"
)

// distinct removes all sets that equal a previous one, and those without any elements, i.e., the vectors of which all
// representations are excluded.
func distinct(sets []tagSet) []tagSet {
	result := make([]tagSet, 0, len(sets))
	for _, set := range sets {
		if len(set) > 0 && !slices.ContainsFunc(result, set.equal) {
			result = append(result, set)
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
func splitFromInstruction(inst string) (repo string, version string, alias string) {
	withoutFrom := withoutFrom(inst)
	aliasTuple := strings.SplitN(withoutFrom, DockerAs, 2)
	if len(aliasTuple) > 1 {
		alias = strings.TrimSpace(aliasTuple[1])
	}
	repoTuple := strings.SplitN(aliasTuple[0], VersionSeparator, 2)
	repo = strings.TrimSpace(repoTuple[0])
	if len(repoTuple) > 1 {
		version = strings.TrimSpace(repoTuple[1])
	}
	return
}

// transformRootArgument matches the version of the root tag vector from the Dockerfile's VERSION ARG
// and transforms it to a FROM instruction.
// If remove is true, the instruction will be removed instead of transformed.
func transformRootVersion(remove bool) func(inst string) string {
	return func(inst string) string {
		if hasPrefix(VersionInstruction)(inst) {
			if remove {
				return ""
			}
			version := strings.TrimSpace(
				strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(inst, VersionInstruction)), ArgEquation),
			)
			return WildcardInstruction + version
		}
		return inst
	}
}

// toTagVector converts the given FROM instruction to a tag vector.
func toTagVector(inst string) (vector []string) {
	vector = make([]string, 0)
	if inst == ScratchInstruction {
		return
	}
	var firstVector string
	repository, version, alias := splitFromInstruction(inst)
	if strings.HasPrefix(alias, IgnoredAliasPrefix) {
		return
	} else if repository == DockerScratch && alias != "" {
		firstVector = alias
	} else {
		repoParts := strings.SplitN(repository, RepositorySeparator, 2)
		if len(repoParts) > 1 {
			firstVector = repoParts[1]
		} else {
			firstVector = repoParts[0]
		}
	}
	parts := strings.Split(version, DockerTagSeparator)
	firstVersion := parts[0]
	if firstVersion != "" {
		firstVector = strings.Join([]string{firstVector, parts[0]}, VersionSeparator)
	}
	vector = append(vector, firstVector)
	if len(parts) > 1 {
		for _, p := range parts[1:] {
			if strings.ContainsAny(p, VersionChars) {
				versionIndex := strings.IndexAny(p, VersionChars)
				partSlice := []rune(p)
				partVector := string(partSlice[:versionIndex]) + VersionSeparator + string(partSlice[versionIndex:])
				vector = append(vector, partVector)
			} else {
				vector = append(vector, p)
			}
		}
	}
	return
}

// findRepository checks if the given Dockerfile lines are from a valid Dockerfile and returns the REPOSITORY ARG
// if given.
func findRepository(lines []string) (repository string, err error) {
	var hasVectors bool
	for _, l := range lines {
		if hasPrefix(DockerArgInstruction + Space + VersionArg)(l) {
			hasVectors = true
		}
		if hasPrefix(RepositoryInstruction)(l) {
			repository = strings.TrimSpace(
				strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(l, RepositoryInstruction)), ArgEquation),
			)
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

// removeCommon removes the elements of next from all sets in the seed.
// Empty sets are removed on the second run to be able to find equal sets in the subsequent run.
// Fails if none of next's elements is found in any of seed's sets.
func removeCommon(seed map[string]tagSet, next tagSet) error {
	var found bool
	for tag, vectors := range seed {
		if len(vectors) == 0 {
			delete(seed, tag)
			continue
		}
		remaining := vectors.difference(next)
		if len(remaining) < len(vectors) {
			found = true
		}
		seed[tag] = remaining
	}
	if !found {
		return fmt.Errorf("the given tag vector '%v' was not found in any remote tags", next)
	}
	return nil
}

// keyForSmallest finds the smallest set in the map and returns its key.
func keyForSmallest(seed map[string]tagSet) string {
	smallestSets := make([]string, 0)
	smallest := minVal(seed)
	for tag, vectors := range seed {
		if len(vectors) == smallest {
			smallestSets = append(smallestSets, tag)
		}
	}
	return mostSeparators(smallestSets, DockerTagSeparator)
}

// minVal finds the size of the smallest set in the given map.
func minVal(sets map[string]tagSet) int {
	smallest := math.MaxInt
	for _, set := range sets {
		smallest = min(smallest, len(set))
	}
	return smallest
}

// mostSeparators finds the element in the given slice that contains the most separators.
func mostSeparators(values []string, sep string) (result string) {
	slices.Sort(values)
	maxNumber := -1
	for _, v := range values {
		if c := strings.Count(v, sep); c > maxNumber {
			maxNumber = c
			result = v
		}
	}
	return result
}
