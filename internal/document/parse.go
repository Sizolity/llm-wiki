package document

import (
	"bytes"
	"cmp"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"karo/internal/utils"
)

// Parse reads one page file. pagePath is the workspace-relative address and is
// kept verbatim; only byte-level validity and the optional wiki-meta comment
// produce diagnostics.
func Parse(pagePath string, src []byte) (Document, error) {
	if _, err := cleanPagePath(pagePath); err != nil {
		return Document{}, ErrInvalidPath
	}
	if !bytesValidText(src) {
		return Document{}, ErrNotText
	}

	doc := Document{
		Path:     pagePath,
		Sections: []Section{},
		Links:    []Link{},
		Defs:     []Definition{},
		Diags:    []Diagnostic{},
	}
	parseMeta(src, &doc)

	md := goldmark.New()
	pc := parser.NewContext()
	root := md.Parser().Parse(text.NewReader(src), parser.WithContext(pc))

	flat := collectHeadings(root, src)
	doc.Sections = buildSections(flat, len(src))
	doc.Title = titleFor(flat, pagePath)
	doc.Links = collectLinks(root, src, len(src))
	doc.Defs = collectDefs(src, pc.References())
	return doc, nil
}

func bytesValidText(src []byte) bool {
	if bytes.IndexByte(src, 0) >= 0 {
		return false
	}
	return utf8.Valid(src)
}

type flatHeading struct {
	heading Heading
	start   int
}

func collectHeadings(root ast.Node, src []byte) []flatHeading {
	slugs := newSlugger()
	var out []flatHeading
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok || n.Parent() != root {
			return ast.WalkContinue, nil
		}
		start, end := headingLineBounds(h, src, len(src))
		text := collapseSpace(string(h.Text(src)))
		out = append(out, flatHeading{
			heading: Heading{
				Level: h.Level,
				Text:  text,
				Slug:  slugs.next(text),
				Span:  Span{Start: start, End: end},
			},
			start: start,
		})
		return ast.WalkContinue, nil
	})
	return out
}

func headingLineBounds(h *ast.Heading, src []byte, srcLen int) (int, int) {
	lines := h.Lines()
	if lines == nil || lines.Len() == 0 {
		return 0, 0
	}
	first := lines.At(0)
	start := first.Start
	for start > 0 && src[start-1] != '\n' {
		start--
	}
	last := lines.At(lines.Len() - 1)
	end := max(min(last.Stop, srcLen), start)
	return start, end
}

func buildSections(flat []flatHeading, srcLen int) []Section {
	type node struct {
		section  Section
		children []*node
	}
	var roots []*node
	var stack []*node
	for _, f := range flat {
		cur := &node{section: Section{Heading: f.heading, Span: Span{Start: f.start, End: srcLen}}}
		for len(stack) > 0 && stack[len(stack)-1].section.Heading.Level >= f.heading.Level {
			stack[len(stack)-1].section.Span.End = f.start
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			parent := stack[len(stack)-1]
			parent.children = append(parent.children, cur)
		} else {
			roots = append(roots, cur)
		}
		stack = append(stack, cur)
	}
	out := make([]Section, 0, len(roots))
	var convert func(*node) Section
	convert = func(n *node) Section {
		s := n.section
		if len(n.children) > 0 {
			s.Children = make([]Section, 0, len(n.children))
			for _, c := range n.children {
				s.Children = append(s.Children, convert(c))
			}
		}
		return s
	}
	for _, r := range roots {
		out = append(out, convert(r))
	}
	return out
}

func titleFor(flat []flatHeading, pagePath string) string {
	for _, f := range flat {
		if f.heading.Level == 1 && f.heading.Text != "" {
			return f.heading.Text
		}
	}
	return fallbackTitle(pagePath)
}

// IsPagePath reports whether rel has the .md page extension.
func IsPagePath(rel string) bool {
	return strings.HasSuffix(rel, ".md")
}

// ValidatePagePath applies the page-format path contract (portable relative
// path with the page extension) and returns the canonical path.
func ValidatePagePath(raw string) (string, error) {
	return cleanPagePath(raw)
}

func cleanPagePath(raw string) (string, error) {
	clean, err := utils.CleanPath(raw, false)
	if err != nil {
		return "", err
	}
	if !IsPagePath(clean) {
		return "", errors.New("parse: page path must end with .md")
	}
	return clean, nil
}

func fallbackTitle(pagePath string) string {
	base := utils.BaseName(pagePath)
	base = strings.TrimSuffix(base, ".md")
	if base == "" || base == "." {
		return pagePath
	}
	return base
}

func collapseSpace(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func collectDefs(src []byte, refs []parser.Reference) []Definition {
	if len(refs) == 0 {
		return []Definition{}
	}
	targets := make(map[string]string, len(refs))
	for _, ref := range refs {
		label := normalizeLabel(string(ref.Label()))
		if _, exists := targets[label]; !exists {
			targets[label] = string(ref.Destination())
		}
	}

	found := make(map[string]bool, len(targets))
	defs := make([]Definition, 0, len(targets))
	inFence := false
	var fenceChar byte
	fenceLen := 0
	lineStart := 0
	for _, lineBytes := range bytes.SplitAfter(src, []byte("\n")) {
		start := lineStart
		lineBytes = bytes.TrimSuffix(lineBytes, []byte("\n"))
		lineEnd := start + len(lineBytes)
		lineStart = lineEnd + 1
		rawLine := strings.TrimSuffix(string(lineBytes), "\r")
		trimmed := strings.TrimLeft(rawLine, " ")
		indent := len(rawLine) - len(trimmed)

		if indent <= 3 {
			if marker, n, ok := fenceStart(trimmed); ok {
				if !inFence {
					inFence, fenceChar, fenceLen = true, marker, n
				} else if marker == fenceChar && n >= fenceLen && strings.TrimSpace(trimmed[n:]) == "" {
					inFence = false
				}
				continue
			}
		}

		if !inFence && indent <= 3 && strings.HasPrefix(trimmed, "[") {
			closeAt := -1
			for i := 1; i < len(trimmed); i++ {
				if trimmed[i] == '\\' {
					i++
					continue
				}
				if trimmed[i] == ']' {
					closeAt = i
					break
				}
			}
			if closeAt > 1 {
				between := trimmed[closeAt+1:]
				rest := strings.TrimLeft(between, " \t")
				if strings.HasPrefix(rest, ":") {
					label := normalizeLabel(trimmed[1:closeAt])
					if _, ok := targets[label]; ok && !found[label] {
						found[label] = true
						targetSpan := definitionTargetSpan(rawLine, trimmed, indent, closeAt, between, rest, start)
						defs = append(defs, Definition{
							Label:      label,
							Target:     targets[label],
							Span:       Span{Start: start, End: lineEnd},
							TargetSpan: targetSpan,
						})
					}
				}
			}
		}
	}

	// Multi-line definitions still resolve in goldmark; keep a deterministic
	// entry even when the single-line scanner above could not attach a span.
	for label, target := range targets {
		if !found[label] {
			defs = append(defs, Definition{Label: label, Target: target})
		}
	}
	slices.SortFunc(defs, func(a, b Definition) int {
		if c := cmp.Compare(a.Span.Start, b.Span.Start); c != 0 {
			return c
		}
		return strings.Compare(a.Label, b.Label)
	})
	return defs
}

func definitionTargetSpan(rawLine, trimmed string, indent, closeAt int, between, rest string, lineStart int) Span {
	ws := len(between) - len(rest)
	afterColon := rest[1:]
	skip := len(afterColon) - len(strings.TrimLeft(afterColon, " \t"))
	dest := afterColon[skip:]
	if dest == "" {
		return Span{}
	}
	base := lineStart + indent + closeAt + 1 + ws + 1 + skip
	if base >= lineStart+len(rawLine) {
		return Span{}
	}
	if dest[0] == '<' {
		if end := strings.IndexByte(dest[1:], '>'); end >= 0 {
			return Span{Start: base + 1, End: base + 1 + end}
		}
		return Span{}
	}
	end := 0
	for end < len(dest) && dest[end] != ' ' && dest[end] != '\t' {
		end++
	}
	if end == 0 {
		return Span{}
	}
	return Span{Start: base, End: base + end}
}

func fenceStart(trimmed string) (byte, int, bool) {
	if len(trimmed) < 3 || (trimmed[0] != '`' && trimmed[0] != '~') {
		return 0, 0, false
	}
	ch := trimmed[0]
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < 3 {
		return 0, 0, false
	}
	return ch, n, true
}
