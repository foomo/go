package strings

import (
	"strings"
	"unicode/utf8"
)

// FirstToUpper converts the first character of a string to uppercase.
func FirstToUpper(s string) string {
	if s == "" {
		return s
	}

	_, size := utf8.DecodeRuneInString(s)

	return strings.ToUpper(s[:size]) + s[size:]
}

// FirstToLower converts the first character of a string to lowercase.
func FirstToLower(s string) string {
	if s == "" {
		return s
	}

	_, size := utf8.DecodeRuneInString(s)

	return strings.ToLower(s[:size]) + s[size:]
}
