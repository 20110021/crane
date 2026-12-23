package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

// edited counts the edits a view tells its file of.
type edited struct {
	noFile
	n *int
}

func (e edited) Changed() { *e.n++ }

// finding runs fn with a page of text.
func finding(t *testing.T, text string, fn func(tt *ui.Tester, v *view, edits *int)) {
	t.Helper()
	onMain(func() {
		n := 0
		v := newView(edited{n: &n}, livemd.NewDocument(text), mygo.DocumentState{Name: "夜航.md"}, textSize{16, 40})
		tt := ui.NewTester(v.build, 860, 680)
		defer tt.Close()
		tt.Advance(time.Second)
		fn(tt, v, &n)
	})
}

func click1(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Errorf("%s: %v", name, err)
	}
	tt.Frame()
}

func TestFind(t *testing.T) {
	finding(t, "灯火 一\n灯火 二\n灯火 三", func(tt *ui.Tester, v *view, edits *int) {
		at := func(status string, caret int) {
			t.Helper()
			tt.Frame()
			if _, c := v.doc.Selection(); !tt.HasExactText(status) || c != caret {
				t.Errorf("caret %d and texts %q, want %d and %q", c, tt.Texts(), caret, status)
			}
		}
		if tt.HasText("替换") {
			t.Error("the panel shows unasked")
		}
		v.find.show(false)
		tt.Advance(time.Second)
		if tt.HasText("全部替换") || !tt.Focused("查找") {
			t.Error("finding does not start in its field alone")
		}
		tt.Type("灯火")
		at("1/3", 2)
		tt.Key(0, ui.KeyEnter)
		at("2/3", 7)
		tt.Key(ui.Shift, ui.KeyEnter)
		at("1/3", 2)
		click1(t, tt, "上一个")
		at("3/3", 12)
		click1(t, tt, "下一个")
		at("1/3", 2)
		v.find.show(false) // the field again, what it has selected
		tt.Frame()
		tt.Key(0, ui.KeyRight)
		tt.Type("无")
		at("无匹配项", 0)
		tt.Key(0, ui.KeyBackspace)
		at("1/3", 2)
		if *edits != 0 {
			t.Error("finding is an edit")
		}
		// Closed, the editor has the focus and the match.
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if tt.HasExactText("1/3") || !tt.Focused("Markdown 编辑器") {
			t.Error("Escape leaves the panel")
		}
		v.find.step(1)
		if _, c := v.doc.Selection(); c != 7 {
			t.Errorf("find next with the panel closed goes to %d", c)
		}
		// Opened with a selection it looks for that, and typing replaces it.
		v.doc.SetSelection(3, 4)
		v.find.show(false)
		at("1/1", 4)
		tt.Type("二")
		at("1/1", 9)
		if err := tt.Focus("Markdown 编辑器"); err != nil {
			t.Error(err)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if tt.HasExactText("1/1") {
			t.Error("Escape in the text leaves the panel")
		}
	})
}

func TestFindReplace(t *testing.T) {
	const text = "灯火 一\n灯火 二\n灯火 三"
	finding(t, text, func(tt *ui.Tester, v *view, edits *int) {
		v.find.show(true)
		tt.Advance(time.Second)
		tt.Type("灯火")
		if err := tt.Focus("替换为"); err != nil {
			t.Error(err)
		}
		tt.Type("星光")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if got := v.doc.Text(); got != "星光 一\n灯火 二\n灯火 三" || !tt.HasExactText("1/2") || *edits != 1 {
			t.Errorf("replaced to %q with %q, %d edits", got, tt.Texts(), *edits)
		}
		click1(t, tt, "全部替换")
		if got := v.doc.Text(); got != strings.ReplaceAll(text, "灯火", "星光") || !tt.HasExactText("已替换 2 处") || *edits != 2 {
			t.Errorf("all replaced to %q with %q, %d edits", got, tt.Texts(), *edits)
		}
		v.doc.Undo()
		tt.Frame()
		if !tt.HasExactText("1/2") {
			t.Errorf("undone, it says %q", tt.Texts())
		}
		click1(t, tt, "隐藏替换")
		tt.Advance(time.Second)
		if tt.HasText("全部替换") {
			t.Error("the row of replacing stays")
		}
		click1(t, tt, "显示替换")
		if !tt.HasText("全部替换") {
			t.Error("the row of replacing does not come")
		}
	})
}

func TestFindMenu(t *testing.T) {
	d, _ := open(t, "灯火 灯火")
	click(t, d, "find-replace")
	onMain(func() {}) // the window's update
	onMain(func() {
		f := sheets[d.Window()].find
		if !f.open.Get() || !f.replacing.Get() {
			t.Error("the menu does not open the panel")
		}
		f.query.Set("灯火")
		f.search.SetQuery("灯火")
	})
	click(t, d, "find-next")
	onMain(func() {})
	onMain(func() {
		if got := sheets[d.Window()].find.search.Position(); got != 2 {
			t.Errorf("find next goes to %d", got)
		}
		var labels []string
		for _, it := range mygo.App.Menu().Items() {
			if it.Role == mygo.RoleEditMenu {
				for _, x := range it.Submenu {
					labels = append(labels, x.Label)
				}
			}
		}
		if len(labels) < 8 || slices.Index(labels, "查找") < 0 {
			t.Errorf("the Edit menu has %q", labels)
		}
		t.Logf("%q", labels)
	})
}

// The panel is as large as the editor takes it to be, and the text makes way
// for a match under it.
func TestFindCover(t *testing.T) {
	finding(t, strings.Repeat("字", 36)+"灯火\n二", func(tt *ui.Tester, v *view, _ *int) {
		for _, replacing := range []bool{false, true} {
			v.find.show(replacing)
			tt.Advance(time.Second)
			w, h := v.find.cover()
			p, ok := tt.AccessByRole(ui.RoleGroup, "查找")
			if b := p.Bounds; !ok || b.X != 860-w || b.Y+b.H != titleBarHeight+h {
				t.Errorf("the panel is at %+v, want it %v from the right and down to %v", b, w, titleBarHeight+h)
			}
		}
		if w, h := func() (float32, float32) { v.find.close(); return v.find.cover() }(); w != 0 || h != 0 {
			t.Errorf("closed, it covers %v by %v", w, h)
		}
	})
}
