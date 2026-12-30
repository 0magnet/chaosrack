package fieldcode

// Single is one run of a Code without its difference: as Lanes has it, a number at a
// time, which for one run is many times as quick.
type Single struct {
	State  [Dimensions]float64
	Params []float64

	code    *Code
	results []float64 // each line's
	given   []int     // the lines that are parameters
	states  []int     // and the state
	sums    []int     // and all that have to be worked out
	moves   []int     // the coordinates that the code has an equation for
}

// NewSingle is a run of code, at 0 all.
func NewSingle(code *Code) *Single {
	s := &Single{Params: make([]float64, len(code.Params)), code: code, results: make([]float64, len(code.Lines))}
	for i, line := range code.Lines {
		switch line.Op {
		case OpNumber:
			s.results[i] = line.Number
		case OpParam:
			s.given = append(s.given, i)
		case OpState:
			s.states = append(s.states, i)
		case OpDifference:
		default:
			s.sums = append(s.sums, i)
		}
	}
	for i := range Dimensions {
		if code.Moves(i) {
			s.moves = append(s.moves, i)
		}
	}
	return s
}

// Map goes one step of a map. A coordinate without an equation stays.
func (s *Single) Map() {
	next := s.field(s.State)
	for _, i := range s.moves {
		s.State[i] = next[i]
	}
}

// Flow goes one step of a flow, of time h, as Lanes.Flow does.
func (s *Single) Flow(h float64) {
	from := s.State
	a := s.field(from)
	b := s.field(s.leant(&from, &a, h/2))
	c := s.field(s.leant(&from, &b, h/2))
	d := s.field(s.leant(&from, &c, h))
	for _, i := range s.moves {
		s.State[i] += h / 6 * (a[i] + 2*(b[i]+c[i]) + d[i])
	}
}

func (s *Single) leant(from, by *[Dimensions]float64, part float64) [Dimensions]float64 {
	to := *from
	for _, i := range s.moves {
		to[i] += part * by[i]
	}
	return to
}

// field is the code at state.
func (s *Single) field(state [Dimensions]float64) (to [Dimensions]float64) {
	r := s.results
	for _, i := range s.given {
		r[i] = s.Params[s.code.Lines[i].Place]
	}
	for _, i := range s.states {
		r[i] = state[s.code.Lines[i].Place]
	}
	for _, i := range s.sums {
		line := &s.code.Lines[i]
		x, y := r[line.From[0]], r[line.From[1]]
		switch line.Op {
		case OpAdd:
			r[i] = x + y
		case OpSubtract:
			r[i] = x - y
		case OpMultiply:
			r[i] = x * y
		case OpGreater:
			r[i] = apply(line.Op, x, y, r[line.From[2]], r[line.From[3]])
		default:
			r[i] = apply(line.Op, x, y, 0, 0)
		}
	}
	for _, i := range s.moves {
		to[i] = r[s.code.Next[i]]
	}
	return to
}
