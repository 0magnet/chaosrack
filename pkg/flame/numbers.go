package flame

// Numbers are a flame as a graphics card is given it, four at a time, for the game
// in pkg/flamecard.
type Numbers struct {
	// Affine is a, b, d and e of each map (section 2), and Shift its c, f and color
	// and the number it is picked below.
	Affine, Shift [NumbersMaps * 4]float32
	Blend         [NumbersMaps * variationCount]float32
	// Turns are how many ways the two forms are symmetric, how many times that is
	// repeated, and how often the second's is picked (section 7).
	Turns [4]float64
	// X and Y are the middle of the picture, and Scale how much larger it is.
	X, Y, Scale float64
}

// NumbersMaps is how many maps there is room for.
const NumbersMaps = 8

// NumbersOf are the numbers of s. The last map is there again in every room left.
func NumbersOf(s Shape) Numbers {
	g := gameOf(s)
	n := Numbers{Turns: [4]float64{float64(g.rounds[0]), float64(g.rounds[1]), float64(g.times), g.part}, X: g.x, Y: g.y, Scale: g.scale}
	for i := range NumbersMaps {
		m := &g.steps[min(i, len(g.steps)-1)]
		copy(n.Affine[4*i:], []float32{float32(m.a), float32(m.b), float32(m.d), float32(m.e)})
		copy(n.Shift[4*i:], []float32{float32(m.c), float32(m.f), float32(m.color), float32(m.below)})
		for _, t := range m.terms {
			n.Blend[i*int(variationCount)+int(t.v)] = float32(t.much)
		}
	}
	return n
}
