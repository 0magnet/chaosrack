package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func (w *scriptWriter) block(b *ast.BlockStmt) {
	for _, s := range b.List {
		w.statement(s)
	}
}

func (w *scriptWriter) statement(s ast.Stmt) {
	switch s := s.(type) {
	case *ast.IfStmt:
		w.ifStatement(s)
	case *ast.ForStmt:
		w.forStatement(s)
	case *ast.RangeStmt:
		w.rangeStatement(s)
	case *ast.ReturnStmt:
		if len(s.Results) == 0 {
			w.line("return;")
			return
		}
		w.line("return %s;", w.expr(s.Results[0]))
	case *ast.BranchStmt:
		if s.Label != nil || s.Tok != token.CONTINUE && s.Tok != token.BREAK {
			w.fail(s, "%s to a label is not written", s.Tok)
		}
		w.line("%s;", s.Tok)
	case *ast.BlockStmt:
		w.line("{")
		w.within(func() { w.block(s) })
		w.line("}")
	case *ast.AssignStmt:
		if len(s.Lhs) == 2 && len(s.Rhs) == 2 && s.Tok == token.ASSIGN {
			w.pair(s)
			return
		}
		w.line("%s;", w.simple(s))
	default:
		w.line("%s;", w.simple(s))
	}
}

// pair is two assignments at once, both values being read before either is set.
func (w *scriptWriter) pair(s *ast.AssignStmt) {
	w.line("{")
	w.within(func() {
		w.line("const $a = %s, $b = %s;", w.expr(s.Rhs[0]), w.expr(s.Rhs[1]))
		w.line("%s = $a;", w.expr(s.Lhs[0]))
		w.line("%s = $b;", w.expr(s.Lhs[1]))
	})
	w.line("}")
}

// simple is a statement that can stand in a loop's head.
func (w *scriptWriter) simple(s ast.Stmt) string {
	switch s := s.(type) {
	case nil:
		return ""
	case *ast.ExprStmt:
		return w.expr(s.X)
	case *ast.IncDecStmt:
		return w.expr(s.X) + s.Tok.String()
	case *ast.AssignStmt:
		return w.assignment(s)
	}
	w.fail(s, "a %T is not written", s)
	return ""
}

func (w *scriptWriter) assignment(s *ast.AssignStmt) string {
	if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		w.fail(s, "one assignment to a statement")
	}
	to, from := s.Lhs[0], s.Rhs[0]
	switch w.info.TypeOf(from).Underlying().(type) {
	case *types.Struct, *types.Array:
		w.fail(s, "this would copy in Go and not in a script")
	}
	if s.Tok == token.DEFINE {
		id := to.(*ast.Ident) //nolint:errcheck // what := defines is a name
		ast.Inspect(from, func(n ast.Node) bool {
			if used, ok := n.(*ast.Ident); ok && used.Name == id.Name {
				if v, ok := w.info.Uses[used].(*types.Var); ok && !v.IsField() {
					w.fail(s, "%s is made from another %s, which a script cannot see here", id.Name, id.Name)
				}
			}
			return true
		})
		return "let " + w.name(id) + " = " + w.expr(from)
	}
	if s.Tok == token.QUO_ASSIGN && w.whole(to) {
		return w.expr(to) + " = Math.trunc(" + w.expr(to) + " / " + w.expr(from) + ")"
	}
	return w.expr(to) + " " + s.Tok.String() + " " + w.expr(from)
}

func (w *scriptWriter) ifStatement(s *ast.IfStmt) {
	if s.Init != nil {
		w.line("{")
		w.within(func() {
			w.line("%s;", w.simple(s.Init))
			bare := *s
			bare.Init = nil
			w.ifStatement(&bare)
		})
		w.line("}")
		return
	}
	w.line("if (%s) {", w.expr(s.Cond))
	w.within(func() { w.block(s.Body) })
	switch other := s.Else.(type) {
	case nil:
	case *ast.BlockStmt:
		w.line("} else {")
		w.within(func() { w.block(other) })
	default:
		w.line("} else {")
		w.within(func() { w.statement(other) })
	}
	w.line("}")
}

func (w *scriptWriter) forStatement(s *ast.ForStmt) {
	cond := ""
	if s.Cond != nil {
		cond = w.expr(s.Cond)
	}
	w.line("for (%s; %s; %s) {", w.simple(s.Init), cond, w.simple(s.Post))
	w.within(func() { w.block(s.Body) })
	w.line("}")
}

func (w *scriptWriter) rangeStatement(s *ast.RangeStmt) {
	i := "$i"
	if id, ok := s.Key.(*ast.Ident); ok && id.Name != "_" {
		i = w.name(id)
	}
	over := w.expr(s.X)
	if w.info.Types[s.X].Value == nil && !w.whole(s.X) {
		over += ".length"
	}
	w.line("for (let %s = 0, %s$n = %s; %s < %s$n; %s++) {", i, i, over, i, i, i)
	w.within(func() {
		if id, ok := s.Value.(*ast.Ident); ok && id.Name != "_" {
			if _, ok := w.info.TypeOf(id).Underlying().(*types.Struct); ok {
				w.fail(id, "ranging over structs would copy each in Go and not in a script")
			}
			w.line("const %s = %s[%s];", w.name(id), strings.TrimSuffix(over, ".length"), i)
		}
		w.block(s.Body)
	})
	w.line("}")
}
