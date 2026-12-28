package main

import (
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignoffPreview(t *testing.T) {
	repo(t)
	t.Setenv("GIT_AUTHOR_NAME", "Original Author")
	t.Setenv("GIT_COMMITTER_NAME", "Reviewing Committer")
	t.Setenv("GIT_COMMITTER_EMAIL", "reviewer@example.invalid")
	put(t, ".commit-with-why.json", `{"language":"en"}`)
	put(t, "file", "change\n")
	gitTest(t, "add", "file")
	gitTest(t, "config", "commit-with-why.signoff", "on")
	const reason = "store: keep expired keys out of snapshots"
	const trailer = "Signed-off-by: Reviewing Committer <reviewer@example.invalid>"
	out, err := invoke(reason+"\n", "--provider=manual", "--dry-run")
	if err != nil || !strings.Contains(out, reason+"\n\n"+trailer+"\n") || strings.Count(out, "Signed-off-by:") != 1 {
		t.Fatalf("preview: %v\n%s", err, out)
	}
	if _, err := invoke(reason+"\n\n", "--provider=manual"); !errors.Is(err, canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if gitTest(t, "diff", "--cached", "--name-only") != "file" || gitTest(t, "rev-list", "--all", "--count") != "0" {
		t.Fatal("preview or cancellation committed the change or altered the index")
	}
}

func TestInvalidSignoffConfig(t *testing.T) {
	repo(t)
	put(t, "file", "change\n")
	gitTest(t, "add", "file")
	gitTest(t, "config", "commit-with-why.signoff", "typo")
	const input = "Prevent duplicate charges\ny\n"
	if _, err := invoke(input, "--provider=manual"); err == nil || !strings.Contains(err.Error(), "commit-with-why.signoff") {
		t.Fatalf("invalid sign-off config: %v", err)
	}
	if _, err := invoke(input, "--provider=manual", "-s", "--no-signoff"); err == nil {
		t.Fatal("accepted conflicting flags")
	}
	if gitTest(t, "status", "--porcelain") != "A  file" {
		t.Fatal("modified the index")
	}
	if _, err := invoke(input, "--provider=manual", "--signoff"); err != nil {
		t.Fatalf("explicit flag must override invalid config: %v", err)
	}
}

func TestSignoffIdentityChange(t *testing.T) {
	repo(t)
	t.Setenv("GIT_COMMITTER_EMAIL", "first@example.invalid")
	put(t, "file", "change\n")
	gitTest(t, "add", "file")
	changed := false
	out := stageWriter(func(p []byte) (int, error) {
		if !changed && strings.Contains(string(p), "first@example.invalid") {
			changed = true
			t.Setenv("GIT_COMMITTER_EMAIL", "second@example.invalid")
		}
		return len(p), nil
	})
	err := run([]string{"--provider=manual", "-s"}, strings.NewReader("Keep retries safe\ny\n"), out, io.Discard)
	if !changed || err == nil || gitTest(t, "status", "--porcelain") != "A  file" {
		t.Fatalf("expected cancellation after identity change, changed = %t, err = %v", changed, err)
	}
}

func TestSignoffFlags(t *testing.T) {
	for _, option := range []string{"--signoff", "-s"} {
		t.Run(option, func(t *testing.T) {
			repo(t)
			put(t, "fix.txt", "staged\n")
			gitTest(t, "add", "fix.txt")
			const reason = "Prevent duplicate charges on retry"
			const want = reason + "\n\nSigned-off-by: Fixture <fixture@example.invalid>"
			out, err := invoke(reason+"\ny\n", "--provider=manual", option)
			if err != nil {
				t.Fatalf("commit: %v\n%s", err, out)
			}
			if got := gitTest(t, "log", "-1", "--format=%B"); got != want {
				t.Fatalf("message = %q, want %q", got, want)
			}
			if !strings.Contains(out, want+"\n") {
				t.Fatalf("missing sign-off in preview: %s", out)
			}
		})
	}
}

func TestSignoffConfig(t *testing.T) {
	repo(t)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	const key = "commit-with-why.signoff"
	const reason = "Keep retries safe"
	check := func(wantSigned bool, flags ...string) {
		t.Helper()
		put(t, "file", gitTest(t, "rev-list", "--all", "--count")+"\n")
		gitTest(t, "add", "file")
		out, err := invoke(reason+"\ny\n", append([]string{"--provider=manual"}, flags...)...)
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		want := reason
		if wantSigned {
			want += "\n\nSigned-off-by: Fixture <fixture@example.invalid>"
		}
		if got := gitTest(t, "log", "-1", "--format=%B"); got != want {
			t.Fatalf("message = %q, want %q", got, want)
		}
		if strings.Contains(out, "Signed-off-by:") != wantSigned {
			t.Fatalf("wrong sign-off preview: %s", out)
		}
	}
	check(false)
	gitTest(t, "config", "--global", key, "yes")
	check(true)
	check(false, "--signoff=false")
	check(false, "--no-signoff")
	gitTest(t, "config", "--local", key, "off")
	check(false)
	check(true, "-s")
	gitTest(t, "config", "--local", key, "true")
	check(true)
}
