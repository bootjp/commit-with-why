package main

import (
	"errors"
	"strings"
	"testing"
)

func TestEnglishMessageTranslation(t *testing.T) {
	for _, provider := range []string{"codex", "claude"} {
		t.Run(provider, func(t *testing.T) {
			repo(t)
			put(t, ".commit-with-why.json", `{"language":"en"}`)
			put(t, "payload.txt", "STAGED_PAYLOAD_NOT_FOR_TRANSLATION")
			gitTest(t, "add", "payload.txt")
			old := analyze
			t.Cleanup(func() { analyze = old })
			calls := 0
			analyze = func(p, prompt string) ([]byte, error) {
				calls++
				if p != provider || !strings.Contains(prompt, `{"source_reason":"初期コミット poc"}`) || strings.Contains(prompt, "STAGED_PAYLOAD") || strings.Contains(prompt, "payload.txt") {
					t.Fatalf("wrong provider or unexpected translation input: %s %q", p, prompt)
				}
				return []byte(`{"reason":"Initial proof-of-concept commit"}`), nil
			}
			out, err := invoke("初期コミット poc\ny\ny\n", "--provider="+provider)
			if err != nil || calls != 1 || !strings.Contains(out, "Proposed commit message:\nInitial proof-of-concept commit") {
				t.Fatalf("translation failed, calls=%d: %v\n%s", calls, err, out)
			}
			if got := gitTest(t, "show", "-s", "--format=%s"); got != "Initial proof-of-concept commit" {
				t.Fatal(got)
			}
		})
	}
}

func TestEnglishWrongScriptAndConsent(t *testing.T) {
	for _, tc := range []struct {
		name, provider, input, response, want string
		calls                                 int
		cancel                                bool
	}{
		{"manual", "manual", "初期コミット\nInitial commit\ny\n", "", "Initial commit", 0, false},
		{"decline", "codex", "初期コミット\nn\nInitial commit\ny\n", "", "Initial commit", 0, false},
		{"cancel", "codex", "初期コミット\nn\n\n", "", "", 0, true},
		{"bad translation", "claude", "初期コミット\ny\nInitial commit\ny\n", `{"reason":"初期コミット"}`, "Initial commit", 1, false},
		{"edit translated", "codex", "初期コミット\ny\ne\nStart a proof of concept\ny\n", `{"reason":"Initial commit"}`, "Start a proof of concept", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo(t)
			put(t, ".commit-with-why.json", `{"language":"en"}`)
			put(t, "f", "x")
			gitTest(t, "add", "f")
			calls := 0
			old := analyze
			t.Cleanup(func() { analyze = old })
			analyze = func(_ string, _ string) ([]byte, error) { calls++; return []byte(tc.response), nil }
			out, err := invoke(tc.input, "--provider="+tc.provider)
			if calls != tc.calls || (tc.cancel && !errors.Is(err, canceled)) || (!tc.cancel && err != nil) {
				t.Fatalf("wrong outcome %v (%d model calls)\n%s", err, calls, out)
			}
			if tc.cancel {
				if got := gitTest(t, "rev-list", "--all"); got != "" {
					t.Fatal(got)
				}
			} else if got := gitTest(t, "show", "-s", "--format=%s"); got != tc.want {
				t.Fatal(got)
			}
		})
	}
}

func TestEnglishRejectsDocumentProposalInJapanese(t *testing.T) {
	repo(t)
	put(t, ".commit-with-why.json", `{"language":"en"}`)
	put(t, "docs/adr/intent.md", "二重配送を避けるため")
	gitTest(t, "add", "docs/adr/intent.md")
	old := analyze
	t.Cleanup(func() { analyze = old })
	analyze = func(_, _ string) ([]byte, error) {
		return []byte(`{"reason":"二重配送を避ける","evidence_path":"docs/adr/intent.md","evidence_quote":"二重配送を避けるため"}`), nil
	}
	out, err := invoke("y\nPrevent duplicate deliveries\ny\n")
	if err != nil || strings.Contains(out, "Suggested reason:") {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := gitTest(t, "show", "-s", "--format=%s"); got != "Prevent duplicate deliveries" {
		t.Fatal(got)
	}
}
