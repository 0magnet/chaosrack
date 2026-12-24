//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/frametrace"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// setPowerState stops or resumes the model. Off blanks the canvas but keeps
// the panel, and the frame loop goes on for the rack's own work — the scopes,
// the audio tap, the meters (renderLoop) — so on has no loop to restart.
//
// Driven by the Console's Power switch. It used to be the first detent of
// the model category knob — powering the rack down looked like choosing a
// model called OFF — and when that knob went to the rows, the rack's own
// power came back to the Rack group where the frame's other controls are.
func setPowerState(on bool) {
	defer func() {
		if manualPowerHook != nil && !modelWin.moving {
			manualPowerHook(on) // on the manual page, the model's window
		}
		if sw := dom.Doc.Call("getElementById", "power-sw"); sw.Truthy() && sw.Get("checked").Bool() != on {
			sw.Set("checked", on)
		}
	}()
	if on {
		run.stopped = false
		updateInfoOverlay() // Info is the model again, not the manual
		return
	}
	run.stopped = true
	clearScreen()
	glctx.GL.Call("clear", glctx.Types.DepthBufferBit)
	updateInfoOverlay() // and the manual, now there is no model to describe
}

// attachSelMarquee puts a character display over a <select>, reading its
// current option: the model name under a bay's MODEL knob. The select stays
// under it, click-through, so a click still opens the list. A name longer than
// the display scrolls through it a character at a time, the way a character
// module scrolls, after a pause on its start.
//
// Counted in characters, not measured: the overlay it replaces read its text's
// width on every change, which was a forced layout in the middle of a model
// change.
//
// picker is the list the click opens, if it is not sel itself: a merged
// bay's MODEL knob turns a select of one category's models, and its display
// opens one of every model in the bay (bayPicker).
func attachSelMarquee(sel, picker js.Value) {
	parent := picker.Get("parentNode")
	if !parent.Truthy() {
		return
	}
	wrap := dom.Doc.Call("createElement", "span")
	wrap.Set("className", "selwrap")
	parent.Call("insertBefore", wrap, picker)
	wrap.Call("appendChild", picker)
	win := dotDisplayN("", false, dispFullChars)
	win.Get("classList").Call("add", "selmarq")
	wrap.Call("appendChild", win)
	var loop []rune
	pos, hold := 0, 0
	show := func() {
		if len(loop) == 0 {
			return
		}
		out := make([]rune, dispFullChars)
		for i := range out {
			out[i] = loop[(pos+i)%len(loop)]
		}
		setDotText(win, string(out))
	}
	upd := func() {
		txt := ""
		if idx := sel.Get("selectedIndex").Int(); idx >= 0 {
			txt = displayText(sel.Get("options").Index(idx).Get("text").String())
		} else {
			txt = categoryOffLabel // on no position: the bay is off
		}
		loop, pos, hold = []rune(txt), 0, marqueeHold
		if len(loop) > dispFullChars {
			loop = append(loop, []rune("   ")...)
		} else {
			loop = nil
			setDotText(win, txt)
		}
		show()
	}
	dom.On(sel, "change", func(this js.Value, a []js.Value) any { upd(); return nil })
	pclock.onTick(func() {
		if len(loop) == 0 {
			return
		}
		if hold > 0 {
			hold--
			return
		}
		pos = (pos + 1) % len(loop)
		if pos == 0 {
			hold = marqueeHold
		}
		show()
	})
	upd()
}

// A scrolling name moves a character on every tick of the panel's clock
// (panelclock.go), so it repaints on frames the panel repaints anyway, and
// rests marqueeHold ticks at its start.
const marqueeHold = 7

func updateInfoOverlay() {
	overlay := dom.Doc.Call("getElementById", "info-overlay")
	if overlay.IsNull() || overlay.IsUndefined() {
		return
	}
	showInfo := dom.Doc.Call("getElementById", "show-info")
	if showInfo.IsNull() || showInfo.IsUndefined() || !showInfo.Get("checked").Bool() {
		return
	}
	mode := grid.panelMode()
	text, ok := attractorDescriptions[mode]
	if !ok {
		text = mode
	}
	// The turtle path knows something specific about the figure currently on
	// screen — whether it closes, drifts or screws away — which the static
	// description cannot say.
	if mode == "turtle" && run.selectedMode == "turtle" {
		if label := turtle.shapeLabel(); label != "" {
			text += "\n\n" + label
		}
	}
	writeInfo(overlay, text) // and the manual for the bay being worked at (infomanual_js.go)
	info.updateInfoTitle()   // a window left open while the model changes says which one it describes
}

// setCellBlank keeps a control on the panel whether or not it does anything
// at the moment. A cell with nothing to do for this model, or at these
// settings, stays bright and in reach: its readouts go blank and its knobs
// still turn, so the setting is there waiting when it matters again. It is
// not taken away, and not darkened: a panel whose controls come and go with
// what it is showing moves everything after them, and the rack is one
// instrument whatever the model.
func setCellBlank(el js.Value, blank bool) {
	if !el.Truthy() {
		return
	}
	el.Get("style").Set("display", "")
	el.Get("classList").Call("toggle", "cell-blank", blank)
}

// updateTrailVisibility blanks the Trail readout on the models that draw no
// trail; the knob stays bright and turnable (setCellBlank).
func updateTrailVisibility() {
	setCellBlank(dom.Doc.Call("getElementById", "trail-controls"), !isAttractorMode(run.selectedMode))
}

func onModeChange(this js.Value, args []js.Value) any {
	sel := dom.Doc.Call("getElementById", "mode-select")
	// While the panel is on the backdrop, choosing a model chooses what is
	// behind (backlayer_js.go); the running one is left as it is.
	if back.editing && sel.Truthy() {
		chooseBackdrop(sel.Get("value").String())
		return nil
	}
	if sel.Truthy() && grid.modelTakes(sel.Get("value").String()) {
		return nil // the cell in focus has it for its own
	}
	grid.focusAll() // the model is every cell's
	defer func() { grid.hand.panelOf, grid.hand.written = "", "" }()
	if sel.Truthy() {
		// A model the audio rack does not offer, asked for by a scene or a
		// preset, has no option, and is refused.
		if v := sel.Get("value").String(); audioRack && !audioRackModel(v) {
			sel.Set("value", run.selectedMode)
			return nil
		}
		run.selectedMode = sel.Get("value").String()
		defer frameProbeTimed(perfNowMS(), frametrace.KindModel, run.selectedMode)
	}
	// The whole change as one layout (withDeferredLayout, below): the rack is
	// not read between any two of these, and several of them ask for it to be
	// re-measured. Following the mode's colormap alone (now followModelColors) asked
	// before the batch began, and paid a full pass on every change to the
	// spectrogram.
	modelSwitchClear()
	opening.chosen()
	owed.modelChange = true
	owed.withDeferredLayout(run.selectedMode, func() {
		// Which row is the instrument, before anything rebuilds: the readouts
		// that belong to the running model are filed into its category's row,
		// and buildParamPanel below re-measures and re-packs the rack. Set after
		// that, they are packed into the row the PREVIOUS model was in.
		setActiveCategory(run.selectedMode)
		// Before the panel rebuild, so the SRC and MAP rings are drawn at the
		// colors the mode comes up on (colordefault.go).
		followModelColors(run.selectedMode)
		// Whether the model is drawn in two halves depends on the mode as well as
		// the knob, so the canvases have to be reconsidered here — not only when
		// the knob moves.
		syncSplitCanvas()
		// A modulation loop's memory is of the system that is no longer
		// running; carried across, it would drive the new model from the old
		// one's last position. See modelmod.go.
		resetModelMod()
		// New mode means fresh geometry — force an upload on the next
		// uploadBuffersIndexed for static modes, and a skin-mesh rebuild.
		gpu.staticDirty = true
		skin.dirty = true
		// The Takens mode measures τ once when it first has audio to measure, and
		// entering the mode is what "first" means. The source may also have been
		// swapped while the mode was away, leaving a measurement of a signal that
		// is no longer playing.
		emb.armAutoMeasure()
		wfall.armFit()
		pspiral.armFit()
		quadEmb.armFit()
		surfacesFit()
		lat.armFit()
		rutt.armFit()
		resetAttractorState()
		// The panel rebuild and the four mode-dependent visibility passes, as
		// one layout.
		//
		// Every one of these asks the rack to re-measure itself, and each ask
		// was answered in full: five passes stretching all seventy-odd modules
		// out, reading them back, re-packing every bay and re-sizing every
		// skirt. Measured, that was 2435ms of a 2903ms model change — against
		// 10ms to integrate the attractor. The rack cannot be read between two
		// of these calls, so it does not need to be settled between them; it
		// needs to be settled once, here, before the camera is fitted to it.
		//
		// updateGradientUI belongs in this group and used to sit forty lines
		// down among the audio calls. It is the same kind of thing as the three
		// above it — which controls this model has any use for — and depends on
		// nothing that happens in between.
		buildParamPanel(run.selectedMode)
		updateInfoOverlay()
		updateTrailVisibility()
		// Which rings apply depends on the model: a display built from one
		// quantity has no source to choose, so the src knob is blank in those
		// modes.
		updateGradientUI()
	})
	// Run one frame to populate vertices, then update gradient and fit camera.
	// Armed BEFORE that generate: an audio mode may not upload anything on it,
	// and the refresh has to wait for the upload rather than for the call.
	armGradientRange()
	generateForMode(run.selectedMode)
	if isTexturePlane(run.selectedMode) {
		spect.setSpectrogramCamera()
	} else {
		spect.restoreAutoRotateAfterSpectrogram()
		// After that: leaving the spectrogram puts its auto-rotate back, and
		// a plane figure must not keep it (faceFlatModel).
		faceFlatModel(run.selectedMode)
		opening.pose(run.selectedMode)
		view.autoFitCamera()
	}
	// After that fit, which was made to one frame: the next frame of an
	// audio embedding fits its own bound again.
	armAudioFits()
	// FVF audio-out follows the mode: resume if re-entering FVF with Listen
	// on; stop when leaving so no stray audio plays under other models.
	if run.selectedMode == "fvf" {
		if fvf.listen {
			fvf.startFVFAudio()
		}
	} else {
		fvf.stopFVFAudio()
	}
	// Model Out likewise: suspend in modes it can't sonify (geometry,
	// spectrogram…) instead of streaming zeros ~23×/s, resume in trail modes.
	son.sync()
	// The model's own row shows it and every other row shows off, whatever
	// moved the model — this knob, a permalink, a preset, the jam performer.
	syncCategoryRotaries()
	// No refreshGradient here. Armed above and taken by the first frame that
	// actually uploads: scanning now would scan the previous model whenever this
	// mode's generate has not drawn yet, which is every audio mode.
	perma.syncPermalinkNow() // reflect the new mode in the URL immediately
	return nil
}

// modelSwitchClear blackens what a model leaves behind it: the kept lines
// of PERSIST M, the screen PERSIST + keeps, and the shader's feedback that
// SKIN or the backdrop draws from. Each kept the last model's picture, so
// Fourier Text's letters stayed on a shader-skinned cube.
func modelSwitchClear() {
	mpersist.ring.Clear()
	mpersist.core.Reset()
	mpersist.on = false
	if gpu.ready {
		glctx.GL.Call("clear", glctx.Types.ColorDepthBufferBit)
	}
	shd.feedbackClear()
}
