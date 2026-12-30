package rackhost

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// rackKnowing is a rack that has model key, whether the catalog has been recorded since
// the model was added or not. beside is one of its category that the catalog has.
func rackKnowing(t *testing.T, key, beside string) *Rack {
	t.Helper()
	known, err := rackcatalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	cat := *known
	cat.Controls = slices.Clone(cat.Controls)
	have := map[string]bool{}
	for i := range cat.Controls {
		c := &cat.Controls[i]
		have[c.ID] = true
		if c.IsSelect && slices.Contains(c.Options, beside) && !slices.Contains(c.Options, key) {
			c.Options = append(slices.Clone(c.Options), key)
			c.Labels = append(slices.Clone(c.Labels), attractor.ModelOf(key).Label)
		}
	}
	for _, k := range attractor.ModelOf(key).Knobs {
		if !have[k.ID] {
			_, perma, _ := strings.Cut(k.ID, "-")
			cat.Controls = append(cat.Controls, racktui.Control{
				ControlInfo: controlspec.ControlInfo{ID: k.ID, Label: k.Label, Module: modelModule, PermaKey: "p." + perma,
					Min: float64(k.Min), Max: float64(k.Max), Step: float64(k.Step), Def: float64(k.Def)},
				Value: strconv.FormatFloat(float64(k.Def), 'g', -1, 32),
			})
		}
	}
	r, err := NewOf(&cat)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestAHandOnTheKnobMap presses on the map: the flow's own knobs go there, a link has
// them, and with HAND at go the flow is on show when the hand lets go.
func TestAHandOnTheKnobMap(t *testing.T) {
	r := rackKnowing(t, "knobmap", "lyapunovmap")
	if err := r.ModelSelect("knobmap"); err != nil {
		t.Fatal(err)
	}
	set(t, r, "auto-rotate", "0", "knobmap-run", "0")
	sceneDraw(t, r)
	pose := r.viewAngle
	press := func(x, y float64) {
		for _, kind := range []string{"down", "up"} {
			if err := r.SceneAct(240, 160, 1, x, y, kind, 0); err != nil {
				t.Fatal(err)
			}
		}
		sceneDraw(t, r)
	}
	number := func(id string) float64 {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.number(id)
	}
	shown := func() string {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.model()
	}
	press(100, 60)
	rho, sigma := number("lorenz-r"), number("lorenz-s")
	if rho == 28 || sigma <= 10 {
		t.Errorf("a press on the map leaves rho at %v and sigma at %v", rho, sigma)
	}
	press(100, 100)
	if down := number("lorenz-s"); down >= sigma || number("lorenz-r") != rho {
		t.Errorf("a press below it has rho at %v and sigma at %v", number("lorenz-r"), down)
	}
	if now := shown(); now != "knobmap" || r.viewAngle != pose {
		t.Errorf("picking shows %s, or has turned the view", now)
	}
	if link := r.LinkNow(); !strings.Contains(link, "lorenz-r="+strconv.FormatFloat(rho, 'f', -1, 64)) {
		t.Errorf("the link does not say where rho is: %s", link)
	}
	set(t, r, "knobmap-hand", "2")
	press(100, 60)
	if now := shown(); now != "lorenz" || number("lorenz-s") != sigma {
		t.Errorf("with HAND at go a press shows %s, sigma at %v", now, number("lorenz-s"))
	}
}
