package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestProviderAdapters(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("mock CLIs are POSIX shell scripts")
	}
	for _, p := range []string{"codex", "claude"} {
		t.Run(p, func(t *testing.T) {
			bin := t.TempDir()
			var args string
			if p == "codex" {
				args = `
test "$1" = exec
test -d .git
case "$*" in
  *--ephemeral*--ignore-user-config*--sandbox\ read-only*--disable\ shell_tool*) ;;
  *) exit 2 ;;
esac
`
			} else {
				args = `
test "$1" = -p
test ! -e .git
case "$*" in
  *--restricted*--no-session-persistence*--tools*--strict-mcp-config*) ;;
  *) exit 2 ;;
esac
`
			}
			script := "#!/bin/sh\nset -eu\n" + args + `
test "${GIT_INDEX_FILE-unset}" = unset
test -n "$PWD"
test "$(cat)" = 'staged fixture only'
printf '%s\n' '{"reason":"fixture"}'
`
			if err := os.WriteFile(filepath.Join(bin, p), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("GIT_INDEX_FILE", "/should-not-be-inherited")
			got, err := askAI(p, "staged fixture only")
			if err != nil || string(got) != `{"reason":"fixture"}` {
				t.Fatalf("askAI = %q, %v", got, err)
			}
		})
	}
}

func TestProviderInputLimitAndUnsupported(t *testing.T) {
	if _, err := askAI("unsupported-test-backend", ""); err == nil {
		t.Error("unsupported backend accepted")
	}
	if _, err := askAI("codex", strings.Repeat("x", maxAIPrompt+1)); err == nil {
		t.Error("oversized request accepted")
	}
}

func TestProviderOutputLimit(t *testing.T) {
	canceled := false
	output := &boundedAIOutput{limit: 2, cancel: func() { canceled = true }}
	if _, err := output.Write([]byte("foo")); err == nil || !canceled || !output.exceeded || output.buf.Len() != 0 {
		t.Fatal("oversized response was not rejected")
	}
}
