package hullcost

import (
	"sort"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

// The bands as one beam draws them, on an XY scope: once round each band, and
// a rest on each bead. A net in space is its edges, gone along with no jump
// where one starts at the end of another.

// Total is what the bands cost together.
func (b *Bands) Total() float64 {
	_, total := b.BandsNow()
	return total
}

// Beam puts the bands now in path.
func (b *Bands) Beam(path *beampath.Path) {
	if b.depth < 0 {
		b.Advance(0)
	}
	path.Reset()
	if b.playing {
		b.circleBeam(path)
	}
	bands, _ := b.BandsNow()
	const beadR = Extent * 0.034
	var costs []beampath.Label
	order := make([]int, len(bands))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return bands[order[i]].Cost > bands[order[j]].Cost })
	for rank, i := range order {
		band := &bands[i]
		if band.size < 0.05 || len(band.Places) == 0 {
			continue
		}
		places := make([]Point, len(band.Places))
		var middle Point
		for k, p := range band.Places {
			places[k] = b.shown(p, b.playing)
			middle = add(middle, scale(places[k], 1/float64(len(places))))
		}
		h := HullOf(places)
		if len(h.Ring) == 3 && b.depth > 0.5 {
			h.Edges = []Edge{{From: h.Ring[0], To: h.Ring[1], Angle: 1}, {From: h.Ring[1], To: h.Ring[2], Angle: 1}, {From: h.Ring[2], To: h.Ring[0], Angle: 1}}
			h.Faces = [][3]int{{h.Ring[0], h.Ring[1], h.Ring[2]}}
		}
		if len(h.Faces) > 0 {
			netBeam(path, places, h.Edges, band.hue, band.size)
		} else {
			round := beadR * (2.1 + 0.62*float64(len(bands)-1-rank)*min(1, 5/float64(len(bands))))
			way := outline(places, h, round)
			path.Begin(way[0], band.hue, band.size)
			for _, p := range way[1:] {
				path.To(p, band.hue, band.size)
			}
			path.To(way[0], band.hue, band.size)
		}
		if b.Names && len(places) > 1 {
			costs = append(costs, beampath.Label{Text: strconv.FormatFloat(band.Cost, 'f', 2, 64), At: middle, High: Extent * 0.09, Hue: band.hue, Light: 1.5, Must: true})
		}
	}
	var labels []beampath.Label
	for i, d := range b.beads {
		if d.size < 0.05 {
			continue
		}
		r, light := Extent*0.018, 2.4
		if i == b.held {
			r, light = r*1.5, 2.7
		}
		at := b.shown(d.at, d.note >= 0)
		path.Rest(at, r*d.size, 0.5, light*d.size)
		if b.Names {
			// Every dot is one for a cost to keep clear of.
			label := beampath.Label{At: at, Room: Extent * 0.05, High: Extent * 0.1, Hue: 0.5, Light: 2.2, Must: true, Outward: true}
			if d.note >= 0 {
				label.Text = harmony.NoteName(d.note)
			}
			labels = append(labels, label)
		}
	}
	b.names.Write(path, b.View, append(labels, costs...), Extent)
}

// netBeam goes along each edge once, on from where it is when it can.
func netBeam(path *beampath.Path, places []Point, edges []Edge, hue, light float64) {
	left := make([]Edge, 0, len(edges))
	for _, e := range edges {
		if e.Angle > 1e-6 {
			left = append(left, e)
		}
	}
	at := -1
	for len(left) > 0 {
		pick := 0
		for i, e := range left {
			if e.From == at || e.To == at {
				pick = i
				break
			}
		}
		e := left[pick]
		left = append(left[:pick], left[pick+1:]...)
		if e.To == at {
			e.From, e.To = e.To, e.From
		}
		if e.From != at {
			path.Begin(places[e.From], hue, light)
		}
		path.To(places[e.To], hue, light)
		at = e.To
	}
}

// circleBeam is every note's place, faint, under a chord.
func (b *Bands) circleBeam(path *beampath.Path) {
	size := 0.0
	for _, d := range b.beads[BeadsMax:] {
		size = max(size, d.size)
	}
	for k := range harmony.Classes + 1 {
		fifths := k
		if b.Solid {
			if fifths = k - 5; k == harmony.Classes {
				break
			}
		}
		at := b.shown(noteAt((fifths*7+7*harmony.Classes)%harmony.Classes, b.Solid), true)
		if k == 0 {
			path.Begin(at, 0.5, 0.6*size)
		} else {
			path.To(at, 0.5, 0.6*size)
		}
		path.Rest(at, Extent*0.006, 0.5, 0.9*size)
	}
}
