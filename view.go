package main

import (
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
}

// view is what a window shows: the editor of a document, and a notice when
// its file needs the user to decide.
type view struct {
	file  file
	doc   *livemd.Document
	state *ui.Signal[mygo.DocumentState]
	size  *ui.Signal[textSize]
	find  *finder
}

func newView(file file, doc *livemd.Document, state mygo.DocumentState, size textSize) *view {
	return &view{file: file, doc: doc, state: ui.NewSignal(state), size: ui.NewSignal(size), find: newFinder(doc, file.Changed)}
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
	ui.Column().Style(paper).Children(func() {
		v.titleBar()
		v.find.editor = livemd.Editor(v.doc, livemd.Options{
			Label:         "Markdown 编辑器",
			FontSizeFunc:  func() float32 { return v.size.Get().font },
			LineCharsFunc: func() int { return v.size.Get().chars },
			LineHeight:    1.8, PaddingX: 32, PaddingY: 32,
			Theme:     livemd.Theme{Headings: headings, StrongWeight: 600},
			Search:    v.find.search,
			CoverFunc: v.find.cover,
			OnChange:  v.file.Changed,
			OnKey: func(key ui.Key, mods ui.Modifiers) bool {
				if key != ui.KeyEscape || mods != 0 || !v.find.open.Peek() {
					return false
				}
				v.find.close()
				return true
			},
		}).Style(writer)
		v.find.editor.Focus()
		ui.Show(v.find.open.Get, v.find.build)
		ui.Show(func() bool { return v.state.Get().Conflict }, v.conflict)
	})
}

// titleBar is the top of the page, which moves the window: the name of the
// file in the middle, clear of the window's controls.
func (v *view) titleBar() {
	bar := ui.Current().TitleBar()
	ui.Row().DragWindow().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
		b := bar.Get()
		side := max(b.Left+b.ControlsLeft, b.Right+b.ControlsRight, 16)
		return s.Of(s.Height(max(b.Height, titleBarHeight)), s.Padding(0, side))
	})).Children(func() {
		ui.Text(func() string { return v.state.Get().Name }).Style(name)
	})
}

// conflict asks which text to keep once another app changed the file while
// the page has changes too.
func (v *view) conflict() {
	c := ui.Current()
	ui.Column().Style(notice, s.Dynamic(func() s.Attr {
		// Raised over dark paper by being lighter, over white by its shadow.
		if c.Theme().Dark {
			return s.Background(s.Palette.SurfaceHover)
		}
		return s.Background(s.Palette.Surface)
	})).Role(ui.RoleAlert).Children(func() {
		ui.Text("文件已被其他应用程序更改。").Style(s.FontSize(13))
		ui.Row().Style(choices).Children(func() {
			ui.Button("还原").Style(quiet).OnClick(func() { go v.file.Revert() })
			ui.PrimaryButton("仍然保存").Style(button).OnClick(func() { go v.file.SaveAnyway() })
		})
	})
}
