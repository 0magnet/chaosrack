// Package scenekit is what a chaosrack scene is written with: a Go program,
// compiled to wasm, that says what the rack shows over time. It holds the
// values the host and the scene pass each other, the glue that exports a
// scene's functions, and helpers for motion that loops without a seam.
//
// A scene is a main package that registers its functions:
//
//	var _ = scenekit.Use(scenekit.Scene{Frame: frame})
//
//	func frame(in scenekit.In) scenekit.Out { ... }
//
// built as a WASI reactor by Go or TinyGo:
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o loop.wasm .
//	tinygo build -target=wasip1 -buildmode=c-shared -o loop.wasm .
//
// and drawn with chaosrack render --scene loop.wasm -o loop.mp4. See
// docs/scenes.md for the design.
package scenekit

// Setup is what the host tells a scene once, before the first frame.
type Setup struct {
	FPS    int `json:"fps"`
	Width  int `json:"width"`
	Height int `json:"height"`
	// Live is true in the page, playing against the capture, and false in a
	// render.
	Live bool `json:"live"`
	// Seconds is how long the render runs, when it was given one (--duration,
	// or the length of --audio-file); 0 otherwise.
	Seconds float64 `json:"seconds,omitempty"`
	// Models are the keys a layer's Model may name.
	Models []string `json:"models"`
}

// Plan is a scene's answer to Setup.
type Plan struct {
	// LoopSeconds, when set, makes the scene a loop of that length: a render
	// draws exactly that long, and In.Phase runs from 0 to 1 over it.
	LoopSeconds float64 `json:"loop_seconds,omitempty"`
	// Background is the color under every layer, #rrggbb, black by default.
	Background string `json:"background,omitempty"`
}

// In is what the host tells a scene each frame.
type In struct {
	Frame int     `json:"frame"`
	T     float64 `json:"t"` // seconds since the first frame
	// Phase is T over the loop's length, 0 up to 1, or 0 for a scene that is
	// not a loop.
	Phase float64 `json:"phase"`
	// Audio is the sound as the Mod matrix hears it: "mono", "L" and "R",
	// each its level 0..1 in eight bands, low to high, each band divided by
	// its own recent peak and smoothed.
	Audio map[string][]float32 `json:"audio,omitempty"`
}

// Out is what a scene answers each frame: its layers, bottom first.
type Out struct {
	Layers []Layer `json:"layers"`
}

// Layer is one model drawn by a rack of its own. A field left empty keeps
// what the layer had, so a scene names only what moves.
type Layer struct {
	// Model is a key from Setup.Models.
	Model string `json:"model,omitempty"`
	// Set turns controls, by the ids chaosrack render --params lists, to the
	// values --set takes: a number or a selector's name.
	Set map[string]any `json:"set,omitempty"`
	// Pose is the model's X→Y→Z euler pose in radians.
	Pose *[3]float64 `json:"pose,omitempty"`
	// Route routes a control to the sound, as --mod does:
	// source~bands~depth[~shape].
	Route map[string]string `json:"route,omitempty"`
	// Fade is how far the layer is faded out: 0 shows it fully, 1 hides it.
	Fade float64 `json:"fade,omitempty"`
	// Blend is how the layer lies on those below: add (the default),
	// screen, or over.
	Blend string `json:"blend,omitempty"`
}

// Blends a layer may name.
const (
	BlendAdd    = "add"
	BlendScreen = "screen"
	BlendOver   = "over"
)
