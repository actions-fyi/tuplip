package main

import (
	"github.com/actions-fyi/tuplip/pkg/tupliplib"
	"github.com/vladimirvivien/automi"
)

// buildCmd contains the options for the build command.
type buildCmd struct {
	// CheckSemver flag enables semantic version checks
	CheckSemver bool `short:"c" help:"check versioned tag components for valid semantic version syntax"`
	// To command defines the target repository.
	To struct {
		fromRepositoryOption `embed:""`
	} `cmd:"" help:"set a target repository to be prefixed in the output set (skippable)"`
	// From command determines the source of the tag components.
	From sourceOption `cmd:"" help:"determine the source of the tag components"`
}

// run implements main.rootCmd.run by executing the build.
func (s buildCmd) run(src *tupliplib.TuplipSource) (automi.Stream[string], error) {
	if r := s.To.Repository.Repository; r != "" {
		src.Repository = r
	}
	return src.Build(s.CheckSemver), nil
}
