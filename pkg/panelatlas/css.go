package panelatlas

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// The computed CSS values a page part is drawn from, as a browser's
// getComputedStyle gives them: colors, gradients and box-shadow lists. Only
// what a round part of the panel uses is read. Anything else is an error, so
// the page can leave that part to the browser rather than draw it wrong.

// cssSplit splits s at sep where it is outside parentheses, trimming each part.
func cssSplit(s string, sep func(byte) bool) []string {
	var out []string
	depth, start := 0, 0
	for i := range len(s) {
		switch c := s[i]; {
		case c == '(':
			depth++
		case c == ')':
			depth--
		case depth == 0 && sep(c):
			if p := strings.TrimSpace(s[start:i]); p != "" {
				out = append(out, p)
			}
			start = i + 1
		}
	}
	if p := strings.TrimSpace(s[start:]); p != "" {
		out = append(out, p)
	}
	return out
}

func cssCommas(s string) []string { return cssSplit(s, func(c byte) bool { return c == ',' }) }

func cssFields(s string) []string {
	return cssSplit(s, func(c byte) bool { return c == ' ' || c == '\t' || c == '\n' })
}

// cssFunction is s's function name and arguments, for "name(args)".
func cssFunction(s string) (name, args string, ok bool) {
	open := strings.IndexByte(s, '(')
	if open <= 0 || !strings.HasSuffix(s, ")") {
		return "", "", false
	}
	return strings.ToLower(strings.TrimSpace(s[:open])), s[open+1 : len(s)-1], true
}

// cssColorParse reads a color: rgb(), rgba(), color(srgb …), #hex or
// transparent.
func cssColorParse(s string) (premul, error) {
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, "transparent") {
		return premul{}, nil
	}
	if strings.HasPrefix(s, "#") {
		return cssHexParse(s[1:])
	}
	name, args, ok := cssFunction(s)
	if !ok {
		return premul{}, fmt.Errorf("css: not a color: %q", s)
	}
	alpha := 1.0
	body := args
	if i := strings.IndexByte(args, '/'); i >= 0 {
		body = args[:i]
		a, err := cssNumberOrPercent(strings.TrimSpace(args[i+1:]), 1)
		if err != nil {
			return premul{}, err
		}
		alpha = a
	}
	var parts []string
	if strings.Contains(body, ",") {
		parts = cssCommas(body)
	} else {
		parts = cssFields(body)
	}
	switch name {
	case "rgb", "rgba":
		if len(parts) == 4 {
			a, err := cssNumberOrPercent(parts[3], 1)
			if err != nil {
				return premul{}, err
			}
			alpha, parts = a, parts[:3]
		}
		if len(parts) != 3 {
			return premul{}, fmt.Errorf("css: bad %s: %q", name, s)
		}
		var ch [3]float64
		for i, p := range parts {
			v, err := cssNumberOrPercent(p, 255)
			if err != nil {
				return premul{}, err
			}
			ch[i] = v / 255
		}
		return premulOfChannels(ch, alpha), nil
	case "color":
		if len(parts) != 4 || parts[0] != "srgb" {
			return premul{}, fmt.Errorf("css: only color(srgb …) is read: %q", s)
		}
		var ch [3]float64
		for i, p := range parts[1:] {
			v, err := cssNumberOrPercent(p, 1)
			if err != nil {
				return premul{}, err
			}
			ch[i] = v
		}
		return premulOfChannels(ch, alpha), nil
	}
	return premul{}, fmt.Errorf("css: not a color: %q", s)
}

func premulOfChannels(ch [3]float64, alpha float64) premul {
	alpha = max(0, min(1, alpha))
	c := func(v float64) float64 { return max(0, min(1, v)) * alpha }
	return premul{c(ch[0]), c(ch[1]), c(ch[2]), alpha}
}

func cssHexParse(h string) (premul, error) {
	if len(h) == 3 || len(h) == 4 {
		var b strings.Builder
		for _, r := range h {
			b.WriteRune(r)
			b.WriteRune(r)
		}
		h = b.String()
	}
	if len(h) == 6 {
		h += "ff"
	}
	if len(h) != 8 {
		return premul{}, fmt.Errorf("css: bad hex color #%s", h)
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return premul{}, fmt.Errorf("css: bad hex color #%s", h)
	}
	ch := [3]float64{float64(v>>24&0xff) / 255, float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255}
	return premulOfChannels(ch, float64(v&0xff)/255), nil
}

// cssNumberOrPercent is a number, or a percentage of full.
func cssNumberOrPercent(s string, full float64) (float64, error) {
	if p, ok := strings.CutSuffix(s, "%"); ok {
		v, err := strconv.ParseFloat(p, 64)
		return v / 100 * full, err
	}
	return strconv.ParseFloat(s, 64)
}

// cssLength is a length in CSS pixels, or a percentage of a reference.
type cssLength struct {
	value   float64
	percent bool
}

func (l cssLength) px(reference float64) float64 {
	if l.percent {
		return l.value / 100 * reference
	}
	return l.value
}

var errCSSNotLength = errors.New("css: not a length")

func cssLengthParse(s string) (cssLength, error) {
	if p, ok := strings.CutSuffix(s, "%"); ok {
		v, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return cssLength{}, errCSSNotLength
		}
		return cssLength{v, true}, nil
	}
	if p, ok := strings.CutSuffix(s, "px"); ok {
		v, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return cssLength{}, errCSSNotLength
		}
		return cssLength{value: v}, nil
	}
	if s == "0" {
		return cssLength{}, nil
	}
	return cssLength{}, errCSSNotLength
}

// cssAngleParse is an angle in degrees.
func cssAngleParse(s string) (float64, bool) {
	units := []struct {
		suffix string
		deg    float64
	}{{"deg", 1}, {"grad", 0.9}, {"rad", 180 / math.Pi}, {"turn", 360}}
	for _, u := range units {
		if p, ok := strings.CutSuffix(s, u.suffix); ok {
			v, err := strconv.ParseFloat(p, 64)
			if err == nil {
				return v * u.deg, true
			}
		}
	}
	return 0, false
}

// gradientStop is one color stop; at is unset where the value gave none.
type gradientStop struct {
	color premul
	at    cssLength
	set   bool
}

// gradientKind is the shape a gradient is laid out along.
type gradientKind int

const (
	gradientLinear gradientKind = iota
	gradientRadial
)

// gradient is a parsed CSS linear or radial gradient.
type gradient struct {
	kind      gradientKind
	repeating bool
	// Linear: the direction in degrees clockwise from up, or a side or corner
	// to resolve against the box ("to top right" is "top right").
	degrees float64
	toward  string
	// Radial: a circle or an ellipse, its size keyword or lengths, and its center.
	circle   bool
	sizeWord string
	sizeX    cssLength
	sizeY    cssLength
	atX, atY cssLength
	stops    []gradientStop
}

// gradientParse reads a background-image of one gradient.
func gradientParse(s string) (*gradient, error) {
	name, args, ok := cssFunction(strings.TrimSpace(s))
	if !ok {
		return nil, fmt.Errorf("css: not a gradient: %q", s)
	}
	g := &gradient{}
	switch name {
	case "linear-gradient":
	case "repeating-linear-gradient":
		g.repeating = true
	case "radial-gradient":
		g.kind = gradientRadial
	case "repeating-radial-gradient":
		g.kind, g.repeating = gradientRadial, true
	default:
		return nil, fmt.Errorf("css: not a gradient: %q", s)
	}
	parts := cssCommas(args)
	if len(parts) == 0 {
		return nil, fmt.Errorf("css: empty gradient: %q", s)
	}
	g.degrees, g.sizeWord = 180, "farthest-corner"
	g.atX, g.atY = cssLength{50, true}, cssLength{50, true}
	if _, err := cssColorParse(cssFields(parts[0])[0]); err != nil {
		if err := g.preludeParse(parts[0]); err != nil {
			return nil, err
		}
		parts = parts[1:]
	}
	for _, p := range parts {
		f := cssFields(p)
		c, err := cssColorParse(f[0])
		if err != nil {
			// A lone length is a color hint. It bends the blend between
			// two stops; read as a straight blend, which is close.
			if _, lerr := cssLengthParse(p); lerr == nil {
				continue
			}
			return nil, err
		}
		if len(f) == 1 {
			g.stops = append(g.stops, gradientStop{color: c})
			continue
		}
		for _, at := range f[1:] {
			l, err := cssLengthParse(at)
			if err != nil {
				return nil, fmt.Errorf("css: bad stop %q", p)
			}
			g.stops = append(g.stops, gradientStop{color: c, at: l, set: true})
		}
	}
	if len(g.stops) == 0 {
		return nil, fmt.Errorf("css: gradient without stops: %q", s)
	}
	return g, nil
}

func (g *gradient) preludeParse(p string) error {
	f := cssFields(p)
	if g.kind == gradientLinear {
		if d, ok := cssAngleParse(f[0]); ok && len(f) == 1 {
			g.degrees = d
			return nil
		}
		if f[0] == "to" && len(f) >= 2 {
			g.toward = strings.Join(f[1:], " ")
			return nil
		}
		return fmt.Errorf("css: bad gradient direction %q", p)
	}
	var lengths []cssLength
	for i := 0; i < len(f); i++ {
		switch w := f[i]; w {
		case "circle":
			g.circle = true
		case "ellipse":
		case "closest-side", "closest-corner", "farthest-side", "farthest-corner":
			g.sizeWord = w
		case "at":
			x, y, err := cssPositionParse(f[i+1:])
			if err != nil {
				return err
			}
			g.atX, g.atY = x, y
			i = len(f)
		default:
			l, err := cssLengthParse(w)
			if err != nil {
				return fmt.Errorf("css: bad radial gradient %q", p)
			}
			lengths = append(lengths, l)
		}
	}
	switch len(lengths) {
	case 0:
	case 1:
		g.sizeWord, g.circle, g.sizeX, g.sizeY = "", true, lengths[0], lengths[0]
	case 2:
		g.sizeWord, g.sizeX, g.sizeY = "", lengths[0], lengths[1]
	default:
		return fmt.Errorf("css: bad radial gradient size %q", p)
	}
	if len(lengths) == 1 && lengths[0].percent {
		return fmt.Errorf("css: a circle's size is not a percentage: %q", p)
	}
	return nil
}

// cssPositionParse reads a background position of one or two values.
func cssPositionParse(f []string) (x, y cssLength, err error) {
	word := map[string]cssLength{"left": {0, true}, "top": {0, true}, "center": {50, true}, "right": {100, true}, "bottom": {100, true}}
	if len(f) == 0 || len(f) > 2 {
		return x, y, fmt.Errorf("css: bad position %q", strings.Join(f, " "))
	}
	if len(f) == 1 {
		f = append(f, "center")
	}
	if f[0] == "top" || f[0] == "bottom" || f[1] == "left" || f[1] == "right" {
		f[0], f[1] = f[1], f[0]
	}
	read := func(s string) (cssLength, error) {
		if l, ok := word[s]; ok {
			return l, nil
		}
		return cssLengthParse(s)
	}
	if x, err = read(f[0]); err != nil {
		return x, y, err
	}
	y, err = read(f[1])
	return x, y, err
}

// gradientStopsPx are the stops at positions in pixels along a gradient line
// of length, with the gaps filled as CSS Images 3 §3.5.1 says: the first at
// 0 and the last at 100% when unset, each no earlier than the one before,
// and unset ones spread evenly between their set neighbors.
func gradientStopsPx(stops []gradientStop, length float64) (at []float64, colors []premul) {
	n := len(stops)
	at = make([]float64, n)
	colors = make([]premul, n)
	set := make([]bool, n)
	for i, s := range stops {
		colors[i] = s.color
		if s.set {
			at[i], set[i] = s.at.px(length), true
		}
	}
	if !set[0] {
		at[0], set[0] = 0, true
	}
	if !set[n-1] {
		at[n-1], set[n-1] = length, true
	}
	for i := 1; i < n; i++ {
		if set[i] && at[i] < at[i-1] && set[i-1] {
			at[i] = at[i-1]
		}
	}
	for i := 1; i < n; {
		if set[i] {
			i++
			continue
		}
		j := i
		for !set[j] {
			j++
		}
		for k := i; k < j; k++ {
			at[k] = at[i-1] + (at[j]-at[i-1])*float64(k-i+1)/float64(j-i+1)
			set[k] = true
		}
		i = j
	}
	return at, colors
}

// colorAlong is the color of stops at t pixels along the gradient line.
func colorAlong(at []float64, colors []premul, t float64, repeating bool) premul {
	n := len(at)
	if repeating {
		if period := at[n-1] - at[0]; period > 0 {
			t = at[0] + math.Mod(t-at[0], period)
			if t < at[0] {
				t += period
			}
		}
	}
	if t <= at[0] {
		return colors[0]
	}
	for i := 1; i < n; i++ {
		if t < at[i] {
			f := (t - at[i-1]) / (at[i] - at[i-1])
			a, b := colors[i-1], colors[i]
			return premul{a.r + (b.r-a.r)*f, a.g + (b.g-a.g)*f, a.b + (b.b-a.b)*f, a.a + (b.a-a.a)*f}
		}
	}
	return colors[n-1]
}

// gradientBox is a gradient laid out on a box of w by h CSS pixels, ready to
// be sampled.
type gradientBox struct {
	g          *gradient
	w, h       float64
	at         []float64
	colors     []premul
	dirX, dirY float64 // linear: the unit direction
	length     float64 // linear: the gradient line; radial: the ray
	cx, cy     float64 // radial: the center
	scaleY     float64 // radial: rx/ry, so an ellipse is a scaled circle
}

func (g *gradient) layout(w, h float64) *gradientBox {
	b := &gradientBox{g: g, w: w, h: h, scaleY: 1}
	if g.kind == gradientLinear {
		deg := g.degrees
		if g.toward != "" {
			deg = towardDegrees(g.toward, w, h)
		}
		rad := deg * math.Pi / 180
		b.dirX, b.dirY = math.Sin(rad), -math.Cos(rad)
		b.length = math.Abs(w*math.Sin(rad)) + math.Abs(h*math.Cos(rad))
	} else {
		b.cx, b.cy = g.atX.px(w), g.atY.px(h)
		rx, ry := g.radialSize(b.cx, b.cy, w, h)
		b.length = max(rx, 1e-6)
		if ry > 0 {
			b.scaleY = rx / ry
		}
	}
	b.at, b.colors = gradientStopsPx(g.stops, b.length)
	return b
}

func towardDegrees(toward string, w, h float64) float64 {
	corner := math.Atan2(h, w) * 180 / math.Pi
	switch toward {
	case "top":
		return 0
	case "right":
		return 90
	case "bottom":
		return 180
	case "left":
		return 270
	case "top right", "right top":
		return corner
	case "bottom right", "right bottom":
		return 180 - corner
	case "bottom left", "left bottom":
		return 180 + corner
	case "top left", "left top":
		return 360 - corner
	}
	return 180
}

// radialSize is the ending shape's radii for a center at cx, cy in a box of
// w by h (CSS Images 3 §3.2.2).
func (g *gradient) radialSize(cx, cy, w, h float64) (rx, ry float64) {
	if g.sizeWord == "" {
		return g.sizeX.px(w), g.sizeY.px(h)
	}
	sideX := []float64{math.Abs(cx), math.Abs(w - cx)}
	sideY := []float64{math.Abs(cy), math.Abs(h - cy)}
	near := func(v []float64) float64 { return min(v[0], v[1]) }
	far := func(v []float64) float64 { return max(v[0], v[1]) }
	switch g.sizeWord {
	case "closest-side":
		if g.circle {
			r := min(near(sideX), near(sideY))
			return r, r
		}
		return near(sideX), near(sideY)
	case "farthest-side":
		if g.circle {
			r := max(far(sideX), far(sideY))
			return r, r
		}
		return far(sideX), far(sideY)
	case "closest-corner":
		if g.circle {
			r := math.Hypot(near(sideX), near(sideY))
			return r, r
		}
		return near(sideX) * math.Sqrt2, near(sideY) * math.Sqrt2
	}
	if g.circle {
		r := math.Hypot(far(sideX), far(sideY))
		return r, r
	}
	return far(sideX) * math.Sqrt2, far(sideY) * math.Sqrt2
}

// colorAt is the gradient's color at x, y CSS pixels from the box's top left.
func (b *gradientBox) colorAt(x, y float64) premul {
	return colorAlong(b.at, b.colors, b.along(x, y), b.g.repeating)
}

// along is how far along the gradient line x, y is.
func (b *gradientBox) along(x, y float64) float64 {
	if b.g.kind == gradientLinear {
		return (x-b.w/2)*b.dirX + (y-b.h/2)*b.dirY + b.length/2
	}
	dx, dy := x-b.cx, (y-b.cy)*b.scaleY
	return math.Sqrt(dx*dx + dy*dy)
}

// even is whether the color changes at one rate, or not at all, across a
// square of side CSS pixels round x, y, so its middle's color is its average.
// Near a radial gradient's center, where the rays spread, it is not.
func (b *gradientBox) even(x, y, side float64) bool {
	if b.g.repeating {
		return false
	}
	t, reach := b.along(x, y), side*math.Sqrt2/2
	if b.g.kind == gradientRadial {
		reach *= max(1, b.scaleY)
		if t < 8*reach {
			return false
		}
	}
	for _, at := range b.at {
		if math.Abs(t-at) <= reach {
			return false
		}
	}
	return true
}

// boxShadow is one shadow of a box-shadow list, lengths in CSS pixels.
type boxShadow struct {
	color        premul
	x, y         float64
	blur, spread float64
	inset        bool
}

// boxShadowParse reads a box-shadow list, first (topmost) first.
func boxShadowParse(s string) ([]boxShadow, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "none" {
		return nil, nil
	}
	var out []boxShadow
	for _, one := range cssCommas(s) {
		var sh boxShadow
		var lengths []float64
		colored := false
		for _, f := range cssFields(one) {
			if f == "inset" {
				sh.inset = true
				continue
			}
			if l, err := cssLengthParse(f); err == nil && !l.percent {
				lengths = append(lengths, l.value)
				continue
			}
			c, err := cssColorParse(f)
			if err != nil {
				return nil, err
			}
			sh.color, colored = c, true
		}
		if len(lengths) < 2 || len(lengths) > 4 {
			return nil, fmt.Errorf("css: bad shadow %q", one)
		}
		if !colored {
			return nil, fmt.Errorf("css: a shadow without its color: %q", one)
		}
		lengths = append(lengths, 0, 0)
		sh.x, sh.y, sh.blur, sh.spread = lengths[0], lengths[1], max(0, lengths[2]), lengths[3]
		out = append(out, sh)
	}
	return out, nil
}
