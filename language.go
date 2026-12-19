package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type language string

func (l language) english() bool { return l == "en" }
func (l language) text(japanese, english string) string {
	if l.english() {
		return english
	}
	return japanese
}
func (l language) promptLanguage() string { return l.text("Japanese", "English") }

func parseLanguage(value, source string) (language, error) {
	if value == "en" || value == "ja" {
		return language(value), nil
	}
	return "", fmt.Errorf("%s: language must be en or ja", source)
}

const maxLanguageConfig = 4096

func fileLanguage(path string, project bool) (language, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !project && info.Mode()&os.ModeSymlink != 0 {
		info, err = os.Stat(path)
		if err != nil {
			return "", err
		}
	}
	if !info.Mode().IsRegular() || info.Size() > maxLanguageConfig {
		return "", fmt.Errorf("%s: expected regular config file of at most %d bytes", path, maxLanguageConfig)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !os.SameFile(info, st) {
		return "", fmt.Errorf("%s: config changed while opening", path)
	}
	b, err := io.ReadAll(io.LimitReader(f, maxLanguageConfig+1))
	if err != nil {
		return "", err
	}
	if len(b) > maxLanguageConfig {
		return "", fmt.Errorf("%s: config too large", path)
	}
	d := json.NewDecoder(strings.NewReader(string(b)))
	invalid := fmt.Errorf("%s: expected one JSON object with only a language field", path)
	start, err := d.Token()
	if err != nil || start != json.Delim('{') {
		return "", invalid
	}
	key, err := d.Token()
	if err != nil || key != "language" {
		return "", invalid
	}
	var value string
	if err = d.Decode(&value); err != nil {
		return "", invalid
	}
	end, err := d.Token()
	if err != nil || end != json.Delim('}') {
		return "", invalid
	}
	if _, err = d.Token(); err != io.EOF {
		return "", invalid
	}
	return parseLanguage(value, path)
}

// root is the worktree root, not necessarily the caller's working directory.
func loadLanguage(root string) (language, error) {
	if root != "" {
		for _, key := range []string{"commit-with-why.language", "whycommit.language"} {
			cmd := exec.Command("git", "-C", root, "config", "--local", "--no-includes", "--get", key)
			out, err := cmd.Output()
			if err == nil {
				return parseLanguage(strings.TrimSuffix(string(out), "\n"), "git config --local "+key)
			}
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				return "", fmt.Errorf("read local %s: %w", key, err)
			}
		}
		for _, name := range []string{".commit-with-why.json", ".whycommit.json"} {
			if l, err := fileLanguage(filepath.Join(root, name), true); l != "" || err != nil {
				return l, err
			}
		}
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	for _, name := range []string{"commit-with-why", "whycommit"} {
		if l, err := fileLanguage(filepath.Join(dir, name, "config.json"), false); l != "" || err != nil {
			return l, err
		}
	}
	return "ja", nil
}
