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
			input:    "Mi penis is ***",
			expected: []string{"mi", "penis", "is", "***"},
		},

		{
			input:    "iLikeCocaCola",
			expected: []string{"ilikecocacola"},
		},

		{
			input:    "",
			expected: []string{},
		},

		{
			input:    "    ",
			expected: []string{},
		},
	}

	for j, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("length of cases doesn't match in test: %q, %q", c.input, c.expected)
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("%q != %q in test case number %d", word, expectedWord, j)
			}

		}
	}
}
