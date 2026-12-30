// Package fieldcode compiles the equations of a flow or a map, as the rack writes
// them, for many settings to be run at once: here side by side, or on a graphics
// card. Beside the equations go their derivatives along a small difference, so
// that a run says how fast two neighbors part.
package fieldcode

import (
	"fmt"
	"math"

	"github.com/0magnet/chaosrack/pkg/equation"
)

// Operation is what a Line of a Code does.
type Operation uint8

// The operations of a Line, on its From.
const (
	OpNumber     Operation = iota // its Number
	OpParam                       // the parameter in its Place
	OpState                       // the coordinate in its Place
	OpDifference                  // the difference's coordinate in its Place
	OpAdd
	OpSubtract
	OpMultiply
	OpDivide
	OpPower
	OpMax
	OpMin
	OpNegate
	OpSine
	OpCosine
	OpTangent
	OpArcSine
	OpArcCosine
	OpArcTangent
	OpExponential
	OpLogarithm
	OpRoot
	OpAbsolute
	OpSign
	OpSineHyperbolic
	OpCosineHyperbolic
	OpTangentHyperbolic
	OpFloor
	OpGreater // the third where the first is more than the second, or the fourth
)

// Line is one step of a Code, from the results of lines before it.
type Line struct {
	Op     Operation
	From   [4]int
	Place  int
	Number float64
}

// Dimensions is how many coordinates there is room for.
const Dimensions = 4

// Code is a system's equations and their derivatives as lines without a branch.
type Code struct {
	Lines []Line
	// Params are the names of the parameters, by their Place.
	Params []string
	// Next are the lines that say each coordinate's rate, or where a map goes, and
	// Parts those of the difference's. All are there, some a 0.
	Next, Parts [Dimensions]int
}

// Compile is the code of equations in the parameters named, with differences if
// they are wanted. An equation that names the time is refused.
func Compile(equations [Dimensions]string, params []string, differences bool) (*Code, error) {
	b := &builder{code: &Code{Params: params}, known: map[Line]int{}}
	for i, text := range equations {
		e, err := equation.ParseExpr(text)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", text, err)
		}
		places := make([]int, len(e.Params))
		for k, name := range e.Params {
			if places[k] = placeOf(params, name); places[k] < 0 {
				return nil, fmt.Errorf("%q: no parameter %q", text, name)
			}
		}
		if err := b.compile(e.Steps(), places, differences); err != nil {
			return nil, fmt.Errorf("%q: %w", text, err)
		}
		at := pair{b.number(0), b.number(0)}
		if len(b.stack) == 1 {
			at = b.stack[0]
		}
		b.code.Next[i], b.code.Parts[i] = at.value, at.part
		b.stack = b.stack[:0]
	}
	return b.code, nil
}

func placeOf(names []string, name string) int {
	for i, n := range names {
		if n == name {
			return i
		}
	}
	return -1
}

// pair is a value and its derivative along the difference, by their lines.
type pair struct{ value, part int }

type builder struct {
	code  *Code
	known map[Line]int // lines there already
	stack []pair
}

func (b *builder) line(l Line) int {
	if at, ok := b.known[l]; ok {
		return at
	}
	b.code.Lines = append(b.code.Lines, l)
	b.known[l] = len(b.code.Lines) - 1
	return len(b.code.Lines) - 1
}

func (b *builder) number(v float64) int { return b.line(Line{Op: OpNumber, Number: v}) }

// is reports whether line at is the number v.
func (b *builder) is(at int, v float64) bool {
	l := b.code.Lines[at]
	return l.Op == OpNumber && l.Number == v
}

// two is a line of two others, or a shorter way to the same.
func (b *builder) two(op Operation, x, y int) int {
	lx, ly := b.code.Lines[x], b.code.Lines[y]
	if lx.Op == OpNumber && ly.Op == OpNumber {
		return b.number(apply(op, lx.Number, ly.Number, 0, 0))
	}
	switch {
	case op == OpAdd && b.is(x, 0), op == OpMultiply && b.is(x, 1):
		return y
	case (op == OpAdd || op == OpSubtract) && b.is(y, 0), (op == OpMultiply || op == OpDivide) && b.is(y, 1):
		return x
	case op == OpSubtract && b.is(x, 0):
		return b.one(OpNegate, y)
	case op == OpMultiply && (b.is(x, 0) || b.is(y, 0)), op == OpDivide && b.is(x, 0):
		return b.number(0)
	}
	return b.line(Line{Op: op, From: [4]int{x, y}})
}

func (b *builder) one(op Operation, x int) int {
	if l := b.code.Lines[x]; l.Op == OpNumber {
		return b.number(apply(op, l.Number, 0, 0, 0))
	}
	return b.line(Line{Op: op, From: [4]int{x}})
}

func (b *builder) add(x, y int) int      { return b.two(OpAdd, x, y) }
func (b *builder) subtract(x, y int) int { return b.two(OpSubtract, x, y) }
func (b *builder) multiply(x, y int) int { return b.two(OpMultiply, x, y) }
func (b *builder) divide(x, y int) int   { return b.two(OpDivide, x, y) }

func (b *builder) compile(steps []equation.Step, places []int, differences bool) error {
	take := func() pair {
		top := b.stack[len(b.stack)-1]
		b.stack = b.stack[:len(b.stack)-1]
		return top
	}
	give := func(p pair) { b.stack = append(b.stack, p) }
	zero := b.number(0)
	for _, s := range steps {
		switch s.Kind {
		case equation.StepNumber:
			give(pair{b.number(s.Number), zero})
		case equation.StepParam:
			give(pair{b.line(Line{Op: OpParam, Place: places[s.Place]}), zero})
		case equation.StepVariable:
			if s.Place >= Dimensions {
				return fmt.Errorf("it goes by the time")
			}
			p := pair{b.line(Line{Op: OpState, Place: s.Place}), zero}
			if differences {
				p.part = b.line(Line{Op: OpDifference, Place: s.Place})
			}
			give(p)
		case equation.StepNegate:
			p := take()
			give(pair{b.one(OpNegate, p.value), b.one(OpNegate, p.part)})
		case equation.StepOperator:
			y := take()
			give(b.operate(s.Name, take(), y))
		case equation.StepFunction:
			p := take()
			for range s.Arguments - 1 {
				p = b.larger(s.Name, take(), p)
			}
			if s.Name != "max" && s.Name != "min" {
				p = b.function(s.Name, p)
			}
			give(p)
		}
	}
	return nil
}

// operate is x and y under one of the operators.
func (b *builder) operate(name string, x, y pair) pair {
	switch name {
	case "+":
		return pair{b.add(x.value, y.value), b.add(x.part, y.part)}
	case "-":
		return pair{b.subtract(x.value, y.value), b.subtract(x.part, y.part)}
	case "*":
		return pair{b.multiply(x.value, y.value), b.add(b.multiply(x.part, y.value), b.multiply(x.value, y.part))}
	case "/":
		value := b.divide(x.value, y.value)
		return pair{value, b.divide(b.subtract(x.part, b.multiply(value, y.part)), y.value)}
	}
	return b.power(x, y)
}

// powerMost is the largest whole power that is multiplied out, which a graphics
// card needs: it has none of a number below 0.
const powerMost = 8

func (b *builder) power(x, y pair) pair {
	if l := b.code.Lines[y.value]; l.Op == OpNumber {
		n := l.Number
		if n == math.Trunc(n) && math.Abs(n) <= powerMost {
			below := b.whole(x.value, math.Abs(n)-1)
			value, slope := b.multiply(below, x.value), b.multiply(b.number(math.Abs(n)), below)
			switch {
			case n == 0:
				value, slope = b.number(1), b.number(0)
			case n < 0:
				slope = b.one(OpNegate, b.divide(slope, b.multiply(value, value)))
				value = b.divide(b.number(1), value)
			}
			return pair{value, b.multiply(slope, x.part)}
		}
		slope := b.multiply(b.number(n), b.two(OpPower, x.value, b.number(n-1)))
		return pair{b.two(OpPower, x.value, y.value), b.multiply(slope, x.part)}
	}
	value := b.two(OpPower, x.value, y.value)
	part := b.divide(b.multiply(y.value, x.part), x.value)
	if !b.is(y.part, 0) {
		part = b.add(part, b.multiply(y.part, b.one(OpLogarithm, x.value)))
	}
	return pair{value, b.multiply(value, part)}
}

// whole is x n times over multiplied, 1 for none.
func (b *builder) whole(x int, n float64) int {
	out := b.number(1)
	for ; n >= 1; n-- {
		out = b.multiply(out, x)
	}
	return out
}

// larger is the more of x and y, or the less under min.
func (b *builder) larger(name string, x, y pair) pair {
	op, first, second := OpMax, x, y
	if name == "min" {
		op, first, second = OpMin, y, x
	}
	value := b.two(op, x.value, y.value)
	if b.is(x.part, 0) && b.is(y.part, 0) {
		return pair{value, x.part}
	}
	return pair{value, b.line(Line{Op: OpGreater, From: [4]int{x.value, y.value, first.part, second.part}})}
}

func (b *builder) function(name string, x pair) pair {
	v := x.value
	one := b.number(1)
	var value, slope int
	switch name {
	case "sin":
		value, slope = b.one(OpSine, v), b.one(OpCosine, v)
	case "cos":
		value, slope = b.one(OpCosine, v), b.one(OpNegate, b.one(OpSine, v))
	case "tan":
		value = b.one(OpTangent, v)
		slope = b.add(one, b.multiply(value, value))
	case "asin", "acos":
		value, slope = b.one(OpArcSine, v), b.divide(one, b.one(OpRoot, b.subtract(one, b.multiply(v, v))))
		if name == "acos" {
			value, slope = b.one(OpArcCosine, v), b.one(OpNegate, slope)
		}
	case "atan":
		value, slope = b.one(OpArcTangent, v), b.divide(one, b.add(one, b.multiply(v, v)))
	case "exp":
		value = b.one(OpExponential, v)
		slope = value
	case "log":
		value, slope = b.one(OpLogarithm, v), b.divide(one, v)
	case "sqrt":
		value = b.one(OpRoot, v)
		slope = b.divide(b.number(0.5), value)
	case "abs":
		value, slope = b.one(OpAbsolute, v), b.one(OpSign, v)
	case "sinh":
		value, slope = b.one(OpSineHyperbolic, v), b.one(OpCosineHyperbolic, v)
	case "cosh":
		value, slope = b.one(OpCosineHyperbolic, v), b.one(OpSineHyperbolic, v)
	case "tanh":
		value = b.one(OpTangentHyperbolic, v)
		slope = b.subtract(one, b.multiply(value, value))
	case "sign":
		value, slope = b.one(OpSign, v), b.number(0)
	default: // floor
		value, slope = b.one(OpFloor, v), b.number(0)
	}
	return pair{value, b.multiply(slope, x.part)}
}

// apply is op of numbers.
func apply(op Operation, x, y, a, b float64) float64 {
	switch op {
	case OpAdd:
		return x + y
	case OpSubtract:
		return x - y
	case OpMultiply:
		return x * y
	case OpDivide:
		return x / y
	case OpPower:
		return math.Pow(x, y)
	case OpMax:
		return max(x, y)
	case OpMin:
		return min(x, y)
	case OpNegate:
		return -x
	case OpSine:
		return math.Sin(x)
	case OpCosine:
		return math.Cos(x)
	case OpTangent:
		return math.Tan(x)
	case OpArcSine:
		return math.Asin(x)
	case OpArcCosine:
		return math.Acos(x)
	case OpArcTangent:
		return math.Atan(x)
	case OpExponential:
		return math.Exp(x)
	case OpLogarithm:
		return math.Log(x)
	case OpRoot:
		return math.Sqrt(x)
	case OpAbsolute:
		return math.Abs(x)
	case OpSign:
		switch {
		case x > 0:
			return 1
		case x < 0:
			return -1
		}
		return 0
	case OpSineHyperbolic:
		return math.Sinh(x)
	case OpCosineHyperbolic:
		return math.Cosh(x)
	case OpTangentHyperbolic:
		return math.Tanh(x)
	case OpFloor:
		return math.Floor(x)
	case OpGreater:
		if x > y {
			return a
		}
		return b
	}
	return 0
}

// Moves reports whether the code has an equation for a coordinate.
func (c *Code) Moves(coordinate int) bool {
	l := c.Lines[c.Next[coordinate]]
	return l.Op != OpNumber || l.Number != 0
}
