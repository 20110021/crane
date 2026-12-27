package main

import (
	"runtime"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	boldID   = "bold"
	italicID = "italic"
)

// setMenu sets the app's menu: the usual one, with the Format menu and what
// Crane adds to the Edit and View menus. The app is ready.
func setMenu() {
	view := []*mygo.MenuItem{widthMenu(), countMenu(), sourceItem(), mygo.Separator(), {Role: mygo.RoleToggleDevTools}, mygo.Separator()}
	view = append(view, zoomMenu()...)
	view = append(view, mygo.Separator(), &mygo.MenuItem{Role: mygo.RoleToggleFullScreen})
	items := []*mygo.MenuItem{
		{Role: mygo.RoleFileMenu},
		editMenu(),
		{Role: mygo.RoleFormatMenu, Submenu: []*mygo.MenuItem{{ID: boldID, Role: mygo.RoleBold}, {ID: italicID, Role: mygo.RoleItalic}, mygo.Separator(), indentMenu(), mygo.Separator(), insertPictureItem()}},
		{Role: mygo.RoleViewMenu, Submenu: view},
	}
	if runtime.GOOS == "darwin" {
		items = append([]*mygo.MenuItem{{Role: mygo.RoleAppMenu}}, append(items, &mygo.MenuItem{Role: mygo.RoleWindowMenu})...)
	}
	mygo.App.SetMenu(mygo.NewMenu(items))
	updateIndentMenu()
	updateSizeMenu()
	updateCountMenu()
	// The Dock icon's, which reach the app from any other.
	mygo.App.Dock.SetMenu(mygo.NewMenu([]*mygo.MenuItem{{Role: mygo.RoleNew}, {Role: mygo.RoleOpen}}))
}

// inWindow is whether the menus open from the title bar: Windows shows no
// menu bar over a page that draws its own.
var inWindow = runtime.GOOS == "windows"

const (
	menuButtonLeft  = 8
	menuButtonWidth = 32
	// menuRoom is the room the name of the file leaves the button.
	menuRoom = menuButtonLeft + menuButtonWidth + 8
	// menuGuard is how long after the menus closed a press is still the one
	// that closed them.
	menuGuard = 100 * time.Millisecond
)

var menuButton = s.Of(
	s.Position(s.Absolute), s.Top((titleBarHeight-28)/2), s.Width(menuButtonWidth), s.Height(28), s.Radius(6),
	s.Hover(s.Background(s.Palette.Text.Alpha(0.06))),
)

// menus is the button at the left of the title bar that opens the menus.
type menus struct {
	open *ui.Signal[bool]
	// popup shows the menus at x, y in the window, and runs closed once the
	// user is done with them.
	popup func(x, y int, closed func())
	// closed is when they closed, and pressed tells that the pointer went
	// down on the button, whose click is not one of its own.
	closed  time.Time
	pressed bool
}

func newMenus() *menus { return &menus{open: ui.NewSignal(false)} }

// show opens the menus below the button.
func (m *menus) show(c *ui.Context, left float32) {
	if m.open.Peek() || m.popup == nil || c.Now().Sub(m.closed) < menuGuard {
		return
	}
	m.open.Set(true)
	m.popup(int(left), (titleBarHeight+28)/2+4, func() {
		m.closed = c.Now()
		m.open.Set(false)
	})
}

// build is the button, left from the window's left edge. As menus do, they
// open as the pointer goes down.
func (m *menus) build(left func() float32) {
	c := ui.Current()
	var b ui.Element
	b = ui.ButtonBase().KeepFocus().Label("菜单").HasPopup(ui.PopupMenu).Expanded(m.open).
		OnPointer(func(ev ui.PointerEvent) {
			switch {
			case ev.Kind == ui.PointerPress && ev.Button == 0:
				m.pressed = true
				m.show(c, left())
			case ev.Kind == ui.PointerCancel:
				m.pressed = false
			case ev.Kind == ui.PointerRelease:
				if r := b.Bounds(); ev.X < 0 || ev.Y < 0 || ev.X >= r.W || ev.Y >= r.H {
					m.pressed = false
				}
			}
		}).
		OnClick(func() {
			if m.pressed {
				m.pressed = false
				return
			}
			m.show(c, left())
		}).
		Style(menuButton, s.Dynamic(func() s.Attr {
			if m.open.Get() {
				return s.Of(s.Left(left()), s.Background(s.Palette.Text.Alpha(0.06)))
			}
			return s.Left(left())
		})).
		Draw(func(p *ui.Painter, r ui.Rect) {
			x, y := r.X+(r.W-12)/2, r.Y+r.H/2
			for _, dy := range []float32{-4, 0, 4} {
				p.Fill(ui.Rect{X: x, Y: y + dy, W: 12, H: 1}, s.Palette.TextMuted, 0)
			}
		})
}
