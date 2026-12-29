package attractor

import (
	"image/color"
	"math"

	"github.com/0magnet/chaosrack/pkg/acoustics"
)

// The spectrogram's columns while AXIS is on notes: every semitone the same
// height, so a chord is the same shape wherever it is played and an octave is
// always the same step up. The transform's bins cannot be stretched into
// that, there being a handful of them for the whole bottom two octaves, so
// the columns come from the constant-Q analyzer (acoustics.NoteAnalyzer).

const (
	// noteRowsPer is how many rows each of the analyzer's bins is drawn over.
	noteRowsPer = 2
	// noteColumnMin is the fewest samples between two readings: with a hop
	// shorter than this the last column is drawn again. The analyzer's
	// shortest window but for the top octave's is longer.
	noteColumnMin = 256
	// noteReliefMin is that for SpectroFeed.Relief.
	noteReliefMin = 1024
	// noteColumnGain brings the analyzer's levels, 0 dB for a full-scale
	// sine, to the magnitudes the 1024-point transform gives the same sine,
	// so MIN and MAX read the same on both axes.
	noteColumnGain = 256
	// noteMarkEvery and noteMarkLong are the octave marks: a dash at each C,
	// this many columns long, this often.
	noteMarkEvery, noteMarkLong = 24, 6
)

// noteColumns makes the columns: the analyzer, and the last one made.
type noteColumns struct {
	analyzer *acoustics.NoteAnalyzer
	levels   []float64
	last     []byte
	since    int  // samples taken in since last was made
	made     int  // columns handed out
	relief   bool // SpectroFeed.Relief
}

// column takes in the hop x at rate sr and is the column after it, colored
// by pixel, the lowest note first.
func (n *noteColumns) column(x []float32, sr int, pixel func(float64) color.Color) []byte {
	if n.analyzer == nil || n.analyzer.Rate() != sr {
		*n = noteColumns{relief: n.relief, analyzer: acoustics.NewNoteAnalyzer(sr), levels: make([]float64, acoustics.NoteBins), since: noteReliefMin}
	}
	n.analyzer.Push(x)
	n.since += len(x)
	least := noteColumnMin
	if n.relief {
		least = noteReliefMin
	}
	if n.since >= least || n.last == nil {
		n.since = 0
		n.analyzer.Levels(n.levels)
		n.last = make([]byte, 4*noteRowsPer*len(n.levels))
		for i, db := range n.levels {
			next := db
			if i+1 < len(n.levels) {
				next = n.levels[i+1]
			}
			for k := range noteRowsPer {
				v := db + (next-db)*float64(k)/noteRowsPer
				r, g, b, _ := pixel(noteColumnGain * math.Pow(10, v/20)).RGBA()
				o := 4 * (i*noteRowsPer + k)
				n.last[o], n.last[o+1], n.last[o+2], n.last[o+3] = byte(r>>8), byte(g>>8), byte(b>>8), 255 //nolint:gosec // RGBA is 16 bits
			}
		}
	}
	col := append([]byte(nil), n.last...)
	if !n.relief && n.made%noteMarkEvery < noteMarkLong {
		for i := 0; i < len(n.levels); i += 12 * acoustics.NoteSteps {
			for c := range 3 { // a quarter of the way to white
				o := 4*i*noteRowsPer + c
				col[o] += (255 - col[o]) / 4
			}
		}
	}
	n.made++
	return col
}
