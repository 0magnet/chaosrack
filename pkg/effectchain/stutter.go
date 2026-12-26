package effectchain

const (
	stutterSeconds     = 0.5   // the longest piece
	stutterJoinSeconds = 0.004 // how long one piece takes to go over into the next
)

// stutter lets a piece of the sound through, plays it again and again, and
// takes the next.
type stutter struct {
	l, r       []float32
	join       int
	size, laps int // of the piece being played
	at, lap    int
	tailed     bool // the lap before runs on into this one
	tail       int  // where in l and r it does
}

func newStutter(rate float64) *stutter {
	join := int(stutterJoinSeconds * rate)
	most := int(stutterSeconds*rate) + join + 1
	return &stutter{join: join, l: make([]float32, most), r: make([]float32, most)}
}

func (s *stutter) start(b *block) {
	s.tailed = false
	s.take(b)
}

// take has the next piece begin with the sample to come.
func (s *stutter) take(b *block) {
	s.at = 0
	s.lap = 0
	s.size = min(max(int(b.now[StutterTime]*b.rate), 2*s.join), len(s.l)-s.join-1)
	s.laps = int(b.now[StutterTimes] + 0.5)
}

func (s *stutter) run(b *block) {
	for i := range b.n {
		l := b.l[i]
		r := b.r[i]
		// The tail is read before the next piece is written over it.
		tailL := float64(s.l[s.tail+min(s.at, s.join)])
		tailR := float64(s.r[s.tail+min(s.at, s.join)])
		if s.lap == 0 {
			s.l[s.at] = float32(l)
			s.r[s.at] = float32(r)
		} else {
			if s.lap == 1 && s.at <= s.join {
				// The piece runs on a little, for its end to go over into its start.
				tailL = l
				tailR = r
				s.l[s.size+s.at] = float32(l)
				s.r[s.size+s.at] = float32(r)
			}
			l = float64(s.l[s.at])
			r = float64(s.r[s.at])
		}
		if s.tailed && s.at < s.join {
			w := smooth(float64(s.at) / float64(s.join))
			l = tailL + w*(l-tailL)
			r = tailR + w*(r-tailR)
		}
		b.l[i] = l
		b.r[i] = r
		s.at++
		if s.at == s.size {
			s.lapEnd(b)
		}
	}
}

func (s *stutter) lapEnd(b *block) {
	s.tail = s.size
	s.at = 0
	s.lap++
	// A piece heard once is the sound as it is, which goes over into nothing.
	s.tailed = s.laps > 1
	if s.lap >= s.laps {
		s.take(b)
	}
}
