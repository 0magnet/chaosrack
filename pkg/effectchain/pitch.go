package effectchain

import "math"

const (
	pitchJoinSeconds = 0.010 // how long one piece takes to go over into the next
	pitchRunSeconds  = 0.045 // how far a voice falls behind or catches up in one
	pitchLowest      = 60.0  // hertz: a piece joins the last within a period of this
	pitchLikeSeconds = 0.006 // how much of the two is compared
	pitchLikeStep    = 4     // of whose samples every such one is
	pitchFastest     = 4.0   // two octaves up, the harmony of PITCH and HARMONY at their most
)

// pitch plays the sound higher or lower as it goes, with a second voice at an
// interval from the first or from the sound. A voice reads the past faster or slower
// than it comes, and jumps to where the past is most like what it was reading.
type pitch struct {
	l, r, both    *line
	voices        [2]pitchVoice
	join          int
	held          float64 // samples a voice at the sound's own speed would go in one piece
	reach, likely int
}

type pitchVoice struct {
	late, before float64 // samples behind, now and in the piece it is leaving
	joining      int     // samples left of the join
}

func newPitch(rate float64) *pitch {
	p := &pitch{join: int(pitchJoinSeconds * rate), reach: int(rate / pitchLowest), likely: int(pitchLikeSeconds * rate)}
	p.held = pitchRunSeconds * rate
	size := int(p.far(pitchFastest)) + int(p.near(pitchFastest)) + p.reach + p.likely + 8
	p.l = newLine(size)
	p.r = newLine(size)
	p.both = newLine(size)
	return p
}

// steep is how much further a voice at ratio goes in a piece than one near the
// sound's own speed, and near how far behind it stays, to end its joins in the past.
func steep(ratio float64) float64 { return max(1, math.Abs(1-ratio)) }

func (p *pitch) near(ratio float64) float64 { return steep(ratio)*float64(p.join) + 4 }

func (p *pitch) far(ratio float64) float64 { return p.near(ratio) + steep(ratio)*p.held }

func (p *pitch) start(_ *block) {
	p.l.clear()
	p.r.clear()
	p.both.clear()
	for i := range p.voices {
		p.voices[i].late = p.near(1)
		p.voices[i].joining = 0
	}
}

func (p *pitch) run(b *block) {
	tune := semitones(b.now[PitchTune])
	harmony := semitones(b.now[PitchTune]*(1-b.now[PitchHarmonySource]) + b.now[PitchHarmony])
	for i := range b.n {
		p.l.put(b.l[i])
		p.r.put(b.r[i])
		p.both.put(b.l[i] + b.r[i])
		// At 0 the harmony would be the sound again.
		second := min(1, math.Abs(b.at(PitchHarmony, i)))
		gain := 1 / math.Sqrt(1+second*second)
		p.move(&p.voices[0], tune)
		p.move(&p.voices[1], harmony)
		b.l[i] = gain * (p.voices[0].read(p.l, p.join) + second*p.voices[1].read(p.l, p.join))
		b.r[i] = gain * (p.voices[0].read(p.r, p.join) + second*p.voices[1].read(p.r, p.join))
	}
}

// move takes the voice a sample on at ratio, into another piece when this one
// is at its end.
func (p *pitch) move(v *pitchVoice, ratio float64) {
	v.late = max(1, v.late+1-ratio)
	v.before = max(1, v.before+1-ratio)
	if v.joining > 0 {
		v.joining--
		return
	}
	if v.late < p.near(ratio) {
		v.jump(p, p.far(ratio)-float64(p.reach))
	} else if v.late > p.far(ratio) {
		v.jump(p, p.near(ratio))
	}
}

// jump leaves for the place most like this one within reach of from.
func (v *pitchVoice) jump(p *pitch, from float64) {
	v.before = v.late
	v.joining = p.join
	here := int(v.late)
	first := int(from)
	best := first
	least := p.unlike(here, best, 1e30)
	for at := first + 2; at < first+p.reach; at += 2 {
		if d := p.unlike(here, at, least); d < least {
			least = d
			best = at
		}
	}
	if d := p.unlike(here, best+1, least); d < least {
		best++
	}
	v.late = float64(best) + v.late - float64(here)
}

// unlike is how far apart the past is behind a and behind b, or any number over
// most once it is more than that.
func (p *pitch) unlike(a, b int, most float64) float64 {
	d := 0.0
	for i := 0; i < p.likely && d < most; i += pitchLikeStep {
		d += math.Abs(p.both.back(a+i) - p.both.back(b+i))
	}
	return d
}

func (v *pitchVoice) read(past *line, join int) float64 {
	y := past.read(v.late)
	if v.joining > 0 {
		w := smooth(float64(v.joining) / float64(join))
		y += w * (past.read(v.before) - y)
	}
	return y
}
