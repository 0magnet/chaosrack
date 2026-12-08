package attractor

import "testing"

func TestTheAudioRackOffersEveryAudioModelAndNothingElse(t *testing.T) {
	seen := map[string]bool{}
	for _, g := range audioRackGroups() {
		if len(g.Keys) == 0 {
			t.Errorf("group %s is empty", g.Label)
		}
		for _, k := range g.Keys {
			if !audioRackModels[k] {
				t.Errorf("the audio rack offers %s, which is not drawn from sound", k)
			}
			seen[k] = true
		}
	}
	for k := range audioRackModels {
		if !knownMode(k) {
			t.Errorf("audioRackModels names %s, which is not a model", k)
		}
		if !seen[k] {
			t.Errorf("the audio rack leaves out %s", k)
		}
	}
	for k, info := range modeInfo {
		if info.Class == ClassAudio && !audioRackModels[k] {
			t.Errorf("%s is an audio model the audio rack leaves out", k)
		}
	}
	if !audioRackModels[audioRackStartModel] {
		t.Errorf("the audio rack starts on %s, which it does not offer", audioRackStartModel)
	}
}
