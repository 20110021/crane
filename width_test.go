package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

func TestTextWidth(t *testing.T) {
	fresh(t)
	a, _ := open(t, "一")
	b, path := open(t, "二")
	widths := func() (x, y float32) {
		onMain(func() { x, y = sheets[a.Window()].width.Get(), sheets[b.Window()].width.Get() })
		return x, y
	}
	if x, y := widths(); x != 640 || y != 640 {
		t.Errorf("a new user's windows have widths %v and %v", x, y)
	}
	for _, c := range []struct {
		name string
		want float32
	}{{"narrow", 512}, {"wide", 800}, {"window", 0}, {"standard", 640}, {"wide", 800}} {
		click(t, a, widthItemID(c.name))
		onMain(func() {}) // the windows' updates
		if x, y := widths(); x != c.want || y != c.want {
			t.Errorf("%s gives widths %v and %v", c.name, x, y)
		}
		onMain(func() {
			for _, w := range textWidths {
				if on := mygo.App.Menu().ItemByID(widthItemID(w.name)).IsChecked(); on != (w.name == c.name) {
					t.Errorf("%s: %s is checked %v", c.name, w.name, on)
				}
			}
			if got := readSettings(prefs().path).width(); got != c.name {
				t.Errorf("the settings have %q, want %q", got, c.name)
			}
		})
	}
	if b.IsEdited() || read(t, path) != "二" {
		t.Error("choosing a width changed a document")
	}
	c, _ := open(t, "三")
	onMain(func() {
		if w := sheets[c.Window()].width.Get(); w != 800 {
			t.Errorf("a new window has width %v", w)
		}
	})
}

// A width the settings do not know is the standard one, and the rest of them
// stays.
func TestUnknownWidth(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	write(t, path, `{"indent": "auto", "width": "huge"}`)
	if s := readSettings(path); s.width() != standardWidth || s.indent() != livemd.IndentAuto {
		t.Errorf("read %+v", s)
	}
}

// The view follows its width.
func TestViewTakesTheWidth(t *testing.T) {
	onMain(func() {
		v := &view{doc: livemd.NewDocument(strings.Repeat("字", 400)), file: noFile{}, state: ui.NewSignal(mygo.DocumentState{}), width: ui.NewSignal[float32](640)}
		tt := ui.NewTester(v.build, 1200, 600)
		defer tt.Close()
		for _, c := range []struct {
			width float32
			chars int
		}{{640, 40}, {512, 32}, {800, 50}, {0, 71}} {
			v.width.Set(c.width)
			v.doc.SetSelection(1, 1)
			tt.Frame()
			tt.Key(0, ui.KeyEnd)
			if _, caret := v.doc.Selection(); caret != c.chars {
				t.Errorf("at %v a line has %d characters, want %d", c.width, caret, c.chars)
			}
		}
	})
}
