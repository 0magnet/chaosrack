package attractor

import (
	"strconv"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// A link made when a flow opened at other constants shows what it showed then,
// and one made now says which it means.
func TestAnOldLinkKeepsTheConstantsItWasMadeWith(t *testing.T) {
	for in, want := range map[string]string{
		"#sprott":                       "#sprott",
		"sprott":                        "sprott",
		"#sprott&lw=2":                  "#sprott&lw=2&p.a=1.6&p.b=1.85",
		"#sprott&p.a=3&lw=2":            "#sprott&p.a=3&lw=2&p.b=1.85",
		"#sprott&p.sprott-a=3&p.b=2":    "#sprott&p.sprott-a=3&p.b=2",
		"dequanli&rot=20,0,0":           "dequanli&rot=20,0,0&p.dequan-e=55",
		"#dequanli&lw=2&p.dequan-e=65":  "#dequanli&lw=2&p.dequan-e=65",
		"#threescroll&m.tscroll-d=L~1":  "#threescroll&m.tscroll-d=L~1&p.tscroll-d=0.65",
		"#sprotta&lw=2":                 "#sprotta&lw=2",
		"#bifurcation&bfs=dequan-b":     "#bifurcation&bfs=dequan-b&p.dequan-e=55",
		"#lorenz&vn=4&cs=B:.m:sprott":   "#lorenz&vn=4&cs=B:.m:sprott,a:1.6,b:1.85",
		"#lorenz&cs=B:.m:rossler;C:r:9": "#lorenz&cs=B:.m:rossler;C:r:9",
		"#lorenz&cs=B:.m:dequanli,dequan-e:60;C:.m:threescroll": "#lorenz&cs=B:.m:dequanli,dequan-e:60;C:.m:threescroll,tscroll-d:0.65",
	} {
		if got := migrateHash(in); got != want {
			t.Errorf("%s\n is read as %s\n     want %s", in, got, want)
		}
		if got := migrateHash(want); got != want {
			t.Errorf("%s read twice is %s", in, got)
		}
	}
}

// What a constant opened at is not what it opens at, or the row has no use, and
// it is a value its knob can take.
func TestOpeningsWereNamesRealKnobs(t *testing.T) {
	for model, was := range openingsWere {
		for _, w := range was {
			v, err := strconv.ParseFloat(w.value, 32)
			def, ok := gridModelDefault(model, w.id)
			if err != nil || !ok || def == v {
				t.Errorf("%s %s: was %q, opens at %v (known %v)", model, w.id, w.value, def, ok)
			}
			for _, p := range dynamics.Params(model) {
				if p.ID == w.id && (float32(v) < p.Min || float32(v) > p.Max) {
					t.Errorf("%s: %v is outside its knob", w.id, v)
				}
			}
		}
	}
}

// A cell with such a model for its own says its constants even as they open.
func TestACellSaysTheConstantsThatMoved(t *testing.T) {
	var c GridCells
	c.models[1] = "dequanli"
	value := func(id string) (float64, bool) { return gridModelDefault("dequanli", id) }
	text := c.Link("lorenz", 4, value)
	if text != "B:.m:dequanli,dequan-e:65" {
		t.Errorf("the cell is written %s", text)
	}
	if got := openingCells(text); got != text {
		t.Errorf("and read as %s", got)
	}
}
