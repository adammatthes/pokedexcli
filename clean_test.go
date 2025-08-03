package main

import (
	"testing"
)



func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		expected []string
	}{
		{
			input: "  hello   world  ",
			expected: []string{"hello", "world"},
		},

		{
			input: "pizza-pizza",
			expected: []string{"pizza-pizza"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Length mismatch: expected %s, got %s", c.expected, actual)
			break
		}

		for i, _ := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Test failed: expected: %s; actual: %s", expectedWord, actual)
			}
		}
	}
}
