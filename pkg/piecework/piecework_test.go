package piecework

import (
	"testing"
	"time"
)

type count struct {
	of, worked int
	budget     time.Duration
}

func (c *count) Begin(of int) { *c = count{of: of} }

func (c *count) Work(budget time.Duration) bool {
	c.worked++
	c.budget = budget
	return c.worked >= 3
}

// Pictures on show together share the budget, each is worked on once a frame and
// no more when done, and a knob turned for long needs no more than a few pieces.
func TestBenchSharesTheFrame(t *testing.T) {
	made := 0
	b := Bench[int, *count]{Budget: 100, Make: func() *count { made++; return &count{} }}
	for range 5 {
		b.Frame()
		for of := range 4 {
			b.Shown(of)
		}
	}
	for of := range 4 {
		if c := b.Kept(of); c.of != of || c.worked != 3 || c.budget != 25 {
			t.Errorf("%d: %+v", of, *c)
		}
	}
	for of := range 300 {
		b.Frame()
		b.Shown(10 + of)
	}
	if made > 7 || len(b.held) > 3 {
		t.Errorf("%d pieces made, %d held", made, len(b.held))
	}
	b.Shown(1000) // drawn again and again while no time goes by
	b.Shown(1000)
	if c := b.Shown(1000); c.worked != 3 {
		t.Errorf("worked on %d times in 3 drawings", c.worked)
	}
}
