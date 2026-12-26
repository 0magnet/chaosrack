package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// expr is e in the script. Everything with an operator is in brackets, as the two
// languages do not order theirs alike.
func (w *scriptWriter) expr(e ast.Expr) string {
	if v, ok := w.constant(e); ok {
		return v
	}
	switch e := e.(type) {
	case *ast.Ident:
		if e.Name == "nil" {
			return "null"
		}
		return w.name(e)
	case *ast.ParenExpr:
		return w.expr(e.X)
	case *ast.SelectorExpr:
		return w.expr(e.X) + "." + e.Sel.Name
	case *ast.IndexExpr:
		return w.expr(e.X) + "[" + w.expr(e.Index) + "]"
	case *ast.SliceExpr:
		return w.slice(e)
	case *ast.UnaryExpr:
		return w.unary(e)
	case *ast.BinaryExpr:
		return w.binary(e)
	case *ast.CallExpr:
		return w.call(e)
	case *ast.CompositeLit:
		return w.composite(e)
	}
	w.fail(e, "a %T is not written", e)
	return ""
}

func (w *scriptWriter) slice(e *ast.SliceExpr) string {
	x := w.expr(e.X)
	switch {
	case e.Low == nil && e.High == nil:
		return x
	case e.Low == nil:
		return x + ".subarray(0, " + w.expr(e.High) + ")"
	case e.High == nil:
		return x + ".subarray(" + w.expr(e.Low) + ")"
	}
	return x + ".subarray(" + w.expr(e.Low) + ", " + w.expr(e.High) + ")"
}

func (w *scriptWriter) unary(e *ast.UnaryExpr) string {
	switch e.Op {
	case token.AND:
		if _, ok := w.info.TypeOf(e.X).Underlying().(*types.Struct); !ok {
			w.fail(e, "only a struct is pointed to in a script")
		}
		return w.expr(e.X)
	case token.SUB, token.NOT:
		return "(" + e.Op.String() + w.expr(e.X) + ")"
	}
	w.fail(e, "%s is not written", e.Op)
	return ""
}

func (w *scriptWriter) binary(e *ast.BinaryExpr) string {
	op := e.Op.String()
	switch e.Op {
	case token.EQL:
		op = "==="
	case token.NEQ:
		op = "!=="
	case token.QUO:
		if w.whole(e) {
			return "Math.trunc(" + w.expr(e.X) + " / " + w.expr(e.Y) + ")"
		}
	case token.ADD, token.SUB, token.MUL, token.REM, token.LSS, token.GTR, token.LEQ, token.GEQ, token.LAND, token.LOR, token.AND:
	default:
		w.fail(e, "%s is not written", e.Op)
	}
	return "(" + w.expr(e.X) + " " + op + " " + w.expr(e.Y) + ")"
}

func (w *scriptWriter) call(e *ast.CallExpr) string {
	args := make([]string, len(e.Args))
	if t := w.info.Types[e.Fun]; t.IsType() {
		return w.conversion(e, t.Type)
	}
	if id, ok := e.Fun.(*ast.Ident); ok {
		if _, ok := w.info.Uses[id].(*types.Builtin); ok {
			return w.builtin(e, id.Name)
		}
	}
	for i, a := range e.Args {
		args[i] = w.expr(a)
	}
	all := strings.Join(args, ", ")
	if sel, ok := e.Fun.(*ast.SelectorExpr); ok {
		if fn := w.info.Uses[sel.Sel]; fn.Pkg() != w.pkg {
			name, known := scriptMath[sel.Sel.Name]
			if fn.Pkg().Path() != "math" || !known {
				w.fail(e, "%s.%s is not written", fn.Pkg().Path(), sel.Sel.Name)
			}
			return "Math." + name + "(" + all + ")"
		}
	}
	return w.expr(e.Fun) + "(" + all + ")"
}

// conversion is a number as another type.
func (w *scriptWriter) conversion(e *ast.CallExpr, to types.Type) string {
	x := w.expr(e.Args[0])
	b, ok := to.Underlying().(*types.Basic)
	switch {
	case !ok || b.Info()&types.IsNumeric == 0:
		w.fail(e, "a conversion to %s is not written", to)
	case b.Kind() == types.Float32:
		return "Math.fround(" + x + ")"
	case b.Info()&types.IsInteger != 0 && !w.whole(e.Args[0]):
		return "Math.trunc(" + x + ")"
	}
	return x
}

func (w *scriptWriter) builtin(e *ast.CallExpr, name string) string {
	if name == "make" {
		s, ok := w.info.TypeOf(e.Args[0]).Underlying().(*types.Slice)
		if !ok || len(e.Args) != 2 {
			w.fail(e, "make is of a slice, with its length")
		}
		return w.many(e, s.Elem(), w.expr(e.Args[1]))
	}
	var args []string
	for _, a := range e.Args {
		args = append(args, w.expr(a))
	}
	switch name {
	case "min", "max":
		return "Math." + name + "(" + strings.Join(args, ", ") + ")"
	case "len":
		return args[0] + ".length"
	case "clear":
		return args[0] + ".fill(0)"
	case "copy":
		return "copy(" + strings.Join(args, ", ") + ")"
	}
	w.fail(e, "%s is not written", name)
	return ""
}

func (w *scriptWriter) composite(e *ast.CompositeLit) string {
	t := w.info.TypeOf(e)
	switch u := t.Underlying().(type) {
	case *types.Struct:
		made := "new " + w.typeName(e, t) + "()"
		if len(e.Elts) == 0 {
			return made
		}
		var fields []string
		for _, el := range e.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				w.fail(el, "a struct's fields are written with their names")
			}
			fields = append(fields, kv.Key.(*ast.Ident).Name+": "+w.expr(kv.Value)) //nolint:errcheck // a struct's key is a name
		}
		return "Object.assign(" + made + ", { " + strings.Join(fields, ", ") + " })"
	case *types.Array:
		numbers := scriptNumbers(u.Elem())
		if numbers == "" || int64(len(e.Elts)) != u.Len() {
			w.fail(e, "an array is written whole, and of numbers")
		}
		var values []string
		for _, el := range e.Elts {
			values = append(values, w.expr(el))
		}
		return "new " + numbers + "([" + strings.Join(values, ", ") + "])"
	}
	w.fail(e, "a literal of %s is not written", t)
	return ""
}
