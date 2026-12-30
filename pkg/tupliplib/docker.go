package tupliplib

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/distribution/reference"
	"github.com/docker/cli/cli/config"
	"github.com/docker/cli/cli/config/configfile"
	dockercontext "github.com/docker/cli/cli/context"
	"github.com/docker/cli/cli/context/docker"
	"github.com/docker/cli/cli/context/store"
	"github.com/docker/cli/opts"
	"github.com/moby/moby/api/pkg/authconfig"
	"github.com/moby/moby/api/types/registry"
	"github.com/moby/moby/client"
)

const (
	// dockerContextVariable is the environment variable that selects a Docker context.
	dockerContextVariable = "DOCKER_CONTEXT"

	// dockerTLSVariable is the environment variable that enables TLS without verifying the daemon.
	dockerTLSVariable = "DOCKER_TLS"

	// dockerDefaultContext is the name of the Docker context that stands for the environment variables.
	dockerDefaultContext = "default"
)

// dockerClient sends requests to the Docker daemon. It finds the daemon and the credentials of the registries like the
// docker CLI, but doesn't need it.
type dockerClient struct {
	api    *client.Client
	config *configfile.ConfigFile
}

// newDockerClient creates a client from the environment and the configuration of the docker CLI.
func newDockerClient() (*dockerClient, error) {
	cfg, err := config.Load("")
	if err != nil {
		return nil, err
	}
	endpoint, err := dockerEndpoint(cfg)
	if err != nil {
		return nil, fmt.Errorf("finding the Docker daemon: %w", err)
	}
	options, err := endpoint.ClientOpts()
	if err != nil {
		return nil, fmt.Errorf("finding the Docker daemon: %w", err)
	}
	if len(cfg.HTTPHeaders) > 0 {
		options = append(options, client.WithHTTPHeaders(cfg.HTTPHeaders))
	}
	api, err := client.New(options...)
	if err != nil {
		return nil, err
	}
	return &dockerClient{api: api, config: cfg}, nil
}

// dockerEndpoint determines the address of the Docker daemon in the same order as the docker CLI:
// DOCKER_HOST, DOCKER_CONTEXT, the context selected by `docker context use`, and the default address.
func dockerEndpoint(cfg *configfile.ConfigFile) (docker.Endpoint, error) {
	contextName := dockerDefaultContext
	if os.Getenv(client.EnvOverrideHost) == "" {
		contextName = cmp.Or(os.Getenv(dockerContextVariable), cfg.CurrentContext, dockerDefaultContext)
	}
	if contextName == dockerDefaultContext {
		return defaultDockerEndpoint()
	}
	contexts := store.New(config.ContextStoreDir(), store.NewConfig(
		func() any { return &map[string]any{} },
		store.EndpointTypeGetter(docker.DockerEndpoint, func() any { return &docker.EndpointMeta{} }),
	))
	metadata, err := contexts.GetMetadata(contextName)
	if err != nil {
		return docker.Endpoint{}, err
	}
	endpoint, err := docker.EndpointFromContext(metadata)
	if err != nil {
		return docker.Endpoint{}, err
	}
	return docker.WithTLSData(contexts, contextName, endpoint)
}

// defaultDockerEndpoint reads the address of the Docker daemon and its TLS certificates from the environment.
func defaultDockerEndpoint() (endpoint docker.Endpoint, err error) {
	verify := os.Getenv(client.EnvTLSVerify) != ""
	withTLS := verify || os.Getenv(dockerTLSVariable) != ""
	endpoint.Host, err = opts.ParseHost(withTLS, os.Getenv(client.EnvOverrideHost))
	if err != nil || !withTLS {
		return endpoint, err
	}
	endpoint.SkipTLSVerify = !verify
	directory := cmp.Or(os.Getenv(client.EnvOverrideCertPath), config.Dir())
	certificate, key := filepath.Join(directory, "cert.pem"), filepath.Join(directory, "key.pem")
	// The client certificate is optional.
	if _, statErr := os.Stat(certificate); os.IsNotExist(statErr) {
		certificate = ""
	}
	if _, statErr := os.Stat(key); os.IsNotExist(statErr) {
		key = ""
	}
	endpoint.TLSData, err = dockercontext.TLSDataFromFiles(filepath.Join(directory, "ca.pem"), certificate, key)
	return endpoint, err
}

// tag adds the target tag to the local source image.
func (d *dockerClient) tag(ctx context.Context, source string, target string) error {
	if _, err := d.api.ImageTag(ctx, client.ImageTagOptions{Source: source, Target: target}); err != nil {
		return fmt.Errorf("tagging %s as %s: %w", source, target, err)
	}
	return nil
}

// push uploads the local image with the given tag to its registry and waits until it is done.
func (d *dockerClient) push(ctx context.Context, target string) error {
	auth, err := d.registryAuth(target)
	if err != nil {
		return fmt.Errorf("pushing %s: %w", target, err)
	}
	response, err := d.api.ImagePush(ctx, target, client.ImagePushOptions{RegistryAuth: auth})
	if err != nil {
		return fmt.Errorf("pushing %s: %w", target, err)
	}
	if err := response.Wait(ctx); err != nil {
		return fmt.Errorf("pushing %s: %w", target, err)
	}
	return nil
}

// registryAuth returns the encoded credentials that `docker login` stored for the registry of the given image.
func (d *dockerClient) registryAuth(image string) (string, error) {
	ref, err := reference.ParseNormalizedNamed(image)
	if err != nil {
		return "", err
	}
	auth, err := d.config.GetAuthConfig(reference.Domain(ref))
	if err != nil {
		return "", err
	}
	return authconfig.Encode(registry.AuthConfig{
		Username:      auth.Username,
		Password:      auth.Password,
		ServerAddress: auth.ServerAddress,
		Auth:          auth.Auth,
		IdentityToken: auth.IdentityToken,
		RegistryToken: auth.RegistryToken,
	})
}
