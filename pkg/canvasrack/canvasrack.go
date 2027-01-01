// Package canvasrack is chaosrack drawn on one WebGL 2 canvas and nothing
// else: the reference a CX port is checked against (docs/canvas-only.md).
//
// The rack is pkg/rackhost, its panel is drawn by pkg/rackcanvas, as the Gio
// window draws it, and the model is the lines rackhost records for the GPU
// (pkg/sceneframe). This package composes the two with GL and asks a front
// end for five things only: a WebGL 2 context (GL), a place to keep settings
// (Store), pointer and key events on the canvas (Event), and, where there is
// any, audio in as sample frames (AudioIn) and a player that pulls the
// rack's sound out as sample frames (AudioOut). It uses no syscall/js;
// the browser half is pkg/canvasweb.
package canvasrack

import (
	"context"
	"errors"
	"image"
	"image/color"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/framegl"
	"github.com/0magnet/chaosrack/pkg/framestats"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// eventsQueued is how many events wait for a rack that is busy. More are
// dropped rather than stall the page.
const eventsQueued = 256

// audioQueued is how many chunks of audio wait to be handed to the rack.
const audioQueued = 64

// Rack is the rack on a canvas.
type Rack struct {
	rack  *rackhost.Rack
	store Store

	events chan glterm.TabSurfaceEvent
	// sceneTick asks for the model once a display frame (Frame).
	sceneTick chan struct{}

	mu    sync.Mutex
	size  image.Point
	scale float32
	pane  image.Rectangle // the model's pane in the panel, device pixels
	// covers are the parts of it that the panel has something over.
	covers []image.Rectangle

	// The GL side, under glMu: what Present and Frame share.
	glMu       sync.Mutex
	gl         GL
	draw       *framegl.Drawer
	panelNew   bool
	scene      *sceneframe.Frame
	sceneNew   bool
	composites framestats.Recorder
	// modelFrames are the composites that showed a new frame of the model.
	modelFrames framestats.Recorder
	drawSpent   time.Duration

	audio   chan []float32
	audioMu sync.Mutex
	// audioWrite is each open capture's: the rack's own, and Measure's.
	audioWrite map[int]func([]float32) error
	audioOpen  int // how many were opened

	// Sound out (audioout.go).
	outMu             sync.Mutex // one AudioOut at a time
	outPlaying        atomic.Bool
	outLeft, outRight [outChunk]float32

	// Fingers on the canvas (touch.go).
	touchMu sync.Mutex
	touch   touches
}

// New makes the rack, drawing with gl and keeping its settings in store,
// which may be nil. It sets the rack's capture (rackhost.CaptureStartSet), so
// make one Rack a process.
func New(gl GL, store Store) (*Rack, error) {
	r := &Rack{
		gl:        gl,
		store:     store,
		events:    make(chan glterm.TabSurfaceEvent, eventsQueued),
		sceneTick: make(chan struct{}, 1),
		audio:     make(chan []float32, audioQueued),
		scale:     1,
	}
	rackhost.CaptureStartSet(r.captureStart)
	// The page draws its model on black.
	rackhost.SceneBackgroundSet(color.RGBA{A: 255})
	rr, err := rackhost.New()
	if err != nil {
		return nil, err
	}
	r.rack = rr
	rr.SetSpeaker(speaker{r})
	// Until the page hands in audio the models draw what the rack plays.
	rr.CaptureSpeakersSet(true)
	if store != nil {
		rr.StoreSet(store)
	}
	r.settingsLoad()
	return r, nil
}

// Rack is the rack itself.
func (r *Rack) Rack() *rackhost.Rack { return r.rack }

// SampleRate is the rate AudioIn's frames are taken at.
func (r *Rack) SampleRate() int { return r.rack.SampleRate() }

// Run runs the panel and the model until ctx ends, saving the settings as
// they change.
func (r *Rack) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go r.audioRun(ctx)
	go r.settingsRun(ctx)
	// The panel stops on its quit keys (Q, Ctrl+C), which on a page with
	// nothing else to go back to start it again.
	for {
		s := &surface{r: r, done: make(chan struct{})}
		err := rackcanvas.Run(ctx, s, r.rack, rackcanvas.Options{
			Scene:        r.sceneDraw,
			ScenePaneSet: r.panePlace,
			SceneCoversSet: func(covers []image.Rectangle) {
				r.mu.Lock()
				r.covers = slices.Clone(covers)
				r.mu.Unlock()
			},
			SceneTick:    r.sceneTick,
			RefreshEvery: r.rack.RefreshEvery(),
		})
		if err != nil || ctx.Err() != nil {
			return err
		}
	}
}

// Event hands the panel a pointer or key event on the canvas, in device
// pixels. It does not wait, so it may be called from a browser's callback.
func (r *Rack) Event(e glterm.TabSurfaceEvent) {
	select {
	case r.events <- e:
	default:
	}
}

// Resize tells the rack the canvas is size device pixels, scale of them a
// CSS pixel.
func (r *Rack) Resize(size image.Point, scale float32) {
	r.mu.Lock()
	same := r.size == size && r.scale == scale
	r.size, r.scale = size, scale
	r.mu.Unlock()
	if !same {
		r.Event(glterm.TabSurfaceEvent{Kind: glterm.TabSurfaceResize, Size: size, Scale: scale})
	}
}

// AudioIn hands the rack a chunk of audio: interleaved left and right
// frames at SampleRate. It is the canvas rack's one way in for sound and
// does not wait, so it may be called from a browser's callback. The audio
// models draw it while the Mixer's CAP pins send it to the rack. From the
// first chunk on it is all they draw: the computer's sound, which is what a
// page hands in, has the rack's own in it.
func (r *Rack) AudioIn(frames []float32) {
	select {
	case r.audio <- append([]float32(nil), frames...):
	default:
	}
}

// audioRun hands the audio that comes in to the open capture, until ctx
// ends.
func (r *Rack) audioRun(ctx context.Context) {
	handed := false
	for {
		select {
		case <-ctx.Done():
			return
		case p := <-r.audio:
			if !handed {
				handed = true
				r.rack.CaptureSpeakersSet(false)
			}
			r.audioMu.Lock()
			writes := slices.Collect(maps.Values(r.audioWrite))
			r.audioMu.Unlock()
			for _, write := range writes {
				_ = write(p) //nolint:errcheck // the capture's write never fails
			}
		}
	}
}

// captureStart opens a capture (rackhost.CaptureStartSet): the audio
// handed to AudioIn, silence while there is none. The source asked for (the
// machine's sound or the microphone) makes no difference here: the page
// decides what it hands in.
func (r *Rack) captureStart(_ string, write func([]float32) error) (func(), error) {
	r.audioMu.Lock()
	defer r.audioMu.Unlock()
	if r.audioWrite == nil {
		r.audioWrite = map[int]func([]float32) error{}
	}
	r.audioOpen++
	n := r.audioOpen
	r.audioWrite[n] = write
	return func() {
		r.audioMu.Lock()
		delete(r.audioWrite, n)
		r.audioMu.Unlock()
	}, nil
}

// panePlace is rackcanvas.Options.ScenePaneSet: where the model goes.
func (r *Rack) panePlace(pane image.Rectangle) {
	r.mu.Lock()
	r.pane = pane
	r.mu.Unlock()
}

// sceneDraw is rackcanvas.Options.Scene: the model, recorded at its pane's
// full size for the GPU. The panel gets no picture, so its pane stays black
// under the lines.
func (r *Rack) sceneDraw(_, _ int) (*rackpic.Image, error) {
	r.mu.Lock()
	whole := image.Rectangle{Max: r.size}
	pane := r.pane.Intersect(whole)
	r.mu.Unlock()
	if pane.Dx() < 8 || pane.Dy() < 8 {
		r.sceneSet(nil)
		return nil, nil
	}
	f, err := r.rack.SceneFrameAmong(pane.Dx(), pane.Dy(), whole.Sub(pane.Min))
	switch {
	case err != nil:
		f = nil
	case f.Shader != nil && len(f.Cells) == 0:
		f, err = nil, errShaderLeftOut
	case picturesIn(f):
		// framegl draws no picture planes, so the CPU draws these models.
		var m *rackpic.Image
		if m, err = r.rack.ScenePlain(pane.Dx(), pane.Dy(), 1); err != nil {
			f = nil
		} else {
			f = &sceneframe.Frame{Image: m, Size: f.Size, Crossfade: f.Crossfade}
		}
	}
	r.sceneSet(f)
	return nil, err
}

// errShaderLeftOut is what the pane says for the Shader model
// (docs/canvas-only.md, "Left out").
var errShaderLeftOut = errors.New("the Shader model is drawn on the main page, not on this one")

// picturesIn reports whether f shows a picture on a plane: a terminal's
// screen, the spectrogram, the recurrence plot.
func picturesIn(f *sceneframe.Frame) bool {
	return f != nil && (picturesIn(f.Front) || slices.ContainsFunc(f.Cells, func(c sceneframe.Cell) bool { return len(c.Quads) > 0 }))
}

// sceneSet makes f the model the next Frame draws.
func (r *Rack) sceneSet(f *sceneframe.Frame) {
	r.glMu.Lock()
	r.scene, r.sceneNew = f, true
	if f != nil && f.Image == nil && r.draw != nil {
		r.draw.PersistAdd(f)
	}
	r.glMu.Unlock()
}

// Frame draws the canvas if the panel or the model changed since the last,
// and reports whether it drew, and asks for the model's next frame, so the
// model moves every display frame. Call it once a display frame
// (requestAnimationFrame), never from a callback that may not wait.
func (r *Rack) Frame() bool {
	select {
	case r.sceneTick <- struct{}{}:
	default:
	}
	r.mu.Lock()
	size, pane, covers := r.size, r.pane, r.covers
	r.mu.Unlock()
	r.glMu.Lock()
	defer r.glMu.Unlock()
	if !r.panelNew && !r.sceneNew || r.draw == nil {
		return false
	}
	began := time.Now()
	r.draw.Compose(size, pane, r.scene, r.sceneNew)
	for _, at := range covers {
		r.draw.PanelOver(size, at)
	}
	if r.sceneNew && r.scene != nil {
		r.modelFrames.Frame(began)
	}
	r.panelNew, r.sceneNew = false, false
	r.drawSpent += time.Since(began)
	r.composites.Frame(began)
	return true
}

// ModelFrameStats are the canvas's frames so far that showed a new frame of
// the model, which moves smoothly only when that is every frame.
func (r *Rack) ModelFrameStats() framestats.Report {
	r.glMu.Lock()
	defer r.glMu.Unlock()
	return r.modelFrames.Report("canvas-model")
}

// FrameStats are the canvas's frames so far: how often it was drawn, and
// the mean time a draw took on the CPU, in milliseconds.
func (r *Rack) FrameStats() (framestats.Report, float64) {
	r.glMu.Lock()
	defer r.glMu.Unlock()
	rep := r.composites.Report("canvas")
	mean := 0.0
	if rep.Frames > 0 {
		mean = float64(r.drawSpent.Microseconds()) / 1000 / float64(rep.Frames)
	}
	return rep, mean
}

// surface is the canvas as one run of rackcanvas draws on it.
type surface struct {
	r      *Rack
	done   chan struct{}
	closed sync.Once
}

func (s *surface) Events() <-chan glterm.TabSurfaceEvent { return s.r.events }

func (s *surface) Done() <-chan struct{} { return s.done }

func (s *surface) Size() (image.Point, float32) {
	s.r.mu.Lock()
	defer s.r.mu.Unlock()
	return s.r.size, s.r.scale
}

// Present uploads what changed of the panel to its texture.
func (s *surface) Present(img *image.RGBA, changed []image.Rectangle) {
	r := s.r
	r.glMu.Lock()
	defer r.glMu.Unlock()
	if r.draw == nil {
		d, err := framegl.DrawerNew(r.gl)
		if err != nil {
			return
		}
		r.draw = d
	}
	r.draw.PanelUpload(img, changed)
	r.panelNew = true
}

// KeyReleasesSet is a no-op: the canvas always sends releases.
func (*surface) KeyReleasesSet(bool) {}

func (s *surface) Close() { s.closed.Do(func() { close(s.done) }) }
