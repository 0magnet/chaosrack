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

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/meters"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// MaxLayers is how many layers a scene may draw at once. Each is a rack of
// its own, drawn every frame.
const MaxLayers = 8

// bandWindow is how many samples the audio bands are measured over, the
// window the Mod matrix measures over (rackhost's colorFFT).
const bandWindow = 1024

// Player draws a scene: it asks the scene for each frame's layers, draws each
// on a rack of its own and lays them on the background.
type Player struct {
	mod    *Module
	plan   scenekit.Plan
	fps    int
	w, h   int
	back   color.RGBA
	loop   int // frames a loop lasts, 0 for a scene that is not one
	models []string
	layers []*layer
	bands  attractor.ModBands
	heard  [2][]float32 // the newest bandWindow samples played
	frame  int
}

// layer is one layer's rack and what it was last told, so a control is only
// turned when the scene changes it.
type layer struct {
	o      *rackhost.Offline
	model  string
	set    map[string]string
	routes map[string]string
}

// NewPlayer starts the scene in mod for frames w by h at fps, a render of
// seconds (0 when the scene decides), and asks it for its plan.
func NewPlayer(ctx context.Context, mod *Module, fps, w, h int, seconds float64) (*Player, error) {
	p := &Player{mod: mod, fps: fps, w: w, h: h}
	probe, err := rackhost.NewOffline(fps)
	if err != nil {
		return nil, err
	}
	p.models = probe.Models()
	// Every layer is drawn on black, which add and screen need; the scene's
	// background goes under them all as they are laid down.
	probe.SetBackground(color.RGBA{A: 255})
	p.layers = []*layer{{o: probe, set: map[string]string{}, routes: map[string]string{}}}
	p.plan, err = mod.Init(ctx, scenekit.Setup{FPS: fps, Width: w, Height: h, Seconds: seconds, Models: p.models})
	if err != nil {
		return nil, err
	}
	if p.back, err = parseColor(p.plan.Background); err != nil {
		return nil, fmt.Errorf("scene %s: background: %w", mod.source, err)
	}
	if p.plan.LoopSeconds > 0 {
		p.loop = max(int(math.Round(p.plan.LoopSeconds*float64(fps))), 1)
	}
	return p, nil
}

// Plan is the scene's plan.
func (p *Player) Plan() scenekit.Plan { return p.plan }

// LoopFrames is how many frames the scene's loop lasts, 0 when it is not one.
func (p *Player) LoopFrames() int { return p.loop }

// Samples is how many samples the next frame stands for.
func (p *Player) Samples() int { return p.layers[0].o.Samples(p.frame) }

// SampleRate is the rate the samples are counted at.
func (p *Player) SampleRate() int { return p.layers[0].o.SampleRate() }

// Frame draws the next frame from l and r, the capture over it (Samples
// long), and returns its RGB pixels and the sound the layers played with
// the capture.
func (p *Player) Frame(ctx context.Context, l, r []float32) (px []byte, sl, sr []float32, err error) {
	in := scenekit.In{Frame: p.frame, T: float64(p.frame) / float64(p.fps), Audio: p.levels()}
	if p.loop > 0 {
		in.Phase = float64(p.frame%p.loop) / float64(p.loop)
	}
	out, err := p.mod.Frame(ctx, in)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(out.Layers) > MaxLayers {
		return nil, nil, nil, fmt.Errorf("scene %s: %d layers, more than %d", p.mod.source, len(out.Layers), MaxLayers)
	}
	px = make([]byte, p.w*p.h*3)
	for i := range p.w * p.h {
		px[i*3], px[i*3+1], px[i*3+2] = p.back.R, p.back.G, p.back.B
	}
	n := p.Samples()
	sl, sr = mixed(nil, l, n), mixed(nil, r, n)
	for i, ly := range out.Layers {
		lr, err := p.layer(i)
		if err != nil {
			return nil, nil, nil, err
		}
		if err := lr.apply(ly); err != nil {
			return nil, nil, nil, fmt.Errorf("scene %s: layer %d: %w", p.mod.source, i, err)
		}
		img, spl, spr, err := lr.o.Frame(p.w, p.h, l, r)
		if err != nil && img == nil {
			return nil, nil, nil, fmt.Errorf("scene %s: layer %d: %w", p.mod.source, i, err)
		}
		if err := blend(px, img.Px, ly.Blend, 1-min(max(ly.Fade, 0), 1)); err != nil {
			return nil, nil, nil, fmt.Errorf("scene %s: layer %d: %w", p.mod.source, i, err)
		}
		sl, sr = mixed(sl, spl, n), mixed(sr, spr, n)
	}
	p.hear(sl, sr)
	p.frame++
	return px, sl, sr, nil
}

// layer is layer i's rack, made when a scene first draws that many.
func (p *Player) layer(i int) (*layer, error) {
	for len(p.layers) <= i {
		o, err := rackhost.NewOffline(p.fps)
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

// levels are the bands heard so far, as scenekit.In.Audio gives them.
func (p *Player) levels() map[string][]float32 {
	out := map[string][]float32{}
	one := make([]float32, attractor.ModBandCount)
	for _, ch := range []string{"mono", "L", "R"} {
		lv := make([]float32, attractor.ModBandCount)
		for b := range lv {
			clear(one)
			one[b] = 1
			lv[b] = p.bands.Value(ch, one)
		}
		out[ch] = lv
	}
	return out
}

// hear measures the bands of what was just played, as the Mod matrix does.
func (p *Player) hear(l, r []float32) {
	for i, s := range [][]float32{l, r} {
		p.heard[i] = append(p.heard[i], s...)
		p.heard[i] = p.heard[i][max(len(p.heard[i])-bandWindow, 0):]
	}
	if len(p.heard[0]) < bandWindow {
		return
	}
	k := attractor.FollowFrames(1 / float64(p.fps))
	ml, mr := meters.ComputeFFTMagsPair(p.heard[0], p.heard[1])
	sr := p.SampleRate()
	bl, br := attractor.ComputeBands(ml, sr), attractor.ComputeBands(mr, sr)
	mono := make([]float32, len(bl))
	for i := range mono {
		mono[i] = (bl[i] + br[i]) / 2
	}
	p.bands.Store("L", bl, k)
	p.bands.Store("R", br, k)
	p.bands.Store("mono", mono, k)
}

// blend lays src, a layer drawn on black, on dst at opacity a.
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
