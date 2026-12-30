package rackhost

import (
	"math"
	"slices"
	"strings"
)

// partSquare is the side of partIndex's squares, about a cell's width.
const partSquare = 64

// partIndex finds the picture's items by place, for calibrate, which asks for those of
// a thousand controls. It holds while items keep their places.
type partIndex struct {
	lo, hi  int
	squares map[[2]int][]int // the items with their middles in each
	reads   map[string][]int // those marked "read " and a control, by the mark
	sets    []int            // the buttons, of the whole picture

	box   [4]float64 // the last asked for, as one control's is asked for by each part
	inBox []int
}

func partSquareOf(x, y float64) [2]int {
	return [2]int{int(math.Floor(x / partSquare)), int(math.Floor(y / partSquare))}
}

func (r *Rack) partIndexed(lo, hi int) *partIndex {
	p := &partIndex{lo: lo, hi: hi, squares: map[[2]int][]int{}, reads: map[string][]int{}}
	for i, it := range r.pic.Items {
		if it == nil {
			continue
		}
		if strings.HasPrefix(it.Mark, "set ") {
			p.sets = append(p.sets, i)
		}
		if i < lo || i >= hi {
			continue
		}
		at := partSquareOf(it.X+it.W/2, it.Y+it.H/2)
		p.squares[at] = append(p.squares[at], i)
		if strings.HasPrefix(it.Mark, "read ") {
			p.reads[it.Mark] = append(p.reads[it.Mark], i)
		}
	}
	return p
}

// partsIn is which of the items from lo to hi are inside box, in the picture's order.
func (r *Rack) partsIn(box [4]float64, lo, hi int) []int {
	p := r.parts
	indexed := p != nil && p.lo == lo && p.hi == hi
	if indexed && p.inBox != nil && p.box == box {
		return p.inBox
	}
	in := []int{}
	add := func(i int) {
		if it := r.pic.Items[i]; it != nil && inside(it, box) {
			in = append(in, i)
		}
	}
	if !indexed {
		for i := lo; i < hi; i++ {
			add(i)
		}
		return in
	}
	from, to := partSquareOf(box[0], box[1]), partSquareOf(box[0]+box[2], box[1]+box[3])
	for x := from[0]; x <= to[0]; x++ {
		for y := from[1]; y <= to[1]; y++ {
			for _, i := range p.squares[[2]int{x, y}] {
				add(i)
			}
		}
	}
	slices.Sort(in)
	p.box, p.inBox = box, in
	return in
}
