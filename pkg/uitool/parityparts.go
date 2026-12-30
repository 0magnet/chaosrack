//go:build !js

package uitool

// The finer half of parity. A control's mean difference is over the whole of its
// box, where a label 8 pixels high that is turned, moved or missing is a hundredth
// of the pixels and changes nothing. So each word of the panel is compared by
// itself, and so is each small tile of it, with whatever is printed there, and the
// worst of a control's words and of its tiles are held to a limit of their own.

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// parityPart is one word or one tile of the panel.
type parityPart struct {
	Control string // whose box it is in, "panel" for none
	Kind    string // "word" or "tile"
	Text    string // the word
	Box     image.Rectangle
	// Unlike is 0 for the same drawn twice and 1 for two that have nothing in common.
	Unlike float64
	Limit  float64
	Note   string
}

const (
	parityPartLimit = 0.5 // the most unlike a part may be with no line in the baseline
	parityTile      = 16  // a tile's side, in pixels
	// parityFaint is the contrast, 0 to 255 a pixel, under which a part is as good as
	// empty: the last bits of a gradient are not a picture.
	parityFaint = 5
	// parityPartLive is the share of a part's pixels that may move by themselves.
	parityPartLive = 0.25
)

// key names the part in the baseline: of a control's tiles the worst stands for all.
func (p *parityPart) key() string {
	if p.Kind == "tile" {
		return p.Control + " tile"
	}
	return p.Control + " word " + strconv.Quote(p.Text)
}

// parityParts scores every word and tile that both panels show whole, the worst of
// each key first.
func parityParts(page, nat *parityPanel, live []bool, words []parityPart, boxes map[string]image.Rectangle) []parityPart {
	parts := slices.Clone(words)
	for y := 0; y+parityTile <= page.img.Rect.Dy(); y += parityTile {
		for x := 0; x+parityTile <= page.img.Rect.Dx(); x += parityTile {
			parts = append(parts, parityPart{Kind: "tile", Box: image.Rect(x, y, x+parityTile, y+parityTile)})
		}
	}
	worst := map[string]parityPart{}
	for _, p := range parts {
		r := p.Box.Intersect(page.img.Rect.Inset(3)).Intersect(nat.img.Rect.Inset(3))
		if r.Dx() < 3 || r.Dy() < 3 || !rowsFilled(page.rows, r.Inset(-3)) || !rowsFilled(nat.rows, r.Inset(-3)) {
			continue
		}
		moved := 0
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if live[y*page.img.Rect.Dx()+x] {
					moved++
				}
			}
		}
		if float64(moved) > parityPartLive*float64(r.Dx()*r.Dy()) {
			continue
		}
		p.Box, p.Control = r, parityControlAt(boxes, r)
		p.Unlike = parityUnlike(page.img, nat.img, r)
		if was, ok := worst[p.key()]; !ok || p.Unlike > was.Unlike {
			worst[p.key()] = p
		}
	}
	out := make([]parityPart, 0, len(worst))
	for _, p := range worst {
		out = append(out, p)
	}
	return out
}

// parityControlAt is the smallest control that r's middle is in.
func parityControlAt(boxes map[string]image.Rectangle, r image.Rectangle) string {
	mid, id, area := image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2), "panel", math.MaxInt
	for i, b := range boxes {
		if a := b.Dx() * b.Dy(); mid.In(b) && (a < area || a == area && i < id) {
			id, area = i, a
		}
	}
	return id
}

// parityWords are the words of the page's picture where they are drawn, k of the
// screen's pixels to one of the picture's and left where its left edge is.
func parityWords(items []*rackpic.Item, left, k float64) (out []parityPart) {
	for _, it := range items {
		if it == nil || it.Ink == nil || strings.TrimSpace(it.Text) == "" {
			continue
		}
		w, h := it.W, it.H
		if it.TextTurn != nil {
			sin, cos := math.Sincos(*it.TextTurn * math.Pi / 180)
			w, h = math.Abs(it.W*cos)+math.Abs(it.H*sin), math.Abs(it.W*sin)+math.Abs(it.H*cos)
		}
		x, y := left+(it.X+it.W/2)*k, (it.Y+it.H/2)*k
		box := image.Rect(int(math.Floor(x-w*k/2)), int(math.Floor(y-h*k/2)), int(math.Ceil(x+w*k/2)), int(math.Ceil(y+h*k/2)))
		out = append(out, parityPart{Kind: "word", Text: strings.TrimSpace(it.Text), Box: box.Inset(-1)})
	}
	return out
}

// parityUnlike is how unlike r of the two pictures is, 0 to 1: what differs, of all
// that stands out from the ground in either. Both are blurred over 3 pixels and one
// may be a pixel off, so that the edges of letters say nothing and their shapes do.
func parityUnlike(a, b *image.RGBA, r image.Rectangle) float64 {
	pa, contrastA := paritySoft(a, r)
	outer := r.Inset(-1)
	pb, _ := paritySoft(b, outer)
	_, contrastB := paritySoft(b, r)
	all := max(contrastA+contrastB, 2*parityFaint*float64(3*r.Dx()*r.Dy()))
	least := math.Inf(1)
	w, wide := r.Dx(), outer.Dx()
	for dy := range 3 {
		for dx := range 3 {
			sum := 0.0
			for y := range r.Dy() {
				for x := range w {
					i, j := 3*(y*w+x), 3*((y+dy)*wide+x+dx)
					for c := range 3 {
						sum += math.Abs(pa[i+c] - pb[j+c])
					}
				}
			}
			least = min(least, sum)
		}
	}
	return min(least/all, 1)
}

// paritySoft is r of m blurred over 3 pixels each way, and how much of it there is
// over its ground: the sum of the differences from the middle one of its values.
func paritySoft(m *image.RGBA, r image.Rectangle) (soft []float64, contrast float64) {
	soft = make([]float64, 0, 3*r.Dx()*r.Dy())
	var counts [3][256]int
	at := func(x, y int) color.RGBA {
		return m.RGBAAt(min(max(x, 0), m.Rect.Max.X-1), min(max(y, 0), m.Rect.Max.Y-1))
	}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			var s [3]float64
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					p := at(x+dx, y+dy)
					s[0], s[1], s[2] = s[0]+float64(p.R), s[1]+float64(p.G), s[2]+float64(p.B)
				}
			}
			for c := range 3 {
				soft = append(soft, s[c]/9)
				counts[c][int(s[c]/9)]++
			}
		}
	}
	var ground [3]float64
	for c := range 3 {
		for v, n := 0, 0; v < 256; v++ {
			if n += counts[c][v]; 2*n >= r.Dx()*r.Dy() {
				ground[c] = float64(v)
				break
			}
		}
	}
	for i, v := range soft {
		contrast += math.Abs(v - ground[i%3])
	}
	return soft, contrast
}

// parityPartsRead reads the parts' baseline: a part's key, the most it may be unlike
// and why, tab separated; # starts a comment.
func parityPartsRead(path string) (map[string]parityBaselineEntry, error) {
	f, err := os.Open(path) //nolint:gosec // beside the baseline a flag names
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read only
	out := map[string]parityBaselineEntry{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if strings.TrimSpace(line) == "" || line[0] == '#' {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 3 || strings.TrimSpace(fields[2]) == "" {
			return nil, fmt.Errorf("%s:%d: want a part, its limit and why, tab separated", path, n)
		}
		limit, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %v", path, n, err)
		}
		out[fields[0]] = parityBaselineEntry{Limit: limit, Note: fields[2]}
	}
	return out, sc.Err()
}

// parityPartsJudge gives each part its limit, puts those furthest over theirs first
// and counts those over.
func parityPartsJudge(parts []parityPart, base map[string]parityBaselineEntry) (failed int) {
	for i := range parts {
		p := &parts[i]
		p.Limit = parityPartLimit
		if e, ok := base[p.key()]; ok {
			p.Limit, p.Note = e.Limit, e.Note
		}
		if p.Unlike > p.Limit {
			failed++
		}
	}
	slices.SortStableFunc(parts, func(a, b parityPart) int {
		switch over := (b.Unlike - b.Limit) - (a.Unlike - a.Limit); {
		case over > 0:
			return 1
		case over < 0:
			return -1
		}
		return strings.Compare(a.key(), b.key())
	})
	return failed
}

// parityPartsReport writes parts.tsv, the furthest over its limit first, and the
// first most of them side by side.
func parityPartsReport(parts []parityPart, page, nat *parityPanel, most int) error {
	var b strings.Builder
	b.WriteString("rank\tpart\tunlike\tlimit\tx\ty\tw\th\tnote\n")
	for i, p := range parts {
		fmt.Fprintf(&b, "%d\t%s\t%.2f\t%.2f\t%d\t%d\t%d\t%d\t%s\n", i+1, p.key(), p.Unlike, p.Limit, p.Box.Min.X, p.Box.Min.Y, p.Box.Dx(), p.Box.Dy(), p.Note)
		if i < most {
			paritySide(page.img, nat.img, p.Box.Inset(-14), 5, filepath.Join(*parityOut, fmt.Sprintf("part-%03d-%s-%s.png", i+1, p.Control, p.Kind)))
		}
	}
	return os.WriteFile(filepath.Join(*parityOut, "parts.tsv"), []byte(b.String()), 0o600)
}

// parityRule is where the page's stylesheet has a rule between two columns.
type parityRule struct {
	X          float64  // its middle, on the screen
	Top, Under int      // the rows it is over, of the panel
	Screens    [][2]int // the rows where a screen is over it
}

// parityRules are the rules between the columns of every module in the picture: the
// bands of the items' Stripes.
func parityRules(items []*rackpic.Item, left, k float64) (out []parityRule) {
	for _, it := range items {
		if it == nil || len(it.Stripes) < 4 || it.Stripes[0] <= 0 {
			continue
		}
		for b := 1; b+2 < len(it.Stripes); b += 3 {
			for x := (it.Stripes[b] + it.Stripes[b+1]) / 2; x < it.W-2; x += it.Stripes[0] {
				r := parityRule{X: left + (it.X+x)*k, Top: int(math.Ceil(it.Y * k)), Under: int((it.Y + it.H) * k)}
				for _, over := range items {
					if over != nil && over.Canvas != 0 && over.X-4 < it.X+x && it.X+x < over.X+over.W+4 {
						r.Screens = append(r.Screens, [2]int{int(over.Y*k) - 3, int((over.Y+over.H)*k) + 3})
					}
				}
				out = append(out, r)
			}
		}
	}
	return out
}

// parityRuleLit is on what share of its rows a rule can be seen in the panel: a line
// lighter than what is on either side of it. The rest is under a monitor or a wide part.
func parityRuleLit(p *parityPanel, r parityRule) (share float64, rows int) {
	at := int(math.Floor(r.X))
	lit := 0
	gray := func(x, y int) int {
		c := p.img.RGBAAt(x, y)
		return int(c.R) + int(c.G) + int(c.B)
	}
	for y := max(r.Top, 0); y < min(r.Under, len(p.rows)); y++ {
		if !p.rows[y] || slices.ContainsFunc(r.Screens, func(s [2]int) bool { return y >= s[0] && y <= s[1] }) {
			continue
		}
		rows++
		ground, line := max(gray(at-3, y), gray(at+3, y)), 0
		for x := at - 1; x <= at+1; x++ {
			line = max(line, gray(x, y))
		}
		if line > ground+15 {
			lit++
		}
	}
	return float64(lit) / float64(max(rows, 1)), rows
}

const (
	// parityRuleLeast is the share of a rule that shows under the TV's monitor at least,
	// and parityRuleApart how much more of one a panel may show than the other.
	parityRuleLeast = 0.01
	parityRuleApart = 0.12
)

// parityRulesMissing are the rules that a panel does not show, or shows less of than
// the other does.
func parityRulesMissing(page, native *parityPanel, rules []parityRule) (out []string) {
	for _, r := range rules {
		a, rows := parityRuleLit(page, r)
		b, _ := parityRuleLit(native, r)
		if rows > 0 && (min(a, b) < parityRuleLeast || math.Abs(a-b) > parityRuleApart) {
			out = append(out, fmt.Sprintf("the rule at %.1f, rows %d to %d, shows on %.0f%% of them on the page and %.0f%% natively", r.X, r.Top, r.Under, 100*a, 100*b))
		}
	}
	return out
}
