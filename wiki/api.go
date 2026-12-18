package wiki

import (
	"errors"
	"fmt"

	"karo/internal/core"
	"karo/internal/document"
)

// Core domain values. Citations are revision-to-source pairs; relationships
// are derived page-to-page links; content is the exact raw page bytes.
type (
	PageID       = core.PageID
	RevisionID   = core.RevisionID
	Path         = core.Path
	Content      = core.Content
	Source       = core.Source
	Citation     = core.Citation
	Revision     = core.Revision
	Page         = core.Page
	RelationKind = core.RelationKind
	Relationship = core.Relationship
	Actor        = core.Actor
	RevisionMeta = core.RevisionMeta
)

// RelationLink is the only relationship kind currently produced.
const RelationLink = core.RelationLink

// FileKind classifies an existing non-page workspace file.
type FileKind string

// FileKind classifications for existing non-page files.
const (
	FileSource FileKind = "source"
	FileAsset  FileKind = "asset"
)

var (
	// ErrInvalid wraps invalid core value violations.
	ErrInvalid = core.ErrInvalid
	// ErrNotText reports bytes that are not UTF-8 Markdown text.
	ErrNotText = errors.New("wiki: content is not UTF-8 text")
	// ErrInvalidPath reports an unusable page path passed to Build.
	ErrInvalidPath = errors.New("wiki: invalid page path")
)

// Snapshot is the read-only lookup of page paths, file kinds, and heading anchors.
type Snapshot interface {
	PageByPath(path string) (id PageID, ok bool)
	FileKind(path string) (kind FileKind, ok bool)
	HasAnchor(id PageID, slug string) bool
}

// Non-fatal diagnostic codes returned by Build.
const (
	CodeMetaMalformed  = "meta_malformed"
	CodeMetaMissingID  = "meta_missing_id"
	CodeMetaInvalidID  = "meta_invalid_id"
	CodeTargetEscape   = "target_escape"
	CodeTargetInvalid  = "target_invalid"
	CodeIntentMismatch = "intent_mismatch"
	CodeTargetMissing  = "target_missing"
	CodeAnchorMissing  = "anchor_missing"
)

// Span is a half-open byte range in the original page bytes.
type Span struct {
	Start int
	End   int
}

// Diagnostic is a non-fatal problem found while parsing or resolving a page.
type Diagnostic struct {
	Code    string
	Message string
	Span    Span
}

// BuildResult is the complete outcome of one assembled page revision.
type BuildResult struct {
	Page          Page
	Revision      Revision
	Relationships []Relationship
	Diagnostics   []Diagnostic
}

// ParsedPage is the opaque syntactic result of ParsePage. Its layout is not
// part of the contract; callers compose it with ResolveLinks.
type ParsedPage struct {
	doc document.Document
}

// ResolvedPage is the opaque result of ResolveLinks. Callers compose it with
// AssembleRevision or inspect its non-fatal diagnostics.
type ResolvedPage struct {
	resolved document.ResolvedDocument
}

// Diagnostics returns parse diagnostics as the public diagnostic value type.
func (p ParsedPage) Diagnostics() []Diagnostic {
	return publicDiagnostics(p.doc.Diags)
}

// Diagnostics returns parse and resolution diagnostics.
func (p ResolvedPage) Diagnostics() []Diagnostic {
	return publicDiagnostics(p.resolved.Diags)
}

// ParsePage is the atomic page-format contract: it parses page bytes into an
// opaque syntactic value without file-system access or link classification.
func ParsePage(pagePath string, raw []byte) (ParsedPage, error) {
	doc, err := document.Parse(pagePath, raw)
	if err != nil {
		return ParsedPage{}, publicError(err)
	}
	return ParsedPage{doc: doc}, nil
}

// ResolveLinks is the atomic link-classification contract: it classifies the
// parsed links against the read-only snapshot without writing state.
func ResolveLinks(page ParsedPage, snap Snapshot) ResolvedPage {
	return ResolvedPage{resolved: document.Resolve(page.doc, snapshotBridge{snap})}
}

// AssembleRevision converts resolved links and raw bytes into core values for revisionID.
func AssembleRevision(resolved ResolvedPage, revisionID RevisionID, raw []byte, meta ...RevisionMeta) (BuildResult, error) {
	res, err := document.Assemble(resolved.resolved, revisionID, raw, meta...)
	if err != nil {
		return BuildResult{}, err
	}
	return BuildResult{
		Page:          res.Page,
		Revision:      res.Revision,
		Relationships: res.Relationships,
		Diagnostics:   publicDiagnostics(resolved.resolved.Diags),
	}, nil
}

// Build is the composition of ParsePage, ResolveLinks, and AssembleRevision.
func Build(pagePath string, raw []byte, revisionID RevisionID, snap Snapshot, meta ...RevisionMeta) (BuildResult, error) {
	parsed, err := ParsePage(pagePath, raw)
	if err != nil {
		return BuildResult{}, err
	}
	resolved := ResolveLinks(parsed, snap)
	return AssembleRevision(resolved, revisionID, raw, meta...)
}

// snapshotBridge adapts the public Snapshot port to the document package port.
type snapshotBridge struct{ inner Snapshot }

func (b snapshotBridge) PageByPath(path string) (core.PageID, bool) {
	return b.inner.PageByPath(path)
}

func (b snapshotBridge) FileKind(path string) (document.FileKind, bool) {
	kind, ok := b.inner.FileKind(path)
	return document.FileKind(kind), ok
}

func (b snapshotBridge) HasAnchor(id core.PageID, slug string) bool {
	return b.inner.HasAnchor(id, slug)
}

func publicDiagnostics(diags []document.Diagnostic) []Diagnostic {
	out := make([]Diagnostic, 0, len(diags))
	for _, d := range diags {
		out = append(out, Diagnostic{
			Code:    d.Code,
			Message: d.Message,
			Span:    Span{Start: d.Span.Start, End: d.Span.End},
		})
	}
	return out
}

func publicError(err error) error {
	switch {
	case errors.Is(err, document.ErrNotText):
		return fmt.Errorf("%w: %v", ErrNotText, err)
	case errors.Is(err, document.ErrInvalidPath):
		return fmt.Errorf("%w: %v", ErrInvalidPath, err)
	default:
		return err
	}
}
