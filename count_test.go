package main

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

func TestGrouped(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 12345: "12,345", 1234567: "1,234,567"} {
		if got := grouped(n); got != want {
			t.Errorf("%d is %s, want %s", n, got, want)
		}
	}
}

// The count follows the text and the selection, and its details too.
func TestCount(t *testing.T) {
	finding(t, "# 夜航\n　　“走吧。”她说。", func(tt *ui.Tester, v *view, _ *int) {
		says := func(texts ...string) {
			t.Helper()
			tt.Advance(time.Second)
			for _, s := range texts {
				if !tt.HasExactText(s) {
					t.Errorf("%q does not show, only %q", s, tt.Texts())
				}
			}
		}
		says("10 字")
		v.doc.SetSelection(9, 11)
		says("已选 2 字")
		v.doc.SetSelection(0, 0)
		click1(t, tt, "10 字")
		says("字数", "10", "不计标点", "6", "段落", "2")
		// The editor keeps the keyboard, and the details follow it.
		tt.Key(ui.Cmd, ui.KeyDown)
		tt.Type("好")
		says("11 字", "11", "7")
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if tt.HasText("不计标点") || !tt.Focused("Markdown 编辑器") {
			t.Error("Escape leaves the details")
		}
		click1(t, tt, "11 字")
		says("段落")
		click1(t, tt, "11 字")
		tt.Advance(time.Second)
		if tt.HasText("段落") {
			t.Error("a second press leaves the details")
		}
		click1(t, tt, "11 字")
		says("段落")
		tt.ClickAt(ui.Point{X: 300, Y: 400})
		tt.Advance(time.Second)
		if tt.HasText("段落") {
			t.Error("a press elsewhere leaves the details")
		}
		// The finder and the details are in one place.
		v.find.show(false)
		tt.Advance(time.Second)
		click1(t, tt, "11 字")
		says("段落")
		if v.find.open.Peek() {
			t.Error("the finder stays under the details")
		}
		v.find.show(false)
		tt.Advance(time.Second)
		if tt.HasText("段落") || !tt.Focused("查找") {
			t.Error("the details stay under the finder")
		}
	})
}

// The count stays clear of the name and of the window's controls, wherever
// they are, and leaves the title bar all it needs once hidden.
func TestCountPlace(t *testing.T) {
	onMain(func() {
		long := strings.Repeat("很长的文件名", 20) + ".md"
		v := newView(noFile{}, livemd.NewDocument(strings.Repeat("字", 123_456)), mygo.DocumentState{Name: long}, textSize{16, 40})
		v.doc.SetSelection(0, 123_456)
		tt := ui.NewTester(v.build, 420, 320)
		defer tt.Close()
		for _, controls := range []float32{0, 138} {
			tt.SetTitleBar(ui.TitleBar{Height: titleBarHeight, Right: controls})
			tt.Advance(time.Second)
			c, ok := tt.Find("已选 123,456 字")
			n, _ := tt.Find(long)
			if !ok || c.X+c.W > 420-controls-10 || c.H > 20 || n.X+n.W > c.X || n.W < 100 {
				t.Errorf("with controls of %v the count is at %+v, the name at %+v", controls, c, n)
			}
		}
		v.count.open.Set(true)
		tt.Advance(time.Second)
		if r, ok := tt.Find("不计标点"); !ok || r.Y < titleBarHeight {
			t.Errorf("the details are at %+v", r)
		}
		v.count.setShown(false)
		tt.Advance(time.Second)
		if tt.HasText("不计标点") || tt.HasText("已选 123,456 字") {
			t.Error("hidden, the count shows")
		}
	})
}

func TestCountMenu(t *testing.T) {
	fresh(t)
	a, _ := open(t, "一")
	b, _ := open(t, "二")
	for _, want := range []bool{false, true, false} {
		click(t, a, countItemID)
		onMain(func() {}) // the windows' updates
		onMain(func() {
			for _, d := range []*mygo.Document[*page]{a, b} {
				if got := sheets[d.Window()].count.shown.Peek(); got != want {
					t.Errorf("a window shows the count: %v, want %v", got, want)
				}
			}
			if it := mygo.App.Menu().ItemByID(countItemID); it.IsChecked() != want || it.Label != "字数统计" {
				t.Errorf("the item is %q, checked %v, want %v", it.Label, it.IsChecked(), want)
			}
			if got := !readSettings(prefs().path).HideCount; got != want {
				t.Errorf("the settings show it: %v, want %v", got, want)
			}
		})
	}
	c, _ := open(t, "三")
	onMain(func() {
		if sheets[c.Window()].count.shown.Peek() {
			t.Error("a new window shows the count")
		}
	})
}
