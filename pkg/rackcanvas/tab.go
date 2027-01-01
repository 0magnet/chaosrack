//go:build unix || js

package rackcanvas

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/eventloop"
	"github.com/0magnet/chaosrack/pkg/framestats"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// Options are what Run needs besides the rack and its terminal.
type Options struct {
	// Scene draws the model as w x h square pixels, for the pane over the
	// rack; nil leaves the pane out.
	Scene func(w, h int) (*rackpic.Image, error)
	// RefreshEvery is how often the rack's values are read again.
	RefreshEvery time.Duration
	// StatsOutput, when set, is given a line of JSON frame statistics when
	// the rack stops: the frames presented, and the time drawing them took.
	StatsOutput io.Writer
	// ScenePaneSet, when set, is told the model's pane in the tab's pixels
	// each time it moves or resizes, for a front end drawing the model
	// itself over it.
	ScenePaneSet func(pane image.Rectangle)
	// SceneCoversSet, when set, is told the parts of the tab where such a front end is to
	// leave the panel's picture on top, each time they are others.
	SceneCoversSet func(covers []image.Rectangle)
	// SceneTick, when set, has the model drawn once for each value received
	// in place of every sceneGap: a front end that shows the model on the
	// GPU sends one each display frame, so the model moves every frame.
	SceneTick <-chan struct{}
	// Probe, when set, brings questions about the panel (probe.go).
	Probe <-chan ProbeRequest
}

// frameGap is the least time between two frames: about 60 a second.
const frameGap = time.Second / 60

// sceneGap is the least time between two pictures of the model drawn on the
// CPU, which costs too much to draw every frame.
const sceneGap = time.Second / 30

// chromeOpener makes the windows over a tab's rack, for a front end that
// has them (ChromeOpenerSet).
var chromeOpener func(ts *glterm.TabSurface) Chrome

// ChromeOpenerSet is how a front end with windows, the Gio window, gives
// every rack Run draws its chrome. Call it from main before the rack runs.
func ChromeOpenerSet(open func(ts *glterm.TabSurface) Chrome) { chromeOpener = open }

// Surface is what Run draws the rack on: a window's tab
// (glterm.TabSurface) or a canvas of its own (pkg/canvasrack).
type Surface interface {
	Events() <-chan glterm.TabSurfaceEvent
	Done() <-chan struct{}
	// Size is the surface in pixels and how many pixels a point is.
	Size() (image.Point, float32)
	// Present shows img, of which only changed differs from what was shown.
	Present(img *image.RGBA, changed []image.Rectangle)
	KeyReleasesSet(on bool)
	Close()
}

// Run draws the rack on ts, a window's tab taken over (glterm.TabSurfaceOpen)
// or another Surface, until ctx ends (Ctrl+C at the shell), Alt+Q is pressed
// or the surface goes, and then gives the surface back. Only a tab gets the
// chrome's windows (ChromeOpenerSet).
func Run(ctx context.Context, ts Surface, rack controlsurface.Rack, opt Options) error {
	defer ts.Close()
	surf, err := controlsurface.New(rack)
	if err != nil {
		return err
	}
	if opt.RefreshEvery <= 0 {
		opt.RefreshEvery = 50 * time.Millisecond
	}
	c := New(surf, opt.Scene != nil)
	if c.keyPlayer != nil {
		ts.KeyReleasesSet(true) // a note sounds while its key is down
	}
	var chromeEvents <-chan ChromeEvent
	var chromeSync chromeState
	if tab, ok := ts.(*glterm.TabSurface); ok && chromeOpener != nil {
		if ch := chromeOpener(tab); ch != nil {
			defer ch.Close()
			c.chrome, chromeEvents = ch, ch.Events()
			// The page has no tab strip over its rack.
			tab.StripHiddenSet(true)
		}
	}
	scenes := make(chan sceneResult, 1)
	var want sceneWant
	stop := make(chan struct{})
	var drawers sync.WaitGroup
	defer drawers.Wait()
	defer close(stop)
	events := tabEventsArriving(ts.Events(), stop)
	// The time the model and the screens took to draw, for Timing.
	var sceneSpent, screensSpent atomic.Int64
	if opt.Scene != nil {
		drawers.Add(1)
		go func() {
			defer drawers.Done()
			sceneRun(opt.Scene, opt.SceneTick, &want, scenes, stop, &sceneSpent)
		}()
	}
	screens := make(chan map[int]*rackpic.Image, 1)
	var screensWanted screenWant
	if sc, ok := rack.(Screener); ok {
		drawers.Add(1)
		go func() {
			defer drawers.Done()
			screensRun(sc, &screensWanted, screens, stop, &screensSpent)
		}()
	}
	prompter, _ := rack.(Prompter)

	refresh := time.NewTicker(opt.RefreshEvery)
	defer refresh.Stop()
	next := time.NewTimer(0)
	defer next.Stop()
	var (
		timing   timingMeter
		stats    framestats.Recorder
		shown    = framesShown{stats: &stats, timing: &timing}
		drawTime time.Duration
		frames   int
		last     time.Time
		dirty    = true
		armed    = true
		told     sceneTold
	)
	defer func() {
		if opt.StatsOutput != nil && frames > 0 {
			b, _ := json.Marshal(tabStats{ //nolint:errcheck // plain fields
				Report:     stats.Report("rack-tab"),
				Presented:  frames,
				DrawMsMean: float64(drawTime.Microseconds()) / 1000 / float64(frames),
			})
			_, _ = fmt.Fprintf(opt.StatsOutput, "%s\n", b) //nolint:errcheck // statistics only
		}
	}()
	for {
		eventloop.Yield() // in a browser, the page has its turn between each of these
		select {
		case <-ctx.Done():
			return nil
		case <-ts.Done():
			return nil
		case e, ok := <-events:
			if !ok {
				return nil
			}
			if c.tabEvent(e) || c.tabEventsQueuedTake(events) {
				return nil
			}
			dirty = true
		case <-refresh.C:
			began := time.Now()
			changed, err := surf.Refresh()
			timing.meters += time.Since(began)
			if err != nil {
				c.errText = err.Error()
			}
			dirty = dirty || changed || err != nil
			timing.model += time.Duration(sceneSpent.Swap(0))
			timing.scope += time.Duration(screensSpent.Swap(0))
			if says, ok := timing.read(time.Now()); ok && says != nil {
				c.TimingTake(says)
				dirty = true
			}
			chromeSync.sync(c, rack)
			dirty = c.soundErrTake(rack) || dirty
			dirty = c.dropErrTake() || dirty
			if prompter != nil {
				if id, ask, ok := prompter.Prompt(); ok {
					c.EditOpenID(id, ask)
					dirty = true
				}
			}
		case e, ok := <-chromeEvents:
			if ok {
				c.chromeEventTake(e, rack)
			}
			dirty = true
		case r := <-scenes:
			c.SceneTake(r.img, r.err)
			shown.modelTake(r)
			dirty = true
		case imgs := <-screens:
			c.ScreensTake(imgs)
			dirty = true
		case q := <-opt.Probe:
			q.Answer <- c.probeAnswer(q.Line)
			dirty = true
		case <-next.C:
			armed = false
		}
		if !dirty || armed {
			continue
		}
		if wait := frameGap - time.Since(last); wait > 0 {
			next.Reset(wait)
			armed = true
			continue
		}
		size, scale := ts.Size()
		start := time.Now()
		changed := c.Draw(size, float64(scale))
		if len(changed) > 0 {
			ts.Present(c.Image, changed)
			drawTime += time.Since(start)
			frames++
			// Only a frame presented holds the next one back: a look that
			// found nothing changed (a screen as it was) does not.
			last = start
		}
		shown.look(start, len(changed) > 0)
		want.set(c.SceneSize())
		told.tell(c, opt)
		screensWanted.set(surf.Picture.Gen, c.ScreenWants())
		dirty = c.nextFrameArm(next)
		armed = dirty
	}
}

// sceneTold is what the front end that draws the model was last told of its place.
type sceneTold struct {
	pane   image.Rectangle
	covers []image.Rectangle
}

func (t *sceneTold) tell(c *Canvas, opt Options) {
	if opt.ScenePaneSet != nil && c.scenePane != t.pane {
		t.pane = c.scenePane
		opt.ScenePaneSet(t.pane)
	}
	if now := c.sceneCovers(); opt.SceneCoversSet != nil && !slices.Equal(now, t.covers) {
		t.covers = now
		opt.SceneCoversSet(now)
	}
}

// framesShown counts the frames the window shows: the panel's, and the model's that the
// front end draws over it, one that has both once.
type framesShown struct {
	stats  *framestats.Recorder
	timing *timingMeter
	at     time.Time // the last one counted
	model  bool      // the front end was given a frame of the model since the last look
}

func (f *framesShown) modelTake(r sceneResult) { f.model = r.img == nil && r.err == nil }

// look is a look at the panel at t, which presented a frame of it or not.
func (f *framesShown) look(t time.Time, presented bool) {
	shown := presented || f.model
	f.model = false
	if !shown || t.Sub(f.at) < frameGap {
		return
	}
	f.at = t
	f.stats.Frame(t)
	f.timing.frame(t)
}

// screenWant is the screens wanted and at what sizes, which the canvas sets
// and the screens' goroutine reads.
type screenWant struct {
	mu   sync.Mutex
	gen  int
	want []rackpic.CanvasWant
}

func (w *screenWant) set(gen int, want []rackpic.CanvasWant) {
	w.mu.Lock()
	w.gen, w.want = gen, want
	w.mu.Unlock()
}

func (w *screenWant) get() (int, []rackpic.CanvasWant) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.gen, w.want
}

// screensRun draws the screens in view at most every sceneGap, off the
// panel's turn, and hands the pictures over, until stop. The canvas draws
// again only the ones that changed.
func screensRun(sc Screener, want *screenWant, out chan map[int]*rackpic.Image, stop <-chan struct{}, spent *atomic.Int64) {
	t := time.NewTicker(sceneGap)
	defer t.Stop()
	for {
		eventloop.Yield()
		select {
		case <-stop:
			return
		case <-t.C:
		}
		gen, w := want.get()
		if len(w) == 0 {
			continue
		}
		began := time.Now()
		imgs, err := sc.Canvases(gen, w)
		spent.Add(int64(time.Since(began)))
		if err != nil || len(imgs) == 0 {
			continue
		}
		select {
		case old := <-out: // the canvas has not taken the last ones: these join them
			for k, v := range old {
				if _, ok := imgs[k]; !ok {
					imgs[k] = v
				}
			}
		default:
		}
		select {
		case out <- imgs:
		case <-stop:
			return
		}
	}
}

// sceneWant is the size the model is wanted at, which the canvas sets and
// the scene's goroutine reads.
type sceneWant struct {
	mu   sync.Mutex
	size image.Point
}

func (w *sceneWant) set(p image.Point) {
	w.mu.Lock()
	w.size = p
	w.mu.Unlock()
}

func (w *sceneWant) get() image.Point {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.size
}

// sceneResult is a picture of the model, or why there is none.
type sceneResult struct {
	img *image.RGBA
	err error
}

// sceneRun draws the model at the size wanted, once for each value from
// tick or, with no tick, at most every sceneGap, and hands each picture
// over, until stop.
func sceneRun(draw func(w, h int) (*rackpic.Image, error), tick <-chan struct{}, want *sceneWant, out chan sceneResult, stop <-chan struct{}, spent *atomic.Int64) {
	t := time.NewTicker(sceneGap)
	defer t.Stop()
	if tick != nil {
		t.Stop() // the front end says when
	}
	for {
		eventloop.Yield()
		select {
		case <-stop:
			return
		case <-t.C:
		case <-tick:
		}
		size := want.get()
		if size.X < 8 || size.Y < 8 {
			continue
		}
		began := time.Now()
		m, err := draw(size.X, size.Y)
		spent.Add(int64(time.Since(began)))
		r := sceneResult{err: err}
		if err == nil && m != nil {
			r.img = imageOfScene(m)
		}
		select {
		case <-out: // the canvas has not taken the last one: this replaces it
		default:
		}
		select {
		case out <- r:
		case <-stop:
			return
		}
	}
}

// tabStats are the frame statistics StatsOutput is given.
type tabStats struct {
	framestats.Report
	Presented  int     `json:"presented"`
	DrawMsMean float64 `json:"draw_ms_mean"`
}

// chromeState is what the chrome's windows were last told.
type chromeState struct {
	info      bool
	infoPage  string
	equations string
	reactions bool
}

// sync opens, updates and closes the chrome's windows as the rack's values
// say: Info while Console's Info switch is on, the equations while the model
// takes any.
func (s *chromeState) sync(c *Canvas, rack controlsurface.Rack) {
	if c.chrome == nil {
		return
	}
	s.reactionsSync(c, rack)
	on := false
	if i, ok := c.surf.Index(infoSwitch); ok {
		on = controlsurface.SwitchOn(&c.surf.Controls[i])
	}
	if m, ok := rack.(racktui.Manualed); on && ok {
		if pg, err := m.Manual(c.infoBayNow()); err == nil {
			if key := pg.Title + "\x00" + pg.Model + "\x00" + pg.ModelText; !s.info || key != s.infoPage {
				c.chrome.InfoShow(pg)
				s.infoPage = key
			}
		}
	} else if s.info {
		c.chrome.InfoHide()
	}
	s.info = on
	lines := c.equationLines()
	var key strings.Builder
	for _, l := range lines {
		key.WriteString(l.ID + l.Label + l.Text + "\x00")
	}
	switch {
	case key.String() == s.equations:
	case len(lines) == 0:
		c.chrome.EquationHide()
	default:
		c.chrome.EquationShow(lines)
	}
	s.equations = key.String()
}

// setOf sets control id, where the panel has one.
func (c *Canvas) setOf(id, value string) {
	if i, found := c.surf.Index(id); found {
		c.set(i, value)
	}
}

// tabEventArrived is an event of the tab and when it came.
type tabEventArrived struct {
	glterm.TabSurfaceEvent
	at time.Time
}

// tabEventsArriving notes when each event comes. An encoder steps further the
// faster it is turned, and events that waited out a slow frame are taken all at
// once, which read as a flick.
func tabEventsArriving(events <-chan glterm.TabSurfaceEvent, stop <-chan struct{}) <-chan tabEventArrived {
	out := make(chan tabEventArrived, 256)
	go func() {
		defer close(out)
		for {
			select {
			case <-stop:
				return
			case e, ok := <-events:
				if !ok {
					return
				}
				select {
				case out <- tabEventArrived{e, time.Now()}:
				case <-stop:
					return
				}
			}
		}
	}()
	return out
}

// tabEvent hands one event from the tab to the panel and reports whether it
// asked to quit.
func (c *Canvas) tabEvent(e tabEventArrived) bool {
	c.eventAt = e.at
	c.heard.count(e.TabSurfaceEvent)
	switch e.Kind {
	case glterm.TabSurfacePointer:
		c.Pointer(e.Mouse)
	case glterm.TabSurfacePinch:
		c.Pinch(e.Pinch)
	case glterm.TabSurfaceKeyRelease:
		c.KeyRelease(e.Key)
	case glterm.TabSurfaceKey:
		return c.Key(e.Key)
	}
	return false
}

// tabEventsTakeMost is how many queued events one turn of the panel's loop
// takes after the first.
const tabEventsTakeMost = 64

// tabEventsQueuedTake acts on the events already queued, without waiting,
// and reports whether one stops the rack. In a browser each turn of the
// loop gives the page a turn first (eventloop.Yield), so taking one event a
// turn left typing seconds behind the keys on a busy page.
func (c *Canvas) tabEventsQueuedTake(events <-chan tabEventArrived) bool {
	for range tabEventsTakeMost {
		select {
		case e, ok := <-events:
			if !ok {
				return false
			}
			if c.tabEvent(e) {
				return true
			}
		default:
			return false
		}
	}
	return false
}

// nextFrameArm has next fire for another frame while the picture moves by
// itself, and reports whether it does.
func (c *Canvas) nextFrameArm(next *time.Timer) bool {
	if !c.Moving() {
		return false
	}
	next.Reset(frameGap)
	return true
}

func (h *ProbeHeard) count(e glterm.TabSurfaceEvent) {
	switch {
	case e.Kind == glterm.TabSurfaceKey:
		h.Keys++
	case e.Kind != glterm.TabSurfacePointer:
	case e.Mouse.Button == glterm.WheelUp || e.Mouse.Button == glterm.WheelDown:
		h.Wheels++
	case e.Mouse.Action == glterm.Press:
		h.Presses++
	case e.Mouse.Action == glterm.Release:
		h.Releases++
	}
}
