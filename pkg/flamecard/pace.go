// Package flamecard plays the game of package flame on the graphics card of a page,
// with very many points at once. It is apart from flame because only a page may link it.
package flamecard

// pace is how many rounds of the game the graphics card is given in a frame: as many
// as it keeps up with.
type pace struct {
	now    float64 // the frame that is being drawn, in milliseconds
	begun  bool
	works  int     // pictures worked at in this frame
	worked int     // and in the last, 1 at least
	rounds float64 // what the pictures of a frame have between them
}

// The most and the fewest rounds a frame, and the frame lengths, in milliseconds,
// that more and fewer are tried at: a display's 60 a second is 16.7.
const (
	paceMost  = 16
	paceFirst = 3
	paceGood  = 17.6
	paceLate  = 21
)

// frame begins the frame at now, and reports whether it is another.
func (p *pace) frame(now float64) bool {
	if p.begun && now == p.now {
		return false
	}
	if !p.begun {
		p.rounds, p.begun, p.works = paceFirst, true, 0
	}
	if long := now - p.now; p.works > 0 { // how long a frame without work took says nothing
		switch {
		case long > paceLate:
			p.rounds = max(p.rounds*0.8, 1)
		case long < paceGood:
			p.rounds = min(p.rounds*1.03, paceMost)
		}
	}
	p.now, p.worked, p.works = now, max(p.works, 1), 0
	return true
}

// share is how many rounds the next picture has in this frame.
func (p *pace) share() int {
	p.works++
	return min(max(int(p.rounds/float64(max(p.worked, 1))+0.5), 1), paceMost)
}
