//go:build unix || js

package scenelayer

import (
	"image"
	"sync"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/panelsearch"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// chromes are the windows open over each tab's rack, by tab surface.
var chromes sync.Map

// ChromeOpener wraps a front end's rackcanvas chrome opener so a Scene on
// the same tab takes the model's pane from its windows and leaves the
// panel's window over the model.
func ChromeOpener(open func(ts *glterm.TabSurface) rackcanvas.Chrome) func(ts *glterm.TabSurface) rackcanvas.Chrome {
	return func(ts *glterm.TabSurface) rackcanvas.Chrome {
		ch := open(ts)
		if ch == nil {
			return nil
		}
		chromes.Store(ts, ch)
		return chromeClosing{Chrome: ch, ts: ts}
	}
}

// chromeClosing forgets its chrome when it closes.
type chromeClosing struct {
	rackcanvas.Chrome
	ts *glterm.TabSurface
}

// What of a chrome is optional has to be passed on here too.
var (
	_ rackcanvas.SearchField   = chromeClosing{}
	_ rackcanvas.ReactionStrip = chromeClosing{}
	_ rackcanvas.Fronted       = chromeClosing{}
	_ rackcanvas.Floated       = chromeClosing{}
)

// SearchTake is rackcanvas.SearchField's.
func (c chromeClosing) SearchTake(entries []panelsearch.Entry) {
	if f, ok := c.Chrome.(rackcanvas.SearchField); ok {
		f.SearchTake(entries)
	}
}

// ReactionsShow is rackcanvas.ReactionStrip's.
func (c chromeClosing) ReactionsShow(on bool) {
	if s, ok := c.Chrome.(rackcanvas.ReactionStrip); ok {
		s.ReactionsShow(on)
	}
}

// FrontShown is rackcanvas.Fronted's.
func (c chromeClosing) FrontShown() bool {
	f, ok := c.Chrome.(rackcanvas.Fronted)
	return ok && f.FrontShown()
}

// FloatSet is rackcanvas.Floated's.
func (c chromeClosing) FloatSet(floats []rackcanvas.Float) {
	if f, ok := c.Chrome.(rackcanvas.Floated); ok {
		f.FloatSet(floats)
	}
}

func (c chromeClosing) Close() {
	chromes.CompareAndDelete(c.ts, c.Chrome)
	c.Chrome.Close()
}

// chromeOf is the chrome open over ts, or nil.
func chromeOf(ts *glterm.TabSurface) any {
	v, _ := chromes.Load(ts)
	return v
}

// chromeAreas are the model's pane and the panel's window over it on ts,
// in a surface of size, if a chrome is open there.
func chromeAreas(ts *glterm.TabSurface, size image.Point) (scene, panel image.Rectangle, ok bool) {
	v, ok := chromes.Load(ts)
	if !ok {
		return image.Rectangle{}, image.Rectangle{}, false
	}
	scene, panel = v.(rackcanvas.Chrome).Areas(size)
	b := image.Rectangle{Max: size}
	return scene.Intersect(b), panel.Intersect(b), true
}
