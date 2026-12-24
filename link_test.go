package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/livemd"
)

func TestLinkedFile(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "第 三章.md"), "")
	write(t, filepath.Join(dir, "a#b.TXT"), "")
	write(t, filepath.Join(dir, "run.sh"), "")
	if err := os.Mkdir(filepath.Join(dir, "dir.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ address, want string }{
		{"第 三章.md", "第 三章.md"},
		{"第%20三章.md#开头", "第 三章.md"},
		{"./第%20三章.md", "第 三章.md"},
		{"a#b.TXT", "a#b.TXT"},
		{filepath.Join(dir, "第 三章.md"), "第 三章.md"},
		{"file:///" + strings.TrimPrefix(filepath.ToSlash(dir), "/") + "/第%20三章.md", "第 三章.md"},
		{"none.md", ""}, {"run.sh", ""}, {"dir.md", ""}, {"#开头", ""}, {"", ""}, {"//server/a.md", ""},
	} {
		got, err := linkedFile(dir, c.address)
		want := ""
		if c.want != "" {
			want = filepath.Join(dir, c.want)
		}
		if (err == nil) != (want != "") || err == nil && got != want {
			t.Errorf("%q is %q, %v; want %q", c.address, got, err, want)
		}
	}
	if _, err := linkedFile("", "第 三章.md"); err == nil {
		t.Error("a page without a file finds one")
	}
}

func TestOpenLink(t *testing.T) {
	fresh(t)
	d, path := open(t, "见[网页](https://example.com/a)")
	other := filepath.Join(filepath.Dir(path), "b.md")
	write(t, other, "另一页")
	at := func(address, what string, done func(tt *ui.Tester, v *view) bool) {
		t.Helper()
		inserting(t, d, func(tt *ui.Tester, v *view) { tt.Frame(); v.openLink(address) }, done)
	}
	refused := func(tt *ui.Tester, _ *view) bool { return tt.HasText("无法打开链接") }
	at("https://example.com/a", "a page", func(*ui.Tester, *view) bool {
		return slices.Equal(apptest.OpenedURLs(), []string{"https://example.com/a"})
	})
	at("mailto:a@b.com", "mail", func(*ui.Tester, *view) bool { return len(apptest.OpenedURLs()) == 2 })
	var o *mygo.Document[*page]
	at("b.md#x", "a file", func(*ui.Tester, *view) bool {
		for _, x := range files.Documents() {
			if x.State().Path == other {
				o = x
			}
		}
		return o != nil && o.Window() != nil
	})
	destroy(o)
	at("c.md", "no file", refused)
	at("javascript:alert(1)", "a script", refused)
	at("x-app://do", "another app", refused)
	if n := len(apptest.OpenedURLs()); n != 2 {
		t.Errorf("%d are opened", n)
	}
}

// Cmd and a click open a link, and so does the menu.
func TestLinkInPage(t *testing.T) {
	fresh(t)
	apptest.Reset()
	onMain(func() {
		v := newView(noFile{}, livemd.NewDocument("[网页很长很长很长](https://example.com/a)\n\n尾"), mygo.DocumentState{Name: "a.md"}, textSize{16, 0})
		v.doc.SetSelection(v.doc.Len(), v.doc.Len())
		tt := ui.NewTester(v.build, 860, 680)
		defer tt.Close()
		tt.Frame()
		p := ui.Point{X: 60, Y: titleBarHeight + 32 + 14}
		tt.RightClickAt(p)
		tt.Frame()
		want := []string{"打开链接", "复制链接", "剪切", "复制", "粘贴", "全选"}
		var got []string
		for _, s := range tt.Menu() {
			if s != "" && s != "-" {
				got = append(got, s)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("the menu is %q", tt.Menu())
		}
		if err := tt.ChooseMenuItem("复制链接"); err != nil {
			t.Fatal(err)
		}
		if s := tt.Clipboard(); s != "https://example.com/a" {
			t.Errorf("copied %q", s)
		}
	})
}
