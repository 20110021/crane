package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
)

// opened returns the document of the file at path, if it is open.
func opened(t *testing.T, path string) *mygo.Document[*page] {
	for _, d := range files.Documents() {
		if d.Path() == path {
			t.Cleanup(func() { destroy(d) })
			return d
		}
	}
	return nil
}

func TestDropFiles(t *testing.T) {
	fresh(t)
	d, path := open(t, "上文\n下文")
	dir := t.TempDir()
	file := func(name, text string) string {
		p := filepath.Join(dir, name)
		write(t, p, text)
		return p
	}
	text, title := ui.Point{X: 430, Y: 600}, ui.Point{X: 200, Y: 20}
	a, b, c := file("第一章.md", "一"), file("二.TXT", "二"), file("三.markdown", "三")
	pdf, png := file("四.pdf", "x"), file("灯火.png", pngOf(10))

	// A text file opens from anywhere on the window, and the page stays.
	inserting(t, d, func(tt *ui.Tester, v *view) {
		v.doc.SetSelection(1, 1)
		if !tt.DragFiles(text, a) || !tt.DragFiles(title, a) {
			t.Error("a text file is not taken")
		}
		if tt.DragFiles(text, pdf) || tt.DragFiles(text, dir) || tt.DropFiles(text, pdf) || tt.DragFiles(title, png) {
			t.Error("what is not opened is taken")
		}
		tt.DropFiles(title, a)
	}, func(_ *ui.Tester, v *view) bool {
		if _, caret := v.doc.Selection(); caret != 1 || v.doc.Text() != "上文\n下文" {
			t.Errorf("the page is %q, the caret at %d", v.doc.Text(), caret)
		}
		return opened(t, a) != nil
	})
	n := len(files.Documents())
	// Several, one of them open already, with a picture among them.
	inserting(t, d, func(tt *ui.Tester, v *view) { tt.DropFiles(text, a, b, png, pdf, c) }, func(_ *ui.Tester, v *view) bool {
		return opened(t, b) != nil && opened(t, c) != nil && v.doc.Text() == "上文\n下文\n![](images/灯火.png)\n"
	})
	if got := len(files.Documents()); got != n+2 {
		t.Errorf("%d documents are open, want %d", got, n+2)
	}
	if es, _ := os.ReadDir(filepath.Dir(path)); len(es) != 2 { // images
		t.Errorf("%d files are beside the page", len(es))
	}
}

// Plain text and a page not to be changed take text files, and no pictures.
func TestDropFilesElsewhere(t *testing.T) {
	fresh(t)
	dir := t.TempDir()
	at := ui.Point{X: 430, Y: 600}
	png := filepath.Join(dir, "a.png")
	write(t, png, pngOf(10))
	for _, name := range []string{"a.txt", "b.md"} {
		apptest.Reset()
		path, other := filepath.Join(dir, name), filepath.Join(dir, "other "+name)
		write(t, path, "上文")
		write(t, other, "别的")
		d, err := files.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { destroy(d) })
		inserting(t, d, func(tt *ui.Tester, v *view) {
			v.readOnly.Set(name == "b.md")
			tt.Frame()
			if tt.DragFiles(at, png) || tt.DropFiles(at, png) {
				t.Errorf("%s takes a picture", name)
			}
			tt.DropFiles(at, png, other)
		}, func(_ *ui.Tester, v *view) bool {
			if v.doc.Text() != "上文" {
				t.Errorf("%s is now %q", name, v.doc.Text())
			}
			return opened(t, other) != nil
		})
	}
}

// What does not open is told, and the others open.
func TestDropFilesRefused(t *testing.T) {
	fresh(t)
	d, _ := open(t, "上文")
	dir := t.TempDir()
	binary, good, gone := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt"), filepath.Join(dir, "c.txt")
	write(t, binary, "\x00\x01\x02\xff\xfe\x00")
	write(t, good, "好")
	at := ui.Point{X: 430, Y: 600}
	inserting(t, d, func(tt *ui.Tester, _ *view) { tt.DropFiles(at, gone, good) }, func(tt *ui.Tester, _ *view) bool {
		return tt.HasText("无法打开文件") && opened(t, good) != nil
	})
	inserting(t, d, func(tt *ui.Tester, _ *view) { tt.DropFiles(at, gone, binary) }, func(tt *ui.Tester, _ *view) bool {
		return tt.HasText("无法识别文本编码")
	})
}
