package fieldcode

// Wide is how many runs Lanes has at the most.
const Wide = 64

// Lane is a number of each run.
type Lane [Wide]float64

// Lanes are runs of one Code side by side, each from its own state at its own
// parameters.
type Lanes struct {
	Count int
	State [Dimensions]Lane
	// Apart is a small difference of the state, as it grows.
	Apart  [Dimensions]Lane
	Params []Lane

	code  *Code
	lines []*Lane // each line's results, or the numbers it stands for
	moves []int   // the coordinates that the code has an equation for
	stage [4]slope
	from  [2][Dimensions]Lane
}

// slope is the rate of the state and of the difference.
type slope struct{ state, apart [Dimensions]Lane }

// NewLanes are count runs of code, at 0 all.
func NewLanes(code *Code, count int) *Lanes {
	l := &Lanes{Count: min(count, Wide), Params: make([]Lane, len(code.Params)), code: code, lines: make([]*Lane, len(code.Lines))}
	for i, line := range code.Lines {
		switch line.Op {
		case OpParam:
			l.lines[i] = &l.Params[line.Place]
			continue
		case OpState, OpDifference:
			continue // Lanes.field's
		}
		l.lines[i] = new(Lane)
		if line.Op == OpNumber {
			for k := range l.lines[i] {
				l.lines[i][k] = line.Number
			}
		}
	}
	for i := range Dimensions {
		if code.Moves(i) {
			l.moves = append(l.moves, i)
		}
	}
	return l
}

// Map has every run go so many steps of a map. A coordinate without an equation stays.
func (l *Lanes) Map(steps int) {
	for range steps {
		l.field(&l.State, &l.Apart, &l.stage[0])
		for _, i := range l.moves {
			l.State[i], l.Apart[i] = l.stage[0].state[i], l.stage[0].apart[i]
		}
	}
}

// Flow has every run go so many steps of a flow, each of time h, by the classical
// Runge-Kutta method of order 4, as the rack's own flows go.
func (l *Lanes) Flow(steps int, h float64) {
	n := l.Count
	k := &l.stage
	l.from = [2][Dimensions]Lane{l.State, l.Apart}
	for range steps {
		l.field(&l.State, &l.Apart, &k[0])
		for stage, part := range [3]float64{h / 2, h / 2, h} {
			for _, i := range l.moves {
				lean(&l.from[0][i], &l.State[i], &k[stage].state[i], part, n)
				lean(&l.from[1][i], &l.Apart[i], &k[stage].apart[i], part, n)
			}
			l.field(&l.from[0], &l.from[1], &k[stage+1])
		}
		for _, i := range l.moves {
			sum(&l.State[i], &k[0].state[i], &k[1].state[i], &k[2].state[i], &k[3].state[i], h/6, n)
			sum(&l.Apart[i], &k[0].apart[i], &k[1].apart[i], &k[2].apart[i], &k[3].apart[i], h/6, n)
		}
	}
}

func lean(to, from, by *Lane, part float64, n int) {
	for i := range to[:n] {
		to[i] = from[i] + part*by[i]
	}
}

func sum(to, a, b, c, d *Lane, part float64, n int) {
	for i := range to[:n] {
		to[i] += part * (a[i] + 2*(b[i]+c[i]) + d[i])
	}
}

// field is the code at state and apart.
func (l *Lanes) field(state, apart *[Dimensions]Lane, to *slope) {
	n := l.Count
	for at := range l.code.Lines {
		line, out := &l.code.Lines[at], l.lines[at]
		x, y := l.lines[line.From[0]], l.lines[line.From[1]]
		switch line.Op {
		case OpNumber, OpParam:
		case OpState:
			l.lines[at] = &state[line.Place]
		case OpDifference:
			l.lines[at] = &apart[line.Place]
		case OpAdd:
			for i := range out[:n] {
				out[i] = x[i] + y[i]
			}
		case OpSubtract:
			for i := range out[:n] {
				out[i] = x[i] - y[i]
			}
		case OpMultiply:
			for i := range out[:n] {
				out[i] = x[i] * y[i]
			}
		case OpDivide:
			for i := range out[:n] {
				out[i] = x[i] / y[i]
			}
		case OpNegate:
			for i := range out[:n] {
				out[i] = -x[i]
			}
		default:
			a, b := l.lines[line.From[2]], l.lines[line.From[3]]
			if line.Op != OpGreater {
				a, b = x, x
			}
			for i := range out[:n] {
				out[i] = apply(line.Op, x[i], y[i], a[i], b[i])
			}
		}
	}
	for _, i := range l.moves {
		copy(to.state[i][:n], l.lines[l.code.Next[i]][:n])
		copy(to.apart[i][:n], l.lines[l.code.Parts[i]][:n])
	}
}
