//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Voice module on the page (moduleVoice).

// voicePage is what its controls do.
func voicePage() modulePage {
	return modulePage{
		turned: map[string]func(float64){
			"syn-bend": hand.bendSet,
			"syn-atd":  func(float64) { lfo.update() },
			"syn-driv": keysToneUpdate, "syn-fold": keysToneUpdate, "syn-vowl": keysToneUpdate, "syn-mout": keysToneUpdate, "syn-feed": keysToneUpdate,
		},
		picked:   map[string]func(string){"syn-att": func(v string) { synth.Expression.Press.Dest = v; lfo.update() }},
		switched: map[string]func(bool){keysynth.FeedSwitch: feed.switchSet},
		screened: func(screen js.Value) { voiceCurve.screen = screen },
		frame:    voiceCurveDraw,
	}
}

// voiceCurve is the module's screen, the curve of the drive and the fold, and
// what it last showed.
var voiceCurve struct {
	screen     js.Value
	shown      keysynth.Voicing
	wide, high int
}

// voiceCurveDraw draws the curve if the knobs or its size have changed.
func voiceCurveDraw() {
	c := &voiceCurve
	if !c.screen.Truthy() || !onScreen.moduleOnScreen(VoiceCurveScreen) {
		return
	}
	w, h := c.screen.Get("clientWidth").Int(), c.screen.Get("clientHeight").Int()
	if w < 8 || h < 8 || w == c.wide && h == c.high && c.shown == synth.Voicing {
		return
	}
	c.wide, c.high, c.shown = w, h, synth.Voicing
	c.screen.Set("width", w)
	c.screen.Set("height", h)
	pen := c.screen.Call("getContext", "2d")
	pen.Set("strokeStyle", wanderColor(1))
	for _, l := range VoiceCurveLines(c.shown, float64(w), float64(h)) {
		pen.Set("globalAlpha", l.Alpha)
		pen.Set("lineWidth", l.Width)
		pen.Call("beginPath")
		for _, p := range l.Points {
			pen.Call("lineTo", p[0], p[1])
		}
		pen.Call("stroke")
	}
}
