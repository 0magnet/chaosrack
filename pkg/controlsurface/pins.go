package controlsurface

import (
	"cmp"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/racktui"
)

// PinGrid is a matrix of pins, as the Mixer's: a row for each destination
// and a column for each source. The page names a pin's control
// prefix-row-column (mix-sl-g1 is speaker L's gen 1), and that is how a
// cell's controls are sorted into the grid.
type PinGrid struct {
	RowNames    []string
	ColumnNames []string
	// At is the control at row r and column c, an index into
	// Surface.Controls, or -1 where that source has no pin on that row.
	At [][]int
}

// pinLine is one row or column of a grid while it is built: its key, the
// labels of its pins, and where on the page they are.
type pinLine struct {
	key    string
	labels []string
	at     float64 // the sum of its pins' page positions across it
	placed int     // how many of its pins the page placed
}

// mean is where on the page the line is, or its order of appearance when
// the page placed none of its pins.
func (l *pinLine) mean(order int) float64 {
	if l.placed == 0 {
		return float64(order)
	}
	return l.at / float64(l.placed)
}

// pinGridBuild sorts a cell's controls into rows and columns, in the order
// the page lays them out: rows top to bottom, columns left to right.
func pinGridBuild(ctls []racktui.Control, members []int, boxOf BoxOf) *PinGrid {
	var rows, cols []*pinLine
	lineOf := func(lines *[]*pinLine, key string) *pinLine {
		for _, l := range *lines {
			if l.key == key {
				return l
			}
		}
		l := &pinLine{key: key}
		*lines = append(*lines, l)
		return l
	}
	type pin struct {
		row, col *pinLine
		ctl      int
	}
	var pins []pin
	for _, i := range members {
		id := ctls[i].ID
		cut := strings.LastIndexByte(id, '-')
		r, c := lineOf(&rows, id[:max(cut, 0)]), lineOf(&cols, id[cut+1:])
		r.labels = append(r.labels, ctls[i].Label)
		if b, ok := boxOf(id); ok && b[2] > 0 {
			r.at, r.placed = r.at+b[1], r.placed+1
			c.at, c.placed = c.at+b[0], c.placed+1
		}
		pins = append(pins, pin{r, c, i})
	}
	linesSort(rows)
	linesSort(cols)
	g := &PinGrid{At: make([][]int, len(rows))}
	for r, l := range rows {
		g.RowNames = append(g.RowNames, wordsShared(l.labels))
		g.At[r] = slices.Repeat([]int{-1}, len(cols))
	}
	for _, l := range cols {
		g.ColumnNames = append(g.ColumnNames, l.key)
	}
	for _, p := range pins {
		g.At[slices.Index(rows, p.row)][slices.Index(cols, p.col)] = p.ctl
	}
	return g
}

// linesSort puts lines in page order, keeping the order they appeared in
// where the page placed none.
func linesSort(lines []*pinLine) {
	order := make(map[*pinLine]int, len(lines))
	for k, l := range lines {
		order[l] = k
	}
	slices.SortStableFunc(lines, func(a, b *pinLine) int {
		return cmp.Compare(a.mean(order[a]), b.mean(order[b]))
	})
}

// wordsShared is the words every label begins with: "spk L" of "spk L gen
// 1" and "spk L keys".
func wordsShared(labels []string) string {
	if len(labels) == 0 {
		return ""
	}
	common := strings.Fields(labels[0])
	for _, l := range labels[1:] {
		f := strings.Fields(l)
		n := 0
		for n < len(common) && n < len(f) && common[n] == f[n] {
			n++
		}
		common = common[:n]
	}
	if len(labels) == 1 && len(common) > 1 {
		common = common[:len(common)-1]
	}
	return strings.Join(common, " ")
}

// PinAt is the pin of g under px, py, its cell's top left at cellMinX,
// cellMinY, as a row and column, or false off the grid.
func (g *PinGrid) PinAt(cellMinX, cellMinY, px, py int) (row, col int, ok bool) {
	x, y := px-cellMinX-PinLabelW, py-cellMinY-PinPitch
	if x < 0 || y < 0 {
		return 0, 0, false
	}
	row, col = y/PinPitch, x/PinPitch
	if row >= len(g.RowNames) || col >= len(g.ColumnNames) {
		return 0, 0, false
	}
	return row, col, true
}
