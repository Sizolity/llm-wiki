package wiki_test

import (
	"errors"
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
	if built.Diagnostics[0].Span.Start >= built.Diagnostics[0].Span.End {
		t.Fatalf("diagnostic span = %+v, want non-empty source span", built.Diagnostics[0].Span)
	}
}

func TestAtomicContractsCompose(t *testing.T) {
	raw := []byte(`<!-- wiki-meta
id: pg_atomic
-->
# Atomic

[目标][p-target] [来源][c-doc]

[p-target]: ./target.md
[c-doc]: ../sources/doc.pdf
`)
	parsed, err := wiki.ParsePage("wiki/atomic.md", raw)
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}
	if len(parsed.Diagnostics()) != 0 {
		t.Fatalf("parse diagnostics = %+v", parsed.Diagnostics())
	}
	resolved := wiki.ResolveLinks(parsed, flowSnapshot{})
	assembled, err := wiki.AssembleRevision(resolved, "rev-atomic", raw)
	if err != nil {
		t.Fatalf("AssembleRevision: %v", err)
	}
	built, err := wiki.Build("wiki/atomic.md", raw, "rev-atomic", flowSnapshot{})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if assembled.Page.ID() != built.Page.ID() || assembled.Page.ID() != "pg_atomic" {
		t.Fatalf("assembled page = %q, built = %q", assembled.Page.ID(), built.Page.ID())
	}
	if len(assembled.Relationships) != 1 || len(built.Relationships) != 1 || assembled.Relationships[0].To() != built.Relationships[0].To() {
		t.Fatalf("relationships assembled=%+v built=%+v", assembled.Relationships, built.Relationships)
	}
	if len(assembled.Revision.Citations()) != 1 || assembled.Revision.Citations()[0].Source() != built.Revision.Citations()[0].Source() {
		t.Fatalf("citations mismatch")
	}
	if len(assembled.Diagnostics) != len(built.Diagnostics) {
		t.Fatalf("diagnostics assembled=%+v built=%+v", assembled.Diagnostics, built.Diagnostics)
	}
}

func TestBuildPublicErrors(t *testing.T) {
	if _, err := wiki.Build("wiki/a.txt", []byte("# A\n"), "rev-1", flowSnapshot{}); !errors.Is(err, wiki.ErrInvalidPath) {
		t.Fatalf("invalid path err = %v, want ErrInvalidPath", err)
	}
	if _, err := wiki.Build("wiki/a.md", []byte{0xff, 0xfe}, "rev-1", flowSnapshot{}); !errors.Is(err, wiki.ErrNotText) {
		t.Fatalf("non-text err = %v, want ErrNotText", err)
	}
	if _, err := wiki.Build("wiki/a.md", []byte("# A\n"), "", flowSnapshot{}); !errors.Is(err, wiki.ErrInvalid) {
		t.Fatalf("empty revision err = %v, want ErrInvalid", err)
	}
	if _, err := wiki.Build("wiki/a.md", []byte("# 缺少元信息\n"), "rev-1", flowSnapshot{}); !errors.Is(err, wiki.ErrInvalid) {
		t.Fatalf("missing page id err = %v, want ErrInvalid", err)
	}
}
