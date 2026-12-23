package main

import (
	"strconv"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// counter shows how long a window's document is, or the text selected in
// it, at the right of the title bar, and more about it once pressed.
type counter struct {
	doc *livemd.Document
	// shown is whether the user wants it, and open shows the details.
	shown, open *ui.Signal[bool]
}

func newCounter(doc *livemd.Document) *counter {
	return &counter{doc: doc, shown: ui.NewSignal(true), open: ui.NewSignal(false)}
}

// setShown shows the count, or hides it and its details.
func (c *counter) setShown(on bool) {
	c.shown.Set(on)
	if !on {
		c.open.Set(false)
	}
}

// count returns how long the text selected is, or all of it without any.
func (c *counter) count() (n livemd.Count, selected bool) {
	a, z := c.doc.Selection()
	if a == z {
		a, z = 0, c.doc.Len()
	} else {
		selected = true
	}
	return c.doc.Count(a, z), selected
}

func (c *counter) label() string {
	n, selected := c.count()
	if selected {
		return "已选 " + grouped(n.Characters) + " 字"
	}
	return grouped(n.Characters) + " 字"
}

// grouped writes n with commas, as 12,345.
func grouped(n int) string {
	d := strconv.Itoa(n)
	for i := len(d) - 3; i > 0; i -= 3 {
		d = d[:i] + "," + d[i:]
	}
	return d
}

// countRoom is the room the name of the file leaves the count, from the edge
// of the window or its controls.
const countRoom = 124

var (
	countButton = s.Of(
		s.Position(s.Absolute), s.Top((titleBarHeight-28)/2), s.Height(28), s.Padding(0, 10), s.Radius(6),
		s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.Text.Alpha(0.06))),
	)
	countPanel = s.Of(
		s.Width(188), s.Direction(s.Vertical), s.Gap(8), s.Padding(12, 14),
		s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.12)}),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseInOut}}),
		s.Enter(s.Opacity(0), s.Translate(0, -6)), s.Exit(s.Opacity(0)),
	)
	countRow = s.Of(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.FontSize(13))
)

// build is the count, right from the window's right edge.
func (c *counter) build(right func() float32) {
	win := ui.Current()
	b := ui.ButtonBase().KeepFocus().Tooltip("字数统计").OnClick(func() { c.open.Set(!c.open.Peek()) }).
		Style(countButton, s.Dynamic(func() s.Attr {
			if c.open.Get() {
				return s.Of(s.Right(right()), s.Background(s.Palette.Text.Alpha(0.06)))
			}
			return s.Right(right())
		})).
		Children(func() { ui.Text(c.label).Style(s.MaxLines(1)) })
	ui.PopoverBase(b, c.open, func(panel ui.Element) {
		panel.KeepFocus().Label("字数统计").Style(countPanel, s.Dynamic(func() s.Attr {
			if win.Theme().Dark {
				return s.Background(s.Palette.SurfaceHover)
			}
			return s.Background(s.Palette.Surface)
		}))
		for _, row := range []struct {
			name string
			n    func(n livemd.Count) int
		}{
			{"字数", func(n livemd.Count) int { return n.Characters }},
			{"不计标点", func(n livemd.Count) int { return n.Characters - n.Punctuation }},
			{"段落", func(n livemd.Count) int { return n.Paragraphs }},
		} {
			ui.Row().Style(countRow).Children(func() {
				ui.Text(row.name).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(func() string { n, _ := c.count(); return grouped(row.n(n)) })
			})
		}
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 10, EdgeMargin: 16})
}

const countItemID = "count"

// countMenu is the item of the View menu that shows the count, in every
// window, or hides it.
func countMenu() *mygo.MenuItem {
	return &mygo.MenuItem{ID: countItemID, Label: "字数统计", Type: mygo.MenuItemCheckbox, Click: func(*mygo.MenuItem, *mygo.Window) {
		on := prefs().HideCount
		prefs().setCount(on)
		for _, sh := range sheets {
			sh.win.Update(func() { sh.count.setShown(on) })
		}
		updateCountMenu()
	}}
}

func updateCountMenu() {
	if it, on := mygo.App.Menu().ItemByID(countItemID), !prefs().HideCount; it.IsChecked() != on {
		it.SetChecked(on)
	}
}
