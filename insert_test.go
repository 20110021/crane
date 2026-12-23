package main

import (
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// pngOf returns a picture w wide.
func pngOf(w int) string {
	var b strings.Builder
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, 10)))
	return b.String()
}

func TestKeepPicture(t *testing.T) {
	dir, from := t.TempDir(), t.TempDir()
	write(t, filepath.Join(from, "灯火.png"), pngOf(10))
	write(t, filepath.Join(from, "x.heic"), "not one")
	keep := func(file, want string) {
		t.Helper()
		if got, err := keepPicture(dir, file); err != nil || got != want {
			t.Errorf("%s is kept as %q, %v; want %q", file, got, err, want)
		}
	}
	keep(filepath.Join(from, "灯火.png"), "images/灯火.png")
	keep(filepath.Join(from, "灯火.png"), "images/灯火.png")
	write(t, filepath.Join(from, "灯火.png"), pngOf(20))
	keep(filepath.Join(from, "灯火.png"), "images/灯火 2.png")
	keep(filepath.Join(from, "灯火.png"), "images/灯火 2.png")
	if got := read(t, filepath.Join(dir, "images", "灯火.png")); got != pngOf(10) {
		t.Error("the first picture was written over")
	}
	os.Mkdir(filepath.Join(dir, "图"), 0o755)
	write(t, filepath.Join(dir, "图", "a.png"), pngOf(10))
	keep(filepath.Join(dir, "图", "a.png"), "图/a.png")
	if _, err := keepPicture(dir, filepath.Join(from, "x.heic")); !errors.Is(err, errPictureFormat) {
		t.Errorf("a picture that does not show: %v", err)
	}
	if _, err := keepPicture(dir, filepath.Join(from, "没有.png")); err == nil || errors.Is(err, errPictureFormat) {
		t.Errorf("a file that is not there: %v", err)
	}
	if es, _ := os.ReadDir(filepath.Join(dir, "images")); len(es) != 2 {
		t.Errorf("%d files kept, want 2", len(es))
	}
}

// inserting runs fn with the page of d, until it says it is done.
func inserting(t *testing.T, d *mygo.Document[*page], fn func(tt *ui.Tester, v *view), done func(tt *ui.Tester, v *view) bool) {
	t.Helper()
	var tt *ui.Tester
	var v *view
	onMain(func() {
		v = newView(d, d.Content().edit(), d.State(), currentSize())
		tt = ui.NewTester(v.build, 860, 680)
		fn(tt, v)
	})
	defer onMain(func() { tt.Close() })
	wait(t, "the pictures", func() (ok bool) {
		onMain(func() { tt.Frame(); ok = done(tt, v) })
		return ok
	})
}

func TestDropAndPaste(t *testing.T) {
	d, path := open(t, "上文\n下文")
	from := filepath.Join(t.TempDir(), "灯火.png")
	write(t, from, pngOf(10))
	inserting(t, d, func(tt *ui.Tester, v *view) { tt.DropFiles(ui.Point{X: 430, Y: 600}, from) }, func(_ *ui.Tester, v *view) bool {
		return v.doc.Text() == "上文\n下文\n![](images/灯火.png)\n"
	})
	if !d.IsEdited() {
		t.Error("not edited")
	}
	inserting(t, d, func(tt *ui.Tester, v *view) {
		v.doc.SetSelection(1, 1)
		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, []byte(pngOf(30))))))
		tt.Key(ui.Cmd, ui.KeyV)
	}, func(_ *ui.Tester, v *view) bool {
		return strings.HasPrefix(v.doc.Text(), "上文\n![](images/图片-") && strings.Contains(v.doc.Text(), ".png)\n下文")
	})
	if es, _ := os.ReadDir(filepath.Join(filepath.Dir(path), "images")); len(es) != 2 {
		t.Errorf("%d pictures beside the page", len(es))
	}
}

// What is not a picture that shows is told for a while.
func TestInsertRefused(t *testing.T) {
	d, path := open(t, "上文")
	from := filepath.Join(t.TempDir(), "a.heic")
	write(t, from, "heic")
	inserting(t, d, func(tt *ui.Tester, v *view) { tt.DropFiles(ui.Point{X: 430, Y: 600}, from) }, func(tt *ui.Tester, v *view) bool {
		if !tt.HasText("不支持的图片格式。") {
			return false
		}
		tt.Advance(messageTime + time.Second)
		if tt.HasText("不支持的图片格式。") || v.doc.Text() != "上文" {
			t.Error("the message stays, or the text changed")
		}
		return true
	})
	// No folder where there is a file of its name.
	write(t, filepath.Join(filepath.Dir(path), "images"), "")
	write(t, from+".png", pngOf(10))
	inserting(t, d, func(tt *ui.Tester, v *view) { tt.DropFiles(ui.Point{X: 430, Y: 600}, from+".png") }, func(tt *ui.Tester, v *view) bool {
		return tt.HasText("无法插入图片。")
	})
}

// A page without a file is saved first, or stays as it is.
func TestInsertUntitled(t *testing.T) {
	apptest.Reset()
	d := files.New()
	defer onMain(d.Window().Destroy)
	from := filepath.Join(t.TempDir(), "a.png")
	write(t, from, pngOf(10))
	drop := func(tt *ui.Tester, v *view) { tt.DropFiles(ui.Point{X: 430, Y: 600}, from) }
	inserting(t, d, drop, func(*ui.Tester, *view) bool { return len(apptest.Dialogs()) == 1 })
	path := filepath.Join(t.TempDir(), "夜航.md")
	apptest.AnswerSave(path)
	inserting(t, d, drop, func(_ *ui.Tester, v *view) bool { return v.doc.Text() == "![](images/a.png)\n" })
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), "images", "a.png")); err != nil {
		t.Error(err)
	}
}

// The menu asks for pictures.
func TestInsertMenu(t *testing.T) {
	d, _ := open(t, "上文")
	from := filepath.Join(t.TempDir(), "a.png")
	write(t, from, pngOf(10))
	apptest.AnswerOpen([]string{from})
	onMain(func() {
		it := mygo.App.Menu().ItemByID(insertPictureID)
		if it.Label != "插入图片…" {
			t.Errorf("the item reads %q", it.Label)
		}
		it.Click(it, d.Window())
	})
	wait(t, "the picture", func() (ok bool) {
		onMain(func() { ok = d.Content().source() == "上文\n![](images/a.png)\n" })
		return ok
	})
	if o := apptest.Dialogs()[0].Open; len(o.Filters) != 1 || o.Filters[0].Name != "图片" {
		t.Errorf("the dialog filters %+v", o.Filters)
	}
}
