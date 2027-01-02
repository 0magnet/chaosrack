package attractor

import "testing"

// What a link says of the channels comes back, and what it cannot know is left out.
func TestALinkSaysWhatTheChannelsHave(t *testing.T) {
	on := VideoChannelSources{"globe", "", "TEST3", "lorenz", "", "torus"}
	if at, back, ok := VideoChannelsRead(VideoChannelsText(3, on)); !ok || at != 3 || back != on {
		t.Errorf("came back as channel %d with %q", at+1, back)
	}
	if _, back, ok := VideoChannelsRead("1.nosuch,TEST999,globe,,,,,,"); !ok || back != (VideoChannelSources{"", "", "globe"}) {
		t.Errorf("read as %q", back)
	}
	for _, bad := range []string{"", "0.globe", "21.globe", "globe"} {
		if _, _, ok := VideoChannelsRead(bad); ok {
			t.Errorf("%q was read", bad)
		}
	}
	if _, back, _ := VideoChannelsRead(VideoChannelsText(0, VideoChannelsStart)); back != VideoChannelsStart {
		t.Errorf("the first ones are read as %q", back)
	}
}
