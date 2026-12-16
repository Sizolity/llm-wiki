// Package parse turns the raw bytes of one page file into a syntactic
// Document. It validates only byte-level legality and the optional wiki-meta
// comment; it never reads other files and never classifies link targets.
//
// The package imports goldmark, internal/paths, internal/validate, and the
// standard library. It does not import core, resolve, or any Git/SQLite/file
// access package.
package parse
