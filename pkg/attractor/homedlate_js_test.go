//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"
)

// A model's late cells stand after the run beside them, which stays put.
func TestLateCellsLeaveTheRunBesideThemInPlace(t *testing.T) {
	named := func(s string) js.Value { return js.ValueOf(map[string]any{"name": s}) }
	cells := map[string][]js.Value{"turtle": {named("mod"), named("turn"), named("angle"), named("step"), js.Undefined(), js.Undefined(), js.Undefined(), named("level")}}
	used := map[string]int{"turtle": 4}
	late := homedLateTake(used, cells)
	cells["turtle"][2], cells["turtle"][3], cells["turtle"][4] = named("grav"), named("fric"), named("spin")
	homedLatePut(used, cells, late)
	got := ""
	for _, c := range cells["turtle"] {
		got += c.Get("name").String() + " "
	}
	if want := "mod turn grav fric spin angle step level "; got != want {
		t.Errorf("the bank holds %q, want %q", got, want)
	}
}
