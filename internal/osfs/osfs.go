package osfs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"karo/internal/paths"
)

var (
	// ErrInvalidPath reports an unsafe or non-canonical relative path.
	ErrInvalidPath = errors.New("osfs: invalid relative path")
	// ErrOutsideRoot reports a path that escapes the root directory.
	ErrOutsideRoot = errors.New("osfs: path escapes root")
	// ErrNotFound reports a missing file or directory.
	ErrNotFound = errors.New("osfs: not found")
	// ErrNotRegular reports a directory or other non-regular file.
	ErrNotRegular = errors.New("osfs: not a regular file")
	// ErrSymlink reports a symlink anywhere on the resolved path.
	ErrSymlink = errors.New("osfs: symlinks are not followed")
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

// CanonicalDir resolves an existing directory to its real absolute path. It
// performs no creation and is the OS-boundary helper for adapters that receive
// paths from external tools.
func CanonicalDir(dir string) (string, error) {
	return prepareDir(dir, false)
}

// Environ returns a copy of the process environment for adapters that spawn
// child processes. All environment access stays behind this package.
func Environ() []string { return append([]string(nil), os.Environ()...) }

func prepareDir(dir string, create bool) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("%w: root directory is empty", ErrInvalidPath)
	}
	absolute, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("osfs: resolve root: %w", err)
	}
	if create {
		if err := os.MkdirAll(absolute, 0o755); err != nil {
			return "", fmt.Errorf("osfs: create root: %w", err)
		}
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", fmt.Errorf("osfs: resolve root links: %w", err)
	}
	info, err := os.Stat(canonical)
	if err != nil {
		return "", fmt.Errorf("osfs: stat root: %w", err)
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
	info, err := os.Lstat(full)
	if err != nil {
		return File{}, mapErr(clean, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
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
	return File{}, fmt.Errorf("osfs: file kept changing while being read: %s", clean)
}

func readStable(full, rel string) ([]byte, os.FileInfo, error) {
	before, err := os.Lstat(full)
	if err != nil {
		return nil, nil, mapErr(rel, err)
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return nil, nil, mapErr(rel, err)
	}
	after, err := os.Lstat(full)
	if err != nil {
		return nil, nil, mapErr(rel, err)
	}
	if before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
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
	if info, err := os.Lstat(full); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %s", ErrSymlink, clean)
		}
		if info.IsDir() {
			return fmt.Errorf("%w: %s", ErrNotRegular, clean)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return mapErr(clean, err)
	}

	dir := filepath.Dir(full)
	tmp, err := os.CreateTemp(dir, ".osfs-*.tmp")
	if err != nil {
		return fmt.Errorf("osfs: create temporary file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("osfs: write temporary file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("osfs: sync temporary file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("osfs: close temporary file: %w", err)
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		return fmt.Errorf("osfs: chmod temporary file: %w", err)
	}
	if err := os.Rename(tmpName, full); err != nil {
		return fmt.Errorf("osfs: replace %s: %w", clean, err)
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
	srcInfo, err := os.Lstat(fromFull)
	if err != nil {
		return mapErr(fromClean, err)
	}
	if srcInfo.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: %s", ErrSymlink, fromClean)
	}
	if !srcInfo.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", ErrNotRegular, fromClean)
	}
	if err := r.prepareParent(toClean); err != nil {
		return err
	}
	if dstInfo, err := os.Lstat(toFull); err == nil {
		if dstInfo.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %s", ErrSymlink, toClean)
		}
		if dstInfo.IsDir() {
			return fmt.Errorf("%w: %s", ErrNotRegular, toClean)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return mapErr(toClean, err)
	}
	if err := os.Rename(fromFull, toFull); err != nil {
		return fmt.Errorf("osfs: move %s to %s: %w", fromClean, toClean, err)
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
	info, err := os.Lstat(full)
	if err != nil {
		return mapErr(clean, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: %s", ErrSymlink, clean)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", ErrNotRegular, clean)
	}
	if err := os.Remove(full); err != nil {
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
	info, err := os.Lstat(full)
	if err != nil {
		return Info{}, mapErr(clean, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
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
	info, err := os.Lstat(full)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, mapErr(clean, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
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
	info, err := os.Lstat(full)
	if err != nil {
		return mapErr(clean, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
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
		if entry.Type()&os.ModeSymlink != 0 || !entry.Type().IsRegular() {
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
	if clean == "" {
		return nil
	}
	current := r.root
	parts := strings.Split(clean, "/")
	for i, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("%w: %s", ErrNotFound, clean)
			}
			return mapErr(clean, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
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
		info, err := os.Lstat(current)
		switch {
		case errors.Is(err, os.ErrNotExist):
			if err := os.Mkdir(current, 0o755); err != nil {
				return fmt.Errorf("osfs: create parent directory: %w", err)
			}
		case err != nil:
			return mapErr(clean, err)
		case info.Mode()&os.ModeSymlink != 0:
			return fmt.Errorf("%w: %s", ErrSymlink, clean)
		case !info.IsDir():
			return fmt.Errorf("%w: %s", ErrNotRegular, clean)
		}
	}
	return nil
}

func cleanRel(rel string, allowRoot bool) (string, error) {
	clean, err := paths.Clean(rel, allowRoot)
	if err != nil {
		if errors.Is(err, paths.ErrEscape) {
			return "", fmt.Errorf("%w: %q", ErrOutsideRoot, rel)
		}
		return "", fmt.Errorf("%w: %v", ErrInvalidPath, err)
	}
	return clean, nil
}

func mapErr(rel string, err error) error {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("%w: %s", ErrNotFound, rel)
	case errors.Is(err, os.ErrPermission):
		return fmt.Errorf("osfs: permission denied: %s: %w", rel, err)
	default:
		return fmt.Errorf("osfs: %s: %w", rel, err)
	}
}
