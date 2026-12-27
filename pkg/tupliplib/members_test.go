package tupliplib

import (
	"slices"
	"strconv"
	"testing"

	"github.com/blang/semver/v4"
	"github.com/google/go-cmp/cmp"
)

func TestTuplip_buildTag(t *testing.T) {
	type args struct {
		withBase      bool
		alias         string
		versionDigits []uint64
	}
	tests := []struct {
		name string
		t    Tuplip
		args args
		want string
	}{
		{
			name: "With Base And 3 Digits",
			args: args{
				withBase:      true,
				alias:         "alias",
				versionDigits: []uint64{1, 0, 0},
			},
			want: "alias1.0.0",
		},
		{
			name: "With Base And 2 Digits",
			args: args{
				withBase:      true,
				alias:         "alias",
				versionDigits: []uint64{1, 0},
			},
			want: "alias1.0",
		},
		{
			name: "With Base And 1 Digit",
			args: args{
				withBase:      true,
				alias:         "alias",
				versionDigits: []uint64{1},
			},
			want: "alias1",
		},
		{
			name: "Without Base And 3 Digits",
			t:    Tuplip{},
			args: args{
				versionDigits: []uint64{2, 0, 0},
			},
			want: "2.0.0",
		},
		{
			name: "Without Base And 2 Digits",
			t:    Tuplip{},
			args: args{
				versionDigits: []uint64{2, 0},
			},
			want: "2.0",
		},
		{
			name: "Without Base And 1 Digit",
			t:    Tuplip{},
			args: args{
				versionDigits: []uint64{2},
			},
			want: "2",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.t.buildTag(tt.args.withBase, tt.args.alias, tt.args.versionDigits...)
			if got != tt.want {
				t.Errorf("Tuplip.buildTag() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTuplip_parseVersions(t *testing.T) {
	type args struct {
		withBase     bool
		alias        string
		versionArity int
		version      semver.Version
	}
	tests := []struct {
		name       string
		t          Tuplip
		args       args
		wantResult []string
	}{
		{
			name: "Minor With Base",
			args: args{
				withBase:     true,
				versionArity: 2,
				alias:        "alias",
				version:      semver.Version{Major: 1},
			},
			wantResult: []string{"alias", "alias1", "alias1.0"},
		},
		{
			name: "Major With Base",
			args: args{
				withBase:     true,
				versionArity: 3,
				alias:        "alias",
				version:      semver.Version{Major: 1},
			},
			wantResult: []string{"alias", "alias1", "alias1.0", "alias1.0.0"},
		},
		{
			name: "Minor Without Base",
			args: args{
				withBase:     false,
				versionArity: 2,
				version:      semver.Version{Major: 1},
			},
			wantResult: []string{"1", "1.0"},
		},
		{
			name: "Major Without Base",
			args: args{
				withBase:     false,
				versionArity: 3,
				version:      semver.Version{Major: 1},
			},
			wantResult: []string{"1", "1.0", "1.0.0"},
		},
		{
			name: "Patch Without Base",
			args: args{
				withBase:     false,
				versionArity: 1,
				version:      semver.Version{Major: 1},
			},
			wantResult: []string{"1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResult := tt.t.buildVersionSet(tt.args.withBase, tt.args.alias, tt.args.versionArity, tt.args.version)
			wantSet := newTagSet()
			for _, e := range tt.wantResult {
				wantSet.add(e)
			}
			if !cmp.Equal(gotResult, wantSet) {
				t.Errorf("Tuplip.buildVersionSet() = %v, want %v", gotResult, wantSet)
			}
		})
	}
}

func TestTuplip_splitVersion(t *testing.T) {
	type args struct {
		inputTag      string
		requireSemver bool
	}
	tests := []struct {
		name       string
		t          Tuplip
		args       args
		wantResult []string
		wantErr    bool
	}{
		{
			name: "Minor With Base",
			args: args{
				inputTag: "alias:1.0",
			},
			wantResult: []string{"alias", "alias1", "alias1.0"},
		},
		{
			name: "Major With Base",
			args: args{
				inputTag: "alias:1.0.0",
			},
			wantResult: []string{"alias", "alias1", "alias1.0", "alias1.0.0"},
		},
		{
			name: "Minor Without Base",
			args: args{
				inputTag: "_:1.0",
			},
			wantResult: []string{"1", "1.0"},
		},
		{
			name: "Major Without Base",
			args: args{
				inputTag: "_:1.0.0",
			},
			wantResult: []string{"1", "1.0", "1.0.0"},
		},
		{
			name: "Patch Version",
			args: args{
				inputTag: "_:1",
			},
			wantResult: []string{"1"},
		},
		{
			name: "Require Semver",
			args: args{
				inputTag:      "_:1.0",
				requireSemver: true,
			},
			wantErr: true,
		},
		{
			name: "Invalid Version",
			args: args{
				inputTag: "_:invalid.stuff",
			},
			wantErr: true,
		},
		{
			name:    "Pre-Release Version Without Hyphen And Semver Required",
			args:    args{inputTag: "golang:1.27rc1", requireSemver: true},
			wantErr: true,
		},
		{
			name: "Latest Root Version",
			args: args{
				inputTag: "_:latest",
			},
			wantResult: []string{"latest"},
		},
		{
			name: "Latest Alias Version",
			args: args{
				inputTag: "alias:latest",
			},
			wantResult: []string{"alias"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &TuplipSource{tuplip: &tt.t}
			gotResult, err := s.tuplip.splitVersion(tt.args.requireSemver)(t.Context(), tt.args.inputTag)
			if (err != nil) != tt.wantErr {
				t.Errorf("Tuplip.splitVersion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil {
				wantSet := newTagSet()
				for _, e := range tt.wantResult {
					wantSet.add(e)
				}
				if !cmp.Equal(gotResult, wantSet) {
					t.Errorf("Tuplip.splitVersion() = %v, want %v", gotResult, wantSet)
				}
			}
		})
	}
}

func TestTuplip_splitBySeparator(t *testing.T) {
	type args struct {
		input string
		sep   string
	}
	tests := []struct {
		name       string
		t          Tuplip
		args       args
		wantResult []string
	}{
		{
			name:       "Empty Split",
			args:       args{},
			wantResult: []string{""},
		},
		{
			name:       "Unary Split",
			args:       args{input: "foo"},
			wantResult: []string{"foo"},
		},
		{
			name:       "Split Tuple",
			args:       args{input: "foo boo hoo"},
			wantResult: []string{"foo", "boo", "hoo"},
		},
		{
			name:       "Split Tuple With Different Separator",
			args:       args{input: "foo, boo,hoo", sep: ","},
			wantResult: []string{"foo", "boo", "hoo"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotResult := slices.Collect(tt.t.splitBySeparator(tt.args.sep)(tt.args.input)); !cmp.Equal(gotResult, tt.wantResult) {
				t.Errorf("Tuplip.splitBySeparator() = %v, want %v", gotResult, tt.wantResult)
			}
		})
	}
}

func TestTuplip_join(t *testing.T) {
	type args struct {
		vectors combination
	}
	tests := []struct {
		name       string
		t          Tuplip
		args       args
		wantResult []string
	}{
		{
			name:       "Empty Set",
			args:       args{combination{}},
			wantResult: nil,
		},
		{
			name:       "Unary Set",
			args:       args{combination{newTagSet("alias")}},
			wantResult: []string{"alias"},
		},
		{
			name:       "Binary Set",
			args:       args{combination{newTagSet("alias"), newTagSet("foo")}},
			wantResult: []string{"alias-foo"},
		},
		{
			name:       "Cartesian Product Check",
			args:       args{combination{newTagSet("alias", "alias2"), newTagSet("foo", "boo")}},
			wantResult: []string{"alias-boo", "alias-foo", "alias2-boo", "alias2-foo"},
		},
		{
			name:       "Cartesian Product Check With Base Version",
			args:       args{combination{newTagSet("1.0", "1.0.0"), newTagSet("foo", "boo")}},
			wantResult: []string{"1.0-boo", "1.0-foo", "1.0.0-boo", "1.0.0-foo"},
		},
		{
			name:       "Tertiary Set",
			args:       args{combination{newTagSet("alias"), newTagSet("foo"), newTagSet("boo")}},
			wantResult: []string{"alias-boo-foo"},
		},
		{
			name:       "Unversioned Vector With Longer Sibling",
			args:       args{combination{newTagSet("node"), newTagSet("nodejs", "nodejs1")}},
			wantResult: []string{"nodejs-node", "nodejs1-node"},
		},
		{
			name:       "Versioned Vector With Longer Sibling",
			args:       args{combination{newTagSet("node", "node1"), newTagSet("nodejs")}},
			wantResult: []string{"node-nodejs", "node1-nodejs"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotResult := slices.Collect(tt.t.join(tt.args.vectors)); !cmp.Equal(gotResult, tt.wantResult) {
				t.Errorf("Tuplip.join() = %v, want %v", gotResult, tt.wantResult)
			}
		})
	}
}

func TestTuplip_combinations(t *testing.T) {
	alias, foo, latest := newTagSet("alias"), newTagSet("foo"), newTagSet(DockerLatestTag)
	tests := []struct {
		name    string
		t       Tuplip
		vectors []tagSet
		want    []combination
		wantErr bool
	}{
		{name: "Empty", wantErr: true},
		{name: "Empty With Latest Addition", t: Tuplip{AddLatest: true}, want: []combination{{latest}}},
		{name: "Excluded Vector", vectors: []tagSet{newTagSet(), alias}, want: []combination{{alias}}},
		{name: "Unary", vectors: []tagSet{alias}, want: []combination{{alias}}},
		{name: "Duplicates", vectors: []tagSet{alias, newTagSet("alias")}, want: []combination{{alias}}},
		{name: "Binary", vectors: []tagSet{alias, foo}, want: []combination{{alias}, {foo}, {alias, foo}}},
		{
			name:    "Exclusive Latest",
			t:       Tuplip{ExclusiveLatest: true},
			vectors: []tagSet{latest, foo},
			want:    []combination{{latest}},
		},
		{
			name:    "Latest Addition Without Duplicates",
			t:       Tuplip{AddLatest: true},
			vectors: []tagSet{latest},
			want:    []combination{{latest}},
		},
		{name: "Too Many", vectors: numberedVectors(maxVectors + 1), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []combination
			var gotErr error
			for vectors, err := range tt.t.combinations(t.Context(), tt.vectors) {
				if err != nil {
					gotErr = err
					break
				}
				got = append(got, vectors)
			}
			if (gotErr != nil) != tt.wantErr {
				t.Fatalf("Tuplip.combinations() error = %v, wantErr %v", gotErr, tt.wantErr)
			}
			if !cmp.Equal(got, tt.want) {
				t.Errorf("Tuplip.combinations() = %v, want %v", got, tt.want)
			}
		})
	}
}

// numberedVectors creates the given number of distinct vectors.
func numberedVectors(count int) []tagSet {
	vectors := make([]tagSet, count)
	for i := range vectors {
		vectors[i] = newTagSet(strconv.Itoa(i))
	}
	return vectors
}

func TestTuplip_withFilter(t *testing.T) {
	type args struct {
		vectors combination
	}
	tests := []struct {
		name string
		t    Tuplip
		args args
		want bool
	}{
		{
			name: "Empty Input Set",
			t: Tuplip{
				Filter: []string{"test"},
			},
			args: args{combination{}},
			want: false,
		},
		{
			name: "Unary Input Set Without Match",
			t: Tuplip{
				Filter: []string{"test"},
			},
			args: args{combination{newTagSet("input")}},
			want: false,
		},
		{
			name: "Unary Input Set With Match",
			t: Tuplip{
				Filter: []string{"input"},
			},
			args: args{combination{newTagSet("input")}},
			want: true,
		},
		{
			name: "Binary Input Set Without Match",
			t: Tuplip{
				Filter: []string{"test"},
			},
			args: args{combination{
				newTagSet("one"),
				newTagSet("two"),
			}},
			want: false,
		},
		{
			name: "Binary Input Set With Match",
			t: Tuplip{
				Filter: []string{"one"},
			},
			args: args{combination{
				newTagSet("one"),
				newTagSet("two"),
			}},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.t.withFilter(tt.args.vectors); got != tt.want {
				t.Errorf("Tuplip.withFilter() = %v, want %v", got, tt.want)
			}
		})
	}
}
