package attractor

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/outline"
	"github.com/0magnet/chaosrack/pkg/scope"
	"github.com/0magnet/chaosrack/pkg/takens"
)

// The outline of a model, for the Synth bay's outline wave (pkg/outline), on
// the page and a native rack alike.

// Why a model has no outline to play.
var (
	errOutlineSound  = errors.New("this model draws the sound: hold a chord and press FREEZE")
	errOutlineFlow   = errors.New("its path never closes")
	errOutlineDots   = errors.New("it is made of separate dots")
	errOutlineCurve  = errors.New("this model has no closed curve")
	errOutlineLetter = errors.New("one letter at a time: type a single one in its text")
	errOutlineArtist = errors.New("its curve does not close: set HmB, HmC and HmD to whole numbers")
	errOutlineLong   = errors.New("its lines are too many for one cycle: turn its counts down")
)

// outlineBright is the harmonic an outline's sound must be half under, or it
// is a buzz with no pitch.
const outlineBright = 48

// ModelOutline is model key's outline at its knobs' values, words being what
// Fourier Text writes, or why it has none.
func ModelOutline(key string, knob func(id string) float64, words string) (*outline.Cycle, error) {
	m := ModelOf(key)
	switch {
	case OutlineFreezes(key):
		return nil, errOutlineSound
	case key == "lissajou":
		return lissajousOutline(knob)
	case key == "graphicartist":
		return graphicArtistOutline(knob)
	case key == "scopetext":
		return letterOutline(words, int(knob("stext-harm")+0.5))
	case key == modelZetaPath.Key || key == modelEllipticCurve.Key:
		return cycledOutline(key, knob)
	case m.Lines != nil || m.Figure != nil:
		return wireframeOutline(key, knob)
	case dynamics.HasFlow(key):
		return nil, errOutlineFlow
	}
	if _, ok := dynamics.MapFor(key); ok {
		return nil, errOutlineDots
	}
	return nil, errOutlineCurve
}

// lissajousOutline is the figure at rest: three sines, each a harmonic.
func lissajousOutline(knob func(id string) float64) (*outline.Cycle, error) {
	var turns [3]int
	whole := 0
	for i, id := range []string{"lissajou-a", "lissajou-b", "lissajou-c"} {
		turns[i] = max(knobInt(knob(id)), 1)
		whole = greatestCommon(whole, turns[i])
	}
	c := &outline.Cycle{Note: 1}
	for a, n := range turns {
		n /= whole
		c.Harmonics = append(c.Harmonics, make([][3]complex128, max(n-len(c.Harmonics), 0))...)
		c.Harmonics[n-1][a] = -1i // a sine
	}
	return c, nil
}

func greatestCommon(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func graphicArtistOutline(knob func(id string) float64) (*outline.Cycle, error) {
	const steps = 2048
	g := NewGraphicArtist()
	for _, id := range GraphicArtistKnobs {
		g.Set(id, float32(knob(id)))
	}
	pts := make([]outline.Point, steps+1)
	g.Trace(len(pts), func(i int, x, y, z float64) { pts[i] = outline.Point{x, y, z} })
	reach, gap := 0.0, 0.0
	for a := range 3 {
		for _, p := range pts {
			reach = max(reach, math.Abs(p[a]))
		}
		gap = max(gap, math.Abs(pts[0][a]-pts[steps][a]))
	}
	if reach == 0 || gap > 1e-3*reach {
		return nil, errOutlineArtist
	}
	return outline.CycleSampled(pts[:steps]), nil
}

// letterOutline is the circuit the beam makes to write one letter, the way
// back between its strokes with it.
func letterOutline(words string, harmonics int) (*outline.Cycle, error) {
	strokes := scope.TextGlyphStrokes(strings.TrimSpace(words))
	if len(strokes) != 1 {
		return nil, errOutlineLetter
	}
	xy := scope.TextSynth(strokes[0], max(harmonics, 1), scopeTextRes)
	if len(xy) < 4 {
		return nil, errOutlineLetter
	}
	pts := make([]outline.Point, 0, len(xy)/2)
	for i := 0; i+1 < len(xy); i += 2 {
		pts = append(pts, outline.Point{xy[i], xy[i+1], 0})
	}
	if n := len(pts); pts[0] == pts[n-1] {
		pts = pts[:n-1]
	}
	return outline.CycleSampled(pts), nil
}

func wireframeOutline(key string, knob func(id string) float64) (*outline.Cycle, error) {
	fig, ok := ShapeFigure(key, knob, 0)
	if !ok || fig.Kind != FigureLines {
		return nil, errOutlineCurve
	}
	walk, err := outline.Route(fig.Points, fig.Edges)
	if errors.Is(err, outline.ErrRouteLong) {
		return nil, errOutlineLong
	}
	if err != nil {
		return nil, fmt.Errorf("no closed curve: %w", err)
	}
	c, ok := outline.CyclePolygon(walk)
	if !ok {
		return nil, errOutlineCurve
	}
	if c.ShareUnder(outlineBright) < 0.5 {
		return nil, errOutlineLong
	}
	return c, nil
}

// OutlineFreezes reports whether model key draws a sound whose figure FREEZE
// can make an outline of.
func OutlineFreezes(key string) bool { return key == "quad" || key == "takens" || key == "soundtube" }

// OutlineHeardSamples is how many of the newest samples FREEZE looks at.
const OutlineHeardSamples = 48000 * 3 / 10

// OutlineFreeze is the closed outline of the figure model key draws of the
// sound now: f as it last drew, or for Takens the newest of l and r at o.
func OutlineFreeze(key string, f SoundFigure, l, r []float32, o AudioOptions) (*outline.Cycle, outline.Closing, error) {
	var rate int
	var trail []outline.Point
	switch f := f.(type) {
	case *QuadEmbedding:
		rate, trail = f.SampleRate, f.Trail()
	case soundTube:
		rate, trail = f.Path.SampleRate, f.Path.Trail()
	default:
		if key != "takens" {
			return nil, outline.Closing{}, errOutlineCurve
		}
		rate, trail = max(o.SampleRate, 8000), takensTrail(l, r, o)
	}
	return outline.Heard(trail, float64(rate))
}

// takensTrail is the Takens embedding of l and r, a point a sample, oldest
// first.
func takensTrail(l, r []float32, o AudioOptions) []outline.Point {
	o = o.withDefaults("takens")
	proj, tau := o.projection("takens"), takens.TauSamples(o.Tau, o.SampleRate)
	mix, ch := proj.Matrix(), tapChanSel(o.Chan)
	n := min(len(l), len(r))
	var out []outline.Point
	for i := max(proj.Lags()*tau, n-OutlineHeardSamples); i < n; i++ {
		var delays [takens.DimMax]float32
		for lag := range proj.Dim {
			delays[lag] = tapFold(ch, l[i-lag*tau], r[i-lag*tau])
		}
		p := proj.Point(&mix, &delays)
		out = append(out, outline.Point{float64(p[0]), float64(p[1]), float64(p[2])})
	}
	return out
}

// cycledOutline is the waveform a CycledFigure has of its own.
func cycledOutline(key string, knob func(id string) float64) (*outline.Cycle, error) {
	f := NewSoundFigure(key)
	for _, k := range ModelOf(key).Knobs {
		f.Set(k.ID, float32(knob(k.ID)))
	}
	places := f.(CycledFigure).Cycle().Places
	if len(places) < 3 {
		return nil, errOutlineCurve
	}
	return outline.CycleSampled(places), nil
}
