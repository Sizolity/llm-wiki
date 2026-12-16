package wiki_test

import (
	"testing"

	"karo/wiki"
)

type flowSnapshot struct{}

func (flowSnapshot) PageByPath(path string) (wiki.PageID, bool) {
	if path == "wiki/target.md" {
		return "pg_target", true
	}
	return "", false
}

func (flowSnapshot) FileKind(path string) (wiki.FileKind, bool) {
	if path == "sources/doc.pdf" {
		return wiki.FileSource, true
	}
	return "", false
}

func (flowSnapshot) HasAnchor(id wiki.PageID, slug string) bool {
	return id == "pg_target" && slug == "概述"
}

func TestBuildFlow(t *testing.T) {
	raw := []byte(`<!-- wiki-meta
id: pg_markdown
-->
# Markdown

## 概述

详见 [目标页][p-target] 与 [来源][c-doc]。

# 引用

1. [QED 笔记][c-source]

[p-target]: ./target.md
[c-doc]: ../sources/doc.pdf
[c-source]: ../sources/doc.pdf
`)
	built, err := wiki.Build("wiki/markdown.md", raw, "rev-1", flowSnapshot{})
	if err != nil {
		t.Fatalf("wiki.Build: %v", err)
	}
	if built.Page.ID() != "pg_markdown" || built.Revision.Page() != "pg_markdown" {
		t.Fatalf("identity = %q / %q", built.Page.ID(), built.Revision.Page())
	}
	if built.Page.Path() != "wiki/markdown.md" || built.Page.Current() != "rev-1" {
		t.Fatalf("page = {%q %q}", built.Page.Path(), built.Page.Current())
	}
	cites := built.Revision.Citations()
	if len(cites) != 1 || cites[0].Source() != "sources/doc.pdf" {
		t.Fatalf("citations = %+v, want one deduplicated local source", cites)
	}
	if len(built.Relationships) != 1 || built.Relationships[0].From() != "pg_markdown" || built.Relationships[0].To() != "pg_target" {
		t.Fatalf("relationships = %+v", built.Relationships)
	}
	if len(built.Diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", built.Diagnostics)
	}
}

func TestBuildReportsDiagnosticsButStillAssembles(t *testing.T) {
	raw := []byte(`<!-- wiki-meta
id: pg_markdown
-->
# Markdown

[缺页][p-missing]

[p-missing]: ./missing.md
`)
	built, err := wiki.Build("wiki/markdown.md", raw, "rev-2", flowSnapshot{})
	if err != nil {
		t.Fatalf("wiki.Build: %v", err)
	}
	if built.Page.ID() != "pg_markdown" || len(built.Relationships) != 0 {
		t.Fatalf("built = %+v", built)
	}
	if len(built.Diagnostics) != 1 || built.Diagnostics[0].Code != wiki.CodeTargetMissing {
		t.Fatalf("diagnostics = %+v, want %s", built.Diagnostics, wiki.CodeTargetMissing)
	}
}
