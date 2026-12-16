package core

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"karo/internal/paths"
	"karo/internal/validate"
)

// ErrInvalid is wrapped by every value-rule violation in this package.
var ErrInvalid = errors.New("wiki/core: invalid value")

func invalid(field, reason string) error {
	return fmt.Errorf("%w: %s: %s", ErrInvalid, field, reason)
}

// PageID is the stable identity of a Page. It is opaque to the domain; the
// page file carries the same token inside its wiki-meta comment.
type PageID string

// NewPageID validates a page identity token.
func NewPageID(raw string) (PageID, error) {
	if err := checkToken("page id", raw); err != nil {
		return "", err
	}
	return PageID(raw), nil
}

// RevisionID identifies one immutable page snapshot in the repository.
type RevisionID string

// NewRevisionID validates a revision identity token.
func NewRevisionID(raw string) (RevisionID, error) {
	if err := checkToken("revision id", raw); err != nil {
		return "", err
	}
	return RevisionID(raw), nil
}

// Path is the current workspace-relative address of a Page, slash separated.
type Path string

// NewPath validates a portable page path. All path policy lives in package
// paths; core keeps only the domain type.
func NewPath(raw string) (Path, error) {
	clean, err := paths.CleanPage(raw)
	if err != nil {
		return "", fmt.Errorf("%w: path: %w", ErrInvalid, err)
	}
	return Path(clean), nil
}

func checkToken(field, raw string) error {
	if !validate.Token(raw) {
		return invalid(field, "must be non-empty without whitespace or control characters")
	}
	return nil
}

// Content is an immutable page snapshot: the exact file bytes plus their
// SHA-256 digest. Parsing never rewrites it.
type Content struct {
	body   string
	digest string
}

// NewContent copies the raw file bytes and computes their digest.
func NewContent(body []byte) Content {
	sum := sha256.Sum256(body)
	return Content{
		body:   string(body),
		digest: hex.EncodeToString(sum[:]),
	}
}

// Body returns a copy of the raw bytes.
func (c Content) Body() []byte { return []byte(c.body) }

// String returns the raw bytes as an immutable string.
func (c Content) String() string { return c.body }

// Digest returns the lowercase hex SHA-256 of the raw bytes.
func (c Content) Digest() string { return c.digest }

// Equal reports whether two snapshots have identical bytes.
func (c Content) Equal(other Content) bool { return c.digest != "" && c.digest == other.digest }

// SourceLocator identifies where cited material lives: a normalized local path
// or an external URL. It is only a value; sources have no entity or version in
// this model.
type SourceLocator string

// NewSourceLocator validates a non-empty locator without line breaks.
func NewSourceLocator(raw string) (SourceLocator, error) {
	if raw == "" || raw != strings.TrimSpace(raw) {
		return "", invalid("source locator", "must be non-empty without surrounding whitespace")
	}
	for _, r := range raw {
		if unicode.IsControl(r) {
			return "", invalid("source locator", "contains a control character")
		}
	}
	return SourceLocator(raw), nil
}

// Citation is the immutable correspondence between one Revision and one
// Source. It carries no digest, version, or anchor.
type Citation struct {
	revision RevisionID
	source   SourceLocator
}

// NewCitation builds a citation. The revision ID is checked again when the
// citation is attached to a Revision.
func NewCitation(revision RevisionID, source SourceLocator) (Citation, error) {
	if err := checkToken("revision id", string(revision)); err != nil {
		return Citation{}, err
	}
	if _, err := NewSourceLocator(string(source)); err != nil {
		return Citation{}, err
	}
	return Citation{revision: revision, source: source}, nil
}

// Revision returns the cited revision.
func (c Citation) Revision() RevisionID { return c.revision }

// Source returns the cited source locator.
func (c Citation) Source() SourceLocator { return c.source }

// Revision is an immutable page snapshot and the sources it cites.
type Revision struct {
	id        RevisionID
	page      PageID
	content   Content
	citations []Citation
}

// NewRevision validates and freezes a revision. Citations are deduplicated by
// source and sorted, so two equal citation sets produce equal revisions.
func NewRevision(id RevisionID, page PageID, content Content, citations []Citation) (Revision, error) {
	if err := checkToken("revision id", string(id)); err != nil {
		return Revision{}, err
	}
	if err := checkToken("page id", string(page)); err != nil {
		return Revision{}, err
	}
	if content.digest == "" {
		return Revision{}, invalid("content", "must be constructed with NewContent")
	}
	normalized := make([]Citation, 0, len(citations))
	for _, c := range citations {
		if c.revision != id {
			return Revision{}, invalid("citation", "belongs to another revision")
		}
		if _, err := NewSourceLocator(string(c.source)); err != nil {
			return Revision{}, err
		}
		normalized = append(normalized, c)
	}
	slices.SortFunc(normalized, func(a, b Citation) int {
		return strings.Compare(string(a.source), string(b.source))
	})
	normalized = slices.CompactFunc(normalized, func(a, b Citation) bool {
		return a.source == b.source
	})
	return Revision{id: id, page: page, content: content, citations: normalized}, nil
}

// ID returns the revision identity.
func (r Revision) ID() RevisionID { return r.id }

// Page returns the owning page identity.
func (r Revision) Page() PageID { return r.page }

// Content returns the raw snapshot.
func (r Revision) Content() Content { return r.content }

// Citations returns a copy of the citation set.
func (r Revision) Citations() []Citation { return slices.Clone(r.citations) }

// Page is the aggregate root: a stable identity, a mutable current address,
// and a pointer to its current revision.
type Page struct {
	id      PageID
	path    Path
	current RevisionID
}

// NewPage validates and builds a page value.
func NewPage(id PageID, currentPath Path, current RevisionID) (Page, error) {
	if err := checkToken("page id", string(id)); err != nil {
		return Page{}, err
	}
	if _, err := NewPath(string(currentPath)); err != nil {
		return Page{}, err
	}
	if err := checkToken("revision id", string(current)); err != nil {
		return Page{}, err
	}
	return Page{id: id, path: currentPath, current: current}, nil
}

// ID returns the stable page identity.
func (p Page) ID() PageID { return p.id }

// Path returns the current address.
func (p Page) Path() Path { return p.path }

// Current returns the current revision identity.
func (p Page) Current() RevisionID { return p.current }

// RelationKind names the semantic edge between two pages. Only plain links
// exist today; citation and resource links are not relationships.
type RelationKind string

// RelationLink is a body link from one page to another.
const RelationLink RelationKind = "link"

// Relationship is a derived, existence-checked edge between two pages.
type Relationship struct {
	from PageID
	to   PageID
	kind RelationKind
}

// NewRelationship validates an edge. Self-links are not relationships.
func NewRelationship(from, to PageID, kind RelationKind) (Relationship, error) {
	if err := checkToken("from page", string(from)); err != nil {
		return Relationship{}, err
	}
	if err := checkToken("to page", string(to)); err != nil {
		return Relationship{}, err
	}
	if from == to {
		return Relationship{}, invalid("relationship", "a page cannot relate to itself")
	}
	if kind != RelationLink {
		return Relationship{}, invalid("relationship kind", fmt.Sprintf("unsupported kind %q", kind))
	}
	return Relationship{from: from, to: to, kind: kind}, nil
}

// From returns the source page identity.
func (r Relationship) From() PageID { return r.from }

// To returns the target page identity.
func (r Relationship) To() PageID { return r.to }

// Kind returns the edge kind.
func (r Relationship) Kind() RelationKind { return r.kind }
