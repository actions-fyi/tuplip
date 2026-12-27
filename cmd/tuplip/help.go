package main

import (
	"fmt"

	"github.com/alecthomas/kong"
)

// HelpText contains the root cli description.
const HelpText = `
tuplip generates and checks Docker tags in a transparent and convention-forming way.

Give tuplip the components of an image, and it generates the tags that the image should have.
There are three kinds of tag components:

The product version is the version of what the image ships. It has '_' in place of a name, e.g., '_:1.2.3'.
It always comes first in a tag. tuplip shortens it to '1', '1.2', and '1.2.3'.

A dependency is something that the image builds on, with its version, e.g., 'alpine:3.8'.
tuplip shortens it to 'alpine', 'alpine3', and 'alpine3.8'.

An alias is a name without a version, e.g., 'slim'. It can stand for a feature or a branch of the image.

tuplip combines the variants of all components with each other.

Pass the components as arguments ('from _:1.2.3 alpine:3.8'), read them from the standard input ('from stdin'),
separated by newlines or by the given separator, or read them from the FROM instructions of a Dockerfile
('from file Dockerfile').

For more information, visit the GitHub project https://github.com/actions-fyi/tuplip.`

// helpCmd contains the options for the help command.
type helpCmd struct {
	Command []string `arg:"" optional:"" help:"the commands for which to show help" sep:" "`
}

// Run shows help.
func (h *helpCmd) Run(realCtx *kong.Context) error {
	ctx, err := kong.Trace(realCtx.Kong, h.Command)
	if err != nil {
		return err
	}
	if ctx.Error != nil {
		return ctx.Error
	}
	err = ctx.PrintUsage(false)
	if err != nil {
		return err
	}
	fmt.Println(HelpText)
	_, err = fmt.Fprintln(realCtx.Stdout)
	return err
}
