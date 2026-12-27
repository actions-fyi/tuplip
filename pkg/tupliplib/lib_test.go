package tupliplib

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/vladimirvivien/automi"
)

// collect runs the stream and returns its tags in alphabetical order without duplicates.
func collect(t *testing.T, stream automi.Stream[string]) ([]string, error) {
	t.Helper()
	tags, err := stream.Collect(t.Context())
	return newTagSet(tags...).sorted(), err
}

// checkTags fails the test if the result doesn't have the wanted tags, in any order, or the wanted error.
func checkTags(t *testing.T, got []string, err error, want []string, wantErr bool) {
	t.Helper()
	if (err != nil) != wantErr {
		t.Fatalf("error = %v, wantErr %v", err, wantErr)
	}
	if wantErr {
		return
	}
	if diff := cmp.Diff(newTagSet(want...).sorted(), got); diff != "" {
		t.Errorf("unexpected tags (-want +got):\n%s", diff)
	}
}

// remoteRepository creates a repository with the given tags in a local registry and returns its name.
func remoteRepository(t *testing.T, repository string, tags ...string) string {
	t.Helper()
	server := httptest.NewServer(registry.New())
	t.Cleanup(server.Close)
	repository = strings.TrimPrefix(server.URL, "http://") + RepositorySeparator + repository
	for _, tag := range tags {
		ref, err := name.NewTag(repository + VersionSeparator + tag)
		if err != nil {
			t.Fatal(err)
		}
		if err := remote.Write(ref, empty.Image, remote.WithContext(t.Context())); err != nil {
			t.Fatal(err)
		}
	}
	return repository
}

func TestTuplipStream(t *testing.T) {
	type args struct {
		input         []string
		sep           string
		requireSemver bool
	}
	tests := []struct {
		name      string
		t         Tuplip
		buildArgs *args
		pushArgs  *args
		want      []string
		wantErr   bool
	}{
		{
			name:      "Empty Slice",
			buildArgs: &args{input: []string{}},
			wantErr:   true,
		},
		{
			name:      "Empty Element",
			buildArgs: &args{input: []string{""}},
			wantErr:   true,
		},
		{
			name:      "Simple Unary Tag",
			buildArgs: &args{input: []string{"alias"}},
			want:      []string{"alias"},
		},
		{
			name:      "Simple Binary Tag",
			buildArgs: &args{input: []string{"alias", "foo"}},
			want:      []string{"alias", "foo", "alias-foo"},
		},
		{
			name:      "Simple Tertiary Tag",
			buildArgs: &args{input: []string{"alias", "foo", "boo"}},
			want:      []string{"alias", "foo", "alias-foo", "boo", "alias-boo", "boo-foo", "alias-boo-foo"},
		},
		{
			name:      "Simple Binary Tag With Short Version",
			buildArgs: &args{input: []string{"alias", "foo:2.0"}},
			want:      []string{"alias", "foo", "foo2", "foo2.0", "alias-foo", "alias-foo2", "alias-foo2.0"},
		},
		{
			name:      "Simple Unary Tag With Long Version",
			buildArgs: &args{input: []string{"foo:2.0.0"}},
			want:      []string{"foo", "foo2", "foo2.0", "foo2.0.0"},
		},
		{
			name:      "Wildcard Binary Tag With Long Version",
			buildArgs: &args{input: []string{"_:2.0.0", "alias"}},
			want:      []string{"alias", "2", "2.0", "2.0.0", "2-alias", "2.0-alias", "2.0.0-alias"},
		},
		{
			name:      "Wildcard Binary Tag With Long Version And Major Exclusion",
			t:         Tuplip{ExcludeMajor: true},
			buildArgs: &args{input: []string{"_:2.0.0", "alias"}},
			want:      []string{"alias", "2.0", "2.0.0", "2.0-alias", "2.0.0-alias"},
		},
		{
			name:      "Wildcard Binary Tag With Long Version And Minor Exclusion",
			t:         Tuplip{ExcludeMinor: true},
			buildArgs: &args{input: []string{"_:2.0.0", "alias"}},
			want:      []string{"alias", "2", "2.0.0", "2-alias", "2.0.0-alias"},
		},
		{
			name:      "Simple Unary Tag With Long Version And Base Exclusion",
			t:         Tuplip{ExcludeBase: true},
			buildArgs: &args{input: []string{"foo:2.0.0"}},
			want:      []string{"foo2", "foo2.0", "foo2.0.0"},
		},
		{
			name:      "Wildcard Unary Tag With Long Version And Base Exclusion",
			t:         Tuplip{ExcludeBase: true},
			buildArgs: &args{input: []string{"_:2.0.0"}},
			want:      []string{"2", "2.0", "2.0.0"},
		},
		{
			name:      "Wildcard Unary Tag With Long Version And Latest Addition",
			t:         Tuplip{AddLatest: true},
			buildArgs: &args{input: []string{"_:2.0.0", "foo"}},
			want:      []string{"latest", "foo", "2", "2.0", "2.0.0", "2-foo", "2.0-foo", "2.0.0-foo"},
		},
		{
			name:      "Wildcard Unary Tag With Long Version And a Different Separator",
			buildArgs: &args{input: []string{" _:2.0.0; foo "}, sep: ";"},
			pushArgs:  &args{input: []string{"_:2.0.0", "foo"}},
			want:      []string{"foo", "2", "2.0", "2.0.0", "2-foo", "2.0-foo", "2.0.0-foo"},
		},
		{
			name:      "Unary Patch Version Tag Without Base",
			buildArgs: &args{input: []string{" _:2"}},
			pushArgs:  &args{input: []string{"_:2"}},
			want:      []string{"2"},
		},
		{
			name:      "Invalid Semantic Version With Semver Required",
			buildArgs: &args{input: []string{" _:2.0 foo"}, requireSemver: true},
			wantErr:   true,
		},
		{
			name:      "Simple Binary Tag With Exclusive Latest Enabled",
			buildArgs: &args{input: []string{"alias", "foo"}},
			want:      []string{"alias", "foo", "alias-foo"},
			t:         Tuplip{ExclusiveLatest: true},
		},
		{
			name:      "Invalid Latest Version With Semver Required",
			buildArgs: &args{input: []string{"_:latest"}, requireSemver: true},
			t:         Tuplip{ExclusiveLatest: true},
			wantErr:   true,
		},
		{
			name:      "Exclusive Latest Version",
			buildArgs: &args{input: []string{"_:latest", "foo"}},
			t:         Tuplip{ExclusiveLatest: true},
			want:      []string{"latest"},
		},
		{
			name:      "Filter Unary Unversioned",
			buildArgs: &args{input: []string{"_:1.0", "foo", "goo"}},
			t:         Tuplip{Filter: []string{"foo"}},
			want:      []string{"foo", "foo-goo", "1-foo", "1.0-foo", "1-foo-goo", "1.0-foo-goo"},
		},
		{
			name:      "Filter Unary Versioned",
			buildArgs: &args{input: []string{"_:1", "docker", "alpine:3.8"}},
			t:         Tuplip{Filter: []string{"alpine"}},
			want: []string{
				"1-alpine3.8", "1-alpine-docker", "alpine-docker", "alpine", "alpine3", "alpine3.8",
				"alpine3-docker", "alpine3.8-docker", "1-alpine", "1-alpine3-docker", "1-alpine3.8-docker", "1-alpine3",
			},
		},
		{
			name:      "Filter Binary Versioned",
			buildArgs: &args{input: []string{"_:1", "docker:2", "alpine:3.8"}},
			t:         Tuplip{Filter: []string{"alpine", "docker"}},
			want: []string{
				"1-alpine-docker", "1-alpine-docker2", "alpine-docker", "alpine-docker2",
				"1-alpine3-docker", "1-alpine3-docker2", "alpine3-docker", "alpine3-docker2",
				"1-alpine3.8-docker", "1-alpine3.8-docker2", "alpine3.8-docker", "alpine3.8-docker2",
			},
		},
		{
			name:      "Pre-Release Root Version",
			buildArgs: &args{input: []string{"_:v1.2.3-rc.1+build", "alpine:3.8"}},
			want: []string{
				"1.2.3-rc.1", "1.2.3-rc.1-alpine", "1.2.3-rc.1-alpine3", "1.2.3-rc.1-alpine3.8",
			},
		},
		{
			name:      "Pre-Release Root Version With Semver Required",
			buildArgs: &args{input: []string{"_:1.2.3-rc.1"}, requireSemver: true},
			want:      []string{"1.2.3-rc.1"},
		},
		{
			name:      "Pre-Release Root Version With Latest Addition",
			buildArgs: &args{input: []string{"_:1.2.3-rc.1"}},
			t:         Tuplip{AddLatest: true},
			want:      []string{"1.2.3-rc.1", "latest"},
		},
		{
			name:      "Pre-Release Dependency Version",
			buildArgs: &args{input: []string{"_:1.0", "go:1.2.3-rc.1"}},
			want:      []string{"go1.2.3-rc.1", "1-go1.2.3-rc.1", "1.0-go1.2.3-rc.1"},
		},
		{
			name:      "Pre-Release Dependency Version Without Hyphen",
			buildArgs: &args{input: []string{"_:1.0", "go:1.27rc1"}},
			want:      []string{"go1.27rc1", "1-go1.27rc1", "1.0-go1.27rc1"},
		},
		{
			name:      "Pre-Release Root Version Without Hyphen",
			buildArgs: &args{input: []string{"_:v3.15.0b2", "slim"}},
			want:      []string{"3.15.0b2", "3.15.0b2-slim"},
		},
		{
			name:      "Filter Pre-Release Dependency Version",
			buildArgs: &args{input: []string{"go:1.2.3-rc.1", "foo"}},
			t:         Tuplip{Filter: []string{"go", "foo"}},
			want:      []string{"foo-go1.2.3-rc.1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name+"_BuildFromReader", func(t *testing.T) {
			tt.t.Simulate = true
			src := strings.NewReader(strings.Join(tt.buildArgs.input, " "))
			got, err := collect(t, tt.t.FromReader(src, tt.buildArgs.sep).Build(tt.buildArgs.requireSemver))
			checkTags(t, got, err, tt.want, tt.wantErr)
		})
		t.Run(tt.name+"_PushFromSlice", func(t *testing.T) {
			args := tt.buildArgs
			if tt.pushArgs != nil {
				args = tt.pushArgs
			}
			tt.t.Simulate = true
			source := tt.t.FromSlice(args.input)
			source.Build(args.requireSemver)
			got, err := tagAndPush(t, source)
			checkTags(t, got, err, tt.want, tt.wantErr)
		})
	}
}

// tagAndPush adds the tag and the push stages to the source and runs it.
func tagAndPush(t *testing.T, source *TuplipSource) ([]string, error) {
	t.Helper()
	if _, err := source.Tag("source"); err != nil {
		t.Fatal(err)
	}
	stream, err := source.Push()
	if err != nil {
		t.Fatal(err)
	}
	return collect(t, stream)
}

func TestTuplipStream_FromReaderFailure(t *testing.T) {
	src := iotest.ErrReader(os.ErrClosed)
	if _, err := collect(t, new(Tuplip).FromReader(src, "").Build(false)); err == nil {
		t.Error("Tuplip.Build() ignores the error of its reader")
	}
}

func TestTuplipStream_FindFromReader(t *testing.T) {
	versions := remoteRepository(t, "library/alpine", "3", "3.8", "3.8.5", "3.9", "3.8.5-rc.1", "latest")
	repository := remoteRepository(t, "gofunky/git",
		"latest", "envload", "alpine3.8", "alpine3.8-envload", "2.18.0-alpine3.8-envload")
	tests := []struct {
		name       string
		repository string
		input      []string
		want       []string
		wantErr    bool
	}{
		{name: "Empty Repository", input: []string{""}, wantErr: true},
		{name: "Input No Match", repository: repository, input: []string{"unknown"}, wantErr: true},
		{name: "Simple Unary Tag", repository: repository, input: []string{"envload"}, want: []string{"envload"}},
		{
			name:       "Simple Binary Tag",
			repository: repository,
			input:      []string{"envload", "alpine:3.8"},
			want:       []string{"alpine3.8-envload"},
		},
		{
			name:       "Root Version",
			repository: repository,
			input:      []string{"envload", "alpine:3.8", "_:2.18.0"},
			want:       []string{"2.18.0-alpine3.8-envload"},
		},
		{name: "Most Precise Version", repository: versions, input: []string{"_:3.8"}, want: []string{"3.8"}},
		{name: "Full Version", repository: versions, input: []string{"_:3.8.5"}, want: []string{"3.8.5"}},
		{name: "Pre-Release", repository: versions, input: []string{"_:3.8.5-rc.1"}, want: []string{"3.8.5-rc.1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := new(Tuplip).FromReader(strings.NewReader(strings.Join(tt.input, " ")), " ")
			source.Repository = tt.repository
			got, err := collect(t, source.Find())
			checkTags(t, got, err, tt.want, tt.wantErr)
		})
	}
}

func TestTuplipStream_BuildFromFile(t *testing.T) {
	tests := []struct {
		name       string
		dockerfile string
		tags       string
	}{
		{"Without Repository", "../../test/WithoutRepository.Dockerfile", "../../test/tags_without_repository.txt"},
		{"With Repository", "../../test/WithRepository.Dockerfile", "../../test/tags_with_repository.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want, err := os.ReadFile(tt.tags)
			if err != nil {
				t.Fatal(err)
			}
			source, err := new(Tuplip).FromFile(tt.dockerfile, "")
			if err != nil {
				t.Fatal(err)
			}
			got, err := collect(t, source.Build(false))
			checkTags(t, got, err, strings.Fields(string(want)), false)
		})
	}
}

func TestTuplipStream_PushStraightFromSlice(t *testing.T) {
	type args struct {
		input []string
	}
	tests := []struct {
		name     string
		t        Tuplip
		pushArgs *args
		want     []string
		wantErr  bool
	}{
		{
			name:     "Empty Slice",
			pushArgs: &args{input: []string{}},
			want:     []string{},
		},
		{
			name:     "Empty Element",
			pushArgs: &args{input: []string{""}},
			want:     []string{},
		},
		{
			name:     "Simple Unary Tag",
			pushArgs: &args{input: []string{"alias"}},
			want:     []string{"alias"},
		},
		{
			name:     "Simple Binary Tag",
			pushArgs: &args{input: []string{"alias", "foo"}},
			want:     []string{"alias", "foo"},
		},
		{
			name:     "Simple Binary Tag With Versions",
			pushArgs: &args{input: []string{"alias", "foo:1.2.3"}},
			want:     []string{"alias", "foo1.2.3"},
		},
		{
			name:     "Simple Binary Tag With Versions",
			pushArgs: &args{input: []string{"alias", "foo1.2.3"}},
			want:     []string{"alias", "foo1.2.3"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.t.Simulate = true
			source := tt.t.FromSlice(tt.pushArgs.input)
			source.Straight()
			got, err := tagAndPush(t, source)
			checkTags(t, got, err, tt.want, tt.wantErr)
		})
	}
}

func TestTuplip_dockerFailure(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := new(TuplipSource{tuplip: &Tuplip{}}).docker(context.Background(), "version"); err == nil {
		t.Error("TuplipSource.docker() succeeds without docker")
	} else if !strings.Contains(err.Error(), exec.ErrNotFound.Error()) {
		t.Errorf("TuplipSource.docker() error = %v, want %v", err, exec.ErrNotFound)
	}
}

func TestTuplip_getTags(t *testing.T) {
	want := []string{"1.0", "1.0-alpine3.8"}
	tests := []struct {
		name       string
		repository string
		wantErr    bool
	}{
		{name: "Unknown Repository", repository: remoteRepository(t, "gofunky/other", want...) + "-unknown", wantErr: true},
		{name: "Invalid Repository Name", repository: "$%", wantErr: true},
		{name: "Empty Repository Name", wantErr: true},
		{name: "Unary Repository", repository: remoteRepository(t, "alpine", want...)},
		{name: "Binary Repository", repository: remoteRepository(t, "gofunky/git", want...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := &TuplipSource{Repository: tt.repository, tuplip: &Tuplip{}}
			tags, err := source.getTags(t.Context())
			got := slices.Sorted(slices.Values(tags))
			checkTags(t, got, err, want, tt.wantErr)
		})
	}
}
