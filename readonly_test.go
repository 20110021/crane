package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// writing returns which items of the menus that change a page can be chosen.
func writing() (ids string) {
	onMain(func() {
		for _, id := range []string{boldID, italicID, insertPictureID, tidyIndentsID, findReplaceID} {
			if mygo.App.Menu().ItemByID(id).IsEnabled() {
				ids += id + " "
			}
		}
	})
	return ids
}

const allWriting = "bold italic insert-picture tidy-indents find-replace "

func TestReadOnlyItem(t *testing.T) {
	fresh(t)
	d, path := open(t, "　一\n\n　　二")
	is := func(what string, wantEnabled, wantChecked bool, wantWriting string) {
		t.Helper()
		onMain(func() {}) // the windows' updates
		onMain(func() {
			it := mygo.App.Menu().ItemByID(readOnlyID)
			if it.Label != "只读模式" || it.Accelerator != "" || it.IsEnabled() != wantEnabled || it.IsChecked() != wantChecked {
				t.Errorf("%s: the item is %q %q, enabled %v, checked %v", what, it.Label, it.Accelerator, it.IsEnabled(), it.IsChecked())
			}
		})
		if got := writing(); got != wantWriting {
			t.Errorf("%s: the menus offer %q, want %q", what, got, wantWriting)
		}
	}
	onMain(func() { d.Window().Focus() })
	is("opened", true, false, allWriting)
	click(t, d, readOnlyID)
	is("chosen", true, true, "")
	click(t, d, tidyIndentsID)
	onMain(func() {})
	if d.IsEdited() || !noted(path).ReadOnly {
		t.Errorf("edited %v, the settings have %+v", d.IsEdited(), noted(path))
	}
	// A new page has no file to remember it by.
	apptest.Reset()
	n := files.New()
	defer destroy(n)
	onMain(func() { n.Window().Focus() })
	is("a new page", false, false, allWriting)
	click(t, n, readOnlyID)
	is("chosen for it", false, false, allWriting)

	// Opened again it is still, and so is a file it is saved as; a copy is to
	// be written.
	closing(t, d)
	d, err := files.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { destroy(d) }()
	onMain(func() { d.Window().Focus() })
	is("opened again", true, true, "")
	other := filepath.Join(t.TempDir(), "b.md")
	if err := d.SaveAs(other); err != nil {
		t.Fatal(err)
	}
	wait(t, "the new name", func() bool { return noted(other).ReadOnly })
	is("saved elsewhere", true, true, "")
	var c *mygo.Document[*page]
	onMain(func() { c = d.Duplicate() })
	wait(t, "the copy's window", func() bool { return c.Window() != nil })
	defer destroy(c)
	onMain(func() { c.Window().Focus() })
	is("a copy", false, false, allWriting)

	onMain(func() { d.Window().Focus() })
	click(t, d, readOnlyID)
	is("chosen twice", true, false, allWriting)
	if noted(other).ReadOnly {
		t.Error("the settings have it read-only")
	}
}

// Nothing in the window changes the page, and it says so.
func TestReadOnlyPage(t *testing.T) {
	fresh(t)
	d, path := open(t, "灯火**星**灯火")
	inserting(t, d, func(tt *ui.Tester, v *view) {
		if tt.HasText("只读") {
			t.Error("a page to be written says it is not")
		}
		v.find.show(true)
		tt.Frame()
		tt.Type("灯火")
		tt.Frame()
		if _, h := v.find.cover(); !tt.HasText("全部替换") || h < 80 {
			t.Error("nothing to replace with")
		}
		v.readOnly.Set(true)
		tt.Advance(1e9)
		if !tt.HasText("只读") || tt.HasText("全部替换") || !tt.HasText("1/2") {
			t.Error("the page does not say that it is read-only, or offers to replace")
		}
		v.find.replace()
		v.find.replaceAll()
		v.tidyIndents()
		v.find.close()
		tt.Frame()
		v.doc.SetSelection(1, 1)
		tt.Type("字")
		tt.Key(0, ui.KeyEnter)
		tt.Key(ui.Cmd, ui.KeyB)
		from := filepath.Join(t.TempDir(), "a.png")
		write(t, from, pngOf(10))
		// One that was on its way as it became so.
		v.insertPictures(livemd.Images{Files: []string{from}, Place: v.doc.CaretPlace()})
	}, func(tt *ui.Tester, v *view) bool {
		v.inserting.Lock() // the picture is done
		defer v.inserting.Unlock()
		tt.Advance(1e8)
		return true
	})
	onMain(func() {})
	if d.IsEdited() || read(t, path) != "灯火**星**灯火" {
		t.Errorf("edited %v, the page is %q", d.IsEdited(), d.Content().source())
	}
}

// The name stays where it is as the mark comes beside it.
func TestReadOnlyTitle(t *testing.T) {
	onMain(func() {
		v := newView(noFile{}, livemd.NewDocument("正文"), mygo.DocumentState{Name: "夜航.md"}, textSize{16, 40})
		tt := ui.NewTester(v.build, 860, 680)
		defer tt.Close()
		tt.Frame()
		was, _ := tt.Find("夜航.md")
		v.readOnly.Set(true)
		tt.Advance(1e9)
		now, _ := tt.Find("夜航.md")
		mark, ok := tt.Find("只读")
		if now != was || !ok || mark.X < now.X+now.W {
			t.Errorf("the name goes from %+v to %+v, the mark is at %+v", was, now, mark)
		}
	})
}
