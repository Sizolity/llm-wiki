package core

import (
	"errors"
	"testing"
)

func TestContentDigestAndCopy(t *testing.T) {
	src := []byte("# 标题\n")
	content := NewContent(src)
	if content.Digest() == "" {
		t.Fatal("digest is empty")
	}
	src[0] = 'x'
	if string(content.Body()) != "# 标题\n" {
		t.Fatalf("content changed with caller buffer: %q", content.Body())
	}
	copied := content.Body()
	copied[0] = 'y'
	if content.String() != "# 标题\n" {
		t.Fatalf("content changed through Body copy: %q", content.String())
	}
	if !content.Equal(NewContent([]byte("# 标题\n"))) {
		t.Fatal("equal bytes must produce equal content")
	}
	if content.Equal(NewContent([]byte("other"))) {
		t.Fatal("different bytes must not be equal")
	}
	if (Content{}).Equal(NewContent(nil)) {
		t.Fatal("zero content must not equal constructed content")
	}
}

func TestNewRevisionNormalizesCitations(t *testing.T) {
	id, _ := NewRevisionID("rev-1")
	page, _ := NewPageID("pg-1")
	z, _ := NewSourceLocator("./sources/z.pdf")
	a, _ := NewSourceLocator("./sources/a.md")
	cz, _ := NewCitation(id, z)
	ca, _ := NewCitation(id, a)
	dup, _ := NewCitation(id, z)

	rev, err := NewRevision(id, page, NewContent([]byte("body")), []Citation{cz, ca, dup})
	if err != nil {
		t.Fatalf("NewRevision: %v", err)
	}
	got := rev.Citations()
	if len(got) != 2 || got[0].Source() != a || got[1].Source() != z {
		t.Fatalf("citations = %#v, want sorted deduplicated [%q %q]", got, a, z)
	}
	if got[0].Revision() != id {
		t.Fatalf("citation revision = %q, want %q", got[0].Revision(), id)
	}
	got[0] = dup
	if rev.Citations()[0].Source() != a {
		t.Fatal("Citations must return a copy")
	}
}

func TestNewRevisionRejectsForeignCitation(t *testing.T) {
	id, _ := NewRevisionID("rev-2")
	page, _ := NewPageID("pg-1")
	src, _ := NewSourceLocator("sources/a.md")
	foreign, _ := NewCitation("rev-other", src)
	if _, err := NewRevision(id, page, NewContent(nil), []Citation{foreign}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
}

func TestPageAndRelationshipValidation(t *testing.T) {
	pageID, _ := NewPageID("pg-1")
	otherID, _ := NewPageID("pg-2")
	rev, _ := NewRevisionID("rev-1")
	path, err := NewPath("wiki/index.md")
	if err != nil {
		t.Fatalf("NewPath: %v", err)
	}
	page, err := NewPage(pageID, path, rev)
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	if page.ID() != pageID || page.Path() != path || page.Current() != rev {
		t.Fatalf("unexpected page fields: %#v", page)
	}
	rel, err := NewRelationship(pageID, otherID, RelationLink)
	if err != nil {
		t.Fatalf("NewRelationship: %v", err)
	}
	if rel.From() != pageID || rel.To() != otherID || rel.Kind() != RelationLink {
		t.Fatalf("unexpected relationship: %#v", rel)
	}
	if _, err := NewRelationship(pageID, pageID, RelationLink); !errors.Is(err, ErrInvalid) {
		t.Fatalf("self relationship err = %v, want ErrInvalid", err)
	}
	if _, err := NewRelationship(pageID, otherID, "citation"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unknown kind err = %v, want ErrInvalid", err)
	}
}

func TestPathRules(t *testing.T) {
	valid := []string{"index.md", "wiki/markdown.md", "目录/页.md"}
	for _, raw := range valid {
		if _, err := NewPath(raw); err != nil {
			t.Errorf("NewPath(%q) unexpected error: %v", raw, err)
		}
	}
	invalid := []string{"", "/index.md", "wiki/", "wiki\\index.md", "wiki//a.md", "../a.md", "wiki/./a.md", "wiki/a.txt", "wiki/a:b.md", "wiki/\x00.md"}
	for _, raw := range invalid {
		if _, err := NewPath(raw); !errors.Is(err, ErrInvalid) {
			t.Errorf("NewPath(%q) err = %v, want ErrInvalid", raw, err)
		}
	}
}
