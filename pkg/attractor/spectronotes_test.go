package attractor

import (
	"image/color"
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/spectcol"
)

// loudestRow is the brightest row of a column of grays.
func loudestRow(col []byte) int {
	at := 0
	for y := 0; 4*y < len(col); y++ {
		if col[4*y] > col[4*at] {
			at = y
		}
	}
	return at
}

// On the notes axis an octave is the same number of rows wherever it is, and
// a column is as tall as the picture was told.
func TestTheNotesAxisIsEvenlySpaced(t *testing.T) {
	const rate = 48000
	ctl := NewSpectroControls()
	ctl.Set("spect-axis", 1)
	if !ctl.Apply() {
		t.Error("turning AXIS did not rebuild the picture")
	}
	gray := func(mag float64) color.Color {
		return color.Gray{Y: uint8(max(0, min(200, 3*(20*math.Log10(mag+1e-9)+10))))}
	}
	var rows []int
	for key := 36; key <= 96; key += 12 {
		var n noteColumns
		x := noteWave(float64(key), rate, rate, 0.001) // near enough a sine
		for i := range x {
			x[i] *= 1000
		}
		col := n.column(x, rate, gray)
		if len(col) != 4*ctl.Rows() {
			t.Fatalf("a column of %d bytes for %d rows", len(col), ctl.Rows())
		}
		n.made = noteMarkLong // past the marks
		rows = append(rows, loudestRow(n.column(nil, rate, gray)))
	}
	for i, y := range rows {
		if want := (12 + 12*i) * acoustics.NoteSteps * noteRowsPer; y != want {
			t.Errorf("octave %d is at row %d, want %d", i, y, want)
		}
	}
	ctl.Set("spect-axis", 0)
	if !ctl.Apply() || ctl.Rows() != spectcol.Rows(SpectroSize()) {
		t.Error("AXIS back on hertz is not the transform's rows")
	}
}

// A sine is as bright on one axis as on the other.
func TestTheAxesAgreeOnLevel(t *testing.T) {
	const rate, hz = 48000, 48000.0 * 21 / 1024 // on a bin of the transform
	x := make([]float32, rate)
	for i := range x {
		x[i] = float32(0.5 * math.Sin(2*math.Pi*hz*float64(i)/rate))
	}
	NewSpectroControls().Apply()
	top := 0.0
	for _, m := range spectcol.Mags(x[:1024]) {
		top = max(top, m)
	}
	var n noteColumns
	best := 0.0
	n.column(x, rate, func(m float64) color.Color { best = max(best, m); return color.Black })
	if d := 20 * math.Log10(best/top); math.Abs(d) > 1 {
		t.Errorf("notes read %.1f dB over hertz", d)
	}
}

// Short hops draw the last column again rather than reading a new one each.
func TestShortHopsAreCheap(t *testing.T) {
	var n noteColumns
	read := 0
	for range 64 {
		n.column(make([]float32, 32), 48000, func(float64) color.Color { read++; return color.Black })
	}
	if want := 9 * acoustics.NoteBins * noteRowsPer; read > want {
		t.Errorf("64 hops of 32 samples read %d levels, want at most %d", read, want)
	}
}
