package lookdeck

import (
	"image"
	"math"
)

// Scale draws the part from of src over box of dst, which it lies inside, between the
// pixels when larger and as their mean when smaller. golang.org/x/image/draw would add a
// tenth of a megabyte to the page.
func Scale(dst *image.RGBA, box image.Rectangle, src *image.RGBA, from image.Rectangle) {
	from = from.Intersect(src.Rect)
	in := box.Intersect(dst.Rect)
	if in.Empty() || from.Empty() {
		return
	}
	columns := axisSamples(box.Min.X, box.Dx(), in.Min.X, in.Max.X, from.Min.X, from.Dx())
	rows := axisSamples(box.Min.Y, box.Dy(), in.Min.Y, in.Max.Y, from.Min.Y, from.Dy())
	for y, row := range rows {
		out := dst.Pix[dst.PixOffset(in.Min.X, in.Min.Y+y):]
		for x, column := range columns {
			var sum [3]float32
			for _, r := range row {
				line := src.Pix[src.PixOffset(src.Rect.Min.X, r.at):]
				for _, c := range column {
					p, k := line[4*(c.at-src.Rect.Min.X):], r.share*c.share
					sum[0] += k * float32(p[0])
					sum[1] += k * float32(p[1])
					sum[2] += k * float32(p[2])
				}
			}
			q := out[4*x : 4*x+4]
			q[0], q[1], q[2], q[3] = uint8(sum[0]+0.5), uint8(sum[1]+0.5), uint8(sum[2]+0.5), 255
		}
	}
}

// axisSample is one source pixel of a drawn one, and its share of it.
type axisSample struct {
	at    int
	share float32
}

// axisSamples is what each drawn pixel from first to last is made of, where length pixels
// at start show size source pixels at origin.
func axisSamples(start, length, first, last, origin, size int) [][]axisSample {
	step := float64(size) / float64(length)
	reach := max(step, 1) // the width of the tent, half of it to each side
	out := make([][]axisSample, 0, last-first)
	for p := first; p < last; p++ {
		center := (float64(p-start)+0.5)*step - 0.5
		var samples []axisSample
		total := 0.0
		for i := int(math.Ceil(center - reach)); float64(i) <= center+reach; i++ {
			share := 1 - math.Abs(float64(i)-center)/reach
			if share <= 0 {
				continue
			}
			total += share
			samples = append(samples, axisSample{origin + min(max(i, 0), size-1), float32(share)})
		}
		for i := range samples {
			samples[i].share /= float32(total)
		}
		out = append(out, samples)
	}
	return out
}
