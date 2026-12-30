package tupliplib

import (
	"context"
	"fmt"
	"sync"

	"github.com/distribution/reference"
	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

// registryTagger adds tags to an image that is already in a registry.
type registryTagger struct {
	source name.Reference
	pusher *remote.Pusher
	// fetch reads the manifest of the source image once, so that all tags receive the same image.
	fetch func() (*remote.Descriptor, error)
}

// newRegistryTagger creates a tagger for the given source image. It uses the credentials stored by `docker login`.
func newRegistryTagger(ctx context.Context, source name.Reference) (*registryTagger, error) {
	options := []remote.Option{remote.WithContext(ctx), remote.WithAuthFromKeychain(authn.DefaultKeychain)}
	pusher, err := remote.NewPusher(options...)
	if err != nil {
		return nil, err
	}
	return &registryTagger{
		source: source,
		pusher: pusher,
		fetch: sync.OnceValues(func() (*remote.Descriptor, error) {
			return remote.Get(source, options...)
		}),
	}, nil
}

// tag adds the target tag to the source image. The image is copied if the target is in another repository.
func (r *registryTagger) tag(ctx context.Context, target string) error {
	targetTag, err := name.NewTag(target)
	if err != nil {
		return err
	}
	image, err := r.fetch()
	if err != nil {
		return fmt.Errorf("reading %s: %w", r.source, err)
	}
	write := r.pusher.Push
	if targetTag.Context() == r.source.Context() {
		write = r.pusher.Put
	}
	if err := write(ctx, targetTag, image); err != nil {
		return fmt.Errorf("tagging %s as %s: %w", r.source, target, err)
	}
	return nil
}

// repositoryOf returns the repository of the given image in its short form, e.g., `acme/app` for `acme/app:tag`.
func repositoryOf(image string) (string, error) {
	ref, err := reference.ParseNormalizedNamed(image)
	if err != nil {
		return "", err
	}
	return reference.FamiliarName(ref), nil
}

// registryTag tags the source image in its registry with all inputTags.
func (s *TuplipSource) registryTag(source name.Reference) func(ctx context.Context, inputTag string) error {
	var tagger *registryTagger
	return func(ctx context.Context, inputTag string) (err error) {
		logger.Info("tagging in registry", "source tag", source.String(), "tag", inputTag)
		if !s.tuplip.Simulate {
			if tagger == nil {
				if tagger, err = newRegistryTagger(ctx, source); err != nil {
					return err
				}
			}
			if err = tagger.tag(ctx, inputTag); err != nil {
				return err
			}
		}
		logger.Info("tagged", "tag", inputTag)
		return nil
	}
}
