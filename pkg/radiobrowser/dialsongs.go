package radiobrowser

import "strconv"

// dialSongRoom is the least of the dial between two songs' ticks: closer, a
// folder of thousands is a solid bar.
const dialSongRoom = 0.004

// DialSongs places count songs on the dial evenly, in their order, numbered from
// 1. A figure stands at each round number, no closer than gap to the next.
func DialSongs(count int, gap float64) Dial {
	d := Dial{At: make([]float64, count)}
	if count == 0 {
		return d
	}
	d.Spans = []DialSpan{{Band: BandFile, From: 0, To: 1}}
	for i := range d.At {
		d.At[i] = (float64(i) + 0.5) / float64(count)
		if n := len(d.Ticks); n == 0 || d.At[i]-d.Ticks[n-1] >= dialSongRoom {
			d.Ticks = append(d.Ticks, d.At[i])
		}
	}
	step := dialSongStep(count, gap)
	for n := step; n <= count; n += step {
		d.Figures = append(d.Figures, DialFigure{Text: strconv.Itoa(n), At: d.At[n-1]})
	}
	return d
}

// dialSongStep is the least of 1, 2, 5, 10, 20 and so on that keeps the figures
// of count songs gap apart.
func dialSongStep(count int, gap float64) int {
	for ten := 1; ; ten *= 10 {
		for _, n := range []int{1, 2, 5} {
			if float64(n*ten) >= gap*float64(count) {
				return n * ten
			}
		}
	}
}
