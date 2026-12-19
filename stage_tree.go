package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Directories and files are distinct nodes: a pending deletion "item" can
// coexist with a new file "item/new". Only leaf paths are ever handed to Git.
type stageNode struct {
	name, file         string
	parent             *stageNode
	children           []*stageNode
	dir, open, checked bool
	total, marked      int
}

func makeStageTree(files []string) *stageNode {
	root := &stageNode{dir: true, open: true}
	dirs := map[string]*stageNode{"": root}
	for _, file := range files {
		node, prefix := root, ""
		parts := strings.Split(file, "/")
		for _, part := range parts[:len(parts)-1] {
			prefix += part + "/"
			child := dirs[prefix]
			if child == nil {
				child = &stageNode{name: part, parent: node, dir: true, open: true}
				dirs[prefix] = child
				node.children = append(node.children, child)
			}
			node = child
		}
		node.children = append(node.children, &stageNode{name: parts[len(parts)-1], file: file, parent: node, total: 1})
		for ; node != nil; node = node.parent {
			node.total++
		}
	}
	for _, dir := range dirs {
		sort.Slice(dir.children, func(i, j int) bool {
			a, b := dir.children[i], dir.children[j]
			if a.dir != b.dir {
				return a.dir
			}
			return a.name < b.name
		})
	}
	return root
}

func (n *stageNode) toggle() {
	old := n.marked
	n.set(old != n.total)
	for parent := n.parent; parent != nil; parent = parent.parent {
		parent.marked += n.marked - old
	}
}

func (n *stageNode) set(checked bool) {
	n.checked = checked
	n.marked = 0
	if checked {
		n.marked = n.total
	}
	for _, child := range n.children {
		child.set(checked)
	}
}

func (n *stageNode) box() string {
	switch {
	case n.marked == 0:
		return "[ ]"
	case n.marked == n.total:
		return "[x]"
	default:
		return "[-]"
	}
}

func (n *stageNode) selections(out *[]string) {
	if n.marked == 0 {
		return
	}
	if !n.dir {
		*out = append(*out, n.file)
		return
	}
	for _, child := range n.children {
		child.selections(out)
	}
}

type stageRow struct {
	node  *stageNode
	depth int
}

func stageRows(n *stageNode, depth int, rows *[]stageRow) {
	for _, child := range n.children {
		*rows = append(*rows, stageRow{child, depth})
		if child.open {
			stageRows(child, depth+1, rows)
		}
	}
}

type stagePicker func([]string) ([]string, error)

func stageTerminal(r *bufio.Reader, in io.Reader, out io.Writer, english bool) stagePicker {
	fi, ok := in.(*os.File)
	fo, okOut := out.(*os.File)
	if !ok || !okOut || os.Getenv("TERM") == "" || os.Getenv("TERM") == "dumb" {
		return nil
	}
	stty := func(f *os.File, args ...string) (string, error) {
		cmd := exec.Command("stty", args...)
		cmd.Stdin = f
		b, e := cmd.Output()
		return strings.TrimSpace(string(b)), e
	}
	state, e := stty(fi, "-g")
	if e != nil {
		return nil
	}
	if _, e = stty(fo, "-g"); e != nil {
		return nil
	}
	getSize := func() (int, int) {
		var rows, cols int
		if size, e := stty(fi, "size"); e == nil {
			fmt.Sscan(size, &rows, &cols)
		}
		return rows, cols
	}
	rows, cols := getSize()
	if rows < 8 || cols < 24 {
		return nil
	}
	return func(files []string) (result []string, err error) {
		// Leave output post-processing alone and restore the original input mode
		// before the line-oriented confirmation. Ctrl-C/Ctrl-Z are read as bytes.
		if _, e := stty(fi, "-icanon", "-echo", "-isig", "-ixon", "min", "1", "time", "0"); e != nil {
			return numberedStage(r, out, files, stageTranslate(english))
		}
		defer func() {
			_, e := stty(fi, state)
			fmt.Fprint(out, "\x1b[?25h\x1b[?1049l")
			if e != nil {
				result = nil
				err = fmt.Errorf("restore terminal: %w", e)
			}
		}()
		if _, e := fmt.Fprint(out, "\x1b[?1049h\x1b[?25l"); e != nil {
			return nil, e
		}
		return interactStageTree(r, out, files, getSize, english)
	}
}

func stageTranslate(english bool) func(string, string) string {
	return func(ja, en string) string {
		if english {
			return en
		}
		return ja
	}
}

func interactStageTree(in *bufio.Reader, out io.Writer, files []string, size func() (int, int), english bool) ([]string, error) {
	tr := stageTranslate(english)
	root := makeStageTree(files)
	cursor, top := 0, 0
	for {
		var list []stageRow
		stageRows(root, 0, &list)
		height, width := size()
		if height < 8 || width < 24 {
			return nil, canceled
		}
		limit := height - 5
		if cursor < top {
			top = cursor
		}
		if cursor >= top+limit {
			top = cursor - limit + 1
		}
		if maxTop := max(0, len(list)-limit); top > maxTop {
			top = maxTop
		}
		var b strings.Builder
		b.WriteString("\x1b[H\x1b[2J")
		lines := []string{
			fmt.Sprintf(tr("ステージするファイル (%d/%d)", "Stage files (%d/%d)"), root.marked, root.total),
			tr("↑↓ 移動  ←→ 開閉  Space チェック", "↑↓ Move  ←→ Open/close  Space Check"),
			tr("Enter 選択を確認  q 取消", "Enter Review selection  q Cancel"),
		}
		for i := top; i < len(list) && i < top+limit; i++ {
			row := list[i]
			n := row.node
			indicator := "  "
			if n.dir {
				indicator = "+ "
				if n.open {
					indicator = "- "
				}
			}
			name := n.name
			if strings.IndexFunc(name, func(r rune) bool {
				return !unicode.IsPrint(r) || unicode.Is(unicode.Cf, r) || r == unicode.ReplacementChar
			}) >= 0 {
				name = strconv.Quote(name)
			}
			if n.dir {
				name += "/"
			}
			prefix := "  "
			if i == cursor {
				prefix = "> "
			}
			lines = append(lines, prefix+strings.Repeat("  ", min(row.depth, max(0, (width-16)/2)))+n.box()+" "+indicator+name)
		}
		if len(list) > limit {
			lines = append(lines, fmt.Sprintf("%d–%d / %d", top+1, min(top+limit, len(list)), len(list)))
		}
		for _, l := range lines {
			b.WriteString(clipStageLine(l, width-1))
			b.WriteString("\r\n")
		}
		if _, e := io.WriteString(out, b.String()); e != nil {
			return nil, e
		}
		n := list[cursor].node
		switch readStageKey(in) {
		case 'k':
			if cursor > 0 {
				cursor--
			}
		case 'j':
			if cursor < len(list)-1 {
				cursor++
			}
		case 'h':
			if n.dir && n.open {
				n.open = false
			} else if n.parent != root {
				for i := cursor - 1; i >= 0; i-- {
					if list[i].node == n.parent {
						cursor = i
						break
					}
				}
			}
		case 'l':
			if n.dir {
				n.open = true
			}
		case ' ':
			n.toggle()
		case '\n':
			if root.marked > 0 {
				var result []string
				root.selections(&result)
				sort.Strings(result)
				return result, nil
			}
		case 'q':
			return nil, canceled
		}
	}
}

// Conservatively reserve two columns for non-ASCII so a wide filename never
// causes wrapping or lets terminal control bytes through.
func clipStageLine(s string, width int) string {
	var b strings.Builder
	for _, r := range s {
		w := 1
		if r > 127 {
			w = 2
		}
		if width < w {
			break
		}
		b.WriteRune(r)
		width -= w
	}
	return b.String()
}

func readStageKey(in *bufio.Reader) byte {
	k, e := in.ReadByte()
	if e != nil {
		return 'q'
	}
	switch k {
	case 3, 4, 26:
		return 'q'
	case '\r':
		return '\n'
	case 27:
		x, e := in.ReadByte()
		if e != nil {
			return 'q'
		}
		if x != '[' && x != 'O' {
			return 0
		}
		// Consume one CSI/SS3 sequence including modifier parameters.
		for i := 0; i < 24; i++ {
			x, e = in.ReadByte()
			if e != nil {
				return 'q'
			}
			if x < 0x40 || x > 0x7e {
				continue
			}
			switch x {
			case 'A':
				return 'k'
			case 'B':
				return 'j'
			case 'C':
				return 'l'
			case 'D':
				return 'h'
			}
			return 0
		}
		return 0
	default:
		return k
	}
}
