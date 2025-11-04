package main

import (
	"testing"
)

var cases = []struct {
	input    string
	expected []string
}{
	{
		input:    "  hello  world ",
		expected: []string{"hello", "world"},
	},
	{
		input:    "  hello  world ",
		expected: []string{"hello", "world"},
	},
}

func TestCleanInput(t *testing.T) {
	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("actual and expected length is not equal")
			t.Fail()
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("actual and expected word do not match")
				t.Fail()
			}
		}
	}
}
