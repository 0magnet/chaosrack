//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/dom"

// modulePages is what the page does for each module it builds, by the module's
// ID.
func modulePages() map[string]modulePage {
	engine := synthPage()
	return map[string]modulePage{
		moduleSynth.ID:      engine,
		moduleString.ID:     engine,
		moduleWave.ID:       engine,
		moduleNoise.ID:      engine,
		moduleFilter.ID:     engine,
		moduleAmp.ID:        engine,
		modulePlayer.ID:     player.page(),
		moduleDrums.ID:      drums.page(),
		moduleLooper.ID:     loops.page(),
		moduleWander.ID:     wandering.page(),
		moduleVoice.ID:      voicePage(),
		moduleEffects.ID:    effects.page(),
		moduleWobbulator.ID: effects.wobbulatorPage(),
		moduleSweep.ID:      effects.chainPage(&moduleSweep),
		moduleCrush.ID:      effects.chainPage(&moduleCrush),
		moduleBlend.ID:      effects.chainPage(&moduleBlend),
		moduleFreeze.ID:     effects.chainPage(&moduleFreeze),
		moduleBroadcast.ID:  broadcasts.page(),
		moduleSlowScan.ID:   slowScan.page(),
		moduleDrawnSound.ID: drawnSounds.page(),
		modulePicture.ID:    pictures.page(),
		moduleVideoScope.ID: videoScopes.page(),
		moduleLooks.ID:      looks.page(),
		moduleMeasure.ID:    rooms.page(),
	}
}

// buildInstruments builds the modules after the Matrix. Called once from Run,
// before the link is applied.
func buildInstruments() {
	matrix := dom.Doc.Call("getElementById", "tm-module")
	if matrix.Truthy() {
		modulesBuild("matrix", "", matrix.Get("parentNode"), matrix.Get("nextSibling"))
		modulesBuild("console", "record", matrix.Get("parentNode"), matrix.Get("nextSibling"))
	}
	if timing := dom.Doc.Call("getElementById", "timing-module"); timing.Truthy() {
		modulesBuild("timing", "scope 1", timing.Get("parentNode"), timing.Get("nextSibling"))
	}
}
