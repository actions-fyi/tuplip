package tupliplib

import (
	"maps"
	"slices"
	"strings"
)

// tagSet is a set of the alternative representations of a single tag vector, e.g., foo, foo1, and foo1.0.
type tagSet map[string]struct{}

// combination is a selection of tag vectors that are joined to tags.
type combination []tagSet

// newTagSet creates a set of the given elements.
func newTagSet(elems ...string) tagSet {
	result := make(tagSet, len(elems))
	for _, elem := range elems {
		result.add(elem)
	}
	return result
}

// add adds the element to the set.
func (s tagSet) add(elem string) {
	s[elem] = struct{}{}
}

// contains marks if the element is in the set.
func (s tagSet) contains(elem string) bool {
	_, ok := s[elem]
	return ok
}

// equal marks if both sets have the same elements.
func (s tagSet) equal(other tagSet) bool {
	return maps.Equal(s, other)
}

// difference returns the elements that are not in the other set.
func (s tagSet) difference(other tagSet) tagSet {
	result := make(tagSet, len(s))
	for elem := range s {
		if !other.contains(elem) {
			result.add(elem)
		}
	}
	return result
}

// sorted returns the elements in alphabetical order.
func (s tagSet) sorted() []string {
	return slices.Sorted(maps.Keys(s))
}

// compare determines the order of two sets from their string representations. The closing bracket takes part in it,
// so an unversioned vector comes after a longer one with the same beginning, e.g., nodejs-node.
// Published tags depend on this order, so it must not change.
func (s tagSet) compare(other tagSet) int {
	return strings.Compare(s.String(), other.String())
}

// String lists the elements in alphabetical order.
func (s tagSet) String() string {
	return "{" + strings.Join(s.sorted(), ", ") + "}"
}
