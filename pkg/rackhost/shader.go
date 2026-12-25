package rackhost

import (
	"errors"
	"image"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/frametrace"
	"github.com/0magnet/chaosrack/pkg/hearing"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/shader"
)

// errShaderNeedsGPU is the Shader model's word on a picture drawn on the
// CPU: x11, the terminal and render.
var errShaderNeedsGPU = errors.New("the Shader model draws on the GPU: it needs GL ES 3 (the Gio window) or WebGL 2 (the page)")

// shaderView is the Shader model's state (attractor/shadermodel.go): the
// sound it hears, its clock, and the shader loaded from a file.
type shaderView struct {
	hearing *hearing.Shader
	read    int
	frame   shader.Frame
	clock   float64
	last    time.Time
	loaded  *shader.Program
	// sceneSet is the scene layer's ShaderSet, over what the knobs say.
	sceneSet map[string]float64
	bundled  map[string]*shader.Program
	shown    *shader.Program      // the program the knobs were last put at the defaults of
	pointer  shader.Pointer       // the mouse on the scene while the shader is the model
	model    string               // the model the feedback was drawn under (FeedbackClear)
	live     attractor.ShaderLive // its controls' motion and its script.js
	// notice says once what a newly loaded shader does without, on the
	// status line until noticeUntil.
	notice      string
	noticeUntil time.Time

	// paint draws a frame on a GPU with no window, for chaosrack render;
	// nil where there is none.
	paint func(s *sceneframe.Shader, w, h int) (*image.RGBA, error)

	mu     sync.Mutex // failed is set on the GPU's goroutine
	failed error
}

// ShaderLoad reads a shader file (pkg/shader) and puts the Shader model up
// with it on SHDR's FILE position. read gives the files beside it, such as
// an ISF file's vertex shader.
func (r *Rack) ShaderLoad(name string, src []byte, read func(name string) ([]byte, error)) error {
	defer func(start time.Time) { r.frames.probeEvent(start, time.Now(), frametrace.KindShader, "load "+name) }(time.Now())
	p, err := shader.ParseReadingVertex(name, src, read)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.shaders.loaded = p
	if len(p.Notes) > 0 {
		r.shaders.noticeSet(p.Name + ": " + strings.Join(p.Notes, "; "))
	}
	r.focusAll() // it stands only once
	r.mu.Unlock()
	if r.selector != "" {
		if err := r.Set(r.selector, "shader"); err != nil {
			return err
		}
	}
	return r.Set("shader-pick", strconv.Itoa(len(shader.BundledNames)))
}

// shaderKnob is a Shader knob's value, def where the rack has no such
// control (a catalog from before the model). Called with r.mu held.
func (r *Rack) shaderKnob(id string, def float64) float64 {
	if _, ok := r.byID[id]; !ok {
		return def
	}
	return r.number(id)
}

// shaderFrame is the Shader model's frame, for the model key, BEHIND or
// SKIN, or nil where none shows it. Called with r.mu held.
func (r *Rack) shaderFrame(key string, on bool) (*sceneframe.Shader, error) {
	behind := r.value("bg-visual") == "shader" && on && !listens(key) && !isTerminalModel(key)
	skin := r.value("skin-visual") == "shader" && on && attractor.SkinMeshKnown(key)
	if key != "shader" && !behind && !skin {
		return nil, nil
	}
	v := &r.shaders
	pick := int(r.shaderKnob("shader-pick", 0) + 0.5)
	var p *shader.Program
	if pick < len(shader.BundledNames) && pick >= 0 {
		name := shader.BundledNames[pick]
		if v.bundled[name] == nil {
			b, err := shader.Bundled(name)
			if err != nil {
				return nil, err
			}
			if v.bundled == nil {
				v.bundled = map[string]*shader.Program{}
			}
			v.bundled[name] = b
		}
		p = v.bundled[name]
	} else {
		p = v.loaded
	}
	if p == nil {
		return nil, errors.New("no shader file loaded: start the Gio window with --shader FILE")
	}

	if p != v.shown {
		// A shader newly picked: its knobs at its defaults, as the page puts them.
		v.shown = p
		v.clock, v.frame.Index = 0, 0
		defs, _ := attractor.ShaderKnobDefaults(p)
		for i, id := range attractor.ShaderKnobs {
			if _, ok := r.byID[id]; ok {
				_ = r.set(id, strconv.FormatFloat(defs[i], 'f', -1, 64)) //nolint:errcheck // within the knob's range
			}
		}
	}
	now := r.sound.now()
	dt := 1.0 / 60
	if !v.last.IsZero() {
		dt = min(max(now.Sub(v.last).Seconds(), 0), 0.25)
	}
	v.last = now
	if v.hearing == nil {
		v.hearing = hearing.NewShader(sampleRate)
		_, _, v.read = r.sound.since(math.MaxInt) // from now on
	}
	l, rt, next := r.sound.since(v.read)
	v.read = next
	snd := *v.hearing.Hear(l, rt, dt)
	// The GPU reads the rows after this returns; the hearing writes its own.
	snd.Raw, snd.Juiced, snd.Smooth, snd.Wave = slices.Clone(snd.Raw), slices.Clone(snd.Juiced), slices.Clone(snd.Smooth), slices.Clone(snd.Wave)
	speed := r.shaderKnob("shader-speed", 1)
	v.clock += dt * speed
	f := v.frame
	f.Time, f.TimeDelta, f.Index, f.SampleRate, f.Sound = v.clock, dt*speed, f.Index+1, sampleRate, &snd
	t := time.Now()
	y, mo, d := t.Date()
	f.Date = [4]float64{float64(y), float64(mo - 1), float64(d), float64(t.Hour()*3600+t.Minute()*60+t.Second()) + float64(t.Nanosecond())/1e9}
	knobs := make([]float64, len(attractor.ShaderKnobs))
	for i, id := range attractor.ShaderKnobs {
		knobs[i] = r.shaderKnob(id, 0.5)
	}
	f.Mouse = v.pointer.Mouse()
	f.Values = attractor.ShaderKnobValues(p, knobs)
	attractor.ShaderValuesSet(p, f.Values, v.sceneSet)
	turned, _ := v.live.ShaderStep(p, &f, dt*speed)
	for k, x := range turned {
		if id := attractor.ShaderKnobs[k]; r.hasControl(id) {
			_ = r.set(id, strconv.FormatFloat(x, 'f', -1, 64)) //nolint:errcheck // 0 to 1, within the knob's range
		}
	}
	v.frame = f
	fresh := v.model != "" && v.model != key
	v.model = key
	v.mu.Lock()
	err := v.failed
	v.mu.Unlock()
	if msg := v.live.Failed(); err == nil && msg != "" {
		err = errors.New(msg) // the shader draws on without its script
	} else if err == nil && v.notice != "" && time.Now().Before(v.noticeUntil) {
		err = errors.New(v.notice)
	}
	return &sceneframe.Shader{
		Program: p, Frame: f, Fade: r.shaderKnob("shader-mix", 1),
		Camera:        r.camFrame(),
		SkinOnly:      key != "shader" && !behind,
		FeedbackClear: fresh,
		Failed: func(err error) {
			v.mu.Lock()
			v.failed = err
			v.mu.Unlock()
		},
	}, err
}

// shaderScene is the pane when it is drawn whole: nothing with the rack off
// or no model, or the Shader model, which on the CPU is black and
// errShaderNeedsGPU. It hands the GPU's record shd, the Shader model's
// frame or BEHIND's. Called with r.scene.mu held.
func (r *Rack) shaderScene(key string, on bool, shd *sceneframe.Shader, err error, rec *sceneRecord, tint [3]float32, w, h int) (img *rackpic.Image, shown bool, _ error) {
	s := &r.scene
	black := func() *rackpic.Image { return &rackpic.Image{W: w, H: h, Px: make([]byte, 3*w*h)} }
	if key == "" || !on {
		s.setShown(nil)
		if rec != nil {
			rec.used = true
			return nil, true, nil
		}
		return black(), true, nil
	}
	if rec != nil {
		rec.frame.Shader = shd
	}
	if key != "shader" {
		return nil, false, nil
	}
	s.key, s.err = key, nil
	s.setShown(nil)
	if rec != nil {
		rec.used, rec.tint = true, tint
		return nil, true, err
	}
	if v := &r.shaders; v.paint != nil && shd != nil {
		m, perr := v.paint(shd, w, h)
		if perr == nil {
			return toRackImage(m), true, err
		}
		err = perr
	}
	if err == nil {
		err = errShaderNeedsGPU
	}
	return black(), true, err
}

// shaderPointer gives a hand on the scene, w by h with x, y from its top
// left, to the Shader model while it is the model, reporting whether it
// took it. Behind another model the hand turns that model.
func (r *Rack) shaderPointer(w, h int, x, y float64, kind string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	pt := &r.shaders.pointer
	if kind == "up" && pt.Pressed() {
		pt.Release()
		return true
	}
	if r.selector == "" || r.model() != "shader" || w <= 0 || h <= 0 {
		return false
	}
	switch kind {
	case "down":
		pt.Press(x, float64(h)-y, float64(w), float64(h))
	case "move":
		if !pt.Pressed() {
			return false
		}
		pt.Move(x, float64(h)-y, float64(w), float64(h))
	default:
		return false
	}
	p := r.shaders.shown
	if p == nil {
		return true
	}
	if kx, ky, fx, fy, ok := pt.PointKnobs(p.Controls); ok {
		ids := attractor.ShaderKnobs
		if _, has := r.byID[ids[kx]]; has {
			_ = r.set(ids[kx], strconv.FormatFloat(fx, 'f', -1, 64)) //nolint:errcheck // 0 to 1, within the knob's range
			_ = r.set(ids[ky], strconv.FormatFloat(fy, 'f', -1, 64)) //nolint:errcheck // 0 to 1, within the knob's range
		}
	}
	return true
}

// noticeSet shows msg on the status line for a few seconds. Called with
// the rack's mu held.
func (v *shaderView) noticeSet(msg string) {
	v.notice, v.noticeUntil = msg, time.Now().Add(8*time.Second)
}

// hasControl reports whether the rack has the control id. Called with
// r.mu held.
func (r *Rack) hasControl(id string) bool {
	_, ok := r.byID[id]
	return ok
}

// shaderBehind is bd, or where there is none, BEHIND's shader drawn by
// paint, for the picture drawn without a GPU window (rec nil). Called with
// r.mu held.
func (r *Rack) shaderBehind(bd *image.RGBA, key string, shd *sceneframe.Shader, rec *sceneRecord, w, h int) *image.RGBA {
	if bd != nil || rec != nil || r.shaders.paint == nil || shd == nil || key == "shader" || shd.SkinOnly {
		return bd
	}
	m, err := r.shaders.paint(shd, w, h)
	if err != nil {
		return nil
	}
	return m
}
