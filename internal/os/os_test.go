package os

import (
	"errors"
	stdos "os"
	"path/filepath"
	"testing"
)

func TestReadWriteMoveRemoveWalk(t *testing.T) {
	dir := t.TempDir()
	root, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := root.Write("wiki/index.md", []byte("# 索引\n")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := root.Write("wiki/sub/a.md", []byte("A")); err != nil {
		t.Fatalf("Write nested: %v", err)
	}
	if err := root.Write("sources/raw.txt", []byte("raw")); err != nil {
		t.Fatalf("Write source: %v", err)
	}
	file, err := root.Read("wiki/index.md")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if string(file.Bytes) != "# 索引\n" || file.Size != int64(len(file.Bytes)) || file.Path != "wiki/index.md" {
		t.Fatalf("file = %+v", file)
	}
	if err := root.Write("wiki/index.md", []byte("# 新索引\n")); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	file, _ = root.Read("wiki/index.md")
	if string(file.Bytes) != "# 新索引\n" {
		t.Fatalf("after overwrite = %q", file.Bytes)
	}

	exists, err := root.Exists("wiki/index.md")
	if err != nil || !exists {
		t.Fatalf("Exists existing = %v, %v", exists, err)
	}
	exists, err = root.Exists("wiki/none.md")
	if err != nil || exists {
		t.Fatalf("Exists missing = %v, %v", exists, err)
	}
	info, err := root.Stat("wiki/index.md")
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Path != "wiki/index.md" || info.Size != int64(len("# 新索引\n")) || info.IsDir || info.ModTime.IsZero() {
		t.Fatalf("Stat info = %+v", info)
	}
	dirInfo, err := root.Stat("wiki")
	if err != nil || !dirInfo.IsDir || dirInfo.Path != "wiki" {
		t.Fatalf("Stat dir = %+v, %v", dirInfo, err)
	}

	if err := root.Move("wiki/sub/a.md", "wiki/moved/b.md"); err != nil {
		t.Fatalf("Move: %v", err)
	}
	if exists, _ := root.Exists("wiki/sub/a.md"); exists {
		t.Fatal("old path still exists after Move")
	}
	moved, err := root.Read("wiki/moved/b.md")
	if err != nil || string(moved.Bytes) != "A" {
		t.Fatalf("moved file = %+v, %v", moved, err)
	}

	var paths []string
	if err := root.Walk("wiki", func(entry Entry) error {
		paths = append(paths, entry.Path)
		return nil
	}); err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if len(paths) != 2 || paths[0] != "wiki/index.md" || paths[1] != "wiki/moved/b.md" {
		t.Fatalf("walked paths = %v", paths)
	}
	var allPaths []string
	if err := root.Walk("", func(entry Entry) error {
		allPaths = append(allPaths, entry.Path)
		return nil
	}); err != nil {
		t.Fatalf("Walk root: %v", err)
	}
	if len(allPaths) != 3 || allPaths[0] != "sources/raw.txt" || allPaths[1] != "wiki/index.md" || allPaths[2] != "wiki/moved/b.md" {
		t.Fatalf("walked root paths = %v", allPaths)
	}

	if err := root.Remove("wiki/index.md"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := root.Read("wiki/index.md"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Read removed err = %v, want ErrNotFound", err)
	}
}

func TestPathGuards(t *testing.T) {
	dir := t.TempDir()
	root, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	invalid := []string{"", ".", "..", "../outside.txt", "/abs.txt", "a\\b.txt", "a//b.txt", "a/./b.txt", "a/../b.txt", "a:b.txt", "CON.txt", "wiki/trailing.", "wiki/trailing ", "wiki/\x00.txt"}
	for _, rel := range invalid {
		if err := root.Write(rel, []byte("x")); !errors.Is(err, ErrInvalidPath) && !errors.Is(err, ErrOutsideRoot) {
			t.Errorf("Write(%q) err = %v, want path rejection", rel, err)
		}
	}
	if _, err := stdos.Stat(filepath.Join(filepath.Dir(dir), "outside.txt")); err == nil {
		t.Fatal("outside file was created")
	}
	if _, err := root.Read("missing.md"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing Read err = %v", err)
	}
	if _, err := root.Stat("missing.md"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing Stat err = %v", err)
	}
	if err := root.Remove("missing.md"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing Remove err = %v", err)
	}
	if err := root.Write("dir/file.txt", []byte("x")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := root.Write("dir", []byte("x")); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("Write over directory err = %v", err)
	}
	if err := root.Move("dir/file.txt", "dir"); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("Move onto directory err = %v, want ErrNotRegular", err)
	}
	if err := root.Move("dir/file.txt", "regular-parent/sub/out.txt"); err != nil {
		// destination parents missing are created by Move
		t.Fatalf("Move to new nested path: %v", err)
	}
	if err := root.Write("regular", []byte("x")); err != nil {
		t.Fatalf("Write regular: %v", err)
	}
	if err := root.Write("regular/child.txt", []byte("x")); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("Write below regular file err = %v, want ErrNotRegular", err)
	}
	if err := root.Move("regular", "regular/child.txt"); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("Move into own child err = %v, want ErrNotRegular", err)
	}
	if err := root.Walk("regular/child.txt", func(Entry) error { return nil }); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("Walk below file err = %v, want ErrNotRegular", err)
	}
}

func TestSymlinksAreRejected(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	outsideRoot, err := Open(outside)
	if err != nil {
		t.Fatalf("Open outside: %v", err)
	}
	if err := outsideRoot.Write("secret.txt", []byte("secret")); err != nil {
		t.Fatalf("write outside: %v", err)
	}
	root, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := stdos.Symlink(outside, filepath.Join(dir, "linkdir")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := stdos.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(dir, "link.txt")); err != nil {
		t.Skipf("file symlink unavailable: %v", err)
	}
	if _, err := root.Read("link.txt"); !errors.Is(err, ErrSymlink) {
		t.Fatalf("Read symlink err = %v, want ErrSymlink", err)
	}
	if _, err := root.Read("linkdir/secret.txt"); !errors.Is(err, ErrSymlink) {
		t.Fatalf("Read via symlink dir err = %v, want ErrSymlink", err)
	}
	if err := root.Write("linkdir/new.txt", []byte("x")); !errors.Is(err, ErrSymlink) {
		t.Fatalf("Write via symlink dir err = %v, want ErrSymlink", err)
	}
	if err := root.Write("link.txt", []byte("x")); !errors.Is(err, ErrSymlink) {
		t.Fatalf("Write over symlink err = %v, want ErrSymlink", err)
	}
	var visited []string
	if err := root.Walk("", func(entry Entry) error {
		visited = append(visited, entry.Path)
		return nil
	}); err != nil {
		t.Fatalf("Walk with symlinks: %v", err)
	}
	if len(visited) != 0 {
		t.Fatalf("Walk followed or listed symlinks: %v", visited)
	}
}
