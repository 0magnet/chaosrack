// Package sceneplayer plays a scene (docs/scenes.md) on one WebGL 2
// canvas, with no panel: the standalone page `chaosrack scene export`
// writes. It is the canvas-only rack (docs/canvas-only.md) without its
// panel, the model filling the canvas, directed by a scene as the page
// directs its rack (pkg/attractor's scene player).
//
// Like the page, it shows one model at a time: the scene's most visible
// layer (scene.ShownLayer), set on one rackhost.Rack. The scene's effects
// and transitions are drawn on the GPU with pkg/linedraw's passes, from the
// numbers render and the page share (scene.TransitionUniforms). The scene's
// own sound, its synth and its track, is mixed with the rack's and handed
// out as sample frames (AudioOut), and the rack hears it as its capture.
//
// It uses no syscall/js. A front end gives it GL, a way to load a scene and
// to decode a track, the canvas's size each display frame and a player that
// pulls its sound; pkg/sceneplayerweb is the browser's.
package sceneplayer

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/framegl"
	"github.com/0magnet/chaosrack/pkg/framestats"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// GL is what the player draws with: framegl's GL, and linear sampling for
// the passes that warp or shrink a picture.
type GL interface {
	framegl.GL
	// TextureLinear samples t linearly.
	TextureLinear(t any)
}

// Options are what the player plays and how.
type Options struct {
	// Playlist is the scenes, in order, with the set's timing. One URL is
	// a scene alone.
	Playlist scene.Playlist
	// Controls turn the scenes' controls, name=value as render's
	// --control takes them. Each goes to every scene that has it, and a
	// later one wins over an earlier one for the same name.
	Controls []string
	// Load starts the scene at url. It may wait, and is called on a
	// goroutine of the player's own, never in a callback.
	Load func(ctx context.Context, url string) (scene.Program, error)
	// DecodeTrack decodes a scene's track to samples at rate. A scene
	// with a track is refused without it.
	DecodeTrack func(b []byte, rate int) (l, r []float32, err error)
	// Width and Height are the size the scenes are told they draw at.
	Width, Height int
}

// The player's timing, in seconds.
const (
	// produceAhead is how much sound is kept made ahead of what the front
	// end has pulled.
	produceAhead = 0.06
	// produceEvery is how often more is made.
	produceEvery = 10 * time.Millisecond
	// outputLatency is how far what is heard runs behind what was pulled:
	// the queue the page's AudioWorklet keeps (cmd/chaosrack-player's
	// index.html keeps 80 ms) and one render quantum.
	outputLatency = 0.083
	// catchUp is how far the scene may fall behind the clock before it
	// carries on from now instead, as after a hidden tab.
	catchUp = 3.0
	// audioWait is how long the player waits for the first pull of its
	// sound before it keeps time by the wall clock instead.
	audioWait = 1500 * time.Millisecond
)

// Player is a scene, or a playlist of them, playing on a canvas.
type Player struct {
	opt    Options
	rack   *rackhost.Rack
	rate   int
	chunk  int
	models []string
	poke   chan struct{}

	// capMu guards capWrite, the rack's capture while it has one open.
	capMu    sync.Mutex
	capWrite func([]float32) error

	// mu guards the clock and what is made ahead of it.
	mu sync.Mutex
	clock
	cur, tail *voice
	list      *playlist
	made      int64 // the clock's sample the next step starts at
	moments   []moment
	out       []float32 // interleaved stereo, made and not yet pulled
	err       error
	warned    map[string]bool

	// The rest is Frame's alone.
	draw      *drawer
	drawErr   bool
	shown     showState
	trans     scene.TransitionTracker
	pass      transitionPass
	fx        *scenekit.Effects
	frames    framestats.Recorder
	statsMu   sync.Mutex
	sceneTime float64
	index     int
	title     string
	begun     map[string]int
	spent     spent
}

// voice is a scene stepped for its sound and its frames.
type voice struct {
	cond  *scene.Conductor
	index int
	// start is the clock's sample the scene's time 0 is heard at.
	start int64
	// fadeIn and fadeOut are the clock's seconds its crossfades in a
	// playlist start at: -Inf and +Inf outside one.
	fadeIn, fadeOut float64
	// listen is the sound the scene's shown layer has the rack hear.
	listen string
	// pending is the scene's start, for its next moment to carry.
	pending *sceneBegin
}

// moment is one step of the scene: what it was told and answered, and
// the clock's sample it is heard from.
type moment struct {
	at  int64
	in  scenekit.In
	out scenekit.Out
	// begin is set on a scene's first moment.
	begin *sceneBegin
}

// sceneBegin is a scene starting: its plan, and in a playlist the
// crossfade the picture takes from the scene before.
type sceneBegin struct {
	plan      scenekit.Plan
	title     string
	index     int
	crossfade *scene.TransitionStep
}

// New makes the player, drawing with gl. It sets the rack's capture
// (rackhost.CaptureStartSet), so make one Player a process.
func New(gl GL, opt Options) (*Player, error) {
	if len(opt.Playlist.URLs) == 0 {
		return nil, errors.New("sceneplayer: no scene to play")
	}
	if opt.Load == nil {
		return nil, errors.New("sceneplayer: no way to load a scene")
	}
	p := &Player{opt: opt, poke: make(chan struct{}, 1), warned: map[string]bool{}, begun: map[string]int{}}
	rackhost.CaptureStartSet(p.captureStart)
	// The model is drawn on black, as the page draws it; a scene's
	// background is its color-bg.
	rackhost.SceneBackgroundSet(color.RGBA{A: 255})
	rr, err := rackhost.New()
	if err != nil {
		return nil, err
	}
	p.rack = rr
	rr.SetSpeaker(speaker{})
	// The pose a render starts from (rackhost.NewOffline), so a scene
	// that sets none is drawn alike.
	rr.PoseSet([3]float64{0.35 * 180 / math.Pi, 0, 0})
	p.rate = rr.SampleRate()
	p.chunk = max(p.rate/60, 64)
	p.models = rr.Models()
	p.shown = showState{set: map[string]string{}, routes: map[string]string{}}
	if gl != nil {
		p.draw = &drawer{gl: gl}
	}
	return p, nil
}

// SampleRate is the rate AudioOut's frames are at.
func (p *Player) SampleRate() int { return p.rate }

// speaker is the rack's Speaker. The player pulls the rack's sound itself
// (produce), so it only has to exist.
type speaker struct{}

func (speaker) Play() error { return nil }
func (speaker) Pause()      {}

// captureStart is the rack's capture (rackhost.CaptureStartSet): the
// scenes' sound, which produce writes as it makes it.
func (p *Player) captureStart(_ string, write func([]float32) error) (func(), error) {
	p.capMu.Lock()
	p.capWrite = write
	p.capMu.Unlock()
	return func() {
		p.capMu.Lock()
		p.capWrite = nil
		p.capMu.Unlock()
	}, nil
}

// Run loads the first scene and plays until ctx ends or a scene fails.
// Nothing is heard or drawn until Start.
func (p *Player) Run(ctx context.Context) error {
	cond, err := p.conductorMake(ctx, p.opt.Playlist.URLs[0])
	if err != nil {
		return p.fail(err)
	}
	p.mu.Lock()
	p.cur = &voice{cond: cond, fadeIn: math.Inf(-1), fadeOut: math.Inf(1)}
	p.cur.begin(nil)
	if len(p.opt.Playlist.URLs) > 1 {
		step, err := scene.SetTransitionStep(p.opt.Playlist.Transition)
		if err != nil {
			p.mu.Unlock()
			return p.fail(err)
		}
		p.list = &playlist{urls: p.opt.Playlist.URLs, each: p.opt.Playlist.Each, fade: max(p.opt.Playlist.Crossfade, 0), step: step}
		if err := p.listSchedule(ctx); err != nil {
			p.mu.Unlock()
			return p.fail(err)
		}
	}
	p.mu.Unlock()
	t := time.NewTicker(produceEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		case <-p.poke:
		}
		if err := p.produce(ctx); err != nil {
			return p.fail(err)
		}
	}
}

// fail records err as what stopped the player, says it, and gives it back.
func (p *Player) fail(err error) error {
	p.mu.Lock()
	if p.err == nil {
		p.err = err
		fmt.Fprintln(os.Stderr, "chaosrack player:", err)
	}
	p.mu.Unlock()
	return err
}

// warn says msg once.
func (p *Player) warn(msg string) {
	if p.warned[msg] {
		return
	}
	p.warned[msg] = true
	fmt.Fprintln(os.Stderr, "chaosrack player:", msg)
}

// conductorMake loads the scene at url and turns the controls it has.
func (p *Player) conductorMake(ctx context.Context, url string) (*scene.Conductor, error) {
	prog, err := p.opt.Load(ctx, url)
	if err != nil {
		return nil, err
	}
	var decode func([]byte) (l, r []float32, err error)
	if p.opt.DecodeTrack != nil {
		decode = func(b []byte) (l, r []float32, err error) { return p.opt.DecodeTrack(b, p.rate) }
	}
	w, h := p.opt.Width, p.opt.Height
	if w <= 0 || h <= 0 {
		w, h = 1920, 1080
	}
	cond, err := scene.NewConductor(ctx, prog, scene.Options{Width: w, Height: h, Live: true, DecodeTrack: decode}, p.rate, p.models)
	if err != nil {
		return nil, err
	}
	for _, spec := range p.opt.Controls {
		name, v, err := scene.ControlParse(cond.Plan().Controls, spec)
		if err != nil {
			fmt.Fprintln(os.Stderr, "chaosrack player:", err)
			continue
		}
		if _, ok := cond.Controls()[name]; !ok {
			continue // another scene's control
		}
		if err := cond.SetControl(name, v); err != nil {
			fmt.Fprintln(os.Stderr, "chaosrack player:", err)
		}
	}
	return cond, nil
}

// begin queues nothing yet: it marks the voice's next moment as the
// first of its scene, with the picture's crossfade into it, if any.
func (v *voice) begin(crossfade *scene.TransitionStep) {
	v.listen = scenekit.SoundMix
	v.pending = &sceneBegin{plan: v.cond.Plan(), title: sceneTitle(v.cond), index: v.index, crossfade: crossfade}
}

// sceneTitle is the scene's title, or its file's name without one.
func sceneTitle(c *scene.Conductor) string {
	if t := c.Plan().Title; t != "" {
		return t
	}
	return c.Source()
}

// Start begins the sound and the picture. With audio the clock is the
// sound pulled through AudioOut; without, or when nothing pulls it for a
// while, the wall clock.
func (p *Player) Start(audio bool) {
	p.mu.Lock()
	if !p.started {
		p.clock.start(time.Now(), audio)
	}
	p.mu.Unlock()
	p.wake()
}

// wake asks Run to make more now.
func (p *Player) wake() {
	select {
	case p.poke <- struct{}{}:
	default:
	}
}

// AudioOut fills frames, interleaved left and right at SampleRate, with the
// sound made for them, silence where none is, and reports how many frames
// were sound. It does not wait, so a browser's callback may call it.
func (p *Player) AudioOut(frames []float32) int {
	p.mu.Lock()
	n := copy(frames, p.out)
	p.out = p.out[:copy(p.out, p.out[n:])]
	if p.started {
		p.clock.pulled(int64(len(frames)/2), time.Now())
		for _, v := range frames[:n] {
			p.peak = max(p.peak, float32(math.Abs(float64(v))))
		}
	}
	p.mu.Unlock()
	clear(frames[n:])
	p.wake()
	return n / 2
}

// Frame shows what is heard now on a canvas size pixels: the moment due,
// the transition playing and the model's frame with the scene's effects.
// Call it once a display frame. It reports whether it drew.
func (p *Player) Frame(size image.Point) bool {
	if size.X < 8 || size.Y < 8 {
		return false
	}
	now := time.Now()
	p.mu.Lock()
	if !p.started || p.err != nil {
		p.mu.Unlock()
		return false
	}
	heard := p.clock.heard(now, p.rate)
	var due *moment
	var begins []moment
	keep := 0
	for i := range p.moments {
		m := p.moments[i]
		if m.at > heard {
			p.moments[keep] = m
			keep++
			continue
		}
		if m.begin != nil {
			begins = append(begins, m)
		}
		due = &m
	}
	p.moments = p.moments[:keep]
	p.mu.Unlock()

	heardSec := float64(heard) / float64(p.rate)
	for _, b := range begins {
		p.sceneBeginShow(b.begin, float64(b.at)/float64(p.rate))
	}
	if due != nil {
		p.momentShow(*due)
	}
	if a := p.shown.pose; a != nil {
		// Every frame, as render sets it: a frame without one adds the
		// rack's own turn, which the scene's pose does not ask for.
		const deg = 180 / math.Pi
		p.rack.PoseSet([3]float64{a[0] * deg, a[1] * deg, a[2] * deg})
	}
	began := time.Now()
	f, err := p.rack.SceneFrame(size.X, size.Y)
	p.spentAdd(&p.spent.model, time.Since(began))
	began = time.Now()
	if err != nil {
		p.warn(err.Error())
	}
	if f == nil || p.draw == nil || p.drawErr {
		return false
	}
	p.draw.persistAdd(f)
	tr := p.pass.now(heardSec)
	if err := p.draw.frame(size, f, p.fx, tr, p.pass.hold); err != nil {
		p.drawErr = true
		// Said and kept; the frame is not drawn.
		return p.fail(err) == nil
	}
	p.pass.hold = false
	p.spentAdd(&p.spent.draw, time.Since(began))
	p.statsMu.Lock()
	p.frames.Frame(now)
	p.statsMu.Unlock()
	return true
}
