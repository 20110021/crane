package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func TestIsPlain(t *testing.T) {
	for path, want := range map[string]bool{
		"/a/夜航.md": false, "/a/夜航.markdown": false, "/a/夜航.MD": false,
		"/a/夜航.txt": true, "/a/夜航.TXT": true, "/a/夜航.md.txt": true, "/a/夜航": true, "/a.md/夜航": true,
	} {
		if got := isPlain(path); got != want {
			t.Errorf("%s is plain: %v", path, got)
		}
	}
}

// openAs is open with the name of the file.
func openAs(t *testing.T, name, text string) (*mygo.Document[*page], string) {
	t.Helper()
	apptest.Reset()
	path := filepath.Join(t.TempDir(), name)
	write(t, path, text)
	d, err := files.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { onMain(d.Window().Destroy) })
	return d, path
}

func plain(d *mygo.Document[*page]) (on bool) {
	onMain(func() { on = d.Content().edit().Plain() })
	return on
}

// enabled returns which items of the Format menu that are of Markdown alone
// can be chosen in the focused window.
func enabled() (ids string) {
	onMain(func() {
		for _, id := range []string{boldID, italicID, insertPictureID} {
			if mygo.App.Menu().ItemByID(id).IsEnabled() {
				ids += id + " "
			}
		}
	})
	return ids
}

// A text file has no Markdown: nothing of what is typed is taken for it.
func TestTextFile(t *testing.T) {
	fresh(t)
	const src = "# 第一章\r\n\r\n5*3*2 = 30\r\n"
	d, path := openAs(t, "note.txt", src)
	if !plain(d) || d.IsEdited() {
		t.Fatalf("plain %v, edited %v", plain(d), d.IsEdited())
	}
	show(d, func(tt *ui.Tester) {
		if !tt.Focused("文本编辑器") {
			t.Error("the editor is named otherwise")
		}
		if !tt.HasText("5 字") {
			t.Error("the count is another")
		}
		tt.Key(ui.Cmd, ui.KeyDown)
		tt.Type("- 一")
		tt.Key(0, ui.KeyEnter)
		tt.Type("二")
		tt.Key(ui.Cmd, ui.KeyB)
	})
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	if got, want := read(t, path), src+"- 一\r\n二"; got != want {
		t.Errorf("the file has %q, want %q", got, want)
	}
	onMain(func() { d.Window().Focus() })
	if got := enabled(); got != "" {
		t.Errorf("the menu offers %s", got)
	}
	m, _ := open(t, "# 一")
	onMain(func() { m.Window().Focus() })
	if got := enabled(); plain(m) || got != "bold italic insert-picture " {
		t.Errorf("for Markdown, plain %v, the menu offers %s", plain(m), got)
	}
	// What another program writes is of the same kind.
	write(t, path, "**一**")
	if err := d.Revert(); err != nil {
		t.Fatal(err)
	}
	wait(t, "the new text", func() (ok bool) {
		onMain(func() { p := d.Content(); ok = p.doc != nil && p.plain && p.source() == "**一**" })
		return ok
	})
	if !plain(d) {
		t.Error("reloaded it is Markdown")
	}
}

// What a document is follows its file's name.
func TestSaveAsTheOther(t *testing.T) {
	d, _ := open(t, "# 一\n**二**")
	onMain(func() { d.Window().Focus() })
	dir := t.TempDir()
	for _, c := range []struct {
		name  string
		plain bool
	}{{"a.txt", true}, {"b.md", false}, {"c.txt", true}} {
		if err := d.SaveAs(filepath.Join(dir, c.name)); err != nil {
			t.Fatal(err)
		}
		wait(t, c.name, func() bool { return plain(d) == c.plain })
		if got := enabled() == ""; got != c.plain {
			t.Errorf("%s: the menu is of plain text: %v", c.name, got)
		}
		if got := read(t, filepath.Join(dir, c.name)); got != "# 一\n**二**" {
			t.Errorf("%s has %q", c.name, got)
		}
	}
}

// A copy of a text file is one, before it is saved and as it is.
func TestCopyOfText(t *testing.T) {
	d, _ := openAs(t, "note.txt", "**一**")
	var c *mygo.Document[*page]
	onMain(func() { c = d.Duplicate() })
	wait(t, "the copy's window", func() bool { return c.Window() != nil })
	defer onMain(c.Window().Destroy)
	if !plain(c) {
		t.Error("the copy is Markdown")
	}
	apptest.AnswerSave(filepath.Join(t.TempDir(), "copy.txt"))
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	if o := apptest.Dialogs()[0].Save; filepath.Base(o.DefaultPath) != "note 副本.txt" || o.Filters[0].Name != "纯文本" {
		t.Errorf("the dialog offers %s, %+v", o.DefaultPath, o.Filters)
	}
	if !plain(c) {
		t.Error("saved the copy is Markdown")
	}
}

// A new page saved as text for a picture has none.
func TestNoPictureInText(t *testing.T) {
	apptest.Reset()
	d := files.New()
	defer onMain(d.Window().Destroy)
	if plain(d) {
		t.Error("a new page is plain text")
	}
	path := filepath.Join(t.TempDir(), "夜航.txt")
	apptest.AnswerSave(path)
	inserting(t, d, func(tt *ui.Tester, v *view) {
		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, []byte(pngOf(10))))))
		tt.Key(ui.Cmd, ui.KeyV)
	}, func(tt *ui.Tester, v *view) bool { return tt.HasText("无法插入图片") })
	if es, _ := os.ReadDir(filepath.Dir(path)); len(es) != 1 || read(t, path) != "" {
		t.Errorf("%d files beside the page, which has %q", len(es), read(t, path))
	}
}
