package main

import (
	"log/slog"
	"os"
	"strings"

	"github.com/actions-fyi/tuplip/pkg/tupliplib"
	"github.com/alecthomas/kong"
)

// cli references the cli command objects.
var cli struct {
	// Version describes the version command.
	Version versionCmd `cmd:"" help:"display the app version"`
	// Help describes the help command.
	Help helpCmd `cmd:"" help:"show help for a command"`
	// Graph prints the command graph.
	Graph graphCmd `cmd:"" help:"print the command graph"`
	// Build describes the build command.
	Build buildCmd `cmd:"" help:"build Docker tags from the given tag components"`
	// Tag describes the tag command.
	Tag tagCmd `cmd:"" help:"tag the given source image with the Docker tags from the given tag components"`
	// Push describes the push command.
	Push pushCmd `cmd:"" help:"tag and push the given source image with the Docker tags from the given tag components"`
	// Find describes the find command.
	Find findCmd `cmd:"" help:"find the most appropriate Docker tag in the given repository"`
	// Verbose mode enables detailed logging messages.
	Verbose bool `short:"v" help:"print detailed logging messages"`
	// ShowVersion prints the same as the version command.
	ShowVersion versionFlag `name:"version" help:"display the app version"`
}

// main builds a command factory and starts it for the binary.
func main() {
	// Without arguments, tuplip shows its help and succeeds, like most commands. The validation of winget relies on it.
	if len(os.Args) < 2 {
		os.Args = append(os.Args, "--help")
	}
	ctx := kong.Parse(&cli,
		kong.Writers(os.Stderr, os.Stderr),
		kong.Name("tuplip"),
		kong.Description("tuplip is a convention-forming Docker tag generator and checker."),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Tree:     true,
			Indenter: kong.TreeIndenter,
		}),
		kong.Vars{
			"version": version,
		},
	)
	tupliplib.UseLogger(newLogger(cli.Verbose))
	err := ctx.Run()
	ctx.FatalIfErrorf(err)
}

// newLogger creates a logger that writes JSON lines to the stderr. Info messages are only included if it is verbose.
func newLogger(verbose bool) *slog.Logger {
	level := slog.LevelWarn
	if verbose {
		level = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			if len(groups) > 0 {
				return attr
			}
			switch attr.Key {
			case slog.TimeKey:
				return slog.Attr{}
			case slog.LevelKey:
				return slog.String(slog.LevelKey, strings.ToLower(attr.Value.String()))
			case slog.MessageKey:
				attr.Key = "message"
			}
			return attr
		},
	}))
}
