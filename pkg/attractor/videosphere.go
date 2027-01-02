package attractor

import (
	"cmp"
	"math"
	"slices"
	"sync"
)

// The Video Solids' sphere: a solid with any number of flat faces, all of about one size.
// Points that keep apart on a ball have a plane each, and what those leave is the solid.
// Nearly all its faces are hexagons.

// VideoCubeSize is how many faces it has.
const VideoCubeSize = "videocube-size"

const (
	videoSphereLeast = 12
	// VideoSphereMost is the most, which has room for every model there is.
	VideoSphereMost = 512
	// videoSphereRounds is how often the points push each other apart.
	videoSphereRounds = 120
	// videoSphereNear is how many neighbors can touch a face.
	videoSphereNear = 18
)

// videoSphere keeps the last one made.
var videoSphere struct {
	sync.Mutex
	count int
	faces []videoFace
}

// videoSphereFaces are its faces, from the top round and round to the bottom. They are not
// to be written to.
func videoSphereFaces(count int) []videoFace {
	v := &videoSphere
	v.Lock()
	defer v.Unlock()
	if v.count != count {
		v.count, v.faces = count, videoSphereMade(count)
	}
	return v.faces
}

func videoSphereMade(count int) []videoFace {
	points := videoSpherePoints(count)
	out, far := make([]videoFace, count), 0.
	for i, n := range points {
		near := slices.Clone(points)
		slices.SortFunc(near, func(a, b [3]float64) int { return cmp.Compare(vecDot(b, n), vecDot(a, n)) })
		across := vecCross(n, [3]float64{1, 0, 0})
		if math.Abs(n[0]) > 0.7 {
			across = vecCross(n, [3]float64{0, 1, 0})
		}
		across = vecScaled(across, 1/vecLength(across))
		up := vecCross(n, across)
		left := [][2]float64{{-9, -9}, {9, -9}, {9, 9}, {-9, 9}}
		for _, m := range near[1:min(videoSphereNear+1, count)] {
			d, a, b := vecDot(m, n), vecDot(m, across), vecDot(m, up)
			left = videoCutOff(left, func(c [2]float64) float64 { return d + a*c[0] + b*c[1] - 1 })
		}
		var corners [][3]float64
		for _, c := range left {
			p := [3]float64{}
			for k := range 3 {
				p[k] = n[k] + c[0]*across[k] + c[1]*up[k]
			}
			corners, far = append(corners, p), max(far, vecLength(p))
		}
		out[i] = videoSolidFace(n, corners)
	}
	for i := range out { // its farthest corner is as far as the other solids'
		f, k := &out[i], videoSolidReach/far
		f.mid, f.across, f.up = vecScaled(f.mid, k), vecScaled(f.across, k), vecScaled(f.up, k)
	}
	return out
}

// videoSpherePoints are count points on a ball, well apart, from the top down.
func videoSpherePoints(count int) [][3]float64 {
	at := make([][3]float64, count)
	for i := range at {
		y := 1 - (2*float64(i)+1)/float64(count)
		s, c := math.Sincos(2.399963229728653 * float64(i))
		r := math.Sqrt(1 - y*y)
		at[i] = [3]float64{r * s, y, r * c}
	}
	apart := math.Sqrt(4 * math.Pi / float64(count))
	push := make([][3]float64, count)
	for round := range videoSphereRounds {
		clear(push)
		for i := range at {
			for j := i + 1; j < count; j++ {
				d := [3]float64{at[i][0] - at[j][0], at[i][1] - at[j][1], at[i][2] - at[j][2]}
				q := vecDot(d, d) / (apart * apart)
				if q > 9 {
					continue
				}
				f := 1 / (q*q + 0.05)
				for k := range 3 {
					push[i][k] += f * d[k]
					push[j][k] -= f * d[k]
				}
			}
		}
		step := 0.06 * (1 - float64(round)/videoSphereRounds)
		for i := range at {
			for k := range 3 {
				at[i][k] += step * push[i][k]
			}
			at[i] = vecScaled(at[i], 1/vecLength(at[i]))
		}
	}
	return at
}

// fits is how far from the middle of its picture a ball can reach on the face, 1 being the
// picture's edge.
func (f *videoFace) fits() float64 {
	least := math.Inf(1)
	for i, a := range f.corners {
		b := f.corners[(i+1)%len(f.corners)]
		dx, dy := b[0]-a[0], b[1]-a[1]
		least = min(least, math.Abs(a[0]*dy-a[1]*dx)/math.Hypot(dx, dy))
	}
	return least / max(f.half[0], f.half[1])
}
