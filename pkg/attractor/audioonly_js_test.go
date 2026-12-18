//go:build js && wasm && !canvasonly

package attractor

import "testing"

func TestTheAudioRackKeepsOnlyModulesThatExist(t *testing.T) {
	have := map[string]bool{"visual": true, "visual · model": true}
	for _, k := range declaredModuleKeys(t) {
		have[k] = true
	}
	for k := range audioRackModules {
		if !have[k] {
			t.Errorf("audioRackModules keeps %q, which the panel does not declare", k)
		}
	}
}
