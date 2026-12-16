package listen

import "math"

// Spectrogram is c's level over time and frequency: Cols columns from clock
// time From to To, Rows rows from LowHz at the bottom to HighHz at the top
// on a log scale, each value from 0 (DBFloor or quieter) to 1 (0 dB).
type Spectrogram struct {
	Cols, Rows    int
	From, To      float64
	LowHz, HighHz float64
	// Level is row by row, the bottom row first.
	Level []float32
}

// The spectrogram's range.
const (
	spectrogramLowHz  = 30
	spectrogramHighHz = 16000
	// DBFloor is the level drawn as nothing.
	DBFloor = -90
)

// SpectrogramOf is c drawn cols by rows over clock time from to to.
func SpectrogramOf(c Capture, from, to float64, cols, rows int) Spectrogram {
	sp := Spectrogram{Cols: cols, Rows: rows, From: from, To: to, LowHz: spectrogramLowHz, HighHz: spectrogramHighHz}
	sp.Level = make([]float32, cols*rows)
	if c.Rate <= 0 || cols <= 0 || rows <= 0 || to <= from {
		return sp
	}
	sp.HighHz = min(sp.HighHz, float64(c.Rate)/2)
	x := c.mono()
	n := 2048
	if c.Rate < 32000 {
		n = 1024
	}
	win := hann(n)
	var wsum float64
	for _, v := range win {
		wsum += v
	}
	re, im := make([]float64, n), make([]float64, n)
	binHz := float64(c.Rate) / float64(n)
	// Each row's bins, so a low row of a few bins and a high row of many
	// each show their loudest.
	rowLo, rowHi := make([]int, rows), make([]int, rows)
	ratio := math.Log(sp.HighHz / sp.LowHz)
	for r := range rows {
		f0 := sp.LowHz * math.Exp(ratio*float64(r)/float64(rows))
		f1 := sp.LowHz * math.Exp(ratio*float64(r+1)/float64(rows))
		rowLo[r] = max(int(math.Floor(f0/binHz)), 1)
		rowHi[r] = min(max(int(math.Ceil(f1/binHz)), rowLo[r]), n/2-1)
	}
	for col := range cols {
		t := from + (float64(col)+0.5)*(to-from)/float64(cols)
		mid := int(math.Round((t - c.Start) * float64(c.Rate)))
		start := mid - n/2
		heard := false
		for i := range n {
			re[i], im[i] = 0, 0
			if s := start + i; s >= 0 && s < len(x) {
				re[i] = x[s] * win[i]
				heard = true
			}
		}
		if !heard {
			continue
		}
		fft(re, im)
		for r := range rows {
			peak := 0.0
			for k := rowLo[r]; k <= rowHi[r]; k++ {
				peak = max(peak, math.Hypot(re[k], im[k]))
			}
			// A full-scale sine is 0 dB: its peak is half the window's sum.
			db := 20 * math.Log10(peak/(wsum/2)+1e-12)
			sp.Level[r*cols+col] = float32(min(max((db-DBFloor)/-DBFloor, 0), 1))
		}
	}
	return sp
}
