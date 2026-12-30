package rackcanvas

import (
	"image"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// pagePath draws an item's line over its box (rackpic.Item.Path), as large as the box
// holds it and in its middle, as an SVG is.
func (c *Canvas) pagePath(it *rackpic.Item, clip image.Rectangle) {
	wide, high, line := it.PathBox[0], it.PathBox[1], it.PathBox[2]
	if wide <= 0 || high <= 0 {
		return
	}
	k := min(it.W/wide, it.H/high) * c.scale
	cx, cy := c.pageCenter(it)
	x0, y0 := cx-wide*k/2, cy-high*k/2
	ink := rackpic.RGB(*it.Ink)
	at := svgPathPoints(it.Path)
	for i := 1; i < len(at); i++ {
		bar(c.Image, x0+at[i-1][0]*k, y0+at[i-1][1]*k, x0+at[i][0]*k, y0+at[i][1]*k, line*k, ink, clip)
	}
}

// svgCurveSteps is how many straight pieces a curve is drawn in.
const svgCurveSteps = 8

// svgPathPoints is the line of an SVG path of one piece whose commands are M, L, C, S
// and Q, as points; nil for any other.
func svgPathPoints(d string) (out [][2]float64) {
	args := map[byte]int{'M': 1, 'L': 1, 'C': 3, 'S': 2, 'Q': 2}
	var command byte
	var control [2]float64 // the last curve's second, which S goes on from
	for len(strings.TrimSpace(d)) > 0 {
		d = strings.TrimSpace(d)
		if d[0] >= 'A' {
			command, d = d[0], d[1:]
			continue
		}
		n := args[command]
		if n == 0 {
			return nil
		}
		p := make([][2]float64, n)
		for i := range 2 * n {
			d = strings.TrimLeft(d, " ,")
			end := strings.IndexFunc(d, func(r rune) bool { return (r < '0' || r > '9') && r != '.' && r != '-' })
			if end < 0 {
				end = len(d)
			}
			v, err := strconv.ParseFloat(d[:end], 64)
			if err != nil {
				return nil
			}
			p[i/2][i%2], d = v, d[end:]
		}
		if command == 'M' || command == 'L' {
			out = append(out, p[0])
			control = p[0]
			continue
		}
		if len(out) == 0 {
			return nil
		}
		from := out[len(out)-1]
		switch command {
		case 'S':
			p = [][2]float64{{2*from[0] - control[0], 2*from[1] - control[1]}, p[0], p[1]}
		case 'Q':
			q, to := p[0], p[1]
			p = [][2]float64{{from[0] + 2*(q[0]-from[0])/3, from[1] + 2*(q[1]-from[1])/3}, {to[0] + 2*(q[0]-to[0])/3, to[1] + 2*(q[1]-to[1])/3}, to}
		}
		for s := 1; s <= svgCurveSteps; s++ {
			t := float64(s) / svgCurveSteps
			u := 1 - t
			var at [2]float64
			for a := range at {
				at[a] = u*u*u*from[a] + 3*u*u*t*p[0][a] + 3*u*t*t*p[1][a] + t*t*t*p[2][a]
			}
			out = append(out, at)
		}
		control = p[1]
	}
	return out
}
