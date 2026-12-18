package document

import (
	"bytes"
	"strings"
	"unicode"
)

const metaMarker = "wiki-meta"

// parseMeta recognizes an optional wiki-meta HTML comment as the first
// non-whitespace block of the file.
func parseMeta(src []byte, out *Document) {
	start := firstNonSpace(src)
	if !hasPrefixAt(src, start, "<!--") {
		out.Diags = append(out.Diags, missingID())
		return
	}
	end := indexFrom(src, start+4, "-->")
	if end < 0 {
		if hasMarker(src[start+4:]) {
			out.Diags = append(out.Diags, Diagnostic{
				Code:    CodeMetaMalformed,
				Message: "wiki-meta comment is not closed",
				Span:    Span{Start: start, End: len(src)},
			})
		}
		out.Diags = append(out.Diags, missingID())
		return
	}
	closeEnd := end + len("-->")
	body := src[start+4 : end]
	if !hasMarker(body) {
		out.Diags = append(out.Diags, missingID())
		return
	}
	span := Span{Start: start, End: closeEnd}
	fields := fieldsAfterMarker(body)
	id := ""
	seenID := false
	malformed := false
	for _, line := range fields {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			malformed = true
			continue
		}
		if strings.TrimSpace(key) != "id" {
			continue
		}
		if seenID {
			malformed = true
			continue
		}
		seenID = true
		id = strings.TrimSpace(value)
	}
	if malformed {
		out.Diags = append(out.Diags, Diagnostic{
			Code:    CodeMetaMalformed,
			Message: "wiki-meta must contain one flat key: value per line",
			Span:    span,
		})
	}
	if id == "" {
		if seenID {
			out.Diags = append(out.Diags, Diagnostic{
				Code:    CodeMetaInvalidID,
				Message: "page id must not be empty",
				Span:    span,
			})
		} else {
			out.Diags = append(out.Diags, missingID())
		}
		return
	}
	if !validID(id) {
		out.Diags = append(out.Diags, Diagnostic{
			Code:    CodeMetaInvalidID,
			Message: "page id must not contain whitespace or control characters",
			Span:    span,
		})
		return
	}
	out.Meta.ID = id
}

func missingID() Diagnostic {
	return Diagnostic{
		Code:    CodeMetaMissingID,
		Message: "page has no wiki-meta id",
		Span:    Span{},
	}
}

func hasPrefixAt(src []byte, at int, prefix string) bool {
	if at < 0 || at > len(src) {
		return false
	}
	return bytes.HasPrefix(src[at:], []byte(prefix))
}

func indexFrom(src []byte, from int, needle string) int {
	for i := from; i+len(needle) <= len(src); i++ {
		if string(src[i:i+len(needle)]) == needle {
			return i
		}
	}
	return -1
}

func firstNonSpace(src []byte) int {
	for i, b := range src {
		switch b {
		case ' ', '\t', '\r', '\n':
			continue
		default:
			return i
		}
	}
	return len(src)
}

func hasMarker(body []byte) bool {
	trimmed := strings.TrimLeft(string(body), " \t\r\n")
	line, _, _ := strings.Cut(trimmed, "\n")
	line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
	return line == metaMarker
}

func validID(id string) bool {
	if id == "" || id != strings.TrimSpace(id) {
		return false
	}
	for _, r := range id {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func fieldsAfterMarker(body []byte) []string {
	text := strings.TrimLeft(string(body), " \t\r\n")
	_, rest, _ := strings.Cut(text, "\n")
	var fields []string
	for line := range strings.SplitSeq(rest, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line != "" {
			fields = append(fields, line)
		}
	}
	return fields
}
