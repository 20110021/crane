package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestSourceItem(t *testing.T) {
	fresh(t)
	a, path := open(t, "# 一\n**二**")
	b, _ := openAs(t, "b.txt", "# 一")
	item := func() (label string, checked, enabled bool) {
		onMain(func() {
			it := mygo.App.Menu().ItemByID(sourceID)
			label, checked, enabled = it.Label+" "+it.Accelerator, it.IsChecked(), it.IsEnabled()
		})
		return label, checked, enabled
	}
	is := func(what string, d *mygo.Document[*page], wantChecked, wantEnabled, wantSource bool) {
		t.Helper()
		onMain(func() {}) // the windows' updates
		label, checked, enabled := item()
		var source bool
		onMain(func() { source = sheets[d.Window()].view.source.Peek() })
		if label != "源文本 CmdOrCtrl+/" || checked != wantChecked || enabled != wantEnabled || source != wantSource {
			t.Errorf("%s: the item is %q, checked %v, enabled %v; the source shows: %v", what, label, checked, enabled, source)
		}
	}
	onMain(func() { a.Window().Focus() })
	is("opened", a, false, true, false)
	click(t, a, sourceID)
	is("chosen", a, true, true, true)
	onMain(func() { b.Window().Focus() })
	is("a text file", b, false, false, false)
	click(t, b, sourceID)
	is("chosen for it", b, false, false, false)
	onMain(func() { a.Window().Focus() })
	is("back", a, true, true, true)
	if a.IsEdited() || read(t, path) != "# 一\n**二**" {
		t.Error("showing the source changed the document")
	}
	// Saved as text and back, it shows as it reads.
	dir := t.TempDir()
	if err := a.SaveAs(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	wait(t, "a.txt", func() bool { return plain(a) })
	is("saved as text", a, false, false, false)
	if err := a.SaveAs(filepath.Join(dir, "a.md")); err != nil {
		t.Fatal(err)
	}
	wait(t, "a.md", func() bool { return !plain(a) })
	is("saved as Markdown", a, false, true, false)
	click(t, a, sourceID)
	click(t, a, sourceID)
	is("chosen twice", a, false, true, false)
}

// The page follows, and its count and its commands stay.
func TestSourcePage(t *testing.T) {
	d, path := open(t, "**一** 二")
	inserting(t, d, func(tt *ui.Tester, v *view) {
		v.source.Set(true)
		tt.Frame()
		if !tt.HasText("2 字") {
			t.Error("the count is another")
		}
		v.doc.SetSelection(6, 7)
		tt.Key(ui.Cmd, ui.KeyI)
	}, func(tt *ui.Tester, v *view) bool { return v.doc.Text() == "**一** *二*" })
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "**一** *二*" {
		t.Errorf("the file has %q", got)
	}
}
