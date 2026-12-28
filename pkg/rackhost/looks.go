package rackhost

import (
	"image"
	"image/color"
	"math/rand"
	"strconv"
	"sync"
	"time"

	"golang.org/x/image/draw"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/lookdeck"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/transition"
)

// The Looks bay here (attractor's modulelooks.go and looks_js.go), stepped as each frame
// of the model is made.

// looksDeck is the bay: its pads and what is under way. All of it is under r.mu but the
// crossfade's pictures, which are the scene's goroutine's.
type looksDeck struct {
	book    lookdeck.Book
	deck    lookdeck.Deck
	ready   bool // book has the looks the rack comes with
	last    time.Time
	busy    bool // a look is being brought
	loading float64
	// keeping is the pad that the next frame is stored on, PadNone for none.
	keeping   int
	elsewhere bool // the model was changed by hand since a look came
	// waiting is the pad made ready behind the picture before, and fading that the picture
	// before is over this one: number, from 1, tells one crossfade from the next.
	waiting int
	fading  bool
	number  int
	step    transition.Step
	began   time.Time

	pads looksPads
	out  looksOutput

	// shown is the CPU scene's last picture, before the one given up, and canvas what
	// blends them for crossfade number of.
	shown, before *rackpic.Image
	canvas        *transition.Canvas
	of            int
}

// looksPads is the picture of the pads as it was last painted.
type looksPads struct {
	m    *image.RGBA
	face lookdeck.Face
	kept int
	// stored counts the pads stored and cleared.
	stored int
}

func (l *looksDeck) start(r *Rack) {
	l.keeping, l.waiting, l.loading = lookdeck.PadNone, lookdeck.PadNone, 0.05
	l.deck.Dice = rand.Intn
	l.deck.Filled = func(pad int) bool { return r.looksBook().Pad(pad).Filled() }
}

// looksBook is the pads. The looks the rack comes with are read when they are first
// wanted. Called with r.mu held.
func (r *Rack) looksBook() *lookdeck.Book {
	l := &r.looks
	if !l.ready {
		l.ready, l.book.Factory = true, attractor.LooksFactory()
		if r.store != nil {
			l.book.Load(r.store)
		}
	}
	return &l.book
}

// looksStore is the rack's store, or one that keeps nothing.
func (r *Rack) looksStore() lookdeck.Store {
	if r.store != nil {
		return r.store
	}
	return looksNowhere{}
}

type looksNowhere struct{}

func (looksNowhere) Load(string) (string, bool) { return "", false }
func (looksNowhere) Save(string, string)        {}

func (r *Rack) looksSettings() attractor.LooksSettings {
	return attractor.LooksSettingsFrom(r.number, r.value)
}

// looksPress is a hand on pad i of the bank. Called with r.mu held.
func (r *Rack) looksPress(i int) error {
	l, set := &r.looks, r.looksSettings()
	pad := set.Bank*lookdeck.BankPads + i
	switch r.value(attractor.LooksStore) {
	case attractor.LooksKeep:
		l.keeping = pad
		return r.set(attractor.LooksStore, attractor.LooksPlay)
	case attractor.LooksClear:
		r.looksBook().Clear(pad, r.looksStore())
		l.pads.stored++
		return r.set(attractor.LooksStore, attractor.LooksPlay)
	}
	if r.looksBook().Pad(pad).Filled() {
		l.deck.Press(pad, set.Settings)
	}
	return nil
}

// looksReset has no look be on and none come, as a link is loaded. The pads keep what they
// hold. Called with r.mu held.
func (r *Rack) looksReset() {
	r.looks.deck.Forget()
	r.looks.waiting, r.looks.fading = lookdeck.PadNone, false
}

// looksStep runs the deck on, before a frame of the model is made. Called with no lock.
func (r *Rack) looksStep() {
	r.looksOutputFollow()
	r.mu.Lock()
	l := &r.looks
	now := r.sound.now()
	if !r.powered() || l.busy {
		l.last = now
		r.mu.Unlock()
		return
	}
	l.busy = true
	seconds := 0.0
	if !l.last.IsZero() {
		seconds = min(max(now.Sub(l.last).Seconds(), 0), 1)
	}
	l.last = now
	if l.fading && l.waiting == lookdeck.PadNone && now.Sub(l.began).Seconds() >= l.step.Seconds {
		l.fading = false
	}
	set, clock := r.looksSettings(), r.looksClock()
	m := l.deck.Step(clock, set.Settings, seconds, min(max(1.5*l.loading, 0.06)+0.03, 1))
	if on := l.deck.On(); on != lookdeck.PadNone && !l.elsewhere && l.waiting == lookdeck.PadNone && set.Carry != attractor.LookSound {
		l.elsewhere = attractor.LookModel(r.looksBook().Pad(on).State) != r.model()
	}
	keeping := l.keeping
	l.keeping = lookdeck.PadNone
	var ready, land lookdeck.Look
	if m.Prepare != lookdeck.PadNone {
		ready = r.looksBook().Pad(m.Prepare)
	}
	if m.Land != lookdeck.PadNone {
		land = r.looksBook().Pad(m.Land)
	}
	r.mu.Unlock()

	if keeping != lookdeck.PadNone {
		r.looksKeep(keeping)
	}
	if ready.Filled() && set.Carry != attractor.LookSound {
		r.looksPrepare(m.Prepare, ready)
	}
	if land.Filled() {
		r.looksLand(m.Land, land, set, clock.BPM)
	}
	r.mu.Lock()
	l.busy = false
	r.mu.Unlock()
}

// looksClock is the Matrix's clock. Called with r.mu held.
func (r *Rack) looksClock() keysynth.Clock {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mat.clockNow()
}

// looksPrepare has look's picture be the rack's, behind the one before.
func (r *Rack) looksPrepare(pad int, look lookdeck.Look) {
	began := time.Now()
	r.mu.Lock()
	l := &r.looks
	l.waiting, l.fading, l.elsewhere = pad, true, false
	l.number++
	l.step = transition.Step{Kind: scenekit.TransitionCut}
	r.mu.Unlock()
	_, _, _, err := r.linkLoad(look.State, false, attractor.LookPartPicture)
	r.mu.Lock()
	defer r.mu.Unlock()
	l.loading = time.Since(began).Seconds()
	if err != nil {
		l.waiting, l.fading, l.elsewhere = lookdeck.PadNone, false, true
		l.out.say("no model "+attractor.LookModel(look.State)+" here", l.last)
	}
}

// looksLand has look be on: its sound at once, its picture by the crossfade.
func (r *Rack) looksLand(pad int, look lookdeck.Look, set attractor.LooksSettings, bpm float64) {
	if set.Carry != attractor.LookPicture {
		if _, _, _, err := r.linkLoad(look.State, false, attractor.LookPartSound); err != nil {
			r.mu.Lock()
			r.looks.out.say(err.Error(), r.looks.last)
			r.mu.Unlock()
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	l := &r.looks
	if l.waiting != pad {
		return
	}
	l.waiting, l.step, l.began = lookdeck.PadNone, set.Transition(bpm), l.last
	l.fading = l.step.Kind != ""
}

// looksKeep stores what the rack shows on pad.
func (r *Rack) looksKeep(pad int) {
	state := attractor.LookOf(r.LinkNow())
	r.mu.Lock()
	defer r.mu.Unlock()
	l := &r.looks
	if r.value(r.selector) == "" {
		l.out.say("no model is on to store", l.last)
		return
	}
	m := image.NewRGBA(image.Rect(0, 0, lookdeck.StillWide, lookdeck.StillHigh))
	fillRGBA(m, sceneBack, 1)
	r.looksPictureDraw(m, m.Rect, "")
	look := lookdeck.Look{Name: attractor.LookName(r.model()), State: state, Still: m}
	r.looksBook().Keep(pad, look, r.looksStore())
	l.deck.Arrived(pad)
	l.elsewhere = false
	l.pads.stored++
}

// looksFade is the crossfade over the frame being made, not ok with none. Called with r.mu
// held.
func (r *Rack) looksFade() (step transition.Step, number int, ok bool) {
	l := &r.looks
	if !l.fading {
		return step, 0, false
	}
	step = l.step
	if l.waiting == lookdeck.PadNone {
		step.Progress = l.last.Sub(l.began).Seconds() / max(l.step.Seconds, 1e-3)
	}
	step.Seconds = 0
	return step, l.number, step.Progress < 1
}

// looksCrossfade is the crossfade for the GPU to draw over a frame w by h, or nil.
func (r *Rack) looksCrossfade(w, h int) *sceneframe.Crossfade {
	r.mu.Lock()
	defer r.mu.Unlock()
	step, number, ok := r.looksFade()
	if !ok {
		return nil
	}
	return &sceneframe.Crossfade{Number: number, Uniforms: transition.UniformsOf(step, w, h)}
}

// looksBlend lays the crossfade over the CPU scene's frame m, and keeps the frame for the
// next one. Called by the scene's goroutine with no lock.
func (r *Rack) looksBlend(m *rackpic.Image) {
	r.mu.Lock()
	step, number, ok := r.looksFade()
	r.mu.Unlock()
	l := &r.looks
	if ok && number != l.of {
		l.of, l.canvas = number, &transition.Canvas{}
		l.before, l.shown = l.shown, l.before
	}
	if b := l.before; ok && b != nil && b.W == m.W && b.H == m.H {
		l.canvas.Blend(m.Px, b.Px, m.W, m.H, step)
	}
	if l.shown == nil || l.shown.W != m.W || l.shown.H != m.H {
		l.shown = &rackpic.Image{W: m.W, H: m.H, Px: make([]byte, len(m.Px))}
	}
	copy(l.shown.Px, m.Px)
}

// looksPadsFrame is the screen of the pads. Called with r.mu held, as is looksOutFrame.
func (r *Rack) looksPadsFrame(w, h int) *image.RGBA {
	l := &r.looks
	face := lookdeck.Face{Bank: r.looksSettings().Bank, On: l.deck.On(), Next: l.deck.Next(),
		Armed: r.value(attractor.LooksStore) != attractor.LooksPlay}
	face.Led, face.LedDark = attractor.LooksLEDColors(r.ledColorIndex())
	if l.elsewhere {
		face.On = lookdeck.PadNone
	}
	p := &l.pads
	if p.m != nil && p.m.Rect.Dx() == w && p.m.Rect.Dy() == h && p.face == face && p.kept == p.stored {
		return p.m
	}
	p.m, p.face, p.kept = image.NewRGBA(image.Rect(0, 0, w, h)), face, p.stored
	lookdeck.PadsDraw(p.m, face, r.looksBook())
	return p.m
}

// looksOutFrame is the monitor of the projector's picture.
func (r *Rack) looksOutFrame(w, h int) *image.RGBA {
	l := &r.looks
	o := &l.out
	o.mu.Lock()
	o.seen = r.sound.now()
	where, trouble := "", o.trouble
	if o.seen.Sub(o.told) > looksTroubleFor {
		trouble = ""
	}
	if o.close != nil {
		where = "to the window, " + strconv.Itoa(o.wide) + " × " + strconv.Itoa(o.high)
	}
	held := o.held
	o.mu.Unlock()
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRGBA(m, sceneBack, 1)
	dim := r.number(attractor.LooksDim)
	r.looksPictureDraw(m, m.Rect, r.value(attractor.LooksShape))
	looksDim(m, dim)
	name := ""
	if on := l.deck.On(); on != lookdeck.PadNone && !l.elsewhere {
		name = r.looksBook().Pad(on).Name
	}
	monitorCaption(m, attractor.LooksCaption(name, where, trouble, dim, held))
	return m
}

// looksTroubleFor is how long the monitor says what went wrong.
const looksTroubleFor = 8 * time.Second

// looksOutputFresh is how old a picture from the GPU may be and still be the rack's.
const looksOutputFresh = time.Second

// looksMonitorEvery is how often the monitor's picture is read back, and looksWideMost the
// widest that the window's is.
const (
	looksMonitorEvery = 100 * time.Millisecond
	looksMonitorWide  = 480
	looksWideMost     = 1920
)

// looksOutput is the projector's picture, which the window and the GPU have on goroutines
// of their own.
type looksOutput struct {
	mu   sync.Mutex
	open func(OutputPicture) (closed func(), err error)
	// close shuts the window, nil while there is none.
	close      func()
	wide, high int
	number     int  // of the window opened last
	gone       bool // it was shut by hand

	trouble string
	told    time.Time

	seen   time.Time // the monitor was last asked for
	at     time.Time // whole was last taken
	whole  *image.RGBA
	held   bool // HOLD, and what it keeps, already cut to its shape
	still  *image.RGBA
	shape  string
	dim    float64
	picked *image.RGBA // whole, cut to shape
}

func (o *looksOutput) say(what string, now time.Time) {
	o.mu.Lock()
	o.trouble, o.told = what, now
	o.mu.Unlock()
}

// OutputPicture is the projector's picture for the window that shows it.
type OutputPicture struct {
	o      *looksOutput
	number int // of the window, from 1
}

// Newest is the picture, nil for black, and how much of it is faded out, 0 to 1.
func (p OutputPicture) Newest() (*image.RGBA, float64) {
	p.o.mu.Lock()
	defer p.o.mu.Unlock()
	if p.o.held {
		return p.o.still, p.o.dim
	}
	return p.o.picked, p.o.dim
}

// Sized is told how large the picture is in the window, in pixels.
func (p OutputPicture) Sized(w, h int) {
	p.o.mu.Lock()
	p.o.wide, p.o.high = w, h
	p.o.mu.Unlock()
}

// Gone is told that the window was shut by hand.
func (p OutputPicture) Gone() {
	p.o.mu.Lock()
	p.o.gone = p.o.close != nil && p.number == p.o.number
	p.o.mu.Unlock()
}

// OutputWindowSet gives the rack the means to open a second window for the projector's
// picture. Without it OUTPUT says that there is none here.
func (r *Rack) OutputWindowSet(open func(OutputPicture) (closed func(), err error)) {
	r.looks.out.mu.Lock()
	r.looks.out.open = open
	r.looks.out.mu.Unlock()
}

// looksOutputFollow opens the projector's window or shuts it as OUTPUT stands, and has the
// picture be held as HOLD does. Called with no lock.
func (r *Rack) looksOutputFollow() {
	r.mu.Lock()
	want := r.value(attractor.LooksOutput) == attractor.LooksWindow
	hold := r.value(attractor.LooksHold) == attractor.LooksHeld
	shape, dim, now := r.value(attractor.LooksShape), r.number(attractor.LooksDim), r.sound.now()
	powered := r.powered()
	r.mu.Unlock()

	o := &r.looks.out
	o.mu.Lock()
	o.dim, o.shape = min(max(dim/100, 0), 1), shape
	if hold != o.held {
		o.held, o.still = hold, nil
	}
	if o.held && o.still == nil {
		o.still = looksCut(o.whole, shape)
	}
	if !powered {
		o.whole, o.picked = nil, nil
	}
	trouble := ""
	var shut func()
	switch {
	case o.gone:
		o.gone, o.close, trouble = false, nil, "the window was closed"
	case want && o.close == nil && o.open == nil:
		trouble = "no second window here"
	case want && o.close == nil:
		o.number++
		closed, err := o.open(OutputPicture{o, o.number})
		if err != nil {
			trouble = err.Error()
			break
		}
		o.close, o.wide, o.high = closed, 0, 0
	case !want && o.close != nil:
		shut, o.close = o.close, nil
	}
	if trouble != "" {
		o.trouble, o.told = trouble, now
	}
	o.mu.Unlock()
	if shut != nil {
		shut()
	}
	if trouble != "" {
		_ = r.setPlain(attractor.LooksOutput, attractor.LooksOff) //nolint:errcheck // a position the selector has
	}
}

// looksOutputWants is the size to have a frame w by h back in for the projector, not due
// where none is wanted now. Called with no lock.
func (r *Rack) looksOutputWants(w, h int, now time.Time) (size image.Point, due bool) {
	o := &r.looks.out
	o.mu.Lock()
	defer o.mu.Unlock()
	most := looksMonitorWide
	switch {
	case o.close != nil:
		most = looksWideMost
	case now.Sub(o.seen) > looksOutputFresh || now.Sub(o.at) < looksMonitorEvery:
		return size, false
	}
	k := min(float64(most)/float64(max(w, 1)), 1)
	return image.Pt(max(int(float64(w)*k), 1), max(int(float64(h)*k), 1)), true
}

// looksOutputTake is the finished picture of the model, which is not written again.
func (r *Rack) looksOutputTake(m *image.RGBA, now time.Time) {
	o := &r.looks.out
	o.mu.Lock()
	o.whole, o.at, o.picked = m, now, looksCut(m, o.shape)
	o.mu.Unlock()
}

// looksCut is the part of m that has shape, or nil without a picture.
func looksCut(m *image.RGBA, shape string) *image.RGBA {
	if m == nil {
		return nil
	}
	x, y, w, h := lookdeck.Frame(float64(m.Rect.Dx()), float64(m.Rect.Dy()), shape)
	cut, ok := m.SubImage(image.Rect(int(x+0.5), int(y+0.5), int(x+w+0.5), int(y+h+0.5)).Add(m.Rect.Min)).(*image.RGBA)
	if !ok || cut.Rect.Empty() {
		return m
	}
	return cut
}

// looksPictureDraw draws the model's picture in box of m, what of it has shape, or for no
// shape the middle that fills box. Called with r.mu held.
func (r *Rack) looksPictureDraw(m *image.RGBA, box image.Rectangle, shape string) {
	o := &r.looks.out
	o.mu.Lock()
	whole, cut := o.whole, o.picked
	if r.sound.now().Sub(o.at) > looksOutputFresh {
		whole, cut = nil, nil
	}
	if o.held && shape != "" {
		whole, cut = o.still, o.still
	}
	o.mu.Unlock()
	if whole == nil {
		if whole = r.scene.monitor.Load(); whole == nil {
			// The GPU has the picture and gives none back: its lines, small.
			f := r.scene.monitorLines.Load()
			if f == nil || f.Size.X < 1 || f.Size.Y < 1 {
				return
			}
			k := max(float64(box.Dx())/float64(f.Size.X), float64(box.Dy())/float64(f.Size.Y))
			whole = image.NewRGBA(image.Rect(0, 0, max(int(float64(f.Size.X)*k), 1), max(int(float64(f.Size.Y)*k), 1)))
			fillRGBA(whole, sceneBack, 1)
			r.scene.monitorRaster.draw(whole, f)
		}
		cut = looksCut(whole, shape)
	}
	if shape == "" {
		w, h := whole.Rect.Dx(), whole.Rect.Dy()
		fw, fh := lookdeck.Fit(float64(box.Dx()), float64(box.Dy()), float64(w), float64(h))
		at := whole.Rect.Min.Add(image.Pt((w-fw)/2, (h-fh)/2))
		draw.ApproxBiLinear.Scale(m, box, whole, image.Rectangle{Min: at, Max: at.Add(image.Pt(fw, fh))}, draw.Src, nil)
		return
	}
	fw, fh := lookdeck.Fit(float64(cut.Rect.Dx()), float64(cut.Rect.Dy()), float64(box.Dx()), float64(box.Dy()))
	at := box.Min.Add(image.Pt((box.Dx()-fw)/2, (box.Dy()-fh)/2))
	draw.ApproxBiLinear.Scale(m, image.Rectangle{Min: at, Max: at.Add(image.Pt(fw, fh))}, cut, cut.Rect, draw.Src, nil)
}

// looksDim darkens m by dim of a hundred.
func looksDim(m *image.RGBA, dim float64) {
	if dim > 0 {
		draw.Draw(m, m.Rect, image.NewUniform(color.RGBA{A: uint8(min(dim/100, 1)*255 + 0.5)}), image.Point{}, draw.Over)
	}
}

// rgbaOfPic is a scene picture as RGBA, in memory of its own.
func rgbaOfPic(p *rackpic.Image) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, p.W, p.H))
	for i := range p.W * p.H {
		copy(m.Pix[4*i:4*i+3], p.Px[3*i:3*i+3])
		m.Pix[4*i+3] = 255
	}
	return m
}
