package stringutil

import "testing"

func TestReverse(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "olleh"},
		{"world", "dlrow"},
		{"", ""},
		{"a", "a"},
	}

	for _, testCase := range tests {
		result := Reverse(testCase.input)
		if result != testCase.expected {
			t.Errorf("Reverse(%q) = %q, expected %q", testCase.input, result, testCase.expected)
		}
	}
}
