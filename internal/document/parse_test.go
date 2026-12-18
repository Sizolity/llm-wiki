package document

import (
	"errors"
	"strings"
	"testing"

	"github.com/yuin/goldmark/ast"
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

func TestFenceStart(t *testing.T) {
	cases := []struct {
		in   string
		ch   byte
		n    int
		okay bool
	}{
		{"", 0, 0, false},
		{"``", 0, 0, false},
		{"`a", 0, 0, false},
		{"~~", 0, 0, false},
		{"a``", 0, 0, false},
		{"```", '`', 3, true},
		{"~~~", '~', 3, true},
		{"````go", '`', 4, true},
		{"~~~~", '~', 4, true},
		{"``x`", 0, 0, false},
	}
	for _, tc := range cases {
		ch, n, okay := fenceStart(tc.in)
		if ch != tc.ch || n != tc.n || okay != tc.okay {
			t.Errorf("fenceStart(%q) = (%q,%d,%v), want (%q,%d,%v)", tc.in, ch, n, okay, tc.ch, tc.n, tc.okay)
		}
	}
}

func TestCollectDefsEdgeCases(t *testing.T) {
	src := "<!-- wiki-meta\nid: pg_1\n-->\n" +
		"# 页\n\n" +
		"```md\n[dup2]: ./fake-inside.md\n[unterminated: ./x.md\n```\n" +
		"   ```\n[dup5]: ./fake-three.md\n   ```\n" +
		"    ```\n\n[dup6]: ./real6.md\n\n" +
		"   [i3]: ./three.md\n\n" +
		"    [i4]: ./four.md\n\n" +
		"~~~\n[tile]: ./tilde.md\n```\n[dup3]: ./fake-tilde.md\n~~~ trailing\n[still2]: ./still2.md\n~~~\n" +
		"````\n[four-open]: ./inside.md\n```\n[dup4]: ./fake-four.md\n```` trailing\n[inside3]: ./inside3.md\n````\n" +
		"[after]: ./after.md\n" +
		"[esc\\]]: ./esc.md\n" +
		"[dup2]: ./real.md\n[dup3]: ./real3.md\n[dup4]: ./real4.md\n[dup5]: ./real5.md\n" +
		"[dup]: ./first.md\n[dup]: ./second.md\n" +
		"[single]: ./single.md"
	doc, err := Parse("wiki/defs.md", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got := make(map[string]Definition, len(doc.Defs))
	for _, d := range doc.Defs {
		got[d.Label] = d
	}
	wantOrder := []string{"dup6", "i3", "after", `esc\]`, "dup2", "dup3", "dup4", "dup5", "dup", "single"}
	if len(doc.Defs) != len(wantOrder) {
		t.Fatalf("defs = %+v, want %v", doc.Defs, wantOrder)
	}
	for i, label := range wantOrder {
		if doc.Defs[i].Label != label {
			t.Errorf("def[%d] label = %q, want %q (order %v)", i, doc.Defs[i].Label, label, doc.Defs)
		}
		got[label] = doc.Defs[i]
	}
	for _, name := range []string{"fake", "i4", "tile", "still2", "four-open", "inside3"} {
		if _, ok := got[name]; ok {
			t.Errorf("definition %q must not be collected: %+v", name, got[name])
		}
	}
	for name, want := range map[string]struct{ target, line string }{
		"dup2":   {"./real.md", "[dup2]: ./real.md"},
		"dup3":   {"./real3.md", "[dup3]: ./real3.md"},
		"dup4":   {"./real4.md", "[dup4]: ./real4.md"},
		"dup5":   {"./real5.md", "[dup5]: ./real5.md"},
		"dup6":   {"./real6.md", "[dup6]: ./real6.md"},
		"after":  {"./after.md", "[after]: ./after.md"},
		`esc\]`:  {"./esc.md", `[esc\]]: ./esc.md`},
		"dup":    {"./first.md", "[dup]: ./first.md"},
		"single": {"./single.md", "[single]: ./single.md"},
		"i3":     {"./three.md", "   [i3]: ./three.md"},
	} {
		d, ok := got[name]
		if !ok {
			t.Errorf("missing definition %q", name)
			continue
		}
		if d.Target != want.target || snippet(src, d.Span) != want.line {
			t.Errorf("%s = %+v span=%q, want target %q line %q", name, d, snippet(src, d.Span), want.target, want.line)
		}
	}
}

func TestParseEdgeInputs(t *testing.T) {
	if _, err := Parse("wiki/nulbyte.md", []byte("\x00abc")); !errors.Is(err, ErrNotText) {
		t.Fatalf("NUL at offset 0 err = %v, want ErrNotText", err)
	}
	doc, err := Parse("wiki/sub.md", []byte("## 只有二级\n\n正文\n"))
	if err != nil {
		t.Fatalf("Parse H2-only: %v", err)
	}
	if doc.Title != "sub" {
		t.Fatalf("H2-only title = %q, want filename fallback", doc.Title)
	}
	if len(doc.Sections) != 1 || doc.Sections[0].Children != nil {
		t.Fatalf("leaf section children must stay nil: %#v", doc.Sections)
	}
	slugDoc, err := Parse("wiki/slug.md", []byte("# A_B\n"))
	if err != nil {
		t.Fatalf("Parse slug: %v", err)
	}
	if slugDoc.Sections[0].Heading.Slug != "a_b" {
		t.Fatalf("underscore slug = %q, want a_b", slugDoc.Sections[0].Heading.Slug)
	}
}

func TestSpanValid(t *testing.T) {
	const n = 10
	cases := []struct {
		s    Span
		want bool
	}{
		{Span{0, 0}, true},
		{Span{0, n}, true},
		{Span{0, 0}, true},
		{Span{0, 10}, true},
		{Span{-1, 5}, false},
		{Span{5, 4}, false},
		{Span{5, 5}, true},
		{Span{10, 10}, true},
		{Span{10, 11}, false},
		{Span{0, 11}, false},
	}
	for _, tc := range cases {
		if got := spanValid(tc.s, n); got != tc.want {
			t.Errorf("spanValid(%+v, %d) = %v, want %v", tc.s, n, got, tc.want)
		}
	}
	if !spanValid(Span{5, 5}, 5) || spanValid(Span{5, 6}, 5) || spanValid(Span{2, 1}, 5) {
		t.Fatal("spanValid boundary mismatch")
	}
}

func TestHeadingLineBoundsEmptyHeading(t *testing.T) {
	h := ast.NewHeading(1)
	start, end := headingLineBounds(h, []byte("# x\n"), 4)
	if start != 0 || end != 0 {
		t.Fatalf("empty heading bounds = %d,%d; want 0,0", start, end)
	}
}

func TestHasPrefixAtAndIndexFrom(t *testing.T) {
	src := []byte("x<!--")
	if !hasPrefixAt(src, 1, "<!--") {
		t.Fatal("hasPrefixAt at exact EOF suffix must be true")
	}
	if hasPrefixAt(src, -1, "<!--") || hasPrefixAt(src, 2, "<!--") || hasPrefixAt(src, 6, "<!--") || hasPrefixAt(src, 0, "<!--") {
		t.Fatal("hasPrefixAt out-of-range/wrong content must be false")
	}
	if got := indexFrom(src, 1, "--> "); got != -1 {
		t.Fatalf("indexFrom missing = %d, want -1", got)
	}
	if got := indexFrom([]byte("-->"), 0, "-->"); got != 0 {
		t.Fatalf("indexFrom at EOF = %d, want 0", got)
	}
}

func TestMetaExactEOFAndSpans(t *testing.T) {
	valid := "<!-- wiki-meta\nid: pg_1\n-->"
	doc, err := Parse("wiki/meta.md", []byte(valid))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if doc.Meta.ID != "pg_1" || len(doc.Diags) != 0 {
		t.Fatalf("meta=%+v diags=%+v", doc.Meta, doc.Diags)
	}
	invalid := "<!-- wiki-meta\nid: pg 1\n-->"
	doc, err = Parse("wiki/meta.md", []byte(invalid))
	if err != nil {
		t.Fatalf("Parse invalid: %v", err)
	}
	if doc.Meta.ID != "" || len(doc.Diags) == 0 || doc.Diags[0].Code != CodeMetaInvalidID {
		t.Fatalf("invalid meta=%+v diags=%+v", doc.Meta, doc.Diags)
	}
	if span := doc.Diags[0].Span; span.Start != 0 || span.End != len(invalid) {
		t.Fatalf("meta diagnostic span = %+v, want 0..%d", span, len(invalid))
	}

	leading := "\n  \n  <!-- wiki-meta\nid: pg_2\n-->  \n# 标题\n"
	doc, err = Parse("wiki/meta.md", []byte(leading))
	if err != nil {
		t.Fatalf("Parse leading meta: %v", err)
	}
	if doc.Meta.ID != "pg_2" || len(doc.Diags) != 0 {
		t.Fatalf("leading meta=%+v diags=%+v", doc.Meta, doc.Diags)
	}
	for _, name := range []string{"blank", "spaces", "short"} {
		var src string
		switch name {
		case "blank":
			src = ""
		case "spaces":
			src = "   \n\t"
		case "short":
			src = "<!--"
		}
		doc, err = Parse("wiki/meta.md", []byte(src))
		if err != nil {
			t.Fatalf("Parse %s: %v", name, err)
		}
		if doc.Meta.ID != "" || len(doc.Diags) == 0 || doc.Diags[0].Code != CodeMetaMissingID {
			t.Errorf("%s meta=%+v diags=%+v", name, doc.Meta, doc.Diags)
		}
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
	for _, badPath := range []string{"wiki/a.txt", "/abs/a.md", "../escape.md", "wiki//a.md"} {
		if _, err := Parse(badPath, []byte("# x")); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("Parse(%q) err = %v, want ErrInvalidPath", badPath, err)
		}
	}
}

func snippet(src string, span Span) string {
	if !spanValid(span, len(src)) {
		return ""
	}
	return src[span.Start:span.End]
}
