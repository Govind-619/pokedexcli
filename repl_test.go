package main

import "testing"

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
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "  HELLO  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  heLlo  woRld  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "       heLlo  woRld      PikaChu",
			expected: []string{"hello", "world", "pikachu"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		if len(actual) != len(c.expected) {
			t.Errorf("The length of the actual expected answer is %v, but got %v", len(c.expected), len(actual))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("The expected answer is %v, but got %v", expectedWord, word)
			}
		}
	}
}
