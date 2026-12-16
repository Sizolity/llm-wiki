package resolve

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"karo/internal/parse"
	"karo/internal/paths"
)

type intent int

const (
	intentNone intent = iota
	intentPage
	intentAnchor
	intentExternal
	intentResource
	intentCitation
)

func intentFromLabel(label string) intent {
	switch {
	case strings.HasPrefix(label, "p-"):
		return intentPage
	case strings.HasPrefix(label, "a-"):
		return intentAnchor
	case strings.HasPrefix(label, "u-"):
		return intentExternal
	case strings.HasPrefix(label, "i-"):
		return intentResource
	case strings.HasPrefix(label, "c-"):
		return intentCitation
	default:
		return intentNone
	}
}

func (i intent) String() string {
	switch i {
	case intentPage:
		return "page"
	case intentAnchor:
		return "anchor"
	case intentExternal:
		return "external"
	case intentResource:
		return "resource"
	case intentCitation:
		return "citation"
	case intentNone:
		return "none"
	default:
		return fmt.Sprintf("intent(%d)", int(i))
	}
}

func resolveLink(doc parse.Document, snap Snapshot, link parse.Link) (ResolvedLink, []parse.Diagnostic) {
	rl := ResolvedLink{Link: link, Role: RoleInvalid, Kind: TargetInvalid}
	var diags []parse.Diagnostic
	report := func(code, message string) {
		diags = append(diags, parse.Diagnostic{Code: code, Message: message, Span: link.Span})
	}
	mismatch := func(want intent) {
		if got := intentFromLabel(link.Label); got != intentNone && got != want {
			report(CodeIntentMismatch, fmt.Sprintf("label %q declares %s, but target resolves as %s", link.Label, got, want))
		}
	}

	u, err := url.Parse(link.Target)
	if err != nil {
		report(CodeTargetInvalid, "target is not a valid URL or path")
		return rl, diags
	}

	if u.Scheme != "" {
		if !validExternal(u) {
			report(CodeTargetInvalid, fmt.Sprintf("unsupported external target %q", link.Target))
			return rl, diags
		}
		rl.Kind = TargetExternal
		rl.Locator = externalLocator(u)
		rl.Fragment = u.Fragment
		rl.Exists = true
		if intentFromLabel(link.Label) == intentCitation || inReferenceSection(doc, link.Span.Start) {
			rl.Role = RoleCitation
			mismatch(intentCitation)
		} else {
			rl.Role = RoleExternal
			mismatch(intentExternal)
		}
		return rl, diags
	}

	if u.Host != "" {
		report(CodeTargetInvalid, "protocol-relative targets are not supported")
		return rl, diags
	}

	if u.Path == "" {
		if u.Fragment == "" {
			report(CodeTargetInvalid, "link has neither a path nor a fragment")
			return rl, diags
		}
		rl.Kind = TargetAnchor
		rl.Role = RoleAnchor
		rl.Fragment = u.Fragment
		rl.Exists = documentHasAnchor(doc, u.Fragment)
		mismatch(intentAnchor)
		if !rl.Exists {
			report(CodeAnchorMissing, fmt.Sprintf("anchor %q does not exist in this page", u.Fragment))
		}
		return rl, diags
	}

	canonical, err := paths.Resolve(doc.Path, u.Path)
	if err != nil {
		if errors.Is(err, paths.ErrEscape) {
			report(CodeTargetEscape, "target escapes the workspace root")
		} else {
			report(CodeTargetInvalid, "local target must be a plain relative file path")
		}
		return rl, diags
	}
	rl.Locator = canonical
	rl.Fragment = u.Fragment

	if pageID, exists := snap.PageByPath(canonical); exists {
		rl.Role = RolePage
		rl.Kind = TargetPage
		rl.Page = pageID
		rl.Exists = true
		mismatch(intentPage)
		if rl.Fragment != "" && !snap.HasAnchor(pageID, rl.Fragment) {
			report(CodeAnchorMissing, fmt.Sprintf("anchor %q does not exist in target page", rl.Fragment))
		}
		return rl, diags
	}

	if link.Image {
		rl.Role = RoleResource
		rl.Kind = TargetFile
		rl.Exists = fileExists(snap, canonical)
		mismatch(intentResource)
		if !rl.Exists {
			report(CodeTargetMissing, fmt.Sprintf("resource %q does not exist", canonical))
		}
		return rl, diags
	}

	if intentFromLabel(link.Label) == intentCitation || inReferenceSection(doc, link.Span.Start) {
		rl.Role = RoleCitation
		rl.Kind = TargetFile
		rl.Exists = fileExists(snap, canonical)
		mismatch(intentCitation)
		if !rl.Exists {
			report(CodeTargetMissing, fmt.Sprintf("source %q does not exist", canonical))
		}
		return rl, diags
	}

	if fileExists(snap, canonical) {
		rl.Role = RoleResource
		rl.Kind = TargetFile
		rl.Exists = true
		mismatch(intentResource)
		return rl, diags
	}

	if paths.IsPageFile(canonical) {
		rl.Role = RolePage
		rl.Kind = TargetPage
		rl.Exists = false
		mismatch(intentPage)
		report(CodeTargetMissing, fmt.Sprintf("page %q does not exist", canonical))
		return rl, diags
	}

	rl.Role = RoleResource
	rl.Kind = TargetFile
	rl.Exists = false
	mismatch(intentResource)
	report(CodeTargetMissing, fmt.Sprintf("resource %q does not exist", canonical))
	return rl, diags
}

func validExternal(u *url.URL) bool {
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return u.Host != ""
	case "mailto":
		return u.Path != ""
	default:
		return false
	}
}

func externalLocator(u *url.URL) string {
	copied := *u
	copied.Fragment = ""
	copied.RawFragment = ""
	return copied.String()
}

func fileExists(snap Snapshot, canonical string) bool {
	_, ok := snap.FileKind(canonical)
	return ok
}

func inReferenceSection(doc parse.Document, offset int) bool {
	for _, sec := range doc.Sections {
		if sec.Span.Start <= offset && offset < sec.Span.End {
			return strings.TrimSpace(sec.Heading.Text) == "引用"
		}
	}
	return false
}

func documentHasAnchor(doc parse.Document, slug string) bool {
	var walk func([]parse.Section) bool
	walk = func(sections []parse.Section) bool {
		for _, sec := range sections {
			if sec.Heading.Slug == slug || walk(sec.Children) {
				return true
			}
		}
		return false
	}
	return walk(doc.Sections)
}
