package main

import (
	"sync"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// file is what a window does with its file: a *mygo.Document, or a test's.
type file interface {
	Changed()
	Revert() error
	SaveAnyway() error
	Save() error
	State() mygo.DocumentState
}

// view is what a window shows: the editor of a document, and a notice when
// its file needs the user to decide.
type view struct {
	file  file
	doc   *livemd.Document
	state *ui.Signal[mygo.DocumentState]
	size  *ui.Signal[textSize]
	find  *finder
	count *counter
	menus *menus
	// chrome is what is around the text.
	chrome *chrome
	// viewport is what the window shows of the document.
	viewport *livemd.Viewport
	// source is whether the window shows the source of its Markdown, and
	// readOnly whether the page cannot be changed in it.
	source, readOnly *ui.Signal[bool]
	// context is the window's, for other goroutines.
	context *ui.Context
	// message is what the page says for a while, and unsay stops the timer
	// that ends it.
	message *ui.Signal[string]
	unsay   func()
	// update is the newer version the page tells of, or none, and asking
	// says that the user asked for one.
	update *ui.Signal[version]
	asking bool
	// inserting is held while pictures are being inserted.
	inserting sync.Mutex
}

func newView(file file, doc *livemd.Document, state mygo.DocumentState, size textSize) *view {
	v := &view{file: file, doc: doc, state: ui.NewSignal(state), size: ui.NewSignal(size), count: newCounter(doc), menus: newMenus(), chrome: newChrome(), viewport: livemd.NewViewport(0, 0), source: ui.NewSignal(false), readOnly: ui.NewSignal(false), message: ui.NewSignal(""), update: ui.NewSignal(version{})}
	v.find = newFinder(doc, file.Changed, v.readOnly)
	return v
}

// goTo has the page open where the user left it.
func (v *view) goTo(at place) {
	v.doc.SetSelection(at.Caret, at.Caret)
	v.viewport = livemd.NewViewport(at.Top, at.Above)
}

// place is where the user is in the page.
func (v *view) place() place {
	_, caret := v.doc.Selection()
	top, above := v.viewport.Top()
	return place{caret, top, above}
}

var (
	paper  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	writer = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0))
	// notice floats over the page's bottom right corner.
	notice = s.Of(
		s.Position(s.Absolute), s.Right(16), s.Bottom(16), s.Width(300),
		s.Direction(s.Vertical), s.Gap(12), s.Padding(14, 12, 12, 16),
		s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.12)}),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseInOut}}),
		s.Enter(s.Opacity(0), s.Translate(0, 8)), s.Exit(s.Opacity(0)),
	)
	choices = s.Of(s.Width(s.Fill), s.Justify(s.End), s.Gap(4))
	button  = s.Of(s.Height(28), s.Padding(0, 12), s.FontSize(13))
	// quiet is a button beside the one that matters.
	quiet = s.Of(button, s.BorderWidth(0), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfacePressed)))
	name  = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
)

// tag is what the title bar says of the file, beside its name.
var tag = s.Of(
	s.Width(tagWidth), s.NoShrink(true), s.Justify(s.End), s.FontSize(12), s.TextColor(s.Palette.TextMuted.Alpha(0.7)),
	ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseInOut}}),
	s.Enter(s.Opacity(0)),
)

const tagWidth = 34

// nameRoom is the room the name of the file has before it leaves the
// middle.
const nameRoom = 140

// titleBarHeight is the height of the title bar the page draws.
const titleBarHeight = 44

// headings are quiet: near the text in size, and no heavier than bold text.
var headings = [6]livemd.HeadingStyle{
	{Size: 1.5, Weight: 600, LineHeight: 1.4, Top: 0.6},
	{Size: 1.25, Weight: 600, LineHeight: 1.45, Top: 0.5},
	{Size: 1.125, Weight: 600, LineHeight: 1.5, Top: 0.4},
	{Size: 1, Weight: 600, Top: 0.3},
	{Size: 1, Weight: 600, Top: 0.2},
	{Size: 1, Weight: 600, Top: 0.2},
}

func (v *view) build() {
	followTheme()
	v.context = ui.Current()
	v.followChrome()
	v.takeFiles(ui.Column()).Style(paper).Children(func() {
		v.titleBar()
		v.find.editor = livemd.Editor(v.doc, livemd.Options{
			FontSizeFunc:  func() float32 { return v.size.Get().font },
			LineCharsFunc: func() int { return v.size.Get().chars },
			LineHeight:    1.8, PaddingX: 32, PaddingY: 32,
			RoomAbove: 2, RoomBelow: 5,
			Theme:        livemd.Theme{Headings: headings, StrongWeight: 600},
			Search:       v.find.search,
			Viewport:     v.viewport,
			SourceFunc:   v.source.Get,
			ReadOnlyFunc: v.readOnly.Get,
			CoverFunc:    v.find.cover,
			ImageDirFunc: v.pictureDir, ImageErrorFunc: pictureError,
			OnImages: v.insertPictures,
			OnLink:   v.openLink, LinkMenu: v.linkMenu,
			OnChange: v.file.Changed,
			OnType:   v.writes,
			OnKey: func(key ui.Key, mods ui.Modifiers) bool {
				if key != ui.KeyEscape || mods != 0 || !v.find.open.Peek() {
					return false
				}
				v.find.close()
				return true
			},
		}).Label(func() string {
			if v.doc.Plain() {
				return "文本编辑器"
			}
			return "Markdown 编辑器"
		}).Style(writer)
		v.find.editor.Focus()
		ui.Show(v.find.open.Get, v.find.build)
		ui.Show(func() bool { return v.state.Get().Conflict }, v.conflict)
		ui.Show(func() bool { return v.update.Get() != (version{}) }, v.updateCard)
		ui.Show(func() bool { return v.message.Get() != "" }, v.messageCard)
	})
}

// titleBar is the top of the page, which moves the window: the name of the
// file in the middle, clear of the window's controls, of the menus' button at
// the left and of the count at the right.
func (v *view) titleBar() {
	bar, win := ui.Current().TitleBar(), ui.Current().Size()
	ui.Row().DragWindow().Style(s.Opacity(v.chrome.opacity.Get), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
		b := bar.Get()
		left, right := max(b.Left+b.ControlsLeft, 16), max(b.Right+b.ControlsRight, 16)
		if inWindow {
			left = max(left, b.Left+b.ControlsLeft+menuRoom)
		}
		if v.count.shown.Get() {
			right = b.Right + b.ControlsRight + countRoom
		}
		// The same on both sides, as far as that leaves the name room.
		if room := win.Get().Width - nameRoom; left < right {
			left = max(left, min(right, room-right))
		} else {
			right = max(right, min(left, room-left))
		}
		return s.Of(s.Height(max(b.Height, titleBarHeight)), s.Padding(0, right, 0, left))
	})).Children(func() {
		if inWindow {
			v.menus.build(func() float32 { b := bar.Get(); return b.Left + b.ControlsLeft + menuButtonLeft })
		}
		// As much room on either side, for the name to stay where it is.
		ui.Show(v.readOnly.Get, func() { ui.Row().Style(tag) })
		ui.Text(func() string { return v.state.Get().Name }).Style(name)
		ui.Show(v.readOnly.Get, func() {
			ui.Row().Style(tag).Children(func() { ui.Text("只读").Style(s.MaxLines(1)) })
		})
		ui.Show(v.count.shown.Get, func() {
			v.count.build(func() float32 { b := bar.Get(); return max(b.Right+b.ControlsRight, 10) })
		})
	})
	// The details are where the finder is: one closes as the other opens.
	ui.Watch(v.find.asked.Get, func(int, int) { v.count.open.Set(false) })
	ui.Watch(v.count.open.Get, func(open, _ bool) {
		if open && v.find.open.Peek() {
			v.find.close()
		}
	})
}

// conflict asks which text to keep once another app changed the file while
// the page has changes too.
func (v *view) conflict() {
	ui.Column().Style(notice, raised()).Role(ui.RoleAlert).Children(func() {
		ui.Text("文件已被其他应用程序更改").Style(s.FontSize(13))
		ui.Row().Style(choices).Children(func() {
			ui.Button("还原").Style(quiet).OnClick(func() { go v.file.Revert() })
			ui.PrimaryButton("仍然保存").Style(button).OnClick(func() { go v.file.SaveAnyway() })
		})
	})
}

// noticeHeight is how high a notice with choices is.
const noticeHeight = 84

// raised is the background of what floats over the page: over dark paper
// lighter, over white it is its shadow that raises it.
func raised() s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		if c.Theme().Dark {
			return s.Background(s.Palette.SurfaceHover)
		}
		return s.Background(s.Palette.Surface)
	})
}
