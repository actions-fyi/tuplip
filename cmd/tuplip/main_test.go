package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

const WithoutRepository = "../../test/WithoutRepository.Dockerfile"
const WithRepository = "../../test/WithRepository.Dockerfile"

// runMain is the environment variable that lets the test binary run the command itself instead of the tests.
const runMain = "TUPLIP_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMain) != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

// runTuplip executes tuplip with the given arguments and input.
func runTuplip(t *testing.T, stdin string, args ...string) (stdOut string, stdErr string, err error) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var outBuffer, errBuffer bytes.Buffer
	cmd := exec.CommandContext(t.Context(), executable, args...)
	cmd.Env = append(os.Environ(), runMain+"=1")
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Stdout = &outBuffer
	cmd.Stderr = &errBuffer
	err = cmd.Run()
	if err != nil {
		if _, exited := errors.AsType[*exec.ExitError](err); !exited {
			t.Fatal(err)
		}
	}
	return outBuffer.String(), errBuffer.String(), err
}

func TestBuild(t *testing.T) {
	type testBuild struct {
		args     []string
		stdin    string
		stdErr   map[string]bool
		stdOut   map[string]bool
		wantErr  bool
		criteria string
		replace  bool
	}
	matrix := []testBuild{
		{},
		{
			criteria: "source from foo goo",
			args:     []string{"-s"},
			stdErr: map[string]bool{
				"queueing build":           false,
				"foo-goo":                  false,
				"straight channel enabled": true,
			},
		},
		{
			criteria: "build from foo",
			args:     []string{"--filter=foo"},
			stdOut: map[string]bool{
				"goo":                false,
				"foo":                true,
				"foo-goo":            true,
				"2.4":                false,
				"gofunky/ignore:2.4": false,
				"gofunky/git:2.4":    false,
				"latest":             false,
			},
		},
		{
			criteria: WithRepository,
			args:     []string{"--filter=golang,foo"},
			stdOut: map[string]bool{
				"2.4":                                  false,
				"gofunky/git:2.4":                      false,
				"gofunky/ignore:2.4":                   false,
				"docker18.9.0-foo-golang":              false,
				"gofunky/git:docker18.9.0-foo-golang1": true,
				"foo":                                  false,
				"gofunky/git:foo":                      false,
				"golang":                               false,
				"gofunky/git:golang":                   false,
			},
		},
		{
			criteria: "file",
			args:     []string{"-r 6.3.8"},
			stdOut: map[string]bool{
				"2.4":                  false,
				"6.3.8":                true,
				"gofunky/ignore:2.4":   false,
				"gofunky/ignore:6.3.8": true,
				"gofunky/git:2.4":      false,
				"gofunky/git:6.3.8":    true,
				"latest":               false,
			},
			stdErr: map[string]bool{
				"exclusive latest tag was found": false,
			},
		},
		{
			criteria: WithoutRepository,
			args:     []string{WithRepository},
			stdOut: map[string]bool{
				"foo":                      false,
				"2.4":                      false,
				"latest":                   false,
				"golang":                   false,
				"docker18.9.0-foo-golang1": false,
				"gofunky/ignore:latest":    true,
				"gofunky/ignore:2.4":       true,
				"gofunky/ignore:foo":       true,
			},
			replace: true,
		},
		{
			criteria: "build",
			args:     []string{"build", "to", "gofunky/ignore"},
			stdOut: map[string]bool{
				"latest":                false,
				"2.4":                   false,
				"goo":                   false,
				"foo":                   false,
				"foo-goo":               false,
				"gofunky/ignore:foo":    true,
				"gofunky/ignore:2.4":    true,
				"gofunky/ignore:latest": true,
			},
			replace: true,
		},
	}
	tests := []testBuild{
		{
			args: []string{"build", "from", "file", WithoutRepository},
			stdErr: map[string]bool{
				"queueing read from Dockerfile": true,
				"queueing build":                true,
			},
			stdOut: map[string]bool{
				"foo":                true,
				"2.4":                true,
				"6.3.8":              false,
				"gofunky/ignore:foo": false,
				"gofunky/ignore:2.4": false,
			},
		},
		{
			args: []string{"build", "from", "file", WithoutRepository, "--root-version=latest", "-e"},
			stdErr: map[string]bool{
				"queueing read from Dockerfile":  true,
				"queueing build":                 true,
				"exclusive latest tag was found": true,
			},
			stdOut: map[string]bool{
				"2.4":                   false,
				"latest":                true,
				"gofunky/ignore:latest": false,
			},
		},
		{
			args: []string{"build", "from", "foo", "goo"},
			stdErr: map[string]bool{
				"queueing read from slice": true,
				"queueing build":           true,
			},
			stdOut: map[string]bool{
				"goo":                true,
				"foo":                true,
				"foo-goo":            true,
				"gofunky/ignore:foo": false,
			},
		},
		{
			args:  []string{"build", "from", "stdin"},
			stdin: "foo goo",
			stdErr: map[string]bool{
				"queueing read from reader": true,
				"queueing build":            true,
			},
			stdOut: map[string]bool{
				"foo-goo":            true,
				"foo":                true,
				"goo":                true,
				"gofunky/ignore:foo": false,
			},
		},
		{
			args: []string{"find", "from", "file", WithRepository},
			stdErr: map[string]bool{
				"queueing read from Dockerfile": true,
				"queueing find":                 true,
				"fetching tags":                 true,
				"gofunky/ignore":                true,
			},
			wantErr: true,
		},
		{
			args: []string{"find", "in", "gofunky/git", "from", "foo", "goo"},
			stdErr: map[string]bool{
				"queueing read from slice": true,
				"queueing find":            true,
				"fetching tags":            true,
				"gofunky/git":              true,
			},
			wantErr: true,
		},
		{
			args:    []string{"version"},
			stdErr:  map[string]bool{"version": true},
			wantErr: true,
		},
		{
			args:    []string{"help"},
			stdErr:  map[string]bool{"help": true},
			wantErr: true,
		},
		{
			args: []string{"tag", "source", "from", "file", WithoutRepository},
			stdErr: map[string]bool{
				"queueing read from Dockerfile": true,
				"queueing build":                true,
				"queueing tagging":              true,
				"tagged":                        true,
				"straight channel enabled":      false,
			},
			stdOut: map[string]bool{
				"golang":                   true,
				"foo":                      true,
				"docker18.9.0-foo-golang1": true,
				"2.4":                      true,
				"gofunky/ignore:foo":       false,
				"6.3.8":                    false,
			},
		},
		{
			args: []string{"tag", "source", "from", "foo", "goo"},
			stdErr: map[string]bool{
				"queueing read from slice": true,
				"queueing build":           true,
				"queueing tagging":         true,
				"tagged":                   true,
				`"message":"tagging","source tag":"source","tag":"foo-goo"`: true,
			},
		},
		{
			args: []string{"tag", "source", "to", "gofunky/git", "from", "file", WithRepository},
			stdErr: map[string]bool{
				"queueing read from Dockerfile": true,
				"queueing build":                true,
				"queueing tagging":              true,
				"tagged":                        true,
				`"message":"tagging","source tag":"source","tag":"gofunky/git:foo`: true,
				"straight channel enabled": false,
			},
			stdOut: map[string]bool{
				"gofunky/git:2.4":                     true,
				"gofunky/git:golang":                  true,
				"gofunky/git:foo":                     true,
				"gofunky/git:docker18.9.0-foo-golang": true,
				"2.4":                                 false,
				"gofunky/git:6.3.8":                   false,
			},
		},
		{
			args: []string{"tag", "source", "to", "gofunky/repo", "from", "foo", "goo"},
			stdErr: map[string]bool{
				"queueing read from slice": true,
				"queueing build":           true,
				"queueing tagging":         true,
				"tagged":                   true,
				`"message":"tagging","source tag":"source","tag":"gofunky/repo:foo-goo"`: true,
				`"message":"tagging","source tag":"source","tag":"foo-goo"`:              false,
			},
		},
		{
			args: []string{"tag", "in", "ghcr.io/acme/app:sha", "from", "foo", "goo"},
			stdErr: map[string]bool{
				"queueing tagging in registry": true,
				`"message":"tagging in registry","source tag":"ghcr.io/acme/app:sha","tag":"ghcr.io/acme/app:foo-goo"`: true,
				`"message":"tagging"`: false,
			},
			stdOut: map[string]bool{"ghcr.io/acme/app:foo-goo": true, "foo-goo": false},
		},
		{
			args:   []string{"tag", "in", "acme/app:sha", "to", "gofunky/git", "from", "foo", "goo"},
			stdOut: map[string]bool{"gofunky/git:foo-goo": true, "acme/app:foo-goo": false},
		},
		{
			args:   []string{"tag", "in", "acme/app:sha", "from", "file", WithRepository},
			stdOut: map[string]bool{"gofunky/ignore:docker18.9.0-foo-golang": true, "acme/app:foo": false},
		},
		{
			args:   []string{"tag", "in:latest", "from", "foo", "goo"},
			stdErr: map[string]bool{`"message":"tagging","source tag":"in:latest","tag":"foo-goo"`: true},
		},
		{
			args:    []string{"tag", "in", "from", "foo", "goo"},
			wantErr: true,
		},
		{
			args: []string{"push", "from", "file", WithRepository},
			stdErr: map[string]bool{
				"queueing read from Dockerfile":                 true,
				"queueing build":                                true,
				"queueing push":                                 true,
				`"message":"pushing","tag":"gofunky/ignore:foo`: true,
				"tagged":              false,
				`"message":"tagging"`: false,
			},
			stdOut: map[string]bool{
				"gofunky/ignore:2.4":   true,
				"gofunky/ignore:6.3.8": false,
			},
		},
		{
			args: []string{"push", "from", "foo", "goo"},
			stdErr: map[string]bool{
				"queueing read from slice":             true,
				"queueing build":                       true,
				"queueing push":                        true,
				`"message":"pushing","tag":"foo-goo"`:  true,
				"tagged":                               false,
				`"message":"tagging"`:                  false,
				`"message":"pushing","tag":":foo-goo"`: false,
			},
		},
		{
			args: []string{"push", "to", "gofunky/git", "from", "file", WithRepository},
			stdErr: map[string]bool{
				"queueing read from Dockerfile":              true,
				"queueing build":                             true,
				"queueing push":                              true,
				`"message":"pushing","tag":"gofunky/git:foo`: true,
				"tagged":              false,
				`"message":"tagging"`: false,
			},
		},
		{
			args: []string{"push", "to", "gofunky/git", "from", "foo", "goo"},
			stdErr: map[string]bool{
				"queueing read from slice": true,
				"queueing build":           true,
				"queueing push":            true,
				`"message":"pushing","tag":"gofunky/git:foo-goo"`: true,
				"tagged":                              false,
				`"message":"tagging"`:                 false,
				`"message":"pushing","tag":"foo-goo"`: false,
			},
		},
		{
			args: []string{"push", "source", "from", "file", WithRepository},
			stdErr: map[string]bool{
				"queueing read from Dockerfile": true,
				"queueing build":                true,
				"queueing tagging":              true,
				"queueing push":                 true,
				`"message":"tagging","source tag":"source","tag":"gofunky/ignore:foo-golang"`: true,
				`"message":"pushing","tag":"gofunky/ignore:foo-golang"`:                       true,
			},
		},
		{
			args: []string{"push", "source", "from", "foo", "goo"},
			stdErr: map[string]bool{
				"queueing read from slice": true,
				"queueing build":           true,
				"queueing tagging":         true,
				"queueing push":            true,
				`"message":"tagging","source tag":"source","tag":"foo-goo"`: true,
				`"message":"pushing","tag":"foo-goo"`:                       true,
				`"message":"pushing","tag":":foo-goo"`:                      false,
			},
		},
		{
			args: []string{"push", "source", "to", "gofunky/git", "from", "file", WithRepository},
			stdErr: map[string]bool{
				"queueing read from Dockerfile": true,
				"queueing build":                true,
				"queueing tagging":              true,
				"queueing push":                 true,
				`"message":"tagging","source tag":"source","tag":"gofunky/git:foo-golang"`: true,
				`"message":"pushing","tag":"gofunky/git:foo-golang"`:                       true,
			},
		},
		{
			args: []string{"push", "source", "to", "gofunky/git", "from", "foo", "goo"},
			stdErr: map[string]bool{
				"queueing read from slice": true,
				"queueing build":           true,
				"queueing tagging":         true,
				"queueing push":            true,
				`"message":"tagging","source tag":"source","tag":"gofunky/git:foo-goo"`: true,
				`"message":"pushing","tag":"gofunky/git:foo-goo"`:                       true,
				`"message":"pushing","tag":":foo-goo"`:                                  false,
			},
		},
	}
	for _, rawTT := range tests {
		for _, mod := range matrix {
			rawCommand := strings.Join(rawTT.args, " ")
			if strings.Contains(rawCommand, mod.criteria) {
				var fullArgs []string
				if mod.replace {
					var i = 0
					for _, arg := range rawTT.args {
						if arg == mod.criteria {
							for _, replaceArg := range mod.args {
								fullArgs = append(fullArgs, replaceArg)
								i++
							}
						} else {
							fullArgs = append(fullArgs, arg)
							i++
						}
					}
				} else {
					fullArgs = append(rawTT.args, mod.args...)
				}
				tt := &testBuild{
					args:    fullArgs,
					wantErr: rawTT.wantErr || mod.wantErr,
					stdin:   rawTT.stdin + mod.stdin,
					stdOut:  make(map[string]bool, len(rawTT.stdOut)),
					stdErr:  make(map[string]bool, len(rawTT.stdErr)),
				}
				for rawK, rawV := range rawTT.stdOut {
					tt.stdOut[rawK] = rawV
					for modK, modV := range mod.stdOut {
						if rawK == modK {
							tt.stdOut[rawK] = modV
						}
					}
				}
				for rawK, rawV := range rawTT.stdErr {
					tt.stdErr[rawK] = rawV
					for modK, modV := range mod.stdErr {
						if strings.Contains(rawK, modK) {
							tt.stdErr[rawK] = modV
						}
					}
				}
				command := strings.Join(tt.args, " ")
				t.Run(command, func(t *testing.T) {
					t.Parallel()
					cliArgs := append(tt.args, "--verbose", "--simulate")
					stdOut, stdErr, err := runTuplip(t, tt.stdin, cliArgs...)
					if (err != nil) != tt.wantErr {
						t.Errorf("tuplip error = %v, wantErr %v, stderr:\n%v", err, tt.wantErr, stdErr)
					}
					for key, want := range tt.stdErr {
						if strings.Contains(stdErr, key) != want {
							t.Fatalf("Expected %q = %v in stderr:\n%v", key, want, stdErr)
						}
					}
					for key, want := range tt.stdOut {
						if slices.Contains(strings.Split(stdOut, "\n"), key) != want {
							t.Fatalf("Expected %q = %v in stdout:\n%v", key, want, stdOut)
						}
					}
				})
			}
		}
	}
}

func TestVersion(t *testing.T) {
	stdOut, stdErr, err := runTuplip(t, "", "version")
	if err != nil {
		t.Fatalf("tuplip version error = %v, stderr:\n%v", err, stdErr)
	}
	for _, key := range []string{"version     : ", "go version  : go", "git commit  : "} {
		if !strings.Contains(stdOut, key) {
			t.Errorf("Expected %q in stdout:\n%v", key, stdOut)
		}
	}
}

func TestVersionFlag(t *testing.T) {
	wantOut, _, err := runTuplip(t, "", "version")
	if err != nil {
		t.Fatal(err)
	}
	stdOut, stdErr, err := runTuplip(t, "", "--version")
	if err != nil {
		t.Fatalf("tuplip --version error = %v, stderr:\n%v", err, stdErr)
	}
	if stdOut != wantOut {
		t.Errorf("tuplip --version = %q, want %q", stdOut, wantOut)
	}
}

func TestWithoutArguments(t *testing.T) {
	_, wantErr, err := runTuplip(t, "", "--help")
	if err != nil {
		t.Fatal(err)
	}
	stdOut, stdErr, err := runTuplip(t, "")
	if err != nil {
		t.Fatalf("tuplip error = %v, stderr:\n%v", err, stdErr)
	}
	if stdOut != "" || stdErr != wantErr {
		t.Errorf("tuplip = %q, %q, want the help %q", stdOut, stdErr, wantErr)
	}
}
