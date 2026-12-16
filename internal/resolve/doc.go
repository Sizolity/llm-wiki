// Package resolve classifies each parsed link against a read-only workspace
// snapshot. It decides whether a link is a page relationship, a same-page
// anchor, an external link, a local resource, or a citation.
//
// The package imports parse and core plus the standard library only. It does
// not read Git, SQLite, or the file system; the caller supplies Snapshot.
package resolve
