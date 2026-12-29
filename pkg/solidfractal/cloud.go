package solidfractal

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// cloud is places that were found on a solid from the sides it was seen from, which
// a picture from another side is put together of. The oldest make room for new ones.
type cloud struct {
	places []cloudPlace
	next   int
	most   int
}

type cloudPlace struct {
	at        [3]float32
	tone, lit uint8
}

// cloudPart is how many places a cloud has at most for a pixel of a turned picture.
const cloudPart = 1.6

func (c *cloud) add(at [3]float32, t Texel) {
	if t[2]|t[3] == 0 || !(at[0] > -2) { // nothing there, or only guessed
		return
	}
	n := cloudPlace{at, t[0], t[1]}
	if len(c.places) < c.most {
		c.places = append(c.places, n)
		return
	}
	c.places[c.next] = n
	c.next = (c.next + 1) % c.most
}

// notFound is the spot of a pixel that was only guessed.
var notFound = [3]float32{float32(math.NaN())}

// turnedSide is how many pixels across a picture has while it is turned, for one
// with most in the end.
func turnedSide(most int) int { return most * 5 / 8 }

// cloudMake has p have a cloud, of all it shows if it has none.
func (p *Picture) cloudMake() *cloud {
	if p.cloud != nil {
		return p.cloud
	}
	side := turnedSide(p.Most)
	c := &cloud{most: int(cloudPart * float64(side*side))}
	for i, t := range p.Texels {
		if p.Side > side && (i/p.Side+i%p.Side)%2 != 0 {
			continue // half of them are more than there are pixels
		}
		c.add(p.spots[i], t)
	}
	return c
}

// landing is where a place comes in a picture: a pixel, or -1.
type landing struct {
	to int32
	at Texel
}

// Turned is p from another side, made of the places that were found: each is put
// where it is seen from there. What was hidden is guessed from beside it and found
// first. It is nil where p was not made here.
func (p *Picture) Turned(view View) *Picture {
	if p.spots == nil || !p.begun {
		return nil
	}
	side := min(p.Side, turnedSide(p.Most))
	q := &Picture{Of: Sighting{p.Of.Shape, view}, Side: side, Most: p.Most, Texels: make([]Texel, side*side), law: p.law, cloud: p.cloudMake(),
		begun: true, moved: true, again: p.again, spots: make([][3]float32, side*side), fresh: [2]int{0, side}}
	half := float64(side) / 2
	places := q.cloud.places
	landings := make([]landing, len(places))
	const some = 512
	spread((len(places)+some-1)/some, func(part int) {
		for i := part * some; i < min((part+1)*some, len(places)); i++ {
			s := &places[i]
			landings[i].to = -1
			x, y, high := view.Seen(beampath.Point{float64(s.at[0]), float64(s.at[1]), float64(s.at[2])})
			col, line := int(math.Floor((x+1)*half)), int(math.Floor((1-y)*half))
			if col < 0 || line < 0 || col >= side || line >= side {
				continue
			}
			now := texelOf(0, 0, high)
			now[0], now[1] = s.tone, s.lit
			landings[i] = landing{int32(line*side + col), now} //nolint:gosec // a side squared
		}
	})
	for i, l := range landings {
		if l.to < 0 {
			continue
		}
		if was := q.Texels[l.to]; was[2]|was[3] == 0 || under(l.at) < under(was) {
			q.Texels[l.to], q.spots[l.to] = l.at, places[i].at
		}
	}
	q.guess(p)
	q.round(side, false)
	return q
}
