package main

import (
	"bytes"
	"fmt"
	stdhtml "html"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var mdParser = goldmark.New(goldmark.WithExtensions(extension.Table)).Parser()

var (
	schemeRe     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	citationRe   = regexp.MustCompile(`\[\d+\]`)
	h1Re         = regexp.MustCompile(`^#\s+(.+?)\s*#*\s*$`)
	fenceStartRe = regexp.MustCompile("^\\s*(`{3,}|~{3,})")
	slugRe       = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

// DocInfo is metadata extracted from a single Markdown document.
type DocInfo struct {
	Title     string
	Summary   string
	PlainText string
	Headings  []Heading
	OutPages  []string
}

type resolvedLink struct {
	URL      string
	External bool
	Valid    bool
	RepoPath string
	PageSlug string
}

// AnalyzeMarkdown parses Markdown and extracts metadata without rendering HTML.
func AnalyzeMarkdown(sourcePath string, md []byte) DocInfo {
	doc := mdParser.Parse(text.NewReader(md))
	prep := prepareDocument(doc, md, sourcePath)

	title := ""
	if len(prep.headings) > 0 && prep.headings[0].Level == 1 {
		title = prep.headings[0].Text
	}
	if title == "" {
		title = strings.TrimSuffix(path.Base(sourcePath), ".md")
	}

	summary := extractSummary(md)
	plain := strings.Join(strings.Fields(extractPlainText(doc, md)), " ")

	return DocInfo{
		Title:     title,
		Summary:   summary,
		PlainText: plain,
		Headings:  prep.headings,
		OutPages:  prep.outPages,
	}
}

// RenderMarkdown converts Markdown to HTML using the wiki rendering rules.
func RenderMarkdown(sourcePath string, md []byte) (DocInfo, string, error) {
	doc := mdParser.Parse(text.NewReader(md))
	prep := prepareDocument(doc, md, sourcePath)

	info := DocInfo{
		Title:     strings.TrimSuffix(path.Base(sourcePath), ".md"),
		Headings:  prep.headings,
		OutPages:  prep.outPages,
		Summary:   extractSummary(md),
		PlainText: strings.Join(strings.Fields(extractPlainText(doc, md)), " "),
	}
	if len(prep.headings) > 0 && prep.headings[0].Level == 1 {
		info.Title = prep.headings[0].Text
	}

	cr := &customRenderer{
		sourcePath: sourcePath,
		headingIDs: prep.headingIDs,
		blocked:    prep.blocked,
	}
	g := goldmark.New(
		goldmark.WithExtensions(extension.Table),
		goldmark.WithRendererOptions(
			renderer.WithNodeRenderers(util.Prioritized(cr, 100)),
		),
	)

	var buf bytes.Buffer
	if err := g.Renderer().Render(&buf, md, doc); err != nil {
		return info, "", fmt.Errorf("render markdown: %w", err)
	}
	return info, addCitationMarks(buf.String()), nil
}

type preparedDoc struct {
	headings   []Heading
	headingIDs map[ast.Node]string
	blocked    map[ast.Node]bool
	outPages   []string
}

func prepareDocument(doc ast.Node, source []byte, sourcePath string) preparedDoc {
	prep := preparedDoc{
		headingIDs: map[ast.Node]string{},
		blocked:    map[ast.Node]bool{},
	}
	seenHeadings := map[string]int{}
	seenPages := map[string]bool{}

	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := n.(type) {
		case *ast.Heading:
			text := plainText(node, source)
			if text == "" {
				text = "section"
			}
			id := text
			if count := seenHeadings[id]; count > 0 {
				id = fmt.Sprintf("%s-%d", text, count+1)
			}
			seenHeadings[text]++
			prep.headings = append(prep.headings, Heading{Level: node.Level, Text: text, ID: id})
			prep.headingIDs[node] = id
		case *ast.Link:
			res := resolveDestination(sourcePath, string(node.Destination))
			if !res.Valid {
				prep.blocked[node] = true
				node.Destination = []byte("#")
				return ast.WalkContinue, nil
			}
			node.Destination = []byte(res.URL)
			if res.PageSlug != "" && !seenPages[res.PageSlug] {
				seenPages[res.PageSlug] = true
				prep.outPages = append(prep.outPages, res.PageSlug)
			}
		case *ast.Image:
			res := resolveDestination(sourcePath, string(node.Destination))
			if !res.Valid {
				prep.blocked[node] = true
				node.Destination = []byte("#")
				return ast.WalkContinue, nil
			}
			node.Destination = []byte(res.URL)
		}
		return ast.WalkContinue, nil
	})
	return prep
}

func resolveDestination(sourcePath, dest string) resolvedLink {
	dest = strings.TrimSpace(dest)
	if dest == "" {
		return resolvedLink{}
	}
	if schemeRe.MatchString(dest) {
		scheme := strings.ToLower(dest[:strings.Index(dest, ":")])
		switch scheme {
		case "http", "https", "mailto":
			return resolvedLink{URL: dest, External: true, Valid: true}
		default:
			return resolvedLink{}
		}
	}
	if strings.HasPrefix(dest, "//") {
		return resolvedLink{}
	}

	pathPart, fragment, hasFragment := strings.Cut(dest, "#")
	if pathPart == "" {
		if !hasFragment || fragment == "" {
			return resolvedLink{}
		}
		return resolvedLink{URL: "#" + url.PathEscape(fragment), Valid: true}
	}
	if strings.HasPrefix(pathPart, "/") {
		return resolvedLink{}
	}

	decoded, err := url.PathUnescape(pathPart)
	if err != nil {
		return resolvedLink{}
	}
	clean := path.Clean(path.Join(path.Dir(sourcePath), decoded))
	if clean == ".." || strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "/") {
		return resolvedLink{}
	}

	var route string
	slug := ""
	switch {
	case strings.HasPrefix(clean, "wiki/") && strings.HasSuffix(clean, ".md"):
		slug = strings.TrimSuffix(strings.TrimPrefix(clean, "wiki/"), ".md")
		if strings.Contains(slug, "/") || !slugRe.MatchString(slug) {
			return resolvedLink{}
		}
		route = "/wiki/" + url.PathEscape(slug)
	case strings.HasPrefix(clean, "sources/"):
		route = "/sources/" + escapeURLPath(strings.TrimPrefix(clean, "sources/"))
	case strings.HasPrefix(clean, "assets/"):
		route = "/assets/" + escapeURLPath(strings.TrimPrefix(clean, "assets/"))
	default:
		return resolvedLink{}
	}
	if hasFragment && fragment != "" {
		route += "#" + url.PathEscape(fragment)
	}
	return resolvedLink{URL: route, Valid: true, RepoPath: clean, PageSlug: slug}
}

func escapeURLPath(p string) string {
	parts := strings.Split(p, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func plainText(n ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(child ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := child.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(source))
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

func extractPlainText(doc ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := n.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(source))
			if t.SoftLineBreak() || t.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.Paragraph, *ast.Heading, *ast.ListItem, *ast.Blockquote:
			b.WriteByte(' ')
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

func extractSummary(md []byte) string {
	lines := strings.Split(strings.ReplaceAll(strings.ReplaceAll(string(md), "\r\n", "\n"), "\r", "\n"), "\n")
	inFence := false
	h1Index := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fenceStartRe.MatchString(trimmed) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if h1Re.MatchString(trimmed) {
			h1Index = i
			break
		}
	}
	if h1Index < 0 {
		return ""
	}
	j := h1Index + 1
	for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
		j++
	}
	var quoted []string
	for j < len(lines) {
		trimmed := strings.TrimSpace(lines[j])
		if !strings.HasPrefix(trimmed, ">") {
			break
		}
		content := strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))
		if content != "" {
			quoted = append(quoted, content)
		}
		j++
	}
	return strings.Join(quoted, " ")
}

type customRenderer struct {
	sourcePath string
	headingIDs map[ast.Node]string
	blocked    map[ast.Node]bool
}

func (c *customRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindHeading, c.renderHeading)
	reg.Register(ast.KindLink, c.renderLink)
	reg.Register(ast.KindImage, c.renderImage)
}

func (c *customRenderer) renderHeading(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*ast.Heading)
	if entering {
		_, _ = w.WriteString("<h")
		_ = w.WriteByte("0123456"[n.Level])
		id := c.headingIDs[n]
		_, _ = w.WriteString(` id="`)
		_, _ = w.WriteString(stdhtml.EscapeString(id))
		_, _ = w.WriteString(`">`)
	} else {
		_, _ = w.WriteString("</h")
		_ = w.WriteByte("0123456"[n.Level])
		_, _ = w.WriteString(">\n")
	}
	return ast.WalkContinue, nil
}

func (c *customRenderer) renderLink(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*ast.Link)
	if entering {
		if c.blocked[n] {
			_, _ = w.WriteString(`<span class="blocked-link">`)
			return ast.WalkContinue, nil
		}
		dest := string(n.Destination)
		_, _ = w.WriteString(`<a href="`)
		_, _ = w.WriteString(stdhtml.EscapeString(dest))
		_ = w.WriteByte('"')
		if n.Title != nil {
			_, _ = w.WriteString(` title="`)
			_, _ = w.WriteString(stdhtml.EscapeString(string(n.Title)))
			_ = w.WriteByte('"')
		}
		if isExternalDest(dest) {
			_, _ = w.WriteString(` class="external" rel="noopener noreferrer" target="_blank"`)
		} else if isInternalNavRoute(dest) {
			_, _ = w.WriteString(` hx-get="`)
			_, _ = w.WriteString(stdhtml.EscapeString(dest))
			_, _ = w.WriteString(`" hx-target="#content" hx-push-url="true"`)
		}
		_ = w.WriteByte('>')
	} else {
		if c.blocked[n] {
			_, _ = w.WriteString("</span>")
		} else {
			_, _ = w.WriteString("</a>")
		}
	}
	return ast.WalkContinue, nil
}

func (c *customRenderer) renderImage(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.Image)
	alt := plainText(n, source)
	if c.blocked[n] {
		_, _ = w.WriteString(`<span class="blocked-image">`)
		_, _ = w.WriteString(stdhtml.EscapeString(alt))
		_, _ = w.WriteString(`</span>`)
		return ast.WalkSkipChildren, nil
	}
	_, _ = w.WriteString(`<img src="`)
	_, _ = w.WriteString(stdhtml.EscapeString(string(n.Destination)))
	_, _ = w.WriteString(`" alt="`)
	_, _ = w.WriteString(stdhtml.EscapeString(alt))
	_ = w.WriteByte('"')
	if n.Title != nil {
		_, _ = w.WriteString(` title="`)
		_, _ = w.WriteString(stdhtml.EscapeString(string(n.Title)))
		_ = w.WriteByte('"')
	}
	_, _ = w.WriteString(` loading="lazy">`)
	return ast.WalkSkipChildren, nil
}

func isExternalDest(dest string) bool {
	return strings.HasPrefix(dest, "http://") || strings.HasPrefix(dest, "https://") || strings.HasPrefix(dest, "mailto:")
}

func isInternalNavRoute(dest string) bool {
	if strings.Contains(dest, "#") {
		return false
	}
	return (strings.HasPrefix(dest, "/wiki/") || strings.HasPrefix(dest, "/sources/")) && !strings.HasSuffix(dest, "/")
}

var (
	htmlTagRe = regexp.MustCompile(`(?s)<[^>]*>`)
	tagNameRe = regexp.MustCompile(`^<\s*/?\s*([A-Za-z0-9]+)`)
)

// addCitationMarks wraps bare [N] citation markers in text nodes (outside
// code/pre/link) as <sup class="cite">. It works on rendered HTML because
// goldmark splits bracketed literals across multiple inline nodes.
func addCitationMarks(html string) string {
	skipTags := map[string]bool{"code": true, "pre": true, "a": true, "script": true, "style": true}
	var out strings.Builder
	var skipStack []string
	last := 0

	writeText := func(s string) {
		if len(skipStack) > 0 || !strings.Contains(s, "[") {
			out.WriteString(s)
			return
		}
		out.WriteString(citationRe.ReplaceAllStringFunc(s, func(m string) string {
			return `<sup class="cite">` + m + `</sup>`
		}))
	}

	for _, loc := range htmlTagRe.FindAllStringIndex(html, -1) {
		writeText(html[last:loc[0]])
		tag := html[loc[0]:loc[1]]
		out.WriteString(tag)
		last = loc[1]

		nameMatch := tagNameRe.FindStringSubmatch(tag)
		if nameMatch == nil {
			continue
		}
		name := strings.ToLower(nameMatch[1])
		if !skipTags[name] {
			continue
		}
		closing := strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(tag, "<")), "/")
		selfClosing := strings.HasSuffix(strings.TrimSpace(strings.TrimSuffix(tag, ">")), "/")
		if closing {
			if len(skipStack) > 0 && skipStack[len(skipStack)-1] == name {
				skipStack = skipStack[:len(skipStack)-1]
			}
		} else if !selfClosing {
			skipStack = append(skipStack, name)
		}
	}
	writeText(html[last:])
	return out.String()
}
