//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/oscilloscope"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Oscilloscope on the page (oscilloscope.go), drawn by the XY Scope's program.

// oscilloscopePage is the model, what its controls write, and its display.
type oscilloscopePage struct {
	knobs  map[string]*float32
	signal oscilloscope.Signal
	beam   oscilloscope.Beam
	raster *videoin.Frame // what signal is of, nil when it is of something else
	seq    uint64
	says   string
	face   js.Value
	last   float64 // when it was last drawn
}

var oscilloscopes = oscilloscopePage{says: OscilloscopeSaysPicture, knobs: func() map[string]*float32 {
	out := map[string]*float32{}
	for _, k := range modelOscilloscope.Knobs {
		v := k.Def
		out[k.ID] = &v
	}
	return out
}()}

func (o *oscilloscopePage) knob(id string) float64 { return float64(*o.knobs[id]) }

// draw is a frame of it.
func (o *oscilloscopePage) draw() {
	if !xy.ready {
		xy.initXY()
	}
	tube := OscilloscopeTube(o.knob, pictures.settings())
	land := o.beam.Land
	if !o.aim() {
		land = o.beam.Keep
	}
	aspect := stageAspect(gpu.width, gpu.height)
	tube.Apart = OscilloscopeApart(o.raster, float64(aspect))
	k := float32(OscilloscopeScale(float64(aspect)))
	look := signalLook{color: tube.Phosphor.Color(), brightest: true, deflect: [2]float32{k, k}}
	if aspect > 1 {
		look.deflect[0] /= aspect
	} else {
		look.deflect[1] *= aspect
	}
	if frameNowMs-o.last > oscilloscopeAwayMS {
		clearScreen() // of what another model left
	}
	o.last = frameNowMs
	phos.fade(tube.Phosphor)

	look.passes, look.apart = graticulePasses, true
	xy.beamDraw(tube.Lines(), look)
	look.passes, look.apart = tube.Passes(gpu.height), false
	xy.beamDraw(land(&tube, o.signal), look)
}

// hear has the signal be the sound as the XY Scope has it, at this model's knobs.
func (o *oscilloscopePage) hear() {
	at := [5]*float32{&xy.basisF, &xy.gain, &xy.winMS, &xy.lagMS, &xy.smoothF}
	for i, id := range [5]string{oscilloscopeBasis, oscilloscopeGain, oscilloscopeWindow, oscilloscopeLag, oscilloscopeSmooth} {
		was := *at[i]
		*at[i] = *o.knobs[id]
		defer func() { *at[i] = was }()
	}
	n := xy.rest(xy.hear(true), 1, 1)
	o.signal = append(o.signal[:0], xy.line[:n]...)
}

// oscilloscopeAwayMS is for how long it was not drawn once another model was.
const oscilloscopeAwayMS = 500

// graticulePasses are one line, whatever the focus.
var graticulePasses = linedraw.WidthPasses(1)

// aim has the signal be what INPUT asks for, and reports whether it is another.
func (o *oscilloscopePage) aim() bool {
	instead := ""
	switch OscilloscopeInputNow(o.knob) {
	case OscilloscopeSound:
		o.raster = nil
		o.hear()
		o.say(OscilloscopeSaysSound)
		return true
	case OscilloscopeInside:
		drawn := false
		o.signal, drawn, instead = insides.aim(o.signal[:0])
		o.raster = nil
		if drawn {
			o.say(OscilloscopeSaysLine)
			return true
		}
	}
	pictures.straightAt = frameNowMs
	f, live := cam.picture()
	if !live {
		cam.offSay(modelOscilloscope.Label)
	}
	o.say(OscilloscopePictureSays(live, instead))
	if f == o.raster && f.Seq == o.seq && live {
		return false
	}
	o.raster, o.seq = f, f.Seq
	o.signal = o.signal[:0].Raster(f)
	return true
}

// aim adds the line of the model inside to s, or says why there is none.
func (n *insideRack) aim(s oscilloscope.Signal) (out oscilloscope.Signal, drawn bool, instead string) {
	if !n.on {
		return s, false, OscilloscopeSaysNoModel
	}
	n.wantedAt = frameNowMs
	if n.made == 0 {
		return s, true, ""
	}
	sight := InsideSightOf(n.turn, n.stage.fit, InsideEye)
	fig := n.figure(OscilloscopeLineMost)
	if n.stage.surface != nil {
		fig.Surface = n.stage.solid
	}
	if out, drawn = OscilloscopeLine(s, fig, &sight); !drawn {
		instead = OscilloscopeSaysNoLine
	}
	return out, drawn, instead
}

func (o *oscilloscopePage) say(s string) {
	if s == o.says {
		return
	}
	if o.says = s; o.face.Truthy() {
		setDotText(o.face, s)
	}
}

// readoutAppend adds the display to the model's readout line.
func (o *oscilloscopePage) readoutAppend(host js.Value) {
	o.face = liveReadout(host, OscilloscopeReadout, dispFullChars, o.says, doc("ro."+OscilloscopeReadout))
}
