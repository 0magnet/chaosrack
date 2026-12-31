package attractor

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Rutt-Etra's lines from the levels of a flat picture inside (insidesheet.go), and not
// from the brightness of its colors. A point has the loudest level in its share of the
// picture. Those of a picture that moves along are of the same columns all the way across,
// and move with them, so that nothing rises or falls on its way.

// insideSheetRelief is the shares of a picture that moves along, for so many lines.
type insideSheetRelief struct {
	per    int     // the columns a share has
	done   int     // the shares there have been, the last with all its columns
	levels []uint8 // a ring of shares, a level for each line
}

// Straight reports whether the picture shows a flat one as it is.
func (v InsideView) Straight() bool {
	return v.Angles == [3]float64{} && v.Size == 100 && v.Place == [2]float64{}
}

// Sheet is the model as a flat picture, or nil.
func (g *GridModel) Sheet() *InsideSheet {
	if g == nil {
		return nil
	}
	s, _ := g.Sound.(*InsideSheet) //nolint:errcheck // nil then
	return s
}

// Changes counts the times that its levels or their colors have become others.
func (s *InsideSheet) Changes() int { return s.changes }

// Scan is scan of the sheet as the picture shows it straight on. With deep the lines
// stand out from the middle, as the sheet does (SpotSeen).
func (s *InsideSheet) Scan(scan videoin.RuttEtra, deep bool, dst *videoin.RuttEtraLines) *videoin.RuttEtraLines {
	l := &s.relief
	l.Lines, l.Aspect, l.Colors, l.Deep = scan.LineCount(), float32(insideAspect), &s.colors.table, deep
	l.Across, l.Levels = l.Across[:0], l.Levels[:0]
	cols := scan.Columns(InsideWide, InsideHigh)
	if s.rolls {
		s.reliefRolled(l, cols)
	} else {
		s.reliefStill(l, cols)
	}
	return scan.ScanLevels(l, dst)
}

// reliefStill is l of a picture that does not move along, with cols points a line. Beside
// the sheet the picture is dark.
func (s *InsideSheet) reliefStill(l *videoin.RuttEtraLevels, cols int) {
	across, up := s.size()
	for c := range cols {
		l.Across = append(l.Across, float32(c)/float32(cols-1))
	}
	ends := make([]int, cols+1) // of the shares, in the sheet's places
	for c := range ends {
		x := (2*float64(c)/float64(cols) - 1) * insideAspect / s.half[0]
		ends[c] = int(math.Round((x + 1) / 2 * float64(across)))
	}
	loudest := make([]uint8, across) // of the rows of a line
	for li := range l.Lines {
		top := li * up / l.Lines
		foot := max((li+1)*up/l.Lines, top+1)
		copy(loudest, s.levels[top*across:])
		for y := top + 1; y < foot; y++ {
			for x, v := range s.levels[y*across : (y+1)*across] {
				loudest[x] = max(loudest[x], v)
			}
		}
		for c := range cols {
			level := uint8(0)
			for x := max(ends[c], 0); x < min(max(ends[c+1], ends[c]+1), across); x++ {
				level = max(level, loudest[x])
			}
			l.Levels = append(l.Levels, level)
		}
	}
}

// reliefRolled is l of one that does, with about cols points a line. A point stands where
// the last column of its share does.
func (s *InsideSheet) reliefRolled(l *videoin.RuttEtraLevels, cols int) {
	const w = insideSheetWide
	r := s.reliefs[l.Lines]
	if r == nil {
		per := max(int(math.Round(float64(w)/float64(cols))), 1)
		r = &insideSheetRelief{per: per, done: math.MinInt, levels: make([]uint8, (w/per+3)*l.Lines)}
		if s.reliefs == nil || len(s.reliefs) >= GridMax { // LINES is being turned
			s.reliefs = map[int]*insideSheetRelief{}
		}
		s.reliefs[l.Lines] = r
	}
	slots := len(r.levels) / l.Lines
	done, oldest := floorDiv(s.count, r.per), s.count-w
	first := floorDiv(oldest, r.per) - 1 // the last that ends at the left edge or before
	for share := max(r.done, first); share < done; share++ {
		s.shareOf(r.levels[floorMod(share, slots)*l.Lines:][:l.Lines], max(share*r.per, oldest), max((share+1)*r.per, oldest+1))
	}
	r.done = done
	for share := first; share < done; share++ {
		l.Across = append(l.Across, float32((share+1)*r.per-oldest)/w)
	}
	across := done - first
	l.Levels = slices.Grow(l.Levels, across*l.Lines)[:across*l.Lines]
	for i := range across {
		for li, level := range r.levels[floorMod(first+i, slots)*l.Lines:][:l.Lines] {
			l.Levels[li*across+i] = level
		}
	}
}

// shareOf fills lines, from the top, with the loudest of the columns from one to before
// another, counted from the first that came.
func (s *InsideSheet) shareOf(lines []uint8, from, to int) {
	const h = insideSheetHigh
	clear(lines)
	for at := from; at < to; at++ {
		col := s.levels[floorMod(at, insideSheetWide)*h:][:h] // from the lowest row up
		for li := range lines {
			top := li * h / len(lines)
			for y := top; y < max((li+1)*h/len(lines), top+1); y++ {
				lines[li] = max(lines[li], col[h-1-y])
			}
		}
	}
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b < 0 {
		q--
	}
	return q
}

func floorMod(a, b int) int { return a - b*floorDiv(a, b) }
