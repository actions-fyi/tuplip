package tupliplib

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/docker/cli/cli/config"
	"github.com/docker/cli/cli/context/docker"
	"github.com/docker/cli/cli/context/store"
	"github.com/moby/moby/api/types/registry"
)

// dockerConfig lets the Docker configuration consist of the given content only.
func dockerConfig(t *testing.T, content string) {
	t.Helper()
	previous, directory := config.Dir(), t.TempDir()
	config.SetDir(directory)
	t.Cleanup(func() { config.SetDir(previous) })
	if err := os.WriteFile(filepath.Join(directory, config.ConfigFileName), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, variable := range []string{
		"DOCKER_HOST", "DOCKER_CONTEXT", "DOCKER_TLS", "DOCKER_TLS_VERIFY", "DOCKER_CERT_PATH", "DOCKER_API_VERSION",
		"DOCKER_AUTH_CONFIG",
	} {
		t.Setenv(variable, "")
	}
}

// dockerDaemon is a fake of the Docker daemon that records the requests for images.
type dockerDaemon struct {
	requests []string
	auth     registry.AuthConfig
	// pushOutput is the response of push requests.
	pushOutput string
}

// ServeHTTP implements http.Handler.
func (d *dockerDaemon) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Api-Version", "1.50")
	_, path, isImage := strings.Cut(r.URL.Path, "/images/")
	if !isImage {
		return
	}
	d.requests = append(d.requests, path+"?"+r.URL.RawQuery)
	switch {
	case strings.HasPrefix(path, "missing/"):
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"message":"No such image: missing:latest"}`)
	case strings.HasSuffix(path, "/tag"):
		w.WriteHeader(http.StatusCreated)
	default:
		header, _ := base64.URLEncoding.DecodeString(r.Header.Get(registry.AuthHeader))
		_ = json.Unmarshal(header, &d.auth)
		_, _ = io.WriteString(w, d.pushOutput)
	}
}

// start serves the daemon and returns its address.
func (d *dockerDaemon) start(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(d)
	t.Cleanup(server.Close)
	return strings.Replace(server.URL, "http://", "tcp://", 1)
}

func TestTuplipSource_docker(t *testing.T) {
	credentials := base64.StdEncoding.EncodeToString([]byte("me:secret"))
	tests := []struct {
		name         string
		source       string
		pushOutput   string
		wantErr      string
		wantRequests []string
	}{
		{
			name:         "Tag And Push",
			source:       "source",
			pushOutput:   `{"status":"Pushed"}`,
			wantRequests: []string{"source/tag?repo=%s%%2Fme%%2Fapp&tag=foo", "%s/me/app/push?tag=foo"},
		},
		{
			name:         "Missing Source Image",
			source:       "missing",
			wantErr:      "No such image: missing:latest",
			wantRequests: []string{"missing/tag?repo=%s%%2Fme%%2Fapp&tag=foo"},
		},
		{
			name:         "Failure During Push",
			source:       "source",
			pushOutput:   `{"status":"Preparing"}` + "\n" + `{"errorDetail":{"message":"denied"},"error":"denied"}`,
			wantErr:      "denied",
			wantRequests: []string{"source/tag?repo=%s%%2Fme%%2Fapp&tag=foo", "%s/me/app/push?tag=foo"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The registry only answers the request for the existing tags.
			repository := remoteRepository(t, "me/app", "foo")
			host, _, _ := strings.Cut(repository, RepositorySeparator)
			dockerConfig(t, `{"auths":{"`+host+`":{"auth":"`+credentials+`"}}}`)
			daemon := &dockerDaemon{pushOutput: tt.pushOutput}
			t.Setenv("DOCKER_HOST", daemon.start(t))
			// The docker CLI must not be necessary.
			t.Setenv("PATH", t.TempDir())

			source := new(Tuplip).FromSlice([]string{"foo"})
			source.Repository = repository
			source.Straight()
			if _, err := source.Tag(tt.source); err != nil {
				t.Fatal(err)
			}
			stream, err := source.Push()
			if err != nil {
				t.Fatal(err)
			}
			got, err := collect(t, stream)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error = %v, want %v", err, tt.wantErr)
				}
			} else {
				checkTags(t, got, err, []string{repository + ":foo"}, false)
				if daemon.auth.Username != "me" || daemon.auth.Password != "secret" {
					t.Errorf("credentials = %+v", daemon.auth)
				}
			}
			var want []string
			for _, request := range tt.wantRequests {
				escaped := host
				if strings.Contains(request, "repo=") {
					escaped = strings.Replace(host, ":", "%3A", 1)
				}
				want = append(want, strings.ReplaceAll(strings.Replace(request, "%s", escaped, 1), "%%", "%"))
			}
			if !slices.Equal(daemon.requests, want) {
				t.Errorf("requests = %q, want %q", daemon.requests, want)
			}
		})
	}
}

func TestTuplipSource_dockerUnreachable(t *testing.T) {
	dockerConfig(t, `{}`)
	t.Setenv("DOCKER_HOST", "unix://"+filepath.Join(t.TempDir(), "docker.sock"))
	source := new(Tuplip).FromSlice([]string{"foo"})
	source.Straight()
	stream, err := source.Tag("source")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := collect(t, stream); err == nil {
		t.Error("TuplipSource.Tag() succeeds without a Docker daemon")
	}
}

func TestDockerEndpoint(t *testing.T) {
	tests := []struct {
		name        string
		config      string
		environment map[string]string
		want        string
		wantErr     bool
	}{
		{name: "Default", config: `{}`, want: "unix:///var/run/docker.sock"},
		{name: "Selected Context", config: `{"currentContext":"custom"}`, want: "tcp://custom:2375"},
		{
			name:        "Context Variable",
			config:      `{"currentContext":"unknown"}`,
			environment: map[string]string{"DOCKER_CONTEXT": "custom"},
			want:        "tcp://custom:2375",
		},
		{
			name:        "Host Variable",
			config:      `{"currentContext":"unknown"}`,
			environment: map[string]string{"DOCKER_HOST": "tcp://host:1234", "DOCKER_CONTEXT": "unknown"},
			want:        "tcp://host:1234",
		},
		{name: "Unknown Context", config: `{"currentContext":"unknown"}`, wantErr: true},
		{
			name:        "Missing Certificate Authority",
			config:      `{}`,
			environment: map[string]string{"DOCKER_HOST": "tcp://host:2376", "DOCKER_TLS_VERIFY": "1"},
			wantErr:     true,
		},
		{name: "Invalid Host", config: `{}`, environment: map[string]string{"DOCKER_HOST": "ftp://host"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dockerConfig(t, tt.config)
			for variable, value := range tt.environment {
				t.Setenv(variable, value)
			}
			contexts := store.New(config.ContextStoreDir(), store.NewConfig(
				func() any { return &map[string]any{} },
				store.EndpointTypeGetter(docker.DockerEndpoint, func() any { return &docker.EndpointMeta{} }),
			))
			err := contexts.CreateOrUpdate(store.Metadata{
				Name:      "custom",
				Endpoints: map[string]any{docker.DockerEndpoint: docker.EndpointMeta{Host: "tcp://custom:2375"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := config.Load("")
			if err != nil {
				t.Fatal(err)
			}
			endpoint, err := dockerEndpoint(cfg)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dockerEndpoint() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && endpoint.Host != tt.want {
				t.Errorf("dockerEndpoint() = %v, want %v", endpoint.Host, tt.want)
			}
		})
	}
}

func TestDockerClient_registryAuth(t *testing.T) {
	// `docker login` stores the credentials of Docker Hub under the address of its index.
	dockerConfig(t, `{"auths":{"https://index.docker.io/v1/":{"auth":"`+
		base64.StdEncoding.EncodeToString([]byte("me:secret"))+`"}}}`)
	client, err := newDockerClient()
	if err != nil {
		t.Fatal(err)
	}
	for image, want := range map[string]string{
		"acme/app:tag": "me", "docker.io/acme/app:tag": "me", "alpine": "me", "ghcr.io/acme/app:tag": "",
	} {
		encoded, err := client.registryAuth(image)
		if err != nil {
			t.Fatal(err)
		}
		content, err := base64.URLEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatal(err)
		}
		var auth registry.AuthConfig
		if err := json.Unmarshal(content, &auth); err != nil {
			t.Fatal(err)
		}
		if auth.Username != want {
			t.Errorf("credentials of %s = %q, want %q", image, auth.Username, want)
		}
	}
}
