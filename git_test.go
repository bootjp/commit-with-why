package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func initSnapshotFixture(t *testing.T) (string, func(...string)) {
	t.Helper()
	dir := t.TempDir()
	cfg := filepath.Join(t.TempDir(), "gitconfig")
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)
	t.Setenv("GIT_CONFIG_SYSTEM", cfg)
	t.Setenv("GIT_TEMPLATE_DIR", t.TempDir())
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}
	run("init", "-q")
	prev, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(prev); err != nil {
			t.Error(err)
		}
	})
	return dir, run
}

func snapshotFixtureWrite(t *testing.T, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotStagedAcrossSubdirs(t *testing.T) {
	root, run := initSnapshotFixture(t)
	snapshotFixtureWrite(t, "docs/adr/001.md", "# Why\nAll readers require monotonic revisions.")
	snapshotFixtureWrite(t, "service/source.go", "package service")
	snapshotFixtureWrite(t, "hidden", "NOT_STAGED")
	run("add", "docs/adr/001.md", "service/source.go")
	run("add", "-N", "hidden")
	snapshotFixtureWrite(t, "docs/adr/001.md", "NOT_STAGED_DOC")
	snapshotFixtureWrite(t, "service/source.go", "NOT_STAGED_SRC")
	before, err := os.ReadFile(filepath.Join(root, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(filepath.Join(root, "service")); err != nil {
		t.Fatal(err)
	}
	s, err := snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Files) != 2 || s.Files[0] != "docs/adr/001.md" || s.Files[1] != "service/source.go" {
		t.Fatalf("unexpected files: %v", s.Files)
	}
	if s.Docs["docs/adr/001.md"] != "# Why\nAll readers require monotonic revisions." || strings.Contains(s.Diff, "NOT_STAGED") {
		t.Fatalf("non-staged context exposed: docs %v diff %s", s.Docs, s.Diff)
	}
	if !strings.HasSuffix(s.Head, "\x00(unborn)") {
		t.Fatalf("unexpected unborn identity: %q", s.Head)
	}
	after, err := os.ReadFile(filepath.Join(root, ".git", "index"))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("read changed the index")
	}
	run("checkout", "-b", "another-unborn-branch")
	changed, err := snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if changed.Head == s.Head || changed.Index != s.Index {
		t.Fatalf("branch identity not independently tracked: before = %q, after = %q", s.Head, changed.Head)
	}
}

func TestSnapshotLimitsAndSymlink(t *testing.T) {
	_, run := initSnapshotFixture(t)
	snapshotFixtureWrite(t, "change.go", "package service")
	snapshotFixtureWrite(t, "design-large.md", strings.Repeat("long line\n", maxPatchBytes/4))
	if err := os.Symlink("change.go", "design-link.md"); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	run("add", "change.go", "design-large.md", "design-link.md")
	s, err := snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if !s.ContextLimited || s.Diff != "" || len(s.Docs) != 0 || len(s.Files) != 3 {
		t.Fatalf("size/symlink protection failed: limited=%v diff length=%d docs=%d files=%v", s.ContextLimited, len(s.Diff), len(s.Docs), s.Files)
	}
}

func TestSnapshotDetectsEmptyIntentToAddBecomingStaged(t *testing.T) {
	_, run := initSnapshotFixture(t)
	snapshotFixtureWrite(t, "empty", "")
	run("add", "-N", "empty")
	before, err := snapshot()
	if err != nil {
		t.Fatal(err)
	}
	run("add", "empty")
	after, err := snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(before.Files) != 0 || len(after.Files) != 1 || before.Index == after.Index {
		t.Fatalf("did not detect stage membership change: before = %v, after = %v", before.Files, after.Files)
	}
}
