// Package firstminute is what someone who opens the rack for the first time is
// shown: one press that plays a short tune and draws it, and then three things
// to try. It says who sees it, and holds the words, the links and the notes;
// the page draws it (pkg/attractor's firstminute_js.go).
package firstminute

import (
	"strings"

	"github.com/0magnet/chaosrack/pkg/notesched"
)

// StoreKey is where the browser keeps how far a visitor has got.
const StoreKey = "wasmstuff-firstminute"

// What StoreKey holds. A visitor stays in the first minute from one visit to
// the next until they ask for the knobs.
const (
	KeptOpen      = "open"
	KeptDismissed = "dismissed" // and the suggestions put away
	KeptDone      = "done"      // the knobs were asked for: the page as it always was
)

// Query is the name in the address that asks for the first minute, whoever
// opens it: ?first=1.
const Query = "first"

// Visit is what the page knows as it opens.
type Visit struct {
	// Hash and Search are the address's, with their # and ?.
	Hash, Search string
	// Kept is StoreKey's value, and Settings whether this browser kept
	// anything of an earlier visit's.
	Kept     string
	Settings bool
	// Storage is whether the browser keeps anything at all.
	Storage bool
	// Framed is a page inside another page or a stream's browser source, and
	// Feed one whose server hands it this machine's sound, files or shell.
	Framed, Feed bool
}

// Opens reports whether v is shown the first minute. Any link does what it
// says instead, so any hash or query but Query's own is a no, and so is a
// browser that could not remember having been here.
func Opens(v Visit) bool {
	if v.Search == "?"+Query+"=1" && len(v.Hash) < 2 {
		return true
	}
	if len(v.Hash) > 1 || len(v.Search) > 1 || v.Framed || v.Feed || !v.Storage {
		return false
	}
	switch v.Kept {
	case KeptOpen, KeptDismissed:
		return true
	case "":
		return !v.Settings
	}
	return false
}

// Scene is one thing to see and hear: the link that sets the rack up for it,
// and the notes that are played.
type Scene struct {
	Key string
	// Title and Line are on its button, and Caption is said while it plays.
	Title, Line, Caption string
	Link                 string
	Notes                []notesched.Note
	// Seconds is how long the notes last before they start again, and Held a
	// key held down instead, or under them.
	Seconds float64
	Held    int
	// ModelHeard is a scene whose sound is the model's own.
	ModelHeard bool
}

// OpeningLink is what turns on the stage before anything is pressed.
const OpeningLink = "lorenz"

// OpeningPose is the angles about X, Y and Z, in degrees, that the opening
// figure starts to turn from: the Lorenz flow is longest where x and y are
// alike, and that lies across the screen, or up an upright one.
func OpeningPose(upright bool) [3]float64 {
	if upright {
		return [3]float64{-10, 230, 45}
	}
	return [3]float64{-10, 230, 315}
}

// voice is the Synth bay for the tune and the visitor's own notes: a soft
// triangle with a sine-like top, slow to come and slow to go, in pure tuning
// on key root, a voice of its own to each axis of the figure.
func voice(root string) string {
	return "&op=1&yz=tri&yv=0.7&yb=7&yg=5&ya=0.18&ym=1.6&ytn=1&yrt=" + root + "&ysp=1&yfn=0.6&yvb=0.4&yvs=3.2&kl=95"
}

// Tune is the scene the first press plays.
var Tune = Scene{
	Key:     "tune",
	Title:   "Start the music",
	Line:    "Makes sound",
	Caption: "This tube is the sound you hear. One voice is a ring. More voices tie it into a knot.",
	Link:    "soundtube&p.look=1" + voice("d"),
	Notes:   tuneNotes(),
	Seconds: tuneSeconds,
}

// Suggestions are the things to try next.
var Suggestions = []Scene{
	{
		Key:     "keys",
		Title:   "Play your own notes",
		Line:    "Every key ties its own knot.",
		Caption: "Hold a key. Then hold two.",
		Link:    "soundtube&p.look=1" + voice("c"),
		Held:    KeysDrone,
	},
	{
		Key:        "chaos",
		Title:      "Tame the chaos",
		Line:       "Steer a wild tangle into one loop.",
		Caption:    "You hear the tangle itself. Slide it until it is one loop and one tone.",
		Link:       "lorenz&ar=0&lw=3&sp=-0.7&tr=10000&rot=0,-90,0&z=-12&mx=sl.mx:0.2,sr.mz:0.2&ov=0",
		ModelHeard: true,
	},
	{
		Key:     "cube",
		Title:   "Hear a cube turn",
		Line:    "Its edges are the sound.",
		Caption: "Drag the cube. You are turning the sound.",
		Link:    "polyhedron&op=1&p.p=4&ar=1&lw=4&yz=outline",
		Held:    50,
	},
}

// The keys under the visitor's own notes, a C to the C above it, over a held
// C an octave down that every key is measured against.
const (
	KeysLow   = 60
	KeysHigh  = 72
	KeysDrone = 48
)

// HeldSeconds is how long a held key is held, and HeldVelocity how hard it is
// struck.
const (
	HeldSeconds  = 3600
	HeldVelocity = 60
)

// LinkModel is the model a link opens on.
func LinkModel(link string) string {
	m, _, _ := strings.Cut(link, "&")
	return m
}
