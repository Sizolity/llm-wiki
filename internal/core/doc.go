// Package core holds the Wiki domain values and their invariants.
//
// The package imports only internal/paths, internal/validate, and the standard
// library. It knows nothing about Markdown, HTML comments, Git, SQLite, or the
// file system: adapters and the parsing pipeline convert their data into these
// values before calling in.
package core
