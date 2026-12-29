//go:build !js

package scene

import (
	"context"
	"fmt"
	"image/color"
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenemask"
	"github.com/0magnet/chaosrack/pkg/transition"
)

// Player draws a scene: its Conductor asks the scene for each frame's
// layers, and the Player draws each on a rack of its own and lays them on
// the background, and plays the scene's sound with what it is fed.
type Player struct {
	*Conductor
	opt    Options
	back   color.RGBA
	loop   int // frames a loop lasts, 0 for a scene that is not one
	models []string
	layers []*layer
	fx     frameEffects
	frame  int
	trans  TransitionTracker
	shown  []byte // the last frame drawn, which a transition starting holds
	held   []byte // the picture a transition gives up
	canvas TransitionCanvas
	images *MaskImages
	// captions writes the scene's captions.
	captions rackhost.CaptionPainter
	panel    panelRise
}

// layer is one layer's rack and what it was last told, so a control is only
// turned when the scene changes it.
type layer struct {
	o      *rackhost.Offline
	model  string
	shader string
	// masked keeps the layer's mask levels.
	masked MaskLevels
	set    map[string]string
	routes map[string]string
}

// NewPlayer starts the scene in mod and asks it for its plan.
func NewPlayer(ctx context.Context, mod *Module, opt Options) (*Player, error) {
	p := &Player{opt: opt}
	probe, err := rackhost.NewOffline(opt.FPS)
	if err != nil {
		return nil, err
	}
	p.models = probe.Models()
	p.shaderPaintSet(probe)
	// Every layer is drawn on black, which add and screen need; the scene's
	// background goes under them all as they are laid down.
	probe.SetBackground(color.RGBA{A: 255})
	if err := rackSet(probe, opt.RackSet); err != nil {
		return nil, err
	}
	p.layers = []*layer{{o: probe, set: map[string]string{}, routes: map[string]string{}}}
	if p.Conductor, err = NewConductor(ctx, mod, opt, probe.SampleRate(), p.models); err != nil {
		return nil, err
	}
	p.images = MaskImagesNew(func(name string) ([]byte, error) { return mod.Asset(ctx, name) })
	p.canvas.Images = p.images
	if p.back, err = transition.ColorParse(p.plan.Background); err != nil {
		return nil, fmt.Errorf("scene %s: background: %w", mod.source, err)
	}
	if p.plan.LoopSeconds > 0 {
		p.loop = max(int(math.Round(p.plan.LoopSeconds*float64(opt.FPS))), 1)
	}
	return p, nil
}

// LoopFrames is how many frames the scene's loop lasts, 0 when it is not one.
func (p *Player) LoopFrames() int { return p.loop }

// Frames is how many frames the scene lasts by its plan, a loop or not, 0 when
// it does not say.
func (p *Player) Frames() int {
	if p.loop > 0 {
		return p.loop
	}
	return int(math.Round(p.plan.Seconds * float64(p.opt.FPS)))
}

// Preroll draws a loop once unrecorded, so its trails are as full where it
// starts as where it ends. T runs below 0 through it.
func (p *Player) Preroll(ctx context.Context) error {
	if p.loop == 0 || p.frame > 0 {
		return nil
	}
	p.StartAfter(p.loop, p.position(p.loop))
	for range p.loop {
		if _, _, _, err := p.Frame(ctx, nil, nil); err != nil {
			return err
		}
	}
	return nil
}

// Samples is how many samples the next frame stands for.
func (p *Player) Samples() int { return p.layers[0].o.Samples(p.frame) }

// position is the sample frame f starts at.
func (p *Player) position(f int) int64 { return int64(f) * int64(p.rate) / int64(p.opt.FPS) }

// Frame draws the next frame from l and r, what the host feeds over it
// (Samples long), and returns its RGB pixels and the sound it plays: the
// scene's sounds with what the racks played.
func (p *Player) Frame(ctx context.Context, l, r []float32) (px []byte, sl, sr []float32, err error) {
	n := p.Samples()
	m, err := p.Step(ctx, l, r, n)
	if err != nil {
		return nil, nil, nil, err
	}
	out, step, err := p.trans.Next(m.In, m.Out)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("scene %s: %w", p.Source(), err)
	}
	w, h := p.opt.Width, p.opt.Height
	covers := p.panelCovers(m.Out.RackUp)
	px = make([]byte, w*h*3)
	for i := range w * h {
		px[i*3], px[i*3+1], px[i*3+2] = p.back.R, p.back.G, p.back.B
	}
	sl, sr = m.Mix[0], m.Mix[1]
	for i, ly := range out.Layers {
		lr, err := p.layer(i)
		if err != nil {
			return nil, nil, nil, err
		}
		fail := func(err error) ([]byte, []float32, []float32, error) {
			return nil, nil, nil, fmt.Errorf("scene %s: layer %d: %w", p.Source(), i, err)
		}
		if err := lr.apply(ly, p.assetRead); err != nil {
			return fail(err)
		}
		listen := ly.Listen
		if listen == "" {
			listen = scenekit.SoundMix
		}
		s, ok := m.Heard[listen]
		if !ok {
			return fail(fmt.Errorf("listens to %q, which is not one of the scene's sounds %v", listen, p.Sounds()))
		}
		lr.o.CaptureSpeakersSet(ly.ListenSpeakers)
		lr.o.NotesQueue(layerNotes(m.Out.Keys, i))
		img, spl, spr, err := lr.o.Frame(w, h-covers, s[0], s[1])
		if err != nil && img == nil {
			return fail(err)
		}
		var lit []float32
		if m := ly.Mask; m != nil {
			if err := scenemask.Check(*m); err != nil {
				return fail(err)
			}
			if m.Shape == scenekit.MaskImage {
				if _, err := p.images.Image(m.Image); err != nil {
					return fail(err)
				}
			}
			lit = lr.lit(*m, w, h, p.images)
		}
		if err := blend(px, p.panel.above(img, len(px)), ly.Blend, 1-min(max(ly.Fade, 0), 1), lit); err != nil {
			return fail(err)
		}
		sl, sr = mixed(sl, spl, n), mixed(sr, spr, n)
	}
	if err := p.fx.apply(px, w, h, out.FX); err != nil {
		return nil, nil, nil, fmt.Errorf("scene %s: fx: %w", p.Source(), err)
	}
	if step.Start {
		p.held = append(p.held[:0], p.shown...)
	}
	if !step.LayerFade {
		p.canvas.Blend(px, p.held, w, h, step)
	}
	p.shown = append(p.shown[:0], px...)
	if err := p.panelDraw(px, covers, m.Out.RackUp); err != nil {
		return nil, nil, nil, fmt.Errorf("scene %s: %w", p.Source(), err)
	}
	if err := p.captionPaint(px, covers, out.Caption); err != nil {
		return nil, nil, nil, fmt.Errorf("scene %s: caption: %w", p.Source(), err)
	}
	p.frame++
	return px, sl, sr, nil
}

// captionPaint writes c on the finished frame px, in what the panel's covers rows
// leave of it, after the transition has kept its copy, so that a held picture
// holds no words.
func (p *Player) captionPaint(px []byte, covers int, c *scenekit.Caption) error {
	shown, fade, err := CaptionOf(c)
	if err != nil {
		return err
	}
	// The painter fades a caption over the second after its time is up.
	shown.Seconds = 1
	h := p.opt.Height - covers
	shown = CaptionInRoom(shown, float64(h)/float64(p.opt.Height))
	p.captions.Paint(&rackpic.Image{W: p.opt.Width, H: h, Px: px[:p.opt.Width*h*3]}, shown, 1+fade)
	return nil
}

// layerNotes are the notes of keys that layer i's rack plays.
func layerNotes(keys []scenekit.KeyNote, i int) []notesched.Note {
	var out []notesched.Note
	for _, k := range keys {
		if k.Layer != i || k.Midi < 0 || k.Midi > 127 {
			continue
		}
		vel := k.Vel
		if vel <= 0 {
			vel = 127
		}
		out = append(out, notesched.Note{Start: max(k.At, 0), Dur: max(k.Len, 0), Key: k.Midi, Velocity: min(vel, 127)})
	}
	return out
}

// rackSet turns o's controls as sets says, id and value.
func rackSet(o *rackhost.Offline, sets [][2]string) error {
	for _, s := range sets {
		if err := o.Set(s[0], s[1]); err != nil {
			return fmt.Errorf("--set: %w", err)
		}
	}
	return nil
}

// layer is layer i's rack, made when a scene first draws that many.
func (p *Player) layer(i int) (*layer, error) {
	for len(p.layers) <= i {
		o, err := rackhost.NewOffline(p.opt.FPS)
		if err != nil {
			return nil, err
		}
		p.shaderPaintSet(o)
		if err := rackSet(o, p.opt.RackSet); err != nil {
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
func (lr *layer) apply(ly scenekit.Layer, read func(name string) ([]byte, error)) error {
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
		v, err := ControlValue(ly.Set[id])
		if err != nil {
			return fmt.Errorf("set %s: %w", id, err)
		}
		if lr.set[id] == v || controlspec.HandOnly(id) {
			continue
		}
		if err := lr.o.Set(controlspec.SceneID(id), v); err != nil {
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
	if ly.Shader != "" && ly.Shader != lr.shader {
		if err := lr.o.SceneShader(ly.Shader, read); err != nil {
			return fmt.Errorf("shader %s: %w", ly.Shader, err)
		}
		lr.shader = ly.Shader
	}
	lr.o.SceneShaderSet(ly.ShaderSet)
	if ly.Pose != nil {
		lr.o.SetPose(*ly.Pose)
	}
	return nil
}

// assetRead is a file the scene carries.
func (p *Player) assetRead(name string) ([]byte, error) {
	return p.Asset(context.Background(), name)
}

// lit is how lit layer lr's mask m is at each pixel of a w by h frame.
func (lr *layer) lit(m scenekit.Mask, w, h int, images *MaskImages) []float32 {
	levels := lr.masked.Of(m, w, h, images)
	u := scenemask.UniformsOf(m, w, h)
	th := scenemask.Threshold(m.Phase, u.Soft)
	out := make([]float32, len(levels))
	for i, l := range levels {
		out[i] = scenemask.Lit(l, th, u.Soft)
	}
	return out
}

// blend lays src on dst by mode at strength a, and where lit is given,
// a pixel's lit share of it, as the player's layer pass does on the GPU.
func blend(dst, src []byte, mode string, a float64, lit []float32) error {
	if len(src) != len(dst) {
		return fmt.Errorf("drew %d bytes for a %d byte frame", len(src), len(dst))
	}
	if lit != nil && len(lit)*3 != len(dst) {
		return fmt.Errorf("a mask of %d pixels for a %d byte frame", len(lit), len(dst))
	}
	if a <= 0 {
		return nil
	}
	at := func(i int) float64 {
		if lit == nil {
			return a
		}
		return a * float64(lit[i/3])
	}
	switch mode {
	case "", scenekit.BlendAdd:
		for i, s := range src {
			dst[i] = byte(min(float64(dst[i])+at(i)*float64(s), 255))
		}
	case scenekit.BlendScreen:
		for i, s := range src {
			d := float64(dst[i])
			dst[i] = byte(255 - (255-d)*(255-at(i)*float64(s))/255)
		}
	case scenekit.BlendOver:
		// The layer keyed from its black, as render --alpha keys it: its
		// alpha is its brightest channel, so its pixels are premultiplied.
		for i := 0; i+2 < len(src); i += 3 {
			a := at(i)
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

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// shaderPaintSet gives o a painter for its Shader model where the host
// has one.
func (p *Player) shaderPaintSet(o *rackhost.Offline) {
	if p.opt.ShaderPaint == nil {
		return
	}
	if paint := p.opt.ShaderPaint(); paint != nil {
		o.ShaderPaintSet(paint)
	}
}
