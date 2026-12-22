package main

import (
	"bytes"
	"fmt"
	stdhtml "html"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var mdParser = goldmark.New(goldmark.WithExtensions(extension.Table, extension.Footnote)).Parser()

var (
	schemeRe           = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	citationRe         = regexp.MustCompile(`\[\d+\]`)
	h1Re               = regexp.MustCompile(`^#\s+(.+?)\s*#*\s*$`)
	fenceStartRe       = regexp.MustCompile("^\\s*(`{3,}|~{3,})")
	slugRe             = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	mathPlaceholderRe  = regexp.MustCompile(`WXMATHPH(\d{6})X`)
	rawTableRe         = regexp.MustCompile(`(?is)<table\b[^>]*>.*?</table>`)
	tablePlaceholderRe = regexp.MustCompile(`WXTABLEPH(\d{6})X`)
	tableBlockRe       = regexp.MustCompile(`(?s)<p>\s*WXTABLEPH(\d{6})X\s*</p>`)
	tableTagRe         = regexp.MustCompile(`(?is)<\s*(/?)\s*([a-z][a-z0-9]*)\b([^>]*)>`)
	tableAttrRe        = regexp.MustCompile(`(?i)\b(colspan|rowspan)\s*=\s*["']?\s*(\d+)\s*["']?`)
)

const (
	mathPlaceholderPrefix  = "WXMATHPH"
	mathPlaceholderSuffix  = "X"
	tablePlaceholderPrefix = "WXTABLEPH"
	tablePlaceholderSuffix = "X"
)

var allowedTableTags = map[string]bool{
	"table": true, "thead": true, "tbody": true, "tfoot": true,
	"tr": true, "td": true, "th": true,
}

// mathItem is a LaTeX span protected from Markdown parsing before rendering.
type mathItem struct {
	tex     string
	display bool
}

func mathPlaceholder(i int) string {
	return fmt.Sprintf("%s%06d%s", mathPlaceholderPrefix, i, mathPlaceholderSuffix)
}

// prepareMath replaces $...$ and $$...$$ spans with plain placeholders before
// goldmark parses the document, so LaTeX backslashes, braces and underscores
// are not consumed as Markdown escapes or emphasis. Dollar amounts such as
// "$5" are left alone.
func prepareMath(md []byte) ([]byte, []mathItem) {
	s := string(md)
	n := len(s)
	var out strings.Builder
	out.Grow(n)
	var items []mathItem
	i := 0
	for i < n {
		if i == 0 || s[i-1] == '\n' {
			lineEnd := strings.IndexByte(s[i:], '\n')
			end := n
			if lineEnd >= 0 {
				end = i + lineEnd
			}
			line := s[i:end]
			if fence := fenceStartRe.FindString(line); fence != "" {
				marker := strings.TrimSpace(fence)[0]
				copyEnd := end
				if copyEnd < n {
					copyEnd++
				}
				out.WriteString(s[i:copyEnd])
				i = copyEnd
				for i < n {
					ls := i
					le := strings.IndexByte(s[i:], '\n')
					e := n
					if le >= 0 {
						e = i + le
					}
					cl := e
					if cl < n {
						cl++
					}
					out.WriteString(s[ls:cl])
					i = cl
					trimmed := strings.TrimSpace(s[ls:e])
					if len(trimmed) >= 3 && trimmed[0] == marker && strings.Trim(trimmed, string(marker)) == "" {
						break
					}
				}
				continue
			}
		}
		c := s[i]
		switch {
		case c == '\\':
			out.WriteByte(c)
			if i+1 < n {
				out.WriteByte(s[i+1])
				i += 2
			} else {
				i++
			}
		case c == '`':
			j := i
			for j < n && s[j] == '`' {
				j++
			}
			run := s[i:j]
			if k := strings.Index(s[j:], run); k >= 0 {
				end := j + k + len(run)
				out.WriteString(s[i:end])
				i = end
			} else {
				out.WriteString(run)
				i = j
			}
		case c == '$' && i+1 < n && s[i+1] == '$':
			if j := strings.Index(s[i+2:], "$$"); j >= 0 {
				end := i + 2 + j
				tex := strings.TrimSpace(s[i+2 : end])
				// A real display formula is short and contains no prose/page
				// markers. Unbalanced currency "$" can create a long fake span.
				if tex != "" && len(tex) < 1000 && !strings.Contains(tex, "\n\n") &&
					!strings.Contains(tex, "<!--") && !strings.Contains(tex, "\n#") &&
					!strings.Contains(tex, "[^") {
					out.WriteString(mathPlaceholder(len(items)))
					items = append(items, mathItem{tex: tex, display: true})
					i = end + 2
					continue
				}
			}
			out.WriteString("$$")
			i += 2
		case c == '$':
			if tex, end, ok := scanInlineMath(s, i); ok {
				out.WriteString(mathPlaceholder(len(items)))
				items = append(items, mathItem{tex: tex, display: false})
				i = end
				continue
			}
			out.WriteByte('$')
			i++
		default:
			out.WriteByte(c)
			i++
		}
	}
	return []byte(out.String()), items
}

func scanInlineMath(s string, start int) (string, int, bool) {
	n := len(s)
	j := start + 1
	if j >= n {
		return "", 0, false
	}
	c := s[j]
	if c == ' ' || c == '\t' || c == '\n' || c == '$' {
		return "", 0, false
	}
	// Reject currency amounts like "$5 " or "$1,200.50 ".
	if c >= '0' && c <= '9' {
		k := j
		for k < n && ((s[k] >= '0' && s[k] <= '9') || s[k] == ',' || s[k] == '.') {
			k++
		}
		if k < n && (s[k] == ' ' || s[k] == '\t' || s[k] == '\n') {
			return "", 0, false
		}
	}
	for k := j; k < n; k++ {
		switch s[k] {
		case '\n':
			return "", 0, false
		case '\\':
			if k+1 >= n || s[k+1] == '\n' {
				return "", 0, false
			}
			k++
		case '$':
			if k == j || s[k-1] == ' ' || s[k-1] == '\t' {
				continue
			}
			if k+1 < n && ((s[k+1] >= '0' && s[k+1] <= '9') || s[k+1] == '$') {
				continue
			}
			tex := strings.TrimSpace(s[start+1 : k])
			if tex == "" || len(tex) > 400 || strings.Contains(tex, "<!--") ||
				strings.Contains(tex, "\n#") || strings.Contains(tex, "[^") {
				return "", 0, false
			}
			return tex, k + 1, true
		}
	}
	return "", 0, false
}

func expandMathPlaceholders(s string, items []mathItem) string {
	if len(items) == 0 || !strings.Contains(s, mathPlaceholderPrefix) {
		return s
	}
	return mathPlaceholderRe.ReplaceAllStringFunc(s, func(m string) string {
		idx, err := strconv.Atoi(m[len(mathPlaceholderPrefix) : len(m)-len(mathPlaceholderSuffix)])
		if err != nil || idx < 0 || idx >= len(items) {
			return m
		}
		return items[idx].tex
	})
}

func injectMath(html string, items []mathItem) string {
	if len(items) == 0 || !strings.Contains(html, mathPlaceholderPrefix) {
		return html
	}
	return mathPlaceholderRe.ReplaceAllStringFunc(html, func(m string) string {
		idx, err := strconv.Atoi(m[len(mathPlaceholderPrefix) : len(m)-len(mathPlaceholderSuffix)])
		if err != nil || idx < 0 || idx >= len(items) {
			return m
		}
		it := items[idx]
		class := "math-inline"
		display := "0"
		if it.display {
			class = "math-display"
			display = "1"
		}
		escaped := stdhtml.EscapeString(it.tex)
		return `<span class="` + class + `" data-math-display="` + display + `" data-math-tex="` + escaped + `">` + escaped + `</span>`
	})
}

// prepareTables replaces raw HTML table blocks (as emitted by PDF extractors)
// with placeholders so they can be sanitized and re-inserted after Markdown
// parsing. All other raw HTML stays blocked by goldmark.
func prepareTables(md string) (string, []string, []string) {
	var tables []string
	var plains []string
	out := rawTableRe.ReplaceAllStringFunc(md, func(raw string) string {
		idx := len(tables)
		tables = append(tables, sanitizeTableHTML(raw))
		plains = append(plains, tablePlainText(raw))
		return fmt.Sprintf("%s%06d%s", tablePlaceholderPrefix, idx, tablePlaceholderSuffix)
	})
	return out, tables, plains
}

func sanitizeTableHTML(raw string) string {
	var b strings.Builder
	last := 0
	for _, loc := range tableTagRe.FindAllStringSubmatchIndex(raw, -1) {
		b.WriteString(stdhtml.EscapeString(stdhtml.UnescapeString(raw[last:loc[0]])))
		last = loc[1]
		closing := raw[loc[2]:loc[3]] == "/"
		name := strings.ToLower(raw[loc[4]:loc[5]])
		if !allowedTableTags[name] {
			continue
		}
		b.WriteByte('<')
		if closing {
			b.WriteByte('/')
		}
		b.WriteString(name)
		if !closing {
			for _, attr := range tableAttrRe.FindAllStringSubmatch(raw[loc[6]:loc[7]], -1) {
				b.WriteByte(' ')
				b.WriteString(strings.ToLower(attr[1]))
				b.WriteString(`="`)
				b.WriteString(attr[2])
				b.WriteByte('"')
			}
		}
		b.WriteByte('>')
	}
	b.WriteString(stdhtml.EscapeString(stdhtml.UnescapeString(raw[last:])))
	return b.String()
}

func tablePlainText(raw string) string {
	text := tableTagRe.ReplaceAllString(raw, " ")
	return strings.Join(strings.Fields(stdhtml.UnescapeString(text)), " ")
}

func expandTablePlaceholders(s string, plains []string) string {
	if len(plains) == 0 || !strings.Contains(s, tablePlaceholderPrefix) {
		return s
	}
	return tablePlaceholderRe.ReplaceAllStringFunc(s, func(m string) string {
		idx, err := strconv.Atoi(m[len(tablePlaceholderPrefix) : len(m)-len(tablePlaceholderSuffix)])
		if err != nil || idx < 0 || idx >= len(plains) {
			return m
		}
		return " " + plains[idx] + " "
	})
}

func injectTables(html string, tables []string) string {
	if len(tables) == 0 || !strings.Contains(html, tablePlaceholderPrefix) {
		return html
	}
	html = tableBlockRe.ReplaceAllStringFunc(html, func(m string) string {
		sm := tablePlaceholderRe.FindString(m)
		if sm == "" {
			return m
		}
		idx, err := strconv.Atoi(sm[len(tablePlaceholderPrefix) : len(sm)-len(tablePlaceholderSuffix)])
		if err != nil || idx < 0 || idx >= len(tables) {
			return m
		}
		return tables[idx]
	})
	return tablePlaceholderRe.ReplaceAllStringFunc(html, func(m string) string {
		idx, err := strconv.Atoi(m[len(tablePlaceholderPrefix) : len(m)-len(tablePlaceholderSuffix)])
		if err != nil || idx < 0 || idx >= len(tables) {
			return m
		}
		return tables[idx]
	})
}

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
	processed, math := prepareMath(md)
	processedStr, _, tables := prepareTables(string(processed))
	processed = []byte(processedStr)
	doc := mdParser.Parse(text.NewReader(processed))
	prep := prepareDocument(doc, processed, sourcePath, math)

	title := ""
	if len(prep.headings) > 0 && prep.headings[0].Level == 1 {
		title = prep.headings[0].Text
	}
	if title == "" {
		title = strings.TrimSuffix(path.Base(sourcePath), ".md")
	}

	summary := extractSummary(md)
	plain := strings.Join(strings.Fields(extractPlainText(doc, processed, math, tables)), " ")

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
	processed, math := prepareMath(md)
	processedStr, tables, tablesPlain := prepareTables(string(processed))
	processed = []byte(processedStr)
	doc := mdParser.Parse(text.NewReader(processed))
	prep := prepareDocument(doc, processed, sourcePath, math)

	info := DocInfo{
		Title:     strings.TrimSuffix(path.Base(sourcePath), ".md"),
		Headings:  prep.headings,
		OutPages:  prep.outPages,
		Summary:   extractSummary(md),
		PlainText: strings.Join(strings.Fields(extractPlainText(doc, processed, math, tablesPlain)), " "),
	}
	if len(prep.headings) > 0 && prep.headings[0].Level == 1 {
		info.Title = prep.headings[0].Text
	}

	cr := &customRenderer{
		sourcePath: sourcePath,
		headingIDs: prep.headingIDs,
		blocked:    prep.blocked,
		math:       math,
	}
	g := goldmark.New(
		goldmark.WithExtensions(extension.Table, extension.Footnote),
		goldmark.WithRendererOptions(
			renderer.WithNodeRenderers(util.Prioritized(cr, 100)),
		),
	)

	var buf bytes.Buffer
	if err := g.Renderer().Render(&buf, processed, doc); err != nil {
		return info, "", fmt.Errorf("render markdown: %w", err)
	}
	html := injectTables(buf.String(), tables)
	html = addCitationMarks(html)
	html = injectMath(html, math)
	return info, html, nil
}

type preparedDoc struct {
	headings   []Heading
	headingIDs map[ast.Node]string
	blocked    map[ast.Node]bool
	outPages   []string
}

func prepareDocument(doc ast.Node, source []byte, sourcePath string, math []mathItem) preparedDoc {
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
			text := expandMathPlaceholders(plainText(node, source), math)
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

func extractPlainText(doc ast.Node, source []byte, math []mathItem, tables []string) string {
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
	text := expandMathPlaceholders(b.String(), math)
	return expandTablePlaceholders(text, tables)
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
	math       []mathItem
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
	alt := expandMathPlaceholders(plainText(n, source), c.math)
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
