package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestSelectStageMixedLiteralAndDeletion(t *testing.T) {
	_, git := initSnapshotFixture(t)
	snapshotFixtureWrite(t, "d/deleted", "old")
	snapshotFixtureWrite(t, ".gitignore", "ignored\n")
	git("add", ".")
	git("-c", "user.name=t", "-c", "user.email=t@test", "commit", "-qm", "initial")
	if e := os.Remove("d/deleted"); e != nil {
		t.Fatal(e)
	}
	for _, n := range []string{":(glob)*", "d/weird\n name", "ignored", "other"} {
		snapshotFixtureWrite(t, n, "x")
	}
	var out bytes.Buffer
	e := selectStage(bufio.NewReader(strings.NewReader("1,2\ny\n")), &out, false, true)
	if e != nil {
		t.Fatalf("%v %s", e, &out)
	}
	s, e := snapshot()
	if e != nil || strings.Join(s.Files, "|") != ":(glob)*|d/deleted|d/weird\n name" {
		t.Fatalf("%q %v", s.Files, e)
	}
}
func TestSelectStageDryCancelAndDrift(t *testing.T) {
	_, _ = initSnapshotFixture(t)
	snapshotFixtureWrite(t, "d/a", "x")
	for _, tc := range []struct {
		s    string
		dry  bool
		want error
	}{{"1\n", true, errStagePreview}, {"1\nn\n", false, canceled}, {"\n", false, canceled}} {
		e := selectStage(bufio.NewReader(strings.NewReader(tc.s)), io.Discard, tc.dry, true)
		if !errors.Is(e, tc.want) {
			t.Fatal(e)
		}
	}
	changed := false
	w := stageWriter(func(b []byte) (int, error) {
		if !changed && strings.Contains(string(b), "[y/N]") {
			changed = true
			snapshotFixtureWrite(t, "d/new", "x")
		}
		return len(b), nil
	})
	if e := selectStage(bufio.NewReader(strings.NewReader("1\ny\n")), w, false, true); e == nil || !changed {
		t.Fatal("expected drift rejection", e)
	}
	if _, e := os.Stat(".git/index"); !os.IsNotExist(e) {
		t.Fatal("unexpected index", e)
	}
}

type stageWriter func([]byte) (int, error)

func (w stageWriter) Write(b []byte) (int, error) { return w(b) }

func TestSelectStageRejectsUnselectedDirectoryFileConflict(t *testing.T) {
	_, git := initSnapshotFixture(t)
	snapshotFixtureWrite(t, "item", "old")
	git("add", "item")
	git("-c", "user.name=t", "-c", "user.email=t@test", "commit", "-qm", "initial")
	if e := os.Remove("item"); e != nil {
		t.Fatal(e)
	}
	snapshotFixtureWrite(t, "item/new", "new")
	original, e := os.ReadFile(".git/index")
	if e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	// Choosing the file named item alone would make git add traverse item/.
	e = selectStage(bufio.NewReader(strings.NewReader("2\ny\n")), &out, false, true)
	if e == nil {
		t.Fatalf("accepted unintended paths: %s", out.String())
	}
	after, e := os.ReadFile(".git/index")
	if e != nil || !bytes.Equal(original, after) {
		t.Fatal("index changed", e)
	}
}
