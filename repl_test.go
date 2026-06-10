package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {

	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  hey  there  ",
			expected: []string{"hey", "there"},
		},
		{
			input:    "  1 2 3 Go!  ",
			expected: []string{"1", "2", "3", "go!"},
		},
		{
			input:    "    ",
			expected: []string{},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(c.expected) != len(actual) {
			t.Errorf("slices don't match")
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("length is not the same")
			}
		}
	}
}
