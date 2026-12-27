package main

import (
	"github.com/alecthomas/kong"
)

// fileOption defines a command branch that contains only the file command.
type fileOption struct {
	// File to read the tag components from a Dockerfile.
	File fileCmd `cmd:"" help:"read the tag components from a Dockerfile"`
}

// fileCmd defines a command to read tag components from a Dockerfile.
type fileCmd struct {
	Context tuplipContext `embed:""`
	// File is the Dockerfile that contains the tag components as FROM instructions.
	File string `arg:"" type:"existingfile" help:"the Dockerfile containing the tag components as FROM instructions"`
	// RootVersion overrides the product version from the Dockerfile.
	RootVersion string `short:"r" help:"override the product version from the Dockerfile"`
}

// Run implements a dynamic interface from kong by executing a command using given file argument as input.
func (c fileCmd) Run(ctx *kong.Context) error {
	tuplip := c.Context.Tuplip
	if src, err := (&tuplip).FromFile(c.File, c.RootVersion); err != nil {
		return err
	} else {
		return c.Context.toRoot(ctx, src)
	}
}
