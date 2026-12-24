package main

import (
	"fmt"
	"runtime"
	"slices"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// finder finds text in a window's document and replaces it, in a panel over
// the page's top right corner.
type finder struct {
	search *livemd.Search
	doc    *livemd.Document
	// changed is told that the user replaced something.
	changed func()
	// open shows the panel, and replacing its second row.
	open, replacing *ui.Signal[bool]
	// readOnly says that nothing is to be replaced.
	readOnly    *ui.Signal[bool]
	query, with *ui.Signal[string]
	// asked counts how often the user asked to find, which selects what the
	// field has.
	asked *ui.Signal[int]
	// replaced is how many Replace All replaced, said while the document
	// stays at version.
	replaced *ui.Signal[replaced]
	// editor has the focus once the panel closes.
	editor ui.Element
}

type replaced struct {
	n       int
	version uint64
}

func newFinder(doc *livemd.Document, changed func(), readOnly *ui.Signal[bool]) *finder {
	return &finder{
		search: livemd.NewSearch(doc), doc: doc, changed: changed,
		open: ui.NewSignal(false), replacing: ui.NewSignal(false), readOnly: readOnly,
		query: ui.NewSignal(""), with: ui.NewSignal(""),
		asked: ui.NewSignal(0), replaced: ui.NewSignal(replaced{}),
	}
}

// replaces reports whether the panel's second row shows.
func (f *finder) replaces() bool { return f.replacing.Get() && !f.readOnly.Get() }

// show opens the panel, for replacing too or as it was, searching for the
// text selected if there is any.
func (f *finder) show(replacing bool) {
	if f.search.UseSelection() {
		f.query.Set(f.search.Query())
	}
	if replacing || !f.open.Peek() {
		f.replacing.Set(replacing)
	}
	f.open.Set(true)
	f.search.SetShown(true)
	f.asked.Set(f.asked.Peek() + 1)
}

// close closes the panel. What it is at stays selected in the text.
func (f *finder) close() {
	f.open.Set(false)
	f.search.SetShown(false)
	f.replaced.Set(replaced{})
	if f.editor.Valid() {
		f.editor.Focus()
	}
}

// step goes on by d matches, or opens the panel with nothing to find yet.
func (f *finder) step(d int) {
	if f.query.Peek() == "" {
		f.show(false)
		return
	}
	f.replaced.Set(replaced{})
	f.search.Step(d)
}

func (f *finder) replace() {
	if f.readOnly.Peek() {
		return
	}
	f.replaced.Set(replaced{})
	if f.search.Replace(f.with.Peek()) {
		f.changed()
	}
}

func (f *finder) replaceAll() {
	if f.readOnly.Peek() {
		return
	}
	if n := f.search.ReplaceAll(f.with.Peek()); n > 0 {
		f.changed()
		f.replaced.Set(replaced{n, f.doc.Version()})
	}
}

// status says which match the search is at, of how many.
func (f *finder) status() string {
	if r := f.replaced.Get(); r.n > 0 && r.version == f.doc.Version() {
		return fmt.Sprintf("已替换 %d 处", r.n)
	}
	switch n := f.search.Count(); {
	case f.query.Get() == "":
		return ""
	case n == 0:
		return "无匹配项"
	default:
		return fmt.Sprintf("%d/%d", f.search.Position(), n)
	}
}

// The measures of the panel: from the page's right and the title bar, and of
// its rows.
const (
	panelRight, panelTop, panelWidth = 16, 2, 356
	panelPadding, panelRow, panelGap = 8, 30, 6
)

// cover returns how much of the editor's top right corner the panel is over.
func (f *finder) cover() (w, h float32) {
	if !f.open.Get() {
		return 0, 0
	}
	h = panelTop + 2 + 2*panelPadding + panelRow // and its border
	if f.replaces() {
		h += panelGap + panelRow
	}
	return panelRight + panelWidth, h
}

var (
	findPanel = s.Of(
		s.Position(s.Absolute), s.Right(panelRight), s.Top(titleBarHeight+panelTop), s.Width(panelWidth),
		s.Direction(s.Vertical), s.Gap(panelGap), s.Padding(panelPadding),
		s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.12)}),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseInOut}}),
		s.Enter(s.Opacity(0), s.Translate(0, -6)), s.Exit(s.Opacity(0)),
	)
	findRow   = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(2))
	findField = s.Of(s.Grow(1), s.Width(0), s.Height(panelRow), s.Align(s.Center), s.Gap(8), s.Padding(0, 10), s.Radius(8), s.Background(s.Palette.Text.Alpha(0.06)))
	findInput = s.Of(s.Grow(1), s.Width(0), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent), s.FontSize(13))
	findCount = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.MaxLines(1))
	findIcon  = s.Of(s.Width(28), s.Height(28), s.NoShrink(true), s.Radius(6), s.Hover(s.Background(s.Palette.Text.Alpha(0.06))))
	findWord  = s.Of(quiet, s.Padding(0, 9), s.NoShrink(true))
)

// build is the panel.
func (f *finder) build() {
	c := ui.Current()
	none := func() bool { return f.search.Count() == 0 }
	ui.Column().Style(findPanel, s.Dynamic(func() s.Attr {
		if c.Theme().Dark {
			return s.Background(s.Palette.SurfaceHover)
		}
		return s.Background(s.Palette.Surface)
	})).Role(ui.RoleGroup).Label("查找").Children(func() {
		ui.Row().Style(findRow).Children(func() {
			icon(func() string {
				if f.replaces() {
					return "隐藏替换"
				}
				return "显示替换"
			}, func() []float32 {
				if f.replaces() {
					return chevronDown
				}
				return chevronRight
			}, func() { f.replacing.Set(!f.replacing.Peek()) }).Disabled(f.readOnly.Get)
			ui.Row().Style(findField).Children(func() {
				in := field(f.query, "查找", func(shift bool) {
					if shift {
						f.step(-1)
					} else {
						f.step(1)
					}
				})
				ui.Watch(f.asked.Get, func(int, int) {
					in.SetTextSelection(0, len([]rune(f.query.Peek())))
					in.Focus()
				})
				ui.Text(f.status).Style(findCount).Role(ui.RoleStatus)
			})
			icon(func() string { return "上一个" }, func() []float32 { return chevronUp }, func() { f.step(-1) }).Disabled(none)
			icon(func() string { return "下一个" }, func() []float32 { return chevronDown }, func() { f.step(1) }).Disabled(none)
			icon(func() string { return "关闭" }, func() []float32 { return cross }, f.close)
		})
		ui.Show(f.replaces, func() {
			ui.Row().Style(findRow, s.Padding(0, 0, 0, 30)).Children(func() {
				ui.Row().Style(findField).Children(func() {
					field(f.with, "替换为", func(bool) { f.replace() })
				})
				ui.Button("替换").Style(findWord).OnClick(f.replace).Disabled(none)
				ui.Button("全部替换").Style(findWord).OnClick(f.replaceAll).Disabled(none)
			})
		})
	}).OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && k.Mods == 0 {
			f.close()
			return true
		}
		return false
	})
	ui.Watch(f.query.Get, func(q, _ string) {
		f.replaced.Set(replaced{})
		f.search.SetQuery(q)
	})
}

// field is a field of the panel, whose Enter submits it.
func field(value *ui.Signal[string], name string, submit func(shift bool)) *ui.TextInputElement {
	in := ui.TextInput(value).Placeholder(name).OnTextKey(func(k ui.TextKey) bool {
		if k.Key != ui.KeyEnter || k.Mods&^ui.Shift != 0 {
			return false
		}
		submit(k.Mods == ui.Shift)
		return true
	})
	in.Label(name).Style(findInput).FocusRing(false)
	return in
}

// The icons are lines through points, in twelfths of their box, a line apart
// from the next by a point below 0.
var (
	chevronUp    = []float32{2.5, 7.5, 6, 4, 9.5, 7.5}
	chevronDown  = []float32{2.5, 4.5, 6, 8, 9.5, 4.5}
	chevronRight = []float32{4.5, 2.5, 8, 6, 4.5, 9.5}
	cross        = []float32{2.5, 2.5, 9.5, 9.5, -1, -1, 9.5, 2.5, 2.5, 9.5}
)

// icon is a button of a drawing.
func icon(name func() string, lines func() []float32, click func()) ui.Element {
	return ui.Box().Style(findIcon).Focusable().Role(ui.RoleButton).Label(name).Tooltip(name).OnClick(click).Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X+(r.W-12)/2, r.Y+(r.H-12)/2
		var path ui.Path
		pts, move := lines(), true
		for i := 0; i+1 < len(pts); i += 2 {
			switch {
			case pts[i] < 0:
				move = true
				continue
			case move:
				path.MoveTo(x+pts[i], y+pts[i+1])
			default:
				path.LineTo(x+pts[i], y+pts[i+1])
			}
			move = false
		}
		p.StrokePath(&path, 1.4, s.Palette.TextMuted)
	})
}

const findReplaceID = "find-replace"

// findItems are the items of the Edit menu's Find menu.
var findItems = []struct {
	id, label, mac, other string
	do                    func(f *finder)
}{
	{"find", "查找…", "Cmd+F", "Ctrl+F", func(f *finder) { f.show(false) }},
	{findReplaceID, "查找和替换…", "Alt+Cmd+F", "Ctrl+H", func(f *finder) { f.show(true) }},
	{"find-next", "查找下一个", "Cmd+G", "F3", func(f *finder) { f.step(1) }},
	{"find-previous", "查找上一个", "Shift+Cmd+G", "Shift+F3", func(f *finder) { f.step(-1) }},
}

// editMenu is the usual Edit menu with the Find menu, before what macOS adds
// to it.
func editMenu() *mygo.MenuItem {
	var items []*mygo.MenuItem
	for _, it := range findItems {
		key := it.other
		if runtime.GOOS == "darwin" {
			key = it.mac
		}
		items = append(items, &mygo.MenuItem{ID: it.id, Label: it.label, Accelerator: key, Click: func(_ *mygo.MenuItem, win *mygo.Window) {
			if sh := sheets[win]; sh != nil {
				win.Update(func() { it.do(sh.find) })
			}
		}})
	}
	find := &mygo.MenuItem{Label: "查找", Submenu: items}
	edit := &mygo.MenuItem{Role: mygo.RoleEditMenu}
	mygo.NewMenu([]*mygo.MenuItem{edit}) // gives it the usual items
	at := len(edit.Submenu)
	if runtime.GOOS == "darwin" {
		at-- // before Speech
		edit.Submenu = slices.Insert(edit.Submenu, at, find, readOnlyItem())
	} else {
		edit.Submenu = append(edit.Submenu, mygo.Separator(), find, readOnlyItem())
	}
	return edit
}

func updateFindMenu() {
	menu := mygo.App.Menu()
	sh := sheets[mygo.FocusedWindow()]
	for _, x := range findItems {
		on := sh != nil && (x.id != findReplaceID || !sh.view.readOnly.Peek())
		if it := menu.ItemByID(x.id); it != nil && it.IsEnabled() != on {
			it.SetEnabled(on)
		}
	}
}
