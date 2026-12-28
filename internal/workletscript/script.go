package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// scriptHead is what every script begins with. copy is Go's.
const scriptHead = `// Written by internal/workletscript from the Go files of the same names. Do not edit.
"use strict";
const copy = (to, from) => { to.set(from.length > to.length ? from.subarray(0, to.length) : from); };
`

// scriptWords are JavaScript's own words, which a Go name may be.
var scriptWords = strings.Fields("arguments await case catch class copy debugger delete do enum eval export extends finally function implements in instanceof let new null private protected public static super this throw try typeof undefined void while with yield Math Array Object Float32Array Float64Array")

// scriptMath are the functions of package math that JavaScript has too.
var scriptMath = map[string]string{
	"Abs": "abs", "Ceil": "ceil", "Cos": "cos", "Exp": "exp", "Floor": "floor", "Log2": "log2", "Pow": "pow", "Sin": "sin", "Sqrt": "sqrt", "Tan": "tan",
}

// scriptWriter writes one package as a script.
type scriptWriter struct {
	lines   []string
	files   *token.FileSet
	info    *types.Info
	pkg     *types.Package
	indent  int
	methods map[types.Object][]*ast.FuncDecl
	// receiver is the name of the method being written's receiver.
	receiver types.Object
}

// scriptError is why a piece of Go cannot be written as a script.
type scriptError struct{ error }

// scriptOf is the script of the package that files are.
func scriptOf(files []string) (script string, err error) {
	w := &scriptWriter{files: token.NewFileSet(), info: &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
	}}
	var parsed []*ast.File
	for _, name := range files {
		f, err := parser.ParseFile(w.files, name, nil, 0)
		if err != nil {
			return "", err
		}
		parsed = append(parsed, f)
	}
	config := types.Config{Importer: importer.ForCompiler(w.files, "source", nil)}
	if w.pkg, err = config.Check("", w.files, parsed, w.info); err != nil {
		return "", err
	}
	defer func() {
		if r := recover(); r != nil {
			fault, known := r.(scriptError)
			if !known {
				panic(r)
			}
			script, err = "", fault.error
		}
	}()
	w.methodsFind(parsed)

	for _, f := range parsed {
		w.file(f)
	}
	return scriptHead + strings.Join(w.lines, "\n") + "\n", nil
}

// fail stops at n, which the script cannot have.
func (w *scriptWriter) fail(n ast.Node, format string, args ...any) {
	panic(scriptError{fmt.Errorf("%s: %s", w.files.Position(n.Pos()), fmt.Sprintf(format, args...))})
}

// line writes a line of the script.
func (w *scriptWriter) line(format string, args ...any) {
	w.lines = append(w.lines, strings.Repeat("  ", w.indent)+fmt.Sprintf(format, args...))
}

// within writes what body does one step further in.
func (w *scriptWriter) within(body func()) {
	w.indent++
	body()
	w.indent--
}

func (w *scriptWriter) file(f *ast.File) {
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				w.line("function %s(%s) {", w.name(d.Name), w.params(d.Type))
				w.within(func() { w.block(d.Body) })
				w.line("}")
			}
		case *ast.GenDecl:
			w.declaration(d)
		}
	}
}

// declaration writes a package's types and variables. Its constants are written
// where they are used.
func (w *scriptWriter) declaration(d *ast.GenDecl) {
	for _, s := range d.Specs {
		switch s := s.(type) {
		case *ast.TypeSpec:
			if st, ok := w.info.Defs[s.Name].Type().Underlying().(*types.Struct); ok {
				w.class(s, st)
			}
		case *ast.ValueSpec:
			if d.Tok != token.VAR {
				continue
			}
			if len(s.Names) != len(s.Values) {
				w.fail(s, "a variable needs its value beside it")
			}
			for i, n := range s.Names {
				w.line("const %s = %s;", w.name(n), w.expr(s.Values[i]))
			}
		}
	}
}

// class writes a struct and its methods, wherever in the package they are.
func (w *scriptWriter) class(s *ast.TypeSpec, st *types.Struct) {
	w.line("class %s {", w.name(s.Name))
	w.within(func() {
		w.line("constructor() {")
		w.within(func() {
			for f := range st.Fields() {
				w.line("this.%s = %s;", f.Name(), w.zero(s, f.Type()))
			}
		})
		w.line("}")
		for _, d := range w.methods[w.info.Defs[s.Name]] {
			if names := d.Recv.List[0].Names; len(names) > 0 {
				w.receiver = w.info.Defs[names[0]]
			}
			w.line("%s(%s) {", d.Name.Name, w.params(d.Type))
			w.within(func() { w.block(d.Body) })
			w.line("}")
			w.receiver = nil
		}
	})
	w.line("}")
}

// methodsFind gathers the methods of each of the package's types.
func (w *scriptWriter) methodsFind(files []*ast.File) {
	w.methods = map[types.Object][]*ast.FuncDecl{}
	for _, f := range files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil {
				continue
			}
			of := fn.Recv.List[0].Type
			pointer, ok := of.(*ast.StarExpr)
			if !ok {
				w.fail(fn, "a method of a value would copy it in Go and not in a script")
			}
			id := pointer.X.(*ast.Ident) //nolint:errcheck // a receiver's type is a name
			w.methods[w.info.Uses[id]] = append(w.methods[w.info.Uses[id]], fn)
		}
	}
}

func (w *scriptWriter) params(t *ast.FuncType) string {
	if t.Results != nil && t.Results.NumFields() > 1 {
		w.fail(t, "a function gives one result, as more would be a new array each call")
	}
	var names []string
	for i, f := range t.Params.List {
		for j, n := range f.Names {
			if n.Name == "_" {
				names = append(names, fmt.Sprintf("_%d_%d", i, j))
				continue
			}
			names = append(names, w.name(n))
		}
	}
	return strings.Join(names, ", ")
}

// name is identifier id in the script.
func (w *scriptWriter) name(id *ast.Ident) string {
	obj := w.info.ObjectOf(id)
	if obj != nil && obj == w.receiver {
		return "this"
	}
	if slices.Contains(scriptWords, id.Name) {
		return id.Name + "$"
	}
	return id.Name
}

// zero is a type's zero value.
func (w *scriptWriter) zero(n ast.Node, t types.Type) string {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			return "false"
		case u.Info()&types.IsNumeric != 0:
			return "0"
		}
	case *types.Pointer, *types.Interface:
		return "null"
	case *types.Struct:
		return "new " + w.typeName(n, t) + "()"
	case *types.Array:
		return w.many(n, u.Elem(), strconv.FormatInt(u.Len(), 10))
	case *types.Slice:
		return w.many(n, u.Elem(), "0")
	}
	w.fail(n, "%s has no place in a script", t)
	return ""
}

// many is an array of size zero values.
func (w *scriptWriter) many(n ast.Node, of types.Type, size string) string {
	if name := scriptNumbers(of); name != "" {
		return "new " + name + "(" + size + ")"
	}
	return "Array.from({ length: " + size + " }, () => " + w.zero(n, of) + ")"
}

// scriptNumbers is the typed array for numbers of a type, "" for others.
func scriptNumbers(t types.Type) string {
	b, ok := t.Underlying().(*types.Basic)
	switch {
	case !ok || b.Info()&types.IsNumeric == 0:
		return ""
	case b.Kind() == types.Float32:
		return "Float32Array"
	}
	return "Float64Array"
}

func (w *scriptWriter) typeName(n ast.Node, t types.Type) string {
	named, ok := t.(*types.Named)
	if !ok {
		w.fail(n, "%s has no name", t)
	}
	return named.Obj().Name()
}

// whole reports whether e is an integer.
func (w *scriptWriter) whole(e ast.Expr) bool {
	b, ok := w.info.TypeOf(e).Underlying().(*types.Basic)
	return ok && b.Info()&types.IsInteger != 0
}

// constant is e's value written out, if it has one.
func (w *scriptWriter) constant(e ast.Expr) (string, bool) {
	v := w.info.Types[e].Value
	if v == nil {
		return "", false
	}
	switch v.Kind() {
	case constant.Bool:
		return strconv.FormatBool(constant.BoolVal(v)), true
	case constant.Int, constant.Float:
		f, _ := constant.Float64Val(constant.ToFloat(v))
		s := strconv.FormatFloat(f, 'g', -1, 64)
		if f < 0 {
			s = "(" + s + ")"
		}
		return s, true
	}
	w.fail(e, "a script has numbers and booleans alone")
	return "", false
}
