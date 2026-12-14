package shader

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// BufferSize is a buffer's size for a frame of w by h, its expressions
// read with vars, the float controls by name.
func BufferSize(b Buffer, w, h int, vars map[string]float64) (int, int, error) {
	bw, err := sizeEval(b.Width, w, w, h, vars)
	if err != nil {
		return 0, 0, fmt.Errorf("buffer %s WIDTH %q: %w", b.Name, b.Width, err)
	}
	bh, err := sizeEval(b.Height, h, w, h, vars)
	if err != nil {
		return 0, 0, fmt.Errorf("buffer %s HEIGHT %q: %w", b.Name, b.Height, err)
	}
	return bw, bh, nil
}

// sizeEval reads an ISF size expression: numbers, $WIDTH, $HEIGHT and
// $control, + - * / and parentheses, max, min, floor, ceil and round.
// "" is def, the frame's width or height.
func sizeEval(expr string, def, w, h int, vars map[string]float64) (int, error) {
	if strings.TrimSpace(expr) == "" {
		return def, nil
	}
	e := sizeParser{toks: sizeTokens.FindAllString(expr, -1), w: float64(w), h: float64(h), vars: vars}
	v, err := e.sum()
	if err == nil && e.at < len(e.toks) {
		err = fmt.Errorf("unexpected %q", e.toks[e.at])
	}
	if err != nil {
		return 0, err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("not a size: %v", v)
	}
	return min(max(int(math.Round(v)), 1), 8192), nil
}

var sizeTokens = regexp.MustCompile(`\$?[A-Za-z_][A-Za-z_0-9]*|[0-9]*\.?[0-9]+(?:[eE][-+]?[0-9]+)?|[-+*/(),]`)

type sizeParser struct {
	toks []string
	at   int
	w, h float64
	vars map[string]float64
}

func (p *sizeParser) peek() string {
	if p.at < len(p.toks) {
		return p.toks[p.at]
	}
	return ""
}

func (p *sizeParser) sum() (float64, error) {
	v, err := p.product()
	for err == nil && (p.peek() == "+" || p.peek() == "-") {
		op := p.toks[p.at]
		p.at++
		var r float64
		r, err = p.product()
		if op == "+" {
			v += r
		} else {
			v -= r
		}
	}
	return v, err
}

func (p *sizeParser) product() (float64, error) {
	v, err := p.unary()
	for err == nil && (p.peek() == "*" || p.peek() == "/") {
		op := p.toks[p.at]
		p.at++
		var r float64
		r, err = p.unary()
		if op == "*" {
			v *= r
		} else {
			v /= r
		}
	}
	return v, err
}

func (p *sizeParser) unary() (float64, error) {
	if p.peek() == "-" {
		p.at++
		v, err := p.unary()
		return -v, err
	}
	return p.atom()
}

func (p *sizeParser) atom() (float64, error) {
	t := p.peek()
	if t == "" {
		return 0, fmt.Errorf("ends early")
	}
	p.at++
	switch {
	case t == "(":
		v, err := p.sum()
		if err == nil && p.peek() != ")" {
			err = fmt.Errorf("no closing )")
		}
		p.at++
		return v, err
	case t == "$WIDTH":
		return p.w, nil
	case t == "$HEIGHT":
		return p.h, nil
	case strings.HasPrefix(t, "$"):
		v, ok := p.vars[t[1:]]
		if !ok {
			return 0, fmt.Errorf("no control %s", t[1:])
		}
		return v, nil
	case t[0] == '.' || (t[0] >= '0' && t[0] <= '9'):
		return strconv.ParseFloat(t, 64)
	}
	return p.call(t)
}

func (p *sizeParser) call(fn string) (float64, error) {
	if p.peek() != "(" {
		return 0, fmt.Errorf("unknown %q", fn)
	}
	p.at++
	var args []float64
	for {
		v, err := p.sum()
		if err != nil {
			return 0, err
		}
		args = append(args, v)
		if p.peek() == "," {
			p.at++
			continue
		}
		if p.peek() != ")" {
			return 0, fmt.Errorf("no closing ) after %s", fn)
		}
		p.at++
		break
	}
	one := func(f func(float64) float64) (float64, error) {
		if len(args) != 1 {
			return 0, fmt.Errorf("%s takes one value", fn)
		}
		return f(args[0]), nil
	}
	switch fn {
	case "floor":
		return one(math.Floor)
	case "ceil":
		return one(math.Ceil)
	case "round":
		return one(math.Round)
	case "max", "min":
		if len(args) != 2 {
			return 0, fmt.Errorf("%s takes two values", fn)
		}
		if fn == "max" {
			return math.Max(args[0], args[1]), nil
		}
		return math.Min(args[0], args[1]), nil
	}
	return 0, fmt.Errorf("unknown function %s", fn)
}
