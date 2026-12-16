// Package git isolates Git repository operations for the Wiki system.
//
// The package is the only production package allowed to import os/exec. It
// drives the local git executable without a shell. Directory creation,
// canonicalization and environment access go through internal/osfs, and path
// validation goes through internal/paths. File-system mutations (creating,
// moving, deleting files in the worktree) belong to osfs; this package records
// worktree state, reads committed trees and blobs, and lists history. No other
// internal package imports git.
package git
