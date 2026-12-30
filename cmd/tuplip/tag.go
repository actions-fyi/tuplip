package main

import (
	"github.com/actions-fyi/tuplip/pkg/tupliplib"
	"github.com/vladimirvivien/automi"
)

// tagCmd contains the options for the tag command.
type tagCmd struct {
	sourceTagOption `embed:""`
	processingFlags `embed:""`
	// In command defines a source image that is already in a registry.
	In struct {
		// Image opens a positional argument in the command.
		Image struct {
			// From command determines the source of the tag components.
			From sourceOption `cmd:"" help:"determine the source of the tag components"`
			// Image is the source image in the registry.
			Image string `arg:"" help:"the image in the registry that should receive the new tags, e.g., 'ghcr.io/organization/repository:tag'"`
			// To command defines the target repository.
			To struct {
				fromRepositoryOption `embed:""`
			} `cmd:"" help:"set a target repository (skippable, defaults to the repository of the image)"`
		} `arg:""`
	} `cmd:"" help:"tag an image that is already in a registry, without Docker"`
}

// run implements main.rootCmd.run by executing the tagging process.
func (s tagCmd) run(src *tupliplib.TuplipSource) (stream automi.Stream[string], err error) {
	// Only one of the branches can be given.
	if r := s.SourceTag.To.Repository.Repository + s.In.Image.To.Repository.Repository; r != "" {
		src.Repository = r
	}
	if s.Straight {
		src.Straight()
	} else {
		src.Build(s.CheckSemver)
	}
	if image := s.In.Image.Image; image != "" {
		stream, err = src.TagIn(image)
	} else {
		stream, err = src.Tag(s.SourceTag.SourceTag)
	}
	if err != nil {
		return stream, err
	}
	if !cli.Verbose {
		stream = stream.Filter(func(string) bool {
			return false
		})
	}
	return
}
