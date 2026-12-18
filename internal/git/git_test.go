package git

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	kos "karo/internal/os"
)

var testAuthor = Signature{Name: "Wiki Test", Email: "wiki@example.test"}

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git executable unavailable: %v", err)
	}
}

func newTestRepo(t *testing.T) (*Repo, *kos.Root) {
	t.Helper()
	requireGit(t)
	dir := t.TempDir()
	repo, err := Init(context.Background(), dir)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if _, err := runGit(context.Background(), repo.Dir(), nil, "config", "commit.gpgsign", "false"); err != nil {
		t.Fatalf("disable gpg signing: %v", err)
	}
	root, err := kos.Open(dir)
	if err != nil {
		t.Fatalf("os.Open: %v", err)
	}
	return repo, root
}

func writeWorktree(t *testing.T, root *kos.Root, rel, content string) {
	t.Helper()
	if err := root.Write(rel, []byte(content)); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func TestCommitHistoryAndTreeFlow(t *testing.T) {
	ctx := context.Background()
	repo, root := newTestRepo(t)

	if _, err := repo.Head(ctx); !errors.Is(err, ErrNoCommits) {
		t.Fatalf("Head on empty repo err = %v, want ErrNoCommits", err)
	}
	commits, err := repo.Commits(ctx, 0)
	if err != nil || len(commits) != 0 {
		t.Fatalf("Commits on empty = %v, %v", commits, err)
	}

	writeWorktree(t, root, "wiki/a.md", "# A\n")
	first, err := repo.Commit(ctx, CommitRequest{Message: "add a", Author: testAuthor, Paths: []string{"wiki/a.md"}})
	if err != nil {
		t.Fatalf("first commit: %v", err)
	}
	if first == "" {
		t.Fatal("first commit id is empty")
	}
	if _, err := repo.Commit(ctx, CommitRequest{Message: "noop", Author: testAuthor, Paths: []string{"wiki/a.md"}}); !errors.Is(err, ErrNoChanges) {
		t.Fatalf("noop commit err = %v, want ErrNoChanges", err)
	}

	writeWorktree(t, root, "wiki/a.md", "# A2\n")
	writeWorktree(t, root, "wiki/c.md", "# C\n")
	second, err := repo.Commit(ctx, CommitRequest{Message: "edit a and add c", Author: testAuthor, Paths: []string{"wiki/a.md", "wiki/c.md"}})
	if err != nil {
		t.Fatalf("second commit: %v", err)
	}
	if second == first {
		t.Fatal("second commit id did not change")
	}
	if got, err := repo.ReadFile(ctx, "", "wiki/a.md"); err != nil || string(got) != "# A2\n" {
		t.Fatalf("ReadFile HEAD a = %q, %v", got, err)
	}
	if got, err := repo.ReadFile(ctx, string(first), "wiki/a.md"); err != nil || string(got) != "# A\n" {
		t.Fatalf("ReadFile first a = %q, %v", got, err)
	}

	treeBefore, err := repo.Tree(ctx, "")
	if err != nil {
		t.Fatalf("Tree before rename: %v", err)
	}
	objA := objectFor(t, treeBefore, "wiki/a.md")

	if err := root.Move("wiki/a.md", "wiki/b.md"); err != nil {
		t.Fatalf("rename worktree: %v", err)
	}
	third, err := repo.Commit(ctx, CommitRequest{Message: "rename a to b", Author: testAuthor, Paths: []string{"wiki/a.md", "wiki/b.md"}})
	if err != nil {
		t.Fatalf("rename commit: %v", err)
	}
	treeAfter, err := repo.Tree(ctx, "")
	if err != nil {
		t.Fatalf("Tree after rename: %v", err)
	}
	if hasPath(treeAfter, "wiki/a.md") || !hasPath(treeAfter, "wiki/b.md") {
		t.Fatalf("tree after rename = %+v", treeAfter)
	}
	if got := objectFor(t, treeAfter, "wiki/b.md"); got != objA {
		t.Fatalf("rename changed blob: a=%s b=%s", objA, got)
	}

	if err := root.Remove("wiki/c.md"); err != nil {
		t.Fatalf("remove worktree: %v", err)
	}
	if _, err := repo.Commit(ctx, CommitRequest{Message: "remove c", Author: testAuthor, Paths: []string{"wiki/c.md"}}); err != nil {
		t.Fatalf("delete commit: %v", err)
	}
	if _, err := repo.ReadFile(ctx, string(third), "wiki/c.md"); err != nil {
		t.Fatalf("c.md should exist at third commit: %v", err)
	}
	if _, err := repo.ReadFile(ctx, "", "wiki/c.md"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ReadFile missing path err = %v, want ErrNotFound", err)
	}

	all, err := repo.Commits(ctx, 0)
	if err != nil {
		t.Fatalf("Commits: %v", err)
	}
	if len(all) != 4 {
		t.Fatalf("commits = %d, want 4", len(all))
	}
	if all[0].Message != "remove c" || all[0].Author != testAuthor || all[0].Time.IsZero() {
		t.Fatalf("HEAD commit = %+v", all[0])
	}
	if len(all[0].Parents) != 1 || all[0].Parents[0] == "" {
		t.Fatalf("HEAD parents = %+v", all[0].Parents)
	}
	limited, err := repo.Commits(ctx, 2)
	if err != nil || len(limited) != 2 {
		t.Fatalf("Commits(2) = %d, %v", len(limited), err)
	}
}

func TestCommitOnlyRequestedPaths(t *testing.T) {
	ctx := context.Background()
	repo, root := newTestRepo(t)
	writeWorktree(t, root, "x.md", "x1")
	writeWorktree(t, root, "y.md", "y1")
	if _, err := repo.Commit(ctx, CommitRequest{Message: "init", Author: testAuthor, Paths: []string{"x.md", "y.md"}}); err != nil {
		t.Fatalf("init commit: %v", err)
	}
	writeWorktree(t, root, "x.md", "x2")
	writeWorktree(t, root, "y.md", "y2")
	if _, err := runGit(ctx, repo.Dir(), nil, "add", "--", "y.md"); err != nil {
		t.Fatalf("pre-stage y: %v", err)
	}
	if _, err := repo.Commit(ctx, CommitRequest{Message: "only x", Author: testAuthor, Paths: []string{"x.md"}}); err != nil {
		t.Fatalf("commit x: %v", err)
	}
	gotX, _ := repo.ReadFile(ctx, "", "x.md")
	gotY, _ := repo.ReadFile(ctx, "", "y.md")
	if string(gotX) != "x2" || string(gotY) != "y1" {
		t.Fatalf("HEAD contains x=%q y=%q, want x2/y1", gotX, gotY)
	}
}

func TestInvalidInputs(t *testing.T) {
	ctx := context.Background()
	requireGit(t)
	if _, err := Init(ctx, "  "); !errors.Is(err, ErrInvalid) {
		t.Fatalf("Init empty err = %v", err)
	}
	if _, err := Open(ctx, t.TempDir()); !errors.Is(err, ErrNotRepository) {
		t.Fatalf("Open non-repo err = %v, want ErrNotRepository", err)
	}

	repo, root := newTestRepo(t)
	writeWorktree(t, root, "a.md", "a")
	if _, err := repo.Commit(ctx, CommitRequest{Message: " ", Author: testAuthor, Paths: []string{"a.md"}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty message err = %v", err)
	}
	if _, err := repo.Commit(ctx, CommitRequest{Message: "m", Author: testAuthor}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty paths err = %v", err)
	}
	for _, bad := range []string{"../a.md", "/a.md", "a\\b.md", "a/../b.md", "a:b.md", "-a.md\x00"} {
		if _, err := repo.Commit(ctx, CommitRequest{Message: "m", Author: testAuthor, Paths: []string{bad}}); !errors.Is(err, ErrInvalid) {
			t.Errorf("bad path %q err = %v, want ErrInvalid", bad, err)
		}
	}
	if _, err := repo.Commit(ctx, CommitRequest{Message: "m", Author: Signature{Name: "only"}, Paths: []string{"a.md"}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("half author name err = %v", err)
	}
	if _, err := repo.Commit(ctx, CommitRequest{Message: "m", Author: Signature{Email: "only@example.test"}, Paths: []string{"a.md"}}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("half author email err = %v", err)
	}
	if _, err := repo.Tree(ctx, "-bad"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad rev err = %v", err)
	}
	for _, badRev := range []string{"bad\x01rev", "bad\x1frev", "bad\x7frev"} {
		if _, err := repo.Tree(ctx, badRev); !errors.Is(err, ErrInvalid) {
			t.Errorf("control rev %q err = %v, want ErrInvalid", badRev, err)
		}
	}
	if _, err := repo.Commit(ctx, CommitRequest{Message: "first", Author: testAuthor, Paths: []string{"a.md"}}); err != nil {
		t.Fatalf("first commit: %v", err)
	}
	if _, err := repo.ReadFile(ctx, "", "missing.md"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing file err = %v, want ErrNotFound", err)
	}
}

func TestCommandErrorAndRunFailure(t *testing.T) {
	requireGit(t)
	_, err := runGit(context.Background(), ".", nil, "definitely-not-a-command")
	if !errors.Is(err, ErrGit) {
		t.Fatalf("bad git subcommand err = %v, want ErrGit", err)
	}
	var cmdErr *kos.CommandError
	if !errors.As(err, &cmdErr) || cmdErr.Name != "git" || cmdErr.Stderr == "" {
		t.Fatalf("command error = %#v", err)
	}
	if _, err := runGit(context.Background(), ".", nil, "version"); err != nil {
		t.Fatalf("git version err = %v", err)
	}
}

func TestAuthorEnvAndMissingObjectHelpers(t *testing.T) {
	env, err := authorEnv(Signature{})
	if err != nil || env != nil {
		t.Fatalf("empty author = %v, %v; want nil, nil", env, err)
	}
	if _, err := authorEnv(Signature{Email: "only@example.test"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("email-only author err = %v", err)
	}
	if _, err := authorEnv(Signature{Name: "only"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("name-only author err = %v", err)
	}
	env, err = authorEnv(testAuthor)
	if err != nil || len(env) != 4 {
		t.Fatalf("full author = %v, %v", env, err)
	}
	if missingObject(errors.New("plain")) {
		t.Fatal("plain error must not be a missing object")
	}
	for _, stderr := range []string{"fatal: path 'x' does not exist in 'HEAD'", "fatal: Not a valid object name HEAD:x", "fatal: invalid object name 'x'", "error: exists on disk, but not in 'HEAD'"} {
		if !missingObject(&kos.CommandError{Name: "git", Args: []string{"cat-file"}, Stderr: stderr, Err: errors.New("exit 128")}) {
			t.Errorf("missingObject(%q) = false, want true", stderr)
		}
	}
	if missingObject(&kos.CommandError{Name: "git", Args: []string{"cat-file"}, Stderr: "fatal: bad object", Err: errors.New("exit 128")}) {
		t.Fatal("unrelated git error must not be a missing object")
	}
}

func objectFor(t *testing.T, entries []Entry, path string) string {
	t.Helper()
	for _, entry := range entries {
		if entry.Path == path {
			return entry.Object
		}
	}
	t.Fatalf("tree has no path %q: %+v", path, entries)
	return ""
}

func hasPath(entries []Entry, path string) bool {
	for _, entry := range entries {
		if entry.Path == path {
			return true
		}
	}
	return false
}
