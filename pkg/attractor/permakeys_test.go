package attractor

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestEveryLinkKeyIsOneControls: a link restores a key into the first control
// that claims it, so two controls under one key lose one of them from every
// link. The Trail knob and the distortion meter's RATE were both "tr", so a
// link with a long trail opened on the default one; the Lattice's ROWS and
// the loudness meter's RATE were both "lr". The keys are declared in
// several places — a control's PermaKey, a meter's switch, the switches'
// table, Model Out's, the synth's, the keys the restore reads itself — so they are
// gathered from the source, as written, and compared.
func TestEveryLinkKeyIsOneControls(t *testing.T) {
	// Keys applyStateFrom and applyControl read before any control does.
	seen := map[string]string{}
	for _, k := range []string{"rot", "drag", "q", "pl", "am", "bk", "eq", "fr", "mx", LinkBifSweep, LinkRackBay} {
		seen[k] = "the restore itself"
	}
	add := func(key, where string) {
		if prev, dup := seen[key]; dup {
			t.Errorf("link key %q is %s and %s", key, prev, where)
			return
		}
		seen[key] = where
	}
	linkKeysWritten(t, add)
	if len(seen) < 90 {
		t.Fatalf("found only %d link keys: the scan has stopped seeing where they are declared", len(seen))
	}
	// And none of the written ones lands in a family made at run time: the
	// generators' g1f…, the scopes' inputs si1a… and settings s2v…, the routes
	// and parameters, where the wobbulator's knobs kept their places.
	made := regexp.MustCompile(`^(g[1-4][a-z]|si[1-4][ab]|s[1-4][a-z]|p\.|m\.|vm\.|cp\.)`)
	for k, where := range seen {
		if made.MatchString(k) && moduleWobbulator.control(strings.TrimPrefix(k, "p.")) == nil {
			t.Errorf("link key %q (%s) is one a family of keys made at run time can take", k, where)
		}
	}
}

// linkKeysWritten calls add for every link key that the source declares, with where.
func linkKeysWritten(t *testing.T, add func(key, where string)) {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || strings.HasPrefix(f, "module") { // a module's are read below
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		scanLinkKeys(fset, file, add)
	}
	for _, k := range moduleLinkKeys() {
		if k[0] == "" {
			continue // no link carries it (ControlDesc.Unlinked, or a tap)
		}
		add(k[0], "module control "+k[1]+"'s")
	}
}

// stringLit is the string a literal spells, if e is one.
func stringLit(e ast.Expr) (string, bool) {
	if b, ok := e.(*ast.BasicLit); ok && b.Kind == token.STRING {
		s, err := strconv.Unquote(b.Value)
		return s, err == nil
	}
	return "", false
}

// scanLinkKeys calls add for every link key file declares, with where.
func scanLinkKeys(fset *token.FileSet, file *ast.File, add func(key, where string)) {
	str := stringLit
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			if id, ok := n.Key.(*ast.Ident); ok && id.Name == "PermaKey" {
				if s, ok := str(n.Value); ok {
					add(s, "a PermaKey at "+fset.Position(n.Pos()).String())
				}
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "addMeterSwitch" && len(n.Args) > 4 {
				if s, ok := str(n.Args[4]); ok {
					add(s, "a meter switch at "+fset.Position(n.Pos()).String())
				}
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				if i >= len(n.Values) {
					continue
				}
				lit, ok := n.Values[i].(*ast.CompositeLit)
				if !ok {
					continue
				}
				switch name.Name {
				case "panelCtls":
					for _, e := range lit.Elts {
						if row, ok := e.(*ast.CompositeLit); ok && len(row.Elts) > 0 {
							if s, ok := str(row.Elts[0]); ok {
								add(s, "panelCtls at "+fset.Position(row.Pos()).String())
							}
						}
					}
				case "modelOutKeys":
					for _, e := range lit.Elts {
						if s, ok := str(e); ok {
							add(s, "Model Out's")
						}
					}
				}
			}
		}
		return true
	})
}

// moduleLinkKeys are the link keys of rackModules, each with its control.
func moduleLinkKeys() (out [][2]string) {
	for i := range rackModules {
		for d := range rackModules[i].Controls {
			out = append(out, [2]string{d.PermaKey, d.ID})
		}
	}
	for _, s := range moduleSwitches() {
		if s.LinkKey != "" {
			out = append(out, [2]string{s.LinkKey, s.ID})
		}
	}
	return out
}
