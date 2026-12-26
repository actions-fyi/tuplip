package main

import (
	"cmp"
	"fmt"
	"runtime"
	"runtime/debug"

	"github.com/alecthomas/kong"
)

var (
	// version is the released tag. The release workflow stamps it.
	version = ""
	// commit is the released commit. The release workflow stamps it.
	commit = ""
)

// VersionMsg is the message that is shown by the version command.
const VersionMsg = `version     : %s
go version  : %s
go compiler : %s
platform    : %s/%s
git commit  : %s
`

// versionCmd contains the options for the version command.
type versionCmd struct{}

// init derives the version and the commit from the build info if they are not stamped, e.g., after a go install.
func init() {
	if info, ok := debug.ReadBuildInfo(); ok {
		version = cmp.Or(version, info.Main.Version)
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				commit = cmp.Or(commit, setting.Value)
			}
		}
	}
	version = cmp.Or(version, "unknown")
	commit = cmp.Or(commit, "unknown")
}

// Run prints the app version.
func (s *versionCmd) Run(*kong.Context) error {
	_, err := fmt.Printf(VersionMsg, version, runtime.Version(), runtime.Compiler, runtime.GOOS, runtime.GOARCH, commit)
	return err
}
