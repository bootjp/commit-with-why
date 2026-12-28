package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxIndexBytes = 32 << 20
	maxNamesBytes = 1 << 20
	maxPatchBytes = 96 << 10
	maxDocBytes   = 24 << 10
	maxDocsBytes  = 72 << 10
)

var errGitSize = errors.New("Git の出力が上限を超えました")

type snap struct {
	// Head combines the current symbolic ref (or detached state) and object ID.
	Head, Index, Diff string
	Files             []string
	Docs              map[string]string
	ContextLimited    bool
}

type gitCap struct {
	buf      bytes.Buffer
	max      int
	overflow bool
}

func (c *gitCap) Write(b []byte) (int, error) {
	total := len(b)
	n := c.max - c.buf.Len()
	if len(b) > n {
		c.overflow = true
		b = b[:n]
	}
	_, _ = c.buf.Write(b)
	// Drain output without retaining more than the configured limit.
	return total, nil
}

func gitRead(dir string, max int, args ...string) ([]byte, error) {
	out := gitCap{max: max}
	cmd := exec.Command("git", append([]string{"--no-optional-locks", "--no-pager", "--no-replace-objects", "-c", "core.fsmonitor=false"}, args...)...)
	cmd.Dir = dir
	cmd.Stdin = nil
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	if out.overflow {
		return nil, errGitSize
	}
	return out.buf.Bytes(), nil
}

func gitStatus(err error) int {
	var e *exec.ExitError
	if errors.As(err, &e) {
		return e.ExitCode()
	}
	return -1
}

func loadDefaultSignoff(root string) (bool, error) {
	const key = "commit-with-why.signoff"
	out, err := gitRead(root, 16, "config", "--bool", "--get", key)
	if gitStatus(err) == 1 {
		return false, nil // Unset.
	}
	if err != nil {
		return false, fmt.Errorf("read git config %s as a boolean: %w", key, err)
	}
	return string(bytes.TrimSpace(out)) == "true", nil
}

// git var includes the commit time and zone after the closing email bracket.
// Use the identity only for the preview. Git writes the actual trailer.
func signoffTrailer(root string) (string, error) {
	out, err := gitRead(root, 16<<10, "var", "GIT_COMMITTER_IDENT")
	if err != nil {
		return "", err
	}
	end := bytes.LastIndexByte(out, '>')
	if end < 0 {
		return "", errors.New("invalid GIT_COMMITTER_IDENT")
	}
	return "Signed-off-by: " + string(out[:end+1]), nil
}

var objectID = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

func gitIdentity(dir string) (head, index string, entries map[string]string, err error) {
	ref, err := gitRead(dir, 16<<10, "symbolic-ref", "--quiet", "HEAD")
	if err != nil && gitStatus(err) != 1 {
		return "", "", nil, err
	}
	if len(ref) == 0 && err == nil {
		return "", "", nil, errors.New("HEAD の参照先が空です")
	}
	refName := strings.TrimSuffix(string(ref), "\n")
	oid, verifyErr := gitRead(dir, 128, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	object := strings.TrimSuffix(string(oid), "\n")
	if verifyErr != nil {
		if gitStatus(verifyErr) != 1 || refName == "" {
			return "", "", nil, verifyErr
		}
		// Exit status 1 indicates the referent does not exist, as expected before
		// the first commit. An existing broken ref is not an unborn branch.
		if _, showErr := gitRead(dir, 256, "show-ref", "--verify", "--quiet", refName); gitStatus(showErr) != 1 {
			return "", "", nil, verifyErr
		}
		object = "(unborn)"
	} else if !objectID.MatchString(object) {
		return "", "", nil, errors.New("HEAD のコミット ID を取得できません")
	}
	raw, err := gitRead(dir, maxIndexBytes, "ls-files", "--stage", "--full-name", "-z")
	if err != nil {
		return "", "", nil, err
	}
	entries = make(map[string]string)
	for _, entry := range strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00") {
		if entry == "" {
			continue
		}
		meta, name, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		if !ok || name == "" || len(fields) != 3 || !objectID.MatchString(fields[1]) {
			return "", "", nil, errors.New("インデックスの形式が不正です")
		}
		if fields[2] != "0" {
			return "", "", nil, errors.New("競合が残っています。解決して git add してから再実行してください")
		}
		if fields[0] == "100644" || fields[0] == "100755" {
			entries[name] = fields[1]
		}
	}
	sum := sha256.Sum256(raw)
	return refName + "\x00" + object, hex.EncodeToString(sum[:]), entries, nil
}

// A design-looking filename alone never supplies evidence. Callers must check
// the actual staged document and present the rationale to the user.
func designDoc(name string) bool {
	parts := strings.Split(strings.ToLower(name), "/")
	base := parts[len(parts)-1]
	ext := path.Ext(base)
	switch ext {
	case ".md", ".mdx", ".rst", ".adoc", ".txt", ".markdown":
	default:
		return false
	}
	base = strings.TrimSuffix(base, ext)
	for _, part := range parts[:len(parts)-1] {
		switch part {
		case "adr", "adrs", "design", "designs", "design-docs", "design_docs", "rfc", "rfcs", "proposals", "spec", "specs":
			return true
		}
	}
	for _, key := range []string{"architecture", "design", "rationale", "adr", "rfc", "proposal", "spec", "設計", "仕様"} {
		if base == key || strings.HasPrefix(base, key+"-") || strings.HasPrefix(base, key+"_") || strings.HasSuffix(base, "-"+key) || strings.HasSuffix(base, "_"+key) || strings.Contains(base, "設計") || strings.Contains(base, "仕様") {
			return true
		}
	}
	return false
}

func repoRoot() (string, error) {
	out, err := gitRead("", 32<<10, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", errors.New("Git の作業ツリー内で実行してください")
	}
	root := strings.TrimSuffix(string(out), "\n")
	if root == "" {
		return "", errors.New("Git の作業ツリーが取得できません")
	}
	fi, err := os.Stat(root)
	if err != nil || !fi.IsDir() {
		return "", errors.New("Git の作業ツリーにアクセスできません")
	}
	return root, nil
}

func snapshot() (snap, error) {
	s := snap{Docs: make(map[string]string)}
	root, err := repoRoot()
	if err != nil {
		return s, err
	}
	head, index, entries, err := gitIdentity(root)
	if err != nil {
		return s, err
	}
	s.Head = head

	// --ita-invisible-in-index removes entries staged with only git add -N.
	// --ignore-submodules=dirty still reports staged gitlink changes, without
	// comparing dirty state in the submodule worktree.
	diffArgs := []string{"-c", "core.quotePath=true", "diff", "--cached", "--no-ext-diff", "--no-textconv", "--no-color", "--no-renames", "--submodule=short", "--ignore-submodules=dirty", "--ita-invisible-in-index"}
	nameArgs := append(diffArgs, "--name-only", "-z", "--")
	names, err := gitRead(root, maxNamesBytes, nameArgs...)
	if err != nil {
		return s, err
	}
	// The index entry for git add -N can be identical to a staged empty file.
	// Include cached names to distinguish the two without hashing stat metadata.
	fingerprint := sha256.New()
	_, _ = fingerprint.Write([]byte(index))
	_, _ = fingerprint.Write(names)
	s.Index = hex.EncodeToString(fingerprint.Sum(nil))
	if len(names) > 0 {
		s.Files = strings.Split(strings.TrimSuffix(string(names), "\x00"), "\x00")
	}
	if len(s.Files) > 0 {
		patch, err := gitRead(root, maxPatchBytes, append(diffArgs, "--no-relative", "--unified=2", "--no-indent-heuristic", "--")...)
		if errors.Is(err, errGitSize) {
			s.ContextLimited = true
		} else if err != nil {
			return s, err
		} else if !utf8.Valid(patch) || bytes.IndexByte(patch, 0) >= 0 {
			s.ContextLimited = true
		} else {
			s.Diff = string(patch)
		}
	}
	remaining := maxDocsBytes
	for _, name := range s.Files {
		oid, ok := entries[name]
		if !ok || !utf8.ValidString(name) || !designDoc(name) {
			continue
		}
		limit := maxDocBytes
		if remaining < limit {
			limit = remaining
		}
		if limit == 0 {
			s.ContextLimited = true
			break
		}
		blob, err := gitRead(root, limit, "cat-file", "blob", oid)
		if errors.Is(err, errGitSize) {
			s.ContextLimited = true
			continue
		}
		if err != nil {
			return s, err
		}
		if !utf8.Valid(blob) || bytes.IndexByte(blob, 0) >= 0 {
			s.ContextLimited = true
			continue
		}
		s.Docs[name] = string(blob)
		remaining -= len(blob)
	}

	afterHead, afterIndex, _, err := gitIdentity(root)
	if err != nil {
		return s, err
	}
	afterNames, err := gitRead(root, maxNamesBytes, nameArgs...)
	if err != nil {
		return s, err
	}
	if afterHead != s.Head || afterIndex != index || !bytes.Equal(afterNames, names) {
		return s, errors.New("読み取り中に HEAD またはステージが変わりました。最初からやり直してください")
	}
	return s, nil
}
