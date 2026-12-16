package parse

import (
	"bytes"
	"sort"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/util"
)

func collectLinks(root ast.Node, src []byte, srcLen int) []Link {
	links := []Link{}
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.Link:
			links = append(links, bracketLink(src, srcLen, n, string(v.Destination), false))
		case *ast.Image:
			links = append(links, bracketLink(src, srcLen, n, string(v.Destination), true))
		case *ast.AutoLink:
			links = append(links, autoLink(src, srcLen, v))
		}
		return ast.WalkContinue, nil
	})
	sort.SliceStable(links, func(i, j int) bool {
		return links[i].Span.Start < links[j].Span.Start
	})
	return links
}

func bracketLink(src []byte, srcLen int, node ast.Node, target string, image bool) Link {
	first, last, haveBounds := childTextBounds(node)
	if !haveBounds {
		first, last = 0, 0
	}
	link := Link{
		Text:   collapseSpace(string(node.Text(src))),
		Target: target,
		Image:  image,
		Span:   Span{Start: first, End: last},
	}
	if open := findOpeningBracket(src, first, last, image); open >= 0 {
		start := open
		if image && open > 0 && src[open-1] == '!' {
			start = open - 1
		}
		end, label := parseLinkSuffix(src, open, closeBracket(src, open))
		link.Label = label
		if end >= start {
			link.Span = Span{Start: start, End: end}
		}
	}
	if !spanValid(link.Span, srcLen) {
		link.Span = Span{}
	}
	return link
}

func autoLink(src []byte, srcLen int, node *ast.AutoLink) Link {
	dest := string(node.URL(src))
	if node.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(strings.ToLower(dest), "mailto:") {
		dest = "mailto:" + dest
	}
	text := strings.TrimPrefix(dest, "mailto:")
	span := Span{}
	for _, needle := range []string{"<" + dest + ">", "<" + text + ">", text} {
		if needle == "" {
			continue
		}
		if at := bytes.Index(src, []byte(needle)); at >= 0 {
			span = Span{Start: at, End: at + len(needle)}
			break
		}
	}
	if !spanValid(span, srcLen) {
		span = Span{}
	}
	return Link{Text: text, Target: dest, Span: span}
}

func childTextBounds(node ast.Node) (first, last int, ok bool) {
	first, last = -1, -1
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		t, isText := n.(*ast.Text)
		if !isText {
			return ast.WalkContinue, nil
		}
		if first < 0 || t.Segment.Start < first {
			first = t.Segment.Start
		}
		if t.Segment.Stop > last {
			last = t.Segment.Stop
		}
		return ast.WalkContinue, nil
	})
	return first, last, first >= 0
}

// findOpeningBracket scans backwards from the first text segment because
// goldmark nodes do not retain the source position of the opening bracket.
func findOpeningBracket(src []byte, first, last int, image bool) int {
	if first <= 0 {
		return -1
	}
	for i := first - 1; i >= 0; i-- {
		if src[i] != '[' || escapedAt(src, i) {
			continue
		}
		if image {
			if i == 0 || src[i-1] != '!' || escapedAt(src, i-1) {
				continue
			}
		} else if i > 0 && src[i-1] == '!' && !escapedAt(src, i-1) {
			continue
		}
		closeAt := closeBracket(src, i)
		if closeAt >= last {
			return i
		}
	}
	return -1
}

func escapedAt(src []byte, at int) bool {
	backslashes := 0
	for i := at - 1; i >= 0 && src[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func closeBracket(src []byte, open int) int {
	depth := 0
	for i := open; i < len(src); i++ {
		switch src[i] {
		case '\\':
			i++
		case '`':
			if end := skipCodeSpan(src, i); end > i {
				i = end - 1
			}
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func skipCodeSpan(src []byte, at int) int {
	run := 0
	for at+run < len(src) && src[at+run] == '`' {
		run++
	}
	if run == 0 {
		return at
	}
	for i := at + run; i < len(src); {
		if src[i] != '`' {
			i++
			continue
		}
		closing := 0
		for i+closing < len(src) && src[i+closing] == '`' {
			closing++
		}
		if closing == run {
			return i + closing
		}
		i += closing
	}
	return at + run
}

func parseLinkSuffix(src []byte, open, closeAt int) (int, string) {
	if closeAt < 0 {
		return open, ""
	}
	pos := closeAt + 1
	if pos < len(src) && src[pos] == '(' {
		if end, ok := scanInlineDestination(src, pos); ok {
			return end, ""
		}
		return closeAt + 1, ""
	}
	if pos < len(src) && src[pos] == '[' {
		if labelEnd := scanLabelEnd(src, pos); labelEnd > pos {
			raw := src[pos+1 : labelEnd]
			if len(raw) == 0 {
				return labelEnd + 1, normalizeLabel(string(src[open+1 : closeAt]))
			}
			return labelEnd + 1, normalizeLabel(string(raw))
		}
	}
	return closeAt + 1, normalizeLabel(string(src[open+1 : closeAt]))
}

func scanInlineDestination(src []byte, open int) (int, bool) {
	depth := 0
	var quote byte
	for i := open; i < len(src); i++ {
		c := src[i]
		if c == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1, true
			}
		}
	}
	return 0, false
}

func scanLabelEnd(src []byte, open int) int {
	for i := open + 1; i < len(src); i++ {
		switch src[i] {
		case '\\':
			i++
		case '[':
			return -1
		case ']':
			return i
		}
	}
	return -1
}

func normalizeLabel(raw string) string {
	return util.ToLinkReference([]byte(raw))
}
