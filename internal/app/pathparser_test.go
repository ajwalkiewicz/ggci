package app

import (
	"slices"
	"testing"
)

func TestParsePathFlagFunction(t *testing.T) {
	tests := []struct {
		name string
		flag string
		want []string
	}{
		{
			name: "regular path with comma separated values",
			flag: "/bin,/var",
			want: []string{"/bin", "/var"},
		},
		{
			name: "paths separated with comma",
			flag: "bin,test",
			want: []string{"bin", "test"},
		},
		{
			name: "single path",
			flag: "bin",
			want: []string{"bin"},
		},
		{
			name: "path includes file with comma (single quotes)",
			flag: "bin,',test'",
			want: []string{"bin", ",test"},
		},
		{
			name: "path includes file with comma (double quotes)",
			flag: "bin,\",test\"",
			want: []string{"bin", ",test"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePathFlag(tt.flag)
			if err != nil {
				t.Fatalf("ParsePathFlag(%v) finished with error %s", tt.flag, err)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParsePathFlagFunctionErrors(t *testing.T) {
	tests := []struct {
		name string
		flag string
	}{
		{
			name: "empty flag",
			flag: "",
		},
		{
			name: "empty path",
			flag: "bin,,test",
		},
		{
			name: "trailing comma",
			flag: "bin,",
		},
		{
			name: "unterminated single quote",
			flag: "bin,',test",
		},
		{
			name: "unterminated double quote",
			flag: "bin,\",test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParsePathFlag(tt.flag); err == nil {
				t.Errorf("ParsePathFlag(%v) finished without an error", tt.flag)
			}
		})
	}
}
