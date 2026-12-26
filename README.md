# tuplip

[![Test](https://github.com/actions-fyi/tuplip/actions/workflows/go.yml/badge.svg)](https://github.com/actions-fyi/tuplip/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/actions-fyi/tuplip.svg)](https://pkg.go.dev/github.com/actions-fyi/tuplip)
[![GitHub License](https://img.shields.io/github/license/actions-fyi/tuplip.svg)](https://github.com/actions-fyi/tuplip/blob/main/LICENSE)

tuplip generates and checks Docker tags in a transparent and convention-forming way

<!-- toc -->

- [What tuplip can do for you](#what-tuplip-can-do-for-you)
- [Installation](#installation)
  * [Get the binary](#get-the-binary)
  * [Get the library](#get-the-library)
  * [Using Docker](#using-docker)
- [Using tuplip](#using-tuplip)
  * [Using the binary](#using-the-binary)
  * [Using the library](#using-the-library)
  * [Using Docker](#using-docker-1)
- [Commands](#commands)
  * [build](#build)
  * [tag](#tag)
  * [push](#push)
  * [find](#find)
- [Input](#input)
  * [Unversioned Alias Tag Vectors](#unversioned-alias-tag-vectors)
  * [Versioned Dependency Tag Vectors](#versioned-dependency-tag-vectors)
  * [Versioned Root Tag Vectors](#versioned-root-tag-vectors)
  * [Pre-Release Versions](#pre-release-versions)
- [Sources](#sources)
  * [From Standard Input](#from-standard-input)
  * [As Parameter](#as-parameter)
  * [From Dockerfile](#from-dockerfile)
- [Flags](#flags)
  * [exclude-major](#exclude-major)
  * [exclude-minor](#exclude-minor)
  * [exclude-base](#exclude-base)
  * [add-latest](#add-latest)
  * [exclusive-latest](#exclusive-latest)
  * [separator](#separator)
  * [root-version](#root-version)
  * [straight](#straight)
  * [filter](#filter)
  * [verbose](#verbose)

<!-- tocstop -->

## What tuplip can do for you

tuplip accepts three kinds of tag vectors (i.e., sub elements that define a tag) as the input,
namely (unversioned) alias vectors, (versioned) dependency vectors, and one (versioned) root vector.

The alias vector does not contain a version and is just passed as it. 
It can be used to identify a feature or a branch of the Docker image.

The dependency vector depicts the dependencies of the Docker image. All versioned sub layers, binaries, 
and imports of the image can be depicted with their regarding semantic version variants.
To let tuplip create all possible tuples for the semantic version of the dependency, 
pass the tag vector alias colon-separated from the version. For example, 
use 'alpine:3.8' to create the vector tuple 'alpine', 'alpine3',
and 'alpine3.8' that are then further combined with the other given input vectors.

Root vectors are similar to the dependency vectors but they don't contain the alias prefix. 
They are meant to be used for the core product that the Docker images represents. 
The root vector is always placed in front of the remaining elements. 
A root vector is defined by setting `_` as the version alias (e.g., as in `_:1.0.0`).

The tag vectors are fetched from the cli standard input by default, either line-separated or separated by the given
separator argument. Alternatively, in `fromFile`, a Dockerfile can be used instead of the standard input
to parse its FROM instructions as vectors.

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

The [releases](https://github.com/actions-fyi/tuplip/releases) also hold archives for Linux, Windows and Macs with Apple silicon. On other platforms, build it with Go 1.27 or later:

```bash
go install github.com/actions-fyi/tuplip/cmd/tuplip@latest
```

### Get the library

```bash
go get github.com/actions-fyi/tuplip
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
docker run --rm -i ghcr.io/actions-fyi/tuplip/tuplip build from tag _:1.0
```

#### Printed Tags

```bash
tag
1
1.0
1-tag
1.0-tag
```

## Commands

![Command Graph](./assets/img/command-graph.svg)

### build

`tuplip build` generates all possible tag representations that a given Docker image should receive.
A repository can be defined to be prefixed to the tags. Leave the argument out to use it without a repository. 
By default, all tags are printed line by line to the `stdout`. Errors are printed to the `stderr`.

```bash
sudo ~/go/bin/tuplip build to gofunky/ignore from tag _:1.0
```

#### Printed Tags

```bash
gofunky/ignore:tag
gofunky/ignore:1
gofunky/ignore:1.0
gofunky/ignore:1-tag
gofunky/ignore:1.0-tag
```

### tag

`tuplip tag` tags the given source image with all tags that the `build` command would generate.
A repository can be defined to be prefixed to the tags. Leave the argument out to use it without a repository. 
Docker needs to be installed. If you usually need `sudo` for the docker cli, also use `sudo` for `tuplip`.

```bash
sudo ~/go/bin/tuplip tag source-tag to gofunky/ignore from test _:0.0.1 -l
```

#### Processed Tags

```bash
gofunky/ignore:latest
gofunky/ignore:test
gofunky/ignore:0
gofunky/ignore:0.0
gofunky/ignore:0.0.1
gofunky/ignore:0-test
gofunky/ignore:0.0-test
gofunky/ignore:0.0.1-test
```

### push

`tuplip push` tags the given source image with all tags that the `build` command would generate,
and pushes them afterwards. Contrasted to `docker push org/repository`, this method ensures that only the intended
tags are pushed, and no accidentally pulled outdated ones with the same repository prefix.
Docker needs to be installed. If you usually need `sudo` for the docker cli, also use `sudo` for `tuplip`.
You need to be logged in to the Docker Hub for pushes (e.g., by calling `docker login`).

```bash
sudo ~/go/bin/tuplip push source-tag to gofunky/ignore from test _:0.0.2
```

#### Pushed Tags

```bash
gofunky/ignore:0
gofunky/ignore:0.0
gofunky/ignore:0.0.2
gofunky/ignore:test
gofunky/ignore:0-test
gofunky/ignore:0.0-test
gofunky/ignore:0.0.2-test
```

### find

`tuplip find` works vice versa. Projects with larger dependency graphs are difficult to track.
This command helps you to find the most appropriate tag given your required dependency versions.
It finds the tag matching as many of your given dependencies as possible with as little overhead as possible. 
If several tags match equally well, it prints the one with the most precise versions, e.g., `3.8` instead of `3`.
The Docker Hub repository to check can be any repository that follows the common convention.

#### Why it is necessary

If only few dependencies are defined, finding an appropriate image is no hassle.
However, the more vectors are given, the more possible variations in the vector order exist.
tuplip uses an alphabetical order (prioritizing root vectors), but other tags may use another order.
The `tuplip find` command not only checks the order, it also finds a suitable version variant. 

#### Examples

Let's assume we always want the latest git version but we require alpine 3.8.

```bash
tuplip find in gofunky/git from alpine:3.8
```

Then, the most appropriate image would be: 

```bash
alpine3.8
```

For those who are wondering now, why the output tag does not contain the version of git itself, the answer is that
according to a mostly-used Docker convention, all unmentioned dependencies implicitly equal the latest versions
since these images are always rebuilt. Only the versions explicitly defining an outdated dependency are not rebuilt
and preserve the defined versions.

Let's assume, we need git version 2.18.0 besides the given alpine version 3.8.

```bash
tuplip find in gofunky/git from _:2.18.0 alpine:3.8
```

Then, the most appropriate image would be: 

```bash
2.18.0-alpine3.8
```

## Input

### Unversioned Alias Tag Vectors

Unversioned alias tag vectors describe dependencies without versions or special build parameters that define a separate output portion.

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

### Versioned Dependency Tag Vectors

Versioned tag vectors describe dependencies with versions.
Given as such, the versions are altered and depicted in all their variants.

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

### Versioned Root Tag Vectors

A versioned root tag vector is used to depict the different version representations of the project itself.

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

Separate the tag vectors either by newlines or by spaces.

```bash
echo "something fancy" | tuplip build from stdin
```

### As Parameter

Separate the tag vectors by spaces.

```bash
tuplip build from something fancy
```

### From Dockerfile

#### Terminology

```Dockerfile
FROM org/image:tag as alias
```

#### Description

Define the tag vectors as `FROM` instructions in a Dockerfile.

```bash
tuplip find from file yourDockerfile
```

The advantage of using a Dockerfile is that you can use Dockerfile dependency update tools.
Instead of hard coding the Docker tags, you can let tuplip find the most appropriate one from
a Dockerfile in your project path. Once a pull request is created with an updated dependency
from a Docker repository, tuplip checks if the given image has an updated version.
Finally, you will have an immediate notification if dependencies are updated and if your
required Docker images have tags available that match them.   

```Dockerfile
FROM golang:1.11.4 as builder
FROM scratch as master
FROM gofunky/docker:18.09.0
ARG VERSION=2.4
ARG REPOSITORY=gofunky/ignore
```

The above Dockerfile shows an example. It could be a separate file just for version resolving.
Alternatively, one may also use an existing Dockerfile for a target image and build
the target tags from it. 

#### ARG Instructions

The `ARG` instruction that is called `VERSION` will be interpreted as the root tag vector version.
Alternatively, one may use the `--root-version`, or short `-r`, flag to override it.
If no root tag vector is required, simply remove the respective `ARG` instruction.
Everything after the first hyphen of a full version is its pre-release, e.g., `rc.1` in `1.0.0-rc.1`.

The target repository will be derived (e.g, the one to check using the `find` command)
from the `ARG` instruction that is called `REPOSITORY`.
If no target repository is required, simply remove the respective `ARG` instruction.

#### Versioned FROM Instructions

All `FROM` instructions that contain a tag or version will be interpreted as dependency tag vectors.
The `image` name (without the `org`) will be used as alias by default.
This derived alias can be overridden by setting `scratch` as `image` name and setting a custom `alias` (e.g., `FROM scratch:0.1 as dep`).

#### Unversioned FROM Instructions

All other `FROM` instructions that do not contain a tag or version will be interpreted as alias tag vectors.
The `image` name (without the `org`) will be used as alias by default.
This derived alias can be overridden by setting `scratch` as `image` name and setting a custom `alias` (e.g., `FROM scratch as alias`).

#### Multiple Vectors per Instruction

Transitive multi-vector-tagged image dependencies will be interpreted correctly.
That means, `FROM gofunky/golang:1.11.0-alpine3.8 as builder` for instance,
will return the vectors `golang:1.11.0` and `alpine:3.8`.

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

`--exclusive-latest` or `-e` makes the `latest` root tag vector version an exclusive tag if given.
This is especially useful for automated builds (e.g., Docker Hub builds) where the root tag vector version is passed from the build system.

#### Example

```bash
tuplip build from _:latest alias:1.2.3 --exclusive-latest
```

#### Result

```bash
latest
```

### separator

`--separator` sets a different tag vector separator when reading from standard input.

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

`--root-version` or `-r` overrides the root tag vector's version of the given Dockerfile.
It is available in the `from file` commands.

#### Example

```bash
tuplip build from file Dockerfile -f golang,docker,master -r 1.1.1 -m -i
```

#### Pushed Tags

```bash
docker-golang-master
docker-golang1.11.4-master
docker18.9.0-golang-master
docker18.9.0-golang1.11.4-master
1.1.1-docker-golang-master
1.1.1-docker18.9.0-golang1.11.4-master
1.1.1-docker18.9.0-golang-master
1.1.1-docker-golang1.11.4-master
```

### straight

`--straight` or `-s` lets tuplip use the input tags directly without any mixing.
It is available in the `tag` and `push` commands.

#### Example

```bash
tuplip push image to gofunky/ignore from foo goo -s
```

#### Pushed Tags

```bash
gofunky/ignore:foo
gofunky/ignore:goo
```

Notice that there is no `foo-goo` present since the given arguments are no tag vectors but simple input tags that are passed to docker.

### filter

`--filter` or `-f` excludes all tags without the given set of tag vectors from the output set.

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

### verbose

`--verbose` or `-v` enables descriptive logging to the stderr.
Nevertheless, stdout will only receive the output tags to ensure a strict separation that
doesn't hinder any post-processing.

#### Example

```bash
tuplip push image to gofunky/ignore from foo goo -s --verbose
```

#### StdErr

```bash
{"level":"info","message":"queueing read from slice"}
{"level":"info","message":"straight channel enabled"}
{"level":"info","message":"queueing tagging","source tag":"image"}
{"level":"info","message":"execute","args":"docker"}
{"level":"info","message":"queueing push"}
{"level":"info","message":"execute","args":"docker"}
{"level":"info","message":"execute","args":"docker tag image gofunky/ignore:foo"}
{"level":"info","message":"tagged","tag":"gofunky/ignore:foo"}
{"level":"info","message":"fetching tags for remote repository","repository":"gofunky/ignore"}
{"level":"info","message":"execute","args":"docker push gofunky/ignore:foo"}
{"level":"info","message":"pushed","tag":"gofunky/ignore:foo"}
{"level":"info","message":"execute","args":"docker tag image gofunky/ignore:goo"}
{"level":"info","message":"tagged","tag":"gofunky/ignore:goo"}
{"level":"info","message":"execute","args":"docker push gofunky/ignore:goo"}
{"level":"info","message":"pushed","tag":"gofunky/ignore:goo"}
```

#### StdOut

```bash
gofunky/ignore:foo
gofunky/ignore:goo
```
