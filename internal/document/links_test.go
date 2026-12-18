package document

import (
	"strings"
	"testing"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

func TestLinksAtSourceEdges(t *testing.T) {
	src := "[a][l]\n\n[l]: ./b.md\n"
	doc, err := Parse("wiki/a.md", []byte(src))
	if err != nil {
		t.Fatalf("Parse link at offset 0: %v", err)
	}
	if len(doc.Links) != 1 {
		t.Fatalf("links = %+v", doc.Links)
	}
	link := doc.Links[0]
	if link.Span.Start != 0 || snippet(src, link.Span) != "[a][l]" || link.Label != "l" {
		t.Fatalf("link at offset 0 = %+v span=%q", link, snippet(src, link.Span))
	}

	autoSrc := "<https://example.com>"
	doc, err = Parse("wiki/a.md", []byte(autoSrc))
	if err != nil {
		t.Fatalf("Parse autolink at offset 0: %v", err)
	}
	if len(doc.Links) != 1 {
		t.Fatalf("autolinks = %+v", doc.Links)
	}
	if got := doc.Links[0]; got.Span.Start != 0 || snippet(autoSrc, got.Span) != autoSrc || got.Target != "https://example.com" {
		t.Fatalf("autolink at offset 0 = %+v span=%q", got, snippet(autoSrc, got.Span))
	}
}

func TestParseInlineLinkEdgeCases(t *testing.T) {
	src := "<!-- wiki-meta\nid: pg_1\n-->\n# T\n\n[x](a(b)c) [y](url \"a)b\") [z](a\\)b) [e]() [q](url 'x)y') [u](url \"a\\\"b\") [bad](unclosed\n"
	doc, err := Parse("wiki/links.md", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Links) != 6 {
		t.Fatalf("links = %d: %+v", len(doc.Links), doc.Links)
	}
	wantTargets := []string{"a(b)c", "url", `a\)b`, "", "url", "url"}
	for i, want := range wantTargets {
		if doc.Links[i].Target != want || doc.Links[i].Label != "" {
			t.Errorf("link[%d] = %+v, want target %q inline", i, doc.Links[i], want)
		}
	}
	if got := snippet(src, doc.Links[0].Span); got != "[x](a(b)c)" {
		t.Errorf("nested paren span = %q", got)
	}
	if got := snippet(src, doc.Links[2].Span); got != "[z](a\\)b)" {
		t.Errorf("escaped paren span = %q", got)
	}
}

func TestChildTextBounds(t *testing.T) {
	empty := ast.NewLink()
	first, last, ok := childTextBounds(empty)
	if ok || first != -1 || last != -1 {
		t.Fatalf("empty bounds = %d,%d,%v; want -1,-1,false", first, last, ok)
	}

	node := ast.NewLink()
	node.AppendChild(node, ast.NewTextSegment(text.NewSegment(0, 4)))
	node.AppendChild(node, ast.NewTextSegment(text.NewSegment(2, 3)))
	first, last, ok = childTextBounds(node)
	if !ok || first != 0 || last != 4 {
		t.Fatalf("bounds = %d,%d,%v; want 0,4,true", first, last, ok)
	}

	reverse := ast.NewLink()
	reverse.AppendChild(reverse, ast.NewTextSegment(text.NewSegment(5, 6)))
	reverse.AppendChild(reverse, ast.NewTextSegment(text.NewSegment(2, 3)))
	first, last, ok = childTextBounds(reverse)
	if !ok || first != 2 || last != 6 {
		t.Fatalf("reverse bounds = %d,%d,%v; want 2,6,true", first, last, ok)
	}
}

func TestFindOpeningBracket(t *testing.T) {
	link := []byte("[a][l]")
	if got := findOpeningBracket(link, 1, 2, false); got != 0 {
		t.Errorf("link bracket = %d, want 0", got)
	}
	if got := findOpeningBracket(link, 0, 0, false); got != -1 {
		t.Errorf("empty link text bracket = %d, want -1", got)
	}
	if got := findOpeningBracket([]byte(`\[a][l]`), 2, 3, false); got != -1 {
		t.Errorf("escaped opening bracket = %d, want -1", got)
	}
	if got := findOpeningBracket([]byte("![a][l]"), 2, 3, true); got != 1 {
		t.Errorf("image bracket = %d, want 1", got)
	}
	if got := findOpeningBracket([]byte("x[a][l]"), 2, 3, true); got != -1 {
		t.Errorf("image without bang = %d, want -1", got)
	}
	if got := findOpeningBracket([]byte(`\![a][l]`), 3, 4, true); got != -1 {
		t.Errorf("escaped bang image = %d, want -1", got)
	}
	if got := findOpeningBracket([]byte("![a][l]"), 2, 3, false); got != -1 {
		t.Errorf("link preceded by bang = %d, want -1", got)
	}
	if got := findOpeningBracket([]byte(`\![a][l]`), 3, 4, false); got != 2 {
		t.Errorf("link preceded by escaped bang = %d, want 2", got)
	}
	if got := findOpeningBracket([]byte("[[a]]"), 1, 2, false); got != 0 {
		t.Errorf("nested bracket scan start = %d, want 0", got)
	}
}

func TestSkipCodeSpan(t *testing.T) {
	cases := []struct {
		src  string
		want int
	}{
		{"`a`", 3},
		{"``a``", 5},
		{"`a``b`", 6},
		{"`abc", 1},
		{"``abc", 2},
		{"``", 2},
		{"```", 3},
		{"```abc", 3},
	}
	for _, tc := range cases {
		if got := skipCodeSpan([]byte(tc.src), 0); got != tc.want {
			t.Errorf("skipCodeSpan(%q) = %d, want %d", tc.src, got, tc.want)
		}
	}
}

func TestEscapedBangNonImageLinkParses(t *testing.T) {
	src := `\![a][l]` + "\n\n[l]: ./b.md\n"
	doc, err := Parse("wiki/a.md", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Links) != 1 {
		t.Fatalf("links = %+v", doc.Links)
	}
	if got := doc.Links[0]; got.Span.Start != 2 || snippet(src, got.Span) != "[a][l]" {
		t.Fatalf("escaped bang link = %+v span=%q", got, snippet(src, got.Span))
	}
}

func TestEscapedAt(t *testing.T) {
	cases := []struct {
		src  string
		at   int
		want bool
	}{
		{"abc", 0, false},
		{`\[`, 1, true},
		{`\\[`, 2, false},
		{`\\\[`, 3, true},
		{`\\\\[`, 4, false},
	}
	for _, tc := range cases {
		if got := escapedAt([]byte(tc.src), tc.at); got != tc.want {
			t.Errorf("escapedAt(%q,%d) = %v, want %v", tc.src, tc.at, got, tc.want)
		}
	}
}

func TestCloseBracket(t *testing.T) {
	cases := []struct {
		src  string
		want int
	}{
		{"[a]", 2},
		{"[]", 1},
		{"[a[b]c]", 6},
		{`[a\]b]`, 5},
		{"[`]`]", 4},
		{"[", -1},
		{"[abc", -1},
		{"abc", -1},
		{"[`x]", 3},
		{`[a\]`, -1},
	}
	for _, tc := range cases {
		if got := closeBracket([]byte(tc.src), 0); got != tc.want {
			t.Errorf("closeBracket(%q) = %d, want %d", tc.src, got, tc.want)
		}
	}
}

func TestParseLinkSuffix(t *testing.T) {
	cases := []struct {
		src       string
		open      int
		closeAt   int
		wantEnd   int
		wantLabel string
	}{
		{"[]", 0, 1, 2, ""},
		{"[a", 0, -1, 0, ""},
		{"[](a)", 0, 1, 5, ""},
		{"[](a", 0, 1, 2, ""},
		{"[]x](y)", 0, 1, 2, ""},
		{"[a][b]", 0, 2, 6, "b"},
		{"[a][]", 0, 2, 5, "a"},
		{"[a][b", 0, 2, 3, "a"},
		{"[A B][]", 0, 4, 7, "a b"},
	}
	for _, tc := range cases {
		end, label := parseLinkSuffix([]byte(tc.src), tc.open, tc.closeAt)
		if end != tc.wantEnd || label != tc.wantLabel {
			t.Errorf("parseLinkSuffix(%q,%d,%d) = %d,%q; want %d,%q", tc.src, tc.open, tc.closeAt, end, label, tc.wantEnd, tc.wantLabel)
		}
	}
}

func TestScanInlineDestination(t *testing.T) {
	cases := []struct {
		src    string
		want   int
		wantOK bool
	}{
		{"()", 2, true},
		{"(a(b)c)", 7, true},
		{`(a\)b)`, 6, true},
		{`(url "a)b")`, 11, true},
		{`(url 'a)b')`, 11, true},
		{`(url "a\"b")`, 12, true},
		{"(abc", 0, false},
		{"(a(b)", 0, false},
		{`(url "a`, 0, false},
	}
	for _, tc := range cases {
		end, ok := scanInlineDestination([]byte(tc.src), 0)
		if end != tc.want || ok != tc.wantOK {
			t.Errorf("scanInlineDestination(%q) = %d,%v; want %d,%v", tc.src, end, ok, tc.want, tc.wantOK)
		}
	}
}

func TestScanLabelEnd(t *testing.T) {
	cases := []struct {
		src  string
		want int
	}{
		{"[abc]", 4},
		{"[]", 1},
		{`[a\]b]`, 5},
		{"[a[b]", -1},
		{"[abc", -1},
		{"abc", -1},
	}
	for _, tc := range cases {
		if got := scanLabelEnd([]byte(tc.src), 0); got != tc.want {
			t.Errorf("scanLabelEnd(%q) = %d, want %d", tc.src, got, tc.want)
		}
	}
}

func TestLinkTextNormalization(t *testing.T) {
	src := "<!-- wiki-meta\nid: pg_1\n-->\n# T\n\n[a   \n b][x]\n\n[x]: ./x.md\n"
	doc, err := Parse("wiki/t.md", []byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Links) != 1 || !strings.HasPrefix(doc.Links[0].Text, "a") {
		t.Fatalf("links = %+v", doc.Links)
	}
}
