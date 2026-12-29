package rackpic

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Looks is what the cell in box shows of its control's value, in words: what its
// displays read, which of its ring's LEDs are lit, and its buttons' colors.
func (p *Picture) Looks(box [4]float64) string {
	type part struct {
		x, y float64
		says string
	}
	var reads, buttons []part
	ring := []byte(nil)
	for _, it := range p.Items {
		if it == nil {
			continue
		}
		if cx, cy := it.X+it.W/2, it.Y+it.H/2; cx < box[0] || cx > box[0]+box[2] || cy < box[1] || cy > box[1]+box[3] {
			continue
		}
		var at int
		switch {
		case strings.HasPrefix(it.Mark, "ring "):
			if _, err := fmt.Sscanf(it.Mark, "ring %d", &at); err != nil {
				continue
			}
			for len(ring) <= at {
				ring = append(ring, '.')
			}
			if it.Glow != nil {
				ring[at] = '*'
			}
		case strings.HasPrefix(it.Mark, "set ") && it.Fill != nil:
			buttons = append(buttons, part{it.X, it.Y, fmt.Sprintf("%s:%06x", it.Text, *it.Fill)})
		case it.Text != "" && it.Vertical == 0 && (it.FontFace == "dmd" || it.FontFace == "dseg"):
			reads = append(reads, part{it.X, it.Y, strings.TrimSpace(it.Text)})
		}
	}
	joined := func(parts []part) string {
		slices.SortStableFunc(parts, func(a, b part) int { return cmp.Or(cmp.Compare(a.y, b.y), cmp.Compare(a.x, b.x)) })
		var out []string
		for _, q := range parts {
			out = append(out, q.says)
		}
		return strings.Join(out, " ")
	}
	return fmt.Sprintf("%q ring %s buttons %s", joined(reads), ring, joined(buttons))
}
