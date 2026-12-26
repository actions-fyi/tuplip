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

func Test_removeCommon(t *testing.T) {
	type args struct {
		seed map[string]tagSet
		next tagSet
	}
	tests := []struct {
		name    string
		args    args
		want    map[string]tagSet
		wantErr bool
	}{
		{
			name: "Unary seed",
			args: args{
				seed: map[string]tagSet{
					"tag": newTagSet("tag"),
				},
				next: newTagSet("tag"),
			},
			want: map[string]tagSet{
				"tag": newTagSet(),
			},
		},
		{
			name: "No matching set elements",
			args: args{
				seed: map[string]tagSet{
					"tag": newTagSet("tag"),
				},
				next: newTagSet("unknown"),
			},
			wantErr: true,
		},
		{
			name: "Binary seed",
			args: args{
				seed: map[string]tagSet{
					"tag":        newTagSet("tag"),
					"second-tag": newTagSet("tag", "second"),
				},
				next: newTagSet("tag"),
			},
			want: map[string]tagSet{
				"tag":        newTagSet(),
				"second-tag": newTagSet("second"),
			},
		},
		{
			name: "Complex seed",
			args: args{
				seed: map[string]tagSet{
					"empty":              newTagSet(),
					"tag":                newTagSet("tag"),
					"second-tag":         newTagSet("tag", "second"),
					"1.2.3-alias-tag1.2": newTagSet("tag1.2", "alias", "1.2.3"),
				},
				next: newTagSet("tag", "tag1", "tag1.2", "tag1.2.3"),
			},
			want: map[string]tagSet{
				"tag":                newTagSet(),
				"second-tag":         newTagSet("second"),
				"1.2.3-alias-tag1.2": newTagSet("alias", "1.2.3"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.args.seed
			err := removeCommon(got, tt.args.next)
			if (err != nil) != tt.wantErr {
				t.Errorf("removeCommon() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !cmp.Equal(got, tt.want) {
				t.Errorf("removeCommon() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_keyForSmallest(t *testing.T) {
	type args struct {
		seed map[string]tagSet
	}
	tests := []struct {
		name       string
		args       args
		wantResult string
	}{
		{
			name: "Empty Input",
			args: args{seed: map[string]tagSet{}},
		},
		{
			name: "Unary Input",
			args: args{seed: map[string]tagSet{
				"tag": newTagSet(),
			}},
			wantResult: "tag",
		},
		{
			name: "Binary Input",
			args: args{seed: map[string]tagSet{
				"tag":        newTagSet(),
				"second-tag": newTagSet("second"),
			}},
			wantResult: "tag",
		},
		{
			name: "Complex Input",
			args: args{seed: map[string]tagSet{
				"tag":                newTagSet(),
				"second-tag":         newTagSet("second"),
				"1.2.3-alias-tag1.2": newTagSet("alias", "1.2.3"),
			}},
			wantResult: "tag",
		},
		{
			name: "Duplicates Input",
			args: args{seed: map[string]tagSet{
				"first-tag":          newTagSet(),
				"second-tag":         newTagSet("second"),
				"1.2.3-alias-tag1.2": newTagSet(),
			}},
			wantResult: "1.2.3-alias-tag1.2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotResult := keyForSmallest(tt.args.seed); gotResult != tt.wantResult {
				t.Errorf("keyForSmallest() = %v, want %v", gotResult, tt.wantResult)
			}
		})
	}
}

func Test_minVal(t *testing.T) {
	type args struct {
		numbers map[string]tagSet
	}
	tests := []struct {
		name          string
		args          args
		wantMinNumber int
	}{
		{
			name: "Sample Input With Duplicates",
			args: args{numbers: map[string]tagSet{
				"foo":   newTagSet("a", "b"),
				"boo":   newTagSet("c", "d"),
				"other": newTagSet("a", "b", "c"),
			}},
			wantMinNumber: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotMinNumber := minVal(tt.args.numbers); gotMinNumber != tt.wantMinNumber {
				t.Errorf("minVal() = %v, want %v", gotMinNumber, tt.wantMinNumber)
			}
		})
	}
}

func Test_mostSeparators(t *testing.T) {
	type args struct {
		values []string
		sep    string
	}
	tests := []struct {
		name       string
		args       args
		wantResult string
	}{
		{
			name: "Sample Input With Duplicates",
			args: args{
				values: []string{
					"a;b",
					"d;b;c",
					"a;b;c",
					"x",
				},
				sep: ";",
			},
			wantResult: "a;b;c",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotResult := mostSeparators(tt.args.values, tt.args.sep); gotResult != tt.wantResult {
				t.Errorf("mostSeparators() = %v, want %v", gotResult, tt.wantResult)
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotVector := toTagVector(tt.args.inst); !cmp.Equal(gotVector, tt.wantVector) {
				t.Errorf("toTagVector() = %v, want %v", gotVector, tt.wantVector)
			}
		})
	}
}
