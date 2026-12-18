package os

import (
	"errors"
	"fmt"
	"io/fs"
	stdos "os"
	"path/filepath"
	"strings"
	"time"

	"karo/internal/utils"
)

var (
	// ErrInvalidPath reports an unsafe or non-canonical relative path.
	ErrInvalidPath = errors.New("os: invalid relative path")
	// ErrOutsideRoot reports a path that escapes the root directory.
	ErrOutsideRoot = errors.New("os: path escapes root")
	// ErrNotFound reports a missing file or directory.
	ErrNotFound = errors.New("os: not found")
	// ErrNotRegular reports a directory or other non-regular file.
	ErrNotRegular = errors.New("os: not a regular file")
	// ErrSymlink reports a symlink anywhere on the resolved path.
	ErrSymlink = errors.New("os: symlinks are not followed")
)

// Root is a directory boundary for all file operations. It has no mutable
// state and is safe for concurrent use.
type Root struct {
	root string
}

// Open creates the root directory when missing and resolves it to a real
// absolute path so later containment checks do not depend on symlinked roots.
func Open(dir string) (*Root, error) {
	canonical, err := prepareDir(dir, true)
	if err != nil {
		return nil, err
	}
	return &Root{root: canonical}, nil
}

// CanonicalDir resolves an existing directory to its real absolute path without creating it.
func CanonicalDir(dir string) (string, error) {
	return prepareDir(dir, false)
}

// Environ returns a copy of the process environment.
func Environ() []string { return append([]string(nil), stdos.Environ()...) }

func prepareDir(dir string, create bool) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("%w: root directory is empty", ErrInvalidPath)
	}
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("os: resolve root: %w", err)
	}
	if create {
		if err := stdos.MkdirAll(absolute, 0o755); err != nil {
			return "", fmt.Errorf("os: create root: %w", err)
		}
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", fmt.Errorf("os: resolve root links: %w", err)
	}
	info, err := stdos.Stat(canonical)
	if err != nil {
		return "", fmt.Errorf("os: stat root: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%w: root %s is not a directory", ErrNotRegular, canonical)
	}
	return canonical, nil
}

// Root returns the canonical absolute root directory.
func (r *Root) Root() string { return r.root }

// File is one stable read result. Bytes are exactly what was on disk.
type File struct {
	Path    string
	Bytes   []byte
	Size    int64
	ModTime time.Time
}

// Info is file metadata without content.
type Info struct {
	Path    string
	Size    int64
	ModTime time.Time
	IsDir   bool
}

// Entry is one regular file yielded by Walk.
type Entry struct {
	Path    string
	Size    int64
	ModTime time.Time
}

// Read returns a stable snapshot of a regular file, retrying if the file
// changes while it is being read.
func (r *Root) Read(rel string) (File, error) {
	clean, full, err := r.resolve(rel, false)
	if err != nil {
		return File{}, err
	}
	if err := r.checkExisting(clean); err != nil {
		return File{}, err
	}
	info, err := stdos.Lstat(full)
	if err != nil {
		return File{}, mapErr(clean, err)
	}
	if info.Mode()&stdos.ModeSymlink != 0 {
		return File{}, fmt.Errorf("%w: %s", ErrSymlink, clean)
	}
	if !info.Mode().IsRegular() {
		return File{}, fmt.Errorf("%w: %s", ErrNotRegular, clean)
	}
	const attempts = 3
	for range attempts {
		data, after, err := readStable(full, clean)
		if err != nil {
			return File{}, err
		}
		if after != nil {
			return File{Path: clean, Bytes: data, Size: int64(len(data)), ModTime: after.ModTime()}, nil
		}
	}
	return File{}, fmt.Errorf("os: file kept changing while being read: %s", clean)
}

func readStable(full, rel string) ([]byte, stdos.FileInfo, error) {
	before, err := stdos.Lstat(full)
	if err != nil {
		return nil, nil, mapErr(rel, err)
	}
	data, err := stdos.ReadFile(full)
	if err != nil {
		return nil, nil, mapErr(rel, err)
	}
	after, err := stdos.Lstat(full)
	if err != nil {
		return nil, nil, mapErr(rel, err)
	}
	if before.Size() != after.Size() {
		return data, nil, nil
	}
	if !before.ModTime().Equal(after.ModTime()) {
		return data, nil, nil
	}
	return data, after, nil
}

// Write atomically replaces rel with data using a temporary file in the same
// directory, creating missing parent directories.
func (r *Root) Write(rel string, data []byte) error {
	clean, full, err := r.resolve(rel, false)
	if err != nil {
		return err
	}
	if err := r.prepareParent(clean); err != nil {
		return err
	}
	if info, err := stdos.Lstat(full); err == nil {
		if info.Mode()&stdos.ModeSymlink != 0 {
			return fmt.Errorf("%w: %s", ErrSymlink, clean)
		}
		if info.IsDir() {
			return fmt.Errorf("%w: %s", ErrNotRegular, clean)
		}
	} else if !errors.Is(err, stdos.ErrNotExist) {
		return mapErr(clean, err)
	}

	dir := filepath.Dir(full)
	tmp, err := stdos.CreateTemp(dir, ".kos-*.tmp")
	if err != nil {
		return fmt.Errorf("os: create temporary file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = stdos.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("os: write temporary file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("os: sync temporary file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("os: close temporary file: %w", err)
	}
	if err := stdos.Chmod(tmpName, 0o644); err != nil {
		return fmt.Errorf("os: chmod temporary file: %w", err)
	}
	if err := stdos.Rename(tmpName, full); err != nil {
		return fmt.Errorf("os: replace %s: %w", clean, err)
	}
	cleanup = false
	return nil
}

// Move renames or moves a regular file within the root, creating destination
// parent directories.
func (r *Root) Move(from, to string) error {
	fromClean, fromFull, err := r.resolve(from, false)
	if err != nil {
		return err
	}
	toClean, toFull, err := r.resolve(to, false)
	if err != nil {
		return err
	}
	if err := r.checkExisting(fromClean); err != nil {
		return err
	}
	srcInfo, err := stdos.Lstat(fromFull)
	if err != nil {
		return mapErr(fromClean, err)
	}
	if srcInfo.Mode()&stdos.ModeSymlink != 0 {
		return fmt.Errorf("%w: %s", ErrSymlink, fromClean)
	}
	if !srcInfo.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", ErrNotRegular, fromClean)
	}
	if err := r.prepareParent(toClean); err != nil {
		return err
	}
	if dstInfo, err := stdos.Lstat(toFull); err == nil {
		if dstInfo.Mode()&stdos.ModeSymlink != 0 {
			return fmt.Errorf("%w: %s", ErrSymlink, toClean)
		}
		if dstInfo.IsDir() {
			return fmt.Errorf("%w: %s", ErrNotRegular, toClean)
		}
	} else if !errors.Is(err, stdos.ErrNotExist) {
		return mapErr(toClean, err)
	}
	if err := stdos.Rename(fromFull, toFull); err != nil {
		return fmt.Errorf("os: move %s to %s: %w", fromClean, toClean, err)
	}
	return nil
}

// Remove deletes one regular file. Directories and symlinks are rejected.
func (r *Root) Remove(rel string) error {
	clean, full, err := r.resolve(rel, false)
	if err != nil {
		return err
	}
	if err := r.checkExisting(clean); err != nil {
		return err
	}
	info, err := stdos.Lstat(full)
	if err != nil {
		return mapErr(clean, err)
	}
	if info.Mode()&stdos.ModeSymlink != 0 {
		return fmt.Errorf("%w: %s", ErrSymlink, clean)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", ErrNotRegular, clean)
	}
	if err := stdos.Remove(full); err != nil {
		return mapErr(clean, err)
	}
	return nil
}

// Stat returns metadata for a file or directory without following symlinks.
func (r *Root) Stat(rel string) (Info, error) {
	clean, full, err := r.resolve(rel, false)
	if err != nil {
		return Info{}, err
	}
	if err := r.checkExisting(clean); err != nil {
		return Info{}, err
	}
	info, err := stdos.Lstat(full)
	if err != nil {
		return Info{}, mapErr(clean, err)
	}
	if info.Mode()&stdos.ModeSymlink != 0 {
		return Info{}, fmt.Errorf("%w: %s", ErrSymlink, clean)
	}
	return Info{Path: clean, Size: info.Size(), ModTime: info.ModTime(), IsDir: info.IsDir()}, nil
}

// Exists reports whether rel exists. Symlinks report ErrSymlink.
func (r *Root) Exists(rel string) (bool, error) {
	clean, full, err := r.resolve(rel, false)
	if err != nil {
		return false, err
	}
	if err := r.checkExisting(clean); err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	info, err := stdos.Lstat(full)
	if err != nil {
		if errors.Is(err, stdos.ErrNotExist) {
			return false, nil
		}
		return false, mapErr(clean, err)
	}
	if info.Mode()&stdos.ModeSymlink != 0 {
		return false, fmt.Errorf("%w: %s", ErrSymlink, clean)
	}
	return true, nil
}

// Walk visits every regular file below rel (or the root when rel is empty) in
// lexical order. Symlinks and other special files are skipped.
func (r *Root) Walk(rel string, fn func(Entry) error) error {
	clean, full, err := r.resolve(rel, true)
	if err != nil {
		return err
	}
	if clean != "" {
		if err := r.checkExisting(clean); err != nil {
			return err
		}
	}
	info, err := stdos.Lstat(full)
	if err != nil {
		return mapErr(clean, err)
	}
	if info.Mode()&stdos.ModeSymlink != 0 {
		return fmt.Errorf("%w: %s", ErrSymlink, clean)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: %s", ErrNotRegular, clean)
	}
	return filepath.WalkDir(full, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		relative, err := filepath.Rel(full, current)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		visit := filepath.ToSlash(relative)
		if clean != "" {
			visit = clean + "/" + visit
		}
		return fn(Entry{Path: visit, Size: info.Size(), ModTime: info.ModTime()})
	})
}

func (r *Root) resolve(rel string, allowRoot bool) (string, string, error) {
	clean, err := cleanRel(rel, allowRoot)
	if err != nil {
		return "", "", err
	}
	full := r.root
	if clean != "" {
		full = filepath.Join(r.root, filepath.FromSlash(clean))
	}
	return clean, full, nil
}

// checkExisting verifies that no existing component of clean is a symlink and
// that existing non-leaf components are directories.
func (r *Root) checkExisting(clean string) error {
	current := r.root
	parts := strings.Split(clean, "/")
	for i, part := range parts {
		current = filepath.Join(current, part)
		info, err := stdos.Lstat(current)
		if err != nil {
			if errors.Is(err, stdos.ErrNotExist) {
				return fmt.Errorf("%w: %s", ErrNotFound, clean)
			}
			return mapErr(clean, err)
		}
		if info.Mode()&stdos.ModeSymlink != 0 {
			return fmt.Errorf("%w: %s", ErrSymlink, clean)
		}
		if i < len(parts)-1 && !info.IsDir() {
			return fmt.Errorf("%w: %s", ErrNotRegular, clean)
		}
	}
	return nil
}

// prepareParent verifies existing ancestors of clean and creates missing
// parent directories without following symlinks.
func (r *Root) prepareParent(clean string) error {
	parts := strings.Split(clean, "/")
	current := r.root
	for i := 0; i < len(parts)-1; i++ {
		current = filepath.Join(current, parts[i])
		info, err := stdos.Lstat(current)
		switch {
		case errors.Is(err, stdos.ErrNotExist):
			if err := stdos.Mkdir(current, 0o755); err != nil {
				return fmt.Errorf("os: create parent directory: %w", err)
			}
		case err != nil:
			return mapErr(clean, err)
		case info.Mode()&stdos.ModeSymlink != 0:
			return fmt.Errorf("%w: %s", ErrSymlink, clean)
		case !info.IsDir():
			return fmt.Errorf("%w: %s", ErrNotRegular, clean)
		}
	}
	return nil
}

func cleanRel(rel string, allowRoot bool) (string, error) {
	clean, err := utils.CleanPath(rel, allowRoot)
	if err != nil {
		if errors.Is(err, utils.ErrPathEscape) {
			return "", fmt.Errorf("%w: %q", ErrOutsideRoot, rel)
		}
		return "", fmt.Errorf("%w: %v", ErrInvalidPath, err)
	}
	return clean, nil
}

func mapErr(rel string, err error) error {
	switch {
	case errors.Is(err, stdos.ErrNotExist):
		return fmt.Errorf("%w: %s", ErrNotFound, rel)
	case errors.Is(err, stdos.ErrPermission):
		return fmt.Errorf("os: permission denied: %s: %w", rel, err)
	default:
		return fmt.Errorf("os: %s: %w", rel, err)
	}
}
