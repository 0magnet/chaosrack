package testpattern

import "math"

// strip is one color in a row of them, and how wide it is of the whole.
type strip struct {
	wide  float64
	color rgb
}

// strips are ss side by side over w pixels, black past the last.
func strips(w int, ss []strip) painter {
	row := make([]rgb, w)
	var from float64
	for _, s := range ss {
		to := from + s.wide
		for x := edge(from, w); x < min(edge(to, w), w); x++ {
			row[x] = s.color
		}
		from = to
	}
	return func(x, _ int) rgb { return row[x] }
}

// edge is the pixel that a line at part of size lies before.
func edge(part float64, size int) int { return int(math.Round(part * float64(size))) }

// band is a painter for a part of the height.
type band struct {
	high float64
	at   painter
}

func bands(h int, bs []band) painter {
	rows := make([]painter, h)
	var from float64
	for i, b := range bs {
		to := from + b.high
		last := edge(to, h)
		if i == len(bs)-1 {
			last = h
		}
		for y := edge(from, h); y < min(last, h); y++ {
			rows[y] = b.at
		}
		from = to
	}
	return func(x, y int) rgb { return rows[y](x, y) }
}

// barColors are the bars in the order of their brightness, as every standard has
// them: white, yellow, cyan, green, magenta, red, blue.
var barColors = [7]rgb{{1, 1, 1}, {1, 1, 0}, {0, 1, 1}, {0, 1, 0}, {1, 0, 1}, {1, 0, 0}, {0, 0, 1}}

func (c rgb) times(k float64) rgb { return rgb{c[0] * k, c[1] * k, c[2] * k} }

// evenBars are eight even bars, black the last: 100/0/colors/0 of ITU-R BT.471-1
// recommends 1.1, which is (a) at 100% and (b), the EBU's, at 75%.
func evenBars(white, colors float64) []strip {
	out := make([]strip, 0, 8)
	for i, c := range barColors {
		k := colors
		if i == 0 {
			k = white
		}
		out = append(out, strip{1. / 8, c.times(k)})
	}
	return append(out, strip{1. / 8, rgb{}})
}

// The signals of the I and Q axes with enough brightness under them for no color
// to be less than none: SMPTE RP 219-1:2014 Tables B.5 and B.7, as R, G and B.
var (
	minusI = rgb{0, 0.2457, 0.4126}
	plusQ  = rgb{0.2531, 0, 0.4711}
)

// barsSMPTE is laid out as SMPTE EG 1-1990 figure 2. Its near blacks are 4 IRE units off
// the setup (figure 4), of the 92.5 from there to white.
func barsSMPTE(w int) []band {
	const b, over = 1. / 7, 4 / 92.5
	bars := make([]strip, 7)
	for i, c := range barColors {
		bars[i] = strip{b, c.times(0.75)}
	}
	set := make([]strip, 7)
	for i := range set {
		set[i] = strip{wide: b}
		if i%2 == 0 {
			set[i].color = bars[6-i].color
		}
	}
	return []band{
		{2. / 3, strips(w, bars)},
		{1. / 12, strips(w, set)},
		{1. / 4, strips(w, []strip{{5 * b / 4, minusI}, {5 * b / 4, gray(1)}, {5 * b / 4, plusQ}, {5 * b / 4, rgb{}},
			{b / 3, rgb{}}, {b / 3, rgb{}}, {b / 3, gray(over)}, {b, rgb{}}})},
	}
}

// barsHD is laid out as SMPTE RP 219-1:2014 figure 1, with -I and +Q chosen for
// *2 and *3. Its -2% black is black here.
func barsHD(w int) []band {
	const d, c = 1. / 8, 3. / 4 / 7
	bars := []strip{{d, gray(0.4)}}
	for _, col := range barColors {
		bars = append(bars, strip{c, col.times(0.75)})
	}
	bars = append(bars, strip{d, gray(0.4)})

	ramp := strips(w, []strip{{d, rgb{1, 1, 0}}, {c, plusQ}, {5 * c, rgb{}}, {c, gray(1)}, {d, rgb{1, 0, 0}}})
	from, to := edge(d+c, w), edge(d+6*c, w)
	return []band{
		{7. / 12, strips(w, bars)},
		{1. / 12, strips(w, []strip{{d, rgb{0, 1, 1}}, {c, minusI}, {6 * c, gray(0.75)}, {d, rgb{0, 0, 1}}})},
		{1. / 12, func(x, y int) rgb {
			if x >= from && x < to {
				return gray(float64(x-from) / float64(max(to-from-1, 1)))
			}
			return ramp(x, y)
		}},
		{1. / 4, strips(w, []strip{{d, gray(0.15)}, {3 * c / 2, rgb{}}, {2 * c, gray(1)}, {5 * c / 6, rgb{}},
			{c / 3, rgb{}}, {c / 3, rgb{}}, {c / 3, gray(0.02)}, {c / 3, rgb{}}, {c / 3, gray(0.04)}, {c, rgb{}}, {d, gray(0.15)}})},
	}
}
