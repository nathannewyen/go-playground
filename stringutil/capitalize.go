package stringutil

import "unicode"

// Capitalize returns the input string with the first letter uppercased
func Capitalize(input string) string {
	if len(input) == 0 {
		return input
	}
	runes := []rune(input)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}
