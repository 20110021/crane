package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/livemd"
)

// change has fn change the document of d's window, as its editor would.
func edit(d *mygo.Document[*page], fn func(doc *livemd.Document)) {
	onMain(func() {
		fn(sheets[d.Window()].doc)
		d.Changed()
	})
}

// again opens the file at path again.
func again(t *testing.T, path string) *mygo.Document[*page] {
	t.Helper()
	d, err := files.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { destroy(d) })
	return d
}

// steps returns whether there is a step to undo and one to redo in d.
func steps(d *mygo.Document[*page]) (undo, redo bool) {
	onMain(func() { undo, redo = sheets[d.Window()].doc.CanUndo(), sheets[d.Window()].doc.CanRedo() })
	return undo, redo
}

func TestUndoGoesOnInTheNextWindow(t *testing.T) {
	fresh(t)
	const src = "夜里起了雾。\r\n灯一盏接一盏暗下去。\r\n"
	d, path := open(t, src)
	edit(d, func(doc *livemd.Document) {
		doc.Replace(0, 7, "")
		doc.Replace(0, 0, "天亮了，")
		doc.Undo()
	})
	closing(t, d)
	if got := read(t, path); got != "灯一盏接一盏暗下去。\r\n" {
		t.Fatalf("the file has %q", got)
	}
	d = again(t, path)
	if u, r := steps(d); !u || !r || d.IsEdited() {
		t.Fatalf("it opens with steps to undo %v and redo %v, edited %v", u, r, d.IsEdited())
	}
	edit(d, (*livemd.Document).Undo)
	if !d.IsEdited() {
		t.Error("undoing does not edit it")
	}
	closing(t, d)
	if got := read(t, path); got != src {
		t.Errorf("undone the file has %q", got)
	}
	d = again(t, path)
	if u, r := steps(d); u || !r {
		t.Errorf("then there are steps to undo %v and redo %v", u, r)
	}
	edit(d, func(doc *livemd.Document) { doc.Redo(); doc.Redo() })
	closing(t, d)
	if got := read(t, path); got != "天亮了，灯一盏接一盏暗下去。\r\n" {
		t.Errorf("redone the file has %q", got)
	}
	// Another app changes it.
	write(t, path, "别的字")
	d = again(t, path)
	if u, r := steps(d); u || r {
		t.Error("the history of another text is taken")
	}
	closing(t, d)
	onMain(func() {
		if left, _ := os.ReadDir(prefs().historyDir()); len(left) != 0 {
			t.Errorf("%d histories are kept, with nothing to undo", len(left))
		}
	})
}

// A page has the history of the file it is saved as, and one that is damaged
// does not keep a file from opening.
func TestHistoryFiles(t *testing.T) {
	fresh(t)
	d, path := open(t, "一二三")
	edit(d, func(doc *livemd.Document) { doc.Replace(1, 2, "") })
	next := filepath.Join(t.TempDir(), "夜航.txt")
	if err := d.SaveAs(next); err != nil {
		t.Fatal(err)
	}
	closing(t, d)
	var name string
	onMain(func() {
		name = prefs().historyFile(next)
		if prefs().history(path) != nil || prefs().history("") != nil {
			t.Error("there is a history of another file")
		}
	})
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	// Windows keeps it to the user by its folder.
	if info.Mode().Perm() != 0o600 && runtime.GOOS != "windows" || strings.Contains(name, "夜航") {
		t.Errorf("%s is kept as %v", name, info.Mode())
	}
	b := read(t, name)
	for _, damaged := range []string{"", b[:len(b)/2], strings.Repeat("x", 100)} {
		write(t, name, damaged)
		d = again(t, next)
		if u, _ := steps(d); u || d.IsEdited() {
			t.Error("a damaged history is taken")
		}
		onMain(func() {
			if got := sheets[d.Window()].doc.Text(); got != "一三" {
				t.Errorf("it opens as %q", got)
			}
		})
		closing(t, d)
	}
}

func TestPruneHistories(t *testing.T) {
	dir := t.TempDir()
	s := readSettings(filepath.Join(dir, "settings.json"))
	s.pruneHistories() // without any
	keep := func(path string, size int, age time.Duration) {
		t.Helper()
		s.setHistory(path, make([]byte, size))
		at := time.Now().Add(-age)
		if err := os.Chtimes(s.historyFile(path), at, at); err != nil {
			t.Fatal(err)
		}
	}
	const day = 24 * time.Hour
	keep("/old", 10, 31*day)
	if s.history("/old") != nil {
		t.Error("one too old is still taken")
	}
	keep("/month", 10, 29*day)
	write(t, filepath.Join(s.historyDir(), "x.undo.tmp"), "half")
	for i := range 12 {
		keep("/big"+string(rune('a'+i)), maxHistory, time.Duration(i+1)*time.Hour)
	}
	s.setHistory("/new", make([]byte, 10))
	left, err := os.ReadDir(s.historyDir())
	if err != nil {
		t.Fatal(err)
	}
	all := int64(0)
	for _, e := range left {
		info, _ := e.Info()
		all += info.Size()
	}
	if all > maxHistories || len(left) != 10 {
		t.Errorf("%d are left, of %d bytes", len(left), all)
	}
	if s.history("/new") == nil || s.history("/biga") == nil || s.history("/bigl") != nil || s.history("/month") != nil {
		t.Error("the latest are not those that are left")
	}
	if b, err := os.ReadDir(dir); err != nil || len(b) != 1 {
		t.Errorf("there is more than histories: %v", b)
	}
	// Without a place to keep them there are none.
	(&settings{}).setHistory("/a", []byte("x"))
	if (&settings{}).history("/a") != nil {
		t.Error("a history without a place for it")
	}
}
