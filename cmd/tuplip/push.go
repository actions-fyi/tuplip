package main

import (
	"github.com/actions-fyi/tuplip/pkg/tupliplib"
	"github.com/vladimirvivien/automi"
)

// pushCmd contains the options for the push command.
type pushCmd struct {
	sourceTagOption `embed:""`
	processingFlags `embed:""`
	// To command defines the target repository.
	To struct {
		fromRepositoryOption `embed:""`
	} `cmd:"" help:"set a target repository (skippable)"`
	// From command determines the source of the tag components.
	From sourceOption `cmd:"" help:"push the image tags without tagging"`
}

// run implements main.rootCmd.run by executing the tagging, and then the pushing process.
func (s pushCmd) run(src *tupliplib.TuplipSource) (stream automi.Stream[string], err error) {
	repo := s.SourceTag.To.Repository.Repository + s.To.Repository.Repository
	if repo != "" {
		src.Repository = repo
	}
	if s.Straight {
		src.Straight()
	} else {
		src.Build(s.CheckSemver)
	}
	if sourceTag := s.SourceTag.SourceTag; sourceTag != "" {
		if stream, err = src.Tag(sourceTag); err != nil {
			return
		}
	}
	stream, err = src.Push()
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
