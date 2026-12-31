package tupliplib

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTuplip_FromFile(t *testing.T) {
	tests := []struct {
		name       string
		dockerfile string
		version    string
		want       []string
		wantErr    bool
	}{
		{
			name:       "Quotes",
			dockerfile: "ARG REPOSITORY=\"me/app\"\nARG VERSION='1.2'\nFROM scratch",
			want:       []string{"me/app:1", "me/app:1.2"},
		},
		{
			name:       "Variables",
			dockerfile: "ARG GO=1.27 OS=alpine\nARG TAG=${GO}-$OS\nFROM --platform=$BUILDPLATFORM golang:$TAG AS builder",
			want:       []string{"golang", "golang1", "golang1.27", "alpine", "alpine-golang", "alpine-golang1", "alpine-golang1.27"},
		},
		{
			name:       "Whole Image As Variable",
			dockerfile: "ARG BASE=\"registry:5000/org/golang:1\"\nFROM ${BASE}",
			want:       []string{"golang", "golang1"},
		},
		{
			name:       "Default Value",
			dockerfile: "FROM golang:${GO:-2}",
			want:       []string{"golang", "golang2"},
		},
		{
			name:       "Variable Without Value",
			dockerfile: "ARG GO\nFROM golang:$GO",
			wantErr:    true,
		},
		{
			name:       "Variable In Single Quotes",
			dockerfile: "ARG GO=2\nARG TAG='$GO'\nFROM golang:$TAG",
			wantErr:    true,
		},
		{
			name:       "Variable Of A Build Stage",
			dockerfile: "FROM golang AS builder\nARG GO=2\nFROM golang:$GO",
			wantErr:    true,
		},
		{
			name:       "Redeclaration In A Build Stage",
			dockerfile: "ARG VERSION=2\nARG REPOSITORY=me/app\nFROM scratch\nARG VERSION\nARG REPOSITORY",
			want:       []string{"me/app:2"},
		},
		{
			name:       "Version Without Value",
			dockerfile: "FROM golang\nARG VERSION\nARG VERSION=",
			want:       []string{"golang"},
		},
		{
			name:       "Similar Names",
			dockerfile: "ARG VERSION_GO=2\nARG REPOSITORY_URL=example.com\nFROM golang:$VERSION_GO",
			want:       []string{"golang", "golang2"},
		},
		{
			name:       "Overridden Version",
			dockerfile: "ARG VERSION=1\nFROM app:$VERSION\nARG VERSION",
			version:    "2",
			want:       []string{"2", "app", "app2", "2-app", "2-app2"},
		},
		{
			name:       "Pre-Release Version Without Hyphen",
			dockerfile: "FROM golang:1.27rc1-alpine",
			want:       []string{"golang1.27rc1", "alpine-golang1.27rc1"},
		},
		{
			name:       "Short Pre-Release With Prefix",
			dockerfile: "FROM python:v3.15.0b2-slim",
			want:       []string{"python3.15.0b2", "python3.15.0b2-slim"},
		},
		{
			name:       "Alias Before Matching Pre-Release",
			dockerfile: "FROM app1.27rc1\nFROM app:v1.27rc1\nFROM alpine",
			want:       []string{"app1.27rc1", "alpine-app1.27rc1"},
		},
		{
			name:       "Alias After Matching Pre-Release",
			dockerfile: "FROM app:v1.27rc1\nFROM app1.27rc1\nFROM alpine",
			want:       []string{"app1.27rc1", "alpine-app1.27rc1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), Dockerfile)
			if err := os.WriteFile(file, []byte(tt.dockerfile), 0o600); err != nil {
				t.Fatal(err)
			}
			source, err := new(Tuplip).FromFile(file, tt.version)
			if err != nil {
				t.Fatal(err)
			}
			got, err := collect(t, source.Build(false))
			checkTags(t, got, err, tt.want, tt.wantErr)
		})
	}
}

func Test_expand(t *testing.T) {
	values := map[string]string{"set": "1", "empty": ""}
	for word, want := range map[string]string{
		`$set.0`:                 "1.0",
		`"$set"'$set'`:           "1$set",
		`it"'"s`:                 "it's",
		`${set:-2}${set-2}`:      "11",
		`${empty:-2}${empty-3}`:  "2",
		`${none:-$set}${none-3}`: "13",
		`${set:+2}${empty:+3}`:   "2",
		`${empty+3}${none+4}`:    "3",
		`$none ${none} $ ${`:     "$none ${none} $ ${",
		`${set#1}`:               "${set#1}",
	} {
		if got := expand(word, values); got != want {
			t.Errorf("expand(%s) = %s, want %s", word, got, want)
		}
	}
	if got := splitWords(` a="b c"  d='e "f'	g `); strings.Join(got, "|") != `a="b c"|d='e "f'|g` {
		t.Errorf("splitWords() = %q", got)
	}
}
