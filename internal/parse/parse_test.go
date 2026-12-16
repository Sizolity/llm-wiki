package parse

import (
	"errors"
	"strings"
	"testing"
)

const samplePage = `<!-- wiki-meta
id: pg_markdown_extra
-->
# Markdown Extra

# 定义

**Markdown Extra** 是对 [Markdown][p-markdown] 的扩展，详见 [官网](https://commonmark.org)。
图片：![标识][i-logo]
代码中的 ` + "`[假链接][p-ghost]`" + ` 不算。

` + "```" + `md
# 不是标题
[假链接][p-ghost]
` + "```" + `

> ## 引用块里的标题不算大纲

# 引用

1. [Gruber][c-gruber]

<!-- 嵌入 -->
[p-markdown]: ./markdown.md
[p-ghost]: ./ghost.md
[c-gruber]: ./sources/llm-wiki-original.md#gruber
[i-logo]: ./assets/logo.svg
`

func TestParseStructuredPage(t *testing.T) {
	doc, err := Parse("wiki/markdown-extra.md", []byte(samplePage))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if doc.Meta.ID != "pg_markdown_extra" {
		t.Fatalf("meta id = %q", doc.Meta.ID)
	}
	if doc.Title != "Markdown Extra" {
		t.Fatalf("title = %q", doc.Title)
	}
	if len(doc.Diags) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", doc.Diags)
	}
	if len(doc.Sections) != 3 {
		t.Fatalf("sections = %d, want 3", len(doc.Sections))
	}
	if got := []string{doc.Sections[0].Heading.Text, doc.Sections[1].Heading.Text, doc.Sections[2].Heading.Text}; strings.Join(got, "|") != "Markdown Extra|定义|引用" {
		t.Fatalf("section titles = %v", got)
	}
	if doc.Sections[1].Heading.Slug != "定义" || doc.Sections[2].Heading.Slug != "引用" {
		t.Fatalf("slugs = %q, %q", doc.Sections[1].Heading.Slug, doc.Sections[2].Heading.Slug)
	}
	if doc.Sections[0].Span.Start != strings.Index(samplePage, "# Markdown Extra") || doc.Sections[1].Span.Start <= doc.Sections[0].Span.Start {
		t.Fatalf("section spans = %+v", []Span{doc.Sections[0].Span, doc.Sections[1].Span})
	}
	if !spanValid(doc.Sections[0].Span, len(samplePage)) {
		t.Fatal("section span outside source")
	}
	if strings.Contains(snippet(samplePage, doc.Sections[0].Span), "定义") {
		t.Fatal("first section span must stop before the next H1")
	}

	if len(doc.Links) != 4 {
		t.Fatalf("links = %d, want 4: %+v", len(doc.Links), doc.Links)
	}
	first := doc.Links[0]
	if first.Text != "Markdown" || first.Label != "p-markdown" || first.Target != "./markdown.md" || first.Image {
		t.Fatalf("first link = %+v", first)
	}
	if got := snippet(samplePage, first.Span); got != "[Markdown][p-markdown]" {
		t.Fatalf("first link span = %q", got)
	}
	inline := doc.Links[1]
	if inline.Label != "" || inline.Target != "https://commonmark.org" {
		t.Fatalf("inline link = %+v", inline)
	}
	image := doc.Links[2]
	if !image.Image || image.Label != "i-logo" || image.Target != "./assets/logo.svg" {
		t.Fatalf("image = %+v", image)
	}
	if got := snippet(samplePage, image.Span); got != "![标识][i-logo]" {
		t.Fatalf("image span = %q", got)
	}
	citationLink := doc.Links[3]
	if citationLink.Label != "c-gruber" || citationLink.Target != "./sources/llm-wiki-original.md#gruber" {
		t.Fatalf("reference entry link = %+v", citationLink)
	}

	if len(doc.Defs) != 4 {
		t.Fatalf("defs = %d, want 4: %+v", len(doc.Defs), doc.Defs)
	}
	if doc.Defs[0].Label != "p-markdown" || doc.Defs[0].Target != "./markdown.md" {
		t.Fatalf("def[0] = %+v", doc.Defs[0])
	}
	if got := snippet(samplePage, doc.Defs[0].Span); got != "[p-markdown]: ./markdown.md" {
		t.Fatalf("definition span = %q", got)
	}
}

func TestParseMetaDiagnostics(t *testing.T) {
	tests := []struct {
		name string
		src  string
		code string
	}{
		{name: "missing comment", src: "# 页面\n\n正文\n", code: CodeMetaMissingID},
		{name: "plain comment is not meta", src: "<!-- ordinary -->\n# 页面\n", code: CodeMetaMissingID},
		{name: "missing id", src: "<!-- wiki-meta\nkind: page\n-->\n# 页面\n", code: CodeMetaMissingID},
		{name: "empty id", src: "<!-- wiki-meta\nid:   \n-->\n# 页面\n", code: CodeMetaInvalidID},
		{name: "id with space", src: "<!-- wiki-meta\nid: pg 1\n-->\n# 页面\n", code: CodeMetaInvalidID},
		{name: "malformed field", src: "<!-- wiki-meta\nid: pg_1\nbroken\n-->\n# 页面\n", code: CodeMetaMalformed},
		{name: "unclosed", src: "<!-- wiki-meta\nid: pg_1\n# 页面\n", code: CodeMetaMalformed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := Parse("wiki/page.md", []byte(tt.src))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			found := false
			for _, d := range doc.Diags {
				if d.Code == tt.code {
					found = true
				}
			}
			if !found {
				t.Fatalf("diagnostics = %+v, want code %q", doc.Diags, tt.code)
			}
		})
	}
}

func TestParseSectionsAndSlugs(t *testing.T) {
	src := "<!-- wiki-meta\nid: pg_1\n-->\n# 标题\n\n正文\n## 小节\n### 更深\n#### 四级\n# 标题\n# 其他\n"
	doc, err := Parse("wiki/index.md", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Sections) != 3 {
		t.Fatalf("top-level sections = %d, want 3", len(doc.Sections))
	}
	first := doc.Sections[0]
	if len(first.Children) != 1 || first.Children[0].Heading.Level != 2 {
		t.Fatalf("first children = %+v", first.Children)
	}
	deep := first.Children[0].Children
	if len(deep) != 1 || deep[0].Heading.Level != 3 || len(deep[0].Children) != 1 || deep[0].Children[0].Heading.Level != 4 {
		t.Fatalf("deep outline = %+v", deep)
	}
	if got := []string{doc.Sections[0].Heading.Slug, doc.Sections[1].Heading.Slug, doc.Sections[2].Heading.Slug}; strings.Join(got, ",") != "标题,标题-1,其他" {
		t.Fatalf("slugs = %v", got)
	}
}

func TestParseTitleFallbackAndPlainMarkdown(t *testing.T) {
	src := "plain text with [a](b.md)\n"
	doc, err := Parse("dir/Readme.md", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if doc.Title != "Readme" {
		t.Fatalf("title = %q, want Readme", doc.Title)
	}
	if len(doc.Sections) != 0 || len(doc.Links) != 1 {
		t.Fatalf("sections=%d links=%d", len(doc.Sections), len(doc.Links))
	}
	if doc.Meta.ID != "" || len(doc.Diags) != 1 || doc.Diags[0].Code != CodeMetaMissingID {
		t.Fatalf("meta=%+v diags=%+v", doc.Meta, doc.Diags)
	}
}

func TestParseAutolink(t *testing.T) {
	src := "<!-- wiki-meta\nid: pg_1\n-->\n# 链接\n\n<https://example.com/a> 与 `[假](x.md)` 与 <me@example.com>\n"
	doc, err := Parse("wiki/links.md", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Links) != 2 {
		t.Fatalf("links = %+v, want 2 autolinks", doc.Links)
	}
	if got := doc.Links[0]; got.Target != "https://example.com/a" || got.Label != "" || got.Image || snippet(src, got.Span) != "<https://example.com/a>" {
		t.Fatalf("url autolink = %+v span=%q", got, snippet(src, got.Span))
	}
	if got := doc.Links[1]; got.Target != "mailto:me@example.com" || got.Text != "me@example.com" || snippet(src, got.Span) != "<me@example.com>" {
		t.Fatalf("email autolink = %+v span=%q", got, snippet(src, got.Span))
	}
}

func TestParseInvalidInput(t *testing.T) {
	if _, err := Parse("", []byte("# x")); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("empty path err = %v", err)
	}
	if _, err := Parse("wiki/a.md", []byte{0xff, 0xfe}); !errors.Is(err, ErrNotText) {
		t.Fatalf("invalid UTF-8 err = %v", err)
	}
	if _, err := Parse("wiki/a.md", []byte("ok\x00bad")); !errors.Is(err, ErrNotText) {
		t.Fatalf("NUL byte err = %v", err)
	}
	if _, err := Parse("wiki/\x01.md", []byte("x")); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("control path err = %v", err)
	}
}

func snippet(src string, span Span) string {
	if !spanValid(span, len(src)) {
		return ""
	}
	return src[span.Start:span.End]
}
