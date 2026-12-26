package controlspec

import "testing"

func TestASceneSwitchesTheModelAndNotThePower(t *testing.T) {
	if got := SceneID(PowerID); got != ModelOnID {
		t.Errorf("a scene's %s sets %s", PowerID, got)
	}
	if got := SceneID("spd"); got != "spd" {
		t.Errorf("a scene's spd sets %s", got)
	}
}
