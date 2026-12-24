//go:build !js

// Package audiocap captures the machine's audio and hands it to a browser over
// a WebSocket, in the wire format pkg/audiosrc decodes.
//
// It exists as a package rather than as part of chaosrack audiows because BOTH
// servers want it and neither should have to be the other. Running one process
// for the page and a second for the audio is not a fact about audio capture, it
// is what happens when the capture lives inside a main package: the only way to
// reuse it is to run it.
//
// The root server keeps this OPT-IN (its --audio flag) rather than always on,
// which is the part of the old arrangement that was right. A server that nobody
// asked to capture anything should not open a sound device on start-up.
//
// Start is per platform. Linux and the other unixes record through
// PulseAudio or PipeWire (capture_pulse.go), Windows through WASAPI
// (capture_windows.go) and macOS through ScreenCaptureKit and an AudioQueue
// (capture_darwin.go). Anything else gets an error from Start.
package audiocap

// Options configure a capture. The zero value is usable: 24 kHz, the default
// source, and the latency pulse picks.
type Options struct {
	// SampleRate is what the stream is recorded at. The wire format carries no
	// rate, so whatever is set here has to match what the page is told (the
	// ?wsrate= parameter, default 24000).
	SampleRate int

	// Latency is the requested buffer latency in seconds. Smaller is more
	// responsive and more likely to glitch.
	Latency float64

	// Source is "" or "default" for the default input, "monitor" for what
	// the default output is playing (PulseAudio's monitor of the default sink,
	// WASAPI loopback, or ScreenCaptureKit's system audio), or a PulseAudio
	// source ID. Source IDs are PulseAudio only. One that is not there is an
	// error from Start, never a recording of another.
	Source string

	// Channels is 1 or 2. Two records the source as it is — a monitor of a
	// stereo sink has two channels, and folding them together in the capture
	// throws away the only thing a phase display has to show. One is the
	// default because that is the wire format every existing reader expects;
	// the page asks for two.
	Channels int

	// OwnProcess is the listener's process when that is known, as a native
	// rack knows its own: its streams are left out of a Feed. A page says
	// which is its own (Feed.Hear).
	OwnProcess int

	// Listener is the address the listener is connected from. Only a stream of
	// the program there can be its own.
	Listener string

	// Elsewhere is a listener on another machine, which has no stream here.
	Elsewhere bool

	// All sends a Feed everything, the listener's own sound too.
	All bool
}

func (o Options) withDefaults() Options {
	if o.SampleRate == 0 {
		o.SampleRate = 24000
	}
	if o.Channels != 2 {
		o.Channels = 1
	}
	return o
}

// Start opens the capture and calls write for every chunk, interleaved
// float32 at o's rate and channels. The returned func stops the stream.
func (o Options) Start(write func([]float32) error) (func(), error) {
	return o.withDefaults().start(write)
}
