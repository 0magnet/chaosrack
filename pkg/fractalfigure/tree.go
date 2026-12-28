package fractalfigure

import (
	"math"
	"math/cmplx"

	"github.com/0magnet/chaosrack/pkg/harmony"
)

// TreeKinds are the trees, in the order of the TYPE knob, and TreeRing what the
// dial says.
var (
	TreeKinds = []string{"two branches", "three branches", "Pythagoras tree"}
	TreeRing  = []string{"two", "three", "pyth"}
)

// LevelsMax is the ORDER knob's end.
const LevelsMax = 10

// Tree is a tree each of whose branches grows smaller ones, at a panel's knobs.
type Tree struct {
	Drawing
	Kind, Levels int
	Angle        float64 // a branch's, off the way of the one it grows from
	Ratio        float64 // its length against that one's

	made treeMade
}

type treeMade struct {
	kind, levels int
	angle, ratio float64
}

// NewTree is a Tree that has heard nothing.
func NewTree() *Tree {
	t := &Tree{Drawing: newDrawing(), Levels: 9, Angle: 45, Ratio: 0.7}
	t.remake = t.draw
	return t
}

func (t *Tree) draw() {
	now := treeMade{min(max(t.Kind, 0), len(TreeKinds)-1), min(max(t.Levels, 1), LevelsMax), t.Angle, t.Ratio}
	if now == t.made && t.ends != nil {
		return
	}
	t.made = now
	branches, lines := 2, 2
	switch now.kind {
	case 1:
		branches = 3
	case 2:
		lines = 5
	}
	for all, row, n := 0, lines, 0; n < now.levels; n++ {
		if all += row; all > linesMost {
			now.levels = n
		}
		row *= branches
	}
	t.ends = t.ends[:0]
	turn := cmplx.Rect(now.ratio, now.angle*math.Pi/180)
	if now.kind == 2 {
		t.square(0, 1, turn, 0, now.levels)
	} else {
		t.branch(0, 1i, turn, 0, now.levels)
	}
	t.fit()
	t.noted()
	t.sound()
}

// noted gives each line the note of the twelfth of the width it ends in, C the left.
func (t *Tree) noted() {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, e := range t.ends {
		lo, hi = min(lo, e.at[0]), max(hi, e.at[0])
	}
	for i := range t.ends {
		place := (t.ends[i].at[0] - lo) / max(hi-lo, 1e-9)
		t.ends[i].note = min(int(place*harmony.Classes), harmony.Classes-1)
	}
}

// branch draws one from a along way, and those that grow from its end.
func (t *Tree) branch(a, way, turn complex128, level, levels int) {
	along := float64(level) / float64(levels)
	t.add(a, true, 0, along)
	t.add(a+way, false, 0, along)
	if level+1 == levels {
		return
	}
	t.branch(a+way, way*turn, turn, level+1, levels)
	if t.made.kind == 1 {
		t.branch(a+way, way*complex(cmplx.Abs(turn), 0), turn, level+1, levels)
	}
	t.branch(a+way, way*cmplx.Conj(turn), turn, level+1, levels)
}

// square draws one on the side from a along way, and those on the two other
// sides of the triangle on its top.
func (t *Tree) square(a, way, turn complex128, level, levels int) {
	up, along := way*1i, float64(level)/float64(levels)
	t.add(a, true, 0, along)
	for _, p := range []complex128{a + way, a + way + up, a + up, a} {
		t.add(p, false, 0, along)
	}
	if level+1 == levels {
		return
	}
	t.square(a+up, way*turn, turn, level+1, levels)
	t.square(a+up+way*turn, way*(1-turn), turn, level+1, levels)
}
