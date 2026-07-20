package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCleanInput(t *testing.T) {
	tests := map[string]struct {
		input string
		want  []string
	}{
		"simple":     {input: "  hello world ", want: []string{"hello", "world"}},
		"no input":   {input: "", want: []string{}},
		"with upper": {input: "HElLo WoRLd", want: []string{"hello", "world"}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := cleanInput(tc.input)
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("CleanInput() mistmatch (-want +got):\n%s", diff)
			}
		})
	}
}
