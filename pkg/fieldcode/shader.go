package fieldcode

import (
	"fmt"
	"strconv"
	"strings"
)

// shaderText is each operation in a shader, of x, y and more.
var shaderText = map[Operation]string{
	OpAdd: "%s + %s", OpSubtract: "%s - %s", OpMultiply: "%s * %s", OpDivide: "%s / %s", OpPower: "pow(%s, %s)", OpMax: "max(%s, %s)", OpMin: "min(%s, %s)",
	OpNegate: "-%s", OpSine: "sin(%s)", OpCosine: "cos(%s)", OpTangent: "tan(%s)", OpArcSine: "asin(%s)", OpArcCosine: "acos(%s)", OpArcTangent: "atan(%s)",
	OpExponential: "exp(%s)", OpLogarithm: "log(%s)", OpRoot: "sqrt(%s)", OpAbsolute: "abs(%s)", OpSign: "sign(%s)",
	OpSineHyperbolic: "sinh(%s)", OpCosineHyperbolic: "cosh(%s)", OpTangentHyperbolic: "tanh(%s)", OpFloor: "floor(%s)", OpGreater: "%s > %s ? %s : %s",
}

// Shader is the code as a function of a shader, field(v, d, f, g): the rates f of
// the state v and g of the difference d. It takes the parameters from param, an
// array of floats that the shader has.
func (c *Code) Shader() string {
	var out strings.Builder
	out.WriteString("void field(vec4 v, vec4 d, out vec4 f, out vec4 g) {\n")
	name := func(at int) string {
		switch l := c.Lines[at]; l.Op {
		case OpNumber:
			return "(" + strconv.FormatFloat(l.Number, 'e', -1, 64) + ")"
		case OpParam:
			return "param[" + strconv.Itoa(l.Place) + "]"
		case OpState:
			return "v[" + strconv.Itoa(l.Place) + "]"
		case OpDifference:
			return "d[" + strconv.Itoa(l.Place) + "]"
		}
		return "l" + strconv.Itoa(at)
	}
	for at, l := range c.Lines {
		form := shaderText[l.Op]
		if form == "" {
			continue
		}
		var from []any
		for _, k := range l.From[:strings.Count(form, "%s")] {
			from = append(from, name(k))
		}
		fmt.Fprintf(&out, "  float l%d = "+form+";\n", append([]any{at}, from...)...)
	}
	list := func(at [Dimensions]int) string {
		return "vec4(" + name(at[0]) + ", " + name(at[1]) + ", " + name(at[2]) + ", " + name(at[3]) + ")"
	}
	out.WriteString("  f = " + list(c.Next) + ";\n  g = " + list(c.Parts) + ";\n}\n")
	return out.String()
}
