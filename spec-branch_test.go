package main

import (
	"testing"
)

func TestNewBranchesFromOutput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Branch
	}{
		{
			name:  "empty string 2",
			input: "* dev\n  gihubpages",
			expected: []Branch{
				{Name: "dev"},
				{Name: "gihubpages"},
			},
		},

		{
			name:  "empty string 2",
			input: "  origin/aaaaaaaaa\n  origin/dev\n  origin/gihubpages",
			expected: []Branch{
				{Name: "origin/aaaaaaaaa"},
				{Name: "origin/dev"},
				{Name: "origin/gihubpages"},
			},
		},

		// {
		// 	name:     "empty string",
		// 	input:    "",
		// 	expected: []Branch{},
		// },
		// {
		// 	name:  "single branch",
		// 	input: "main",
		// 	expected: []Branch{
		// 		{Name: "main"},
		// 	},
		// },
		// {
		// 	name:  "multiple branches",
		// 	input: "main\nfeature/foo\nfix/bar",
		// 	expected: []Branch{
		// 		{Name: "main"},
		// 		{Name: "feature/foo"},
		// 		{Name: "fix/bar"},
		// 	},
		// },
		// {
		// 	name:  "current branch marked with asterisk",
		// 	input: "  main\n* feature/foo\n  fix/bar",
		// 	expected: []Branch{
		// 		{Name: "main"},
		// 		{Name: "feature/foo"},
		// 		{Name: "fix/bar"},
		// 	},
		// },
		// {
		// 	name:  "blank lines are skipped",
		// 	input: "main\n\nfeature/foo\n",
		// 	expected: []Branch{
		// 		{Name: "main"},
		// 		{Name: "feature/foo"},
		// 	},
		// },
		// {
		// 	name:  "leading and trailing whitespace is trimmed",
		// 	input: "  main  \n  feature/foo  ",
		// 	expected: []Branch{
		// 		{Name: "main"},
		// 		{Name: "feature/foo"},
		// 	},
		// },
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewBranchesFromOutput(tt.input)
			if len(got) != len(tt.expected) {
				t.Fatalf("got %d branches, want %d", len(got), len(tt.expected))
			}
			for i := range got {
				if got[i].Name != tt.expected[i].Name {
					t.Errorf("branch[%d]: got %q, want %q", i, got[i].Name, tt.expected[i].Name)
				}
			}
		})
	}
}
