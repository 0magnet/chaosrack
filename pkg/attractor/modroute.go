package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/led"
	"github.com/0magnet/chaosrack/pkg/soundfeature"
)

// Audio modulation's arithmetic, shared by the page (audiomod_js.go and
// modmatrix_js.go, which say what a route is and how the Mod matrix edits
// one) and a native rack: the sources a route can follow, the bands a
// route's EQ weighs, and what a routed knob reads at a route's depth.

// The routes' names for the Mixer's sends to modulation, MOD A and MOD B.
const (
	modSrcSendA = "modA"
	modSrcSendB = "modB"
)

// modChannels are the modulation sources, the Mod matrix's columns: the key
// its column is marked with, the name a route stores (paramMod.channel), and
// the group it is in. What each is, is the manual's (routing.md,
// mod-src=key). A route with no source is off, and has no column.
var modChannels = []struct{ key, name, group string }{
	{"st", "mono", "rack"},
	{"L", "L", "rack"},
	{"R", "R", "rack"},
	// The Mixer's two sends to modulation, which nothing else reads.
	{"A", modSrcSendA, "send"},
	{"B", modSrcSendB, "send"},
	// The model itself, closing the loop: the attractor's own current
	// output driving its own constants. A different system from the one
	// named on the dial, and deliberately so — see modelmod.go.
	{"x", modSrcModelX, "head"},
	{"y", modSrcModelY, "head"},
	{"z", modSrcModelZ, "head"},
	{"r", modSrcModelR, "head"},
	// The Video bay's picture (cameramod.go): what is in it moving the knobs.
	{"br", modSrcCamBrightness, "video"},
	{"mv", modSrcCamMotion, "video"},
	{"cx", modSrcCamX, "video"},
	{"cy", modSrcCamY, "video"},
	// Wander's three voltages (pkg/wander).
	{"wx", "wx", "wander"},
	{"wy", "wy", "wander"},
	{"wz", "wz", "wander"},
}

// ModChannel is a modulation source: the key its matrix column is marked
// with, the name a route stores, and the group it is in.
type ModChannel struct{ Key, Name, Group string }

// ModChannels are the modulation sources, the Mod matrix's columns.
func ModChannels() []ModChannel {
	out := make([]ModChannel, len(modChannels))
	for i, c := range modChannels {
		out[i] = ModChannel{c.key, c.name, c.group}
	}
	return out
}

// modSourceSounds reports whether a route's source is the sound, and not the
// model, the camera or Wander, which have no spectrum for a band to be cut from.
func modSourceSounds(name string) bool { //nolint:unused // only the js build maps the sound
	return !isModelModSource(name) && !isCameraModSource(name) && !IsWanderModSource(name)
}

// IsModelModSource reports whether a route's source is the model itself
// rather than the sound (modelmod.go).
func IsModelModSource(name string) bool { return isModelModSource(name) }

// numEQBands is the resolution of the per-parameter graphic-EQ modulation
// source: the spectrum is split into this many log-spaced bands (low→high).
const numEQBands = soundfeature.BandCount

// ModBandCount is how many bands a route's EQ weighs.
const ModBandCount = numEQBands

// computeBands sums FFT magnitudes into numEQBands log-spaced frequency bands
// (≈30 Hz → Nyquist).
func computeBands(mags []float64, sr int) []float32 { return soundfeature.BandEnergies(mags, sr) }

// ComputeBands is computeBands, for a native rack.
func ComputeBands(mags []float64, sr int) []float32 { return computeBands(mags, sr) }

// ModBands are each channel's band energies as a route weighs them.
type ModBands = soundfeature.BandFollow

// ModWave is each channel's signal as the wave shape reads it: its newest
// sample, taken once a frame from the window the bands are measured in.
type ModWave struct{ v map[string]float32 }

// Set makes v channel ch's sample now.
func (m *ModWave) Set(ch string, v float32) {
	if m.v == nil {
		m.v = map[string]float32{}
	}
	m.v[ch] = v
}

// Value is channel ch's sample now, 0 before there is one.
func (m *ModWave) Value(ch string) float32 { return m.v[ch] }

// Newest is the last sample of window w, the one nearest now; 0 for none.
func Newest(w []float32) float32 {
	if len(w) == 0 {
		return 0
	}
	return w[len(w)-1]
}

// ModTarget is what a routed knob reads: base, moved by depth level times
// the route's signal f (ModShaper.Signal) across the knob's lo..hi, held
// to it; a knob of whole
// steps holds a step until the value is well into the next (quantizeHeld,
// whose last answer held is, when hasHeld).
func ModTarget(base, level, f, lo, hi, step, held float32, hasHeld bool) float32 {
	v := min(max(base+level*f*(hi-lo), lo), hi)
	if led.StepDecimals(step) == 0 {
		v = quantizeHeld(v, held, hasHeld, lo, hi, step)
	}
	return v
}

// A route's shape is how its source, 0..1, moves its knob. The source is an
// envelope, which never goes below zero, so a route taken as it is can only
// push one way from the knob's setting; the others swing it both ways.
const (
	// ModShapePush moves the knob one way, the further the louder. Stored
	// empty, so every route made before there were shapes is one.
	ModShapePush = ""
	// ModShapeSwing moves it either way from where the music has lately
	// been: above its own recent average one way, below it the other, so
	// the knob sits at its setting on average.
	ModShapeSwing = "swing"
	// ModShapeFlip moves it out on a beat, the other way on the next, and
	// back to its setting between them.
	ModShapeFlip = "flip"
	// ModShapeWave is not the envelope but the signal itself: the source's
	// newest sample, -1..1, so the knob follows the waveform either side of
	// its setting, as an X-Y scope's beam follows its two inputs. A frame
	// takes one sample, so a signal slower than a few hertz (a generator
	// turned below A0) is traced, and a faster one lands anywhere in its
	// swing, frame to frame. A coordinate of the model is its own signal.
	ModShapeWave = "wave"
)

// ModShape is one of a route's shapes: the value a route stores, and the
// name SHAPE shows.
type ModShape struct{ Value, Label string }

// ModShapes are the shapes, in SHAPE's order.
var ModShapes = []ModShape{{ModShapePush, "push"}, {ModShapeSwing, "swing"}, {ModShapeFlip, "flip"}, {ModShapeWave, "wave"}}

// IsModShape reports whether s is a shape a route can store.
func IsModShape(s string) bool {
	for _, m := range ModShapes {
		if m.Value == s {
			return true
		}
	}
	return false
}

// isSignedModSource reports whether source name is a coordinate, whose 0.5
// is the middle (modelModNorm) rather than nothing.
func isSignedModSource(name string) bool {
	return name == modSrcModelX || name == modSrcModelY || name == modSrcModelZ || IsWanderModSource(name)
}

// The shapes' timing, a frame at a time: how fast a route's own average
// follows its source, and how far above that average the source must rise
// to be a beat, and fall back to arm the next.
const (
	modMeanCoef = 0.02 // a 60 Hz frame's: about a second
	modBeatRise = 0.12
	modBeatFall = 0.04
)

// ModShaper is a route's memory for its shape: the source's recent average,
// and for flip, which way the last beat went.
type ModShaper struct {
	mean   float32
	sign   float32
	armed  bool
	primed bool
}

// Signal is what a route from source src, at shape, makes of the source's
// f this frame: -1..1, which the route's depth scales across its knob's
// range (ModTarget). Called once a frame for each route, k 60 Hz frames
// after the last (FollowFrames).
func (s *ModShaper) Signal(shape, src string, f, k float32) float32 {
	if !s.primed {
		// Started at the source, so a route made mid-song does not kick.
		s.mean, s.sign, s.armed, s.primed = f, 1, true, true
	}
	d := f - s.mean
	s.mean += d * perFrames(modMeanCoef, k)
	switch shape {
	case ModShapeWave:
		if isSignedModSource(src) {
			return 2*f - 1
		}
		return min(max(f, -1), 1)
	case ModShapeSwing:
		return min(max(2*d, -1), 1)
	case ModShapeFlip:
		if s.armed && d > modBeatRise {
			s.sign, s.armed = -s.sign, false
		} else if d < modBeatFall {
			s.armed = true
		}
		return s.sign * min(2*max(d, 0), 1)
	}
	if isSignedModSource(src) {
		return 2*f - 1 // a coordinate: its middle moves nothing
	}
	return f
}

// ModViewRow is one of the Mod matrix's rows for the view rather than the
// model: its route's id, its name, the control it moves and that control's
// reach as a route moves it.
type ModViewRow struct {
	ID, Label, Control string
	Min, Max           float32
}

// ModBlockRows is how many destinations stand in one block of the matrix:
// the parameters' block, which shows one page of them at a time, and the
// view's beside it.
const ModBlockRows = 9

// ModRowPlace is which destination the matrix's row is for, with page of the
// parameters shown: a place among the nParams of the parameters, then the
// view's.
func ModRowPlace(row, page, nParams int) int {
	if row < ModBlockRows {
		return page*ModBlockRows + row
	}
	return nParams + row - ModBlockRows
}

// ModPageLabel is what the button for page of pages is printed with: the
// numbers of its rows, or "10+" on the last, which few models fill.
func ModPageLabel(page, pages int) string {
	first := page*ModBlockRows + 1
	if page > 0 && page == pages-1 {
		return strconv.Itoa(first) + "+"
	}
	return strconv.Itoa(first) + "-" + strconv.Itoa(first+ModBlockRows-1)
}

// ModViewRows are the matrix's view rows, in its order (modmatrix_js.go):
// View's spins and position, then the Colors module's period, shift and
// trail. TRAIL is a fraction of the trail a route takes away, and SHIFT
// wraps round the palette (audiomod_js.go).
var ModViewRows = []ModViewRow{
	{"view-spinx", "spin X", "rotation-controls-x", -1, 1},
	{"view-spiny", "spin Y", "rotation-controls-y", -1, 1},
	{"view-spinz", "spin Z", "rotation-controls-z", -1, 1},
	{"view-panx", "pan X", "pan-x", -8, 8},
	{"view-pany", "pan Y", "pan-y", -8, 8},
	{"view-zoom", "zoom", "camera-zoom", -95, 95},
	{"view-rfreq", "period", "rainbow-freq", 0.05, 20},
	{"view-pshift", "shift", "palette-shift", -1, 1},
	{"view-trail", "trail", "trail-slider", 0.02, 1},
}

// DisplayText is s as a character display spells it: the characters it has,
// one space between words.
func DisplayText(s string) string { return displayText(s) }

// ModelModNorm is a model coordinate v as a source, 0..1 across the figure's
// reach extent (modelmod.go).
func ModelModNorm(v, extent float32) float32 { return modelModNorm(v, extent) }

// ModelModSmooth moves a model source from prev toward target over k 60 Hz
// frames, as the page smooths it.
func ModelModSmooth(prev, target, k float32) float32 { return modelModSmooth(prev, target, k) }
