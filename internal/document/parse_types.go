package document

import "errors"

var (
	// ErrNotText reports invalid UTF-8 or a NUL byte.
	ErrNotText = errors.New("page parse: content is not UTF-8 text")
	// ErrInvalidPath reports an empty path or one containing control bytes.
	ErrInvalidPath = errors.New("page parse: invalid page path")
)

// Diagnostic codes emitted by Parse. All parser diagnostics are non-fatal
// semantic problems; readability failures are returned as errors instead.
const (
	CodeMetaMalformed = "meta_malformed"
	CodeMetaMissingID = "meta_missing_id"
	CodeMetaInvalidID = "meta_invalid_id"
)

// Span is a half-open byte range [Start, End) in the original page bytes.
type Span struct {
	Start int
	End   int
}

func spanValid(s Span, n int) bool {
	return 0 <= s.Start && s.Start <= s.End && s.End <= n
}

// PageMeta is the semantic content of the wiki-meta comment. Only the page
// identity is meaningful; unknown keys are ignored by design.
type PageMeta struct {
	ID string
}

// Heading is one structural heading in the page outline.
type Heading struct {
	Level int
	Text  string
	Slug  string
	Span  Span
}

// Section is one heading and the regions and subsections below it. Spans of
// sibling sections never overlap.
type Section struct {
	Heading  Heading
	Span     Span
	Children []Section
}

// Link is a syntactically recognized CommonMark link or image occurrence.
// Label is the normalized reference label for reference-style links, and
// empty for inline links and autolinks. TargetSpan is the byte range of the
// destination inside inline link syntax or an autolink; it is zero when the
// destination lives in a reference definition.
type Link struct {
	Text       string
	Label      string
	Target     string
	Image      bool
	Span       Span
	TargetSpan Span
}

// Definition is a document-local link label definition ([label]: target).
// TargetSpan is the byte range of the destination text on the definition line.
type Definition struct {
	Label      string
	Target     string
	Span       Span
	TargetSpan Span
}

// Diagnostic is a non-fatal problem discovered while parsing one document.
type Diagnostic struct {
	Code    string
	Message string
	Span    Span
}

// Document is the complete syntactic parse result for one page file.
type Document struct {
	Path     string
	Title    string
	Meta     PageMeta
	Sections []Section
	Links    []Link
	Defs     []Definition
	Diags    []Diagnostic
}
