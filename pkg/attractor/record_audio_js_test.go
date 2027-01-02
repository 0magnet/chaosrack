//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"
)

// fakeAudioJS builds stand-ins for the Web Audio and MediaStream objects the
// recorder uses, which Node does not have.
const fakeAudioJS = `
class FakeNode {
	constructor() { this.out = []; }
	connect(d) { this.out.push(d); return d; }
	disconnect(d) { this.out = this.out.filter(x => x !== d); }
}
class FakeStream {
	constructor(tracks) { this.tracks = tracks || []; }
	getAudioTracks() { return this.tracks.filter(t => t.kind === "audio"); }
	getVideoTracks() { return this.tracks.filter(t => t.kind === "video"); }
	addTrack(t) { this.tracks.push(t); }
}
class FakeContext {
	constructor() { this.destination = new FakeNode(); this.state = "running"; }
	resume() {} suspend() { this.state = "suspended"; }
	createMediaStreamDestination() {
		const d = new FakeNode();
		d.stream = new FakeStream([{kind: "audio"}]);
		return d;
	}
}
return {FakeNode, FakeStream, FakeContext};
`

// A take's stream carries the sound the speakers get, taken where all of
// it goes to them, and their own way stays as it was.
func TestTheRecordingStreamHasTheSpeakersAudio(t *testing.T) {
	fakes := js.Global().Get("Function").New(fakeAudioJS).Invoke()
	oldCtx, oldMixCtx, oldOut, oldUsers, oldGain := sharedAudioCtx, mixOut.ctx, mixOut.out, mixOut.users, speakers.gain
	defer func() {
		sharedAudioCtx, mixOut.ctx, mixOut.out, mixOut.users, speakers.gain = oldCtx, oldMixCtx, oldOut, oldUsers, oldGain
		delete(audioCtxUsers, "mixer")
	}()
	ctx := fakes.Get("FakeContext").New()
	sharedAudioCtx, mixOut.ctx = ctx, ctx
	mixOut.out, speakers.gain = fakes.Get("FakeNode").New(), fakes.Get("FakeNode").New()
	speakers.gain.Set("context", ctx)
	speakers.gain.Call("connect", ctx.Get("destination"))
	mixOut.users = 0

	stream := fakes.Get("FakeStream").New(js.ValueOf([]any{map[string]any{"kind": "video"}}))
	var c canvasRecorder
	c.audioAttach(stream)
	if n := stream.Call("getAudioTracks").Length(); n != 1 {
		t.Fatalf("the recording stream has %d audio tracks, want 1", n)
	}
	if n := stream.Call("getVideoTracks").Length(); n != 1 {
		t.Fatalf("the recording stream has %d video tracks, want 1", n)
	}
	out := speakers.gain.Get("out")
	if out.Length() != 2 || !out.Index(0).Equal(ctx.Get("destination")) || !out.Index(1).Equal(c.audio) {
		t.Fatal("the speaker pair does not feed both the speakers and the recording")
	}
	if mixOut.users != 1 {
		t.Fatalf("the recording holds %d leases on the Mixer, want 1", mixOut.users)
	}

	c.audioDetach()
	out = speakers.gain.Get("out")
	if out.Length() != 1 || !out.Index(0).Equal(ctx.Get("destination")) {
		t.Fatal("after the take the speaker pair is not left feeding only the speakers")
	}
	if mixOut.users != 0 {
		t.Fatalf("after the take the Mixer has %d users, want 0", mixOut.users)
	}
}
