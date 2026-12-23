package main

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestFormatMenu(t *testing.T) {
	onMain(func() {
		var labels []string
		for _, it := range mygo.App.Menu().Items() {
			if it.Role == mygo.RoleFormatMenu {
				for _, x := range it.Submenu {
					labels = append(labels, x.Label+" "+x.Accelerator)
				}
			}
		}
		if len(labels) != 6 || labels[5] != "插入图片… " || labels[0] != "粗体 CmdOrCtrl+B" || labels[1] != "斜体 CmdOrCtrl+I" {
			t.Errorf("the Format menu has %q", labels)
		}
	})
}

// The keys and the menu's commands make the text selected bold and italic, an
// edit of the file, but do nothing in the finder's field.
func TestEmphasis(t *testing.T) {
	finding(t, "那是灯火", func(tt *ui.Tester, v *view, edits *int) {
		is := func(want string, n int) {
			t.Helper()
			if got := v.doc.Text(); got != want || *edits != n {
				t.Errorf("the text is %q after %d edits, want %q after %d", got, *edits, want, n)
			}
		}
		v.doc.SetSelection(2, 4)
		tt.Key(ui.Cmd, ui.KeyB)
		is("那是**灯火**", 1)
		tt.Command("italic")
		is("那是***灯火***", 2)
		tt.Key(ui.Cmd, ui.KeyI)
		tt.Command("bold")
		is("那是灯火", 4)
		v.find.show(false)
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyB)
		tt.Command("bold")
		is("那是灯火", 4)
	})
}
