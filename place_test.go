package main

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// noted returns what the settings file has of path.
func noted(path string) (f fileNote) {
	onMain(func() { f = readSettings(prefs().path).note(path) })
	return f
}

// closing closes the window as the user does.
func closing(t *testing.T, d *mygo.Document[*page]) {
	t.Helper()
	w := d.Window()
	w.Close()
	wait(t, "the window to close", func() bool { return w.IsDestroyed() })
	onMain(func() {})
}

func TestPlaceIsRemembered(t *testing.T) {
	fresh(t)
	d, path := open(t, strings.Repeat("海风从窗外吹进来。\n", 300))
	onMain(func() { sheets[d.Window()].view.doc.SetSelection(2000, 2000) }) // which scrolls there
	d.Window().CapturePage()
	closing(t, d)
	left := noted(path)
	if left.Caret != 2000 || left.Top < 1500 || left.Top >= 2000 {
		t.Fatalf("the settings have %+v", left)
	}
	d, err := files.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	d.Window().CapturePage()
	onMain(func() {
		if got := sheets[d.Window()].view.place(); got.Caret != 2000 || got.Top != left.Top {
			t.Errorf("left at %+v, opens at %+v", left, got)
		}
	})
	if d.IsEdited() {
		t.Error("opening it there edited it")
	}
	// Left at the start, it is as any other file.
	onMain(func() { sheets[d.Window()].view.doc.SetSelection(0, 0) })
	d.Window().CapturePage()
	closing(t, d)
	onMain(func() {
		if s := readSettings(prefs().path); len(s.Files) != 0 {
			t.Errorf("the settings have %+v", s.Files)
		}
	})
}

// Another program changing the file leaves what the user reads where it is.
func TestReloadKeepsThePlace(t *testing.T) {
	fresh(t)
	var lines []string
	for i := range 300 {
		lines = append(lines, "第 "+strconv.Itoa(i)+" 段。海风从窗外吹进来。")
	}
	src := strings.Join(lines, "\r\n")
	at := func(s, line string) int {
		return len([]rune(strings.ReplaceAll(s[:strings.Index(s, line)], "\r", "")))
	}
	for _, name := range []string{"note.md", "note.txt"} {
		path := filepath.Join(t.TempDir(), name)
		write(t, path, src)
		onMain(func() { prefs().setPlaceOf(path, place{Caret: at(src, lines[20]) + 2, Top: at(src, lines[150])}) })
		d, err := files.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		d.Window().CapturePage()
		// Paragraphs come before the caret, between it and the view, and in view.
		now := strings.Replace(src, lines[3], "新的一段。\r\n"+lines[3], 1)
		now = strings.Replace(now, lines[100]+"\r\n"+lines[101]+"\r\n", "改过。\r\n", 1)
		now = strings.Replace(now, lines[153], "又一段。\r\n"+lines[153], 1)
		write(t, path, now)
		onMain(func() { d.Window().Focus() }) // which looks at the file
		wait(t, "the new text", func() (ok bool) {
			onMain(func() { ok = d.Content().source() == now && d.Content().doc != nil })
			return ok
		})
		d.Window().CapturePage()
		onMain(func() {
			want := place{Caret: at(now, lines[20]) + 2, Top: at(now, lines[150])}
			got := sheets[d.Window()].view.place()
			if got.Caret != want.Caret || got.Top != want.Top || got.Above > 0.05 {
				t.Errorf("%s: read again it is at %+v, want %+v", name, got, want)
			}
		})
		if d.IsEdited() {
			t.Errorf("%s: read again it is edited", name)
		}
		destroy(d)
	}
}

// The page itself: scrolled, left and opened again it shows the same.
func TestPageOpensWhereItWasLeft(t *testing.T) {
	src := "# 夜航\n\n" + strings.Repeat("　　海风从窗外吹进来，带着一点**咸味**，他笑了一下，又停住，谁也没有再开口。\n\n", 200)
	onMain(func() {
		page := func(at place) (*ui.Tester, *view) {
			v := newView(noFile{}, livemd.NewDocument(src), mygo.DocumentState{Name: "夜航.md"}, textSize{16, 40})
			v.goTo(at)
			tt := ui.NewTester(v.build, 860, 680)
			tt.Frame()
			return tt, v
		}
		tt, v := page(place{})
		defer tt.Close()
		if at := v.place(); at != (place{}) {
			t.Errorf("a file opened for the first time is at %+v", at)
		}
		tt.Scroll(ui.Point{X: 430, Y: 400}, 0, 2345)
		tt.Advance(1e9)
		left := v.place()
		if left.Top == 0 || left.Caret != 0 {
			t.Fatalf("scrolled it is at %+v", left)
		}
		tt2, v2 := page(left)
		defer tt2.Close()
		if at := v2.place(); at.Top != left.Top || at.Caret != left.Caret || max(at.Above-left.Above, left.Above-at.Above) > 0.05 {
			t.Errorf("left at %+v, opens at %+v", left, at)
		}
	})
}

// The indent chosen for a file and its place do not push each other out, and
// an older settings file reads as before.
func TestNotes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	write(t, path, `{"files": [{"path": "/a.md", "indent": "none"}]}`)
	s := readSettings(path)
	s.setPlaceOf("/a.md", place{Caret: 3, Top: 9, Above: 0.5})
	s.setPlaceOf("/b.md", place{Top: 9})
	s.setPlaceOf("/c.md", place{})
	s.setPlaceOf("", place{Top: 1})
	if in := s.indentOf("/a.md"); in == nil || *in != livemd.IndentNone || s.indentOf("/b.md") != nil {
		t.Errorf("the indents are of %+v", s.Files)
	}
	s.setIndentOf("/a.md", livemd.IndentAuto)
	s = readSettings(path)
	if f := s.note("/a.md"); f.place != (place{3, 9, 0.5}) || f.Indent != "auto" || len(s.Files) != 2 {
		t.Errorf("the settings have %+v", s.Files)
	}
	for i := range maxFiles + 5 {
		s.Files = append(s.Files, fileNote{Path: strings.Repeat("x", i+1), place: place{Top: 1}})
	}
	s.setPlaceOf("/last.md", place{Top: 1})
	if len(s.Files) != maxFiles || s.note("/last.md").Top != 1 || s.note("/a.md").Top != 0 {
		t.Errorf("%d files are remembered", len(s.Files))
	}
}

// A page saved as it closes is remembered as the file it is then.
func TestPlaceOfNewFile(t *testing.T) {
	fresh(t)
	apptest.Reset()
	d := files.New()
	path := filepath.Join(t.TempDir(), "夜航.md")
	onMain(func() {
		d.Content().edit().Replace(0, 0, "一二三")
		d.Changed()
	})
	apptest.AnswerSave(path)
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	closing(t, d)
	if f := noted(path); f.Caret != 3 {
		t.Errorf("the settings have %+v", f)
	}
}
