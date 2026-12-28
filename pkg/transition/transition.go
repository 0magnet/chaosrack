// Package transition is a crossfade between two pictures, by the kinds a scene
// may ask for (scenekit.Transition): its steps, the uniforms a GPU draws one by,
// and the same drawn on the CPU. Scenes and the Looks bay both play it.
package transition

import (
	"encoding/hex"
	"fmt"
	"image/color"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenemask"
)

// Step is what a host draws of a scene's transition on one frame.
type Step struct {
	// Kind is the transition playing, "" when none is. A morph draws
	// nothing of its own: it is in the layers Next answers.
	Kind string
	// Start is true on the frame one starts. The host keeps the picture it
	// showed last, to give up over the transition.
	Start bool
	// Progress is how far along it is, 0 up to 1, by the scene's time.
	Progress float64
	// Seconds is how long it lasts.
	Seconds float64
	// Color is what a fade goes through, Angle the way a wipe travels and
	// Zoom how far a zoom grows, as scenekit.Transition has them.
	Color [3]byte
	Angle float64
	Zoom  float64
	// Mask is what a mask transition reveals the new picture through.
	Mask scenekit.Mask
	// MaskImage is an image mask's picture, which a host that draws on the
	// GPU looks up (MaskImages) and sets here. Canvas reads its
	// own Images.
	MaskImage *scenemask.Image
	// LayerFade says it stands for a crossfade between two layers that the
	// scene draws itself. A host that draws every layer, as render does,
	// draws nothing for it. One that shows a layer at a time, as the page
	// does, dissolves the old picture by Progress, which follows the old
	// layer's Fade.
	LayerFade bool
}

// Kinds are the kinds a transition may be.
var Kinds = []string{
	scenekit.TransitionCut, scenekit.TransitionDissolve, scenekit.TransitionFade,
	scenekit.TransitionZoom, scenekit.TransitionWipe, scenekit.TransitionMorph,
	scenekit.TransitionMask, scenekit.TransitionPixelate, scenekit.TransitionRipple,
	scenekit.TransitionGlitch, scenekit.TransitionSlitscan,
}

// Of is tr with its defaults filled in: a cut for nil, a
// dissolve for no kind, TransitionSecondsDefault for no length, and an
// iris for a mask transition with no mask.
func Of(tr *scenekit.Transition) (scenekit.Transition, error) {
	if tr == nil {
		return scenekit.Transition{Kind: scenekit.TransitionCut}, nil
	}
	out := *tr
	if out.Kind == "" {
		out.Kind = scenekit.TransitionDissolve
	}
	if !slices.Contains(Kinds, out.Kind) {
		return out, fmt.Errorf("transition %q is not one of %s", out.Kind, strings.Join(Kinds, ", "))
	}
	if out.Seconds <= 0 {
		out.Seconds = scenekit.TransitionSecondsDefault
	}
	if out.Zoom <= 0 {
		out.Zoom = scenekit.TransitionZoomDefault
	}
	if out.Kind == scenekit.TransitionMask {
		if out.Mask == nil {
			out.Mask = &scenekit.Mask{Shape: scenekit.MaskIris}
		}
		if err := scenemask.Check(*out.Mask); err != nil {
			return out, fmt.Errorf("transition: %w", err)
		}
	}
	return out, nil
}

// StepOf is the first step of tr, whose defaults are filled in.
func StepOf(tr scenekit.Transition) (Step, error) {
	c, err := ColorParse(tr.Color)
	if err != nil {
		return Step{}, fmt.Errorf("transition color: %w", err)
	}
	step := Step{Kind: tr.Kind, Seconds: tr.Seconds, Color: [3]byte{c.R, c.G, c.B}, Angle: tr.Angle, Zoom: tr.Zoom}
	if tr.Mask != nil {
		step.Mask = *tr.Mask
	}
	return step, nil
}

// Parse reads a transition as a flag or a link gives it: a kind,
// with a color after a fade (fade:#ffffff), degrees after a wipe
// (wipe:90), a growth after a zoom (zoom:6) and a shape after a mask
// (mask:hex), with its count after another colon (mask:bars:12).
func Parse(spec string) (scenekit.Transition, error) {
	kind, arg, _ := strings.Cut(strings.TrimSpace(spec), ":")
	tr := scenekit.Transition{Kind: kind}
	if arg != "" {
		switch kind {
		case scenekit.TransitionFade:
			tr.Color = arg
		case scenekit.TransitionWipe, scenekit.TransitionZoom:
			v, err := strconv.ParseFloat(arg, 64)
			if err != nil {
				return tr, fmt.Errorf("transition %q: %q is not a number", spec, arg)
			}
			if kind == scenekit.TransitionWipe {
				tr.Angle = v * math.Pi / 180
			} else {
				tr.Zoom = v
			}
		case scenekit.TransitionMask:
			shape, count, _ := strings.Cut(arg, ":")
			tr.Mask = &scenekit.Mask{Shape: shape}
			if count != "" {
				n, err := strconv.Atoi(count)
				if err != nil {
					return tr, fmt.Errorf("transition %q: %q is not a whole number", spec, count)
				}
				tr.Mask.Count = n
			}
		default:
			return tr, fmt.Errorf("transition %q: %s takes nothing after a colon", spec, kind)
		}
	}
	full, err := Of(&tr)
	if err != nil {
		return tr, err
	}
	if _, err := StepOf(full); err != nil {
		return tr, err
	}
	return tr, nil
}

// kindIndex is kind as linedraw's TransitionKind numbers it.
func kindIndex(kind string) int32 {
	switch kind {
	case scenekit.TransitionFade:
		return linedraw.TransitionKindFade
	case scenekit.TransitionZoom:
		return linedraw.TransitionKindZoom
	case scenekit.TransitionWipe:
		return linedraw.TransitionKindWipe
	case scenekit.TransitionMask:
		return linedraw.TransitionKindMask
	case scenekit.TransitionPixelate:
		return linedraw.TransitionKindPixelate
	case scenekit.TransitionRipple:
		return linedraw.TransitionKindRipple
	case scenekit.TransitionGlitch:
		return linedraw.TransitionKindGlitch
	case scenekit.TransitionSlitscan:
		return linedraw.TransitionKindSlitscan
	}
	return linedraw.TransitionKindDissolve
}

// UniformsOf is the GPU pass that draws step on a w by h frame,
// the same that Canvas draws.
func UniformsOf(step Step, w, h int) linedraw.TransitionUniforms {
	u := linedraw.TransitionUniformsOf(kindIndex(step.Kind), step.Progress, w, h, step.Color, step.Angle, step.Zoom)
	if u.Kind == linedraw.TransitionKindMask {
		u.Mask = scenemask.UniformsOf(step.Mask, w, h)
		u.MaskThreshold = scenemask.Threshold(float64(u.Mix), u.Mask.Soft)
	}
	return u
}

// ColorParse is #rrggbb, black when empty.
func ColorParse(s string) (color.RGBA, error) {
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

// FrameWarp is src grown by zoom about the center and turned by turn
// radians, sampled bilinearly into dst, black outside src.
func FrameWarp(dst, src []byte, w, h int, zoom, turn float64) []byte {
	if cap(dst) < len(src) {
		dst = make([]byte, len(src))
	}
	dst = dst[:len(src)]
	if zoom <= 0 {
		zoom = 1
	}
	// Each pixel reads from where it was: turned back and shrunk toward the
	// center.
	c, s := math.Cos(-turn)/zoom, math.Sin(-turn)/zoom
	cx, cy := float64(w-1)/2, float64(h-1)/2
	at := func(x, y, ch int) float64 {
		if x < 0 || y < 0 || x >= w || y >= h {
			return 0
		}
		return float64(src[(y*w+x)*3+ch])
	}
	RowsInParallel(h, func(ya, yb int) {
		for y := ya; y < yb; y++ {
			dy := float64(y) - cy
			for x := range w {
				dx := float64(x) - cx
				sx, sy := cx+c*dx-s*dy, cy+s*dx+c*dy
				x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
				fx, fy := sx-float64(x0), sy-float64(y0)
				o := (y*w + x) * 3
				if x0 >= 0 && y0 >= 0 && x0+1 < w && y0+1 < h {
					// All four neighbors are inside: no bounds to check.
					w00, w01 := (1-fx)*(1-fy), fx*(1-fy)
					w10, w11 := (1-fx)*fy, fx*fy
					p := (y0*w + x0) * 3
					q := p + w*3
					for ch := range 3 {
						v := w00*float64(src[p+ch]) + w01*float64(src[p+3+ch]) + w10*float64(src[q+ch]) + w11*float64(src[q+3+ch])
						dst[o+ch] = byte(v + 0.5)
					}
					continue
				}
				for ch := range 3 {
					top := at(x0, y0, ch)*(1-fx) + at(x0+1, y0, ch)*fx
					bot := at(x0, y0+1, ch)*(1-fx) + at(x0+1, y0+1, ch)*fx
					dst[o+ch] = byte(top*(1-fy) + bot*fy + 0.5)
				}
			}
		}
	})
	return dst
}

// RowsInParallel splits rows 0 to h among the CPUs, each calling f with
// its half-open range.
func RowsInParallel(h int, f func(ya, yb int)) {
	n := min(runtime.GOMAXPROCS(0), max(h/16, 1))
	var wg sync.WaitGroup
	for i := range n {
		ya, yb := h*i/n, h*(i+1)/n
		wg.Go(func() { f(ya, yb) })
	}
	wg.Wait()
}
