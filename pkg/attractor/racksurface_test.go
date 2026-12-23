package attractor

import "testing"

// A front end given the modules packs them as the page does, so the bays the
// rack breaks at are marked in what it is given.
func TestRackItemsCarryTheBaysTheyStart(t *testing.T) {
	keys := []string{"looper", "wander", "mixer", "mod"}
	items := RackItemsFrom(keys, make([]string, len(keys)), []int{12, 6, 5, 7}, nil)
	starts := map[string]bool{}
	for _, it := range items {
		starts[it.Key] = it.Break
	}
	if !starts["wander"] || !starts["mixer"] || starts["mod"] {
		t.Errorf("wander and mixer start a bay and mod does not; have %v", starts)
	}
}
