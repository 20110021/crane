package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// menuing shows a window whose menus open from its title bar, and gives fn
// how often they opened and what closes them.
func menuing(t *testing.T, fn func(tt *ui.Tester, v *view, opened *int, closes func())) {
	was := inWindow
	inWindow = true
	defer func() { inWindow = was }()
	finding(t, "# 夜航\n\n灯火", func(tt *ui.Tester, v *view, _ *int) {
		tt.SetTitleBar(ui.TitleBar{Height: titleBarHeight, Right: 138})
		n, closed := 0, func() {}
		v.menus.popup = func(x, y int, done func()) {
			n++
			closed = done
			if x != menuButtonLeft || y < 36 || y > titleBarHeight {
				t.Errorf("the menus open at %d, %d", x, y)
			}
		}
		tt.Advance(time.Second)
		fn(tt, v, &n, func() { closed(); tt.Frame() })
	})
}

func TestMenuButton(t *testing.T) {
	menuing(t, func(tt *ui.Tester, v *view, opened *int, closes func()) {
		is := func(what string, n int, open bool) {
			t.Helper()
			tt.Frame()
			if *opened != n || v.menus.open.Peek() != open {
				t.Errorf("%s: the menus opened %d times and are open: %v, want %d and %v", what, *opened, v.menus.open.Peek(), n, open)
			}
		}
		b, ok := tt.Find("菜单")
		if !ok || b.X != menuButtonLeft || b.W != menuButtonWidth || b.Y+b.H > titleBarHeight {
			t.Fatalf("the button is at %+v", b)
		}
		if name, ok := tt.Find("夜航.md"); !ok || name.X < b.X+b.W || name.X+name.W/2 < 425 || name.X+name.W/2 > 435 {
			t.Errorf("the name is at %+v, not in the middle", name)
		}
		p := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}

		tt.PressButton(p, 0, 1)
		is("pressed", 1, true)
		tt.ReleaseButton(p, 0)
		is("let go", 1, true)
		// The press that closes them comes to the button as well.
		tt.PressButton(p, 0, 1)
		closes()
		tt.ReleaseButton(p, 0)
		is("pressed to close them", 1, false)
		tt.PressButton(p, 0, 1)
		closes()
		is("closed, then pressed", 1, false)
		tt.ReleaseButton(p, 0)
		is("and let go", 1, false)
		tt.Advance(time.Second)
		tt.PressButton(p, 0, 1)
		tt.ReleaseButton(p, 0)
		is("pressed later", 2, true)
		closes()
		tt.Advance(time.Second)
		if err := tt.Focus("菜单"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		is("Enter", 3, true)
	})
}

// It goes with the rest of the title bar as the user writes.
func TestMenuButtonGoes(t *testing.T) {
	menuing(t, func(tt *ui.Tester, v *view, _ *int, _ func()) {
		tt.Key(ui.Cmd, ui.KeyEnd)
		if titleInk(tt) < 0.2 {
			t.Fatal("the title bar does not show")
		}
		typing(tt, 1500*time.Millisecond)
		tt.Advance(700 * time.Millisecond)
		if ink := titleInk(tt); ink > 0.001 {
			t.Errorf("%.3f of the title bar shows", ink)
		}
	})
}
