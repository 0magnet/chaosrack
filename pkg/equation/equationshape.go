package equation

import "errors"

// The shape flavor of the Custom equations: x, y and z in terms of u and v.
// Only here are u and v variables. In every other flavor they are free
// parameters, as any name is.

// shapeVars is how many of the variables a shape's expression reads: u and v
// stand in the first two places of Eval's.
const shapeVars = 2

// ParseShape compiles one coordinate of a shape. The other flavors' variables
// are refused by name rather than read as zero.
func ParseShape(s string) (*Expr, error) {
	e, err := ParseExpr(s)
	if err != nil {
		return nil, err
	}
	for slot, name := range []string{"x", "y", "z", "w", "t"} {
		if e.usesVar(slot) {
			return nil, errors.New("no " + name + " in a shape, use u and v")
		}
	}
	var params []string
	place := map[int]int{}
	for i, p := range e.Params {
		if p != "u" && p != "v" {
			place[i] = len(params)
			params = append(params, p)
		}
	}
	for i, tk := range e.rpn {
		switch {
		case tk.kind != tkParam:
		case tk.name == "u":
			e.rpn[i] = token{kind: tkVar, vi: 0}
		case tk.name == "v":
			e.rpn[i] = token{kind: tkVar, vi: 1}
		default:
			e.rpn[i].vi = place[tk.vi]
		}
	}
	e.Params = params
	return e, nil
}

// ShapeUsesV reports whether a shape's expression reads v: the shape is a
// surface then, and a curve if none does.
func (e *Expr) ShapeUsesV() bool { return e.usesVar(1) }

// EvalShape is Eval of an expression of ParseShape's.
func (e *Expr) EvalShape(at [shapeVars]float64, paramVals, stack []float64) float64 {
	return e.Eval([5]float64{at[0], at[1]}, paramVals, stack)
}
