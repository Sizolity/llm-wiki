// Package osfs isolates every operating-system file interaction behind a
// root-confined, slash-separated path contract.
//
// The package is the only production package allowed to import os, io/fs and
// path/filepath. It knows nothing about Markdown, pages, Git, or SQLite;
// callers pass raw bytes and workspace-relative POSIX paths. Path policy lives
// in internal/paths. Symlinks are never followed and writes replace files
// atomically.
package osfs
