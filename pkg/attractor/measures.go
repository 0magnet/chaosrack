package attractor

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/meters"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The measures a program following the rack reads (OSC, MCP), by name, the
// same in a native rack and in a page.

// SoundMeasuresAdd puts the sound's measures of the stereo window l, r at
// sample rate sr into out, unsmoothed: sound/level, left, right, bass, mid,
// treble, centroid and band0 up. The window's length is a power of two.
// It uses the transform's shared scratch, so a caller sharing it holds
// what guards it.
func SoundMeasuresAdd(out map[string]float64, l, r []float32, sr int) {
	ml, mr := meters.ComputeFFTMagsPair(l, r)
	if ml == nil {
		return
	}
	bl, ml2, tl, cl := bandEnergies(ml, sr)
	br, mr2, tr, cr := bandEnergies(mr, sr)
	out["sound/left"] = windowRMS(l)
	out["sound/right"] = windowRMS(r)
	out["sound/level"] = (out["sound/left"] + out["sound/right"]) / 2
	out["sound/bass"] = (bl + br) / 2
	out["sound/mid"] = (ml2 + mr2) / 2
	out["sound/treble"] = (tl + tr) / 2
	out["sound/centroid"] = (cl + cr) / 2
	bands := computeBands(ml, sr)
	right := computeBands(mr, sr)
	for i := range bands {
		out["sound/band"+strconv.Itoa(i)] = float64(bands[i]+right[i]) / 2
	}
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
