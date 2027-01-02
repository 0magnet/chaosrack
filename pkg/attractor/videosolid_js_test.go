//go:build js && wasm && !canvasonly

package attractor

import (
	"maps"
	"strings"
	"testing"
)

// A route onto SHATTER moves the faces, which are drawn when the knob has its own value
// again, and leaves the knob where it is.
func TestTheVideoSolidHasWhatTheMatrixAdds(t *testing.T) {
	oldOn, oldRoutes, oldSignals, oldAt := audioMod, pmod.params, pmod.sigs, frameNowMs
	t.Cleanup(func() {
		audioMod, pmod.params, pmod.sigs, frameNowMs = oldOn, oldRoutes, oldSignals, oldAt
		videoSolidRoutes = videoSolidRouted{}
	})
	audioMod, frameNowMs = true, 1000
	before := videoSolidNow().Shatter
	pmod.params, pmod.sigs = maps.Clone(oldRoutes), maps.Clone(oldSignals)
	if pmod.params == nil {
		pmod.params = map[string]paramMod{}
	}
	if pmod.sigs == nil {
		pmod.sigs = map[string]routeSignal{}
	}
	pmod.params[VideoCubeShatter] = paramMod{channel: "mono", level: 1}
	frameNowMs = 1016
	pmod.sigs[VideoCubeShatter] = routeSignal{frameNowMs, 0.5}
	if now := videoSolidNow().Shatter; now <= before {
		t.Errorf("SHATTER is at %v with the route and %v without", now, before)
	}
	if knob := panelKnobValues(modelVideoCube.Key); videoSolidAt(knob).Shatter != before {
		t.Errorf("the route left the knob at %v", videoSolidAt(knob).Shatter)
	}
}

// What a link says of the channels is what it is read as again, those past the cube's too.
func TestThePageLinksChannelsPastSix(t *testing.T) {
	old := videoChannels
	t.Cleanup(func() { videoChannels = old })
	videoChannels = videoChannelRack{}
	if videoChannels.on(8) {
		t.Error("channel 9 starts with something on")
	}
	videoChannels.kept[8] = &videoChannelKept{inside: &insideKept{model: "torus"}}
	if !videoChannels.on(8) {
		t.Error("channel 9 has a model on, and is off")
	}
	if got := videoChannels.linkText(); VideoChannelled(videoCubeShows()) && !strings.HasSuffix(got, ",torus") {
		t.Errorf("the link says %q", got)
	}
}
