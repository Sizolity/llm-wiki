// Package wiki is the public entry point of the Wiki core for product layers.
//
// Product code and storage adapters import this package only. The one-way
// implementation dependencies live under internal/:
//
//	wiki -> internal/{core, parse, resolve, assemble}
//	internal/resolve  -> internal/{core, parse, paths}
//	internal/assemble -> internal/{core, resolve}
//	internal/parse    -> internal/{paths, validate, goldmark}
//	internal/core     -> internal/{paths, validate}
//	internal/paths    -> std path + std only
//	internal/validate -> std only
//
// Two infrastructure adapters stay outside the domain pipeline:
//
//	internal/osfs -> internal/paths + std os/filepath/io/fs only
//	internal/git  -> internal/{osfs, paths} + std os/exec only
//
// Every OS file interaction lives in osfs, all workspace path policy lives in
// paths, and all git command invocation lives in git. The package exposes the
// core domain values, the read-only Snapshot port, the raw page model, and the
// Parse -> Resolve -> Assemble pipeline.
package wiki
