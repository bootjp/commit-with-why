package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWhycommitLanguagePrecedence(t *testing.T) {
	root := t.TempDir()
	home := t.TempDir()
	xdg := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = root
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	git("init", "-q")
	check := func(root string, want language) {
		t.Helper()
		l, err := loadLanguage(root)
		if err != nil || l != want {
			t.Fatalf("got %q %v; want %q", l, err, want)
		}
	}
	put := func(path, data string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check(root, "ja")
	put(filepath.Join(home, ".config", "whycommit", "config.json"), `{"language":"en"}`)
	check(root, "ja")
	t.Setenv("XDG_CONFIG_HOME", "")
	check(root, "en")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	put(filepath.Join(xdg, "whycommit", "config.json"), `{"language":"en"}`)
	check(root, "en")
	put(filepath.Join(root, ".whycommit.json"), `{"language":"ja"}`)
	check(root, "ja")
	check("", "en")
	git("config", "--local", "whycommit.language", "en")
	check(root, "en")
	git("config", "--local", "whycommit.language", "invalid")
	if _, err := loadLanguage(root); err == nil {
		t.Fatal("invalid override ignored")
	}
	// Prefer the renamed config at the same level; all existing local config
	// still outranks any checked-in setting.
	put(filepath.Join(xdg, "commit-with-why", "config.json"), `{"language":"ja"}`)
	check("", "ja")
	put(filepath.Join(root, ".commit-with-why.json"), `{"language":"en"}`)
	git("config", "--local", "commit-with-why.language", "ja")
	check(root, "ja")
	git("config", "--local", "--unset", "commit-with-why.language")
	git("config", "--local", "--unset", "whycommit.language")
	check(root, "en")
}
func TestWhycommitLanguageFileValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	for _, s := range []string{`{}`, `{"Language":"en"}`, `{"language":"en","language":"en"}`, `{"language":1}`, `{"language":"english"}`, `{"language":"en","extra":1}`, `{"language":"en"} {}`, strings.Repeat(" ", 4097)} {
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := fileLanguage(path, true); err == nil {
			t.Fatalf("accepted invalid config")
		}
	}
	if err := os.WriteFile(path, []byte(`{"language":"ja"}`), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, ".whycommit.json")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := fileLanguage(link, true); err == nil {
		t.Fatal("accepted project symlink")
	}
}
