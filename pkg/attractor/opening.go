package attractor

import (
	"math"
	"slices"
	"strings"
)

// ModelOpening is how a model looks when it is chosen and nothing else is
// asked for: turned to a good side, in colors that suit it, and as large as
// its view holds, around its own middle. What it draws is the same as ever.
//
// A link made before there was an opening says nothing of it, and opens as it
// did (LinkOpens). So a look can be improved here without changing a link.
type ModelOpening struct {
	// Pose is the angles about X, Y and Z in degrees. Auto-rotate turns the
	// model about Y, after Z and before X: Z picks which side of it is the
	// axle and X tips the axle toward the viewer.
	Pose [3]float64
	// Still has it not turning, face-on unless there is a Pose: a drawing on a
	// plane, which is a line twice a turn.
	Still bool
	// Colors are the SRC and MAP rings', the model's own (Model.Colors) when
	// unset.
	Colors ModelColors
	// Links has a link that says nothing of an opening open so too: the model
	// was drawn another way when such links were made.
	Links bool
	// Flat is the knob, if any, that has the model a drawing on a plane while
	// it is at 0, which opens still and face-on.
	Flat string
}

// OpeningFlat reports whether model key is a drawing on a plane at its knobs'
// values.
func OpeningFlat(key string, value func(id string) float64) bool {
	id := ModelOf(key).Opens.Flat
	return id != "" && value(id) < 0.5
}

// opens is an opening at a pose in degrees, colored by source src through map
// m.
func opens(x, y, z float64, src, m int) ModelOpening {
	return ModelOpening{Pose: [3]float64{x, y, z}, Colors: modelColors(src, m)}
}

// opensHeld is opens for a figure so thin that only one side of it is worth
// looking at: it does not turn away.
func opensHeld(x, y, z float64, src, m int) ModelOpening {
	o := opens(x, y, z, src, m)
	o.Still = true
	return o
}

// opensAlong is the opening of a delay embedding, whose long axis is where all
// its coordinates are alike: that lies across the view, which is wider than it
// is high, all the way round. The colors are the model's.
var opensAlong = ModelOpening{Pose: [3]float64{20, 30, 315}}

// OpeningPose is the pose model key opens in, in radians, and whether it has
// one of its own, flat or not (OpeningFlat).
func OpeningPose(key string, flat bool) (pose [3]float64, posed bool) {
	if flat {
		return pose, false
	}
	pose = ModelOf(key).Opens.Pose
	posed = pose != [3]float64{}
	for i := range pose {
		pose[i] *= math.Pi / 180
	}
	return pose, posed
}

// LinkOpening is the link key that says a link was made from a model's opening
// view. A link that names a model and nothing more needs no key to say so.
const LinkOpening = "op"

// LinkOpens reports whether link shows its model in its opening view.
func LinkOpens(link string) bool {
	model, rest, more := strings.Cut(link, "&")
	if !more || rest == "" || ModelOf(strings.TrimPrefix(model, "#")).Opens.Links {
		return true
	}
	for part := range strings.SplitSeq(rest, "&") {
		if part == LinkOpening+"=1" {
			return true
		}
	}
	return false
}

// openingTail is how much of a run at each end of an axis is looked at for
// strays, and openingRoom how far past the rest they may lie, in widths of it.
const openingTail, openingRoom = 0.02, 0.3

// OpeningReach is the part of a flow's run that its opening view is fitted to:
// not its way in from where it starts, and not the odd far excursion, for which
// the rest would be drawn small all the time.
func OpeningReach(run [][3]float64) [][3]float64 {
	run = run[len(run)/2:]
	if len(run) < 100 {
		return run
	}
	var lo, hi [3]float64
	along := make([]float64, len(run))
	for a := range 3 {
		for i, p := range run {
			along[i] = p[a]
		}
		slices.Sort(along)
		cut := int(openingTail * float64(len(along)))
		l, h := along[cut], along[len(along)-1-cut]
		lo[a], hi[a] = l-openingRoom*(h-l), h+openingRoom*(h-l)
	}
	return slices.DeleteFunc(slices.Clone(run), func(p [3]float64) bool {
		return p[0] < lo[0] || p[0] > hi[0] || p[1] < lo[1] || p[1] > hi[1] || p[2] < lo[2] || p[2] > hi[2]
	})
}

// OpeningFrame is the box that an opening view is fitted to. It holds: it grows
// for a figure that leaves it and never closes in, so that the picture does not
// change its size as the figure moves. Other constants have a new one.
type OpeningFrame struct {
	Low, High [3]float64
	// Reached is the part of a flow's run it is fitted to, and what its trail
	// has left the box by since.
	Reached [][3]float64
	// low and high are how far the trail is followed: an excursion beyond
	// leaves the view for a moment.
	low, high [3]float64
	started   bool
}

// NewOpeningFrame is the frame of a flow that has run so, or with no run of
// a figure that is all there from the start.
func NewOpeningFrame(run [][3]float64) *OpeningFrame {
	f := &OpeningFrame{}
	if len(run) == 0 {
		return f
	}
	f.Reached = outermost(OpeningReach(run))
	f.box()
	for a := range 3 {
		room := (f.High[a] - f.Low[a]) / 2
		f.low[a], f.high[a] = f.Low[a]-room, f.High[a]+room
	}
	return f
}

// box is the box Reached fills.
func (f *OpeningFrame) box() {
	f.Low, f.High, f.started = f.Reached[0], f.Reached[0], true
	for _, p := range f.Reached {
		for a := range 3 {
			f.Low[a], f.High[a] = min(f.Low[a], p[a]), max(f.High[a], p[a])
		}
	}
}

// BifurcationBox is the box a whole bifurcation diagram fills, as two of its
// corners. Its opening view is fitted to that from the first column on.
var BifurcationBox = [][3]float64{{-20, -12, 0}, {20, 12, 0}}

// newOpeningBox is the frame of a figure in a box of a known size, whose low and
// high corners are the first two of box.
func newOpeningBox(box [][3]float64) *OpeningFrame { //nolint:unused // the page's
	return &OpeningFrame{Reached: box, Low: box[0], High: box[1], low: box[0], high: box[1], started: true}
}

// Takes reports whether a point of the trail is one the view is to hold.
func (f *OpeningFrame) Takes(p [3]float64) bool {
	if f.Reached == nil {
		return true
	}
	for a := range 3 {
		if p[a] < f.low[a] || p[a] > f.high[a] {
			return false
		}
	}
	return true
}

// openingLeave is how far out of the box a flow's trail has to go, in widths of
// it, for the box to follow: every orbit is a little unlike the last.
const openingLeave = 0.1

// Follow takes in pts, the figure now. One whose reach was worked out leaves the
// frame as it is, unless its constants are moving, as a route moves them: then
// the frame holds what they make of it.
func (f *OpeningFrame) Follow(pts [][3]float64, moving bool) {
	if f.Reached != nil {
		if moving {
			f.followOut(pts)
		}
		return
	}
	var lo, hi [3]float64
	filled := false
	take := func(p [3]float64) {
		if !filled {
			lo, hi, filled = p, p, true
		}
		for a := range 3 {
			lo[a], hi[a] = min(lo[a], p[a]), max(hi[a], p[a])
		}
	}
	for _, p := range pts {
		take(p)
	}
	if !filled {
		return
	}
	if !f.started {
		f.Low, f.High, f.started = lo, hi, true
	}
	for a := range 3 {
		f.Low[a], f.High[a] = min(f.Low[a], lo[a]), max(f.High[a], hi[a])
	}
}

// followOut is Follow whose box is there from the start.
func (f *OpeningFrame) followOut(pts [][3]float64) {
	low, high := f.Low, f.High
	for a := range 3 {
		room := openingLeave * (high[a] - low[a])
		low[a], high[a] = low[a]-room, high[a]+room
	}
	for _, p := range pts {
		if !f.Takes(p) || p[0] >= low[0] && p[0] <= high[0] && p[1] >= low[1] && p[1] <= high[1] && p[2] >= low[2] && p[2] <= high[2] {
			continue
		}
		f.Reached = append(f.Reached, p)
		for a := range 3 {
			f.Low[a], f.High[a] = min(f.Low[a], p[a]), max(f.High[a], p[a])
		}
	}
}

// Middle is the point the view turns about.
func (f *OpeningFrame) Middle() (mid [3]float64) {
	for a := range mid {
		mid[a] = (f.Low[a] + f.High[a]) / 2
	}
	return mid
}

// OpeningStill reports whether model key opens still, flat or not
// (OpeningFlat).
func OpeningStill(key string, flat bool) bool { return flat || ModelOf(key).Opens.Still }

// OpeningFits reports whether model key's opening view is fitted to its
// figure: one that says now how large it is, which a sound does not.
func OpeningFits(key string) bool {
	switch key {
	case "bifurcation", "lissajou", "graphicartist", "pong", "scopetext", "scopeclock", "bounceball", "poincare":
		return true
	}
	return GridFits(key)
}

// The sound models say what they need when they have heard nothing for a while.
const (
	quietPeak   = 0.001
	quietFrames = 90
)

// KeysUnheardHint is what a sound model says while the Keys sound and RACK,
// which it draws, is silent.
const KeysUnheardHint = "The Keys sound, but the Mixer does not send them to RACK"

// QuietNeeds is what model says in silence: what to do, in its opening view and
// if it has something to say, or, with the Keys sounding, the way from them to
// it.
func QuietNeeds(model string, opening, keysSound bool) string {
	m := ModelOf(model)
	switch {
	case keysSound && (m.NeedsRack || m.Needs != ""):
		return KeysUnheardHint
	case opening:
		return m.Needs
	}
	return ""
}

// QuietHint follows how long a sound model has had nothing to draw.
type QuietHint struct {
	model  string
	frames float64
}

// Text is needs, what the caller would write on the scene for model, once its
// sound has peaked under a hair for a while, or nothing. It peaked at peak in
// the last frames sixtieths of a second.
func (q *QuietHint) Text(model, needs string, peak, frames float64) string {
	if model != q.model || peak > quietPeak || needs == "" {
		*q = QuietHint{model: model}
		return ""
	}
	if q.frames += frames; q.frames < quietFrames {
		return ""
	}
	return needs
}

// KnobDefault is where the model knob id rests.
func KnobDefault(id string) float64 {
	for _, m := range modelsByKey {
		for _, k := range m.Knobs {
			if k.ID == id {
				return float64(k.Def)
			}
		}
	}
	return 0
}
