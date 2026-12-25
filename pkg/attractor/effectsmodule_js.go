//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The Effects bay's two modules (moduleeffects.go) on the page.

// page is what the Effects module does.
func (e *effectsRack) page() modulePage {
	p := modulePage{
		turned: map[string]func(float64){},
		picked: map[string]func(string){EffectsSourceID: func(v string) {
			e.Source = v
			e.update()
		}},
		switched: map[string]func(bool){EffectsBypassID: func(on bool) {
			e.Bypass = on
			e.update()
		}},
	}
	for d := range moduleEffects.Controls {
		p.turned[d.ID] = func(v float64) {
			e.Set(d.ID, v)
			e.update()
		}
	}
	p.turned[EffectsRoomID] = func(v float64) {
		e.Set(EffectsRoomID, v)
		synthRoomsResize(v)
	}
	return p
}

// wobbulatorPage is what the Wobbulator does.
func (e *effectsRack) wobbulatorPage() modulePage {
	p := modulePage{
		turned: map[string]func(float64){},
		picked: map[string]func(string){},
		switched: map[string]func(bool){
			WobbulatorSwitch: func(on bool) {
				fvf.SetBypass(!on)
				e.wobbulatorFollow()
				modMxDestsFollow()
				if on {
					syncFVFRoute() // the machine may have been rewired while it was off
				}
			},
			WobbulatorRoute: setFVFRoute,
		},
		face: func(p modulePage, m *RackModule, mod js.Value) {
			p.row(mod, m)
			route := dom.Doc.Call("getElementById", WobbulatorRoute)
			route.Set("disabled", !fvfRouteOffered())
			route.Set("checked", fvf.routed)
			p.switchesWire(m)
		},
	}
	for d := range moduleWobbulator.Controls {
		turn := func(v float64) {
			fvf.Set(d.ID, float32(v))
			e.wobbulatorFollow()
		}
		p.turned[d.ID] = turn
		p.picked[d.ID] = func(v string) { turn(parseOr0(v)) }
	}
	return p
}

// wobbulatorFollow has the effects take the wobbulator's knobs, as the Mod
// matrix has them.
func (e *effectsRack) wobbulatorFollow() {
	if now := fvf.modulated(); now != *e.Wob {
		*e.Wob = now
		e.update()
	}
}
