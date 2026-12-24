package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// As the user writes, what is around the text fades away: the title bar's
// name and count, and the window's controls. It stays away while they stop to
// think, and is back once they move the pointer, which is how they reach for
// it. The text does not move.

const (
	// writingFor is how long the user has written, and writingKeys how many
	// keys, before it fades, and writingPause the pause that starts anew.
	writingFor   = time.Second
	writingKeys  = 5
	writingPause = 2 * time.Second
	// chromeGoes is how long it takes to fade, and chromeComes to be back.
	chromeGoes  = 600 * time.Millisecond
	chromeComes = 180 * time.Millisecond
	// chromeReach is how far the pointer moves for it: a desk shakes.
	chromeReach = 3
)

// chrome is what is around the text of a window.
type chrome struct {
	shown *ui.Signal[bool]
	// began and last are when the user began to write, and wrote last, and
	// keys how much since. pointer is where the pointer was as it faded.
	began, last time.Time
	keys        int
	pointer     ui.Point
	// opacity is how much of it shows, and controls, if set, shows as much
	// of the window's controls.
	opacity  *ui.Animated
	controls func(opacity float32)
}

func newChrome() *chrome { return &chrome{shown: ui.NewSignal(true)} }

// show has it back at once, and the user begin anew.
func (c *chrome) show() {
	c.keys = 0
	c.shown.Set(true)
}

// writes notes that the user types, which has what is around the text go
// after a while, unless they are at something there.
func (v *view) writes() {
	c, now := v.chrome, v.context.Now()
	if v.find.open.Peek() || v.count.open.Peek() {
		c.keys = 0
		return
	}
	if c.keys == 0 || now.Sub(c.last) > writingPause {
		c.began, c.keys = now, 0
	}
	c.last = now
	c.keys++
	if c.shown.Peek() && c.keys >= writingKeys && now.Sub(c.began) >= writingFor {
		c.pointer = v.context.Pointer().Peek()
		c.shown.Set(false)
	}
}

// followChrome has what is around the text come back when the user looks for
// it, or it has something to say.
func (v *view) followChrome() {
	c := v.chrome
	ui.Watch(v.context.Pointer().Get, func(p, _ ui.Point) {
		if dx, dy := p.X-c.pointer.X, p.Y-c.pointer.Y; !c.shown.Peek() && dx*dx+dy*dy > chromeReach*chromeReach {
			c.show()
		}
	})
	for _, changes := range []func() bool{v.context.WindowActive().Get, v.find.open.Get, v.count.open.Get, v.count.shown.Get, v.readOnly.Get} {
		ui.Watch(changes, func(bool, bool) { c.show() })
	}
	c.opacity = ui.NewAnimated(1, ui.Animation{})
	ui.Watch(c.shown.Get, func(shown, _ bool) {
		to, a := float32(0), ui.Animation{Duration: chromeGoes, Ease: ui.EaseInOut, NonMotion: true}
		if shown {
			to, a.Duration = 1, chromeComes
		}
		c.opacity.Animate(to, a)
	})
	ui.Watch(c.opacity.Get, func(v, _ float32) {
		if c.controls != nil {
			c.controls(v)
		}
	})
}
