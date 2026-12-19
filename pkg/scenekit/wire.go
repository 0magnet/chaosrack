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
// docs/scenes.md.
package scenekit

// ABI is the version of what the host and the scene pass each other. A host
// refuses a scene built for a later one.
const ABI = 1

// Setup is what the host tells a scene once, before the first frame.
type Setup struct {
	ABI        int `json:"abi"`
	FPS        int `json:"fps"`
	Width      int `json:"width"`
	Height     int `json:"height"`
	SampleRate int `json:"sample_rate"`
	// Live is true when the scene plays against sound as it comes, in the page
	// or a render of what is playing, and false when every sample is known.
	Live bool `json:"live"`
	// Seconds is how long the render runs when it was given a length, and 0
	// otherwise. Live it is often 0, so a scene must not need it.
	Seconds float64 `json:"seconds,omitempty"`
	// Models are the keys a layer's Model may name.
	Models []string `json:"models"`
}

// Plan is a scene's answer to Setup: what it is, and what it needs.
type Plan struct {
	ABI         int      `json:"abi"`
	Title       string   `json:"title,omitempty"`
	Credit      string   `json:"credit,omitempty"`
	Description string   `json:"description,omitempty"`
	License     string   `json:"license,omitempty"`
	Categories  []string `json:"categories,omitempty"`
	// Thumbnail names an asset, a PNG or JPEG, that shows the scene in a
	// library.
	Thumbnail string `json:"thumbnail,omitempty"`

	// LoopSeconds, when set, makes the scene a loop of that length: a render
	// with no length draws exactly one, and In.Phase runs from 0 to 1 over
	// it.
	LoopSeconds float64 `json:"loop_seconds,omitempty"`
	// Background is the color under every layer, #rrggbb, black by default.
	Background string `json:"background,omitempty"`
	// BPM, when set, is the scene's tempo, and In.Beat counts it exactly
	// from T = BeatOffset seconds rather than detecting a beat in the sound.
	BPM        float64 `json:"bpm,omitempty"`
	BeatOffset float64 `json:"beat_offset,omitempty"`

	// Controls are knobs the scene offers whoever plays it. Their values come
	// in In.Controls.
	Controls []Control `json:"controls,omitempty"`
	// Spectrum and Wave ask for that many values of each sound's spectrum and
	// waveform in Sound.Spectrum and Sound.Wave; 0 for none.
	Spectrum int `json:"spectrum,omitempty"`
	Wave     int `json:"wave,omitempty"`

	// Track is a recording the scene carries and plays.
	Track *Track `json:"track,omitempty"`
	// Keys names a Sheet the scene carries, as an asset, that moves its
	// controls over time.
	Keys string `json:"keys,omitempty"`
	// Synth is true when the scene makes sound of its own, with Scene.Audio.
	Synth bool `json:"synth,omitempty"`
}

// Control is a knob a scene offers.
type Control struct {
	Name  string `json:"name"`
	Label string `json:"label,omitempty"`
	// Type is slider, toggle or choice. A toggle is 0 or 1, and a choice is
	// the index of one of Options.
	Type    string   `json:"type"`
	Default float64  `json:"default"`
	Min     float64  `json:"min,omitempty"`
	Max     float64  `json:"max,omitempty"`
	Options []string `json:"options,omitempty"`
}

// Control types.
const (
	ControlSlider = "slider"
	ControlToggle = "toggle"
	ControlChoice = "choice"
)

// Track is a recording a scene carries as an asset, made by
// chaosrack scene pack.
type Track struct {
	// Asset names the encoded audio, any format ffmpeg reads.
	Asset string `json:"asset"`
	// Gain is how loud it plays, 1 when 0.
	Gain float64 `json:"gain,omitempty"`
	// Loop plays it over again from its start when it ends.
	Loop bool `json:"loop,omitempty"`
}

// The sounds In.Sound may hold.
const (
	SoundIn    = "in"    // what the host feeds: a recording, a test signal or the capture
	SoundTrack = "track" // the scene's own Track
	SoundSynth = "synth" // what the scene's Audio made
	SoundMix   = "mix"   // in, track and synth together: what the scene hears
)

// In is what the host tells a scene each frame.
type In struct {
	Frame int `json:"frame"`
	// T is the time in seconds, the clock to move by. With a Track, it is the
	// track's position. It is below 0 while a loop is drawn once unrecorded.
	T float64 `json:"t"`
	// DT is the seconds since the last frame. Live it varies.
	DT float64 `json:"dt"`
	// Phase is T over the loop's length, 0 up to 1, or 0 for a scene that is
	// not a loop.
	Phase    float64            `json:"phase"`
	Beat     Beat               `json:"beat"`
	Controls map[string]float64 `json:"controls,omitempty"`
	// Sound is each sound there is, by SoundIn, SoundTrack, SoundSynth and
	// SoundMix.
	Sound map[string]Sound `json:"sound,omitempty"`
}

// Beat is the tempo: from Plan.BPM when the scene gives one, otherwise
// detected in what is heard.
type Beat struct {
	BPM float64 `json:"bpm"`
	// Confidence is 1 for a given tempo, and for a detected one how sure the
	// detector is, 0 to 1.
	Confidence float64 `json:"confidence"`
	// Count is beats since the first, with the fraction: its whole part counts
	// beats and its fraction is how far into this one. A detected beat cannot
	// know which beat starts a bar, so a scene that needs the bar gives a BPM.
	Count float64 `json:"count"`
	// On is 1 on a beat and falls quickly to 0.
	On float64 `json:"on"`
}

// Sound is what one sound is doing now, measured by the host over the
// newest stretch of it. Bands are eight, log spaced from 30 Hz, low to high.
type Sound struct {
	// Level is the loudness, 0..1, against its own recent peak, smoothed to
	// rise fast and fall slowly. Bands is the same for each band, and L and
	// R for each side.
	Level float64   `json:"level"`
	Bands []float64 `json:"bands"`
	L     []float64 `json:"l,omitempty"`
	R     []float64 `json:"r,omitempty"`
	// Hit is 1 on a sudden rise, a drum or a pluck, falling quickly; Hits is
	// the same for each band.
	Hit  float64   `json:"hit"`
	Hits []float64 `json:"hits"`
	// Presence is slow: high while there has been much of a band for a few
	// seconds, and not moved by each sound.
	Presence []float64 `json:"presence"`
	// Relative is each band against its own average over the last several
	// seconds: 1 is usual, 0.7 quiet, 1.3 loud.
	Relative []float64 `json:"relative"`
	// Clock and Clocks are seconds that pass faster the louder the sound or
	// band, and stop in silence: a motion that follows the sound smoothly.
	Clock  float64   `json:"clock"`
	Clocks []float64 `json:"clocks"`
	// Spectrum and Wave are the newest spectrum, log spaced and against its
	// peak, and waveform, as many values as Plan asked for.
	Spectrum []float64 `json:"spectrum,omitempty"`
	Wave     []float64 `json:"wave,omitempty"`
}

// Out is what a scene answers each frame: its layers, bottom first, and the
// effects on the frame they make.
type Out struct {
	Layers []Layer `json:"layers"`
	// FX works on the whole frame once every layer is laid down. Nil is no
	// effect. A host from before FX draws the layers without it.
	FX *Effects `json:"fx,omitempty"`
	// Transition is how the picture goes when the shown layer's model
	// changes, or its Cue does. Nil is a cut. A host from before it cuts.
	Transition *Transition `json:"transition,omitempty"`
}

// Transition is how one picture gives way to the next. It is read on the
// frame the shown layer's model changes, or its Cue does. The old picture
// is held as it last was and given up while the new one plays.
type Transition struct {
	// Kind is one of the Transition kinds below, TransitionDissolve when
	// empty.
	Kind string `json:"kind,omitempty"`
	// Seconds is how long it lasts, TransitionSecondsDefault when 0.
	Seconds float64 `json:"seconds,omitempty"`
	// Color is what TransitionFade goes through, #rrggbb, black when
	// empty.
	Color string `json:"color,omitempty"`
	// Angle is the way TransitionWipe's edge travels, in radians: 0 from
	// left to right, π/2 from top to bottom.
	Angle float64 `json:"angle,omitempty"`
	// Zoom is how much TransitionZoom grows the old picture by its end,
	// TransitionZoomDefault when 0.
	Zoom float64 `json:"zoom,omitempty"`
	// Cue starts the transition when it changes, as a model change does,
	// so one model can morph between two settings or fade through black
	// between two parts. Name each part, as "part 2".
	Cue string `json:"cue,omitempty"`
	// Beats waits for the beat: a change shows on the next whole multiple
	// of Beats in In.Beat.Count, 1 for the next beat or 4 for the next bar
	// of four. Until then the host keeps drawing the layers from before
	// it. 0, or a tempo of 0, changes at once.
	Beats float64 `json:"beats,omitempty"`
}

// TransitionSecondsDefault is how long a Transition lasts that does not
// say.
const TransitionSecondsDefault = 1.0

// TransitionZoomDefault is how much a zoom grows the old picture when it
// does not say.
const TransitionZoomDefault = 4.0

// The kinds a Transition may be.
const (
	TransitionCut      = "cut"      // no transition
	TransitionDissolve = "dissolve" // the old picture fades out over the new
	TransitionFade     = "fade"     // the old picture fades to Color, and Color to the new
	TransitionZoom     = "zoom"     // the old picture grows and fades, as feedback's Zoom grows a frame
	TransitionWipe     = "wipe"     // an edge sweeps across at Angle, the new picture behind it
	// TransitionMorph glides each number the shown layer sets from its
	// old value to its new one, eased, for one model. Between two models
	// it dissolves.
	TransitionMorph = "morph"
)

// Effects work on the blended frame, in the order of the fields.
type Effects struct {
	// Feedback keeps the last frame under this one, this much of it, 0 to
	// 1: trails that last longer the nearer it is to 1. The last frame is
	// grown by Zoom about the center and turned by Turn radians first, as
	// MilkDrop warps its frame, so the trails drift outward and spin.
	Feedback float64 `json:"feedback,omitempty"`
	// Zoom grows the last frame under Feedback, 1 or 0 not at all. Just
	// over 1, such as 1.02, is a tunnel.
	Zoom float64 `json:"zoom,omitempty"`
	// Turn turns the last frame under Feedback, in radians a frame.
	Turn float64 `json:"turn,omitempty"`
	// Mirror folds the frame onto itself: MirrorX puts the left half's
	// reflection on the right, MirrorY the top's on the bottom, and
	// MirrorXY both, a four way kaleidoscope.
	Mirror string `json:"mirror,omitempty"`
	// Bloom adds a blurred copy of the frame's bright parts, as strong as
	// this, 0 to about 2, so what is bright glows past its edges.
	Bloom float64 `json:"bloom,omitempty"`
}

// The folds Effects.Mirror takes.
const (
	MirrorX  = "x"
	MirrorY  = "y"
	MirrorXY = "xy"
)

// Layer is one model drawn by a rack of its own. A field left empty keeps
// what the layer had, so a scene names only what moves.
type Layer struct {
	// Model is a key from Setup.Models.
	Model string `json:"model,omitempty"`
	// Set turns controls, by the ids chaosrack render --params lists, to the
	// values --set takes: a number, a selector's name or a switch.
	Set map[string]any `json:"set,omitempty"`
	// Pose is the model's X→Y→Z euler pose in radians.
	Pose *[3]float64 `json:"pose,omitempty"`
	// Route routes a control to the sound, as --mod does:
	// source~bands~depth[~shape].
	Route map[string]string `json:"route,omitempty"`
	// Listen is which sound the layer's rack hears, for its audio models
	// and routes: one of the Sound names, SoundMix when empty.
	Listen string `json:"listen,omitempty"`
	// Fade is how far the layer is faded out: 0 shows it fully, 1 hides it.
	Fade float64 `json:"fade,omitempty"`
	// Blend is how the layer lies on those below: add (the default),
	// screen, or over.
	Blend string `json:"blend,omitempty"`
	// Shader is the shader the layer's Shader model draws: one the rack
	// carries by name (plasma, tunnel, scope, kaleido) or a shader file in
	// the scene's Assets (docs/shaders.md). It is drawn as the model when
	// Model is "shader", and behind another model with Set's "bg-visual"
	// at "shader". On the GPU only: chaosrack render leaves it out.
	Shader string `json:"shader,omitempty"`
	// ShaderSet turns the shader's own controls by their names, each in the
	// control's own range: a switch at 0 or 1, a long at its value, a point
	// as NAME.x and NAME.y, a color as NAME.r, NAME.g, NAME.b and NAME.a.
	ShaderSet map[string]float64 `json:"shader_set,omitempty"`
}

// Blends a layer may name.
const (
	BlendAdd    = "add"
	BlendScreen = "screen"
	BlendOver   = "over"
)
