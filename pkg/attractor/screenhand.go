package attractor

import "math"

// A hand on the rack's screens turns the 3D model that they show, as a hand on the scene
// does. What is flat on a screen stays as it is.

// screenHandGain is how many scene pixels a pixel of a screen turns a model by: the
// screens are small.
const screenHandGain = 2

// ScreenTurns is what a hand on a monitor of the scene turns.
type ScreenTurns int

const (
	// ScreenTurnsNothing is a flat picture's.
	ScreenTurnsNothing ScreenTurns = iota
	// ScreenTurnsModel is the model on the screen.
	ScreenTurnsModel
	// ScreenTurnsInside is the one inside it.
	ScreenTurnsInside
)

// MonitorTurns is that with shown on the scene, and inside on the Video bay's picture, or
// "" there, LAYER being at layer.
func MonitorTurns(shown, inside, layer string) ScreenTurns {
	if inside != "" && (shown == modelVideo.Key || InsideHanded(shown, true, layer)) {
		return TVTurns(inside)
	}
	if shown == "" || shown == modelVideo.Key || isTexturePlane(shown) || shown == "pong" {
		return ScreenTurnsNothing
	}
	return ScreenTurnsModel
}

// TVTurns is what a hand on the Video bay's screen turns, with inside on it.
func TVTurns(inside string) ScreenTurns {
	if inside == "" || insideSheeted(inside) {
		return ScreenTurnsNothing
	}
	return ScreenTurnsInside
}

// MonitorHand is a drag on a monitor as one on the scene.
type MonitorHand struct {
	from, to [2]float64 // where it began, on the monitor and on the scene
	scale    float64    // the scene's pixels to one of the monitor's
	roll     bool
}

// Begin is where a press at x, y of a monitor wide by high is on a scene that is size, of
// which it shows part (x, y, width and height), or not ok beside the picture.
func (m *MonitorHand) Begin(x, y, wide, high float64, part [4]float64, size [2]float64) (sx, sy float64, ok bool) {
	if part[2] <= 0 || part[3] <= 0 || wide <= 0 || high <= 0 {
		return 0, 0, false
	}
	m.scale = 1 / min(wide/part[2], high/part[3])
	u, v := (x-wide/2)*m.scale, (y-high/2)*m.scale
	if math.Abs(u) > part[2]/2 || math.Abs(v) > part[3]/2 {
		return 0, 0, false
	}
	sx, sy = part[0]+part[2]/2+u, part[1]+part[3]/2+v
	m.from, m.to = [2]float64{x, y}, [2]float64{sx, sy}
	m.roll = insideRim(sx, sy, size[0], size[1])
	return sx, sy, true
}

// Moved is where it is on the scene when it is at x, y of the monitor.
func (m *MonitorHand) Moved(x, y float64) (sx, sy float64) {
	k := m.scale
	if !m.roll {
		k = screenHandGain
	}
	return m.to[0] + (x-m.from[0])*k, m.to[1] + (y-m.from[1])*k
}

// insideRim reports whether a drag that begins at x, y of a view w by h rolls the model.
func insideRim(x, y, w, h float64) bool {
	r := min(w, h) / 2
	return r > 0 && math.Hypot(x-w/2, y-h/2) > 0.65*r
}

// TVHand is a drag on the Video bay's screen, which has the model inside.
type TVHand struct {
	hand InsideHand
	face int        // whose camera it is on, with those of the Video Solids there
	box  [4]float64 // that one's part of the screen, or the whole picture
	from [2]float64
}

// Begin starts one at x, y of a screen wide by high, and reports whether the picture is
// there. shows is what the Video Solids have on the faces, which are s's.
func (t *TVHand) Begin(v InsideView, shows int, s VideoSolid, x, y, wide, high float64) bool {
	k := min(wide/InsideWide, high/InsideHigh)
	w, h := k*InsideWide, k*InsideHigh
	t.box = [4]float64{(wide - w) / 2, (high - h) / 2, w, h}
	u, n := x-t.box[0], y-t.box[1]
	if k <= 0 || u < 0 || n < 0 || u >= w || n >= h {
		return false
	}
	if shows == VideoCubeCameras {
		sheet := s.Sheet()
		across, down := float64(sheet.Columns), float64(sheet.Rows)
		column, row := math.Floor(u/w*across), math.Floor(n/h*down)
		if t.face = int(row)*sheet.Columns + int(column); t.face >= s.Faces() {
			return false
		}
		t.box = [4]float64{t.box[0] + column*w/across, t.box[1] + row*h/down, w / across, h / down}
	}
	t.from = [2]float64{x - t.box[0], y - t.box[1]}
	t.hand.Begin(v, t.from[0], t.from[1], t.box[2], t.box[3])
	return true
}

// Turned is the X, Y and Z that the Inside module's knobs have with it at x, y.
func (t *TVHand) Turned(v InsideView, model string, outer Turn, shows int, s VideoSolid, x, y float64) [3]float64 {
	x, y = x-t.box[0], y-t.box[1]
	if !t.hand.roll {
		x, y = t.from[0]+(x-t.from[0])*screenHandGain, t.from[1]+(y-t.from[1])*screenHandGain
	}
	return t.hand.turnedBy(v, model, outer, tvSight(shows, s, t.face, outer), x, y)
}

// tvSight is how the picture has what is in it turned.
func tvSight(shows int, s VideoSolid, face int, outer Turn) Turn {
	switch shows {
	case VideoCubeWindow, VideoCubeFree:
		return outer
	case VideoCubeCameras:
		if face < s.Faces() {
			return s.Sight(face)
		}
	}
	return TurnOf([3]float64{})
}
