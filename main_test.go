package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitTest(t *testing.T, args ...string) string {
	t.Helper()
	b, e := exec.Command("git", args...).CombinedOutput()
	if e != nil {
		t.Fatalf("git %s: %s %v", args, b, e)
	}
	return strings.TrimSpace(string(b))
}
func put(t *testing.T, name, data string) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(name), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(name, []byte(data), 0644); e != nil {
		t.Fatal(e)
	}
}
func repo(t *testing.T) {
	t.Helper()
	old, e := os.Getwd()
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Chdir(t.TempDir()); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.Chdir(old) })
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	gitTest(t, "init", "-q")
	gitTest(t, "config", "user.email", "fixture@example.invalid")
	gitTest(t, "config", "user.name", "Fixture")
}
func invoke(in string, args ...string) (string, error) {
	var w bytes.Buffer
	e := run(args, strings.NewReader(in), &w, &w)
	return w.String(), e
}
func TestNoStaged(t *testing.T) {
	repo(t)
	_, e := invoke("")
	if e == nil || !strings.Contains(e.Error(), "ステージ可能な変更はありません") {
		t.Fatal(e)
	}
}
func TestManualAndHooks(t *testing.T) {
	repo(t)
	put(t, "main.txt", "staged\n")
	gitTest(t, "add", "main.txt")
	put(t, "main.txt", "unstaged\n")
	put(t, ".git/hooks/commit-msg", "#!/bin/sh\nexit 1\n")
	os.Chmod(".git/hooks/commit-msg", 0755)
	if _, e := invoke("理由\ny\n", "--provider=manual"); e == nil {
		t.Fatal("hook bypassed")
	}
	if gitTest(t, "show", ":main.txt") != "staged" {
		t.Fatal("index changed")
	}
	put(t, ".git/hooks/commit-msg", "#!/bin/sh\nexit 0\n")
	if _, e := invoke("古い案\ne\n再試行時の重複を防ぐ\ny\n", "--provider=manual"); e != nil {
		t.Fatal(e)
	}
	if gitTest(t, "log", "-1", "--format=%s") != "再試行時の重複を防ぐ" || gitTest(t, "show", "HEAD:main.txt") != "staged" {
		t.Fatal("wrong commit")
	}
	b, _ := os.ReadFile("main.txt")
	if string(b) != "unstaged\n" {
		t.Fatal("worktree changed")
	}
}
func TestCancelAndDry(t *testing.T) {
	repo(t)
	put(t, "a", "a")
	gitTest(t, "add", "a")
	for _, s := range []string{"", "\n", "理由\n\n", "理由\ny"} {
		if _, e := invoke(s, "--provider=manual"); !errors.Is(e, canceled) {
			t.Fatal(e)
		}
	}
	if _, e := invoke("理由\n", "--dry-run"); e != nil {
		t.Fatal(e)
	}
	if gitTest(t, "status", "--porcelain") != "A  a" {
		t.Fatal("modified")
	}
}
func TestDocument(t *testing.T) {
	for _, tc := range []struct {
		name, resp, input, want string
		called                  bool
	}{
		{"accept", `{"reason":"二重配送を避ける","evidence_path":"docs/adr/retry.md","evidence_quote":"二重配送を避けるため"}`, "y\n1\n", "二重配送を避ける", true},
		{"correct", `{"reason":"二重配送を避ける","evidence_path":"docs/adr/retry.md","evidence_quote":"二重配送を避けるため"}`, "y\n2\n利用者の二重請求を防ぐ\n", "利用者の二重請求を防ぐ", true},
		{"malformed", "not json", "y\n根拠は手で指定\n", "根拠は手で指定", true},
		{"unsupported", `{"reason":"速くなる","evidence_path":"docs/adr/retry.md","evidence_quote":"存在しない根拠です"}`, "y\n根拠は手で指定\n", "根拠は手で指定", true},
		{"denied", "", "n\n外部に送信しない\n", "外部に送信しない", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo(t)
			put(t, "docs/adr/retry.md", "# 意図\n二重配送を避けるため再試行識別子を使う。\n")
			gitTest(t, "add", ".")
			put(t, "docs/adr/retry.md", "UNSTAGED-SECRET")
			put(t, "untracked.txt", "UNTRACKED-SECRET")
			old := analyze
			t.Cleanup(func() { analyze = old })
			called := false
			analyze = func(prov, p string) ([]byte, error) {
				called = true
				if strings.Contains(p, "SECRET") {
					t.Fatal("unstaged content provided")
				}
				return []byte(tc.resp), nil
			}
			out, e := invoke(tc.input, "--dry-run")
			if e != nil || called != tc.called || !strings.Contains(out, "メッセージ案:\n"+tc.want+"\n") {
				t.Fatalf("%v %s", e, out)
			}
		})
	}
}
func TestIndexDrift(t *testing.T) {
	repo(t)
	put(t, "docs/adr/retry.md", "二重配送を避けるため")
	gitTest(t, "add", ".")
	old := analyze
	t.Cleanup(func() { analyze = old })
	analyze = func(prov, p string) ([]byte, error) {
		put(t, "other", "later")
		gitTest(t, "add", "other")
		return nil, errors.New("provider unavailable")
	}
	_, e := invoke("y\n手入力の理由\ny\n")
	if e == nil || !strings.Contains(e.Error(), "変わりました") {
		t.Fatal(e)
	}
}

func TestDefaultProvider(t *testing.T) {
	repo(t)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	put(t, ".commit-with-why.json", `{"language":"en"}`)
	put(t, "docs/adr/retry.md", "Prevent duplicate charges on retry.\n")
	gitTest(t, "add", "docs/adr/retry.md")

	original := analyze
	t.Cleanup(func() { analyze = original })
	called := ""
	analyze = func(provider, _ string) ([]byte, error) {
		called = provider
		return []byte(`{}`), nil
	}
	check := func(input, want string, args ...string) {
		t.Helper()
		called = ""
		out, err := invoke(input, append([]string{"--dry-run"}, args...)...)
		if err != nil || called != want || !strings.Contains(out, "Proposed commit message:") {
			t.Fatalf("provider = %q, want %q: %v\n%s", called, want, err, out)
		}
	}
	check("y\nPrevent duplicate charges\n", "codex")
	gitTest(t, "config", "--global", "commit-with-why.provider", "claude")
	check("y\nPrevent duplicate charges\n", "claude")
	gitTest(t, "config", "--local", "commit-with-why.provider", "manual")
	check("Prevent duplicate charges\n", "")
	check("y\nPrevent duplicate charges\n", "codex", "--provider=codex")

	gitTest(t, "config", "--local", "commit-with-why.provider", "invalid")
	called = ""
	if _, err := invoke("y\nPrevent duplicate charges\n", "--dry-run"); err == nil ||
		!strings.Contains(err.Error(), "commit-with-why.provider") || called != "" {
		t.Fatalf("invalid configuration reached provider %q: %v", called, err)
	}
	check("Prevent duplicate charges\n", "", "--provider=manual")
	if _, err := invoke("Prevent duplicate charges\n", "--dry-run", "--provider="); err == nil {
		t.Fatal("accepted an empty explicit provider")
	}
}

func TestEnglishOutputAndStagingSelection(t *testing.T) {
	repo(t)
	put(t, ".commit-with-why.json", "{\"language\":\"en\"}")
	gitTest(t, "add", ".commit-with-why.json")
	gitTest(t, "commit", "-qm", "Configure Commit With Why")
	put(t, "docs/adr/intent.md", "重複実行を防ぐために変更した")
	put(t, "extra/side.go", "package extra")
	put(t, "patch.go", "package fixture")
	old := analyze
	t.Cleanup(func() { analyze = old })
	calls := 0
	analyze = func(p, request string) ([]byte, error) {
		calls++
		if p != "codex" || !strings.Contains(request, "one sentence in English") ||
			!strings.Contains(request, "重複実行を防ぐために変更した") ||
			strings.Contains(request, "extra/side.go") {
			t.Fatal("provider got the wrong locale or staged scope")
		}
		return []byte(`{"reason":"Prevent duplicate execution on retries","evidence_path":"docs/adr/intent.md","evidence_quote":"重複実行を防ぐために変更した"}`), nil
	}
	// Choices: docs/, docs/adr/, extra/, docs/adr/intent.md, extra/side.go, patch.go.
	out, err := invoke("1,6\n", "--provider=codex", "--dry-run")
	if err != nil || !strings.Contains(out, "index unchanged") ||
		gitTest(t, "diff", "--cached", "--name-only") != "" || calls != 0 {
		t.Fatalf("selection preview changed the index or used the provider: %v\n%s", err, out)
	}
	out, err = invoke("1 6\ny\ny\n1\ny\n")
	if err != nil || calls != 1 || !strings.Contains(out, "Commit with this message?") {
		t.Fatalf("interactive commit: %v\n%s", err, out)
	}
	if got := gitTest(t, "log", "-1", "--format=%s"); got != "Prevent duplicate execution on retries" {
		t.Fatalf("commit message: %q", got)
	}
	if got := gitTest(t, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD"); got != "docs/adr/intent.md\npatch.go" {
		t.Fatalf("committed selection: %q", got)
	}
	if got := gitTest(t, "status", "--porcelain", "-uall"); got != "?? extra/side.go" {
		t.Fatalf("remaining status: %q", got)
	}
}
