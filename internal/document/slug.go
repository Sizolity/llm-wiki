package document

import (
	"strconv"
	"strings"
	"unicode"
)

// slugger generates deterministic, unique section anchors in document order.
type slugger struct {
	used map[string]int
}

func newSlugger() *slugger { return &slugger{used: make(map[string]int)} }

func (s *slugger) next(text string) string {
	base := slugify(text)
	if base == "" {
		base = "section"
	}
	if _, taken := s.used[base]; !taken {
		s.used[base] = 0
		return base
	}
	for {
		s.used[base]++
		candidate := base + "-" + strconv.Itoa(s.used[base])
		if _, taken := s.used[candidate]; !taken {
			s.used[candidate] = 0
			return candidate
		}
	}
}

// slugify keeps letters, digits, underscores and CJK characters, turns every
// other run into one hyphen, and trims hyphens.
func slugify(text string) string {
	var b strings.Builder
	lastHyphen := true
	for _, r := range strings.ToLower(strings.TrimSpace(text)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			b.WriteRune(r)
			lastHyphen = false
		default:
			if !lastHyphen {
				b.WriteByte('-')
				lastHyphen = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
