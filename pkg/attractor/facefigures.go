package attractor

import (
	"cmp"
	"math"
	"slices"
	"time"
)

// The models on the faces of the Video Solids as lines, for what has no card program of its
// own to draw them (facemodels_js.go).

const (
	// faceFiguresMost is how many points they have together: two bytes count them.
	faceFiguresMost = 60000
	// faceFiguresPace is how long a picture is spent on those still to be made.
	faceFiguresPace = 30 * time.Millisecond
	// faceFigureLap is how many seconds a beam takes along its trail.
	faceFigureLap = 9
	// faceFigureRoom is how much of its face one fills.
	faceFigureRoom = 0.94
)

// facedFirst are the places of faces, those most turned to the eye first.
func facedFirst(faces []videoFace, turn Turn) []int {
	near := make([]int, len(faces))
	for i := range near {
		near[i] = i
	}
	slices.SortFunc(near, func(a, b int) int {
		return cmp.Compare(turn.Of(faces[b].out)[2], turn.Of(faces[a].out)[2])
	})
	return near
}

// FaceFigures are those made so far.
type FaceFigures struct {
	made    map[int]FaceFigure
	seconds float64 // what the beams have run
}

// On is fig, the solid's edges, with what its faces show, as seen at turn and since seconds
// later than the one before.
func (r *FaceFigures) On(fig Figure, knob func(id string) float64, turn Turn, since float64) Figure {
	if VideoCubeShows(VideoCubeModel, true, knob) != VideoCubeModels {
		return fig
	}
	if r.made == nil {
		r.made = map[int]FaceFigure{}
	}
	r.seconds += since
	s := VideoSolidOf(knob)
	faces := s.faces(turn)
	whole := s.Shatter <= 0 && s.Open <= 0
	if s.Shatter > 0 { // the pieces carry no lines
		return fig
	}
	seen := facedFirst(faces, turn)
	if whole {
		away := slices.IndexFunc(seen, func(i int) bool {
			return turn.Of(faces[i].out)[2] <= vecDot(faces[i].mid, faces[i].out)/(InsideEye*videoCubeSpan)
		})
		if away >= 0 {
			seen = seen[:away]
		}
	}
	points := append(make([][3]float64, 0, faceFiguresMost+2), fig.Points...)
	edges := append(make([]uint16, 0, 2*faceFiguresMost+len(fig.Edges)), fig.Edges...)
	colors := append(make([][3]float32, 0, faceFiguresMost+2), fig.Colors...)
	for len(colors) < len(points) {
		colors = append(colors, [3]float32{})
	}
	each, from := (faceFiguresMost-len(points))/max(len(seen), 1), time.Now()
	head := math.Mod(r.seconds/faceFigureLap, 1)
	for _, i := range seen {
		model := i % len(FaceModels)
		f, made := r.made[model]
		if !made {
			if time.Since(from) > faceFiguresPace {
				continue
			}
			f = FaceFigureOf(FaceModels[model])
			r.made[model] = f
		}
		face := &faces[i]
		room := face.fits() * faceFigureRoom
		pair, every := 1, 1
		if f.Kind != FigurePath { // lines have two ends, and a dot is drawn as a short one
			pair = 2
		}
		size := 1
		if f.Kind == FigurePoints {
			size = 2
		}
		for len(f.Points)*size/every > max(each, 2) {
			every++
		}
		hue := math.Mod(float64(model)*0.6180339887, 1)
		start := len(points)
		add := func(k int, aside float64) {
			p := f.Points[k]
			q := turn.Of([3]float64{float64(p[0]), float64(p[1]), float64(p[2])})
			points = append(points, face.at((q[0]+aside)*room*face.half[0], q[1]*room*face.half[1]))
			along := float64(k) / float64(len(f.Points))
			colors = append(colors, faceFigureColor(hue+0.22*along, head-along, 0.65+0.35*q[2], f.Light))
		}
		switch f.Kind {
		case FigurePath:
			for k := 0; k < len(f.Points); k += every {
				add(k, 0)
				if n := len(points); n > start+1 {
					edges = append(edges, uint16(n-2), uint16(n-1)) //nolint:gosec // within faceFiguresMost
				}
			}
		case FigurePoints:
			for k := 0; k < len(f.Points); k += every {
				add(k, 0)
				add(k, 0.012)
				edges = append(edges, uint16(len(points)-2), uint16(len(points)-1)) //nolint:gosec // within faceFiguresMost
			}
		default:
			for k := 0; k+1 < len(f.Points); k += pair * every {
				add(k, 0)
				add(k+1, 0)
				edges = append(edges, uint16(len(points)-2), uint16(len(points)-1)) //nolint:gosec // within faceFiguresMost
			}
		}
	}
	fig.Points, fig.Edges, fig.Colors = points, edges, colors
	return fig
}

// faceFigureSteps is how finely the color circle and the trail are divided.
const faceFigureSteps = 1024

// faceFigureHues are the colors round the circle, and faceFigureBeam how white and how
// bright the trail is behind the beam's head.
var faceFigureHues, faceFigureBeam = func() (hues [faceFigureSteps][3]float32, beam [faceFigureSteps][2]float64) {
	for i := range hues {
		at := float64(i) / faceFigureSteps
		for k, third := range [3]float64{0, 0.33, 0.67} {
			hues[i][k] = float32(0.5 + 0.5*math.Cos(2*math.Pi*(at+third)))
		}
		beam[i] = [2]float64{0.7 * math.Exp(-60*at), 1.4 + 2*math.Exp(-12*at)}
	}
	return hues, beam
}()

// faceFigureStep is at, of which only the part after the point counts, as a place in them.
func faceFigureStep(at float64) int {
	return int(math.Floor(at*faceFigureSteps)) & (faceFigureSteps - 1)
}

// faceFigureColor is the color at hue, behind the beam's head by so much of the trail. It
// is brighter than the page's, whose lines add to those under them.
func faceFigureColor(hue, behind, near, light float64) (out [3]float32) {
	beam := &faceFigureBeam[faceFigureStep(behind)]
	w, l := float32(beam[0]), float32(min(light*beam[1], 1)*near)
	for k, c := range &faceFigureHues[faceFigureStep(hue)] {
		out[k] = (c + (1-c)*w) * l
	}
	return out
}
