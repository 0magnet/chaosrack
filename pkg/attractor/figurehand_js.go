//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"

	"github.com/go-gl/mathgl/mgl32"

	"github.com/0magnet/chaosrack/pkg/dom"

	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// keyChord is what the Harmony Torus on show makes of a key.
func keyChord() harmony.KeyChord {
	if f, ok := surfaceShown().(ChordFigure); ok {
		return f.KeyChord()
	}
	return harmony.KeyChord{}
}

// surfaceShown is the figure on show, if it is one of surfaceModes and drawn.
func surfaceShown() SoundSurface {
	if s := surfaceModes[run.selectedMode]; s != nil {
		return s.figure
	}
	return nil
}

func (k *keyboard) noteOn(midi int) { k.noteOnAt(midi, 0, 1) }

// noteOnAt holds key midi down from audio time t0 at level, until noteOff: a
// note, or the chord the Harmony Torus's helper makes of it.
func (k *keyboard) noteOnAt(midi int, t0, level float64) {
	h := keyChord()
	if h.Notes == 0 {
		k.soundOn(midi, t0, level)
	} else if !k.hand.Holds(midi) {
		k.chordOn(midi, t0, level, h.Scale.Chord(midi, h.Notes))
	}
}

// chordOn holds notes under key midi.
func (k *keyboard) chordOn(midi int, t0, level float64, notes []int) {
	k.hand.Down(midi, notes)
	for _, n := range notes {
		if n >= keysynth.RangeLow && n <= keysynth.RangeHigh {
			k.soundOn(n, t0, level)
		}
	}
}

// noteOff lets key midi go, and the chord it was.
func (k *keyboard) noteOff(midi int) {
	for _, n := range k.hand.Up(midi) {
		k.soundOff(n)
	}
}

// figureHand is a hand playing the figure on show, where a knob of its own has
// it played rather than turned.
type figureHand struct{ held bool }

var playHand figureHand

// touch tells the figure where the hand is, and sounds what it makes of it.
func (g *figureHand) touch(clientX, clientY float64, kind string) bool {
	if kind == "up" {
		return g.leave()
	}
	f, ok := surfaceShown().(PlayedFigure)
	if !ok || viewSplit() {
		return false
	}
	px, py, w, h, ok := canvasPoint(clientX, clientY)
	if !ok {
		return false
	}
	mvp := mvpNow()
	see := func(p [3]float64) (x, y, near float64) {
		c := mvp.Mul4x1(mgl32.Vec4{float32(p[0]), float32(p[1]), float32(p[2]), 1})
		return float64((c.X()/c.W()*0.5 + 0.5) * w), float64((0.5 - c.Y()/c.W()*0.5) * h), float64(-c.W())
	}
	took := f.Touch(see, float64(px), float64(py), kind)
	figureSound(f)
	return took
}

// take has the figure played, if the press was on one that is.
func (g *figureHand) take(clientX, clientY float64) bool {
	g.held = g.touch(clientX, clientY, "down")
	return g.held
}

// letGo ends the touch.
func (g *figureHand) letGo() {
	if g.held {
		g.held = false
		g.touch(0, 0, "up")
	}
}

// chordTouch has the hand on the figure hold notes, and let go of the last.
func (k *keyboard) chordTouch(notes []int) {
	if k.hand.Is(ChordTouchKey, notes) {
		return
	}
	if k.hand.Holds(ChordTouchKey) {
		k.noteOff(ChordTouchKey)
	}
	if len(notes) > 0 {
		k.chordOn(ChordTouchKey, 0, 1, notes)
	}
}

// leave is the hand gone, from whichever figure had it: the model may have been
// changed under it.
func (g *figureHand) leave() (had bool) {
	for _, s := range surfaceModes {
		if f, ok := s.figure.(PlayedFigure); ok && f.Touch(nil, 0, 0, "up") {
			had = true
			figureSound(f)
		}
	}
	return had
}

// constantTouched turns knob id, which may be of a model whose bank is not built.
func constantTouched(id string, v float64) {
	if dom.Doc.Call("getElementById", id).Truthy() {
		setParamSlider(id, v)
		return
	}
	paramSetUnbuilt(id, strconv.FormatFloat(v, 'f', -1, 64))
}

// figureSound sounds what the hand on f makes.
func figureSound(f PlayedFigure) {
	switch f := f.(type) {
	case ChordFigure:
		keys.chordTouch(f.ChordTouched())
	case KnobFigure:
		for _, k := range f.KnobsTouched() {
			constantTouched(k.ID, k.Value)
		}
		if m, ok := f.(ModelFigure); ok {
			if key := m.ModelTouched(); key != "" {
				chooseModel(key)
			}
		}
	case StringFigure:
		stringSound.play(f.Stroke())
	}
}
