//go:build js && wasm && !canvasonly

package attractor

// The Effects bay's two modules (moduleeffects.go) on the page.

// page is what the Effects module does.
func (e *effectsRack) page() modulePage {
	p := modulePage{
		turned:   map[string]func(float64){},
		picked:   map[string]func(string){EffectsSourceID: e.sourceTaken},
		switched: map[string]func(bool){EffectsSwitch: e.nameSwitched(EffectsSwitch, nil)},
		built:    e.sourceNames,
	}
	for d := range moduleEffects.Controls {
		p.turned[d.ID] = e.leadTurned(d, func(v float64) {
			e.Set(d.ID, v)
			e.update()
		})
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
			WobbulatorSwitch: e.nameSwitched(WobbulatorSwitch, func(on bool) {
				fvf.SetBypass(!on)
				e.wobbulatorFollow()
				modMxDestsFollow()
				if on {
					syncFVFRoute() // the machine may have been rewired while it was off
				}
			}),
			WobbulatorRoute: setFVFRoute,
		},
	}
	for d := range moduleWobbulator.Controls {
		turn := func(v float64) {
			fvf.Set(d.ID, float32(v))
			e.wobbulatorFollow()
		}
		p.turned[d.ID] = turn
		p.picked[d.ID] = e.leadPicked(d, turn)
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
