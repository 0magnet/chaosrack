//go:build js && wasm && !canvasonly

package attractor

import (
	"sync"

	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/shader"
)

// ── Parameter definitions with slider ranges ─────────────────────────────────
//
// A model's parameters are its descriptor's Knobs (model.go). This is them as
// the panel uses them: each with the variable its control writes.

type paramDef struct {
	ID    string
	Label string
	Value *float32
	Def   float32
	Min   float32
	Max   float32
	Step  float32
}

// paramValues is the variable each parameter's control writes. A model the
// page draws from its descriptor alone (lineModels) has none here: its
// variables are its own.
var paramValues = map[string]*float32{
	"bif-depth": &bif.depth,

	"bounce-drift": &ball.Drift, "bounce-grav": &ball.Grav, "bounce-height": &ball.Height, "bounce-rest": &ball.Rest,

	"chestahedron-detail": &chest.detailF, "chestahedron-form": &chest.formF, "chestahedron-morph": &chest.morphF,

	"fvf-duty": &fvf.duty, "fvf-fmax": &fvf.fMax, "fvf-fmin": &fvf.fMin, "fvf-gain": &fvf.gain,
	"fvf-glide": &fvf.glide, "fvf-mix": &fvf.mix, "fvf-offset": &fvf.offset,

	"ga-la": &ga.levelA, "ga-lb": &ga.levelB, "ga-ld": &ga.levelD,
	"ga-hb": &ga.harmB, "ga-hc": &ga.harmC, "ga-hd": &ga.harmD,
	"ga-wa": &ga.waveA, "ga-wb": &ga.waveB, "ga-wc": &ga.waveC, "ga-wd": &ga.waveD,
	"ga-yb": &ga.syncB, "ga-yc": &ga.syncC, "ga-yd": &ga.syncD, "ga-ps": &ga.split,
	"ga-slb": &ga.slipB, "ga-slc": &ga.slipC, "ga-sld": &ga.slipD,

	"globe-dim": &globe.dimF, "globe-lat": &globe.latF, "globe-lon": &globe.lonF,
	"globe-par": &globe.spiralF, "globe-rev": &globe.revF, "globe-twist": &globe.twistF,

	"harmony-fat": surfaceKnob("harmony", "harmony-fat"), "harmony-follow": surfaceKnob("harmony", "harmony-follow"),
	"harmony-look": surfaceKnob("harmony", "harmony-look"), "songsphere-look": surfaceKnob("songsphere", "songsphere-look"),
	"harmony-names": surfaceKnob("harmony", "harmony-names"), "harmony-path": surfaceKnob("harmony", "harmony-path"),
	"harmony-chord": surfaceKnob("harmony", "harmony-chord"), "harmony-key": surfaceKnob("harmony", "harmony-key"),
	"string-play": surfaceKnob("string", "string-play"), "string-note": surfaceKnob("string", "string-note"), "string-ring": surfaceKnob("string", "string-ring"),
	"string-stiff": surfaceKnob("string", "string-stiff"), "string-slow": surfaceKnob("string", "string-slow"),
	"harmony-scale": surfaceKnob("harmony", "harmony-scale"), "harmony-play": surfaceKnob("harmony", "harmony-play"),

	"lattice-shape": &lat.shapeF, "lattice-spin": &lat.spinF, "lattice-tilt": &lat.tiltF,

	"lissajou-a": &liss.a, "lissajou-b": &liss.b, "lissajou-c": &liss.c,

	"nestedcube-dim": &nestedCube.dimF,

	"pitchspiral-avg": &pspiral.avgF, "pitchspiral-chan": &pspiral.chanF, "pitchspiral-link": &pspiral.linkF,
	"pitchspiral-range": &pspiral.rangeF, "pitchspiral-rise": &pspiral.riseF, "pitchspiral-top": &pspiral.topF,

	"polar-chan": &polar.chanF, "polar-drive": &polar.drive, "polar-gain": &polar.gain, "polar-map": &polar.mapF, "polar-win": &polar.win,

	"polyhedron-dim": &poly.dimF, "polyhedron-kis": &poly.kisF, "polyhedron-morph": &poly.morphF,
	"polyhedron-op": &polyOpF, "polyhedron-p": &poly.pF, "polyhedron-q": &poly.qF,

	"pong-pad-l": &pong.potL, "pong-pad-r": &pong.potR, "pong-paddle": &pong.PaddleH,
	"pong-skill": &pong.AISkill, "pong-speed": &pong.BallSpeed,

	"quad-lag": &quadEmb.lagF, "quad-lock": &quadEmb.lockF, "quad-round": &quadEmb.roundF, "quad-turn": &quadEmb.turnF, "quad-view": &quadEmb.viewF,
	"quad-win": &quadEmb.winF, "quad-xw": &quadEmb.xwF, "quad-yw": &quadEmb.ywF, "quad-zw": &quadEmb.zwF,

	"rec-dim": &rp.dim, "rec-eps": &rp.eps, "rec-src": &rp.src, "rec-win": &rp.win,

	"rta-avg": &rta.avgF, "rta-chan": &rta.chanF, "rta-frac": &rta.fracF,
	"rta-hold": &rta.holdF, "rta-range": &rta.rangeF, "rta-top": &rta.topF,

	"soundtube-loud": surfaceKnob("soundtube", "soundtube-loud"), "soundtube-round": surfaceKnob("soundtube", "soundtube-round"),
	"soundtube-thick": surfaceKnob("soundtube", "soundtube-thick"), "soundtube-turn": surfaceKnob("soundtube", "soundtube-turn"),
	"soundtube-win": surfaceKnob("soundtube", "soundtube-win"), "soundtube-look": surfaceKnob("soundtube", "soundtube-look"),

	"songsphere-apart": surfaceKnob("songsphere", "songsphere-apart"), "songsphere-fade": surfaceKnob("songsphere", "songsphere-fade"),
	"songsphere-follow": surfaceKnob("songsphere", "songsphere-follow"), "songsphere-keep": surfaceKnob("songsphere", "songsphere-keep"),
	"songsphere-lag": surfaceKnob("songsphere", "songsphere-lag"), "songsphere-wide": surfaceKnob("songsphere", "songsphere-wide"),

	"bands-dim": surfaceKnob("bands", "bands-dim"), "bands-dots": surfaceKnob("bands", "bands-dots"),
	"bands-drift": surfaceKnob("bands", "bands-drift"), "bands-names": surfaceKnob("bands", "bands-names"),
	"bands-notes": surfaceKnob("bands", "bands-notes"), "bands-share": surfaceKnob("bands", "bands-share"),
	"bands-look": surfaceKnob("bands", "bands-look"), "bands-values": surfaceKnob("bands", "bands-values"),

	"coupled-couple": coupledPage.knobs["coupled-couple"], "coupled-differ": coupledPage.knobs["coupled-differ"],
	"coupled-flow": coupledPage.knobs["coupled-flow"], "coupled-listen": coupledPage.knobs["coupled-listen"],
	"coupled-nudge": coupledPage.knobs["coupled-nudge"], "coupled-view": coupledPage.knobs["coupled-view"],

	"padic-look": surfaceKnob("padic", "padic-look"), "padic-slew": surfaceKnob("padic", "padic-slew"),
	"padic-dim": surfaceKnob("padic", "padic-dim"), "padic-levels": surfaceKnob("padic", "padic-levels"),
	"padic-move": surfaceKnob("padic", "padic-move"), "padic-names": surfaceKnob("padic", "padic-names"),
	"padic-prime": surfaceKnob("padic", "padic-prime"), "padic-slide": surfaceKnob("padic", "padic-slide"),

	"unitdist-look": surfaceKnob("unitdist", "unitdist-look"),
	"unitdist-dim":  surfaceKnob("unitdist", "unitdist-dim"), "unitdist-names": surfaceKnob("unitdist", "unitdist-names"),
	"unitdist-set": surfaceKnob("unitdist", "unitdist-set"), "unitdist-size": surfaceKnob("unitdist", "unitdist-size"),
	"unitdist-step": surfaceKnob("unitdist", "unitdist-step"), "unitdist-sweep": surfaceKnob("unitdist", "unitdist-sweep"),

	"chair-levels": surfaceKnob("chair", "chair-levels"), "chair-lit": surfaceKnob("chair", "chair-lit"),
	"chair-marks": surfaceKnob("chair", "chair-marks"), "chair-shift": surfaceKnob("chair", "chair-shift"),
	"chair-spread": surfaceKnob("chair", "chair-spread"),

	"zeta-dim": surfaceKnob("zeta", "zeta-dim"), "zeta-from": surfaceKnob("zeta", "zeta-from"),
	"zeta-long": surfaceKnob("zeta", "zeta-long"), "zeta-names": surfaceKnob("zeta", "zeta-names"),
	"zeta-sigma": surfaceKnob("zeta", "zeta-sigma"),

	"elliptic-a": surfaceKnob("elliptic", "elliptic-a"), "elliptic-b": surfaceKnob("elliptic", "elliptic-b"),
	"elliptic-names": surfaceKnob("elliptic", "elliptic-names"), "elliptic-over": surfaceKnob("elliptic", "elliptic-over"),
	"elliptic-point": surfaceKnob("elliptic", "elliptic-point"), "elliptic-prime": surfaceKnob("elliptic", "elliptic-prime"),
	"elliptic-steps": surfaceKnob("elliptic", "elliptic-steps"),

	"foldless-bend":   surfaceKnob("foldless", "foldless-bend"),
	"foldless-sheets": surfaceKnob("foldless", "foldless-sheets"), "foldless-wide": surfaceKnob("foldless", "foldless-wide"),

	"billiard-aim": surfaceKnob("billiard", "billiard-aim"), "billiard-bend": surfaceKnob("billiard", "billiard-bend"),
	"billiard-bounces": surfaceKnob("billiard", "billiard-bounces"), "billiard-start": surfaceKnob("billiard", "billiard-start"),
	"billiard-table": surfaceKnob("billiard", "billiard-table"),

	"billiard3-bend": surfaceKnob("billiard3", "billiard3-bend"), "billiard3-bounces": surfaceKnob("billiard3", "billiard3-bounces"),
	"billiard3-room": surfaceKnob("billiard3", "billiard3-room"), "billiard3-start": surfaceKnob("billiard3", "billiard3-start"),
	"billiard3-tilt": surfaceKnob("billiard3", "billiard3-tilt"), "billiard3-turn": surfaceKnob("billiard3", "billiard3-turn"),

	"flatchord-beside": surfaceKnob("flatchord", "flatchord-beside"), "flatchord-count": surfaceKnob("flatchord", "flatchord-count"),
	"flatchord-dim": surfaceKnob("flatchord", "flatchord-dim"), "flatchord-hear": surfaceKnob("flatchord", "flatchord-hear"),
	"flatchord-pick": surfaceKnob("flatchord", "flatchord-pick"),

	"dcover-dim": surfaceKnob("dcover", "dcover-dim"), "dcover-gap": surfaceKnob("dcover", "dcover-gap"),
	"dcover-loop": surfaceKnob("dcover", "dcover-loop"), "dcover-net": surfaceKnob("dcover", "dcover-net"),

	"mandelbrot-x":     surfaceKnob("mandelbrot", "mandelbrot-x"),
	"mandelbrot-y":     surfaceKnob("mandelbrot", "mandelbrot-y"),
	"mandelbrot-bulb":  surfaceKnob("mandelbrot", "mandelbrot-bulb"),
	"mandelbrot-edge":  surfaceKnob("mandelbrot", "mandelbrot-edge"),
	"mandelbrot-round": surfaceKnob("mandelbrot", "mandelbrot-round"),
	"mandelbrot-steps": surfaceKnob("mandelbrot", "mandelbrot-steps"),
	"mandelbrot-dim":   surfaceKnob("mandelbrot", "mandelbrot-dim"),
	"hopf-rings":       surfaceKnob("hopf", "hopf-rings"),
	"hopf-torus":       surfaceKnob("hopf", "hopf-torus"),
	"hopf-tori":        surfaceKnob("hopf", "hopf-tori"),
	"hopf-turn":        surfaceKnob("hopf", "hopf-turn"),
	"hopf-ring":        surfaceKnob("hopf", "hopf-ring"),
	"hilbert-order":    surfaceKnob("hilbert", "hilbert-order"),
	"hilbert-bend":     surfaceKnob("hilbert", "hilbert-bend"),
	"hilbert-dim":      surfaceKnob("hilbert", "hilbert-dim"),
	"hilbert-show":     surfaceKnob("hilbert", "hilbert-show"),
	"hilbert-names":    surfaceKnob("hilbert", "hilbert-names"),

	RuttColor: &rutt.colorF, RuttContrast: &rutt.contrastF, RuttDisplace: &rutt.dispF, RuttLines: &rutt.linesF, RuttSource: &rutt.srcF,
	RuttStep: &rutt.stepF, RuttThresh: &rutt.threshF, RuttWindow: &rutt.winF,

	"sacred-detail": &sacredK.detailF, "sacred-dim": &sacredK.dimF, "sacred-form": &sacredK.formF, "sacred-morph": &sacredK.morphF,

	"sect-axis": &sect.axisF, "sect-dir": &sect.dirF, "sect-pos": &sect.posF, "sect-view": &sect.viewF,

	"shader-mix": &shd.mixF, "shader-pick": &shd.pickF, "shader-speed": &shd.speedF,
	"shader-a": &shd.knobF[0], "shader-b": &shd.knobF[1], "shader-c": &shd.knobF[2], "shader-d": &shd.knobF[3],
	"shader-e": &shd.knobF[4], "shader-f": &shd.knobF[5], "shader-g": &shd.knobF[6], "shader-h": &shd.knobF[7],

	"smorph-rate": &morph.rate, "smorph-sys": &morph.sysKnob,

	"spect-axis": &spectCtl.axisF, "spect-chan": &spectCtl.chanF, "spect-dft": &spectCtl.dftf, "spect-max": &spectCtl.maxF,
	"spect-min": &spectCtl.minF, "spect-ovl": &spectCtl.ovlF, "spect-scale": &spectCtl.scaleF, "spect-win": &spectCtl.winF,

	"stereo-align": &stereo.align, "stereo-axes": &stereo.axesF, "stereo-gain": &stereo.gain, "stereo-grat": &stereo.grat,
	"stereo-hold": &stereo.hold, "stereo-hyst": &stereo.hyst, "stereo-lvl": &stereo.lvl, "stereo-span": &stereo.span,
	"stereo-tau": &stereo.tau, "stereo-tcpl": &stereo.tcpl, "stereo-tpos": &stereo.tpos, "stereo-trig": &stereo.trig,
	"stereo-trun": &stereo.trun, "stereo-tsrc": &stereo.tsrc, "stereo-vg": &stereo.vgain, "stereo-width": &stereo.width, "stereo-win": &stereo.win,

	"stext-harm": &ftext.harm,

	"takens-axes": &emb.axesF, "takens-chan": &emb.chanF, "takens-dim": &emb.dimF, "takens-gain": &emb.gain,
	"takens-smooth": &takensSmoothF, "takens-tau": &emb.tau, "takens-turn": &emb.turnF, "takens-win": &emb.win,

	"torus-R": &torus.major, "torus-dim": &torus.dimF, "torus-r": &torus.minor, "torus-roll": &torus.rollF,
	"torus-slices": &torus.slicesF, "torus-stacks": &torus.stacksF,

	"turtle-cam": &turtle.camF, "turtle-cap": &turtle.capF, "turtle-cycle": &turtle.cycleF, "turtle-dim": &turtle.dimF,
	"turtle-mod": &turtle.modF, "turtle-mul": &turtle.mulF, "turtle-seq": &turtle.seqF, "turtle-tint": &turtle.tintF,
	"turtle-trail": &turtle.trailF, "turtle-turn": &turtle.turnF, "turtle-view": &turtle.viewF,

	"wfall-chan": &wfall.chanF, "wfall-depth": &wfall.depthF, "wfall-fft": &wfall.fftF, "wfall-lines": &wfall.linesF, "wfall-range": &wfall.rangeF,
	"wfall-src": &wfall.srcF, "wfall-step": &wfall.stepF, "wfall-swap": &wfall.swapF, "wfall-top": &wfall.topF,

	"xf-avg": &xf.avgF, "xf-coh": &xf.cohF, "xf-frac": &xf.fracF, "xf-range": &xf.rangeF, "xf-show": &xf.showF, "xf-swap": &xf.swapF,

	"xy-basis": &xy.basisF, "xy-gain": &xy.gain, "xy-lag": &xy.lagMS, "xy-persist": &xy.persist, "xy-smooth": &xy.smoothF, "xy-win": &xy.winMS,
}

// The descriptors' knobs as the panel's code asks for them: attractorParams
// are each model's parameters, and by a parameter's id paramLabels its
// positions' names (ModelKnob.Names), paramRingLabels what is printed round
// its dial (ModelKnob.Ring), quietParams the ones that rebuild nothing when
// turned, and linkSkippedParams the ones no link carries.
//
// The systems' own constants are pkg/dynamics's, whose vector fields read
// them, so nothing without a browser needs this file for their ranges.
var (
	attractorParams   = map[string][]paramDef{}
	paramLabels       = map[string][]string{}
	paramRingLabels   = map[string][]string{}
	quietParams       = map[string]bool{}
	linkSkippedParams = map[string]bool{}
)

func init() {
	for mode, m := range modelsByKey {
		var rows []paramDef
		for i, k := range m.Knobs {
			value := paramValues[k.ID]
			if lm := lineModels[mode]; lm != nil {
				value = &lm.knobs[i]
			}
			rows = append(rows, paramDef{k.ID, k.Label, value, k.Def, k.Min, k.Max, k.Step})
			if k.Names != nil {
				paramLabels[k.ID] = k.Names
			}
			if k.Ring != nil {
				paramRingLabels[k.ID] = k.Ring
			}
			if k.Quiet {
				quietParams[k.ID] = true
			}
			if k.Unlinked {
				linkSkippedParams[k.ID] = true
			}
		}
		for _, p := range dynamics.Params(mode) {
			rows = append(rows, paramDef{p.ID, p.Label, p.Value, p.Def, p.Min, p.Max, p.Step})
			if _, ok := dynamics.SteerParam(p.ID); ok {
				quietParams[p.ID] = true // the run goes on, into being held or let go
			}
		}
		if rows != nil {
			attractorParams[mode] = rows
		}
	}
}

// turtlePhysParams are the weight controls. They are not in attractorParams
// because they are not the figure's: they are the Physics group's
// (homedmods_js.go).
var turtlePhysParams = func() (out []paramDef) {
	field := map[string]*float32{
		"turtle-grav": &turtle.gravF, "turtle-fric": &turtle.fricF,
		"turtle-bounce": &turtle.bounceF, "turtle-spin": &turtle.spinF,
	}
	for _, k := range TurtlePhysicsKnobs { // turtlewalk.go, which a native rack starts them from
		out = append(out, paramDef{k.ID, k.Label, field[k.ID], k.Def, k.Min, k.Max, k.Step})
	}
	return out
}()

// linkCarries reports whether a link carries p: one that is off its default,
// and not a shader dropped on the page, which nobody else has.
func linkCarries(p paramDef) bool {
	if *p.Value == p.Def || linkSkippedParams[p.ID] {
		return false
	}
	return p.ID != "shader-pick" || int(*p.Value+0.5) < len(shader.BundledNames)
}

// helpFor is what a parameter's knob DOES, keyed by its id: its entry in the
// manual (parameters.md, as p.<id>), or else the generated sentence for one of
// a system's own constants.
//
// The tooltip machinery names a control by where it sits — "Stereo ▸ smth ▸
// knob" — which answers "what am I hovering" and not "what is this for". On a
// panel whose labels are four characters because that is what fits under a
// dial, the second question is the one that goes unanswered: "smth" is
// unguessable, and so are algn, drv, τ and vg until someone reads the source.
// So a label that is an abbreviation spells the word out, and every entry says
// what turning it does rather than restating the name.
func helpFor(id string) string {
	if h := doc("p." + paramDocID(id)); h != "" {
		return h
	}
	if h := systemConstantHelp()[id]; h != "" {
		return h
	}
	return frontEndConstantHelp()[id]
}

// frontEndConstantHelp is constantHelp for the constants whose rows are in
// this package rather than pkg/dynamics — Lü, Newton-Leipnik, the Sprott
// flows, the maps — quoted only where the label is found, since a mode's rows
// can include controls that are not its constants. Built on first use: the
// rows are added by the init functions of other files.
var frontEndConstantHelp = sync.OnceValue(func() map[string]string {
	out := map[string]string{}
	for mode, ps := range attractorParams {
		for _, p := range ps {
			if _, ok := systemConstantHelp()[p.ID]; ok {
				continue
			}
			if h := quotedConstantHelp(mode, p.Label); h != "" {
				out[p.ID] = h
			}
		}
	}
	return out
})
