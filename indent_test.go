package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// fresh gives the test settings of its own.
func fresh(t *testing.T) {
	t.Helper()
	onMain(func() {
		s, was := prefs(), *prefs()
		*s = settings{path: filepath.Join(t.TempDir(), "settings.json")}
		resize()
		updateCountMenu()
		t.Cleanup(func() { onMain(func() { *s = was; resize(); updateCountMenu() }) })
	})
}

// click chooses an item of the Format menu for the window of d.
func click(t *testing.T, d *mygo.Document[*page], id string) {
	t.Helper()
	onMain(func() {
		it := mygo.App.Menu().ItemByID(id)
		if it == nil {
			t.Errorf("no menu item %s", id) // Fatal would end the main thread
			return
		}
		it.Click(it, d.Window())
	})
}

func indentOf(d *mygo.Document[*page]) (in livemd.Indent) {
	onMain(func() { in = d.Content().edit().Indent() })
	return in
}

func TestIndentIsRememberedForAFile(t *testing.T) {
	fresh(t)
	d, path := open(t, "一\n")
	if in := indentOf(d); in != livemd.IndentTyped {
		t.Fatalf("a new user's documents have indent %v", in)
	}
	click(t, d, "indent-none")
	if in := indentOf(d); in != livemd.IndentNone {
		t.Errorf("chose none, got %v", in)
	}
	if d.IsEdited() || read(t, path) != "一\n" {
		t.Error("choosing an indent changed the document")
	}
	// A copy has it, what another program writes keeps it.
	var c *mygo.Document[*page]
	onMain(func() { c = d.Duplicate() })
	wait(t, "the copy's window", func() bool { return c.Window() != nil })
	defer onMain(c.Window().Destroy)
	if in := indentOf(c); in != livemd.IndentNone {
		t.Errorf("the copy has indent %v", in)
	}
	if err := d.Revert(); err != nil {
		t.Fatal(err)
	}
	if in := indentOf(d); in != livemd.IndentNone {
		t.Errorf("reverted it has indent %v", in)
	}
	// Settings read again, as the next time the app runs.
	onMain(func() {
		s := readSettings(prefs().path)
		if in := s.indentOf(d.State().Path); in == nil || *in != livemd.IndentNone || s.indentOf(path+"x") != nil {
			t.Errorf("the settings have %+v", s.Files)
		}
	})
	// Saved elsewhere, it is that file's too.
	other := filepath.Join(t.TempDir(), "other.md")
	apptest.AnswerSave(other)
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	wait(t, "the copy's choice", func() (ok bool) {
		onMain(func() { ok = prefs().indentOf(c.State().Path) != nil })
		return ok
	})
}

func TestDefaultIndent(t *testing.T) {
	fresh(t)
	a, _ := open(t, "一")
	b, _ := open(t, "二")
	c, _ := open(t, "三")
	click(t, a, "indent-auto")
	click(t, c, "indent-none")
	if in := indentOf(b); in != livemd.IndentTyped {
		t.Errorf("choosing for one gave another %v", in)
	}
	click(t, a, defaultIndentID)
	if x, y := indentOf(b), indentOf(c); x != livemd.IndentAuto || y != livemd.IndentNone {
		t.Errorf("with a new default they have %v and %v", x, y)
	}
	onMain(func() {
		if in := readSettings(prefs().path).indent(); in != livemd.IndentAuto {
			t.Errorf("the settings have %v", in)
		}
	})
}

func TestIndentMenuFollowsTheWindow(t *testing.T) {
	fresh(t)
	a, _ := open(t, "一")
	b, _ := open(t, "二")
	onMain(func() { b.Window().Focus() })
	click(t, b, "indent-none")
	checked := func() (id string) {
		onMain(func() {
			for _, x := range indentItems {
				if it := mygo.App.Menu().ItemByID(x.id); it.IsChecked() {
					id += x.id
				}
			}
		})
		return id
	}
	if got := checked(); got != "indent-none" {
		t.Errorf("checked %s", got)
	}
	onMain(func() { a.Window().Focus() })
	if got := checked(); got != "indent-tab" {
		t.Errorf("in the other window checked %s", got)
	}
}

// A settings file that is spoiled is as none.
func TestSpoiledSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s := readSettings(path); s.indent() != livemd.IndentTyped || s.path != path {
		t.Errorf("read %+v", s)
	}
}

func TestTabIndentsWhatIsSaved(t *testing.T) {
	fresh(t)
	d, path := open(t, "")
	show(d, func(tt *ui.Tester) {
		tt.Key(0, ui.KeyTab)
		tt.Type("他说")
		tt.Key(0, ui.KeyEnter)
		tt.Type("她说")
	})
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "　　他说\n　　她说" {
		t.Errorf("the file has %q", got)
	}
}

func TestTidyIndents(t *testing.T) {
	fresh(t)
	const src = "第一章\n\n    一\n\n\t二\n　　\n　　三\n"
	d, path := open(t, src)
	click(t, d, tidyIndentsID)
	wait(t, "the edit", d.IsEdited)
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	if got, want := read(t, path), "第一章\n\n　　一\n\n　　二\n\n　　三\n"; got != want {
		t.Errorf("the file has %q, want %q", got, want)
	}
	onMain(func() {
		doc := livemd.NewDocument(src)
		doc.SetIndent(livemd.IndentAuto)
		v := newView(noFile{}, doc, mygo.DocumentState{}, currentSize())
		tt := ui.NewTester(v.build, 860, 680)
		defer tt.Close()
		for _, want := range []string{"已整理 3 段", "没有需要整理的缩进"} {
			v.tidyIndents()
			tt.Frame()
			if !tt.HasText(want) {
				t.Errorf("does not say %s", want)
			}
		}
		if got, want := doc.Text(), "第一章\n\n一\n\n二\n\n三\n"; got != want {
			t.Errorf("the text is %q, want %q", got, want)
		}
	})
}
