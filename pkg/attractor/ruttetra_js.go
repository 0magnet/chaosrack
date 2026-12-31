//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/soundraster"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Rutt-Etra model on the page (ruttetra.go): the camera read back as
// pixels each frame, scanned into lines, and drawn as static geometry
// remade every frame, so it turns, persists and exports as the globe does.

// ruttModel is the Rutt-Etra knobs and what the last scan made.
type ruttModel struct {
	linesF, dispF, threshF, contrastF float32
	lines                             videoin.RuttEtraLines
	fitted                            bool

	// With SRC on the sound (soundLines): its knobs, its lines, its place in
	// the tap, and the lines as the trails' vertices.
	srcF, winF, stepF float32
	sound             *soundraster.Raster
	cursor            int
	last              float64 // when the last frame was, in milliseconds
	buf, verts        []float32
	colors            []float32 // the lines' own (colorPacked)
	listened          bool

	heightF     float32
	colorF      float32
	past        RuttPast // the sound's color, moment by moment
	left, right []float32
	pastAt      float64 // when it last heard
	placed      bool    // the lines are colored by their places (RuttEtraLines.Places)
	sheeted     bool    // they are from the levels of a flat picture inside
	behind      bool    // they are being drawn as the backdrop (ruttbehind_js.go)
	shown       ruttShown
}

var rutt = ruttModel{linesF: ruttLinesDef, dispF: ruttDispDef, threshF: ruttThreshDef, contrastF: ruttContrastDef,
	winF: ruttWindowDef, stepF: ruttStepDef, cursor: tapUnjoined}

// ruttModelRegister puts the models of the camera's picture in the registry, as
// Run does before the panel is built.
func ruttModelRegister() {
	registerGenerate("ruttetra", rutt.generate)
	registerGenerate(modelVideo.Key, videoPlane.generate)
	registerGenerate(modelSlowScan.Key, slowScan.generate)
	cloudModelsRegister()
	registerGenerate(modelScanimate.Key, scanimates.generate)
}

// knob is a Rutt-Etra knob's value, for RuttEtraOf.
func (m *ruttModel) knob(id string) float64 {
	switch id {
	case RuttLines:
		return float64(m.linesF)
	case RuttDisplace:
		return float64(m.dispF)
	case RuttThresh:
		return float64(m.threshF)
	case RuttContrast:
		return float64(m.contrastF)
	case RuttSource:
		return float64(m.srcF)
	case RuttWindow:
		return float64(m.winF)
	case RuttStep:
		return float64(m.stepF)
	case RuttHeight:
		return float64(m.heightF)
	case RuttColor:
		return float64(m.colorF)
	}
	return 0
}

// source is what colors the lines.
func (m *ruttModel) source() int {
	return RuttLineSource(style.gradientSource, !m.behind && insideColored())
}

// scan is the scan the knobs and the Colors module ask for, deep one of the depth of the
// model inside.
func (m *ruttModel) scan(deep bool) videoin.RuttEtra {
	s := RuttEtraOf(m.knob)
	m.placed = RuttColored(m.knob, m.source())
	if !m.placed {
		if deep {
			if d := insides.depthNow(); d != nil {
				set := pictures.settings()
				insides.bend.Take(set.Bend(InsideWide, InsideHigh))
				s.Rise = RuttRelief(m.knob, d, &insides.bend)
			}
		}
		return s
	}
	s.Placed = true
	if IsAudioSource(style.gradientSource) {
		if m.left == nil {
			m.left, m.right = make([]float32, RuttPastWindow), make([]float32, RuttPastWindow)
		}
		from, n := max(tap.head()-RuttPastWindow, 0), 0
		if tap.ready() {
			n = tap.readStereo(&from, m.left, m.right)
		}
		m.past.Hear(RuttMoment{
			Source: style.gradientSource, Left: m.left[:n], Right: m.right[:n], Rate: takensSourceRate(),
			Centroid: af.feat[audioColorFeature], Level: af.feat["amp"], Locked: colorRangeLock,
			Seconds: min(max(frameNowMs-m.pastAt, 0)/1000, 0.25),
		}, m.knob)
		m.pastAt = frameNowMs
	}
	phase := style.gradientPhase
	if style.gradientSource == gradientSourceNote {
		phase = 0
	}
	s.Rise = RuttRise(m.knob, style.gradientSource, rasterview.Gradient{
		Colors: gradientColorsUniform(), Freq: style.gradientFreq, Phase: phase, Shift: gradientShift,
		Drift: float32(paletteDrift.phase), Reverse: style.gradientReverse,
	}, &m.past)
	return s
}

// generate draws this frame's lines, and frames the camera on the first of them.
func (m *ruttModel) generate() {
	if wide := m.draw(); !m.fitted && wide > 0 {
		m.fitted = true
		view.fitOverride = wide
		view.autoFitCamera()
	}
}

// draw scans this frame's picture and draws it, and is half as wide as the lines are.
func (m *ruttModel) draw() (wide float32) {
	if listens := RuttListens(m.knob); listens != m.listened {
		m.listened, m.fitted = listens, false
	}
	if m.listened {
		m.soundLines()
		return soundraster.Size * m.lines.Aspect
	}
	l := &m.lines
	sheet := insides.sheet()
	if m.sheeted = sheet != nil; m.sheeted {
		m.sheetScan(sheet)
	} else {
		m.pictureScan()
	}
	a, z := l.Aspect, max(m.dispF/2, 0.05)
	gpu.setGradientRange(-a, a, -1, 1, -z, z)
	m.colorsSet() // again, for the picture just scanned
	switch {
	case m.placed:
		m.linesDraw(l.Places)
	case m.sheeted && RuttPictured(m.source(), false):
		m.colors = m.colors[:0]
		was, packed := [3]float32{}, float32(0)
		for _, c := range l.Colors {
			if c != was { // most are as dark as the last
				was, packed = c, colorPacked(c)
			}
			m.colors = append(m.colors, packed)
		}
		gpu.ownColorsNext = true
		m.linesDraw(m.colors)
	default:
		// Drawn once its colors are set: the upload draws it.
		gpu.staticDirty = true
		gpu.uploadBuffersIndexed(l.Vertices, l.Indices, glctx.Types.Line)
	}
	return a
}

// knobsNow are those that a scan is made at.
func (m *ruttModel) knobsNow() [5]float32 {
	return [5]float32{m.linesF, m.dispF, m.threshF, m.contrastF, m.heightF}
}

// pictureScan scans the camera's picture.
func (m *ruttModel) pictureScan() {
	f, live := cam.picture()
	if !live {
		cam.offSay("Rutt-Etra")
	}
	shown := ruttShown{picture: f, seq: f.Seq, relief: insides.depthOf, knobs: m.knobsNow()}
	if m.placed || !live || RuttColored(m.knob, m.source()) || shown != m.shown {
		m.scan(RuttDeep(m.knob)).Scan(f, &m.lines)
		shown.relief = insides.depthOf
		m.shown = shown
	}
}

// sheetScan scans the levels of a flat picture inside.
func (m *ruttModel) sheetScan(sheet *InsideSheet) {
	shown := ruttShown{sheet: sheet, relief: sheet.Changes(), knobs: m.knobsNow()}
	if m.placed || RuttColored(m.knob, m.source()) || shown != m.shown {
		sheet.Scan(m.scan(false), RuttDeep(m.knob), &m.lines)
		m.shown = shown
	}
}

// ruttShown is what the lines of a picture came from, and while it is the same they are
// not scanned again.
type ruttShown struct {
	picture *videoin.Frame
	sheet   *InsideSheet
	seq     uint64
	relief  int
	knobs   [5]float32
}

// linesDraw draws the lines through the trails' pipeline, each point colored by its
// place in places.
func (m *ruttModel) linesDraw(places []float32) {
	l := &m.lines
	m.verts = m.verts[:0]
	for _, i := range l.Indices {
		m.verts = append(m.verts, l.Vertices[3*i], l.Vertices[3*i+1], l.Vertices[3*i+2], places[i])
	}
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	gpu.dwell.even = true
	gpu.uploadVerticesOnly(m.verts, glctx.Types.Lines, len(m.verts)/4)
	gpu.dwell.even = false
}

// soundLines is the frame with SRC on the sound: its lines, through the
// trails' pipeline, since a line's age is what colors it.
func (m *ruttModel) soundLines() {
	if m.sound == nil {
		m.sound, m.buf = soundraster.New(), make([]float32, 4096)
	}
	RuttRasterSet(m.sound, m.knob)
	for tap.ready() {
		n := tap.readChan(&m.cursor, m.buf, tapChanSel(0))
		if n <= 0 {
			break
		}
		m.sound.Hear(m.buf[:n], takensSourceRate())
		if n < len(m.buf) {
			break
		}
	}
	m.sound.Advance(max(frameNowMs-m.last, 0) / 1000)
	m.last = frameNowMs
	m.shown = ruttShown{}
	l := m.sound.Scan(m.scan(false), &m.lines)
	places := l.Ages
	if m.placed {
		places = l.Places
	} else if RuttNoted(style.gradientSource, true) {
		places = l.Hues
	}
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	const size = soundraster.Size
	z := size * max(m.dispF/2, 0.05)
	gpu.setGradientRange(-size*l.Aspect, size*l.Aspect, -size, size, -z, z)
	m.colorsSet()
	m.linesDraw(places)
}

// colorsSet has the trace read SRC's video at each point's own place in the
// scanned picture, the test picture without a camera, and SRC's note from the
// lines' ages, which soundLines makes their notes. Other positions are any model's.
func (m *ruttModel) colorsSet() {
	switch gl := glctx.GL; {
	case RuttNoted(style.gradientSource, m.listened), m.placed && RuttColored(m.knob, m.source()):
		gpu.u.gradientSource.set1i(3)
	case RuttPictured(m.source(), m.listened) && m.lines.Aspect > 0 && !m.sheeted:
		if !cam.traceBind() {
			gl.Call("activeTexture", glctx.Types.Texture0.Int()+camUnit)
			gl.Call("bindTexture", glctx.Types.Texture2D, cam.testTexture())
			gl.Call("activeTexture", glctx.Types.Texture0)
		}
		gpu.u.gradientSource.set1i(linedraw.CameraSource)
		gl.Call("uniform3f", gpu.u.cameraMap, 0.5/m.lines.Aspect, 0.5, 1)
		gl.Call("uniform3f", gpu.u.cameraShift, 0.5, 0.5, 0)
	}
}

// armFit makes the next frame frame the camera on the picture.
func (m *ruttModel) armFit() { m.fitted = false }
