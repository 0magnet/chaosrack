// Package picturemeasure measures a picture as numbers a program can follow
// from frame to frame: how much of it is lit, how much changed since the
// last, how many colors it holds, how much is blown out to white, where its
// light is and how far it spreads, and how much fine detail it has.
//
// A picture is packed RGB, three bytes a pixel, row by row. It imports
// nothing of chaosrack's.
package picturemeasure

import "math"

// Measures are one picture's numbers, each from 0 to 1 except where said.
type Measures struct {
	// Lit is the share of pixels brighter than LitLevel.
	Lit float64 `json:"lit"`
	// Change is the mean difference in brightness from the picture before,
	// 0 for the first.
	Change float64 `json:"change"`
	// HueEntropy is the entropy of the lit, colored pixels' hues over
	// HueBins, 0 for one hue and 1 for every hue alike.
	HueEntropy float64 `json:"hue_entropy"`
	// Clipped is the share of pixels white in every channel.
	Clipped float64 `json:"clipped"`
	// X and Y are the centroid of the lit pixels' light, from the left
	// and from the top; 0.5 with nothing lit.
	X float64 `json:"x"`
	Y float64 `json:"y"`
	// Spread is how far the light lies from its centroid, the root mean
	// square distance in the picture's widths and heights.
	Spread float64 `json:"spread"`
	// Detail is the mean brightness gradient, the measure of edges and
	// fine structure.
	Detail float64 `json:"detail"`
}

// The thresholds.
const (
	// LitLevel is the brightness, 0 to 255, above which a pixel is lit.
	LitLevel = 24
	// clippedLevel is the channel value at which a pixel is blown out.
	clippedLevel = 250
	// HueBins is how many hues the entropy counts.
	HueBins = 36
	// saturationMin is how colored a pixel must be for its hue to count.
	saturationMin = 0.2
)

// luma is a pixel's brightness, 0 to 255 (Rec. 601).
func luma(r, g, b byte) float64 {
	return 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
}

// Of measures px, w by h. prev is the picture before, the same size, or
// nil.
func Of(px []byte, w, h int, prev []byte) Measures {
	m := Measures{X: 0.5, Y: 0.5}
	n := w * h
	if w <= 0 || h <= 0 || len(px) < 3*n {
		return m
	}
	var lit, clipped int
	var sum, sx, sy, sxx, syy float64
	var hues [HueBins]float64
	var change float64
	lum := make([]float64, n)
	for i := range n {
		r, g, b := px[3*i], px[3*i+1], px[3*i+2]
		y := luma(r, g, b)
		lum[i] = y
		if prev != nil && len(prev) >= 3*n {
			change += math.Abs(y - luma(prev[3*i], prev[3*i+1], prev[3*i+2]))
		}
		if r >= clippedLevel && g >= clippedLevel && b >= clippedLevel {
			clipped++
		}
		if y <= LitLevel {
			continue
		}
		lit++
		fx, fy := (float64(i%w)+0.5)/float64(w), (float64(i/w)+0.5)/float64(h)
		sum += y
		sx += y * fx
		sy += y * fy
		sxx += y * fx * fx
		syy += y * fy * fy
		if hue, sat := hueOf(r, g, b); sat >= saturationMin {
			hues[min(int(hue*HueBins), HueBins-1)]++
		}
	}
	m.Lit = float64(lit) / float64(n)
	m.Clipped = float64(clipped) / float64(n)
	if prev != nil && len(prev) >= 3*n {
		m.Change = change / float64(n) / 255
	}
	if sum > 0 {
		m.X, m.Y = sx/sum, sy/sum
		m.Spread = math.Sqrt(max(sxx/sum-m.X*m.X, 0) + max(syy/sum-m.Y*m.Y, 0))
	}
	m.HueEntropy = entropy(hues[:])
	m.Detail = gradient(lum, w, h)
	return m
}

// hueOf is a pixel's hue, 0 up to 1 round the wheel, and its saturation.
func hueOf(r, g, b byte) (hue, sat float64) {
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	hi, lo := max(rf, gf, bf), min(rf, gf, bf)
	d := hi - lo
	if hi == 0 || d == 0 {
		return 0, 0
	}
	sat = d / hi
	switch hi {
	case rf:
		hue = (gf - bf) / d
	case gf:
		hue = 2 + (bf-rf)/d
	default:
		hue = 4 + (rf-gf)/d
	}
	hue /= 6
	if hue < 0 {
		hue++
	}
	return hue, sat
}

// entropy is the entropy of the weights w, over the log of how many there
// are, so 1 is all alike.
func entropy(w []float64) float64 {
	var total float64
	for _, v := range w {
		total += v
	}
	if total <= 0 {
		return 0
	}
	var e float64
	for _, v := range w {
		if v > 0 {
			p := v / total
			e -= p * math.Log(p)
		}
	}
	return e / math.Log(float64(len(w)))
}

// gradient is the mean size of the brightness lum's change to the next
// pixel across and down, from 0 to 1.
func gradient(lum []float64, w, h int) float64 {
	if w < 2 || h < 2 {
		return 0
	}
	var s float64
	for y := range h - 1 {
		for x := range w - 1 {
			i := y*w + x
			s += math.Hypot(lum[i+1]-lum[i], lum[i+w]-lum[i])
		}
	}
	return s / float64((w-1)*(h-1)) / (255 * math.Sqrt2)
}
