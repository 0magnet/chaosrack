package shader

import (
	"regexp"
	"strings"
)

// GLSL 1.10 and 1.20, which ISF files are written in, let a shader name its
// own functions and variables what GLSL ES 3.00 calls its built-ins, and give
// a global a value computed from uniforms. ES 3.00 allows neither, so the
// importer renames the one and moves the other into main.

// builtinArities are the built-in functions GLSL 1.20 has, and how many
// arguments each takes (GLSL 1.20 spec, section 8).
var builtinArities = map[string][]int{
	"radians": {1}, "degrees": {1}, "sin": {1}, "cos": {1}, "tan": {1}, "asin": {1}, "acos": {1}, "atan": {1, 2},
	"pow": {2}, "exp": {1}, "log": {1}, "exp2": {1}, "log2": {1}, "sqrt": {1}, "inversesqrt": {1},
	"abs": {1}, "sign": {1}, "floor": {1}, "ceil": {1}, "fract": {1}, "mod": {2}, "min": {2}, "max": {2},
	"clamp": {3}, "mix": {3}, "step": {2}, "smoothstep": {3},
	"length": {1}, "distance": {2}, "dot": {2}, "cross": {2}, "normalize": {1}, "faceforward": {3},
	"reflect": {2}, "refract": {3}, "matrixCompMult": {2},
	"lessThan": {2}, "lessThanEqual": {2}, "greaterThan": {2}, "greaterThanEqual": {2},
	"equal": {2}, "notEqual": {2}, "any": {1}, "all": {1}, "not": {1},
}

// es3Names are names GLSL ES 3.00 takes that GLSL 1.20 leaves free: its
// newer built-in functions and the words it reserves (GLSL ES 3.00 spec,
// sections 3.7 and 8).
var es3Names = map[string]bool{
	"round": true, "roundEven": true, "trunc": true, "sinh": true, "cosh": true, "tanh": true,
	"asinh": true, "acosh": true, "atanh": true, "isnan": true, "isinf": true, "modf": true,
	"inverse": true, "transpose": true, "determinant": true, "outerProduct": true,
	"texture": true, "textureProj": true, "textureLod": true, "textureSize": true, "texelFetch": true,
	"textureOffset": true, "textureGrad": true, "textureProjLod": true,
	"floatBitsToInt": true, "floatBitsToUint": true, "intBitsToFloat": true, "uintBitsToFloat": true,
	"packHalf2x16": true, "unpackHalf2x16": true, "packUnorm2x16": true, "unpackUnorm2x16": true,
	"packSnorm2x16": true, "unpackSnorm2x16": true,
	"smooth": true, "flat": true, "centroid": true, "layout": true, "sample": true, "input": true,
	"output": true, "filter": true, "common": true, "active": true, "partition": true, "resource": true,
	"half": true, "fixed": true, "long": true, "short": true, "union": true, "uint": true,
}

// UniformName is the uniform a control named name is declared as: name,
// or rack_name where GLSL ES 3.00 has a built-in of that name.
func UniformName(name string) string {
	if es3Names[name] || builtinArities[name] != nil {
		return "rack_" + name
	}
	return name
}

var (
	glslType = `(?:void|bool|int|uint|float|[biu]?vec[234]|mat[234](?:x[234])?|sampler2D(?:Rect)?)`
	// declared finds a function or a variable of a type: its name, and
	// whether a "(" follows it.
	declared = regexp.MustCompile(`\b` + glslType + `\s+(?:(?:highp|mediump|lowp)\s+)?([A-Za-z_]\w*)\s*(\()?`)
	wordRE   = regexp.MustCompile(`\b[A-Za-z_]\w*\b`)
)

// glsl1Names renames what body and its inputs call by GLSL ES 3.00's names.
// A function named as a GLSL 1.20 built-in is renamed only at the calls with
// its own count of arguments, so the built-in's calls stay as they are.
func glsl1Names(body string, inputs []string) string {
	vars := map[string]bool{}
	funcs := map[string]map[int]bool{}
	for _, n := range inputs {
		vars[n] = true
	}
	for _, m := range declared.FindAllStringSubmatchIndex(body, -1) {
		name := body[m[2]:m[3]]
		if m[4] < 0 {
			vars[name] = true
			continue
		}
		if funcs[name] == nil {
			funcs[name] = map[int]bool{}
		}
		funcs[name][argCount(body, m[4])] = true
	}
	var b strings.Builder
	last := 0
	for _, m := range wordRE.FindAllStringIndex(body, -1) {
		w := body[m[0]:m[1]]
		if !es3Names[w] && builtinArities[w] == nil {
			continue
		}
		call := strings.IndexByte(strings.TrimLeft(body[m[1]:], " \t\r\n"), '(') == 0
		rename := false
		switch {
		case call && funcs[w] != nil:
			n := argCount(body, m[1]+strings.IndexByte(body[m[1]:], '('))
			rename = funcs[w][n] && (es3Names[w] || !arityOf(w, n))
		case !call && vars[w]:
			rename = true
		}
		if rename {
			b.WriteString(body[last:m[0]])
			b.WriteString("rack_" + w)
			last = m[1]
		}
	}
	b.WriteString(body[last:])
	return b.String()
}

// arityOf reports whether the GLSL 1.20 built-in name takes n arguments.
func arityOf(name string, n int) bool {
	for _, a := range builtinArities[name] {
		if a == n {
			return true
		}
	}
	return false
}

// argCount is how many arguments the parenthesis at open holds.
func argCount(s string, open int) int {
	depth, n, some := 0, 1, false
	for i := open; i < len(s); i++ {
		switch c := s[i]; c {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
			if depth == 0 {
				if !some {
					return 0
				}
				return n
			}
		case ',':
			if depth == 1 {
				n++
			}
		case ' ', '\t', '\r', '\n':
		default:
			if depth == 1 && !strings.HasPrefix(s[i:], "void") {
				some = true
			}
		}
	}
	return n
}

// globalInit is a global declared with a value, which ends at its ";".
var globalInit = regexp.MustCompile(`^(?:(?:highp|mediump|lowp)\s+)?` + glslType + `\s+([A-Za-z_]\w*)\s*=`)

// mainOpen finds main's opening brace.
var mainOpen = regexp.MustCompile(`\bvoid\s+main\s*\(\s*(?:void\s*)?\)\s*\{`)

// glsl1Globals moves the values given to globals outside main to main's
// first line, where a uniform may be read. Lines keep their numbers: each
// value is blanked where it was, and the assignments join main's first line.
func glsl1Globals(body string) string { return glsl1GlobalsIn(body, mainOpen) }

// glsl1GlobalsIn is glsl1Globals moving the values to the first line of
// the function open finds the brace of.
func glsl1GlobalsIn(body string, open *regexp.Regexp) string {
	src := []byte(body)
	var moved []string
	depth, i := 0, 0
	for i < len(src) {
		switch {
		case hasAt(src, i, "//"):
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		case hasAt(src, i, "/*"):
			end := strings.Index(string(src[i+2:]), "*/")
			if end < 0 {
				return body
			}
			i += end + 4
			continue
		case src[i] == '#':
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		case src[i] == '{':
			depth++
		case src[i] == '}':
			depth--
		case depth == 0 && (i == 0 || !isWord(src[i-1])):
			m := globalInit.FindSubmatchIndex(src[i:])
			if m == nil || hasConstBefore(src, i) {
				break
			}
			eq := i + m[1] - 1
			end := eq
			for end < len(src) && src[end] != ';' {
				end++
			}
			if end == len(src) {
				return body
			}
			name := string(src[i+m[2] : i+m[3]])
			value := strings.Join(strings.Fields(string(src[eq+1:end])), " ")
			moved = append(moved, name+" = "+value+";")
			for k := eq; k < end; k++ {
				if src[k] != '\n' {
					src[k] = ' '
				}
			}
			i = end
			continue
		}
		i++
	}
	if len(moved) == 0 {
		return body
	}
	out := string(src)
	m := open.FindStringIndex(out)
	if m == nil {
		return body
	}
	return out[:m[1]] + " " + strings.Join(moved, " ") + out[m[1]:]
}

func hasAt(b []byte, i int, s string) bool {
	return strings.HasPrefix(string(b[i:min(i+len(s), len(b))]), s)
}

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// hasConstBefore reports whether a const, uniform or the like qualifies the
// declaration at i, on its own line.
func hasConstBefore(b []byte, i int) bool {
	j := i
	for j > 0 && b[j-1] != '\n' && b[j-1] != ';' && b[j-1] != '}' {
		j--
	}
	for _, q := range strings.Fields(string(b[j:i])) {
		switch q {
		case "const", "uniform", "in", "out", "attribute", "varying":
			return true
		}
	}
	return false
}

// GLSL 1.20 turns an int into a float where an expression needs one
// (GLSL 1.20 spec, section 4.1.10), and GLSL ES 3.00 does not. glsl1Casts
// writes the float itself where that is certain from the text: an int
// literal beside a name only ever declared float, given to a float, or
// returned from a function that returns one, and an int(...) compared with
// such a name.

var (
	// typedName is a declaration: its type, its name, and whether a "("
	// follows it.
	typedName = regexp.MustCompile(`\b(` + glslType + `)\s+(?:(?:highp|mediump|lowp)\s+)?([A-Za-z_]\w*)\s*(\()?`)
	// nameIntOp is a name, an operator and an int literal.
	nameIntOp = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*([<>]=?|[=!]=|[-+*/])\s*(\d+)\b`)
	// intNameOp is an int literal, an operator and a name.
	intNameOp = regexp.MustCompile(`\b(\d+)\s*([<>]=?|[=!]=|[-+*/])\s*([A-Za-z_]\w*)\b`)
	// floatInit is a float given an int literal.
	floatInit = regexp.MustCompile(`(\bfloat\s+[A-Za-z_]\w*\s*=\s*-?\s*)(\d+)(\s*;)`)
	// floatFunc is the start of a function returning a float.
	floatFunc = regexp.MustCompile(`\bfloat\s+[A-Za-z_]\w*\s*\([^)]*\)\s*\{`)
	// intReturn is a return of an int literal.
	intReturn = regexp.MustCompile(`\breturn(\s+-?\s*)(\d+)(\s*;)`)
	// intCallOp is int(, ending a comparison with a name after it.
	intCallOp = regexp.MustCompile(`\bint\s*\(`)
)

// glsl1Casts writes the conversions GLSL 1.20 makes of itself. floatInputs
// are the inputs of type float, which are float uniforms.
func glsl1Casts(body string, floatInputs []string) string {
	floats := map[string]bool{}
	others := map[string]bool{}
	for _, n := range floatInputs {
		floats[n] = true
	}
	for _, m := range typedName.FindAllStringSubmatch(body, -1) {
		if m[3] != "" {
			continue
		}
		if m[1] == "float" {
			floats[m[2]] = true
		} else {
			others[m[2]] = true
		}
	}
	for n := range others {
		delete(floats, n)
	}
	body = floatInit.ReplaceAllString(body, "${1}${2}.0${3}")
	body = floatReturns(body)
	body = literalCasts(body, floats)
	return intCallCasts(body, floats)
}

// floatReturns gives a float function's int returns their ".0".
func floatReturns(body string) string {
	var b strings.Builder
	last := 0
	for _, m := range floatFunc.FindAllStringIndex(body, -1) {
		if m[0] < last {
			continue
		}
		end := blockEnd(body, m[1]-1)
		b.WriteString(body[last:m[1]])
		b.WriteString(intReturn.ReplaceAllString(body[m[1]:end], "return${1}${2}.0${3}"))
		last = end
	}
	b.WriteString(body[last:])
	return b.String()
}

// blockEnd is where the block whose "{" is at open ends, after its "}".
func blockEnd(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(s)
}

// literalCasts writes ".0" after an int literal that is a whole operand
// of an operator whose other operand is a float name.
func literalCasts(body string, floats map[string]bool) string {
	at := map[int]bool{} // the ends of the literals to cast
	for _, m := range nameIntOp.FindAllStringSubmatchIndex(body, -1) {
		name, op := body[m[2]:m[3]], body[m[4]:m[5]]
		if floats[name] && nameAlone(body, m[2], m[3]) && intAlone(body, m[6], m[7]) && operandEnds(body, m[7], op) {
			at[m[7]] = true
		}
	}
	for _, m := range intNameOp.FindAllStringSubmatchIndex(body, -1) {
		name := body[m[6]:m[7]]
		if floats[name] && nameAlone(body, m[6], m[7]) && intAlone(body, m[2], m[3]) && operandStarts(body, m[2]) {
			at[m[3]] = true
		}
	}
	if len(at) == 0 {
		return body
	}
	var b strings.Builder
	for i := range len(body) {
		if at[i] {
			b.WriteString(".0")
		}
		b.WriteByte(body[i])
	}
	if at[len(body)] {
		b.WriteString(".0")
	}
	return b.String()
}

// nameAlone reports whether the name at s[i:j] is a whole value: not a
// field, a call or an element.
func nameAlone(s string, i, j int) bool {
	if i > 0 && s[i-1] == '.' {
		return false
	}
	k := skipSpace(s, j)
	return k == len(s) || (s[k] != '.' && s[k] != '(' && s[k] != '[')
}

// intAlone reports whether s[i:j] is a whole int literal, not part of a
// float, a hex number or a uint.
func intAlone(s string, i, j int) bool {
	if i > 0 && (s[i-1] == '.' || isWord(s[i-1])) {
		return false
	}
	return j == len(s) || (s[j] != '.' && !isWord(s[j]))
}

// operandEnds reports whether what follows position i ends the operand of
// op: nothing binding tighter comes after the literal.
func operandEnds(s string, i int, op string) bool {
	k := skipSpace(s, i)
	if k == len(s) {
		return false
	}
	c := s[k]
	if strings.IndexByte(");,?:&|]", c) >= 0 {
		return true
	}
	switch op {
	case "+", "-":
		return strings.IndexByte("<>=!+-", c) >= 0
	case "*", "/":
		return strings.IndexByte("<>=!+-*/", c) >= 0
	}
	return false
}

// operandStarts reports whether the literal at i starts an expression.
func operandStarts(s string, i int) bool {
	k := i
	for k > 0 && (s[k-1] == ' ' || s[k-1] == '\t') {
		k--
	}
	if k == 0 {
		return false
	}
	if strings.IndexByte("(,=?:&|!", s[k-1]) >= 0 {
		return true
	}
	return strings.HasSuffix(s[:k], "return")
}

func skipSpace(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

// intCallCasts makes int(...) a float where it is compared with a float
// name: int(x) == name becomes float(int(x)) == name.
func intCallCasts(body string, floats map[string]bool) string {
	var b strings.Builder
	last := 0
	for _, m := range intCallOp.FindAllStringIndex(body, -1) {
		if m[0] < last || (m[0] > 0 && body[m[0]-1] == '.') {
			continue
		}
		end := parenEnd(body, m[1]-1)
		k := skipSpace(body, end)
		op := ""
		for _, o := range []string{"==", "!=", "<=", ">=", "<", ">"} {
			if strings.HasPrefix(body[k:], o) {
				op = o
				break
			}
		}
		if op == "" {
			continue
		}
		n := skipSpace(body, k+len(op))
		w := wordRE.FindStringIndex(body[n:])
		if len(w) == 0 || w[0] != 0 || !floats[body[n:n+w[1]]] || !nameAlone(body, n, n+w[1]) {
			continue
		}
		b.WriteString(body[last:m[0]])
		b.WriteString("float(" + body[m[0]:end] + ")")
		last = end
	}
	b.WriteString(body[last:])
	return b.String()
}

// parenEnd is where the parenthesis at open closes, after the ")".
func parenEnd(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(s)
}
