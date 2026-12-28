//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// The js-side half of the mode registry: the generate dispatch map and the
// <select> builder. Generators register here (one call, next to the mode's
// code) instead of adding a case to a 30-arm switch.

var modeGenerate = map[string]func(){}

func registerGenerate(key string, fn func()) { modeGenerate[key] = fn }

func init() {
	// The classics all share one loop, keyed by the flow registry.
	for _, k := range []string{"lorenz", "rossler", "chua", "aizawa", "sprott",
		"thomas", "halvorsen", "chen", "dadras", "burkeshaw",
		"arneodo", "chenlee", "dequanli", "threescroll", "wangsun", "lorenzmod2", "simone"} {
		registerGenerate(k, func() { generateClassic(k) })
	}
	registerGenerate("lissajou", liss.generateLissajou)
	registerGenerate("pong", pong.generatePong)
	registerGenerate("scopetext", ftext.generateScopeText)
	registerGenerate("bounceball", ball.generateBounceBall)
	registerGenerate("sprottmorph", morph.generateSprottMorph)
	registerGenerate("graphicartist", generateGraphicArtist)
	registerGenerate("hyperrossler", generateHyperRossler)
	registerGenerate("lu", generateLu)
	// The table of more flows (dynamics/moreflows.go), through the shared RK4.
	for _, f := range dynamics.MoreFlows {
		registerGenerate(f.Key, func() { integrate3D(float64(*f.DT), f.Deriv) })
	}
	registerNamedFlows()
	registerGenerate("sprotta", generateSprottA)
	registerGenerate("newtonleipnik", generateNewtonLeipnik)
	registerGenerate("rabinovich", generateRabinovich)
	registerGenerate("custom", custom.generateCustom)
	registerGenerate("polyhedron", generatePolyhedron)
	registerGenerate("chestahedron", generateChestahedron)
	registerGenerate("sacred", generateSacred)
	for key, m := range lineModels {
		registerGenerate(key, m.generate)
	}
	registerGenerate("pitchspiral", pspiral.generate)
	registerGenerate("quad", quadEmb.generate)
	registerGenerate(modelCoupledPair.Key, generateCoupledPair)
	registerGenerate("nestedcube", generateNestedCube)
	registerGenerate("turtle", turtle.generateTurtle)
	registerGenerate("globe", globe.generate)
	registerGenerate("torus", torus.generate)
	registerGenerate("magnetosphere", generateMagnetosphere)
	registerGenerate("stlfile", generateSTLFile)
	// spectrogram / xy are dispatched before the generate lookup
	// (textured plane / bypass paths in generateForMode).
}

// buildModeSelect populates the (empty in the template) #mode-select from the
// registry's modeGroups layout — the nested category/model knobs then derive
// their structure from the same element, as before. Takes the panel node
// because it runs while the panel is still DETACHED from the document
// (getElementById can't see it yet).
func buildModeSelect(panel js.Value) {
	sel := panel.Call("querySelector", "#mode-select")
	if !sel.Truthy() {
		return
	}
	for _, g := range modeGroups {
		og := dom.Doc.Call("createElement", "optgroup")
		og.Set("label", g.Label)
		for _, k := range g.Keys {
			opt := dom.Doc.Call("createElement", "option")
			opt.Set("value", k)
			opt.Set("textContent", modeInfo[k].Label)
			if k == defaultMode {
				opt.Set("selected", true)
			}
			og.Call("appendChild", opt)
		}
		sel.Call("appendChild", og)
	}
}
