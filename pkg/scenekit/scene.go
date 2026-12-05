package scenekit

// Scene is a scene's functions and what it carries. Frame is required.
type Scene struct {
	// Init answers Setup with the scene's Plan. When nil, the scene is not a
	// loop and is drawn on black.
	Init func(Setup) Plan
	// Frame answers each frame with its layers.
	Frame func(In) Out
	// Audio, for a scene whose Plan has Synth, fills l and r with the
	// scene's own sound from sample at onward, at Setup.SampleRate. at is
	// below 0 while a loop is drawn once unrecorded, and goes back when it
	// wraps, so a sequencer reads its position from at rather than counting.
	Audio func(at int64, l, r []float32)
	// Assets are files the scene carries, by name: its Track, its
	// Thumbnail. Embed them with //go:embed.
	Assets map[string][]byte
}

// registered is the scene Use was given.
var registered Scene

// Use registers the scene. Call it from a package-level variable, which runs
// as the module starts: a WASI reactor never calls main.
//
//	var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})
func Use(s Scene) struct{} {
	registered = s
	return struct{}{}
}

// Registered is the scene Use was given, for a host that calls it in
// process rather than through the module's exports.
func Registered() Scene { return registered }
