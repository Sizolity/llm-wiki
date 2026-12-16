// Package validate holds primitive lexical checks shared by internal modules.
package validate

import (
	"strings"
	"unicode"
)

// Token reports whether raw is usable as an opaque identifier token: non-empty,
// without surrounding whitespace, and containing no whitespace or control
// characters. It does not assign meaning to the token format.
func Token(raw string) bool {
	if raw == "" || raw != strings.TrimSpace(raw) {
		return false
	}
	for _, r := range raw {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}
