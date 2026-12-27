package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/actions-fyi/tuplip/pkg/tupliplib"
	"github.com/alecthomas/kong"
	"github.com/vladimirvivien/automi"
)

// rootCmd wraps the root command as runnable.
type rootCmd interface {
	// Run executes the command given a tuplip source.
	run(src *tupliplib.TuplipSource) (automi.Stream[string], error)
}

// tuplipContext provides the options and the interface to the tupliplib.
type tuplipContext struct {
	tupliplib.Tuplip `embed:""`
}

// sourceOption defines a command branch to determine the source of the tag components.
type sourceOption struct {
	stdinOption `embed:""`
	fileOption  `embed:""`
	paramOption `embed:""`
}

// fromRepositoryOption defines a command branch to determine the source of the tag components and a repository name.
type fromRepositoryOption struct {
	// Repository opens a positional argument in the command.
	Repository struct {
		// From command determines the source of the tag components that need the repository.
		From struct {
			sourceOption `embed:""`
		} `cmd:"" help:"determine the source of the tag components"`
		// Repository is the image repository, e.g., `organization/repository` on Docker Hub.
		Repository string `arg:"" env:"DOCKER_REPOSITORY" help:"the image repository, e.g., 'organization/repository' on Docker Hub or 'ghcr.io/organization/repository'"`
	} `arg:""`
}

// sourceTagOption defines a command branch to determine the source of the tag components, repository name, and source tag.
type sourceTagOption struct {
	// CheckSemver flag enables semantic version checks
	CheckSemver bool `short:"c" help:"check versioned tag components for valid semantic version syntax"`
	// SourceTag opens a positional argument in the command.
	SourceTag struct {
		// From command determines the source of the tag components.
		From sourceOption `cmd:"" help:"determine the source of the tag components"`
		// SourceTag is the tag of the source image that is to be tagged.
		SourceTag string `arg:"" help:"the source tag of the image that should receive the new tags (skippable)"`
		// To command defines the target repository.
		To struct {
			fromRepositoryOption `embed:""`
		} `cmd:"" help:"set a target repository (skippable)"`
	} `arg:""`
}

// processingFlags define flags for tag processing.
type processingFlags struct {
	// Straight defines a flag for straight processing without a build.
	Straight bool `short:"s" help:"use the input tags directly without any mixing"`
}

// toRoot determines the root command and passes the given tuplip source to it.
func (t tuplipContext) toRoot(ctx *kong.Context, src *tupliplib.TuplipSource) error {
	command, _, _ := strings.Cut(ctx.Command(), " ")
	cmd, ok := map[string]rootCmd{
		"build": cli.Build,
		"tag":   cli.Tag,
		"push":  cli.Push,
		"find":  cli.Find,
	}[command]
	if !ok {
		return fmt.Errorf("the command '%s' takes no tag components", command)
	}
	stm, err := cmd.run(src)
	if err != nil {
		return err
	}
	return t.write(stm)
}

// write the results from the given tuplip stream to the stdout.
func (t tuplipContext) write(stream automi.Stream[string]) error {
	lines := stream.Map(func(tag string) string { return tag + "\n" })
	return lines.Into(context.Background(), automi.ToWriter[string](os.Stdout))
}
