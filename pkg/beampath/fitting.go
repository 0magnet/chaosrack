package beampath

// Fitting is how a figure is put in the picture: its scale, or its scale and its
// middle. It is worked out once and then holds, so that a knob that makes the
// figure larger shows it larger. The zero value has nothing worked out.
type Fitting[T any] struct {
	kept T
	of   any
	held bool
	// times is how often it was worked out.
	times int
}

// Held is the fitting, worked out by fit when there is none yet or when of,
// which says what kind of figure it is, is not as it was.
func (f *Fitting[T]) Held(of any, fit func() T) T {
	if !f.held || f.of != of {
		f.kept, f.of, f.held = fit(), of, true
		f.times++
	}
	return f.kept
}

// Refit has the fitting worked out again when it is next asked for.
func (f *Fitting[T]) Refit() { f.held = false }

// FitTimes is how often the fitting was worked out.
func (f *Fitting[T]) FitTimes() int { return f.times }
