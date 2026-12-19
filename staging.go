package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

var errStagePreview = errors.New("stage preview complete")

// Names are relative to the repository root and never parsed through a shell.
func stageStatus(root string) (string, []string, error) {
	b, e := gitRead(root, maxNamesBytes, "status", "--porcelain=v1", "--no-renames", "--ignore-submodules=all", "-uall", "-z")
	if e != nil {
		return "", nil, e
	}
	var files []string
	for _, r := range strings.Split(string(b), "\x00") {
		if r == "" {
			continue
		}
		if len(r) < 4 || r[2] != ' ' {
			return "", nil, fmt.Errorf("invalid git status")
		}
		n := r[3:]
		if strings.HasSuffix(n, "/") {
			continue
		} // embedded repositories
		files = append(files, n)
	}
	sort.Strings(files)
	return string(b), files, nil
}

func selectStage(in *bufio.Reader, out io.Writer, dry, english bool) error {
	return selectStageWithPicker(in, out, dry, english, nil)
}

func selectStageWithPicker(in *bufio.Reader, out io.Writer, dry, english bool, pick stagePicker) error {
	tr := stageTranslate(english)
	root, e := repoRoot()
	if e != nil {
		return e
	}
	before, e := snapshot()
	if e != nil {
		return e
	}
	if len(before.Files) > 0 {
		return fmt.Errorf("%s", tr("ステージが変更されました", "Index changed"))
	}
	status, files, e := stageStatus(root)
	if e != nil {
		return e
	}
	if len(files) == 0 {
		return fmt.Errorf("%s", tr("ステージ可能な変更はありません", "No changes available to stage"))
	}
	var selected []string
	if pick == nil {
		selected, e = numberedStage(in, out, files, tr)
	} else {
		selected, e = pick(files)
	}
	if e != nil {
		return e
	}
	for _, n := range selected {
		fmt.Fprintf(out, "  + %q\n", n)
	}
	if len(selected) == 0 {
		return canceled
	}
	if dry {
		fmt.Fprintln(out, tr("ドライラン：選択内容のみ表示しました。ステージは変更していません。", "Dry run: selection preview only; index unchanged."))
		return errStagePreview
	}
	s, e := line(in, out, tr("上記のファイルをステージしますか？ [y/N]: ", "Stage the files above? [y/N]: "))
	if e != nil {
		return e
	}
	if !strings.EqualFold(s, "y") && !strings.EqualFold(s, "yes") {
		return canceled
	}
	// Serialize against normal Git writers; prepare on a private index and publish
	// only after proving the resulting cached delta contains no unselected paths.
	p, e := gitRead(root, 32<<10, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if e != nil {
		return e
	}
	index := strings.TrimSuffix(string(p), "\n")
	lock, e := os.OpenFile(index+".lock", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0666)
	if e != nil {
		return e
	}
	published := false
	defer func() {
		if !published {
			os.Remove(index + ".lock")
		}
	}()
	defer lock.Close()
	after, e := snapshot()
	if e != nil {
		return e
	}
	current, _, e := stageStatus(root)
	if e != nil {
		return e
	}
	if current != status || after.Head != before.Head || after.Index != before.Index {
		return fmt.Errorf("%s", tr("選択中に変更がありました。再実行してください", "Changes detected during selection; run again"))
	}
	f, e := os.CreateTemp(filepath.Dir(index), "commit-with-why-index-*")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	defer os.Remove(tmp + ".lock")
	orig, e := os.Open(index)
	if e == nil {
		info, statErr := orig.Stat()
		if statErr == nil {
			statErr = lock.Chmod(info.Mode().Perm())
		}
		if statErr != nil {
			orig.Close()
			f.Close()
			return statErr
		}
		_, e = io.Copy(f, orig)
		orig.Close()
	} else if os.IsNotExist(e) {
		e = os.Remove(tmp)
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	run := func(input string, args ...string) ([]byte, error) {
		cmd := exec.Command("git", append([]string{"--no-optional-locks", "--literal-pathspecs", "-c", "core.fsmonitor=false", "-c", "core.splitIndex=false", "-c", "core.hooksPath=/dev/null"}, args...)...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+tmp)
		cmd.Stdin = strings.NewReader(input)
		buf := gitCap{max: maxNamesBytes}
		cmd.Stdout = &buf
		if e := cmd.Run(); e != nil {
			return nil, e
		}
		if buf.overflow {
			return nil, errGitSize
		}
		return buf.buf.Bytes(), nil
	}
	if _, e = run(strings.Join(selected, "\x00")+"\x00", "add", "-A", "--pathspec-from-file=-", "--pathspec-file-nul"); e != nil {
		return e
	}
	delta, e := run("", "diff", "--cached", "--raw", "--no-renames", "--ignore-submodules=none", "-z", "--")
	if e != nil {
		return e
	}
	records := strings.Split(strings.TrimSuffix(string(delta), "\x00"), "\x00")
	var actual []string
	for i := 0; i < len(records); i += 2 {
		if i+1 >= len(records) {
			return fmt.Errorf("%s", tr("選択した差分がありません", "Selected delta missing"))
		}
		meta := strings.Fields(records[i])
		if len(meta) != 5 || meta[0] == ":160000" || meta[1] == "160000" {
			return fmt.Errorf("%s", tr("サブモジュール等の変更は適用できません", "Cannot stage a submodule or unknown change"))
		}
		actual = append(actual, records[i+1])
	}
	sort.Strings(actual)
	if strings.Join(actual, "\x00") != strings.Join(selected, "\x00") {
		return fmt.Errorf("%s", tr("選択とステージ結果が一致しません。変更を適用していません", "Staged paths differ from selection; index unchanged"))
	}
	staged, e := os.Open(tmp)
	if e != nil {
		return e
	}
	defer staged.Close()
	if _, e = io.Copy(lock, staged); e != nil {
		return e
	}
	if e = lock.Sync(); e != nil {
		return e
	}
	if e = lock.Close(); e != nil {
		return e
	}
	e = os.Rename(index+".lock", index)
	published = e == nil
	return e
}

func numberedStage(in *bufio.Reader, out io.Writer, files []string, tr func(string, string) string) ([]string, error) {
	dirs := map[string]bool{}
	for _, n := range files {
		for d := path.Dir(n); d != "."; d = path.Dir(d) {
			dirs[d+"/"] = true
		}
	}
	var choices []string
	for d := range dirs {
		choices = append(choices, d)
	}
	sort.Strings(choices)
	choices = append(choices, files...)
	fmt.Fprintln(out, tr("ステージ候補（末尾 / はディレクトリ）", "Stage candidates (trailing / means directory)"))
	for i, n := range choices {
		fmt.Fprintf(out, "%d: %q\n", i+1, n)
	}
	s, e := line(in, out, tr("番号を空白またはカンマ区切りで選択（空欄で取消）: ", "Select numbers separated by spaces or commas (blank cancels): "))
	if e != nil {
		return nil, e
	}
	if s == "" || strings.EqualFold(s, "q") || strings.EqualFold(s, "cancel") {
		return nil, canceled
	}
	chosen := map[string]bool{}
	for _, word := range strings.Fields(strings.ReplaceAll(s, ",", " ")) {
		i, e := strconv.Atoi(word)
		if e != nil || i < 1 || i > len(choices) {
			return nil, fmt.Errorf("%s", tr("無効な番号です", "Invalid selection"))
		}
		chosen[choices[i-1]] = true
	}
	var selected []string
	for _, n := range files {
		yes := chosen[n]
		for d := path.Dir(n); !yes && d != "."; d = path.Dir(d) {
			yes = chosen[d+"/"]
		}
		if yes {
			selected = append(selected, n)
		}
	}
	return selected, nil
}
