package main

import (
	"github.com/actions-fyi/tuplip/pkg/tupliplib"
	"github.com/vladimirvivien/automi"
)

// tagCmd contains the options for the tag command.
type tagCmd struct {
	sourceTagOption `embed:""`
	processingFlags `embed:""`
}

// run implements main.rootCmd.run by executing the tagging process.
func (s tagCmd) run(src *tupliplib.TuplipSource) (stream automi.Stream[string], err error) {
	if r := s.SourceTag.To.Repository.Repository; r != "" {
		src.Repository = r
	}
	if s.Straight {
		src.Straight()
	} else {
		src.Build(s.CheckSemver)
	}
	stream, err = src.Tag(s.SourceTag.SourceTag)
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
