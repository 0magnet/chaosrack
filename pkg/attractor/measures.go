package attractor

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/meters"
	"github.com/0magnet/chaosrack/pkg/soundfeature"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The measures a program following the rack reads (OSC, MCP), by name, the
// same in a native rack and in a page.

// SoundMeasuresAdd puts the sound's measures of the stereo window l, r at
// sample rate sr into out, unsmoothed: sound/level, left, right, bass, mid,
// treble, centroid and band0 up. The window's length is a power of two.
// It uses the transform's shared scratch, so a caller sharing it holds
// what guards it.
//
// Every one but the centroid is an RMS level on the same scale as the
// samples, 0 to 1 for a signal that does not clip: level is the whole
// signal's, and bass (under 250 Hz), mid (to 2 kHz), treble (above) and the
// eight log-spaced bands are the part of it in their range. A sine of
// amplitude A reads A/√2 in its band and as its level. The centroid is the
// spectrum's center of mass over Nyquist, 0 to 1. They used to be sums of
// raw FFT magnitudes, which grow with the window's length (band3 26 beside
// a level of 0.03).
func SoundMeasuresAdd(out map[string]float64, l, r []float32, sr int) {
	ml, mr := meters.ComputeFFTMagsPair(l, r)
	if ml == nil {
		return
	}
	n := len(l)
	bl, ml2, tl, cl := bandRMS(ml, sr, n)
	br, mr2, tr, cr := bandRMS(mr, sr, n)
	out["sound/left"] = windowRMS(l)
	out["sound/right"] = windowRMS(r)
	out["sound/level"] = (out["sound/left"] + out["sound/right"]) / 2
	out["sound/bass"] = (bl + br) / 2
	out["sound/mid"] = (ml2 + mr2) / 2
	out["sound/treble"] = (tl + tr) / 2
	out["sound/centroid"] = (cl + cr) / 2
	bands := soundfeature.BandPowers(ml, sr)
	right := soundfeature.BandPowers(mr, sr)
	for i := range bands {
		out["sound/band"+strconv.Itoa(i)] = (powerRMS(bands[i], n) + powerRMS(right[i], n)) / 2
	}
}

// powerRMS is the RMS level of the signal whose Hann-windowed spectrum of a
// window n long has squared magnitudes summing to sumSq. By Parseval a
// one-sided bin stands for two, and the Hann window's Σw² is 3n/8.
func powerRMS(sumSq float64, n int) float64 {
	if n <= 0 {
		return 0
	}
	return math.Sqrt(2 * sumSq / (float64(n) * 3 * float64(n) / 8))
}

// bandRMS is a spectrum's bass, mid and treble as RMS levels (powerRMS) and
// its centroid against Nyquist, split where bandEnergies splits them.
func bandRMS(mags []float64, sr, n int) (bass, mid, treble, centroid float64) {
	nyq := float64(sr) / 2
	var total, cw float64
	for i, m := range mags {
		f := float64(i) / float64(len(mags)) * nyq
		switch {
		case f < 250:
			bass += m * m
		case f < 2000:
			mid += m * m
		default:
			treble += m * m
		}
		total += m
		cw += f * m
	}
	if total > 0 {
		centroid = cw / total / nyq
	}
	return powerRMS(bass, n), powerRMS(mid, n), powerRMS(treble, n), centroid
}

// CameraMeasuresAdd puts the camera's measures m into out as the Mod
// matrix reads them: camera/brightness, motion, x and y.
func CameraMeasuresAdd(out map[string]float64, m videoin.Measures) {
	for name, src := range map[string]string{
		"brightness": modSrcCamBrightness,
		"motion":     modSrcCamMotion,
		"x":          modSrcCamX,
		"y":          modSrcCamY,
	} {
		out["camera/"+name] = float64(CameraModValue(src, m))
	}
}

func windowRMS(x []float32) float64 {
	if len(x) == 0 {
		return 0
	}
	s := 0.0
	for _, v := range x {
		s += float64(v) * float64(v)
	}
	return math.Sqrt(s / float64(len(x)))
}
