package document

import (
	"net/url"
	"testing"

	"karo/internal/core"
)

type fakeSnapshot struct {
	pages   map[string]core.PageID
	files   map[string]FileKind
	anchors map[core.PageID]map[string]bool
}

func (f fakeSnapshot) PageByPath(path string) (core.PageID, bool) {
	id, ok := f.pages[path]
	return id, ok
}

func (f fakeSnapshot) FileKind(path string) (FileKind, bool) {
	kind, ok := f.files[path]
	return kind, ok
}

func (f fakeSnapshot) HasAnchor(id core.PageID, slug string) bool {
	return f.anchors[id][slug]
}

const resolvePage = `<!-- wiki-meta
id: pg_markdown
-->
# Markdown

## 概述

正文链接：[Extra][p-extra]、[旧地址][p-old]、[缺页][p-missing]、[官网][u-site]、[错标][p-web]。
锚点：[本节][a-here]、[坏锚][a-missing]、[跨页][p-extra-anchor]、[坏跨页][p-extra-bad]。
资源：[标识][i-logo]、[附件][i-paper]、[缺附件][i-missing]、[直链来源][c-paper]。
异常：[逃逸][p-escape]、[坏协议][u-js]、[空目标][p-empty]。

# 引用

1. [Gruber][c-gruber]
2. [外部来源][c-web]
3. [页面当来源][c-page]
4. [缺失来源][c-missing]

[p-extra]: ./extra.md
[p-old]: ./old.md
[p-missing]: ./missing.md
[u-site]: https://commonmark.org
[p-web]: https://example.com/x
[a-here]: #概述
[a-missing]: #不存在
[p-extra-anchor]: ./extra.md#概述
[p-extra-bad]: ./extra.md#没有
[i-logo]: ../assets/logo.svg
[i-paper]: ../assets/paper.pdf
[i-missing]: ../assets/missing.svg
[c-paper]: ../sources/paper.pdf
[p-escape]: ../../outside.md
[u-js]: javascript:alert(1)
[p-empty]: <>
[c-gruber]: ../sources/llm-wiki-original.md#gruber
[c-web]: https://example.org/source
[c-page]: ./extra.md
[c-missing]: ../sources/missing.pdf
`

func TestResolveClassifiesLinks(t *testing.T) {
	doc, err := Parse("wiki/markdown.md", []byte(resolvePage))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	snap := fakeSnapshot{
		pages: map[string]core.PageID{
			"wiki/markdown.md": "pg_markdown",
			"wiki/extra.md":    "pg_extra",
			"wiki/old.md":      "pg_extra",
		},
		files: map[string]FileKind{
			"assets/logo.svg":              FileAsset,
			"assets/paper.pdf":             FileAsset,
			"sources/paper.pdf":            FileSource,
			"sources/llm-wiki-original.md": FileSource,
		},
		anchors: map[core.PageID]map[string]bool{
			"pg_markdown": {"markdown": true, "概述": true, "引用": true},
			"pg_extra":    {"概述": true},
		},
	}
	out := Resolve(doc, snap)
	if len(out.Links) != len(doc.Links) {
		t.Fatalf("resolved links = %d, parsed = %d", len(out.Links), len(doc.Links))
	}
	got := make(map[string]ResolvedLink, len(out.Links))
	for _, link := range out.Links {
		got[link.Label] = link
	}

	assertLink(t, got["p-extra"], RolePage, TargetPage, "pg_extra", "wiki/extra.md", true, "")
	assertLink(t, got["p-old"], RolePage, TargetPage, "pg_extra", "wiki/old.md", true, "")
	assertLink(t, got["p-missing"], RolePage, TargetPage, "", "wiki/missing.md", false, "")
	assertLink(t, got["u-site"], RoleExternal, TargetExternal, "", "https://commonmark.org", true, "")
	assertLink(t, got["p-web"], RoleExternal, TargetExternal, "", "https://example.com/x", true, "")
	assertLink(t, got["a-here"], RoleAnchor, TargetAnchor, "", "", true, "概述")
	assertLink(t, got["a-missing"], RoleAnchor, TargetAnchor, "", "", false, "不存在")
	assertLink(t, got["p-extra-anchor"], RolePage, TargetPage, "pg_extra", "wiki/extra.md", true, "概述")
	assertLink(t, got["p-extra-bad"], RolePage, TargetPage, "pg_extra", "wiki/extra.md", true, "没有")
	assertLink(t, got["i-logo"], RoleResource, TargetFile, "", "assets/logo.svg", true, "")
	assertLink(t, got["i-paper"], RoleResource, TargetFile, "", "assets/paper.pdf", true, "")
	assertLink(t, got["i-missing"], RoleResource, TargetFile, "", "assets/missing.svg", false, "")
	assertLink(t, got["c-paper"], RoleCitation, TargetFile, "", "sources/paper.pdf", true, "")
	assertLink(t, got["p-escape"], RoleInvalid, TargetInvalid, "", "", false, "")
	assertLink(t, got["u-js"], RoleInvalid, TargetInvalid, "", "", false, "")
	assertLink(t, got["p-empty"], RoleInvalid, TargetInvalid, "", "", false, "")

	cases := []struct {
		label string
		role  Role
		kind  TargetKind
		page  core.PageID
		loc   string
		frag  string
		exist bool
	}{
		{"c-gruber", RoleCitation, TargetFile, "", "sources/llm-wiki-original.md", "gruber", true},
		{"c-web", RoleCitation, TargetExternal, "", "https://example.org/source", "", true},
		{"c-page", RolePage, TargetPage, "pg_extra", "wiki/extra.md", "", true},
		{"c-missing", RoleCitation, TargetFile, "", "sources/missing.pdf", "", false},
	}
	for _, want := range cases {
		link, ok := got[want.label]
		if !ok {
			t.Errorf("missing link %q", want.label)
			continue
		}
		assertLink(t, link, want.role, want.kind, want.page, want.loc, want.exist, want.frag)
	}

	assertHasDiag(t, out.Diags, CodeIntentMismatch, "p-web")
	assertHasDiag(t, out.Diags, CodeIntentMismatch, "c-page")
	assertHasDiag(t, out.Diags, CodeTargetMissing, "p-missing")
	assertHasDiag(t, out.Diags, CodeTargetMissing, "i-missing")
	assertHasDiag(t, out.Diags, CodeTargetMissing, "c-missing")
	assertHasDiag(t, out.Diags, CodeAnchorMissing, "a-missing")
	assertHasDiag(t, out.Diags, CodeAnchorMissing, "p-extra-bad")
	assertHasDiag(t, out.Diags, CodeTargetEscape, "p-escape")
	assertHasDiag(t, out.Diags, CodeTargetInvalid, "u-js")
	assertHasDiag(t, out.Diags, CodeTargetInvalid, "p-empty")
	for code, want := range map[string]int{
		CodeIntentMismatch: 2,
		CodeTargetMissing:  3,
		CodeAnchorMissing:  2,
		CodeTargetEscape:   1,
		CodeTargetInvalid:  2,
	} {
		if got := countCode(out.Diags, code); got != want {
			t.Errorf("diagnostic %s count = %d, want %d; all=%+v", code, got, want, out.Diags)
		}
	}
}

func TestResolveBodyExternalCitationAndReferenceBoundaries(t *testing.T) {
	doc, err := Parse("wiki/markdown.md", []byte(`<!-- wiki-meta
id: pg_markdown
-->
# Markdown

正文引用：[外部来源][c-web]

[link]: ./extra.md
[c-web]: https://example.org/source
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	snap := fakeSnapshot{
		pages: map[string]core.PageID{
			"wiki/markdown.md": "pg_markdown",
			"wiki/extra.md":    "pg_extra",
		},
		anchors: map[core.PageID]map[string]bool{"pg_extra": {"概述": true}},
	}
	out := Resolve(doc, snap)
	if len(out.Links) != 1 {
		t.Fatalf("links = %+v", out.Links)
	}
	link := out.Links[0]
	assertLink(t, link, RoleCitation, TargetExternal, "", "https://example.org/source", true, "")
	if len(out.Diags) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", out.Diags)
	}

	sections := []Section{
		{Heading: Heading{Text: " 引用 "}, Span: Span{Start: 10, End: 20}},
		{Heading: Heading{Text: "其他"}, Span: Span{Start: 20, End: 30}},
	}
	boundaryDoc := Document{Sections: sections}
	for offset, want := range map[int]bool{9: false, 10: true, 11: true, 19: true, 20: false, 29: false, 30: false} {
		if got := inReferenceSection(boundaryDoc, offset); got != want {
			t.Errorf("inReferenceSection(offset=%d) = %v, want %v", offset, got, want)
		}
	}
}

func TestValidExternal(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{"https://example.org/a", true},
		{"http://example.org", true},
		{"https://", false},
		{"http://", false},
		{"mailto:a@example.org", true},
		{"mailto:", false},
		{"ftp://example.org/a", false},
		{"", false},
	}
	for _, tc := range cases {
		u, err := url.Parse(tc.raw)
		if err != nil {
			t.Fatalf("url.Parse(%q): %v", tc.raw, err)
		}
		if got := validExternal(u); got != tc.want {
			t.Errorf("validExternal(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func countCode(diags []Diagnostic, code string) int {
	count := 0
	for _, d := range diags {
		if d.Code == code {
			count++
		}
	}
	return count
}

func assertLink(t *testing.T, got ResolvedLink, role Role, kind TargetKind, page core.PageID, locator string, exists bool, fragment string) {
	t.Helper()
	if got.Role != role || got.Kind != kind || got.Page != page || got.Locator != locator || got.Exists != exists || got.Fragment != fragment {
		t.Errorf("link %q = {Role:%s Kind:%s Page:%s Locator:%q Exists:%v Fragment:%q}, want {Role:%s Kind:%s Page:%s Locator:%q Exists:%v Fragment:%q}",
			got.Label, got.Role, got.Kind, got.Page, got.Locator, got.Exists, got.Fragment,
			role, kind, page, locator, exists, fragment)
	}
}

func assertHasDiag(t *testing.T, diags []Diagnostic, code, label string) {
	t.Helper()
	for _, d := range diags {
		if d.Code == code {
			return
		}
	}
	t.Errorf("diagnostics = %+v, want code %q for label %q", diags, code, label)
}
