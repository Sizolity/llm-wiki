package wiki

import (
	"slices"

	"karo/internal/assemble"
	"karo/internal/core"
	"karo/internal/parse"
	"karo/internal/resolve"
)

// Core domain values. Citations are revision-to-source pairs; relationships
// are derived page-to-page links; content is the exact raw page bytes.
type (
	PageID        = core.PageID
	RevisionID    = core.RevisionID
	Path          = core.Path
	Content       = core.Content
	SourceLocator = core.SourceLocator
	Citation      = core.Citation
	Revision      = core.Revision
	Page          = core.Page
	RelationKind  = core.RelationKind
	Relationship  = core.Relationship
)

// RelationLink is the only relationship kind currently produced.
const RelationLink = core.RelationLink

var (
	// ErrInvalid wraps invalid core value violations.
	ErrInvalid = core.ErrInvalid
	// ErrNotText reports bytes that are not UTF-8 Markdown text.
	ErrNotText = parse.ErrNotText
	// ErrInvalidPath reports an unusable page path passed to Parse.
	ErrInvalidPath = parse.ErrInvalidPath
)

// Raw page parsing and resolution values.
type (
	Span             = parse.Span
	PageMeta         = parse.PageMeta
	Heading          = parse.Heading
	Section          = parse.Section
	Link             = parse.Link
	Definition       = parse.Definition
	Diagnostic       = parse.Diagnostic
	Document         = parse.Document
	FileKind         = resolve.FileKind
	Role             = resolve.Role
	TargetKind       = resolve.TargetKind
	ResolvedLink     = resolve.ResolvedLink
	ResolvedDocument = resolve.ResolvedDocument
	Snapshot         = resolve.Snapshot
	Result           = assemble.Result
)

// File kinds reported by Snapshot.FileKind for existing non-page files.
const (
	FileSource FileKind = resolve.FileSource
	FileAsset  FileKind = resolve.FileAsset
)

// Semantic link roles produced by Resolve.
const (
	RolePage     Role = resolve.RolePage
	RoleAnchor   Role = resolve.RoleAnchor
	RoleExternal Role = resolve.RoleExternal
	RoleResource Role = resolve.RoleResource
	RoleCitation Role = resolve.RoleCitation
	RoleInvalid  Role = resolve.RoleInvalid
)

// Objective target kinds produced by Resolve.
const (
	TargetPage     TargetKind = resolve.TargetPage
	TargetAnchor   TargetKind = resolve.TargetAnchor
	TargetExternal TargetKind = resolve.TargetExternal
	TargetFile     TargetKind = resolve.TargetFile
	TargetInvalid  TargetKind = resolve.TargetInvalid
)

// Non-fatal diagnostic codes emitted by Parse and Resolve.
const (
	CodeMetaMalformed  = parse.CodeMetaMalformed
	CodeMetaMissingID  = parse.CodeMetaMissingID
	CodeMetaInvalidID  = parse.CodeMetaInvalidID
	CodeTargetEscape   = resolve.CodeTargetEscape
	CodeTargetInvalid  = resolve.CodeTargetInvalid
	CodeIntentMismatch = resolve.CodeIntentMismatch
	CodeTargetMissing  = resolve.CodeTargetMissing
	CodeAnchorMissing  = resolve.CodeAnchorMissing
)

// BuildResult is the complete outcome of one Build call. Diagnostics are
// non-fatal problems found while parsing or resolving the page.
type BuildResult struct {
	Page          Page
	Revision      Revision
	Relationships []Relationship
	Diagnostics   []Diagnostic
}

// Parse turns raw page bytes into a syntactic document. It performs no file
// system access and classifies no link targets.
func Parse(pagePath string, raw []byte) (Document, error) {
	return parse.Parse(pagePath, raw)
}

// Resolve classifies every link in doc against the read-only snapshot.
func Resolve(doc Document, snap Snapshot) ResolvedDocument {
	return resolve.Resolve(doc, snap)
}

// Assemble converts a resolved document and the exact raw bytes into core
// values. diagnostics never block assembly.
func Assemble(resolved ResolvedDocument, revisionID RevisionID, raw []byte) (Result, error) {
	return assemble.Assemble(resolved, revisionID, raw)
}

// Build runs Parse, Resolve, and Assemble in order and returns the core values
// together with all non-fatal diagnostics.
func Build(pagePath string, raw []byte, revisionID RevisionID, snap Snapshot) (BuildResult, error) {
	doc, err := Parse(pagePath, raw)
	if err != nil {
		return BuildResult{}, err
	}
	resolved := Resolve(doc, snap)
	res, err := Assemble(resolved, revisionID, raw)
	if err != nil {
		return BuildResult{}, err
	}
	return BuildResult{
		Page:          res.Page,
		Revision:      res.Revision,
		Relationships: res.Relationships,
		Diagnostics:   slices.Clone(resolved.Diags),
	}, nil
}
