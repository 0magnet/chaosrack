package scene

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/hearing"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// MaxLayers is how many layers a scene may draw at once. Each is a rack of
// its own, drawn every frame.
const MaxLayers = 8

// Program is a scene a host can call: through wazero in this process
// (Module), or through a browser's own WebAssembly in the page.
type Program interface {
	Init(ctx context.Context, setup scenekit.Setup) (scenekit.Plan, error)
	Frame(ctx context.Context, in scenekit.In) (scenekit.Out, error)
	Audio(ctx context.Context, at int64, n int) (l, r []float32, err error)
	Asset(ctx context.Context, name string) ([]byte, error)
	// Source names the scene in errors.
	Source() string
}

// Options are how a scene is played.
type Options struct {
	// FPS is the frame rate a render is drawn at; 0 where frames come as
	// the display draws them, as in the page.
	FPS, Width, Height int
	// Seconds is the render's length when one was given, 0 otherwise.
	Seconds float64
	// Live says the sound comes as it plays, not from a recording.
	Live bool
	// Controls are values for the scene's controls by name; the rest take
	// their defaults.
	Controls map[string]float64
	// DecodeTrack turns the scene's Track asset into samples at the rack's
	// rate. A scene with a track is refused without it.
	DecodeTrack func([]byte) (l, r []float32, err error)
	// ShaderPaint, where set, gives each rack a painter for its Shader
	// model on a GPU with no window (Offline.ShaderPaintSet), or nil.
	ShaderPaint func() func(s *sceneframe.Shader, w, h int) (*image.RGBA, error)
	// RackSet turns each layer's rack, as id and value, when it is made and
	// before the scene turns anything: render's --set. What the scene sets
	// wins.
	RackSet [][2]string
}

// Conductor runs a scene: it keeps its time and its controls, hears its
// sounds and keeps its beat, and asks it for each frame. What it answers is
// the host's to draw.
type Conductor struct {
	prog     Program
	plan     scenekit.Plan
	opt      Options
	rate     int
	loop     int64 // samples a loop lasts, 0 for a scene that is not one
	pos      int64 // samples played since the first frame
	zero     int64 // the sample T is 0 at
	frame    int
	first    int // the frame In.Frame is 0 at
	controls map[string]float64
	track    [2][]float32
	listen   map[string]*hearing.Listener
	beat     hearing.BeatTracker
	sheet    *scenekit.Sheet // keys that move the controls, if any
}

// Moment is one frame of a scene: what it was told, what it answered, and
// the sounds it heard, each Samples long.
type Moment struct {
	In    scenekit.In
	Out   scenekit.Out
	Heard map[string][2][]float32
	// Mix is everything the scene heard together.
	Mix [2][]float32
}

// NewConductor starts the scene in prog, played at rate samples a second
// with models to draw, and asks it for its plan.
func NewConductor(ctx context.Context, prog Program, opt Options, rate int, models []string) (*Conductor, error) {
	c := &Conductor{prog: prog, opt: opt, rate: rate, controls: map[string]float64{}}
	var err error
	c.plan, err = prog.Init(ctx, scenekit.Setup{
		ABI: scenekit.ABI, FPS: opt.FPS, Width: opt.Width, Height: opt.Height,
		SampleRate: rate, Seconds: opt.Seconds, Live: opt.Live, Models: models,
	})
	if err != nil {
		return nil, err
	}
	if l := c.plan.LoopSeconds; l > 0 {
		if opt.FPS > 0 {
			// A whole number of frames, so a rendered loop joins up.
			c.loop = int64(max(int(math.Round(l*float64(opt.FPS))), 1)) * int64(rate) / int64(opt.FPS)
		} else {
			c.loop = max(int64(math.Round(l*float64(rate))), 1)
		}
	}
	for _, ctl := range c.plan.Controls {
		c.controls[ctl.Name] = ctl.Default
	}
	for name, v := range opt.Controls {
		if err := c.SetControl(name, v); err != nil {
			return nil, err
		}
	}
	if c.plan.Keys != "" {
		b, err := prog.Asset(ctx, c.plan.Keys)
		if err != nil {
			return nil, err
		}
		var sh scenekit.Sheet
		if err := json.Unmarshal(b, &sh); err != nil {
			return nil, fmt.Errorf("scene %s: keys %s: %w", prog.Source(), c.plan.Keys, err)
		}
		if err := c.SetSheet(&sh); err != nil {
			return nil, err
		}
	}
	if t := c.plan.Track; t != nil {
		if opt.DecodeTrack == nil {
			return nil, fmt.Errorf("scene %s has a track and nothing here decodes it", prog.Source())
		}
		b, err := prog.Asset(ctx, t.Asset)
		if err != nil {
			return nil, err
		}
		if c.track[0], c.track[1], err = opt.DecodeTrack(b); err != nil {
			return nil, fmt.Errorf("scene %s: track %s: %w", prog.Source(), t.Asset, err)
		}
	}
	c.listen = map[string]*hearing.Listener{}
	for _, name := range c.Sounds() {
		c.listen[name] = hearing.NewListener(rate, c.plan.Spectrum, c.plan.Wave)
	}
	return c, nil
}

// Plan is the scene's plan.
func (c *Conductor) Plan() scenekit.Plan { return c.plan }

// Source names the scene.
func (c *Conductor) Source() string { return c.prog.Source() }

// Asset is the scene's asset name.
func (c *Conductor) Asset(ctx context.Context, name string) ([]byte, error) {
	return c.prog.Asset(ctx, name)
}

// Track is the scene's track decoded, nil without one.
func (c *Conductor) Track() (l, r []float32) { return c.track[0], c.track[1] }

// LoopSamples is how many samples the scene's loop lasts, 0 when it is not one.
func (c *Conductor) LoopSamples() int64 { return c.loop }

// Controls are the scene's controls as they stand, by name.
func (c *Conductor) Controls() map[string]float64 { return c.controls }

// SetControl turns the scene's control name to v, held to its range.
func (c *Conductor) SetControl(name string, v float64) error {
	i := slices.IndexFunc(c.plan.Controls, func(ctl scenekit.Control) bool { return ctl.Name == name })
	if i < 0 {
		return fmt.Errorf("scene %s has no control %q", c.prog.Source(), name)
	}
	c.controls[name] = controlHeld(c.plan.Controls[i], v)
	return nil
}

// controlHeld is v as control ctl can be: a toggle 0 or 1, a choice one of
// its options, a slider within its range.
func controlHeld(ctl scenekit.Control, v float64) float64 {
	switch ctl.Type {
	case scenekit.ControlToggle:
		return math.Round(min(max(v, 0), 1))
	case scenekit.ControlChoice:
		return math.Round(min(max(v, 0), float64(max(len(ctl.Options)-1, 0))))
	}
	if ctl.Max > ctl.Min {
		return min(max(v, ctl.Min), ctl.Max)
	}
	return v
}

// SetSheet has the controls follow sh's keys, or their knobs again for nil.
// Every track must name one of the scene's controls.
func (c *Conductor) SetSheet(sh *scenekit.Sheet) error {
	if sh != nil {
		for name := range sh.Tracks {
			if _, ok := c.controls[name]; !ok {
				return fmt.Errorf("scene %s: keys for %q, which is not one of its controls", c.prog.Source(), name)
			}
		}
	}
	c.sheet = sh
	return nil
}

// Sheet is the keys the controls follow, nil for none.
func (c *Conductor) Sheet() *scenekit.Sheet { return c.sheet }

// Seek moves the scene to t seconds, where its next frame is drawn: its
// track, its synth and its clock go there with it.
func (c *Conductor) Seek(t float64) { c.pos = c.zero + int64(math.Round(t*float64(c.rate))) }

// Time is where the next frame is drawn, in seconds.
func (c *Conductor) Time() float64 { return float64(c.pos-c.zero) / float64(c.rate) }

// keyed is the controls with the sheet's keys laid over the knobs, at t
// seconds or beat. A loop's keys play again each time round.
func (c *Conductor) keyed(t, beat float64) map[string]float64 {
	if c.sheet == nil || len(c.sheet.Tracks) == 0 {
		return c.controls
	}
	switch {
	case c.sheet.Beats:
		t = beat
	case c.loop > 0:
		t = float64(modInt64(int64(math.Round(t*float64(c.rate))), c.loop)) / float64(c.rate)
	}
	out := make(map[string]float64, len(c.controls))
	for _, ctl := range c.plan.Controls {
		out[ctl.Name] = c.controls[ctl.Name]
		if v, ok := c.sheet.Value(ctl.Name, t); ok {
			out[ctl.Name] = controlHeld(ctl, v)
		}
	}
	return out
}

// StartAfter makes the frames and samples already played a pass before the
// scene's time begins: T and Frame are 0 where they end.
func (c *Conductor) StartAfter(frames int, samples int64) {
	c.first, c.zero = frames, samples
}

// Sounds are the sounds the scene hears, by name.
func (c *Conductor) Sounds() []string {
	s := []string{scenekit.SoundIn}
	if c.plan.Track != nil {
		s = append(s, scenekit.SoundTrack)
	}
	if c.plan.Synth {
		s = append(s, scenekit.SoundSynth)
	}
	return append(s, scenekit.SoundMix)
}

// Step is the scene's next frame, n samples long, with l and r what the
// host hears over it.
func (c *Conductor) Step(ctx context.Context, l, r []float32, n int) (Moment, error) {
	at := c.pos - c.zero
	dt := float64(n) / float64(c.rate)
	in := scenekit.In{Frame: c.frame - c.first, T: float64(at) / float64(c.rate), DT: dt}
	if c.loop > 0 {
		in.Phase = float64(modInt64(at, c.loop)) / float64(c.loop)
	}
	heard := map[string][2][]float32{scenekit.SoundIn: {mixed(nil, l, n), mixed(nil, r, n)}}
	mixL, mixR := heard[scenekit.SoundIn][0], heard[scenekit.SoundIn][1]
	if c.plan.Track != nil {
		tl, tr := c.trackAt(at, n)
		heard[scenekit.SoundTrack] = [2][]float32{tl, tr}
		mixL, mixR = mixed(mixL, tl, n), mixed(mixR, tr, n)
	}
	if c.plan.Synth {
		yl, yr, err := c.synthAt(ctx, at, n)
		if err != nil {
			return Moment{}, err
		}
		heard[scenekit.SoundSynth] = [2][]float32{yl, yr}
		mixL, mixR = mixed(mixL, yl, n), mixed(mixR, yr, n)
	}
	heard[scenekit.SoundMix] = [2][]float32{mixL, mixR}
	in.Sound = map[string]scenekit.Sound{}
	for name, s := range heard {
		in.Sound[name] = c.listen[name].Hear(s[0], s[1], dt)
	}
	if c.plan.BPM > 0 {
		in.Beat = hearing.GridBeat(c.plan.BPM, c.plan.BeatOffset, in.T, dt)
	} else {
		in.Beat = c.beat.Next(c.listen[scenekit.SoundMix].TakeOnsets(), dt)
	}
	in.Controls = c.keyed(in.T, in.Beat.Count)
	out, err := c.prog.Frame(ctx, in)
	if err != nil {
		return Moment{}, err
	}
	if len(out.Layers) > MaxLayers {
		return Moment{}, fmt.Errorf("scene %s: %d layers, more than %d", c.prog.Source(), len(out.Layers), MaxLayers)
	}
	c.pos += int64(n)
	c.frame++
	return Moment{In: in, Out: out, Heard: heard, Mix: [2][]float32{mixL, mixR}}, nil
}

// spans are the stretches n samples from at cover, each as its position in
// the loop when the scene is one, split where the loop wraps.
func (c *Conductor) spans(at int64, n int) [][2]int64 {
	if c.loop == 0 {
		return [][2]int64{{at, int64(n)}}
	}
	var out [][2]int64
	for done := int64(0); done < int64(n); {
		pos := modInt64(at+done, c.loop)
		k := min(int64(n)-done, c.loop-pos)
		out = append(out, [2]int64{pos, k})
		done += k
	}
	return out
}

// trackAt is the track's n samples from at.
func (c *Conductor) trackAt(at int64, n int) (l, r []float32) {
	l, r = make([]float32, n), make([]float32, n)
	size := int64(len(c.track[0]))
	gain := float32(c.plan.Track.Gain)
	if gain == 0 {
		gain = 1
	}
	i := 0
	for _, sp := range c.spans(at, n) {
		for j := range sp[1] {
			pos := sp[0] + j
			if c.plan.Track.Loop && size > 0 {
				pos = modInt64(pos, size)
			}
			if pos >= 0 && pos < size {
				l[i], r[i] = c.track[0][pos]*gain, c.track[1][pos]*gain
			}
			i++
		}
	}
	return l, r
}

// synthAt is the scene's own sound, n samples from at.
func (c *Conductor) synthAt(ctx context.Context, at int64, n int) (l, r []float32, err error) {
	for _, sp := range c.spans(at, n) {
		sl, sr, err := c.prog.Audio(ctx, sp[0], int(sp[1]))
		if err != nil {
			return nil, nil, err
		}
		l, r = append(l, sl...), append(r, sr...)
	}
	return l, r, nil
}

func modInt64(a, b int64) int64 { return ((a % b) + b) % b }

// mixed is sig with add laid on it, both held to n samples and clipped.
func mixed(sig, add []float32, n int) []float32 {
	out := make([]float32, n)
	for i := range out {
		var x float32
		if i < len(sig) {
			x = sig[i]
		}
		if i < len(add) {
			x += add[i]
		}
		out[i] = max(-1, min(1, x))
	}
	return out
}
