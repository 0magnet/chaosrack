package acoustics

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"math"
	"math/cmplx"
)

const (
	responsePointsOctave = 48
	// ResponsePoints is how many frequencies a ResponseCurve has, from 20 Hz to 20 kHz.
	ResponsePoints = 480
)

// ResponseHz is frequency i of a ResponseCurve.
func ResponseHz(i int) float64 { return logSweepLow * math.Pow(2, float64(i)/responsePointsOctave) }

// ResponseCurve is a measured response at ResponsePoints frequencies: how loud, how late
// once the delay is taken off, and how far to trust both, 0 where nothing was measured.
type ResponseCurve struct {
	DB, Degrees, Trust [ResponsePoints]float32
}

// Empty reports whether nothing was measured.
func (c *ResponseCurve) Empty() bool {
	for _, t := range c.Trust {
		if t > 0 {
			return false
		}
	}
	return true
}

// CalibrationTake is the curve without what the microphone added.
func (c ResponseCurve) CalibrationTake(mic *Calibration) ResponseCurve {
	if mic.Empty() {
		return c
	}
	for i := range c.DB {
		db, degrees := mic.At(ResponseHz(i))
		c.DB[i] -= float32(db)
		c.Degrees[i] = float32(degreesWrapped(float64(c.Degrees[i]) - degrees))
	}
	return c
}

// MiddleDB is the mean level from 500 Hz to 2 kHz, which a curve is drawn around.
func (c *ResponseCurve) MiddleDB() float64 {
	sum, n := 0.0, 0
	for i, db := range c.DB {
		if f := ResponseHz(i); f >= 500 && f <= 2000 && c.Trust[i] > 0 {
			sum += float64(db)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// Banded is the curve in bands, as the transfer function shows its own: the mean power,
// the mean direction and the mean trust of each.
func (c *ResponseCurve) Banded(bands []RTABand) TransferResult {
	n := len(bands)
	r := TransferResult{
		OK: !c.Empty(), Averages: 1, Bands: bands,
		MagDB: make([]float64, n), PhaseDeg: make([]float64, n), Coherence: make([]float64, n), RefDB: make([]float64, n),
	}
	for i, b := range bands {
		first := int(math.Ceil(responsePointsOctave * math.Log2(b.Lo/logSweepLow)))
		last := int(math.Floor(responsePointsOctave * math.Log2(b.Hi/logSweepLow)))
		var sum complex128
		power, trust, count := 0.0, 0.0, 0.0
		for j := max(first, 0); j <= min(last, ResponsePoints-1); j++ {
			if c.Trust[j] <= 0 {
				continue
			}
			p := math.Pow(10, float64(c.DB[j])/10)
			sum += cmplx.Rect(math.Sqrt(p), float64(c.Degrees[j])*math.Pi/180)
			power += p
			trust += float64(c.Trust[j])
			count++
		}
		if count == 0 {
			r.MagDB[i], r.RefDB[i] = transferFloorDB, transferFloorDB
			continue
		}
		r.MagDB[i] = decibels(power / count)
		r.PhaseDeg[i] = cmplx.Phase(sum) * 180 / math.Pi
		r.Coherence[i] = trust / count
	}
	return r
}

// responseCurveBytes is a stored curve: a point is hundredths of a dB, tenths of a
// degree and 255ths of trust.
const responseCurveBytes = ResponsePoints * 5

// String is the curve as text to store, which ResponseCurveParse reads.
func (c *ResponseCurve) String() string {
	b := make([]byte, 0, responseCurveBytes)
	for i := range c.DB {
		b = binary.LittleEndian.AppendUint16(b, uint16(int16(math.Round(float64(min(max(c.DB[i], -300), 300))*100)))) //nolint:gosec // held in reach
		b = binary.LittleEndian.AppendUint16(b, uint16(int16(math.Round(float64(c.Degrees[i])*10))))                  //nolint:gosec // within half a turn
		b = append(b, byte(math.Round(float64(min(max(c.Trust[i], 0), 1))*255)))
	}
	return base64.StdEncoding.EncodeToString(b)
}

// ResponseCurveParse reads what String wrote.
func ResponseCurveParse(text string) (c ResponseCurve, err error) {
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return c, err
	}
	if len(b) != responseCurveBytes {
		return c, errors.New("not a response curve")
	}
	for i := range c.DB {
		p := b[i*5:]
		c.DB[i] = float32(int16(binary.LittleEndian.Uint16(p))) / 100         //nolint:gosec // as it was written
		c.Degrees[i] = float32(int16(binary.LittleEndian.Uint16(p[2:]))) / 10 //nolint:gosec // as it was written
		c.Trust[i] = float32(p[4]) / 255
	}
	return c, nil
}
