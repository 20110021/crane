package main

import (
	"encoding/base64"
	"errors"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// webp is a picture of one pixel.
const webp = "UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoBAAEAAgA0JaQAA3AA/vuUAAA="

func TestPictureFormats(t *testing.T) {
	b, err := base64.StdEncoding.DecodeString(webp)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ui.DecodeBitmap(b); err != nil {
		t.Errorf("a WebP picture: %v", err)
	}
}

func TestPictureError(t *testing.T) {
	for _, c := range []struct {
		err  error
		want string
	}{
		{&fs.PathError{Op: "stat", Path: "a.png", Err: fs.ErrNotExist}, "找不到图片"},
		{image.ErrFormat, "无法打开图片"},
		{errors.ErrUnsupported, "无法打开图片"},
		{livemd.ErrRemoteImage, "不支持网络图片"},
	} {
		if got := pictureError(c.err); got != c.want {
			t.Errorf("%v reads %q, want %q", c.err, got, c.want)
		}
	}
}

// A page finds its pictures once it has a file.
func TestPictureDir(t *testing.T) {
	dir := t.TempDir()
	f, err := os.ReadFile("resources/icon.png")
	if err != nil {
		t.Skip(err)
	}
	write(t, filepath.Join(dir, "a.png"), string(f))
	var tt *ui.Tester
	var v *view
	onMain(func() {
		v = newView(noFile{}, livemd.NewDocument("上\n![](a.png)"), mygo.DocumentState{Name: "夜航.md"}, textSize{16, 40})
		tt = ui.NewTester(v.build, 860, 680)
	})
	defer onMain(func() { tt.Close() })
	// filled reports whether the page shows something low on it, where the
	// picture reaches and a card does not.
	filled := func() (ok bool) {
		onMain(func() {
			tt.Advance(100 * time.Millisecond)
			m := tt.Image()
			c := m.RGBAAt(430, 400)
			ok = c != m.RGBAAt(20, 400)
		})
		return ok
	}
	if filled() {
		t.Error("a picture shows on a page without a file")
	}
	onMain(func() { v.state.Set(mygo.DocumentState{Name: "夜航.md", Path: filepath.Join(dir, "夜航.md")}) })
	wait(t, "the picture", filled)
}
