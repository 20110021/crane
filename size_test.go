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
	widths := func() (x, y int) {
		onMain(func() { x, y = sheets[a.Window()].size.Get().chars, sheets[b.Window()].size.Get().chars })
		return x, y
	}
	if x, y := widths(); x != 40 || y != 40 {
		t.Errorf("a new user's windows have %v and %v", x, y)
	}
	for _, c := range []struct {
		name string
		want int
	}{{"narrow", 32}, {"wide", 50}, {"window", 0}, {"standard", 40}, {"wide", 50}} {
		click(t, a, widthItemID(c.name))
		onMain(func() {}) // the windows' updates
		if x, y := widths(); x != c.want || y != c.want {
			t.Errorf("%s gives %v and %v", c.name, x, y)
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
		if w := sheets[c.Window()].size.Get().chars; w != 50 {
			t.Errorf("a new window has width %v", w)
		}
	})
}

// A size the settings do not know is the standard one, and the rest of them
// stays.
func TestUnknownSize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	write(t, path, `{"indent": "auto", "width": "huge", "fontSize": 900}`)
	if s := readSettings(path); s.width() != standardWidth || s.fontSize() != defaultFontSize || s.indent() != livemd.IndentAuto {
		t.Errorf("read %+v", s)
	}
}

// The view follows its size.
func TestViewTakesTheSize(t *testing.T) {
	onMain(func() {
		v := &view{doc: livemd.NewDocument(strings.Repeat("字", 400)), file: noFile{}, state: ui.NewSignal(mygo.DocumentState{}), size: ui.NewSignal(textSize{16, 40})}
		tt := ui.NewTester(v.build, 1200, 600)
		defer tt.Close()
		for _, c := range []struct {
			size  textSize
			chars int
		}{{textSize{16, 40}, 40}, {textSize{16, 32}, 32}, {textSize{16, 50}, 50}, {textSize{16, 0}, 71}, {textSize{20, 40}, 40}, {textSize{12, 50}, 50}, {textSize{28, 40}, 40}} {
			v.size.Set(c.size)
			v.doc.SetSelection(1, 1)
			tt.Frame()
			tt.Key(0, ui.KeyEnd)
			if _, caret := v.doc.Selection(); caret != c.chars {
				t.Errorf("at %v a line has %d characters, want %d", c.size, caret, c.chars)
			}
		}
	})
}

func TestZoom(t *testing.T) {
	fresh(t)
	a, _ := open(t, "一")
	b, path := open(t, "二")
	check := func(want textSize, reset, in, out bool) {
		t.Helper()
		onMain(func() {}) // the windows' updates
		onMain(func() {
			if x, y := sheets[a.Window()].size.Get(), sheets[b.Window()].size.Get(); x != want || y != want {
				t.Errorf("the windows have %v and %v, want %v", x, y, want)
			}
			if got := readSettings(prefs().path).fontSize(); got != want.font {
				t.Errorf("the settings have %v, want %v", got, want.font)
			}
			m := mygo.App.Menu()
			if x, y, z := m.ItemByID(resetZoomID).IsEnabled(), m.ItemByID(zoomInID).IsEnabled(), m.ItemByID(zoomOutID).IsEnabled(); x != reset || y != in || z != out {
				t.Errorf("at %v the items are enabled %v %v %v", want, x, y, z)
			}
		})
	}
	click(t, a, zoomInID)
	check(textSize{17, 40}, true, true, true)
	click(t, a, widthItemID("wide"))
	check(textSize{17, 50}, true, true, true)
	for range 20 {
		click(t, a, zoomInID)
	}
	check(textSize{32, 50}, true, false, true)
	for range 20 {
		click(t, a, zoomOutID)
	}
	check(textSize{12, 50}, true, true, false)
	click(t, a, resetZoomID)
	check(textSize{16, 50}, false, true, true)
	if b.IsEdited() || read(t, path) != "二" {
		t.Error("zooming changed a document")
	}
}
