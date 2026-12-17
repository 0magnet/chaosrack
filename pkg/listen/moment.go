package listen

import "math"

// Moment is the sound over a short stretch, as a frame is matched with it:
// its level, how much of it is bass (under 250 Hz) and treble (over 4 kHz),
// each in dB, and its spectral centroid.
type Moment struct {
	LevelDB    float64 `json:"level_db"`
	BassDB     float64 `json:"bass_db"`
	TrebleDB   float64 `json:"treble_db"`
	CentroidHz float64 `json:"centroid_hz"`
}

// momentSize is the stretch a Moment hears, in samples at 48 kHz: about
// 43 ms.
const momentSize = 2048

// MomentAt is the sound of c in the stretch ending at clock time at.
func MomentAt(c Capture, at float64) Moment {
	m := Moment{LevelDB: -120, BassDB: -120, TrebleDB: -120}
	if c.Rate <= 0 {
		return m
	}
	n := momentSize
	if c.Rate < 32000 {
		n /= 2
	}
	end := min(int(math.Round((at-c.Start)*float64(c.Rate))), len(c.L))
	from := end - n
	if from < 0 {
		return m
	}
	x := c.mono()[from:end]
	var sum float64
	for _, v := range x {
		sum += v * v
	}
	m.LevelDB = dB(math.Sqrt(sum / float64(n)))
	win := hann(n)
	re, im := make([]float64, n), make([]float64, n)
	for i := range n {
		re[i] = x[i] * win[i]
	}
	fft(re, im)
	var total, bass, treble, wsum float64
	for k := 1; k < n/2; k++ {
		hz := float64(k) * float64(c.Rate) / float64(n)
		p := re[k]*re[k] + im[k]*im[k]
		total += p
		wsum += p * hz
		if hz < 250 {
			bass += p
		}
		if hz > 4000 {
			treble += p
		}
	}
	if total <= 0 {
		return m
	}
	m.BassDB = max(10*math.Log10(bass/total+1e-12), -120)
	m.TrebleDB = max(10*math.Log10(treble/total+1e-12), -120)
	m.CentroidHz = math.Round(wsum / total)
	return m
}
