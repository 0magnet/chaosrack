package acoustics

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Calibration is what a microphone's own response adds, from the text file that came
// with it: decibels, and where the file has them degrees, by rising frequency.
type Calibration struct {
	Hz, DB, Degrees []float64 // Degrees is empty where the file has none
}

const (
	// CalibrationBytesMost is the largest file that is read.
	CalibrationBytesMost = 1 << 20
	// calibrationDBMost is the most that a microphone is taken to be off.
	calibrationDBMost = 60
)

// CalibrationParse reads a calibration file: a line a frequency, with its decibels and
// maybe its phase, after any lines of words such as miniDSP's Sens Factor.
func CalibrationParse(text string) (c Calibration, err error) {
	if len(text) > CalibrationBytesMost {
		return c, errors.New("too large for a calibration")
	}
	if strings.ContainsRune(text, 0) {
		return c, errors.New("not a text file")
	}
	text = strings.TrimPrefix(text, "\ufeff")
	columns := 0
	for i, line := range strings.FieldsFunc(strings.ReplaceAll(text, "\r\n", "\n"), func(r rune) bool { return r == '\n' || r == '\r' }) {
		line = strings.TrimSpace(line)
		if line == "" || strings.ContainsRune(`*#";`, rune(line[0])) {
			continue
		}
		row, ok := calibrationRow(line)
		if !ok {
			if !strings.ContainsRune("0123456789.+-", rune(line[0])) {
				continue // words, as Room EQ Wizard passes over
			}
			return Calibration{}, fmt.Errorf("line %d is not numbers", i+1)
		}
		if columns == 0 {
			columns = len(row)
		}
		if err := c.add(row, columns); err != nil {
			return Calibration{}, fmt.Errorf("line %d %w", i+1, err)
		}
	}
	switch n := len(c.Hz); {
	case n < 2:
		return Calibration{}, errors.New("no frequencies in it")
	case c.Hz[0] > logSweepHigh || c.Hz[n-1] < logSweepLow:
		return Calibration{}, errors.New("no frequency that is heard")
	}
	return c, nil
}

// calibrationRow is the numbers of a line.
func calibrationRow(line string) (row []float64, ok bool) {
	for _, field := range strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ';' || r == '\t' || r == ' ' }) {
		v, err := strconv.ParseFloat(field, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, false
		}
		row = append(row, v)
	}
	return row, len(row) > 0
}

func (c *Calibration) add(row []float64, columns int) error {
	switch n := len(c.Hz); {
	case len(row) < 2 || len(row) > 3:
		return fmt.Errorf("has %d numbers, not 2 or 3", len(row))
	case len(row) != columns:
		return fmt.Errorf("has %d numbers, the first %d", len(row), columns)
	case row[0] <= 0:
		return errors.New("has no frequency over 0")
	case n > 0 && row[0] <= c.Hz[n-1]:
		return errors.New("is not over the frequency before")
	case math.Abs(row[1]) > calibrationDBMost:
		return fmt.Errorf("is %g dB off", row[1])
	}
	c.Hz, c.DB = append(c.Hz, row[0]), append(c.DB, row[1])
	if columns == 3 {
		c.Degrees = append(c.Degrees, row[2])
	}
	return nil
}

// Empty reports whether there is no calibration.
func (c *Calibration) Empty() bool { return len(c.Hz) == 0 }

// At is the calibration at f: between two of its frequencies by the logarithm of f, and
// past either end as at that end.
func (c *Calibration) At(f float64) (db, degrees float64) {
	if c.Empty() {
		return 0, 0
	}
	n := len(c.Hz)
	i := sort.SearchFloat64s(c.Hz, f)
	lo, hi, t := i-1, i, 0.0
	switch {
	case i == 0:
		lo = 0
	case i == n:
		hi = n - 1
	default:
		t = math.Log(f/c.Hz[lo]) / math.Log(c.Hz[hi]/c.Hz[lo])
	}
	db = c.DB[lo] + t*(c.DB[hi]-c.DB[lo])
	if len(c.Degrees) == n {
		degrees = c.Degrees[lo] + t*degreesWrapped(c.Degrees[hi]-c.Degrees[lo])
	}
	return db, degrees
}

// degreesWrapped is d brought to within half a turn of 0.
func degreesWrapped(d float64) float64 { return d - 360*math.Round(d/360) }
