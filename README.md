# tuplip

[![Test](https://github.com/actions-fyi/tuplip/actions/workflows/go.yml/badge.svg)](https://github.com/actions-fyi/tuplip/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/actions-fyi/tuplip.svg)](https://pkg.go.dev/github.com/actions-fyi/tuplip)
[![GitHub License](https://img.shields.io/github/license/actions-fyi/tuplip.svg)](https://github.com/actions-fyi/tuplip/blob/main/LICENSE)

tuplip generates every tag that a Docker image should have, always in the same order. It can also apply and push them, or find the matching tag of another image.

Give it the components of your image, such as its version and its base image:

```bash
tuplip build to ghcr.io/acme/app from _:1.2.3 alpine
```

It prints the tags line by line:

```bash
ghcr.io/acme/app:1
ghcr.io/acme/app:1.2
ghcr.io/acme/app:1.2.3
ghcr.io/acme/app:alpine
ghcr.io/acme/app:1-alpine
ghcr.io/acme/app:1.2-alpine
ghcr.io/acme/app:1.2.3-alpine
```

- [What tuplip can do for you](#what-tuplip-can-do-for-you)
- [Installation](#installation)
- [Using tuplip](#using-tuplip)
- [Commands](#commands): [build](#build), [tag](#tag), [push](#push), [find](#find)
- [Tag Components](#tag-components)
- [Sources](#sources)
- [Flags](#flags)

## What tuplip can do for you

Popular images have tags for each precision of their version and for each variant, e.g., `1`, `1.2`, `1.2.3`, and `1.2.3-alpine3.8`.
tuplip generates them from three kinds of tag components:

| Component | Example | Variants | Use it for |
|---|---|---|---|
| Product version | `_:1.2.3` | `1`, `1.2`, `1.2.3` | the version of what your image ships |
| Dependency | `alpine:3.8` | `alpine`, `alpine3`, `alpine3.8` | what your image builds on, with its version |
| Alias | `slim` | `slim` | a feature or a branch of your image |

The `_` stands in place of a name, because the product version is written without one. It always comes first in a tag.
tuplip then combines the variants of all components with each other.

## Installation

### Get the binary

On Debian and Ubuntu, install it from the apt repository:

```bash
sudo install -d -m 0755 /etc/apt/keyrings
sudo curl -fsSLo /etc/apt/keyrings/actions-fyi.asc https://apt.actions.fyi/actions-fyi.asc
echo 'deb [signed-by=/etc/apt/keyrings/actions-fyi.asc] https://apt.actions.fyi stable main' | sudo tee /etc/apt/sources.list.d/actions-fyi.list
sudo apt update && sudo apt install tuplip
```

On Windows, run the `.msi` from the [releases](https://github.com/actions-fyi/tuplip/releases), which also adds tuplip to the `PATH`.
The installer is signed. Windows may still warn about an unrecognized app because the file is new.
In that case, check the signature in the properties of the file, then choose "More info" and "Run anyway".

The [releases](https://github.com/actions-fyi/tuplip/releases) also hold archives for Linux, Windows and Macs with Apple silicon. On other platforms, build it with Go 1.27 or later:

```bash
go install github.com/actions-fyi/tuplip/cmd/tuplip@latest
```

To verify a download, follow [Verifying Releases](https://github.com/actions-fyi/.github/blob/main/SECURITY.md#verifying-releases).

### Get the library

```bash
go get github.com/actions-fyi/tuplip/pkg/tupliplib
```

### Using Docker

```bash
docker pull ghcr.io/actions-fyi/tuplip/tuplip
```

## Using tuplip

### Using the binary

```bash
echo "dep _:1.0.0" | tuplip build from stdin
```

### Using the library

The library returns typed [automi](https://github.com/vladimirvivien/automi) streams, which run once they are consumed.

```golang
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/actions-fyi/tuplip/pkg/tupliplib"
)

func main() {
	tuplip := tupliplib.Tuplip{AddLatest: true}
	stream := tuplip.FromSlice([]string{"_:1.0.0", "alpine:3.8"}).Build(false)
	for tag, err := range stream.All(context.Background()) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(tag)
	}
}
```

### Using Docker

```bash
docker run --rm ghcr.io/actions-fyi/tuplip/tuplip build from tag _:1.0
```

Add `-i` to read the tag components from the standard input.

#### Printed Tags

```bash
tag
1
1.0
1-tag
1.0-tag
```

### Using GitHub Actions

This repository is also a GitHub Action. It installs tuplip and runs `build`, `tag`, or `push`, on Linux, Windows, and Macs with Apple silicon.

[docker/build-push-action](https://github.com/docker/build-push-action) accepts one tag per line, so it can take the `tags` output of the action.
This workflow builds and pushes an image with all of its tags when a Git tag such as `v1.2.3` is pushed:

```yaml
on:
  push:
    tags: ["v*"]

jobs:
  image:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write
    steps:
      - id: tuplip
        uses: actions-fyi/tuplip@v0.6.0
        with:
          repository: ghcr.io/acme/app
          components: |
            _:${{ github.ref_name }}
            alpine
      - uses: docker/login-action@v4
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/build-push-action@v7
        with:
          push: true
          tags: ${{ steps.tuplip.outputs.tags }}
```

The leading `v` of the Git tag is left out of the image tags. A [pre-release](#pre-release-versions) such as `v1.3.0-rc.1` doesn't replace the tags of a stable release.

#### Tagging and pushing an existing image

`docker/build-push-action` builds with BuildKit, whose [support for Windows images](https://github.com/moby/buildkit/blob/master/docs/windows.md) is experimental.
The commands `tag` and `push` work with any image that is already on the runner, however it was built:

```yaml
jobs:
  image:
    runs-on: windows-2025
    permissions:
      contents: read
      packages: write
    steps:
      - uses: actions/checkout@v7
      - run: docker build --tag app .
      - uses: docker/login-action@v4
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: actions-fyi/tuplip@v0.6.0
        with:
          command: push
          source-image: app
          repository: ghcr.io/acme/app
          components: |
            _:${{ github.ref_name }}
            windowsservercore:ltsc2025
```

An image for several platforms can't be tagged this way, because Docker pushes only the one on the runner. Use the output of `build` for it.

#### Inputs

| Input | Description |
|---|---|
| `command` | `build` (default), `tag`, or `push` |
| `source-image` | The image on the runner that receives the tags. `tag` requires it. Without it, `push` expects that the image already has them. |
| `repository` | The image repository, e.g., `ghcr.io/acme/app` |
| `components` | The [tag components](#tag-components), one per line |
| `dockerfile` | A [Dockerfile](#from-dockerfile) to read the tag components from, instead of `components` |
| `root-version` | The product version, instead of the one in the Dockerfile |
| `add-latest`, `exclusive-latest`, `exclude-major`, `exclude-minor`, `exclude-base`, `check-semver`, `straight` | `true` sets the [flag](#flags) of the same name |
| `filter` | The value of the [filter](#filter) flag |

The output `tags` holds the tags, one per line. Later steps of the job can also call `tuplip` themselves, e.g., for `tuplip find`.

Each version of the action installs a fixed release of tuplip, and checks its SHA-256.
That release is older than the action itself. It's named in [action.yml](action.yml).

## Commands

![Command Graph](./assets/img/command-graph.svg)

### build

`tuplip build` generates all possible tag representations that a given Docker image should receive.
A repository can be defined to be prefixed to the tags. Leave the argument out to use it without a repository. 
By default, all tags are printed line by line to the `stdout`. Errors are printed to the `stderr`.

```bash
tuplip build to acme/app from tag _:1.0
```

#### Printed Tags

```bash
acme/app:tag
acme/app:1
acme/app:1.0
acme/app:1-tag
acme/app:1.0-tag
```

### tag

`tuplip tag` tags the given source image with all tags that the `build` command would generate.
A repository can be defined to be prefixed to the tags. Leave the argument out to use it without a repository. 
Docker needs to be installed. If you usually need `sudo` for the docker cli, also use `sudo` for `tuplip`.

```bash
tuplip tag source-tag to acme/app from test _:0.0.1 -l
```

The command prints nothing unless `--verbose` is given.

#### Processed Tags

```bash
acme/app:test
acme/app:0
acme/app:0.0
acme/app:0.0.1
acme/app:0-test
acme/app:0.0-test
acme/app:0.0.1-test
acme/app:latest
```

### push

`tuplip push` tags the given source image with all tags that the `build` command would generate,
and pushes them afterwards. Contrasted to `docker push org/repository`, this method ensures that only the intended
tags are pushed, and no accidentally pulled outdated ones with the same repository prefix.
Docker needs to be installed. If you usually need `sudo` for the docker cli, also use `sudo` for `tuplip`.
You need to be logged in to the registry (e.g., by calling `docker login` or `docker login ghcr.io`).

```bash
tuplip push source-tag to acme/app from test _:0.0.2
```

The command prints nothing unless `--verbose` is given.

#### Pushed Tags

```bash
acme/app:test
acme/app:0
acme/app:0.0
acme/app:0.0.2
acme/app:0-test
acme/app:0.0-test
acme/app:0.0.2-test
```

### find

`tuplip find` works vice versa. Projects with larger dependency graphs are difficult to track.
This command helps you to find the most appropriate tag given your required dependency versions.
It finds the tag matching as many of your given dependencies as possible with as little overhead as possible. 
If several tags match equally well, it prints the one with the most precise versions, e.g., `3.8` instead of `3`.
The repository to check can be on Docker Hub or in another registry (e.g., `ghcr.io/organization/repository`), as long as its tags follow the common convention.

#### Why it is necessary

If only few dependencies are defined, finding an appropriate image is no hassle.
However, the more components are given, the more possible variations in their order exist.
tuplip uses an alphabetical order (with the product version first), but other tags may use another order.
The `tuplip find` command not only checks the order, it also finds a suitable version variant. 

#### Examples

Let's assume we always want the latest Go version, but we require alpine 3.23.

```bash
tuplip find in golang from alpine:3.23
```

Then, the most appropriate tag would be:

```bash
alpine3.23
```

The tag doesn't contain the version of Go itself. By convention, a component that a tag leaves out is at its latest version,
since these images are always rebuilt.

Let's assume we need Go 1.27 besides alpine 3.23.

```bash
tuplip find in golang from _:1.27 alpine:3.23
```

Then, the most appropriate tag would be:

```bash
1.27-alpine3.23
```

## Tag Components

### Aliases

An alias has no version. It describes a feature, a branch, or a special build of the image.

#### Example

```bash
echo "something fancy" | tuplip build from stdin
```

#### Result

```bash
something
fancy
fancy-something
```

### Dependencies

A dependency has a name and a version. tuplip generates all variants of the version.

#### Example

```bash
echo "go:1.2.3" | tuplip build from stdin
```

#### Result

```bash
go
go1
go1.2
go1.2.3
```

### Product Version

The product version is the version of the project itself. Write `_` in place of the name.

#### Example

```bash
echo "_:1.0 dep" | tuplip build from stdin
```

#### Result

```bash
1
1.0
dep
1-dep
1.0-dep
```

### Pre-Release Versions

A pre-release version is not shortened, and it is part of every tag.
That way, a release candidate never replaces the tags of a stable release.
Only `--add-latest` still adds the `latest` tag.
This also applies to versions such as `1.27rc1` or `3.15.0b2`, which Go and Python use.

#### Example

```bash
echo "_:1.0.0-rc.1 dep" | tuplip build from stdin
```

#### Result

```bash
1.0.0-rc.1
1.0.0-rc.1-dep
```

## Sources

### From Standard Input

Separate the tag components either by newlines or by spaces.

```bash
echo "something fancy" | tuplip build from stdin
```

### As Parameter

Separate the tag components by spaces.

```bash
tuplip build from something fancy
```

### From Dockerfile

#### Terminology

```Dockerfile
FROM registry/org/image:tag@digest AS alias
```

#### Description

Define the tag components as `FROM` instructions in a Dockerfile.

```bash
tuplip find from file yourDockerfile
```

The advantage of using a Dockerfile is that dependency update tools such as Renovate and Dependabot can keep its versions up to date.
It can be a separate file just for resolving versions, or the Dockerfile of the image that you want to tag.

```Dockerfile
FROM golang:1.11.4 AS builder
FROM scratch AS master
FROM docker:18.09.0
ARG VERSION=2.4
ARG REPOSITORY=acme/app
```

#### ARG Instructions

The `ARG` instruction that is called `VERSION` will be interpreted as the product version.
Alternatively, one may use the `--root-version`, or short `-r`, flag to override it.
If no product version is required, simply remove the respective `ARG` instruction.
Everything after the first hyphen of a full version is its pre-release, e.g., `rc.1` in `1.0.0-rc.1`.

The target repository will be derived (e.g, the one to check using the `find` command)
from the `ARG` instruction that is called `REPOSITORY`.
If no target repository is required, simply remove the respective `ARG` instruction.

As in Docker, the values can be in quotes, and `ARG` instructions in front of the first `FROM` instruction are variables for all of them.
That means, `ARG GO=1.27` and `FROM golang:$GO` return the component `golang:1.27`. The notations `${GO}`, `${GO:-1.27}`, and `${GO:+1.27}` work as well.
The `--root-version` flag also changes the variable `VERSION`. Other build arguments can't be passed to tuplip, so these variables need a default value.

#### Versioned FROM Instructions

All `FROM` instructions that contain a tag or version will be interpreted as dependencies.
The `image` name (without the `registry` and the `org`) will be used as alias by default.
This derived alias can be overridden by setting `scratch` as `image` name and setting a custom `alias` (e.g., `FROM scratch:0.1 AS dep`).

#### Unversioned FROM Instructions

All other `FROM` instructions that do not contain a tag or version will be interpreted as aliases.
The `image` name (without the `registry` and the `org`) will be used as alias by default.
This derived alias can be overridden by setting `scratch` as `image` name and setting a custom `alias` (e.g., `FROM scratch AS alias`).

#### Platforms and Digests

The `--platform` flag and the digest of an image are left out. That means, `FROM --platform=linux/amd64 golang:1.27@sha256:... AS builder`
will return the component `golang:1.27`.

#### Multiple Components per Instruction

Images whose tag has several components will be interpreted correctly.
That means, `FROM golang:1.11.0-alpine3.8 AS builder` for instance,
will return the components `golang:1.11.0` and `alpine:3.8`.
A tag that starts with a name has no version of the image itself. That means, `FROM golang:alpine3.8` will return the components `golang` and `alpine:3.8`.

#### Ignored Instructions

Any `FROM` instructions that use an alias with the prefix `i__` (e.g., `i__builder`) will be ignored.

## Flags

### exclude-major

`--exclude-major` or `-m` excludes the major versions (e.g., `go1` for `go:1.2.3`) from the considered version variants.

#### Example

```bash
echo "go:1.2.3" | tuplip build from stdin --exclude-major
```

#### Result

```bash
go
go1.2
go1.2.3
```

### exclude-minor

`--exclude-minor` or `-i` excludes the minor versions (e.g., `go1.2` for `go:1.2.3`) from the considered version variants.

#### Example

```bash
echo "go:1.2.3" | tuplip build from stdin --exclude-minor
```

#### Result

```bash
go
go1
go1.2.3
```

### exclude-base

`--exclude-base` or `-b` excludes the base alias (e.g., `go` for `go:1.2.3`) from the considered variants.

#### Example

```bash
echo "go:1.2.3" | tuplip build from stdin --exclude-base
```

#### Result

```bash
go1
go1.2
go1.2.3
```

### add-latest

`--add-latest` or `-l` adds the `latest` tag to the output set.

#### Example

```bash
tuplip build from _:1.2.3 --add-latest
```

#### Result

```bash
1
1.2
1.2.3
latest
```

### exclusive-latest

`--exclusive-latest` or `-e` makes the `latest` product version an exclusive tag if given.
This is especially useful for automated builds where the product version is passed from the build system.

#### Example

```bash
tuplip build from _:latest alias:1.2.3 --exclusive-latest
```

#### Result

```bash
latest
```

### separator

`--separator` sets a different tag component separator when reading from standard input.

#### Example

```bash
echo "something; fancy" | tuplip build from stdin --separator=";"
```

#### Result

```bash
something
fancy
fancy-something
```

### root-version

`--root-version` or `-r` overrides the product version of the given Dockerfile.
It is available in the `from file` commands.

#### Example

```bash
tuplip build from file Dockerfile -f golang,docker,master -r 1.1.1 -m -i
```

#### Result

This is the result for the Dockerfile [above](#description).

```bash
acme/app:docker-golang-master
acme/app:docker-golang1.11.4-master
acme/app:docker18.9.0-golang-master
acme/app:docker18.9.0-golang1.11.4-master
acme/app:1.1.1-docker-golang-master
acme/app:1.1.1-docker-golang1.11.4-master
acme/app:1.1.1-docker18.9.0-golang-master
acme/app:1.1.1-docker18.9.0-golang1.11.4-master
```

### straight

`--straight` or `-s` lets tuplip use the input tags directly without any mixing.
It is available in the `tag` and `push` commands.

#### Example

```bash
tuplip push image to acme/app from foo goo -s
```

#### Pushed Tags

```bash
acme/app:foo
acme/app:goo
```

Notice that there is no `foo-goo` present since the given arguments are no tag components but simple input tags that are passed to docker.

### filter

`--filter` or `-f` excludes all tags without the given set of tag components from the output set.

#### Example

```bash
tuplip build from one two:0.1 three --filter one,two
```

#### Result

```bash
one-two
one-two0
one-two0.1
one-three-two
one-three-two0
one-three-two0.1
```

### check-semver

`--check-semver` or `-c` fails if a version doesn't have a major, minor, and patch number.
It is available in the `build`, `tag`, and `push` commands.

#### Example

```bash
tuplip build from _:1.0 --check-semver
```

#### StdErr

```bash
tuplip: error: the tag component '_:1.0' has an invalid version: No Major.Minor.Patch elements found
```

### verbose

`--verbose` or `-v` enables descriptive logging to the stderr.
Nevertheless, stdout will only receive the output tags to ensure a strict separation that
doesn't hinder any post-processing.

#### Example

```bash
tuplip push image to acme/app from foo goo -s --verbose
```

#### StdErr

```bash
{"level":"info","message":"queueing read from slice"}
{"level":"info","message":"straight channel enabled"}
{"level":"info","message":"queueing tagging","source tag":"image"}
{"level":"info","message":"execute","args":"docker"}
{"level":"info","message":"queueing push"}
{"level":"info","message":"execute","args":"docker"}
{"level":"info","message":"execute","args":"docker tag image acme/app:foo"}
{"level":"info","message":"tagged","tag":"acme/app:foo"}
{"level":"info","message":"fetching tags for remote repository","repository":"acme/app"}
{"level":"info","message":"execute","args":"docker push acme/app:foo"}
{"level":"info","message":"pushed","tag":"acme/app:foo"}
{"level":"info","message":"execute","args":"docker tag image acme/app:goo"}
{"level":"info","message":"tagged","tag":"acme/app:goo"}
{"level":"info","message":"execute","args":"docker push acme/app:goo"}
{"level":"info","message":"pushed","tag":"acme/app:goo"}
```

#### StdOut

```bash
acme/app:foo
acme/app:goo
```
