package shader

import (
	"regexp"
	"strings"
)

// SSF scenes are written for desktop GLSL, which turns an int into a float
// where an expression needs one (GLSL 4.60 spec, section 4.1.10); GLSL ES
// 3.00 does not. ssfCasts writes those conversions where the types around
// an int show it: an int beside a float operand, or given to a function
// that takes only floats there.

// glslToken is a word, a number, an operator or what lies between them,
// and where it starts.
type glslToken struct {
	kind byte // 'w' word, 'n' number, 'p' punctuation, ' ' space or comment
	text string
	pos  int
}

// glslTokens splits src into tokens whose texts join back into src.
func glslTokens(src string) []glslToken {
	var out []glslToken
	i := 0
	for i < len(src) {
		c := src[i]
		j := i + 1
		kind := byte('p')
		switch {
		case c == '/' && j < len(src) && src[j] == '/':
			for j < len(src) && src[j] != '\n' {
				j++
			}
			kind = ' '
		case c == '/' && j < len(src) && src[j] == '*':
			end := strings.Index(src[j+1:], "*/")
			j = len(src)
			if end >= 0 {
				j = i + 2 + end + 2
			}
			kind = ' '
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			for j < len(src) && strings.IndexByte(" \t\n\r", src[j]) >= 0 {
				j++
			}
			kind = ' '
		case isWord(c) && (c < '0' || c > '9'):
			for j < len(src) && isWord(src[j]) {
				j++
			}
			kind = 'w'
		case (c >= '0' && c <= '9') || (c == '.' && j < len(src) && src[j] >= '0' && src[j] <= '9'):
			for j < len(src) && (isWord(src[j]) || src[j] == '.' ||
				((src[j] == '+' || src[j] == '-') && (src[j-1] == 'e' || src[j-1] == 'E') && !strings.HasPrefix(strings.ToLower(src[i:j]), "0x"))) {
				j++
			}
			kind = 'n'
		case strings.IndexByte("+-*/<>=!&|^%", c) >= 0:
			for j < len(src) && glslOps[src[i:j+1]] {
				j++
			}
		}
		out = append(out, glslToken{kind, src[i:j], i})
		i = j
	}
	return out
}

// glslOps are the operators longer than one character.
var glslOps = map[string]bool{
	"+=": true, "-=": true, "*=": true, "/=": true, "%=": true, "==": true, "!=": true,
	"<=": true, ">=": true, "&&": true, "||": true, "^^": true, "<<": true, ">>": true,
	"++": true, "--": true, "&=": true, "|=": true, "^=": true, "<<=": true, ">>=": true,
}

// glslPrecedence is how tightly a binary operator binds, 0 for one this
// pass leaves alone.
func glslPrecedence(op string) int {
	switch op {
	case "*", "/":
		return 5
	case "+", "-":
		return 4
	case "<", ">", "<=", ">=":
		return 3
	case "==", "!=":
		return 2
	case "=", "+=", "-=", "*=", "/=":
		return 1
	}
	return 0
}

// glslKeywords are words a "(" may follow that are not calls.
var glslKeywords = map[string]bool{"return": true, "if": true, "while": true, "for": true, "switch": true, "else": true, "do": true, "case": true}

// numberInt reports whether a number token is a plain decimal int.
func numberInt(s string) bool {
	if s == "" {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// numberFloat reports whether a number token is a float literal.
func numberFloat(s string) bool {
	l := strings.ToLower(s)
	return !strings.HasPrefix(l, "0x") && strings.ContainsAny(l, ".e")
}

// glslFloatOnly are the built-in functions that take floats only.
var glslFloatOnly = map[string]bool{
	"pow": true, "mod": true, "step": true, "smoothstep": true, "mix": true, "sin": true,
	"cos": true, "tan": true, "asin": true, "acos": true, "atan": true, "sinh": true,
	"cosh": true, "tanh": true, "exp": true, "log": true, "exp2": true, "log2": true,
	"sqrt": true, "inversesqrt": true, "fract": true, "floor": true, "ceil": true,
	"trunc": true, "round": true, "radians": true, "degrees": true, "distance": true,
	"length": true, "dot": true, "normalize": true, "reflect": true, "refract": true,
	"faceforward": true, "cross": true, "float": true, "vec2": true, "vec3": true,
	"vec4": true, "mat2": true, "mat3": true, "mat4": true,
}

// glslGeneric are the built-ins with int forms too, a float where an
// argument is.
var glslGeneric = map[string]bool{"min": true, "max": true, "clamp": true, "abs": true, "sign": true}

// glslDecl is where a name is declared, and whether as a float, vector or
// matrix, or as an int.
type glslDecl struct {
	pos          int
	floaty, inty bool
}

// glslTypes are what ssfCasts knows of a body's names.
type glslTypes struct {
	decls map[string][]glslDecl // the body's declarations, in order
	known map[string]bool       // floats the scene is given
	funcs map[string]bool       // functions returning a float, vector or matrix
	// params are each function's overloads, as whether each argument is
	// a float, vector or matrix.
	params map[string][][]bool
}

var (
	// typedDecl is a declaration, a function's or a variable's, by its type.
	typedDecl = regexp.MustCompile(`\b(float|int|uint|bool|[biu]?vec[234]|mat[234](?:x[234])?|sampler\w+|void)\s+(?:(?:highp|mediump|lowp)\s+)?([A-Za-z_]\w*)\s*(\()?`)
	// floatDefine is a #define of a name, with its substitution.
	floatDefine = regexp.MustCompile(`(?m)^[ \t]*#define[ \t]+([A-Za-z_]\w*)[ \t]+([^\n]*)`)
)

// floatType reports whether the GLSL type ty is a float, vector or matrix.
func floatType(ty string) bool {
	return ty == "float" || strings.HasPrefix(ty, "vec") || strings.HasPrefix(ty, "mat")
}

// glslTypesOf reads the types of the names body and the library declare,
// with known, the floats the scene is given.
func glslTypesOf(body, library string, known []string) glslTypes {
	t := glslTypes{decls: map[string][]glslDecl{}, known: map[string]bool{}, funcs: map[string]bool{}, params: map[string][][]bool{}}
	t.decls["PASSINDEX"] = []glslDecl{{pos: -1, inty: true}} // SSF gives it as an int
	for _, n := range known {
		t.known[n] = true
	}
	for k, src := range []string{library, body} {
		for _, m := range typedDecl.FindAllStringSubmatchIndex(src, -1) {
			ty, name := src[m[2]:m[3]], src[m[4]:m[5]]
			if m[6] >= 0 {
				if floatType(ty) {
					t.funcs[name] = true
				}
				end := parenEnd(src, m[6])
				var ps []bool
				for _, a := range strings.Split(src[m[6]+1:end-1], ",") {
					if f := strings.Fields(a); len(f) > 0 {
						ty := f[0]
						for _, w := range f {
							if w != "in" && w != "out" && w != "inout" && w != "const" && w != "highp" && w != "mediump" && w != "lowp" {
								ty = w
								break
							}
						}
						ps = append(ps, floatType(ty))
					}
				}
				t.params[name] = append(t.params[name], ps)
				continue
			}
			if k == 1 {
				t.decls[name] = append(t.decls[name], glslDecl{pos: m[0], floaty: floatType(ty), inty: ty == "int"})
			}
		}
	}
	for _, m := range floatDefine.FindAllStringSubmatchIndex(body, -1) {
		v := strings.TrimSpace(body[m[4]:m[5]])
		if v == "" {
			continue
		}
		toks := glslTokens(v)
		for i := range toks {
			toks[i].pos += m[4]
		}
		if t.floatish(toks, 0, len(toks)) {
			t.decls[body[m[2]:m[3]]] = append(t.decls[body[m[2]:m[3]]], glslDecl{pos: m[0], floaty: true})
		}
	}
	return t
}

// at is what name is at pos: its last declaration before it.
func (t glslTypes) at(name string, pos int) glslDecl {
	var d glslDecl
	for _, x := range t.decls[name] {
		if x.pos < pos {
			d = x
		}
	}
	if t.known[name] && !d.inty {
		d.floaty = true
	}
	return d
}

// floatish reports whether the expression toks[a:b] holds a float: a float
// literal, a float name, or a call giving one, at its own level. One
// whose own level compares or chooses gives a bool, not a float.
func (t glslTypes) floatish(toks []glslToken, a, b int) bool {
	for i := a; i < b; i++ {
		switch toks[i].text {
		case "(", "[":
			i = groupEnd(toks, i) - 1
		case "<", ">", "<=", ">=", "==", "!=", "&&", "||", "^^", "?", ":", "!":
			return false
		}
	}
	for i := a; i < b; i++ {
		tk := toks[i]
		switch tk.kind {
		case 'n':
			if numberFloat(tk.text) {
				return true
			}
		case 'w':
			if nx := nextToken(toks, i); nx >= 0 && nx < b && toks[nx].text == "(" && !glslKeywords[tk.text] {
				end := groupEnd(toks, nx)
				if t.callFloat(tk.text, toks, nx+1, end-1) {
					return true
				}
				i = end - 1
				continue
			}
			if p := prevToken(toks, i); p >= 0 && toks[p].text == "." {
				continue
			}
			if t.at(tk.text, tk.pos).floaty {
				return true
			}
		case 'p':
			if tk.text == "(" || tk.text == "[" {
				end := groupEnd(toks, i)
				if tk.text == "(" && t.floatish(toks, i+1, end-1) {
					return true
				}
				i = end - 1
			}
		}
	}
	return false
}

// callFloat reports whether calling name with the arguments toks[a:b]
// gives a float.
func (t glslTypes) callFloat(name string, toks []glslToken, a, b int) bool {
	switch {
	case glslFloatOnly[name], t.funcs[name]:
		return true
	case glslGeneric[name]:
		return t.floatish(toks, a, b)
	}
	return false
}

// nextToken is the index of the token after i that is not space, -1 for
// none.
func nextToken(toks []glslToken, i int) int {
	for j := i + 1; j < len(toks); j++ {
		if toks[j].kind != ' ' {
			return j
		}
	}
	return -1
}

// prevToken is the index of the token before i that is not space, -1 for
// none.
func prevToken(toks []glslToken, i int) int {
	for j := i - 1; j >= 0; j-- {
		if toks[j].kind != ' ' {
			return j
		}
	}
	return -1
}

// groupEnd is the index after the bracket closing the one at open.
func groupEnd(toks []glslToken, open int) int {
	depth := 0
	for j := open; j < len(toks); j++ {
		switch toks[j].text {
		case "(", "[":
			depth++
		case ")", "]":
			depth--
			if depth == 0 {
				return j + 1
			}
		}
	}
	return len(toks)
}

// groupStart is the index of the bracket opening the one closing at shut.
func groupStart(toks []glslToken, shut int) int {
	depth := 0
	for j := shut; j >= 0; j-- {
		switch toks[j].text {
		case ")", "]":
			depth++
		case "(", "[":
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return 0
}

// atomLeft is the start of the operand ending at token i: a name with
// its fields and elements, a call, a group or a literal.
func atomLeft(toks []glslToken, i int) int {
	start := i
	for {
		switch {
		case toks[start].text == ")" || toks[start].text == "]":
			start = groupStart(toks, start)
			if p := prevToken(toks, start); p >= 0 && (toks[p].kind == 'w' && !glslKeywords[toks[p].text] || toks[p].text == ")" || toks[p].text == "]") {
				start = p
				continue
			}
		case toks[start].kind == 'w':
			if p := prevToken(toks, start); p >= 1 && toks[p].text == "." {
				if q := prevToken(toks, p); q >= 0 {
					start = q
					continue
				}
			}
		}
		if p := prevToken(toks, start); p >= 0 && (toks[p].text == "-" || toks[p].text == "+" || toks[p].text == "!") && !binaryAt(toks, p) {
			start = p
		}
		return start
	}
}

// atomRight is the index after the operand starting at token i.
func atomRight(toks []glslToken, i int) int {
	for i >= 0 && (toks[i].text == "-" || toks[i].text == "+" || toks[i].text == "!") {
		i = nextToken(toks, i)
	}
	if i < 0 {
		return len(toks)
	}
	end := i + 1
	switch {
	case toks[i].text == "(":
		end = groupEnd(toks, i)
	case toks[i].kind == 'w':
		if n := nextToken(toks, i); n >= 0 && toks[n].text == "(" {
			end = groupEnd(toks, n)
		}
	}
	for n := nextToken(toks, end-1); n >= 0 && (toks[n].text == "." || toks[n].text == "["); n = nextToken(toks, end-1) {
		if toks[n].text == "[" {
			end = groupEnd(toks, n)
			continue
		}
		m := nextToken(toks, n)
		if m < 0 || toks[m].kind != 'w' {
			break
		}
		end = m + 1
	}
	return end
}

// exprLeft is the start of the operand of an operator of precedence prec
// that ends at token i: its atoms joined by operators binding as tight or
// tighter, as they join from the left.
func exprLeft(toks []glslToken, i, prec int) int {
	start := atomLeft(toks, i)
	for {
		p := prevToken(toks, start)
		if p < 0 || toks[p].kind != 'p' || glslPrecedence(toks[p].text) < prec || !binaryAt(toks, p) {
			return start
		}
		q := prevToken(toks, p)
		if q < 0 {
			return start
		}
		start = atomLeft(toks, q)
	}
}

// exprRight is the index after the operand of an operator of precedence
// prec that starts at token i.
func exprRight(toks []glslToken, i, prec int) int {
	end := atomRight(toks, i)
	for {
		n := nextToken(toks, end-1)
		if n < 0 || toks[n].kind != 'p' || glslPrecedence(toks[n].text) <= prec {
			return end
		}
		m := nextToken(toks, n)
		if m < 0 {
			return end
		}
		end = atomRight(toks, m)
	}
}

// ssfCasts writes the conversions desktop GLSL makes of itself in body.
func ssfCasts(body string, t glslTypes) string {
	toks := glslTokens(body)
	edits := map[int]string{}
	for i, tk := range toks {
		if tk.kind == 'n' && strings.HasSuffix(strings.ToLower(tk.text), "f") && numberFloat(strings.TrimRight(tk.text, "fF")) {
			edits[i] = strings.TrimRight(tk.text, "fF")
		}
	}
	castCallArgs(toks, t, edits)
	castOperands(toks, t, edits)
	if len(edits) == 0 {
		return body
	}
	var b strings.Builder
	for i, tk := range toks {
		if e, ok := edits[i]; ok {
			b.WriteString(e)
			continue
		}
		b.WriteString(tk.text)
	}
	return b.String()
}

// castCallArgs casts an int given where the function takes only a float.
func castCallArgs(toks []glslToken, t glslTypes, edits map[int]string) {
	for i, tk := range toks {
		if tk.kind != 'w' {
			continue
		}
		open := nextToken(toks, i)
		if open < 0 || toks[open].text != "(" {
			continue
		}
		end := groupEnd(toks, open)
		args := splitArgs(toks, open+1, end-1)
		for k, a := range args {
			if t.argFloat(tk.text, k, len(args), toks, args) {
				castWhole(toks, a[0], a[1], t, edits)
			}
		}
	}
}

// castOperands casts an int beside a float operand of a binary operator.
func castOperands(toks []glslToken, t glslTypes, edits map[int]string) {
	for i, tk := range toks {
		lit := tk.kind == 'n' && numberInt(tk.text)
		name := tk.kind == 'w' && t.at(tk.text, tk.pos).inty && nameWhole(toks, i)
		// textureSize gives an ivec2, which desktop GLSL divides a float by.
		size := tk.text == "textureSize" && nameCall(toks, i)
		if !lit && !name && !size {
			continue
		}
		a, b, ok := operandBeside(toks, i, size, name)
		if !ok || !t.floatish(toks, a, b) {
			continue
		}
		switch {
		case lit:
			edits[i] = tk.text + ".0"
		case size:
			edits[i] = "vec2(textureSize"
			edits[groupEnd(toks, nextToken(toks, i))-1] = "))"
		default:
			edits[i] = "float(" + tk.text + ")"
		}
	}
}

// operandBeside is the span of the other operand of the operator token i
// binds to, the call textureSize(...) where size.
func operandBeside(toks []glslToken, i int, size, name bool) (a, b int, ok bool) {
	l, r := prevToken(toks, i), nextToken(toks, i)
	if size {
		r = nextToken(toks, groupEnd(toks, r)-1)
	}
	if l >= 0 && (toks[l].text == "-" || toks[l].text == "+") && !binaryAt(toks, l) {
		l = prevToken(toks, l) // a signed operand: the operator before the sign
	}
	lp, rp := 0, 0
	if l >= 0 && toks[l].kind == 'p' && binaryAt(toks, l) {
		lp = glslPrecedence(toks[l].text)
	}
	if r >= 0 && toks[r].kind == 'p' {
		rp = glslPrecedence(toks[r].text)
	}
	switch {
	case lp > 0 && lp >= rp:
		q := prevToken(toks, l)
		if q < 0 {
			return 0, 0, false
		}
		return exprLeft(toks, q, lp), q + 1, true
	case rp == 1 && name:
		return 0, 0, false // an int assigned to stays an int
	case rp > 0:
		q := nextToken(toks, r)
		if q < 0 {
			return 0, 0, false
		}
		return q, exprRight(toks, q, rp), true
	}
	return 0, 0, false
}

// argFloat reports whether argument k of n given to the function name
// must be a float: a built-in taking only floats, a generic one given a
// float elsewhere, or one of the scene's or SSF's whose every overload
// of n arguments takes a float there.
func (t glslTypes) argFloat(name string, k, n int, toks []glslToken, args [][2]int) bool {
	switch {
	case glslFloatOnly[name]:
		return !strings.HasPrefix(name, "vec") && !strings.HasPrefix(name, "mat") && name != "float"
	case glslGeneric[name]:
		for _, a := range args {
			if t.floatish(toks, a[0], a[1]) {
				return true
			}
		}
		return false
	}
	seen := false
	for _, ps := range t.params[name] {
		if len(ps) != n {
			continue
		}
		if !ps[k] {
			return false
		}
		seen = true
	}
	return seen
}

// binaryAt reports whether the operator at i joins two operands rather
// than signing the one after it.
func binaryAt(toks []glslToken, i int) bool {
	p := prevToken(toks, i)
	if p < 0 {
		return false
	}
	switch toks[p].kind {
	case 'w':
		return !glslKeywords[toks[p].text]
	case 'n':
		return true
	}
	return toks[p].text == ")" || toks[p].text == "]"
}

// nameWhole reports whether the name at i is a value of its own, not a
// field, a call or an element.
func nameWhole(toks []glslToken, i int) bool {
	if p := prevToken(toks, i); p >= 0 && toks[p].text == "." {
		return false
	}
	n := nextToken(toks, i)
	return n < 0 || (toks[n].text != "(" && toks[n].text != "[" && toks[n].text != ".")
}

// splitArgs are the arguments between from and to, as token ranges.
func splitArgs(toks []glslToken, from, to int) [][2]int {
	var out [][2]int
	depth, start := 0, from
	for j := from; j < to; j++ {
		switch toks[j].text {
		case "(", "[":
			depth++
		case ")", "]":
			depth--
		case ",":
			if depth == 0 {
				out = append(out, [2]int{start, j})
				start = j + 1
			}
		}
	}
	return append(out, [2]int{start, to})
}

// castWhole makes the argument toks[a:b] a float where it is a bare int
// literal, signed or not, or a bare int name.
func castWhole(toks []glslToken, a, b int, t glslTypes, edits map[int]string) {
	var idx []int
	for j := a; j < b; j++ {
		if toks[j].kind != ' ' {
			idx = append(idx, j)
		}
	}
	if len(idx) == 2 && (toks[idx[0]].text == "-" || toks[idx[0]].text == "+") {
		idx = idx[1:]
	}
	if len(idx) != 1 {
		return
	}
	j := idx[0]
	switch {
	case toks[j].kind == 'n' && numberInt(toks[j].text):
		edits[j] = toks[j].text + ".0"
	case toks[j].kind == 'w' && t.at(toks[j].text, toks[j].pos).inty:
		edits[j] = "float(" + toks[j].text + ")"
	}
}

// nameCall reports whether the name at i is called.
func nameCall(toks []glslToken, i int) bool {
	n := nextToken(toks, i)
	return n >= 0 && toks[n].text == "("
}
