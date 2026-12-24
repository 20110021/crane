package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/livemd"
)

// These name the settings a launch of the app by launches has, what it does,
// and the files it opens, one a line.
const (
	launchDir   = "CRANE_TEST_DIR"
	launchDoes  = "CRANE_TEST_DOES"
	launchFiles = "CRANE_TEST_FILES"
)

// launches starts the app in a process of its own, which TestLaunched is all
// of, and returns the files it started with, the one in front last.
func launches(t *testing.T, dir, does string, files ...string) []string {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestLaunched$", "-test.timeout=30s", "-test.v")
	cmd.Env = append(os.Environ(), launchDir+"="+dir, launchDoes+"="+does, launchFiles+"="+strings.Join(files, "\n"))
	out, err := cmd.CombinedOutput()
	var got []string
	started := false
	for line := range strings.Lines(string(out)) {
		if s, ok := strings.CutPrefix(line, "started with "); ok {
			started = true
			if s = strings.TrimSpace(s); s != "nothing" {
				got = append(got, s)
			}
		}
	}
	if !started || err != nil && does == "leaves" {
		t.Fatalf("%s: %v\n%s", does, err, out)
	}
	return got
}

// TestLaunched is the app started by launches.
func TestLaunched(t *testing.T) {
	does := os.Getenv(launchDoes)
	if does == "" {
		t.Skip("not a launch")
	}
	var open []*mygo.Document[*page]
	wait(t, "the first window", func() bool { open = files.Documents(); return len(open) > 0 })
	for n := 0; n != len(open); { // until no more come
		n = len(open)
		time.Sleep(100 * time.Millisecond)
		open = files.Documents()
	}
	for _, d := range open {
		if p := d.Path(); p != "" {
			os.Stdout.WriteString("started with " + p + "\n")
		} else {
			os.Stdout.WriteString("started with nothing\n")
		}
	}
	var opened []*mygo.Document[*page]
	for _, p := range strings.Fields(os.Getenv(launchFiles)) {
		d, err := files.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		opened = append(opened, d)
	}
	switch does {
	case "crashes":
		os.Exit(3)
	case "quits with the first in front":
		onMain(func() { opened[0].Window().Focus() })
	case "closes one, then quits":
		opened[0].Close()
		wait(t, "it to close", func() bool { return opened[0].Window() == nil })
	case "scrolls, then quits":
		onMain(func() { sheets[opened[0].Window()].view.doc.SetSelection(2000, 2000) })
		opened[0].Window().CapturePage()
	case "types, then quits":
		onMain(func() {
			for _, d := range []*mygo.Document[*page]{opened[0], files.New()} {
				d.Content().edit().Replace(0, 0, "新")
				d.Changed()
			}
		})
	case "undoes, then quits":
		edit(opened[0], (*livemd.Document).Undo)
	}
	mygo.App.Quit()
	time.Sleep(time.Second) // which ends the app
}

// The app starts with the files that were open as it quit.
func TestReopens(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	paths := make([]string, 3)
	for i, name := range []string{"a.md", "b.txt", "c.md"} {
		paths[i] = filepath.Join(dir, name)
		write(t, paths[i], strings.Repeat("海风从窗外吹进来。\n", 300))
	}
	a, b, c := paths[0], paths[1], paths[2]
	data := t.TempDir()
	is := func(got []string, want ...string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("started with %q, want %q", got, want)
		}
	}
	is(launches(t, data, "quits", a, b, c))
	is(launches(t, data, "quits with the first in front", a), a, b, c)
	is(launches(t, data, "quits"), b, c, a)
	// Gone, it is left out.
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	is(launches(t, data, "closes one, then quits", c), c, a)
	is(launches(t, data, "scrolls, then quits", a), a)
	if s := readSettings(filepath.Join(data, "settings.json")); s.note(a).Caret != 2000 || s.note(a).Top < 1000 {
		t.Errorf("the settings have %+v", s.Files)
	}
	// Changes not saved yet are, and those of a new page kept.
	is(launches(t, data, "types, then quits", a), a)
	is(launches(t, data, "quits"), a)
	if got := read(t, a); !strings.HasPrefix(got, "新海风") {
		t.Errorf("the file starts with %q", got[:30])
	}
	// What was typed before is undone after.
	is(launches(t, data, "undoes, then quits", a), a)
	if got := read(t, a); !strings.HasPrefix(got, "海风") {
		t.Errorf("undone the file starts with %q", got[:30])
	}
	is(launches(t, data, "quits", a), a)
	// One that ends the app is not opened again.
	is(launches(t, data, "crashes"), a)
	is(launches(t, data, "quits"))
}
