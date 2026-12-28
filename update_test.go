package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
)

// releasing has the versions be what GitHub's feed of them would list, or it
// be out of reach without any, and returns how often it was asked.
func releasing(t *testing.T, versions ...string) *atomic.Int32 {
	t.Helper()
	asked := new(atomic.Int32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.UserAgent() != "Crane" || r.URL.RawQuery != "" || r.Header.Get("Cookie") != "" {
			t.Errorf("it is asked with %v", r.Header)
		}
		if len(versions) == 0 {
			http.Error(w, "", http.StatusBadGateway)
			return
		}
		fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?><feed xmlns="http://www.w3.org/2005/Atom"><link rel="alternate" href="https://github.com/20110021/crane/releases"/>`)
		for _, v := range versions {
			fmt.Fprintf(w, `<entry><link rel="alternate" type="text/html" href="https://github.com/20110021/crane/releases/tag/%s"/><title>Crane</title></entry>`, v)
		}
		fmt.Fprint(w, `</feed>`)
	}))
	onMain(func() {
		was := releasesFeed
		releasesFeed = srv.URL
		t.Cleanup(func() { onMain(func() { releasesFeed = was }); srv.Close() })
	})
	return asked
}

func TestVersions(t *testing.T) {
	for _, bad := range []string{"", "1", "0.1", "0.1.x", "0.1.2.3", "0.1.-2", "v0.1.2", "0.1.2-beta"} {
		if v, ok := parseVersion(bad); ok {
			t.Errorf("%q is %v", bad, v)
		}
	}
	a, _ := parseVersion("0.1.9")
	b, _ := parseVersion("0.1.10")
	if !b.after(a) || a.after(b) || a.after(a) || b.String() != "0.1.10" {
		t.Errorf("%v and %v are in the wrong order", a, b)
	}
}

func TestNewestVersion(t *testing.T) {
	releasing(t, "v0.1.9", "v0.1.10", "nightly", "v0.0.99")
	if v, err := newestVersion(releasesFeed); err != nil || v.String() != "0.1.10" {
		t.Errorf("the newest is %v, %v", v, err)
	}
	releasing(t, "nightly")
	if v, err := newestVersion(releasesFeed); err == nil {
		t.Errorf("without versions the newest is %v", v)
	}
	releasing(t)
	if v, err := newestVersion(releasesFeed); err == nil {
		t.Errorf("out of reach the newest is %v", v)
	}
}

// updating tells what the window of d says of versions.
func updating(d *mygo.Document[*page]) (offered, said string) {
	onMain(func() {})
	onMain(func() {
		v := sheets[d.Window()].view
		if n := v.update.Peek(); n != (version{}) {
			offered = n.String()
		}
		said = v.message.Peek()
	})
	return offered, said
}

func TestCheckAtStart(t *testing.T) {
	fresh(t)
	d, _ := open(t, "灯火")
	d.Window().CapturePage() // which builds it
	onMain(func() { d.Window().Focus() })
	wait(t, "the focus", func() (ok bool) {
		onMain(func() { ok = mygo.FocusedWindow() == d.Window() })
		return ok
	})
	now := time.Now()
	start := func(this string, at time.Time) {
		t.Helper()
		onMain(func() { checkUpdates(this, at) })
	}
	var saved settings
	look := func() { onMain(func() { saved = *readSettings(prefs().path) }) }

	// Out of reach it says nothing, and the next start asks again.
	asked := releasing(t)
	start("0.1.1", now)
	wait(t, "the request", func() bool { return asked.Load() == 1 })
	if o, s := updating(d); o != "" || s != "" {
		t.Errorf("out of reach it says %q %q", o, s)
	}
	asked = releasing(t, "v0.1.1", "v0.1.0")
	start("0.1.1", now)
	wait(t, "the settings", func() bool { look(); return !saved.UpdateChecked.IsZero() })
	if o, s := updating(d); o != "" || s != "" {
		t.Errorf("up to date it says %q %q", o, s)
	}
	// Once a day.
	asked = releasing(t, "v0.1.2")
	start("0.1.1", now.Add(23*time.Hour))
	start("", now.Add(48*time.Hour)) // not a packaged app
	start("0.1.1", now.Add(25*time.Hour))
	wait(t, "the card", func() bool { o, _ := updating(d); return o == "0.1.2" })
	if n := asked.Load(); n != 1 {
		t.Errorf("it was asked %d times", n)
	}
	wait(t, "the settings", func() bool { look(); return saved.UpdateTold == "0.1.2" })
	// Once for each version.
	onMain(func() { sheets[d.Window()].view.update.Set(version{}) })
	start("0.1.1", now.Add(50*time.Hour))
	wait(t, "the settings", func() bool { look(); return saved.UpdateChecked.After(now.Add(49 * time.Hour)) })
	if o, _ := updating(d); o != "" {
		t.Errorf("it tells of %s again", o)
	}
	releasing(t, "v0.1.3", "v0.1.2")
	start("0.1.1", now.Add(75*time.Hour))
	wait(t, "the next card", func() bool { o, _ := updating(d); return o == "0.1.3" })
}

func TestCheckForUpdates(t *testing.T) {
	fresh(t)
	d, _ := open(t, "灯火")
	d.Window().CapturePage()
	var it *mygo.MenuItem
	onMain(func() {
		d.Window().Focus()
		it = mygo.App.Menu().ItemByID(updatesID)
	})
	if it == nil || it.Label != "检查更新…" || !it.IsEnabled() {
		t.Fatalf("the item is %+v", it)
	}
	releasing(t)
	click(t, d, updatesID)
	wait(t, "the failure", func() bool { _, s := updating(d); return s == "无法检查更新" })
	releasing(t, "v0.0.0")
	click(t, d, updatesID)
	wait(t, "the answer", func() bool { _, s := updating(d); return s == "已是最新版本" })
	onMain(func() { prefs().setUpdateTold("0.1.2") }) // ignored before
	releasing(t, "v0.1.2")
	click(t, d, updatesID)
	wait(t, "the card", func() bool { o, _ := updating(d); return o == "0.1.2" })
}

func TestUpdatesItemPlace(t *testing.T) {
	onMain(func() {
		labels := func(m *mygo.MenuItem) (all []string) {
			for _, it := range m.Submenu {
				all = append(all, it.Label)
			}
			return all
		}
		app, file := labels(withUpdates(mygo.RoleAppMenu)), labels(withUpdates(mygo.RoleFileMenu))
		if slices.Index(app, "检查更新…") != 1 {
			t.Errorf("the app's menu has %q", app)
		}
		if i := slices.Index(file, "检查更新…"); i != len(file)-3 {
			t.Errorf("the File menu has %q", file)
		}
		if n := strings.Count(strings.Join(labels(fileMenu()), " "), "检查更新…"); runtime.GOOS == "darwin" && n != 0 {
			t.Errorf("the File menu of a Mac has %d", n)
		}
	})
}

func TestUpdateCard(t *testing.T) {
	apptest.Reset()
	finding(t, "# 夜航\n\n船离岸的时候，灯火还没有熄。", func(tt *ui.Tester, v *view, edits *int) {
		n, shown := version{0, 1, 2}, 0
		offer := func() { v.offerUpdate(n, func() { shown++ }); tt.Frame() }
		// Not while the user types.
		tt.Type("海")
		offer()
		tt.Advance(time.Second)
		tt.Type("风")
		tt.Advance(1500 * time.Millisecond)
		if tt.HasText("有新版本") || shown != 0 {
			t.Error("it comes as the user types")
		}
		tt.Advance(time.Second)
		if !tt.HasExactText("有新版本 0.1.2") || shown != 1 || !tt.Focused("Markdown 编辑器") {
			t.Fatalf("it has %q, shown %d times", tt.Texts(), shown)
		}
		tt.Type("吹") // goes to the text, not to the card
		if *edits != 3 || !tt.HasText("有新版本") {
			t.Errorf("%d edits, texts %q", *edits, tt.Texts())
		}
		// Messages and the notice of a conflict are clear of it.
		tt.Advance(time.Second)
		v.say("已是最新版本")
		s := v.state.Peek()
		s.Conflict = true
		v.state.Set(s)
		tt.Advance(time.Second)
		card, _ := tt.Find("有新版本 0.1.2")
		message, _ := tt.Find("已是最新版本")
		conflict, _ := tt.Find("文件已被其他应用程序更改")
		if card.Y+60 > conflict.Y || message.Y+30 > card.Y {
			t.Errorf("they are at %v, %v and %v", message.Y, card.Y, conflict.Y)
		}
		s.Conflict = false
		v.state.Set(s)
		tt.Advance(10 * time.Second)
		if !tt.HasText("有新版本") {
			t.Error("it goes by itself")
		}
		click1(t, tt, "忽略")
		tt.Advance(time.Second)
		if tt.HasText("有新版本") || !tt.Focused("Markdown 编辑器") || len(apptest.OpenedURLs()) != 0 {
			t.Errorf("ignored, it has %q", tt.Texts())
		}
		offer()
		tt.Advance(time.Second)
		click1(t, tt, "前往下载")
		tt.Advance(time.Second)
		if tt.HasText("有新版本") || !tt.Focused("Markdown 编辑器") {
			t.Errorf("followed, it has %q", tt.Texts())
		}
	})
	wait(t, "the page", func() bool {
		return slices.Equal(apptest.OpenedURLs(), []string{"https://github.com/20110021/crane/releases/tag/v0.1.2"})
	})
}
