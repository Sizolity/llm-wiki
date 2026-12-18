package core

import (
	"errors"
	"testing"
	"time"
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
	z, _ := NewSource("./sources/z.pdf")
	a, _ := NewSource("./sources/a.md")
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
	// Unsorted input with several duplicates still collapses to one per source.
	rev2, err := NewRevision(id, page, NewContent([]byte("body")), []Citation{cz, ca, ca, cz, cz})
	if err != nil {
		t.Fatalf("NewRevision duplicates: %v", err)
	}
	if got2 := rev2.Citations(); len(got2) != 2 || got2[0].Source() != a || got2[1].Source() != z {
		t.Fatalf("deduplicated citations = %+v", got2)
	}
}

func TestOpaqueDomainValues(t *testing.T) {
	for _, raw := range []string{"sources/a.pdf", "https://example.org/a b", "wiki path/doc.md"} {
		if _, err := NewSource(raw); err != nil {
			t.Errorf("NewSource(%q) unexpected error: %v", raw, err)
		}
	}
	if _, err := NewSource(""); !errors.Is(err, ErrInvalid) {
		t.Errorf("empty source locator err = %v, want ErrInvalid", err)
	}
	if _, err := NewPageID(""); !errors.Is(err, ErrInvalid) {
		t.Errorf("empty page id err = %v, want ErrInvalid", err)
	}
	if _, err := NewRevisionID(""); !errors.Is(err, ErrInvalid) {
		t.Errorf("empty revision id err = %v, want ErrInvalid", err)
	}
	if _, err := NewPath(""); !errors.Is(err, ErrInvalid) {
		t.Errorf("empty path err = %v, want ErrInvalid", err)
	}
	if p, err := NewPath("../outside.txt"); err != nil || p != "../outside.txt" {
		t.Fatalf("core must treat path as opaque: %q, %v", p, err)
	}
}

func TestNewRevisionRejectsForeignCitation(t *testing.T) {
	id, _ := NewRevisionID("rev-2")
	page, _ := NewPageID("pg-1")
	src, _ := NewSource("sources/a.md")
	foreign, _ := NewCitation("rev-other", src)
	if _, err := NewRevision(id, page, NewContent(nil), []Citation{foreign}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}
}

func TestPageDomainRelations(t *testing.T) {
	pageID, _ := NewPageID("pg-1")
	otherID, _ := NewPageID("pg-2")
	rev, _ := NewRevisionID("rev-1")
	path, err := NewPath("opaque-location")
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
	if _, err := NewPage(pageID, "", rev); !errors.Is(err, ErrInvalid) {
		t.Fatalf("page without location err = %v, want ErrInvalid", err)
	}
	if _, err := NewRelationship(pageID, pageID, RelationLink); !errors.Is(err, ErrInvalid) {
		t.Fatalf("self relationship err = %v, want ErrInvalid", err)
	}
	if _, err := NewRelationship(pageID, otherID, "citation"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unknown relation kind err = %v, want ErrInvalid", err)
	}
}

func TestPageTransitions(t *testing.T) {
	pageID, _ := NewPageID("pg-1")
	rev1, _ := NewRevisionID("rev-1")
	rev2, _ := NewRevisionID("rev-2")
	path1, _ := NewPath("opaque/location-one")
	path2, _ := NewPath("opaque/location-two")
	page, err := NewPage(pageID, path1, rev1)
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	if !page.Accepts(rev1) || page.Accepts(rev2) || page.Accepts("") {
		t.Fatalf("Accepts mismatch for %q", page.Current())
	}
	moved, err := page.Move(path2)
	if err != nil {
		t.Fatalf("Move: %v", err)
	}
	if moved.ID() != page.ID() || moved.Current() != rev1 || moved.Path() != path2 {
		t.Fatalf("moved = %+v", moved)
	}
	if _, err := page.Move(""); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty move target err = %v", err)
	}
}

func TestRevisionMetadata(t *testing.T) {
	at := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	meta, err := NewRevisionMeta(at, "agent:wiki")
	if err != nil {
		t.Fatalf("NewRevisionMeta: %v", err)
	}
	if _, err := NewRevisionMeta(time.Time{}, "agent"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("zero time err = %v", err)
	}
	if _, err := NewRevisionMeta(at, ""); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty actor err = %v", err)
	}
	id, _ := NewRevisionID("rev-meta")
	page, _ := NewPageID("pg-meta")
	rev, err := NewRevision(id, page, NewContent([]byte("body")), nil, meta)
	if err != nil {
		t.Fatalf("NewRevision: %v", err)
	}
	if !rev.CreatedAt().Equal(at) || rev.Actor() != "agent:wiki" {
		t.Fatalf("metadata = %v / %q", rev.CreatedAt(), rev.Actor())
	}
	if _, err := NewRevision(id, page, NewContent([]byte("body")), nil, meta, meta); !errors.Is(err, ErrInvalid) {
		t.Fatalf("duplicate meta err = %v", err)
	}
	legacy, err := NewRevision(id, page, NewContent([]byte("body")), nil)
	if err != nil {
		t.Fatalf("legacy NewRevision: %v", err)
	}
	if !legacy.CreatedAt().IsZero() || legacy.Actor() != "" {
		t.Fatalf("legacy metadata = %v / %q", legacy.CreatedAt(), legacy.Actor())
	}
}
