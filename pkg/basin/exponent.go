package basin

import "math"

// The systems of the Lyapunov Map: the logistic map x -> r x (1 - x) whose r is by
// turns the place's two coordinates, as a word of As and Bs says. A place is
// drawn by its Lyapunov exponent. A State is the x before, x, A and B.

// forced is the word. A tick is all of it.
type forced string

func (f forced) Tick(v *State) { f.Trace(v, func(State) {}) }

func (f forced) Trace(v *State, visit func(State)) {
	for i := range len(f) {
		x := v[1]
		v[0], v[1] = x, v[2+f[i]-'A']*x*(1-x)
		visit(*v)
	}
}

const (
	// exponentRest is about how many steps go by before the exponent is counted,
	// and exponentCount over how many it is.
	exponentRest  = 400
	exponentCount = 1600
	// exponentLow and exponentHigh are the least and the most it is told as, and
	// exponentLeast the least slope of a word: one through 1/2 has none.
	exponentLow   = -3.0
	exponentHigh  = 2.0
	exponentLeast = 1e-30
	// exponentTicks is a System's Ticks, for the most.
	exponentTicks = 1000
	// exponentPeriod is the longest round told from none, in words.
	exponentPeriod = 16
	// exponentShown is how many steps are drawn and heard where there is none.
	exponentShown = 192
)

// The ends of a place of the Lyapunov Map, beside EndGone.
const (
	endOrder = 253
	endChaos = 252
)

// words are how many whole ones about so many steps are.
func (f forced) words(steps int) int { return (steps + len(f) - 1) / len(f) }

// exponent is v's, the mean of log |r (1 - 2x)| over the steps, and leaves v where
// it has been counted. It is not known for an r out of 0 to 4, where x may go.
func (f forced) exponent(v *State) (out float64, known bool) {
	x := v[1]
	rest, count := f.words(exponentRest), f.words(exponentCount)
	sum := 0.0
	for word := range rest + count {
		slope := 1.0
		for i := range len(f) {
			r := v[2+f[i]-'A']
			slope *= r * (1 - 2*x)
			x = r * x * (1 - x)
		}
		if !(math.Abs(x) < 4) {
			return 0, false
		}
		if word >= rest {
			sum += math.Log(max(math.Abs(slope), exponentLeast))
		}
	}
	v[1] = x
	return min(max(sum/float64(count*len(f)), exponentLow), exponentHigh), true
}

// settle is Ends.Settle for a place of the Lyapunov Map: its exponent as ticks.
func (f forced) settle(v *State) (end uint8, ticks float64) {
	l, known := f.exponent(v)
	switch {
	case !known:
		return EndGone, exponentTicks
	case l < 0:
		end = endOrder
	default:
		end = endChaos
	}
	return end, (l - exponentLow) / (exponentHigh - exponentLow) * exponentTicks
}

// ExponentOf is the exponent that ticks of a Lyapunov Map tell.
func ExponentOf(ticks float64) float64 {
	return exponentLow + ticks/exponentTicks*(exponentHigh-exponentLow)
}

// way is the round that v, which has settled, goes, or some of its steps where it
// has none, and whether it is one.
func (f forced) way(v State, visit func(State)) (closed bool) {
	visit(v)
	at, words := v, f.words(exponentShown)
	for word := 1; word <= exponentPeriod && !closed; word++ {
		f.Tick(&at)
		if closed = math.Abs(at[1]-v[1]) < 1e-5; closed {
			words = word
		}
	}
	for range words {
		f.Trace(&v, visit)
	}
	return closed
}

// exponents is a system of the Lyapunov Map: its word, and the map's middle and
// half its side.
func exponents(word string, midA, midB, half float64) System {
	return System{
		Name: word, Exponent: true, Slice: Constant{Name: "x0", Low: 0.01, Mid: 0.5, High: 0.99},
		MidX: midA, MidY: midB, Half: half, Size: State{1, 1}, TickTime: 1, Ticks: exponentTicks, Pace: 2640, Far: 1e3, Steps: true,
		Law:   func(_, _, _ float64) Law { return forced(word) },
		Start: func(x, y, from float64) State { return State{0, from, x, y} },
		Seen:  func(v State) (x, y float64) { return 2*v[0] - 1, 2*v[1] - 1 },
	}
}

// exponentSystems are in the order of the Lyapunov Map's WORD knob.
func exponentSystems() []System {
	return []System{
		exponents("AB", 3, 3, 1),
		exponents("AAB", 3, 3, 1),
		exponents("ABB", 3, 3, 1),
		exponents("AABB", 3, 3, 1),
		exponents("AAAB", 3, 3, 1),
		exponents("AABAB", 3, 3, 1),
		exponents("ABBBB", 3, 3, 1),
		exponents("AAABBB", 3, 3, 1),
		exponents("AABABB", 3, 3, 1),
		exponents("AAAABBBB", 3, 3, 1),
		exponents("ABAABBAB", 3, 3, 1),
		exponents("BBBBBBAAAAAA", 3.55, 2.95, 0.45),
	}
}

// ExponentFirst is the number of the Lyapunov Map's first in Systems.
var ExponentFirst = systemFirst(func(s *System) bool { return s.Exponent })
