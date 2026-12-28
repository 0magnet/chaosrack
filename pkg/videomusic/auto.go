package videomusic

import "math/bits"

// AutoSeconds are how long AUTO shows a picture on average, by its button under
// HORIZONTAL. The owner's manual has the first the fastest; the patent's FIG. 16
// has them the other way round.
var AutoSeconds = [4]int{1, 2, 4, 8}

// autoFields is how many fields lie between two looks at the random register.
// FIG. 16 gives 1, 2, 4 and 8 seconds for 3, 4, 5 and 6 ones, whose odds are 1 in
// 8 to 1 in 64, and so 7.5 looks a second. That is our reckoning.
const autoFields = 8

// autoScan is the mode select logic in AUTO (patent, FIG. 15 and 16).
type autoScan struct {
	across, down int
	shape        Shape
	due          bool // the next look has the new picture
}

// look is a look at the random register: the last two bits of the left count,
// of the counter as it runs and of the right count. In silence they are all 0,
// and nothing changes.
func (a *autoScan) look(u *Unit) {
	register := uint(u.channels[0].count&3<<4 | u.counter&3<<2 | u.channels[1].count&3) //nolint:gosec // six bits
	if a.due {
		// Our guess: the picture is the next look's, or six ones would always
		// be the same one.
		a.due = false
		a.take(register)
		return
	}
	ones := uint(1)<<(3+min(max(u.AutoRate, 0), 3)) - 1
	a.due = bits.OnesCount(register&ones) == bits.OnesCount(ones)
}

// take has the register's picture (patent, FIG. 16).
func (a *autoScan) take(register uint) {
	switch register >> 4 & 3 {
	case 1:
		a.shape = ShapeSolid
	case 2:
		a.shape = ShapeRing
	case 3:
		a.shape = ShapeHole
	}
	a.down, a.across = int(register>>2&3), int(register&3) //nolint:gosec // two bits
}
