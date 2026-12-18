package document

import (
	"bytes"
	"errors"
	"slices"
)

// RewriteTargets replaces link and definition destinations for which replace
// returns ok. Replacement strings are inserted verbatim into the original
// bytes; byte spans are verified not to overlap before any rewrite happens.
func RewriteTargets(raw []byte, doc Document, replace func(target string) (string, bool)) ([]byte, bool, error) {
	type edit struct {
		span        Span
		replacement string
	}
	edits := make([]edit, 0)
	add := func(span Span) {
		if span.Start == 0 && span.End == 0 {
			return
		}
		if !spanValid(span, len(raw)) || span.End <= span.Start {
			return
		}
		target := string(raw[span.Start:span.End])
		replacement, ok := replace(target)
		if !ok || replacement == target {
			return
		}
		edits = append(edits, edit{span: span, replacement: replacement})
	}
	for _, def := range doc.Defs {
		add(def.TargetSpan)
	}
	for _, link := range doc.Links {
		if link.Label != "" {
			continue
		}
		add(link.TargetSpan)
	}
	if len(edits) == 0 {
		return slices.Clone(raw), false, nil
	}
	slices.SortFunc(edits, func(a, b edit) int {
		if a.span.Start != b.span.Start {
			return a.span.Start - b.span.Start
		}
		return a.span.End - b.span.End
	})
	for i := 1; i < len(edits); i++ {
		if edits[i].span.Start < edits[i-1].span.End {
			return nil, false, errors.New("parse: overlapping link target rewrites")
		}
	}
	var out bytes.Buffer
	pos := 0
	for _, e := range edits {
		out.Write(raw[pos:e.span.Start])
		out.WriteString(e.replacement)
		pos = e.span.End
	}
	out.Write(raw[pos:])
	return out.Bytes(), true, nil
}
