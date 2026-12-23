//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/spectcol"

	sg "github.com/0magnet/audioprism-go/pkg/spectrogram"
)

// The spectrogram is a texture *provider*: it maintains a scrolling 2D
// texture (newest FFT column at the right, older columns wrapping around a
// ring) and lets any geometry display it. The "spectrogram" model draws it
// on a plane through the shared 3D pipeline (so it rotates/zooms like every
// other model); the skin feature paints the same texture onto surface
// models. Drawing lives in textured_js.go; this file only fills the texture.
//
// Sample flow: audiosrc.Source → Drain (continuous) → overlapping STFT, with
// the transform size and hop taken from the dft and ovlp knobs → color column
// → queue → flushed to the texture at a steady wall-clock rate so the scroll
// never stutters.

// Fixed texture size, independent of canvas: width = time columns, height =
// frequency bins.
//
// Height is one row per bin — spectcol.Rows(DFTSize) — which (while AXIS is
// on hertz; on notes it is the note analyzer's, SpectroControls.Rows) makes the bin→row
// mapping exactly 1:1 at any sample rate, so we keep the full FFT resolution
// with no resampling. audioprism's own core UI carries 1024 rows for the same
// 512 bins — its map works out to bin = y/2, so every bin is stored twice —
// which is the same picture at twice the memory; this is that picture without
// the duplication.
//
// Width matches audioprism's history exactly. It keeps 2048 columns and draws
// one per screen pixel, so at 1920 across it is showing the newest 1920 of
// them; at 1024 this held half the history and stretched it over whatever width
// the plane occupied, which is softer in time than the original for no reason
// other than the number.
const (
	spectTexW = 2048
)

// spectrogram is the spectrogram texture provider: the scrolling texture, the
// columns queued for it, and the analysis window.
type spectrogram struct {
	// texH follows the transform size — spectcol.Rows(DFTSize) — because the
	// dft knob can change it while the mode is running. It is not a constant for
	// that reason and for no other; at the default 1024-point transform it is the
	// 512 it always was.
	texH     int
	texture  js.Value
	ready    bool
	texCol   int
	colUint8 js.Value // reused Uint8Array, spect.texH*4 bytes

	// feed is the overlapping STFT and the column pipeline: produced
	// sample-locked (bursty), flushed to the texture at a steady wall-clock
	// rate.
	feed     SpectroFeed
	drainBuf []float32

	// Auto-rotate is disabled for a legible face-on default and restored
	// when leaving spectrogram mode, so other models keep their setting.
	savedAutoRotate bool
	autoRotateSaved bool

	// fill fixes the spectrogram/FVF plane face-on across the whole
	// canvas (the "Fill" switch) instead of the rotatable 3D placement.
	fill bool
}

var spect = spectrogram{
	texH: spectcol.Rows(sg.S.GetDFTSize()),
}

func (s *spectrogram) initSpectrogram() {
	if s.ready {
		return
	}
	s.texture = glctx.GL.Call("createTexture")
	glctx.GL.Call("bindTexture", glctx.Types.Texture2D, s.texture)
	glctx.GL.Call("texParameteri", glctx.Types.Texture2D, glctx.Types.TextureMinFilter, glctx.Types.Linear)
	glctx.GL.Call("texParameteri", glctx.Types.Texture2D, glctx.Types.TextureMagFilter, glctx.Types.Linear)
	glctx.GL.Call("texParameteri", glctx.Types.Texture2D, glctx.Types.TextureWrapS, glctx.Types.ClampToEdge)
	glctx.GL.Call("texParameteri", glctx.Types.Texture2D, glctx.Types.TextureWrapT, glctx.Types.ClampToEdge)
	zeroU8 := js.Global().Get("Uint8Array").New(spectTexW * s.texH * 4)
	glctx.GL.Call("texImage2D",
		glctx.Types.Texture2D, 0, glctx.Types.RGBA,
		spectTexW, s.texH, 0,
		glctx.Types.RGBA, glctx.Types.UnsignedByte, zeroU8)

	s.colUint8 = js.Global().Get("Uint8Array").New(s.texH * 4)

	// The go-dsp FFT worker pool is pure overhead on single-threaded wasm.
	sg.SetSingleThreaded()

	s.feed.Reset(sg.S.GetDFTSize())
	s.drainBuf = make([]float32, 8192)
	s.texCol = 0
	s.ready = true
}

// resizeSpectrogram rebuilds everything that is sized by the transform, after
// the dft knob has changed it.
//
// The texture goes with it: one row per bin means a different height, and a
// texture cannot be resized in place. The history is lost, which is honest —
// the columns already on it were computed at the old resolution and are not
// spectra of the same thing. The half-filled window goes too, for the same
// reason, and the queue with it.
func (s *spectrogram) resizeSpectrogram() {
	if !s.ready {
		return
	}
	s.ready = false
	if s.texture.Truthy() {
		glctx.GL.Call("deleteTexture", s.texture)
	}
	soundView.spect = SpectroView{}
	s.texH = spectCtl.Rows()
	s.initSpectrogram()
}

// renderSpectrogramMode is the "spectrogram" model's per-frame entry point,
// called from generateForMode. It keeps the scrolling texture current and
// draws it on the shared plane through texp.program (so camera/rotation from
// the normal render loop apply). nowMs is the rAF timestamp.
func (s *spectrogram) renderSpectrogramMode(nowMs float64) {
	if !s.ready {
		s.initSpectrogram()
	}
	spectCtl.applySpectSettings()
	aud.ensureAudioSource()
	s.updateSpectrogramTexture(nowMs)
	if !soundView.spectroDraw() {
		offset := float32(s.texCol) / float32(spectTexW)
		texp.drawTexturedPlane(s.texture, offset)
	}
	aud.maybeShowAudioStatus()
}

// updateSpectrogramTexture drains the audio stream, advances the STFT, and
// flushes queued columns onto the texture. No geometry is drawn here.
func (s *spectrogram) updateSpectrogramTexture(nowMs float64) {
	// The channel knob is pushed to the source rather than applied on read:
	// the fold happens as frames arrive, so what is already in the ring keeps
	// the fold it was written with.
	applySpectChannel()
	if src := aud.activeAudioSource(); src.Ready() {
		fvfOn := run.selectedMode == "fvf"
		// When the FVF audio engine is running it is the single drainer of the
		// source (and plays it out), and the tap switches its upstream to that
		// engine's already-processed output so display matches sound. Reading
		// the tap therefore covers both states, and this no longer reaches into
		// fvf.vis itself — doing that was what made the spectrogram the only
		// display FVF worked with.
		listening := fvfOn && fvf.audioActive
		if fvfOn && !listening {
			fvf.ensureFVFProc()
		}
		// BOUNDED, because "drain until the source runs dry" assumes the source
		// can run dry. A GENERATOR CANNOT: FuncGen.Drain synthesizes on demand
		// and always returns a full buffer, so a loop that only stops on a
		// partial fill never stops at all. It appended 32 KB per turn until the
		// heap was gone — 3.8 GB in use, then a fatal out-of-memory on the next
		// doubling — and a wasm fatal error is a blank page, not one broken
		// feature. Switching the test tone on and then the spectrogram backdrop
		// was the whole reproduction.
		//
		// The cap is what one call can use. flushSpectColumns is paced by the
		// wall clock and fast-forwards anything past spectMaxQueue, so samples
		// drained beyond about a frame's worth become columns that are thrown
		// away as they arrive.
		for s.feed.Room() > 0 {
			n := tapRead(&spectCursor, s.drainBuf)
			// Under FVF the tap already carries processed samples, so only the
			// not-listening case still has to run the filter here.
			if fvfOn && !listening && fvf.proc != nil {
				for i := range n {
					s.drainBuf[i] = fvf.proc.Process(s.drainBuf[i])
				}
			}
			if n == 0 {
				break
			}
			s.feed.Add(s.drainBuf[:n])
			if n < len(s.drainBuf) {
				break
			}
		}
		// Through the MAP ring, like everything else in the rack. The
		// spectrogram used to carry its own colormap knob naming the same six
		// maps in the same order, and two knobs that had to be kept in step by
		// hand meant the spectrogram and the trace beside it could disagree
		// about what a value looks like — which is the one thing sharing the
		// library's tables was for.
		s.feed.Step(&spectCtl, src.SampleRate(), spectrogramPixel)
	}
	s.flushSpectColumns(nowMs)
}

// flushSpectColumns pushes queued columns onto the texture at the audio
// column rate (SpectroFeed.Flush).
func (s *spectrogram) flushSpectColumns(nowMs float64) {
	sampleRate := 24000
	if src := aud.activeAudioSource(); src.SampleRate() > 0 {
		sampleRate = src.SampleRate()
	}
	s.feed.Flush(nowMs, sampleRate, s.uploadSpectColumn)
}

// uploadSpectColumn writes one prepared RGBA column at the current write
// position and advances the scroll cursor.
func (s *spectrogram) uploadSpectColumn(col []byte) {
	soundView.column(col)
	js.CopyBytesToJS(s.colUint8, col)
	glctx.GL.Call("bindTexture", glctx.Types.Texture2D, s.texture)
	glctx.GL.Call("texSubImage2D",
		glctx.Types.Texture2D, 0,
		s.texCol, 0, 1, s.texH,
		glctx.Types.RGBA, glctx.Types.UnsignedByte, s.colUint8)
	s.texCol = (s.texCol + 1) % spectTexW
}

// setSpectrogramCamera frames the plane at a sensible default distance,
// faces it toward the camera (identity pose), and stops it tumbling —
// randomizeOrientation's random pose + per-axis spin rates are great for
// attractors but make the spectrogram unreadable. Auto-rotate is turned
// off for a static default and restored on leaving the mode. Rotation
// stays available via drag, the X/Y/Z sliders, and the auto-rotate box.
// Used instead of autoFitCamera (which reads attractor vertices).
func (s *spectrogram) setSpectrogramCamera() {
	view.initDist = 4.5
	view.defaultDist = 4.5
	view.ctl.zoom = 0
	if camPanel.cameraControl.Truthy() {
		camPanel.cameraControl.Set("value", "0")
	}
	if camPanel.sliderZoom.Truthy() {
		camPanel.sliderZoom.Set("textContent", "0")
	}

	view.angleX, view.angleY, view.angleZ = 0, 0, 0
	view.rebuildModelMatrix()
	zeroRotationSliders()
	rotKnobs.update()

	if !s.autoRotateSaved {
		s.savedAutoRotate = view.ctl.autoRotate
		s.autoRotateSaved = true
	}
	clearAutoRotateFlag() // Y spin already zeroed above

	view.updateViewMatrix()
	view.updateModelMatrix()
}

// restoreAutoRotateAfterSpectrogram puts auto-rotate back to whatever it
// was before spectrogram mode disabled it. Called when switching to a
// non-spectrogram model.
func (s *spectrogram) restoreAutoRotateAfterSpectrogram() {
	if !s.autoRotateSaved {
		return
	}
	s.autoRotateSaved = false
	setAutoRotate(s.savedAutoRotate) // re-add the Y-rate contribution if it was on
}

// zeroRotationSliders resets the X/Y/Z rotation-rate sliders (and the
// Go-side cache) to zero so the plane holds still.
func zeroRotationSliders() {
	for _, id := range []string{"rotation-controls-x", "rotation-controls-y", "rotation-controls-z"} {
		el := dom.Doc.Call("getElementById", id)
		if !el.Truthy() {
			continue
		}
		el.Set("value", "0")
		// the registry's input listener updates the cache + LED format
		dom.Fire(el, "input")
	}
	syncKnobs()
}
