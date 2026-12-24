package main

import (
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

var files *mygo.Documents[*page]

// TestMain runs the tests inside the app, on a desktop with no windows.
func TestMain(m *testing.M) {
	dir := os.Getenv(launchDir) // of a launch that a test makes
	if dir == "" {
		var err error
		if dir, err = os.MkdirTemp("", "crane"); err != nil {
			panic(err)
		}
	}
	mygo.App.SetPath(mygo.PathUserData, dir)
	files = openDocuments()
	keepOpen()
	mygo.App.OnReady(func() { mygo.App.SetLanguages("zh-Hans") }) // as main has it
	mygo.App.OnReady(setMenu)
	code := apptest.Run(m)
	if os.Getenv(launchDir) == "" {
		os.RemoveAll(dir)
	}
	os.Exit(code)
}

// onMain runs fn on the main thread, where documents are edited.
func onMain(fn func()) {
	done := make(chan struct{})
	mygo.App.WhenReady(func() { defer close(done); fn() })
	<-done
}

// open writes text to a new file and opens it.
func open(t *testing.T, text string) (*mygo.Document[*page], string) {
	t.Helper()
	apptest.Reset()
	path := filepath.Join(t.TempDir(), "note.md")
	write(t, path, text)
	d, err := files.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { destroy(d) })
	return d, path
}

// destroy closes d's window, unless the test did.
func destroy(d *mygo.Document[*page]) {
	if w := d.Window(); w != nil {
		onMain(w.Destroy)
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// show has fn use the interface of d's window.
func show(d *mygo.Document[*page], fn func(tt *ui.Tester)) {
	onMain(func() {
		v := newView(d, d.Content().edit(), d.State(), currentSize())
		tt := ui.NewTester(v.build, 860, 680)
		defer tt.Close()
		fn(tt)
	})
}

func wait(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !ok(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("waited for %s", what)
		}
	}
}

// Saving changes what was typed and nothing else: not the byte order mark,
// the line endings or the way the Markdown is written.
func TestSaveKeepsTheRest(t *testing.T) {
	const rest = "标题\r\n===\r\n\r\n* 一\r\n+ 二  \r\n\r\n__粗__ and *斜*\r\n\r\n\r\n"
	d, path := open(t, "\ufeff"+rest)
	if d.IsEdited() {
		t.Error("edited as it opens")
	}
	show(d, func(tt *ui.Tester) { tt.Type("夜航") })
	if !d.IsEdited() {
		t.Error("not edited after typing")
	}
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	if got, want := read(t, path), "\ufeff夜航"+rest; got != want {
		t.Errorf("the file has %q, want %q", got, want)
	}
	if d.IsEdited() {
		t.Error("edited after saving")
	}
}

// Undoing is an edit too, which the file gets.
func TestUndoIsSaved(t *testing.T) {
	d, path := open(t, "原文\n")
	show(d, func(tt *ui.Tester) { tt.Type("新") })
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	show(d, func(tt *ui.Tester) { tt.Key(ui.Cmd, ui.KeyZ) })
	if !d.IsEdited() {
		t.Error("not edited after undoing")
	}
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "原文\n" {
		t.Errorf("the file has %q", got)
	}
}

// An untitled page asks where to go.
func TestSaveUntitled(t *testing.T) {
	apptest.Reset()
	d := files.New()
	defer onMain(d.Window().Destroy)
	show(d, func(tt *ui.Tester) { tt.Type("# 夜航") })
	path := filepath.Join(t.TempDir(), "夜航.md")
	apptest.AnswerSave(path)
	if err := d.Save(); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "# 夜航" {
		t.Errorf("the file has %q", got)
	}
}

// A copy has the text, and goes its own way.
func TestDuplicate(t *testing.T) {
	d, _ := open(t, "原文")
	var c *mygo.Document[*page]
	onMain(func() { c = d.Duplicate() })
	wait(t, "the copy's window", func() bool { return c.Window() != nil })
	defer onMain(c.Window().Destroy)
	show(c, func(tt *ui.Tester) { tt.Type("副本") })
	onMain(func() {
		if a, b := d.Content().source(), c.Content().source(); a != "原文" || b != "副本原文" {
			t.Errorf("the original has %q, the copy %q", a, b)
		}
	})
}

// What another program writes shows, the caret where it was.
func TestReload(t *testing.T) {
	d, path := open(t, "一二三")
	var was any
	onMain(func() { doc := d.Content().edit(); was = doc; doc.SetSelection(2, 2) })
	write(t, path, "一二三四五")
	if err := d.Revert(); err != nil {
		t.Fatal(err)
	}
	wait(t, "the new text", func() (ok bool) {
		onMain(func() { p := d.Content(); ok = p.doc != nil && p.source() == "一二三四五" })
		return ok
	})
	onMain(func() {
		doc := d.Content().doc
		if _, caret := doc.Selection(); any(doc) != was || caret != 2 {
			t.Errorf("another document, or the caret at %d", caret)
		}
	})
	if d.IsEdited() {
		t.Error("edited by reloading")
	}
}

// A file changed by another program while the page has changes too is never
// written over unasked.
func TestConflict(t *testing.T) {
	d, path := open(t, "原文")
	show(d, func(tt *ui.Tester) {
		if tt.HasText("仍然保存") {
			t.Error("the bar shows without a conflict")
		}
		tt.Type("我的")
	})
	write(t, path, "别人改得更长的原文")
	wait(t, "the conflict", d.HasConflict)
	if got := read(t, path); got != "别人改得更长的原文" {
		t.Fatalf("the file has %q", got)
	}
	show(d, func(tt *ui.Tester) {
		if err := tt.Click("仍然保存"); err != nil {
			t.Error(err)
		}
	})
	wait(t, "the save", func() bool { return !d.IsEdited() && !d.HasConflict() })
	if got := read(t, path); got != "我的原文" {
		t.Errorf("the file has %q", got)
	}
}

// A file whose encoding is unknown does not open, as saving would spoil it.
func TestUnknownCharset(t *testing.T) {
	apptest.Reset()
	path := filepath.Join(t.TempDir(), "a.txt")
	write(t, path, "\xd2\xb9\xff\xba")
	if _, err := files.Open(path); !errors.Is(err, errCharset) {
		t.Errorf("opened with %v", err)
	}
}

// The title bar names the file in the middle of the window, however long the
// name is clear of the window's controls, and moves the window while the
// editor keeps the keyboard.
func TestTitleBar(t *testing.T) {
	onMain(func() {
		state := ui.NewSignal(mygo.DocumentState{Name: "夜航.md"})
		v := newView(noFile{}, livemd.NewDocument("正文"), mygo.DocumentState{}, textSize{16, 40})
		v.state = state
		tt := ui.NewTester(v.build, 420, 320)
		defer tt.Close()
		tt.SetTitleBar(ui.TitleBar{Height: titleBarHeight, Left: 76, Bottom: 28, ControlsLeft: 16})
		tt.Frame()
		r, ok := tt.Find("夜航.md")
		if mid := r.X + r.W/2; !ok || mid < 209 || mid > 211 {
			t.Errorf("the name is at %+v, want it in the middle", r)
		}
		long := strings.Repeat("很长的文件名", 20) + ".md"
		state.Set(mygo.DocumentState{Name: long})
		tt.Frame()
		if r, ok := tt.Find(long); !ok || r.X < 92 || r.X+r.W > 420-92 || r.H > titleBarHeight {
			t.Errorf("a long name is at %+v, over the controls", r)
		}
		tt.PressButton(ui.Point{X: 210, Y: 5}, 0, 1)
		tt.ReleaseButton(ui.Point{X: 210, Y: 5}, 0)
		if tt.WindowDrags() != 1 {
			t.Errorf("%d drags of the window after a press on the title bar", tt.WindowDrags())
		}
		tt.Type("新")
		if got := v.doc.Text(); got != "新正文" {
			t.Errorf("the text is %q after typing", got)
		}
	})
}

// The notice of a conflict floats at the bottom right: the page stays where it
// is, and the editor keeps the keyboard.
func TestNotice(t *testing.T) {
	onMain(func() {
		state := ui.NewSignal(mygo.DocumentState{Name: "夜航.md"})
		v := newView(noFile{}, livemd.NewDocument("正文"), mygo.DocumentState{}, textSize{16, 40})
		v.state = state
		tt := ui.NewTester(v.build, 420, 320)
		defer tt.Close()
		was, _ := tt.Find("Markdown 编辑器")
		state.Set(mygo.DocumentState{Name: "夜航.md", Conflict: true})
		tt.Advance(time.Second)
		if now, _ := tt.Find("Markdown 编辑器"); now != was {
			t.Errorf("the editor went from %+v to %+v", was, now)
		}
		for _, label := range []string{"文件已被其他应用程序更改", "还原", "仍然保存"} {
			if r, ok := tt.Find(label); !ok || r.X < 104 || r.X+r.W > 404 || r.Y < 160 || r.Y+r.H > 304 {
				t.Errorf("%s is at %+v, want it at the bottom right", label, r)
			}
		}
		tt.Type("新")
		if got := v.doc.Text(); got != "新正文" {
			t.Errorf("the text is %q after typing", got)
		}
		state.Set(mygo.DocumentState{Name: "夜航.md"})
		tt.Advance(time.Second)
		if tt.HasText("仍然保存") {
			t.Error("the notice stays after the conflict")
		}
	})
}

// noFile is the file of a view that saves nothing.
type noFile struct{}

func (noFile) Changed()                  {}
func (noFile) Revert() error             { return nil }
func (noFile) SaveAnyway() error         { return nil }
func (noFile) Save() error               { return nil }
func (noFile) State() mygo.DocumentState { return mygo.DocumentState{} }

// TestPicture writes how the window looks to the directory CRANE_PICTURES.
func TestPicture(t *testing.T) {
	dir := os.Getenv("CRANE_PICTURES")
	if dir == "" {
		t.Skip("CRANE_PICTURES is not set")
	}
	d, _ := open(t, "# 夜航\n\n"+strings.Repeat("他抬起头，看见**远处的灯火**一点点亮起来，像是有人在*很慢很慢地*说话。", 3)+"\n\n## 试一试\n\n把光标移进这句话里的 `行内代码`，标记会露出来。\n\n- 第一条\n- 第二条\n")
	onMain(func() {
		for _, dark := range []bool{false, true} {
			v := newView(d, d.Content().edit(), mygo.DocumentState{Name: "夜航.md", Conflict: true}, textSize{16, 40})
			tt := ui.NewTester(v.build, 860, 680)
			tt.SetScale(2)
			tt.SetDark(dark)
			tt.Advance(time.Second)
			name := "light.png"
			if dark {
				name = "dark.png"
			}
			f, err := os.Create(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, tt.Image()); err != nil {
				t.Error(err)
			}
			f.Close()
			tt.Close()
		}
	})
}
