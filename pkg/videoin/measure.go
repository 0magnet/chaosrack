package videoin

// What the rack reads off the camera to move its knobs: how bright the
// picture is, how much of it moved since the last frame, and where the
// movement was. Worked out on a small copy of the picture, so it costs
// little on any front end.

// The measuring grid's size: each frame is read at this many points.
const (
	meterW = 64
	meterH = 48
)

// Measures are a frame's modulation sources, each 0 to 1.
type Measures struct {
	// Brightness is the picture's mean luma.
	Brightness float32
	// Motion is how much of the picture changed since the last frame.
	Motion float32
	// X and Y are where it changed, its centroid across from the left and
	// down from the top; 0.5 where nothing moved.
	X, Y float32
}

// motionGain scales the mean luma change to the Motion source: a hand
// waved across a quarter of the frame reads about 1.
const motionGain = 8

// motionFloor is the change in a cell that counts as movement, above a
// camera's noise.
const motionFloor = 0.04

// Meter measures the frames of one camera in turn.
type Meter struct {
	prev, cur []float32
	seq       uint64
	last      Measures
	frames    int
}

// Measure is f's measures against the frame measured before it. The same
// frame measured again gives the same answer.
func (m *Meter) Measure(f *Frame) Measures {
	if f == nil || f.W == 0 || f.H == 0 {
		return m.last
	}
	if f.Seq != 0 && f.Seq == m.seq {
		return m.last
	}
	m.seq = f.Seq
	if m.cur == nil {
		m.cur, m.prev = make([]float32, meterW*meterH), make([]float32, meterW*meterH)
	}
	m.prev, m.cur = m.cur, m.prev
	var sum, moved, mx, my float64
	for gy := range meterH {
		y := (2*gy + 1) * f.H / (2 * meterH)
		for gx := range meterW {
			x := (2*gx + 1) * f.W / (2 * meterW)
			i := 4 * (y*f.W + x)
			l := (0.299*float32(f.Pix[i]) + 0.587*float32(f.Pix[i+1]) + 0.114*float32(f.Pix[i+2])) / 255
			m.cur[gy*meterW+gx] = l
			sum += float64(l)
		}
	}
	out := Measures{Brightness: float32(sum / (meterW * meterH)), X: 0.5, Y: 0.5}
	m.frames++
	if m.frames > 1 {
		var change float64
		for i, l := range m.cur {
			d := float64(l - m.prev[i])
			if d < 0 {
				d = -d
			}
			change += d
			if d > motionFloor {
				moved += d
				mx += d * (float64(i%meterW) + 0.5) / meterW
				my += d * (float64(i/meterW) + 0.5) / meterH
			}
		}
		out.Motion = float32(min(change/(meterW*meterH)*motionGain, 1))
		if moved > 0 {
			out.X, out.Y = float32(mx/moved), float32(my/moved)
		}
	}
	m.last = out
	return out
}
