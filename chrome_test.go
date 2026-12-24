package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// titleInk returns how much of the title bar shows, 0 to 1 at most: how far
// its darkest pixel is from its paper.
func titleInk(tt *ui.Tester) float64 {
	m := tt.Image()
	paper, _, _, _ := m.At(200, 4).RGBA()
	most := uint32(0)
	for y := range titleBarHeight {
		for x := range m.Bounds().Dx() {
			if r, _, _, _ := m.At(x, y).RGBA(); r < paper {
				most = max(most, paper-r)
			}
		}
	}
	return float64(most) / float64(paper)
}

// typing types a character each 150 ms for d.
func typing(tt *ui.Tester, d time.Duration) {
	for ; d > 0; d -= 150 * time.Millisecond {
		tt.Type("字")
		tt.Advance(150 * time.Millisecond)
	}
}

func TestChromeGoes(t *testing.T) {
	finding(t, "# 夜航\n\n灯火", func(tt *ui.Tester, v *view, _ *int) {
		tt.Key(ui.Cmd, ui.KeyDown)
		all := titleInk(tt)
		controls := float32(1)
		v.chrome.controls = func(opacity float32) { controls = opacity }
		is := func(what string, shown bool) {
			t.Helper()
			tt.Advance(700 * time.Millisecond)
			if ink := titleInk(tt); shown && ink < all*0.95 || !shown && ink > 0.001 {
				t.Errorf("%s: %.3f of the title bar shows, %.3f as it opened", what, ink, all)
			}
			if shown != (controls == 1) || !shown != (controls == 0) {
				t.Errorf("%s: %.3f of the window's controls shows", what, controls)
			}
		}
		gone := func() {
			t.Helper()
			typing(tt, 1500*time.Millisecond)
			is("written on", false)
		}
		if all < 0.2 {
			t.Fatalf("the title bar shows %.3f of itself", all)
		}

		tt.Type("字")
		is("a key", true)
		for range 8 {
			tt.Type("字")
			tt.Advance(3 * time.Second)
		}
		is("a key now and then", true)
		for range 20 {
			tt.Key(0, ui.KeyLeft)
			tt.Advance(100 * time.Millisecond)
		}
		is("the caret moved", true)

		gone()
		tt.Advance(time.Minute)
		is("a pause", false)
		tt.MoveTo(ui.Point{X: 20, Y: 20})
		tt.Advance(time.Second)
		is("the pointer moved", true)
		gone()
		tt.MoveTo(ui.Point{X: 21, Y: 21})
		is("the desk shaken", false)
		tt.MoveTo(ui.Point{X: 40, Y: 300})
		is("the pointer moved over the text", true)

		gone()
		tt.SetWindowActive(false)
		is("another window in front", true)
		tt.SetWindowActive(true)
		gone()
		v.find.show(false)
		is("finding", true)
		v.find.close()
		tt.Advance(time.Second)

		// Composing is typing, before anything is in the text.
		for range 12 {
			tt.Compose("nihao", 5)
			tt.Advance(150 * time.Millisecond)
		}
		tt.Type("你好")
		is("composed", false)
	})
}

// The details of the count keep the title bar, with the count they are at.
func TestChromeStays(t *testing.T) {
	finding(t, "灯火", func(tt *ui.Tester, v *view, _ *int) {
		tt.Key(ui.Cmd, ui.KeyDown)
		click1(t, tt, "2 字")
		tt.Advance(time.Second)
		all := titleInk(tt)
		typing(tt, 3*time.Second)
		if !v.count.open.Peek() || titleInk(tt) < all*0.95 {
			t.Error("the title bar goes from its open details")
		}
	})
}

// It fades slowly and is back soon, and the text does not move with it.
func TestChromeMotion(t *testing.T) {
	finding(t, "灯火", func(tt *ui.Tester, v *view, _ *int) {
		tt.Key(ui.Cmd, ui.KeyDown)
		all := titleInk(tt)
		at, _ := tt.Find("Markdown 编辑器")
		over := func(d time.Duration) (inks []float64) {
			for range 4 {
				tt.Advance(d/4 - 16*time.Millisecond) // Advance ends with a frame
				inks = append(inks, titleInk(tt)/all)
			}
			return inks
		}
		for v.chrome.shown.Peek() {
			tt.Type("字")
			if v.chrome.shown.Peek() {
				tt.Advance(100 * time.Millisecond)
			}
		}
		if g := over(chromeGoes); !(g[0] > g[1] && g[1] > g[2] && g[2] > g[3] && g[1] > 0.35 && g[1] < 0.65 && g[3] < 0.05) {
			t.Errorf("goes as %.2f", g)
		}
		tt.MoveTo(ui.Point{X: 300, Y: 300})
		if g := over(chromeComes); !(g[0] < g[1] && g[1] < g[2] && g[1] > 0.35 && g[1] < 0.8 && g[3] > 0.95) {
			t.Errorf("comes as %.2f", g)
		}
		if now, _ := tt.Find("Markdown 编辑器"); now != at {
			t.Errorf("the text moved from %v to %v", at, now)
		}
	})
}
