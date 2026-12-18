package document

import (
	"bytes"
	"cmp"
	"slices"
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
	slices.SortStableFunc(links, func(a, b Link) int {
		return cmp.Compare(a.Span.Start, b.Span.Start)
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
		if image {
			// findOpeningBracket only accepts an image bracket preceded by '!'.
			start = open - 1
		}
		closeAt := closeBracket(src, open)
		end, label := parseLinkSuffix(src, open, closeAt)
		link.Label = label
		link.Span = Span{Start: start, End: end}
		link.TargetSpan = inlineTargetSpan(src, closeAt)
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
	targetSpan := Span{}
	if span.End-span.Start >= 2 && src[span.Start] == '<' && src[span.End-1] == '>' {
		targetSpan = Span{Start: span.Start + 1, End: span.End - 1}
	} else if spanValid(span, srcLen) && span.End > span.Start {
		targetSpan = span
	}
	return Link{Text: text, Target: dest, Span: span, TargetSpan: targetSpan}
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
			i = skipCodeSpan(src, i) - 1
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

// skipCodeSpan is called only with src[at] == '`', so the opening run is at
// least one byte long.
func skipCodeSpan(src []byte, at int) int {
	run := 1
	for at+run < len(src) && src[at+run] == '`' {
		run++
	}
	for i := at + run; i < len(src); {
		if src[i] != '`' {
			i++
			continue
		}
		closing := 1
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

func inlineTargetSpan(src []byte, closeAt int) Span {
	if closeAt < 0 {
		return Span{}
	}
	pos := closeAt + 1
	if pos >= len(src) || src[pos] != '(' {
		return Span{}
	}
	i := pos + 1
	for i < len(src) && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
		i++
	}
	if i >= len(src) {
		return Span{}
	}
	if src[i] == '<' {
		start := i + 1
		for j := start; j < len(src); j++ {
			if src[j] == '\\' {
				j++
				continue
			}
			if src[j] == '>' {
				return Span{Start: start, End: j}
			}
		}
		return Span{}
	}
	start := i
	for i < len(src) {
		c := src[i]
		if c == '\\' {
			i += 2
			continue
		}
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == ')' {
			break
		}
		i++
	}
	if i < start {
		i = start
	}
	return Span{Start: start, End: i}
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
