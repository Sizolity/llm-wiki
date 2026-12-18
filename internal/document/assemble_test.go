package document

import (
	"errors"
	"testing"

	"karo/internal/core"
)

func TestAssembleConvertsCoreValues(t *testing.T) {
	raw := []byte("# Markdown\n")
	var doc ResolvedDocument
	doc.Source.Path = "wiki/markdown.md"
	doc.Source.Title = "Markdown"
	doc.Source.Meta.ID = "pg_markdown"
	doc.Links = []ResolvedLink{
		{Role: RoleCitation, Locator: "sources/b.pdf"},
		{Role: RolePage, Page: "pg_extra"},
		{Role: RoleResource, Locator: "assets/logo.svg"},
		{Role: RoleCitation, Locator: "sources/a.md"},
		{Role: RoleCitation, Locator: "sources/b.pdf"},
		{Role: RolePage, Page: "pg_extra"},
		{Role: RolePage, Page: "pg_other"},
		{Role: RolePage, Page: "pg_markdown"},
		{Role: RoleResource, Locator: "assets/x.pdf", Page: "pg_not_related"},
		{Role: RoleInvalid},
	}

	res, err := Assemble(doc, "rev-1", raw)
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	if res.Page.ID() != "pg_markdown" || res.Page.Path() != "wiki/markdown.md" || res.Page.Current() != "rev-1" {
		t.Fatalf("page = {%q %q %q}", res.Page.ID(), res.Page.Path(), res.Page.Current())
	}
	if res.Revision.ID() != "rev-1" || res.Revision.Page() != "pg_markdown" {
		t.Fatalf("revision = {%q %q}", res.Revision.ID(), res.Revision.Page())
	}
	if !res.Revision.Content().Equal(core.NewContent(raw)) {
		t.Fatalf("revision content digest = %q", res.Revision.Content().Digest())
	}

	cites := res.Revision.Citations()
	if len(cites) != 2 {
		t.Fatalf("citations = %+v, want 2", cites)
	}
	if cites[0].Source() != "sources/a.md" || cites[1].Source() != "sources/b.pdf" {
		t.Fatalf("citation sources = %q, %q", cites[0].Source(), cites[1].Source())
	}
	for _, c := range cites {
		if c.Revision() != "rev-1" {
			t.Fatalf("citation revision = %q", c.Revision())
		}
	}

	if len(res.Relationships) != 2 {
		t.Fatalf("relationships = %+v, want 2", res.Relationships)
	}
	for i, want := range []core.PageID{"pg_extra", "pg_other"} {
		rel := res.Relationships[i]
		if rel.From() != "pg_markdown" || rel.To() != want || rel.Kind() != core.RelationLink {
			t.Fatalf("relationship[%d] = {%q %q %q}", i, rel.From(), rel.To(), rel.Kind())
		}
	}
}

func TestAssembleRejectsInvalidCoreValues(t *testing.T) {
	base := func() ResolvedDocument {
		var doc ResolvedDocument
		doc.Source.Path = "wiki/markdown.md"
		doc.Source.Title = "Markdown"
		doc.Source.Meta.ID = "pg_markdown"
		return doc
	}

	cases := []struct {
		name   string
		mutate func(*ResolvedDocument, *core.RevisionID)
		raw    []byte
	}{
		{
			name: "missing page id",
			mutate: func(d *ResolvedDocument, _ *core.RevisionID) {
				d.Source.Meta.ID = ""
			},
		},
		{
			name: "empty page path",
			mutate: func(d *ResolvedDocument, _ *core.RevisionID) {
				d.Source.Path = ""
			},
		},
		{
			name: "empty revision id",
			mutate: func(_ *ResolvedDocument, rev *core.RevisionID) {
				*rev = ""
			},
		},
		{
			name: "citation without locator",
			mutate: func(d *ResolvedDocument, _ *core.RevisionID) {
				d.Links = []ResolvedLink{{Role: RoleCitation}}
			},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			doc := base()
			rev := core.RevisionID("rev-1")
			tt.mutate(&doc, &rev)
			if _, err := Assemble(doc, rev, tt.raw); !errors.Is(err, core.ErrInvalid) {
				t.Fatalf("err = %v, want core.ErrInvalid", err)
			}
		})
	}
}
