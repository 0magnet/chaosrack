package attractor

// ModelOutSplice joins what Model Out plays before and after a change of what it
// plays. The last sample is let fall and the new signal comes up from nothing,
// so there is no step, and the new one's first swings, before its scale has
// taken them in, are not heard at full level.
type ModelOutSplice struct {
	of      string
	started bool
	last    [3]float32 // the last sample given out
	from    [3]float32 // and the one the join falls from
	left    int        // samples of the join still to go
}

// modelOutSpliceSeconds is how long a join takes, and modelOutFallSeconds how
// soon the old signal's last sample is gone.
const (
	modelOutSpliceSeconds = 0.08
	modelOutFallSeconds   = 0.01
)

// Join is called with every n samples of out, made for of: a model, or a cell
// of the Grid with one.
func (s *ModelOutSplice) Join(of string, out *[3][]float32, n int, rate float64) {
	if n <= 0 {
		return
	}
	whole := max(int(modelOutSpliceSeconds*rate), 1)
	if of != s.of {
		if s.started {
			s.left, s.from = whole, s.last
		}
		s.of = of
	}
	s.started = true
	fall := float32(max(modelOutFallSeconds*rate, 1))
	for i := 0; i < n && s.left > 0; i++ {
		gone := float32(whole - s.left)
		up := gone / float32(whole)
		up = up * up * (3 - 2*up)
		down := max(1-gone/fall, 0)
		for c := range out {
			out[c][i] = out[c][i]*up + s.from[c]*down*down
		}
		s.left--
	}
	for c := range out {
		s.last[c] = out[c][n-1]
	}
}
