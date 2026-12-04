package utils

import "strings"

// ASCIILower lowercases only ASCII letters. Email addresses are case-insensitive at most in ASCII, and Unicode case
// mapping would match distinct addresses, such as K (Kelvin sign) with k.
func ASCIILower(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}
