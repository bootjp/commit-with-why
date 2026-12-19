package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestStageTreeParentAndChildren(t *testing.T) {
	root := makeStageTree([]string{"d/a", "d/nested/b", "d/nested/c", "outside"})
	dir := root.children[0]
	nested := dir.children[0]
	if dir.name != "d" || nested.name != "nested" {
		t.Fatal("expected hierarchy")
	}
	dir.toggle()
	if root.marked != 3 || dir.box() != "[x]" || nested.box() != "[x]" {
		t.Fatal("subtree not checked")
	}
	nested.children[0].toggle()
	if root.marked != 2 || dir.box() != "[-]" || nested.box() != "[-]" {
		t.Fatal("partial state not propagated")
	}
	dir.toggle()
	if dir.box() != "[x]" {
		t.Fatal("partial toggle did not select all")
	}
	dir.toggle()
	nested.children[1].toggle()
	if root.marked != 1 || dir.box() != "[-]" {
		t.Fatal("individual selection not propagated")
	}
	var selected []string
	root.selections(&selected)
	if !reflect.DeepEqual(selected, []string{"d/nested/c"}) {
		t.Fatal(selected)
	}
}

func TestStageTreeKeyboard(t *testing.T) {
	files := []string{"d/a", "d/nested/b", "d/nested/c", "outside"}
	size := func() (int, int) { return 20, 80 }
	for _, tc := range []struct {
		name, keys string
		want       []string
	}{
		{"parent", " \r", files[:3]},
		{"child", "\x1b[B\x1b[B \r", []string{"d/nested/b"}},
		{"select parent then deselect child", " jj \r", []string{"d/a", "d/nested/c"}},
		{"collapse keeps selected children", " h\r", files[:3]},
		{"expand without selecting", "hljj \r", []string{"d/nested/b"}},
		{"parent mixed with individual file", " jjjjj \r", files},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var screen bytes.Buffer
			got, e := interactStageTree(bufio.NewReader(strings.NewReader(tc.keys)), &screen, files, size, true)
			if e != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("%v, %v; wanted %v", got, e, tc.want)
			}
			if !strings.Contains(screen.String(), "[ ]") || !strings.Contains(screen.String(), "[x]") {
				t.Fatal("no checkbox redraw")
			}
		})
	}
	for _, key := range []string{"q", "\x03", "\r", ""} {
		if _, e := interactStageTree(bufio.NewReader(strings.NewReader(key)), io.Discard, files, size, false); !errors.Is(e, canceled) {
			t.Fatal(e)
		}
	}
}
