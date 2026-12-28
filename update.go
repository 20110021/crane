package main

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/netproxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Crane asks GitHub for the versions there are as it starts, once a day at
// most, and as the user chooses to. It sends nothing but the request, and
// downloads nothing: the user does, from the page of the version.

// releasesPage is where the versions of Crane are.
const releasesPage = "https://github.com/20110021/crane/releases"

// releasesFeed lists them. GitHub's API leaves previews out of the latest
// version, and answers a network only so many times an hour.
var releasesFeed = releasesPage + ".atom"

const (
	updateEvery = 24 * time.Hour
	updateWait  = 15 * time.Second
	// updatePause is how long the user has not typed before a card comes that
	// they did not ask for.
	updatePause = 2 * time.Second
)

// version is a version of Crane: 0.1.2.
type version [3]int

func parseVersion(text string) (v version, ok bool) {
	parts := strings.Split(text, ".")
	if len(parts) != len(v) {
		return version{}, false
	}
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 31)
		if err != nil {
			return version{}, false
		}
		v[i] = int(n)
	}
	return v, true
}

func (v version) String() string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }

func (v version) after(w version) bool { return slices.Compare(v[:], w[:]) > 0 }

// newestVersion asks the feed at url for the newest version there is.
func newestVersion(url string) (newest version, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), updateWait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return newest, err
	}
	req.Header.Set("User-Agent", "Crane")
	// Through the system's proxy, as a browser does.
	t := netproxy.Transport()
	defer t.CloseIdleConnections()
	res, err := (&http.Client{Transport: t}).Do(req)
	if err != nil {
		return newest, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return newest, errors.New(res.Status)
	}
	var feed struct {
		Entries []struct {
			Link struct {
				Href string `xml:"href,attr"`
			} `xml:"link"`
		} `xml:"entry"`
	}
	if err := xml.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&feed); err != nil {
		return newest, err
	}
	found := false
	for _, e := range feed.Entries {
		if v, ok := parseVersion(strings.TrimPrefix(path.Base(e.Link.Href), "v")); ok {
			found = true
			if v.after(newest) {
				newest = v
			}
		}
	}
	if !found {
		return newest, errors.New("no versions")
	}
	return newest, nil
}

// checkUpdates asks for the newest version as the app starts, unless it did
// within a day, and has the window in front say so if it is newer than this
// one. It does so once for each version, and says nothing if it cannot ask.
// Call it on the main thread, once the app is ready.
func checkUpdates(current string, now time.Time) {
	this, ok := parseVersion(current)
	if since := now.Sub(prefs().UpdateChecked); !ok || since >= 0 && since < updateEvery {
		return
	}
	url := releasesFeed
	go func() {
		newest, err := newestVersion(url)
		if err != nil {
			return
		}
		mygo.App.WhenReady(func() {
			told, _ := parseVersion(prefs().UpdateTold)
			if !newest.after(this) || !newest.after(told) {
				prefs().setUpdateChecked(now)
				return
			}
			sh := sheets[mygo.FocusedWindow()]
			for _, other := range sheets {
				if sh == nil {
					sh = other
				}
			}
			if sh == nil {
				return // the next start asks again
			}
			sh.win.Update(func() {
				sh.view.offerUpdate(newest, func() {
					prefs().setUpdateTold(newest.String())
					prefs().setUpdateChecked(now)
				})
			})
		})
	}()
}

// offerUpdate shows that there is version n once the user stops typing, and
// runs shown as it does.
func (v *view) offerUpdate(n version, shown func()) {
	if since := v.context.Now().Sub(v.chrome.last); since >= 0 && since < updatePause {
		v.context.After(updatePause-since, func() { v.offerUpdate(n, shown) })
		return
	}
	v.update.Set(n)
	shown()
}

// askUpdate asks for the newest version as the user chose to, and says what
// it is in any case.
func (v *view) askUpdate(current string) {
	if v.asking {
		return
	}
	v.asking = true
	c, url := v.context, releasesFeed
	this, _ := parseVersion(current)
	go func() {
		newest, err := newestVersion(url)
		c.Post(func() {
			v.asking = false
			switch {
			case err != nil:
				v.say("无法检查更新")
			case newest.after(this):
				v.update.Set(newest)
				prefs().setUpdateTold(newest.String())
			default:
				v.say("已是最新版本")
			}
		})
	}()
}

// updateCard says that there is a newer version, until the user answers.
func (v *view) updateCard() {
	n := ui.Untrack(v.update.Get)
	done := func() {
		v.update.Set(version{})
		v.find.editor.Focus()
	}
	ui.Column().Style(notice, raised(), s.Dynamic(func() s.Attr {
		if v.state.Get().Conflict {
			return s.Bottom(16 + noticeHeight + 8)
		}
		return s.Bottom(16)
	})).Role(ui.RoleAlert).Children(func() {
		ui.Text(func() string {
			if m := v.update.Get(); m != (version{}) {
				n = m // and on as it goes
			}
			return "有新版本 " + n.String()
		}).Style(s.FontSize(13))
		ui.Row().Style(choices).Children(func() {
			ui.Button("忽略").Style(quiet).OnClick(done)
			ui.PrimaryButton("前往下载").Style(button).OnClick(func() {
				v.openLink(releasesPage + "/tag/v" + n.String())
				done()
			})
		})
	})
}

const updatesID = "check-updates"

// updatesItem is the item of the menus that asks for a newer version.
func updatesItem() *mygo.MenuItem {
	return &mygo.MenuItem{ID: updatesID, Label: "检查更新…", Click: func(_ *mygo.MenuItem, win *mygo.Window) {
		if sh := sheets[win]; sh != nil {
			win.Update(func() { sh.view.askUpdate(mygo.App.Version()) })
		}
	}}
}

// withUpdates returns the menu of role with its usual items and that one:
// below About in the app's menu, and above Quit in the File menu.
func withUpdates(role mygo.MenuRole) *mygo.MenuItem {
	menu := &mygo.MenuItem{Role: role}
	mygo.NewMenu([]*mygo.MenuItem{menu}) // gives it the usual items
	if role == mygo.RoleAppMenu {
		menu.Submenu = slices.Insert(menu.Submenu, 1, updatesItem())
	} else {
		menu.Submenu = slices.Insert(menu.Submenu, len(menu.Submenu)-1, updatesItem(), mygo.Separator())
	}
	return menu
}

// fileMenu is the File menu, which has the item where there is no menu of the
// app.
func fileMenu() *mygo.MenuItem {
	if runtime.GOOS == "darwin" {
		return &mygo.MenuItem{Role: mygo.RoleFileMenu}
	}
	return withUpdates(mygo.RoleFileMenu)
}
