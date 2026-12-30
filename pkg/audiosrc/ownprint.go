package audiosrc

import (
	"encoding/base64"
	"math"
	"strings"
)

// OwnPrint is a short stretch of what a page plays, coarse and scaled to its
// peak. The server finds the page's stream with it while the page sounds
// without a pause: the page's stream has it in it, and another has not.
type OwnPrint struct {
	Right bool // it is of the right channel, not the left
	wave  []int8
}

const (
	// ownPrintRate is its values a second, and ownPrintLen how many it has: a
	// sixth of a second, which fits in one datagram.
	ownPrintRate = 3000
	ownPrintLen  = 512
	// ownPrintEdge is how far before and after a value, in seconds, the sound
	// is averaged for it, with a Hann window: nothing above 2 kHz is left, so
	// a page's rate and the sound server's give the same values.
	ownPrintEdge = 0.0005
	// ownPrintFloor is the level under which a sound is not compared.
	ownPrintFloor = 0.002
	// ownPrintSteps is how many places between two values are compared first.
	ownPrintSteps = 4

	ownPrintWord = "print "
)

// OwnPrintSeconds is how much sound OwnPrintOf takes.
const OwnPrintSeconds = float64(ownPrintLen)/ownPrintRate + 2*ownPrintEdge

// OwnPrintOf is the print of the last of l and r, at rate samples a second, or
// false when there is too little low sound in them to be known by.
func OwnPrintOf(l, r []float32, rate int) (OwnPrint, bool) {
	var p OwnPrint
	x := l
	if ownPrintPower(r) > ownPrintPower(l) {
		p.Right, x = true, r
	}
	step := float64(rate) / ownPrintRate
	from := float64(len(x)) - ownPrintEdge*float64(rate) - step*(ownPrintLen-1) - 1
	if from < 0 || rate <= 0 {
		return p, false
	}
	values, top, read := make([]float64, ownPrintLen), 0.0, ownPrintReaderOf(rate)
	for i := range values {
		values[i] = float64(read.value(x, from+float64(i)*step))
		top = max(top, math.Abs(values[i]))
	}
	mean, power := 0.0, 0.0
	for _, v := range values {
		mean += v / ownPrintLen
		power += v * v / ownPrintLen
	}
	if math.Sqrt(max(power-mean*mean, 0)) < ownPrintFloor {
		return p, false
	}
	p.wave = make([]int8, ownPrintLen)
	for i, v := range values {
		p.wave[i] = int8(math.Round(127 * v / top))
	}
	return p, true
}

func ownPrintPower(x []float32) float64 {
	sum := 0.0
	for _, v := range x {
		sum += float64(v) * float64(v)
	}
	return sum
}

// ownPrintReader averages a sound around a sample, with the window at one of
// ownPrintPlaces places between two samples.
type ownPrintReader struct {
	before  int // samples before that one
	weights [ownPrintPlaces][]float32
}

const ownPrintPlaces = 16

func ownPrintReaderOf(rate int) *ownPrintReader {
	edge := ownPrintEdge * float64(rate)
	r := &ownPrintReader{before: int(edge)}
	for place := range r.weights {
		w, sum := make([]float32, 2*r.before+2), 0.0
		for i := range w {
			if at := float64(i-r.before) - float64(place)/ownPrintPlaces; math.Abs(at) < edge {
				v := 1 + math.Cos(math.Pi*at/edge)
				w[i] = float32(v)
				sum += v
			}
		}
		for i := range w {
			w[i] /= float32(sum)
		}
		r.weights[place] = w
	}
	return r
}

// value is x around at. What is before and after x is silence.
func (r *ownPrintReader) value(x []float32, at float64) float32 {
	places := int(math.Round(at * ownPrintPlaces))
	from := places/ownPrintPlaces - r.before
	w := r.weights[max(places, 0)%ownPrintPlaces]
	sum := float32(0)
	for i, g := range w {
		if k := from + i; k >= 0 && k < len(x) {
			sum += g * x[k]
		}
	}
	return sum
}

// Word is the print as the page says it.
func (p OwnPrint) Word() OwnWord {
	b := make([]byte, 1+len(p.wave))
	if p.Right {
		b[0] = 1
	}
	for i, v := range p.wave {
		b[1+i] = byte(v) //nolint:gosec // its bits
	}
	return OwnWord(ownPrintWord + base64.StdEncoding.EncodeToString(b))
}

// OwnPrintFrom is the print w is, or false for another word.
func OwnPrintFrom(w OwnWord) (OwnPrint, bool) {
	text, ok := strings.CutPrefix(string(w), ownPrintWord)
	if !ok {
		return OwnPrint{}, false
	}
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil || len(b) != 1+ownPrintLen {
		return OwnPrint{}, false
	}
	p := OwnPrint{Right: b[0] == 1, wave: make([]int8, ownPrintLen)}
	for i, v := range b[1:] {
		p.wave[i] = int8(v) //nolint:gosec // its bits
	}
	return p, true
}

// Likeness is how alike the print and the part of a stereo sound most like it
// are, 1 for the same at any level and near 0 for another sound.
func (p OwnPrint) Likeness(stereo []float32, rate int) float64 {
	if p.Right && len(stereo) > 0 {
		stereo = stereo[1:]
	}
	x := make([]float32, (len(stereo)+1)/2)
	for i := range x {
		x[i] = stereo[2*i]
	}
	step := float64(rate) / ownPrintRate / ownPrintSteps
	if step <= 0 {
		return 0
	}
	read := ownPrintReaderOf(rate)
	values := make([]float32, int(float64(len(x))/step))
	for i := range values {
		values[i] = read.value(x, float64(i)*step)
	}
	best, bestAt := 0.0, -1
	for at := range len(values) - ownPrintLen*ownPrintSteps {
		// Every fourth value will do to find the place.
		if a := p.likenessOf(values[at:], 4); a > best {
			best, bestAt = a, at
		}
	}
	if bestAt < 0 {
		return 0
	}
	best = 0
	near := make([]float32, ownPrintLen*ownPrintSteps)
	for k := -8; k <= 8; k++ {
		at := (float64(bestAt) + float64(k)/8) * step
		for i := 0; i < len(near); i += ownPrintSteps {
			near[i] = read.value(x, at+float64(i)*step)
		}
		best = max(best, p.likenessOf(near, 1))
	}
	return best
}

// likenessOf is the correlation of every skip-th value of the print with those
// of values, ownPrintSteps apart, or 0 where these are too quiet.
func (p OwnPrint) likenessOf(values []float32, skip int) float64 {
	var x, y, xx, yy, xy float32
	for i := 0; i < len(p.wave); i += skip {
		a, b := float32(p.wave[i])/127, values[i*ownPrintSteps]
		x, y, xx, yy, xy = x+a, y+b, xx+a*a, yy+b*b, xy+a*b
	}
	n := float32(len(p.wave) / skip)
	vx, vy := xx-x*x/n, yy-y*y/n
	if vx <= 0 || vy < n*1e-8 {
		return 0
	}
	return float64(xy-x*y/n) / math.Sqrt(float64(vx)*float64(vy))
}
