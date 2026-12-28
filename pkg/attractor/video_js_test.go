//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"strings"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// videoLines are the lines videoListRead makes of a list, given as JSON.
func videoLines(t *testing.T, kind, list string) string {
	t.Helper()
	was := js.Global().Get("fetch")
	defer js.Global().Set("fetch", was)
	js.Global().Set("fetch", js.Global().Get("Function").New("text", `return function (url, opts) {
  if (opts.credentials !== "omit" || opts.referrerPolicy !== "no-referrer") throw new Error("it says who asks");
  return Promise.resolve({ok: true, json: function () { return Promise.resolve(JSON.parse(text)); }});
};`).Invoke(list))
	text, err := scene.Await(videoListRead("list", videoRows[kind]()))
	if err != nil {
		t.Fatal(err)
	}
	return text.String()
}

// A channel is taken for an adult one unless the list plainly says that it is
// not, and one marked so is nowhere on the band, with ALL on as with it off.
func TestTheTVListIsReadWithTheAdultChannelsLeftOut(t *testing.T) {
	channels := videodeck.TVChannelsRead(videoLines(t, "channels", `[
{"id":"News.us","name":"City\tNews","alt_names":["CN"],"country":"US","categories":["news"],"is_nsfw":false},
{"id":"Marked.us","name":"Marked Channel","alt_names":[],"country":"US","categories":["news"],"is_nsfw":true},
{"id":"Cat.us","name":"Silk Night","alt_names":null,"country":"US","categories":["xxx"],"is_nsfw":false},
{"id":"Unsaid.us","name":"Unsaid","country":"US","categories":["news"]},
{"id":"Odd.us","name":"Oddly Said","country":"US","categories":"xxx","is_nsfw":false}]`))
	streams := videodeck.TVStreamsRead(videoLines(t, "streams", `[
{"channel":"News.us","title":"a","url":"https://a/news.m3u8","quality":"720p","user_agent":null,"referrer":null},
{"channel":"News.us","title":"a","url":"https://a/bound.m3u8","quality":null,"user_agent":"x","referrer":null},
{"channel":"Marked.us","title":"a","url":"https://a/1.m3u8"},{"channel":"Cat.us","title":"a","url":"https://a/2.m3u8"},
{"channel":"Unsaid.us","title":"a","url":"https://a/3.m3u8"},{"channel":"Odd.us","title":"a","url":"https://a/4.m3u8"},
{"channel":null,"title":"Marked Channel HD","url":"https://a/5.m3u8"},{"channel":null,"title":"Harbor camera","url":"https://a/6.m3u8"}]`))
	list := videodeck.TVListOf(channels, streams, videodeck.TVPage{Secure: true})
	names := func(all bool) (out []string) {
		for _, s := range videodeck.TVStations(list, videodeck.TVPick{All: all}) {
			out = append(out, s.Name)
		}
		return out
	}
	if got, want := names(false), []string{"City News 720p"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
	if got, want := names(true), []string{"City News 720p", "Harbor camera"}; !slices.Equal(got, want) {
		t.Errorf("with ALL: %q, want %q", got, want)
	}
}

// ALL, the band and the sound are a hand's: no link has them, and a scene, which
// a link can name, sets nothing on the bay. MONITOR changes nothing but the screen.
func TestNoLinkAndNoSceneTurnsTheVideoBay(t *testing.T) {
	for key, id := range LinkControls() {
		if strings.HasPrefix(id, VideoControls) && id != videoLoop && id != VideoMonitor {
			t.Errorf("a link has %s as %s", id, key)
		}
	}
	for _, s := range moduleVideo.Switches {
		if s.ID == videoAll && (s.LinkKey != "" || s.Kept) {
			t.Error("ALL is in a link, or Reset All leaves it on")
		}
		if s.FirstOn != (s.ID == VideoMonitor) || s.ID == VideoMonitor && (s.LinkKey == "" || s.Kept) {
			t.Errorf("%s is %+v: MONITOR alone starts on, a link has it and Reset All puts it on", s.ID, s)
		}
	}
	s := scenePlayer{set: map[string]string{}}
	s.controlsShow(scenekit.Layer{Set: map[string]any{videoAll: 1, "video-band": "TV"}})
	if len(s.set) != 0 {
		t.Errorf("a scene set %v", s.set)
	}
}

func TestVideosAndPicturesAmongFilesLeaveTheSongs(t *testing.T) {
	files := []any{radioFile("cover.jpg", "A", "image/jpeg"), radioFile("x.svg", "A", "image/svg+xml"), radioFile("1.mp3", "A", "audio/mpeg"), radioFile("clip.mp4", "A", "video/mp4"),
		radioFile("2.ogg", "", "video/ogg"), radioFile("b.mkv", "", "")}
	var names []string
	for _, c := range videosAmong(js.ValueOf(files), false) {
		names = append(names, c.name+map[bool]string{true: " still"}[c.picture])
	}
	if want := []string{"A/cover.jpg still", "A/clip.mp4", "b.mkv"}; !slices.Equal(names, want) {
		t.Errorf("%q, want %q", names, want)
	}
}

// A picture from a site that does not let the page read it is answered, not
// thrown.
func TestAPictureThePageMayNotReadIsNoFault(t *testing.T) {
	throws := js.Global().Get("Function").New(`throw new Error("SecurityError")`)
	nothing := js.Global().Get("Function").New(``)
	ctx := js.ValueOf(map[string]any{"drawImage": nothing, "getImageData": throws})
	if webcamPixels(ctx, js.Null(), 1, 1).Truthy() {
		t.Error("there are pixels")
	}
	if webcamUpload(js.ValueOf(map[string]any{"pixelStorei": nothing, "texImage2D": throws}), js.Null()).Bool() {
		t.Error("there is a texture")
	}
}

// A shared screen's sound is taken only from a tab that has stopped playing it,
// as it would be heard twice, or be the rack's own.
func TestASharedSoundIsHeardOnce(t *testing.T) {
	stream := js.Global().Get("Function").New("surface", "quiet", "sound", `
var a = {stop: function () { a.stopped = true; }, getSettings: function () { return {suppressLocalAudioPlayback: quiet}; }}, had = sound ? [a] : [];
return {getAudioTracks: function () { return had; }, removeTrack: function () { had = []; },
  getVideoTracks: function () { return [{getSettings: function () { return {displaySurface: surface}; }}]; }};`)
	for _, c := range []struct {
		surface      string
		quiet, sound bool
		left         int
	}{{"browser", true, true, 1}, {"browser", false, true, 0}, {"monitor", true, true, 0}, {"window", true, true, 0}, {"browser", true, false, 0}} {
		s := stream.Invoke(c.surface, c.quiet, c.sound)
		why := videoShareHeard(s).String()
		if left := s.Call("getAudioTracks").Length(); left != c.left || (why == "") != (c.left == 1) {
			t.Errorf("%+v: %d sounds left, %q", c, left, why)
		}
	}
}
