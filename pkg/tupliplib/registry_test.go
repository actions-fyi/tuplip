package tupliplib

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/docker/cli/cli/config"
	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

// privateRegistry starts a registry that requires credentials, provides them as Docker configuration, and returns its
// address.
func privateRegistry(t *testing.T) string {
	t.Helper()
	handler := registry.New()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, password, _ := r.BasicAuth(); user != "me" || password != "secret" {
			w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	host := strings.TrimPrefix(server.URL, "http://")
	home := t.TempDir()
	directory := filepath.Join(home, ".docker")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	content := `{"auths":{"` + host + `":{"username":"me","password":"secret"}}}`
	if err := os.WriteFile(filepath.Join(directory, config.ConfigFileName), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("DOCKER_CONFIG", directory)
	return host
}

func TestTuplipSource_TagIn(t *testing.T) {
	host := privateRegistry(t)
	auth := remote.WithAuthFromKeychain(authn.DefaultKeychain)
	// The image has several platforms.
	image, err := random.Index(64, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := image.Digest()
	if err != nil {
		t.Fatal(err)
	}
	ref, err := name.ParseReference(host + "/me/app:sha")
	if err != nil {
		t.Fatal(err)
	}
	if err := remote.WriteIndex(ref, image, auth); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name       string
		source     string
		repository string
		want       string
		wantErr    bool
		wantRunErr bool
	}{
		{name: "Same Repository", source: "/me/app:sha", want: "/me/app"},
		{name: "Digest", source: "/me/app@" + digest.String(), want: "/me/app"},
		{name: "Other Repository", source: "/me/app:sha", repository: "/me/other", want: "/me/other"},
		{name: "Missing Image", source: "/me/app:missing", wantRunErr: true},
		{name: "Invalid Image", source: "/me/$%", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := new(Tuplip).FromSlice([]string{"foo", "goo"})
			if tt.repository != "" {
				source.Repository = host + tt.repository
			}
			source.Straight()
			stream, err := source.TagIn(host + tt.source)
			if (err != nil) != tt.wantErr {
				t.Fatalf("TuplipSource.TagIn() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			got, err := collect(t, stream)
			want := []string{host + tt.want + ":foo", host + tt.want + ":goo"}
			checkTags(t, got, err, want, tt.wantRunErr)
			if tt.wantRunErr {
				return
			}
			for _, tag := range want {
				ref, err := name.ParseReference(tag)
				if err != nil {
					t.Fatal(err)
				}
				descriptor, err := remote.Head(ref, auth)
				if err != nil {
					t.Fatal(err)
				}
				if descriptor.Digest != digest {
					t.Errorf("%s = %v, want %v", tag, descriptor.Digest, digest)
				}
			}
		})
	}
}

func TestTuplipSource_Find_private(t *testing.T) {
	repository := privateRegistry(t) + "/me/app"
	ref, err := name.ParseReference(repository + ":1.2-slim")
	if err != nil {
		t.Fatal(err)
	}
	if err := remote.Write(ref, empty.Image, remote.WithAuthFromKeychain(authn.DefaultKeychain)); err != nil {
		t.Fatal(err)
	}
	source := new(Tuplip).FromSlice([]string{"_:1.2", "slim"})
	source.Repository = repository
	got, err := collect(t, source.Find())
	checkTags(t, got, err, []string{"1.2-slim"}, false)
}
