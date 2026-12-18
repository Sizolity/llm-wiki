package document

import (
	"karo/internal/core"
)

// FileKind classifies an existing non-page workspace file.
type FileKind string

const (
	FileSource FileKind = "source"
	FileAsset  FileKind = "asset"
)

// Snapshot is the read-only page and file lookup used during link resolution.
type Snapshot interface {
	// PageByPath resolves a page path to its page identity.
	PageByPath(path string) (id core.PageID, ok bool)
	// FileKind reports whether an existing non-page file is a source or asset.
	// ok is false when the file does not exist or is not a regular file.
	FileKind(path string) (kind FileKind, ok bool)
	// HasAnchor reports whether the page with this identity has a heading slug.
	HasAnchor(id core.PageID, slug string) bool
}

// Role is the semantic use of a link. RolePage includes dangling .md targets;
// only links with a non-empty Page identity can become core.Relationship.
type Role string

const (
	RolePage     Role = "page"
	RoleAnchor   Role = "anchor"
	RoleExternal Role = "external"
	RoleResource Role = "resource"
	RoleCitation Role = "citation"
	RoleInvalid  Role = "invalid"
)

// TargetKind is the objective kind of the resolved destination, independent
// of what the label prefix or section context intended.
type TargetKind string

const (
	TargetPage     TargetKind = "page"
	TargetAnchor   TargetKind = "anchor"
	TargetExternal TargetKind = "external"
	TargetFile     TargetKind = "file"
	TargetInvalid  TargetKind = "invalid"
)

// Diagnostic codes emitted by Resolve.
const (
	CodeTargetEscape   = "target_escape"
	CodeTargetInvalid  = "target_invalid"
	CodeIntentMismatch = "intent_mismatch"
	CodeTargetMissing  = "target_missing"
	CodeAnchorMissing  = "anchor_missing"
)

// ResolvedLink is one parsed link with its classified destination.
type ResolvedLink struct {
	Link
	Role     Role
	Kind     TargetKind
	Page     core.PageID // non-empty only when Role==RolePage and the page exists
	Locator  string      // cleaned workspace-relative path, or external URL without fragment
	Fragment string
	Exists   bool
}

// ResolvedDocument is the immutable output of Resolve.
type ResolvedDocument struct {
	Source Document
	Links  []ResolvedLink
	Diags  []Diagnostic
}

// Resolve classifies every parsed link. Parse diagnostics are copied into
// ResolvedDocument.Diags and combined with resolution diagnostics.
func Resolve(doc Document, snap Snapshot) ResolvedDocument {
	out := ResolvedDocument{
		Source: doc,
		Links:  make([]ResolvedLink, 0, len(doc.Links)),
		Diags:  append([]Diagnostic(nil), doc.Diags...),
	}
	for _, link := range doc.Links {
		resolved, diags := resolveLink(doc, snap, link)
		out.Links = append(out.Links, resolved)
		out.Diags = append(out.Diags, diags...)
	}
	return out
}
