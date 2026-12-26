//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// videoShareAsk asks for a screen, a window or a tab. The page's own tab is not
// offered, nor the computer's whole sound, which has this page's in it. A tab's
// sound is asked for on condition that the tab stops playing it itself.
var videoShareAsk = videoJS("", `
var d = navigator.mediaDevices;
if (!d || !d.getDisplayMedia) return null;
return d.getDisplayMedia({video: {frameRate: {ideal: 30}}, audio: {suppressLocalAudioPlayback: true,
  echoCancellation: false, autoGainControl: false, noiseSuppression: false, channelCount: {ideal: 2}},
  selfBrowserSurface: "exclude", systemAudio: "exclude", windowAudio: "exclude", surfaceSwitching: "exclude"});`)

// videoShareHeard answers whether the sound that came with stream is heard
// nowhere else, so that it is not heard twice nor fed back; "" when it is, and
// otherwise why it is left out.
var videoShareHeard = videoJS("stream", `
var a = stream.getAudioTracks()[0], v = stream.getVideoTracks()[0];
if (!a) return "it came without sound";
if (v.getSettings().displaySurface === "browser" && a.getSettings().suppressLocalAudioPlayback === true) return "";
a.stop(); stream.removeTrack(a);
return "its sound stays where it is";`)

// share is SHARE pressed: the browser asks what to show, which it does for a
// press alone.
func (b *videoBay) share() {
	b.bandChoose(videodeck.BandScreen)
	asked := videoShareAsk()
	if !asked.Truthy() {
		b.say("this browser shares no screen", "fail")
		return
	}
	b.say("choose what to show", "tuning")
	go func() {
		stream, err := scene.Await(asked)
		if err != nil {
			if b.playing.band == "" {
				b.say("nothing was shared", "")
			}
			return
		}
		b.shared(stream)
	}()
}

// shared puts stream on.
func (b *videoBay) shared(stream js.Value) {
	p := &b.player
	why := videoShareHeard(stream).String()
	p.shut(b)
	b.dialed++
	b.playing = videoPlaying{band: videodeck.BandScreen, clip: videoClip{name: "Screen"}}
	b.nameShow(b.playing.clip)
	b.powerShow(true)
	p.stream, p.silent = stream, why != ""
	p.next = p.element(b)
	p.next.Set("srcObject", stream)
	videoPlay(p.next)
	b.noteSay(why)
	var ended js.Func
	ended = js.FuncOf(func(js.Value, []js.Value) any {
		ended.Release()
		if p.stream.Truthy() && p.stream.Equal(stream) {
			b.stop()
		}
		return nil
	})
	stream.Call("getVideoTracks").Index(0).Call("addEventListener", "ended", ended)
}
