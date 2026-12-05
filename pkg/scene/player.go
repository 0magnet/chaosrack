//go:build !js

package scene

import (
	"context"
	"encoding/hex"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// MaxLayers is how many layers a scene may draw at once. Each is a rack of
// its own, drawn every frame.
const MaxLayers = 8

// Options are how a scene is played.
type Options struct {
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
}

// Player draws a scene: it asks the scene for each frame's layers, draws each
// on a rack of its own and lays them on the background, and plays the
// scene's sound with what it is fed.
type Player struct {
	mod      *Module
	plan     scenekit.Plan
	opt      Options
	rate     int
	back     color.RGBA
	loop     int // frames a loop lasts, 0 for a scene that is not one
	start    int // the frame T is 0 at: after a loop's unrecorded pass
	models   []string
	layers   []*layer
	controls map[string]float64
	track    [2][]float32
	listen   map[string]*listener
	beat     beatTracker
	frame    int
}

// layer is one layer's rack and what it was last told, so a control is only
// turned when the scene changes it.
type layer struct {
	o      *rackhost.Offline
	model  string
	set    map[string]string
	routes map[string]string
}

// NewPlayer starts the scene in mod and asks it for its plan.
func NewPlayer(ctx context.Context, mod *Module, opt Options) (*Player, error) {
	p := &Player{mod: mod, opt: opt, controls: map[string]float64{}}
	probe, err := rackhost.NewOffline(opt.FPS)
	if err != nil {
		return nil, err
	}
	p.rate = probe.SampleRate()
	p.models = probe.Models()
	// Every layer is drawn on black, which add and screen need; the scene's
	// background goes under them all as they are laid down.
	probe.SetBackground(color.RGBA{A: 255})
	p.layers = []*layer{{o: probe, set: map[string]string{}, routes: map[string]string{}}}
	p.plan, err = mod.Init(ctx, scenekit.Setup{
		ABI: scenekit.ABI, FPS: opt.FPS, Width: opt.Width, Height: opt.Height,
		SampleRate: p.rate, Seconds: opt.Seconds, Live: opt.Live, Models: p.models,
	})
	if err != nil {
		return nil, err
	}
	if p.back, err = parseColor(p.plan.Background); err != nil {
		return nil, fmt.Errorf("scene %s: background: %w", mod.source, err)
	}
	if p.plan.LoopSeconds > 0 {
		p.loop = max(int(math.Round(p.plan.LoopSeconds*float64(opt.FPS))), 1)
	}
	for _, c := range p.plan.Controls {
		p.controls[c.Name] = c.Default
	}
	for name, v := range opt.Controls {
		if err := p.SetControl(name, v); err != nil {
			return nil, err
		}
	}
	if t := p.plan.Track; t != nil {
		if opt.DecodeTrack == nil {
			return nil, fmt.Errorf("scene %s has a track and nothing here decodes it", mod.source)
		}
		b, err := mod.Asset(ctx, t.Asset)
		if err != nil {
			return nil, err
		}
		if p.track[0], p.track[1], err = opt.DecodeTrack(b); err != nil {
			return nil, fmt.Errorf("scene %s: track %s: %w", mod.source, t.Asset, err)
		}
	}
	p.listen = map[string]*listener{}
	for _, name := range p.sounds() {
		p.listen[name] = newListener(p.rate, p.plan.Spectrum, p.plan.Wave)
	}
	return p, nil
}

// Plan is the scene's plan.
func (p *Player) Plan() scenekit.Plan { return p.plan }

// LoopFrames is how many frames the scene's loop lasts, 0 when it is not one.
func (p *Player) LoopFrames() int { return p.loop }

// Track is the scene's track decoded, nil without one.
func (p *Player) Track() (l, r []float32) { return p.track[0], p.track[1] }

// SetControl turns the scene's control name to v, held to its range.
func (p *Player) SetControl(name string, v float64) error {
	i := slices.IndexFunc(p.plan.Controls, func(c scenekit.Control) bool { return c.Name == name })
	if i < 0 {
		return fmt.Errorf("scene %s has no control %q", p.mod.source, name)
	}
	c := p.plan.Controls[i]
	switch c.Type {
	case scenekit.ControlToggle:
		v = math.Round(min(max(v, 0), 1))
	case scenekit.ControlChoice:
		v = math.Round(min(max(v, 0), float64(max(len(c.Options)-1, 0))))
	default:
		if c.Max > c.Min {
			v = min(max(v, c.Min), c.Max)
		}
	}
	p.controls[name] = v
	return nil
}

// Preroll draws a loop once unrecorded, so its trails are as full where it
// starts as where it ends. T runs below 0 through it.
func (p *Player) Preroll(ctx context.Context) error {
	if p.loop == 0 || p.frame > 0 {
		return nil
	}
	p.start = p.loop
	for range p.loop {
		if _, _, _, err := p.Frame(ctx, nil, nil); err != nil {
			return err
		}
	}
	return nil
}

// Samples is how many samples the next frame stands for.
func (p *Player) Samples() int { return p.layers[0].o.Samples(p.frame) }

// sounds are the sounds the scene hears, by name.
func (p *Player) sounds() []string {
	s := []string{scenekit.SoundIn}
	if p.plan.Track != nil {
		s = append(s, scenekit.SoundTrack)
	}
	if p.plan.Synth {
		s = append(s, scenekit.SoundSynth)
	}
	return append(s, scenekit.SoundMix)
}

// position is the sample frame f starts at.
func (p *Player) position(f int) int64 { return int64(f) * int64(p.rate) / int64(p.opt.FPS) }

// Frame draws the next frame from l and r, what the host feeds over it
// (Samples long), and returns its RGB pixels and the sound it plays: the
// scene's sounds with what the racks played.
func (p *Player) Frame(ctx context.Context, l, r []float32) (px []byte, sl, sr []float32, err error) {
	n := p.Samples()
	at := p.position(p.frame) - p.position(p.start)
	dt := float64(n) / float64(p.rate)
	in := scenekit.In{Frame: p.frame - p.start, T: float64(at) / float64(p.rate), DT: dt, Controls: p.controls}
	if p.loop > 0 {
		in.Phase = float64(mod(p.frame-p.start, p.loop)) / float64(p.loop)
	}
	heard := map[string][2][]float32{scenekit.SoundIn: {mixed(nil, l, n), mixed(nil, r, n)}}
	mixL, mixR := heard[scenekit.SoundIn][0], heard[scenekit.SoundIn][1]
	if p.plan.Track != nil {
		tl, tr := p.trackAt(at, n)
		heard[scenekit.SoundTrack] = [2][]float32{tl, tr}
		mixL, mixR = mixed(mixL, tl, n), mixed(mixR, tr, n)
	}
	if p.plan.Synth {
		yl, yr, err := p.synthAt(ctx, at, n)
		if err != nil {
			return nil, nil, nil, err
		}
		heard[scenekit.SoundSynth] = [2][]float32{yl, yr}
		mixL, mixR = mixed(mixL, yl, n), mixed(mixR, yr, n)
	}
	heard[scenekit.SoundMix] = [2][]float32{mixL, mixR}
	in.Sound = map[string]scenekit.Sound{}
	for name, s := range heard {
		in.Sound[name] = p.listen[name].hear(s[0], s[1], dt)
	}
	if p.plan.BPM > 0 {
		in.Beat = gridBeat(p.plan.BPM, p.plan.BeatOffset, in.T, dt)
	} else {
		in.Beat = p.beat.next(p.listen[scenekit.SoundMix].takeOnsets(), dt)
	}
	out, err := p.mod.Frame(ctx, in)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(out.Layers) > MaxLayers {
		return nil, nil, nil, fmt.Errorf("scene %s: %d layers, more than %d", p.mod.source, len(out.Layers), MaxLayers)
	}
	w, h := p.opt.Width, p.opt.Height
	px = make([]byte, w*h*3)
	for i := range w * h {
		px[i*3], px[i*3+1], px[i*3+2] = p.back.R, p.back.G, p.back.B
	}
	sl, sr = mixL, mixR
	for i, ly := range out.Layers {
		lr, err := p.layer(i)
		if err != nil {
			return nil, nil, nil, err
		}
		fail := func(err error) ([]byte, []float32, []float32, error) {
			return nil, nil, nil, fmt.Errorf("scene %s: layer %d: %w", p.mod.source, i, err)
		}
		if err := lr.apply(ly); err != nil {
			return fail(err)
		}
		listen := ly.Listen
		if listen == "" {
			listen = scenekit.SoundMix
		}
		s, ok := heard[listen]
		if !ok {
			return fail(fmt.Errorf("listens to %q, which is not one of the scene's sounds %v", listen, p.sounds()))
		}
		img, spl, spr, err := lr.o.Frame(w, h, s[0], s[1])
		if err != nil && img == nil {
			return fail(err)
		}
		if err := blend(px, img.Px, ly.Blend, 1-min(max(ly.Fade, 0), 1)); err != nil {
			return fail(err)
		}
		sl, sr = mixed(sl, spl, n), mixed(sr, spr, n)
	}
	p.frame++
	return px, sl, sr, nil
}

// spans are the stretches n samples from at cover, each as its position in
// the loop when the scene is one, split where the loop wraps.
func (p *Player) spans(at int64, n int) [][2]int64 {
	if p.loop == 0 {
		return [][2]int64{{at, int64(n)}}
	}
	size := p.position(p.loop)
	var out [][2]int64
	for done := int64(0); done < int64(n); {
		pos := modInt64(at+done, size)
		k := min(int64(n)-done, size-pos)
		out = append(out, [2]int64{pos, k})
		done += k
	}
	return out
}

// trackAt is the track's n samples from at.
func (p *Player) trackAt(at int64, n int) (l, r []float32) {
	l, r = make([]float32, n), make([]float32, n)
	size := int64(len(p.track[0]))
	gain := float32(p.plan.Track.Gain)
	if gain == 0 {
		gain = 1
	}
	i := 0
	for _, sp := range p.spans(at, n) {
		for j := range sp[1] {
			pos := sp[0] + j
			if p.plan.Track.Loop && size > 0 {
				pos = modInt64(pos, size)
			}
			if pos >= 0 && pos < size {
				l[i], r[i] = p.track[0][pos]*gain, p.track[1][pos]*gain
			}
			i++
		}
	}
	return l, r
}

// synthAt is the scene's own sound, n samples from at.
func (p *Player) synthAt(ctx context.Context, at int64, n int) (l, r []float32, err error) {
	for _, sp := range p.spans(at, n) {
		sl, sr, err := p.mod.Audio(ctx, sp[0], int(sp[1]))
		if err != nil {
			return nil, nil, err
		}
		l, r = append(l, sl...), append(r, sr...)
	}
	return l, r, nil
}

// layer is layer i's rack, made when a scene first draws that many.
func (p *Player) layer(i int) (*layer, error) {
	for len(p.layers) <= i {
		o, err := rackhost.NewOffline(p.opt.FPS)
		if err != nil {
			return nil, err
		}
		// A new layer joins on the frame the others are on.
		for range p.frame {
			if _, _, _, err := o.Frame(1, 1, nil, nil); err != nil {
				return nil, err
			}
		}
		p.layers = append(p.layers, &layer{o: o, set: map[string]string{}, routes: map[string]string{}})
	}
	return p.layers[i], nil
}

// apply turns the rack to what the scene says of the layer this frame.
func (lr *layer) apply(ly scenekit.Layer) error {
	if ly.Model != "" && ly.Model != lr.model {
		if err := lr.o.SelectModel(ly.Model); err != nil {
			return err
		}
		lr.model = ly.Model
		// A model's controls are its own: what was set for the last does not
		// carry over.
		clear(lr.set)
		clear(lr.routes)
	}
	for _, id := range sortedKeys(ly.Set) {
		v, err := controlValue(ly.Set[id])
		if err != nil {
			return fmt.Errorf("set %s: %w", id, err)
		}
		if lr.set[id] == v {
			continue
		}
		if err := lr.o.Set(id, v); err != nil {
			return err
		}
		lr.set[id] = v
	}
	for _, id := range sortedKeys(ly.Route) {
		spec := ly.Route[id]
		if lr.routes[id] == spec {
			continue
		}
		if err := lr.o.Route(id, spec); err != nil {
			return err
		}
		lr.routes[id] = spec
	}
	if ly.Pose != nil {
		lr.o.SetPose(*ly.Pose)
	}
	return nil
}

func mod(a, b int) int { return ((a % b) + b) % b }

func modInt64(a, b int64) int64 { return ((a % b) + b) % b }

func blend(dst, src []byte, mode string, a float64) error {
	if len(src) != len(dst) {
		return fmt.Errorf("drew %d bytes for a %d byte frame", len(src), len(dst))
	}
	if a <= 0 {
		return nil
	}
	switch mode {
	case "", scenekit.BlendAdd:
		for i, s := range src {
			dst[i] = byte(min(float64(dst[i])+a*float64(s), 255))
		}
	case scenekit.BlendScreen:
		for i, s := range src {
			d := float64(dst[i])
			dst[i] = byte(255 - (255-d)*(255-a*float64(s))/255)
		}
	case scenekit.BlendOver:
		// The layer keyed from its black, as render --alpha keys it: its
		// alpha is its brightest channel, so its pixels are premultiplied.
		for i := 0; i+2 < len(src); i += 3 {
			k := a * float64(max(src[i], src[i+1], src[i+2])) / 255
			for c := range 3 {
				dst[i+c] = byte(min(a*float64(src[i+c])+float64(dst[i+c])*(1-k), 255))
			}
		}
	default:
		return fmt.Errorf("blend %q is not add, screen or over", mode)
	}
	return nil
}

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

// controlValue is a scene's value for a control as --set takes it.
func controlValue(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64), nil
	case bool:
		if x {
			return "1", nil
		}
		return "0", nil
	}
	return "", fmt.Errorf("%v is not a number, a name or a switch", v)
}

// parseColor is #rrggbb, black when empty.
func parseColor(s string) (color.RGBA, error) {
	c := color.RGBA{A: 255}
	if s == "" {
		return c, nil
	}
	if len(s) != 7 || s[0] != '#' {
		return c, fmt.Errorf("%q is not #rrggbb", s)
	}
	rgb, err := hex.DecodeString(s[1:])
	if err != nil {
		return c, fmt.Errorf("%q is not #rrggbb", s)
	}
	c.R, c.G, c.B = rgb[0], rgb[1], rgb[2]
	return c, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
