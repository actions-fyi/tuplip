package tupliplib

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestTuplip_nonEmpty(t *testing.T) {
	type args struct {
		input string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "Empty String",
			args: args{""},
			want: false,
		},
		{
			name: "Nonempty String",
			args: args{"foo"},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nonEmpty(tt.args.input); got != tt.want {
				t.Errorf("Tuplip.nonEmpty() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_distinct(t *testing.T) {
	foo, boo := newTagSet("foo", "foo1"), newTagSet("boo")
	got := distinct([]tagSet{foo, boo, newTagSet("foo1", "foo"), newTagSet(), newTagSet("foo")})
	want := []tagSet{foo, boo, newTagSet("foo")}
	if !cmp.Equal(got, want) {
		t.Errorf("distinct() = %v, want %v", got, want)
	}
}

func Test_bestMatch(t *testing.T) {
	alpine := newTagSet("alpine", "alpine3", "alpine3.8")
	root := newTagSet("2", "2.18", "2.18.0")
	tests := []struct {
		name    string
		tags    []string
		vectors []tagSet
		want    string
		wantErr bool
	}{
		{name: "No Remote Tags", vectors: []tagSet{alpine}, wantErr: true},
		{name: "Not Found", tags: []string{"tag"}, vectors: []tagSet{alpine}, wantErr: true},
		{name: "One Of Two Not Found", tags: []string{"alpine"}, vectors: []tagSet{alpine, root}, wantErr: true},
		{name: "Most Precise", tags: []string{"2", "2.18", "2.18.0", "2.18.1"}, vectors: []tagSet{root}, want: "2.18.0"},
		{name: "Next Precise", tags: []string{"2", "2.18", "2.18.1"}, vectors: []tagSet{root}, want: "2.18"},
		{name: "Less Overhead", tags: []string{"2.18", "2.18.0-foo"}, vectors: []tagSet{root}, want: "2.18"},
		{
			name:    "Most Precise Of All Vectors",
			tags:    []string{"2-alpine", "2-alpine3.8", "2.18.0-alpine", "2.18.0-alpine3.8", "2.18.0", "alpine3.8"},
			vectors: []tagSet{root, alpine},
			want:    "2.18.0-alpine3.8",
		},
		{
			name:    "Other Order",
			tags:    []string{"alpine3.8", "alpine3.8-2.18.0", "alpine-2"},
			vectors: []tagSet{root, alpine},
			want:    "alpine3.8-2.18.0",
		},
		{
			name:    "More Vectors Before Less Overhead",
			tags:    []string{"alpine3.8", "2.18.0", "2-alpine-foo"},
			vectors: []tagSet{alpine, root},
			want:    "2-alpine-foo",
		},
		{
			name:    "Pre-Release",
			tags:    []string{"2.18.0", "2.18.0-rc.1", "2.18.0-rc.1-alpine3.8"},
			vectors: []tagSet{newTagSet("2.18.0-rc.1")},
			want:    "2.18.0-rc.1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := bestMatch(tt.tags, tt.vectors)
			if (err != nil) != tt.wantErr {
				t.Fatalf("bestMatch() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("bestMatch() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_markRootInstruction(t *testing.T) {
	type args struct {
		lines []string
	}
	tests := []struct {
		name           string
		args           args
		wantRepository string
		wantErr        bool
	}{
		{
			name:    "Empty",
			wantErr: true,
		},
		{
			name:    "Missing Vectors",
			wantErr: true,
			args:    args{lines: []string{"", "ARG", "NOFROM"}},
		},
		{
			name: "Only ARGs",
			args: args{lines: []string{
				"ARG REPOSITORY=gofunky/docker",
				"ARG VERSION=1.2.3",
			}},
			wantRepository: "gofunky/docker",
		},
		{
			name: "Only FROMs",
			args: args{
				lines: []string{
					"FROM scratch as master",
					"ARG Other",
					"FROM gofunky/docker:1.2.3 as goo",
				},
			},
			wantRepository: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRepository, err := findRepository(tt.args.lines)
			if (err != nil) != tt.wantErr {
				t.Errorf("findRepository() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotRepository != tt.wantRepository {
				t.Errorf("findRepository() gotRepository = %v, want %v", gotRepository, tt.wantRepository)
			}
		})
	}
}

func Test_toTagVector(t *testing.T) {
	type args struct {
		inst string
	}
	tests := []struct {
		name       string
		args       args
		wantVector []string
	}{
		{
			name:       "Scratch Repo",
			args:       args{"FROM scratch"},
			wantVector: []string{},
		},
		{
			name:       "Unary Repo",
			args:       args{"FROM docker"},
			wantVector: []string{"docker"},
		},
		{
			name:       "Binary Repo",
			args:       args{"FROM gofunky/git"},
			wantVector: []string{"git"},
		},
		{
			name:       "Unary Repo With Alias",
			args:       args{"FROM scratch as goo"},
			wantVector: []string{"goo"},
		},
		{
			name:       "Binary Repo With Alias",
			args:       args{"FROM gofunky/git as goo"},
			wantVector: []string{"git"},
		},
		{
			name:       "Binary Repo With Alias And Version",
			args:       args{"FROM gofunky/git:1.2.3 as goo"},
			wantVector: []string{"git:1.2.3"},
		},
		{
			name:       "Binary Repo With Version",
			args:       args{"FROM gofunky/git:1.2.3"},
			wantVector: []string{"git:1.2.3"},
		},
		{
			name:       "Wildcard Repo With Version",
			args:       args{"FROM _:1.2.3"},
			wantVector: []string{"_:1.2.3"},
		},
		{
			name:       "Wildcard Repo With Pre-Release Version",
			args:       args{"FROM _:1.2.3-rc.1"},
			wantVector: []string{"_:1.2.3-rc.1"},
		},
		{
			name:       "Wildcard Repo With Short Version And Another Vector",
			args:       args{"FROM _:1.2-alpine3.8"},
			wantVector: []string{"_:1.2", "alpine:3.8"},
		},
		{
			name:       "Scratch Repo With Version",
			args:       args{"FROM scratch:1.2.3"},
			wantVector: []string{"scratch:1.2.3"},
		},
		{
			name:       "Scratch Repo With Version And Alias",
			args:       args{"FROM scratch:1.2.3 as foo"},
			wantVector: []string{"foo:1.2.3"},
		},
		{
			name:       "Two Tag Vectors per Instruction",
			args:       args{"FROM gofunky/golang:1.11.0-alpine3.8 as builder"},
			wantVector: []string{"golang:1.11.0", "alpine:3.8"},
		},
		{
			name:       "Multiple Tag Vectors per Instruction",
			args:       args{"FROM gofunky/golang:1.11.0-alpine3.8-master"},
			wantVector: []string{"golang:1.11.0", "alpine:3.8", "master"},
		},
		{
			name:       "Alias In Capital Letters",
			args:       args{"FROM golang:1.27.5 AS builder"},
			wantVector: []string{"golang:1.27.5"},
		},
		{
			name:       "Scratch Repo With Alias In Capital Letters",
			args:       args{"FROM scratch AS goo"},
			wantVector: []string{"goo"},
		},
		{
			name:       "Ignored Alias In Capital Letters",
			args:       args{"FROM golang:1.27.5 AS i__builder"},
			wantVector: []string{},
		},
		{
			name:       "Several Spaces",
			args:       args{"FROM  golang:1.27.5   AS   builder "},
			wantVector: []string{"golang:1.27.5"},
		},
		{
			name:       "Platform",
			args:       args{"FROM --platform=$BUILDPLATFORM golang:1.27.5 AS builder"},
			wantVector: []string{"golang:1.27.5"},
		},
		{
			name:       "Scratch Repo With Platform",
			args:       args{"FROM --platform=linux/amd64 scratch"},
			wantVector: []string{},
		},
		{
			name:       "Registry",
			args:       args{"FROM ghcr.io/foo/bar:1.2"},
			wantVector: []string{"bar:1.2"},
		},
		{
			name:       "Registry With Nested Repo",
			args:       args{"FROM ghcr.io/foo/bar/goo:1.2"},
			wantVector: []string{"goo:1.2"},
		},
		{
			name:       "Registry With Port",
			args:       args{"FROM localhost:5000/foo:1.2"},
			wantVector: []string{"foo:1.2"},
		},
		{
			name:       "Registry With Port And Without Version",
			args:       args{"FROM localhost:5000/foo"},
			wantVector: []string{"foo"},
		},
		{
			name:       "Digest",
			args:       args{"FROM golang@sha256:0000000000000000000000000000000000000000000000000000000000000000"},
			wantVector: []string{"golang"},
		},
		{
			name:       "Version And Digest",
			args:       args{"FROM golang:1.27.5-alpine3.23@sha256:0000000000000000000000000000000000000000000000000000000000000000 AS builder"},
			wantVector: []string{"golang:1.27.5", "alpine:3.23"},
		},
		{
			name:       "All At Once",
			args:       args{"FROM --platform=linux/amd64 localhost:5000/foo/bar:1.2-goo@sha256:0000000000000000000000000000000000000000000000000000000000000000 AS builder"},
			wantVector: []string{"bar:1.2", "goo"},
		},
		{
			name:       "Name Instead Of Version",
			args:       args{"FROM golang:alpine"},
			wantVector: []string{"golang", "alpine"},
		},
		{
			name:       "Name With Version Instead Of Version",
			args:       args{"FROM golang:alpine3.23 AS builder"},
			wantVector: []string{"golang", "alpine:3.23"},
		},
		{
			name:       "Several Names Instead Of Version",
			args:       args{"FROM node:lts-alpine3.23-slim"},
			wantVector: []string{"node", "lts", "alpine:3.23", "slim"},
		},
		{
			name:       "Latest",
			args:       args{"FROM golang:latest"},
			wantVector: []string{"golang:latest"},
		},
		{
			name:       "Version With Prefix",
			args:       args{"FROM golang:v1.27-alpine"},
			wantVector: []string{"golang:v1.27", "alpine"},
		},
		{
			name:       "Short Pre-Release With Prefix",
			args:       args{"FROM app:v1.27rc1"},
			wantVector: []string{"app:v1.27rc1"},
		},
		{
			name:       "Name With Short Pre-Release",
			args:       args{"FROM app:vips8.16rc1"},
			wantVector: []string{"app", "vips:8.16rc1"},
		},
		{
			name:       "Name And Date Instead Of Version",
			args:       args{"FROM debian:bookworm-20240605"},
			wantVector: []string{"debian", "bookworm", "20240605"},
		},
		{
			name:       "Variable",
			args:       args{"FROM golang:$VERSION"},
			wantVector: []string{"golang:$VERSION"},
		},
		{
			name:       "Wildcard Repo With Name",
			args:       args{"FROM _:alpine"},
			wantVector: []string{"_:alpine"},
		},
		{
			name:       "Missing Image",
			args:       args{"FROM --platform=linux/amd64"},
			wantVector: []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotVector := toTagVector(tt.args.inst); !cmp.Equal(gotVector, tt.wantVector) {
				t.Errorf("toTagVector() = %v, want %v", gotVector, tt.wantVector)
			}
		})
	}
}
