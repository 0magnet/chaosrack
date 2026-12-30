package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/meters"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/soundfeature"
)

// The Features module natively: the six features of the rack's sound, mono,
// followed as the page's Audio mod follows them (attractor's
// audiofeatures_js.go), lighting a ladder of segments each.

// ladderLabels are the ladders' names under their wells, in order, as the
// catalog holds them.
var ladderLabels = [...]string{"AMP", "BASS", "MID", "TREB", "CNTR", "BEAT"}

// The segments' colors (panel.css .lad-bar): green, amber, red, and the
// well they sit in, which the unlit ones show through at 12%.
var (
	ladderTints = [3]int{0x37d457, 0xf0b429, 0xff3b2f}
	ladderWell  = 0x05080b
)

// ladderUnlit is a segment of tint t, unlit: the tint at 12% over the well.
func ladderUnlit(t int) int {
	mix := func(sh uint) int {
		a, b := float64(ladderTints[t]>>sh&0xff), float64(ladderWell>>sh&0xff)
		return int(math.Round(a*0.12+b*0.88)) << sh
	}
	return mix(16) | mix(8) | mix(0)
}

// featureLadders is the Features module's ladders and what they follow.
type featureLadders struct {
	segs  [len(ladderLabels)][]int // each ladder's segment items, from the bottom
	lit   [len(ladderLabels)]int
	feat  [len(ladderLabels)]float32
	peak  map[string]float32
	prev  []float64 // the last spectrum, for the beat's flux
	clock followClock
}

// findLadders puts the ladders' segments over their wells, as items after
// the bank's, all unlit but those lit now. Called with r.mu held whenever a
// bank is put up, after the bank's items.
func (r *Rack) findLadders() {
	fl := &r.ladders
	fl.segs = [len(ladderLabels)][]int{}
	wells := r.ladderWells()
	if wells == nil {
		return
	}
	for n, w := range wells {
		well := r.pic.Items[w]
		in := 2 * well.W / 14 // the window's border and inset, 2 of its 14 CSS pixels
		top, bottom := well.Y+in, well.Y+well.H-in
		pitch := (bottom - top) / attractor.LadderSegments
		for k := range attractor.LadderSegments {
			lo := bottom - float64(k)*pitch
			hi := bottom - float64(k+1)*pitch + in
			fill := ladderUnlit(attractor.LadderTint(k))
			if k < fl.lit[n] {
				fill = ladderTints[attractor.LadderTint(k)]
			}
			fl.segs[n] = append(fl.segs[n], len(r.pic.Items))
			r.pic.Items = append(r.pic.Items, &rackpic.Item{X: well.X + in, Y: hi, W: well.W - 2*in, H: lo - hi, Fill: &fill})
		}
	}
}

// ladderWells are the Features ladders' wells, by ladder: the box before
// each name, the names in a row. Nil when the picture has none.
func (r *Rack) ladderWells() []int {
	items := r.pic.Items
	for i := range items {
		if items[i] == nil || items[i].Text != ladderLabels[0] {
			continue
		}
		var wells []int
		at := i
		for _, name := range ladderLabels {
			for at < len(items) && (items[at] == nil || items[at].Text == "") {
				at++
			}
			if at >= len(items) || items[at].Text != name || items[at].Vertical == 0 {
				break
			}
			w := at - 1
			for w > 0 && items[w] == nil {
				w--
			}
			if it := items[w]; it == nil || it.Fill == nil || it.H < 4*it.W {
				break
			}
			wells = append(wells, w)
			at++
		}
		if len(wells) == len(ladderLabels) {
			return wells
		}
	}
	return nil
}

// runLadders follows the sound's features and lights each ladder to its
// reading. Called with r.mu held, as the panel looks.
func (r *Rack) runLadders() {
	fl := &r.ladders
	if fl.segs[0] == nil {
		return
	}
	l, rt := r.sound.window(colorFFT)
	k := fl.clock.frames(r.sound.now())
	if len(l) < colorFFT {
		return
	}
	if fl.peak == nil {
		fl.peak = map[string]float32{}
	}
	ml, mr := meters.ComputeFFTMagsPair(l, rt)
	bl, ml2, tl, cl := attractor.BandEnergies(ml, sampleRate)
	br, mr2, tr, cr := attractor.BandEnergies(mr, sampleRate)
	norm := func(n int, key string, raw float32) {
		p := fl.peak[key]
		fl.feat[n] = attractor.FeatureSmooth(fl.feat[n], attractor.FeatureNorm(&p, raw, k), k)
		fl.peak[key] = p
	}
	norm(0, "amp", (rms(l)+rms(rt))/2)
	norm(1, "bass", float32((bl+br)/2))
	norm(2, "mid", float32((ml2+mr2)/2))
	norm(3, "treble", float32((tl+tr)/2))
	fl.feat[4] = attractor.FeatureSmooth(fl.feat[4], min(max(float32((cl+cr)/2), 0), 1), k)
	// The beat: a jump in the spectrum's flux sets it, and it decays.
	n := min(len(ml), len(mr))
	if len(fl.prev) != n {
		fl.prev = make([]float64, n)
	}
	var flux float64
	for i := range n {
		mix := (ml[i] + mr[i]) / 2
		if d := mix - fl.prev[i]; d > 0 {
			flux += d
		}
		fl.prev[i] = mix
	}
	p := fl.peak["_flux"]
	jump := attractor.FeatureNorm(&p, float32(flux), k)
	fl.peak["_flux"] = p
	if jump > 0.55 && fl.feat[5] < 0.35 {
		fl.feat[5] = 1
	} else {
		fl.feat[5] *= soundfeature.DecayFrames(0.86, k)
	}
	for i := range ladderLabels {
		r.lightLadder(i, attractor.LadderLit(fl.feat[i]))
	}
}

// lightLadder lights n segments of ladder i, changing only those that
// change. Called with r.mu held.
func (r *Rack) lightLadder(i, n int) {
	fl := &r.ladders
	from := fl.lit[i]
	if n == from {
		return
	}
	fl.lit[i] = n
	for k := min(from, n); k < max(from, n); k++ {
		fill := ladderUnlit(attractor.LadderTint(k))
		if k < n {
			fill = ladderTints[attractor.LadderTint(k)]
		}
		item := fl.segs[i][k]
		r.pic.Gen++
		it := *r.pic.Items[item]
		it.Fill = &fill
		r.pic.Items[item] = &it
		r.changed[item] = r.pic.Gen
	}
}
