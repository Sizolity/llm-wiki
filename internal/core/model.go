package core

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// ErrInvalid is wrapped by every value-rule violation in this package.
var ErrInvalid = errors.New("wiki/core: invalid value")

func invalid(field, reason string) error {
	return fmt.Errorf("%w: %s: %s", ErrInvalid, field, reason)
}

func requireNonEmpty(field, raw string) error {
	if raw == "" {
		return invalid(field, "must not be empty")
	}
	return nil
}

// PageID is the stable identity of a Page. It is opaque to the domain; the
// page file carries the same token inside its wiki-meta comment.
type PageID string

// NewPageID requires a non-empty opaque identity; lexical token rules belong
// to the file format that carries the identity, not to the domain.
func NewPageID(raw string) (PageID, error) {
	if raw == "" {
		return "", invalid("page id", "must not be empty")
	}
	return PageID(raw), nil
}

// RevisionID identifies one immutable page snapshot in the repository.
type RevisionID string

// NewRevisionID requires a non-empty opaque revision identity.
func NewRevisionID(raw string) (RevisionID, error) {
	if raw == "" {
		return "", invalid("revision id", "must not be empty")
	}
	return RevisionID(raw), nil
}

// Path is an opaque page location token.
type Path string

// NewPath requires a non-empty opaque location value.
func NewPath(raw string) (Path, error) {
	if err := requireNonEmpty("path", raw); err != nil {
		return "", err
	}
	return Path(raw), nil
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

// Source is the cited material locator: a normalized local path or external
// URL chosen by the interaction layer. Core treats it as an opaque non-empty
// value; sources have no stored bytes, entity lifecycle, version or drift.
type Source string

// NewSource requires a non-empty source locator.
func NewSource(raw string) (Source, error) {
	if raw == "" {
		return "", invalid("source", "must not be empty")
	}
	return Source(raw), nil
}

// Citation is the immutable correspondence between one Revision and one
// Source. It carries no digest, version, or anchor.
type Citation struct {
	revision RevisionID
	source   Source
}

// NewCitation builds a citation. The revision ID is checked again when the
// citation is attached to a Revision.
func NewCitation(revision RevisionID, source Source) (Citation, error) {
	if err := requireNonEmpty("revision id", string(revision)); err != nil {
		return Citation{}, err
	}
	if _, err := NewSource(string(source)); err != nil {
		return Citation{}, err
	}
	return Citation{revision: revision, source: source}, nil
}

// Revision returns the cited revision.
func (c Citation) Revision() RevisionID { return c.revision }

// Source returns the cited source locator.
func (c Citation) Source() Source { return c.source }

// Actor identifies who caused a revision.
type Actor string

// NewActor requires a non-empty actor value.
func NewActor(raw string) (Actor, error) {
	if err := requireNonEmpty("actor", raw); err != nil {
		return "", err
	}
	return Actor(raw), nil
}

// RevisionMeta carries optional revision provenance attributes.
type RevisionMeta struct {
	createdAt time.Time
	actor     Actor
}

// NewRevisionMeta validates revision provenance metadata.
func NewRevisionMeta(createdAt time.Time, actor string) (RevisionMeta, error) {
	if createdAt.IsZero() {
		return RevisionMeta{}, invalid("created at", "must not be zero")
	}
	a, err := NewActor(actor)
	if err != nil {
		return RevisionMeta{}, err
	}
	return RevisionMeta{createdAt: createdAt, actor: a}, nil
}

func (m RevisionMeta) validate() error {
	if m.createdAt.IsZero() {
		return invalid("created at", "must not be zero")
	}
	if _, err := NewActor(string(m.actor)); err != nil {
		return err
	}
	return nil
}

// CreatedAt returns the revision creation time.
func (m RevisionMeta) CreatedAt() time.Time { return m.createdAt }

// Actor returns the revision author identity.
func (m RevisionMeta) Actor() Actor { return m.actor }

// Revision is an immutable page snapshot and the sources it cites.
type Revision struct {
	id        RevisionID
	page      PageID
	content   Content
	citations []Citation
	createdAt time.Time
	actor     Actor
}

// NewRevision validates and freezes a revision. Citations are deduplicated by
// source and sorted, so two equal citation sets produce equal revisions.
// Optional provenance metadata is validated when supplied.
func NewRevision(id RevisionID, page PageID, content Content, citations []Citation, meta ...RevisionMeta) (Revision, error) {
	if err := requireNonEmpty("revision id", string(id)); err != nil {
		return Revision{}, err
	}
	if err := requireNonEmpty("page id", string(page)); err != nil {
		return Revision{}, err
	}
	if content.digest == "" {
		return Revision{}, invalid("content", "must be constructed with NewContent")
	}
	if len(meta) > 1 {
		return Revision{}, invalid("revision meta", "at most one metadata value is allowed")
	}
	var revisionMeta RevisionMeta
	if len(meta) == 1 {
		if err := meta[0].validate(); err != nil {
			return Revision{}, err
		}
		revisionMeta = meta[0]
	}
	normalized := make([]Citation, 0, len(citations))
	for _, c := range citations {
		if c.revision != id {
			return Revision{}, invalid("citation", "belongs to another revision")
		}
		if _, err := NewSource(string(c.source)); err != nil {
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
	return Revision{
		id:        id,
		page:      page,
		content:   content,
		citations: normalized,
		createdAt: revisionMeta.createdAt,
		actor:     revisionMeta.actor,
	}, nil
}

// ID returns the revision identity.
func (r Revision) ID() RevisionID { return r.id }

// Page returns the owning page identity.
func (r Revision) Page() PageID { return r.page }

// Content returns the raw snapshot.
func (r Revision) Content() Content { return r.content }

// Citations returns a copy of the citation set.
func (r Revision) Citations() []Citation { return slices.Clone(r.citations) }

// CreatedAt returns the revision creation time, or zero when no metadata was
// supplied for a legacy revision.
func (r Revision) CreatedAt() time.Time { return r.createdAt }

// Actor returns the revision author identity, or empty for legacy revisions.
func (r Revision) Actor() Actor { return r.actor }

// Page is the aggregate root: a stable identity, a mutable current address,
// and a pointer to its current revision.
type Page struct {
	id      PageID
	path    Path
	current RevisionID
}

// NewPage validates and builds a page value.
func NewPage(id PageID, currentPath Path, current RevisionID) (Page, error) {
	if err := requireNonEmpty("page id", string(id)); err != nil {
		return Page{}, err
	}
	if _, err := NewPath(string(currentPath)); err != nil {
		return Page{}, err
	}
	if err := requireNonEmpty("revision id", string(current)); err != nil {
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

// Accepts reports whether base is still the current revision of this page.
// It is the domain check used before appending a revision or moving a page.
func (p Page) Accepts(base RevisionID) bool {
	return p.current != "" && base == p.current
}

// Move returns the page with a new current address; identity and current revision are unchanged.
func (p Page) Move(to Path) (Page, error) {
	if err := requireNonEmpty("path", string(to)); err != nil {
		return Page{}, err
	}
	return Page{id: p.id, path: to, current: p.current}, nil
}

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
	if err := requireNonEmpty("from page", string(from)); err != nil {
		return Relationship{}, err
	}
	if err := requireNonEmpty("to page", string(to)); err != nil {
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
