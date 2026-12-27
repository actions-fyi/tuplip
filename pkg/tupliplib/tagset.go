package tupliplib

import (
	"maps"
	"slices"
	"strings"
)

// tagSet is a set of the alternative representations of a single tag component, e.g., foo, foo1, and foo1.0.
type tagSet struct {
	elems map[string]struct{}
	// preRelease marks a component that has a pre-release version, e.g., 1.0.0-rc.1. Tags without it belong to the stable
	// release, so it is part of every combination.
	preRelease bool
	// alias is the alias of a pre-release component. It is not one of its representations, but selects it in a filter.
	alias string
}

// combination is a selection of tag components that are joined to tags.
type combination []tagSet

// newTagSet creates a set of the given elements.
func newTagSet(elems ...string) tagSet {
	result := tagSet{elems: make(map[string]struct{}, len(elems))}
	for _, elem := range elems {
		result.add(elem)
	}
	return result
}

// add adds the element to the set.
func (s tagSet) add(elem string) {
	s.elems[elem] = struct{}{}
}

// contains marks if the element is in the set.
func (s tagSet) contains(elem string) bool {
	_, ok := s.elems[elem]
	return ok
}

// Equal marks if both sets have the same elements.
func (s tagSet) Equal(other tagSet) bool {
	return maps.Equal(s.elems, other.elems)
}

// empty marks if the set has no elements.
func (s tagSet) empty() bool {
	return len(s.elems) == 0
}

// sorted returns the elements in alphabetical order.
func (s tagSet) sorted() []string {
	return slices.Sorted(maps.Keys(s.elems))
}

// compare determines the order of two sets from their string representations. The closing bracket takes part in it,
// so an unversioned component comes after a longer one with the same beginning, e.g., nodejs-node.
// Published tags depend on this order, so it must not change.
func (s tagSet) compare(other tagSet) int {
	return strings.Compare(s.String(), other.String())
}

// String lists the elements in alphabetical order.
func (s tagSet) String() string {
	return "{" + strings.Join(s.sorted(), ", ") + "}"
}
