package uitool

import (
	"encoding/base64"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/smf"
)

// rackPortrait is how a model that does not show itself at its defaults is
// pictured: the rack plays it off the clock (rackhost.Offline), opened from
// a link, and the model pages' pictures of it open the same link.
type rackPortrait struct {
	// link is the link's fields after the model. It may carry notes for the
	// Player (midi=), which the capture plays from the loop's first frame.
	link string
	// move turns knobs over the loop, s going 0 to 1.
	move func(s float64) [][2]string
	// sound makes what the capture hears, t in seconds from the loop's start.
	sound func() func(t float64) (l, r float64)
	// turn is how far the pose turns over the loop, in radians: whole turns,
	// or with rock a swing out and back.
	turn [3]float64
	rock bool
	// warm is how long it runs before the loop, seconds how long the loop is
	// and still when in it the still is taken.
	warm, seconds, still float64
	// aspect is the picture's width over its height, 1 when 0.
	aspect float64
	// whole keeps the whole frame, for a display that fills it. The others
	// are framed to what is drawn.
	whole bool
	// lineOwn keeps the lines as wide as the link has them in a dark still too: the light is not theirs.
	lineOwn bool
	// loopPx is the loop's width, -pgif-px when 0.
	loopPx int
	// caption is a line under the loop's picture.
	caption func(t float64) string
	// typed is what is typed into a shell, and when.
	typed []typedText
	// realTime draws no faster than the clock, for programs that run on it.
	realTime bool
	// gpu draws shaders, which needs the gio build.
	gpu bool
	// figureLoop leaves the loop to chaosrack render, whose loops of the
	// flows are good: only the still is the rack's.
	figureLoop bool
	// stillOnly makes no loop.
	stillOnly bool
	// back is how far the camera moves back for a figure that runs out of the
	// frame. The picture is cut to the figure, so it is as large in it as before.
	back float64 //nolint:unused // a page draws no stills
}

// knobs is a control and value list from pairs of an id and a number.
func knobs(kv ...any) [][2]string {
	out := make([][2]string, 0, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		out = append(out, [2]string{kv[i].(string), fmt.Sprint(kv[i+1])})
	}
	return out
}

// swing goes from a to b and back over the loop, still at both.
func swing(a, b, s float64) float64 { return a + (b-a)*(1-math.Cos(2*math.Pi*s))/2 }

// swingKnob is a move that swings one knob from a to b and back.
func swingKnob(id string, a, b float64) func(float64) [][2]string {
	return func(s float64) [][2]string {
		return [][2]string{{id, strconv.FormatFloat(swing(a, b, s), 'f', 4, 64)}}
	}
}

// chord is some keys held together and what to call them.
type chord struct {
	name string
	vel  int
	keys []int
}

// chordsMIDI is chords one after another, each held secs seconds, as the
// file a link carries.
func chordsMIDI(chords []chord, secs float64) string {
	const perSecond = 960 // 480 ticks a quarter at 120 a minute
	var ev []smf.Event
	on := func(at float64, k smf.Kind, key, vel int) {
		ev = append(ev, smf.Event{Tick: int64(at * perSecond), Kind: k, Data1: uint8(key), Data2: uint8(vel)}) //nolint:gosec // keys and velocities are under 128
	}
	for i, c := range chords {
		for _, k := range c.keys {
			on(float64(i)*secs, smf.NoteOn, k, c.vel)
		}
		for _, k := range c.keys {
			on(float64(i+1)*secs-0.02, smf.NoteOff, k, 0)
		}
	}
	f := smf.File{Division: smf.Division{TicksPerQuarter: 480}, Tracks: []smf.Track{{Events: ev}}}
	return base64.RawURLEncoding.EncodeToString(f.Encode())
}

// chordNames captions a loop with the chord that is sounding.
func chordNames(chords []chord) func(float64) string {
	return func(t float64) string { return chords[min(int(t/chordSeconds), len(chords)-1)].name }
}

// typedText is text typed at at seconds.
type typedText struct {
	at   float64
	text string
}

// keysHeard puts the Keys, and nothing else, on the rack's signal.
const keysHeard = "&yz=sine&mx=rl.cl:0,rr.cr:0,rl.ky,rr.ky"

// keysSpread puts each of the Keys' notes on a row of its own (SPREAD).
const keysSpread = "&yz=sine&mx=rl.cl:0,rr.cr:0,rl.ky,rr.ky,ma.ky,mb.ky"

// harmonies are the chords the Takens loop plays, on A3.
var harmonies = []chord{
	{"A - one note, one ring", 110, []int{57}},
	{"A E - a fifth, 3:2", 80, []int{57, 64}},
	{"A C# E - major", 64, []int{57, 61, 64}},
	{"A C E - minor", 64, []int{57, 60, 64}},
	{"A C# E G - seventh", 54, []int{57, 61, 64, 67}},
}

// polarChords are the chords the Polar loop plays, two notes each.
var polarChords = []chord{
	{"A E - a fifth", 80, []int{57, 64}},
	{"A D - a fourth", 80, []int{57, 62}},
	{"A C# - a major third", 80, []int{57, 61}},
	{"A C - a minor third", 80, []int{57, 60}},
}

// spreadChords are the chords the Quad and the Tube loops play.
var spreadChords = []chord{
	{"C - one note, a ring", 100, []int{60}},
	{"C G - a fifth, a trefoil", 80, []int{60, 67}},
	{"C E G - major", 64, []int{60, 64, 67}},
	{"C Eb G - minor", 64, []int{60, 63, 67}},
	{"C E G Bb - seventh", 54, []int{60, 64, 67, 70}},
}

// songChords are the chords the Harmony Torus and the Song Sphere play.
var songChords = []chord{
	{"C major", 64, []int{60, 64, 67}},
	{"A minor", 64, []int{57, 60, 64}},
	{"F major", 64, []int{53, 57, 60}},
	{"G major", 64, []int{55, 59, 62}},
	{"G seventh", 54, []int{55, 59, 62, 65}},
}

// numberChords are the notes the Number Tree plays: over 2, each octave up is
// a fork nearer to 0.
var numberChords = []chord{
	{"C - the number 16", 100, []int{60}},
	{"C an octave up - 32", 100, []int{72}},
	{"C two octaves up - 64", 100, []int{84}},
	{"C E G - 16, 20 and 24", 64, []int{60, 64, 67}},
}

// costChords are the chords the Rubber Bands play, after a rest.
var costChords = []chord{
	{"seven dots, five shared secrets", 0, nil},
	{"C G - a fifth costs 1", 80, []int{60, 67}},
	{"C G D - two fifths", 64, []int{60, 67, 74}},
	{"C E G - major", 64, []int{60, 64, 67}},
	{"C C# D - a cluster", 64, []int{60, 61, 62}},
}

// wayChords are the notes the Unit Distances play, each a direction.
var wayChords = []chord{
	{"every direction", 0, nil},
	{"C - one direction", 100, []int{60}},
	{"C E G - three", 64, []int{60, 64, 67}},
	{"C Eb Gb A - four", 54, []int{60, 63, 66, 69}},
}

// stereoNotes are what the right channel of the Stereo loop plays against
// the left one's A.
var stereoNotes = []chord{
	{"left A, right E - a fifth", 0, []int{52}},
	{"left A, right D - a fourth", 0, []int{50}},
	{"left A, right C# - a third", 0, []int{49}},
}

// The loops of the played embeddings begin a moment into the first chord.
const (
	chordLead    = 0.5
	chordSeconds = 2.5
)

// played is link with chords for the Player in it.
func played(link string, chords []chord) string {
	return link + "&midi=" + chordsMIDI(chords, chordSeconds)
}

var wholeTurn = [3]float64{0, 2 * math.Pi, 0}

// rackPortraits are the models pictured by the rack, by key.
var rackPortraits = map[string]rackPortrait{
	// Embeddings of sound.
	"takens": {
		link: played("p.tau=55&p.win=70&p.smooth=1&p.gain=25&z=70&lw=3&gs=0&gc=4&rot=20,-45,0"+keysHeard, harmonies),
		turn: [3]float64{0.25, 0.6, 0}, rock: true, warm: chordLead, seconds: 12, still: 6.5, loopPx: 360,
		caption: chordNames(harmonies),
	},
	"stereo": {
		link: "g1w=0&g2w=0&g1f=45&g2f=52&p.win=100&z=25&lw=2&gs=3&gc=4&mx=rl.cl:0,rr.cr:0,rl.g1,rr.g2&rot=20,30,0",
		move: func(s float64) [][2]string { return knobs("gen-y-freq", stereoNotes[min(int(s*3), 2)].keys[0]) },
		turn: wholeTurn, warm: 1, seconds: 12, still: 1.5, loopPx: 320,
		caption: func(t float64) string { return stereoNotes[min(int((t-1)/4), 2)].name },
	},
	"polar": {
		link: played("p.map=3&p.win=200&p.drive=0.5&lw=2&gs=3&gc=4&rot=20,30,0"+keysHeard, polarChords),
		turn: wholeTurn, warm: chordLead, seconds: 9.5, still: 1.2, loopPx: 360,
		caption: chordNames(polarChords),
	},
	"quad": {
		link: played("ysp=1&lw=3&gs=3&gc=4&rot=20,-45,0"+keysSpread, spreadChords),
		turn: [3]float64{0.25, 0.6, 0}, rock: true, warm: chordLead, seconds: 12, still: 4.5, loopPx: 360,
		caption: chordNames(spreadChords),
	},
	"soundtube": {
		link: played("ysp=1&p.look=0&gs=3&gc=4&rot=20,-45,0"+keysSpread, spreadChords),
		turn: [3]float64{0.25, 0.6, 0}, rock: true, warm: chordLead, seconds: 12, still: 4.5, loopPx: 360,
		caption: chordNames(spreadChords),
	},
	"xy": {link: "lw=2&p.gain=1.5", sound: figureSound, warm: 1, seconds: 8, still: 3},
	// Analyzers.
	"rta":  {sound: bandSound, warm: 2, seconds: 6, still: 3.1, aspect: 1.6, whole: true, loopPx: 360},
	"xfer": {link: "lw=2&p.xf-avg=4&p.xf-range=18&p.xf-coh=2", sound: roomSound, warm: 3, seconds: roomSeconds, still: 4, aspect: 1.6, whole: true, loopPx: 360},
	"harmony": {
		link: played("lw=2&rot=31.5,0,0"+keysHeard, songChords), warm: chordLead, seconds: 12, still: 10.5, aspect: 1.6, loopPx: 360,
		whole: true, caption: chordNames(songChords),
	},
	"songsphere": {
		link: played("lw=2&gs=3&gc=4&rot=12,0,0&ytn=1&yz=tri"+strings.TrimPrefix(keysHeard, "&yz=sine"), songChords), warm: chordLead, seconds: 12, still: 10.5, loopPx: 360,
		caption: chordNames(songChords),
	},
	"string": {
		link: played("lw=7&p.slow=300&p.ring=8"+keysHeard, costChords), warm: chordLead, seconds: 10, still: 2.45, loopPx: 360,
		whole: true,
	},
	"waterfall":   {link: "p.wfall-src=1&p.wfall-lines=32&p.wfall-step=50&lw=2&gs=2&gc=4&rot=30,-30,0", sound: bandSound, warm: 5, seconds: 6, still: 2, turn: [3]float64{0.1, 0.35, 0}, rock: true},
	"pitchspiral": {link: "lw=3&gc=4&rot=25,0,0", sound: bandSound, warm: 2, seconds: 8, still: 3.1, turn: wholeTurn},
	// Ideas from mathematics.
	"padic": {
		link: played("lw=2&gs=3&gc=4&rot=12,25,0"+keysHeard, numberChords), warm: chordLead, seconds: 10, still: 8.3, loopPx: 360,
		turn: wholeTurn, move: swingKnob("padic-slide", 1, 0.1),
		caption: chordNames(numberChords),
	},
	"bands": {
		link: played("lw=2&gs=3&gc=4"+keysHeard, costChords), warm: chordLead, seconds: 12, still: 1.5, loopPx: 360,
		whole: true, caption: chordNames(costChords),
	},
	"unitdist": {
		link: played("lw=2&p.size=6"+keysHeard, wayChords), warm: chordLead, seconds: 8, still: 1.2, loopPx: 240,
		whole: true, caption: chordNames(wayChords),
	},
	"coupled": {
		link: "lw=2&gs=3&gc=4&rot=10,25,0", warm: 1, seconds: 12, still: 2, loopPx: 360,
		move: func(s float64) [][2]string {
			if s < 0.3 {
				return knobs("coupled-couple", 0)
			}
			return knobs("coupled-couple", 1.8)
		},
	},
	"chair": {
		link: played("lw=2&rot=25,-35,0"+keysHeard, songChords), warm: chordLead, seconds: 12, still: 10.5, loopPx: 240,
		turn: wholeTurn, move: swingKnob("chair-spread", 0, 0.8),
		caption: chordNames(songChords),
	},
	"zeta": {
		link: "lw=2&rot=12,25,0&p.zeta-dim=1&p.zeta-names=1", seconds: 10, loopPx: 360,
		turn: wholeTurn,
	},
	"elliptic": {
		link: "lw=2&gs=3&gc=4&p.elliptic-names=1", seconds: 10, loopPx: 360, whole: true,
		move: swingKnob("elliptic-b", 1, 7),
	},
	"foldless": {
		link: "lw=2&rot=20,25,0", seconds: 12, still: 6, loopPx: 360,
		turn: wholeTurn, move: swingKnob("foldless-bend", 0, 1),
	},
	"billiard": {
		link: "lw=2", seconds: 12, loopPx: 360, whole: true,
		move: swingKnob("billiard-aim", 20, 62),
	},
	"billiard3": {
		link: "lw=2&rot=10,350,0", seconds: 12, still: 6, loopPx: 360,
		turn: wholeTurn, move: swingKnob("billiard3-bounces", 1, 300),
	},
	"flatchord": {
		link: "lw=2&p.flatchord-beside=2&p.flatchord-dim=1&rot=12,25,0", seconds: 12, loopPx: 360,
		turn: wholeTurn,
		move: func(s float64) [][2]string { return knobs("flatchord-pick", 1+min(int(6*s), 5)) },
	},
	"dcover": {
		link: played("lw=2"+keysHeard, songChords), warm: chordLead, seconds: 12, still: 1.5, loopPx: 360,
		whole: true, caption: chordNames(songChords),
	},
	"mandelbrot": {
		link: "lw=2&gs=3&gc=4&p.mandelbrot-bulb=5&p.mandelbrot-edge=0.8", seconds: 12, still: 6.5, loopPx: 360, whole: true,
		move: func(s float64) [][2]string { // two seconds in each bulb, once round its middle
			at, round := math.Modf(6 * min(s, 0.9999))
			return knobs("mandelbrot-bulb", 2+int(at), "mandelbrot-round", int(360*round))
		},
	},
	"basins": {
		link: "lw=2", seconds: 12, still: 3, loopPx: 360, whole: true,
		move: func(s float64) [][2]string { // the start goes once round the middle
			sin, cos := math.Sincos(2 * math.Pi * s)
			return knobs("basins-x", 0.7*cos, "basins-y", 0.7*sin)
		},
	},
	"escape": {
		link: "lw=2", seconds: 12, still: 3, loopPx: 360, whole: true,
		move: func(s float64) [][2]string { // the place goes round inside the edge
			sin, cos := math.Sincos(2 * math.Pi * s)
			return knobs("escape-x", 0.4+0.25*cos, "escape-y", 0.3*sin)
		},
	},
	"lyapunovmap": {
		link: "lw=2", seconds: 12, still: 3, loopPx: 360, whole: true,
		move: func(s float64) [][2]string { // the place goes round from order into chaos and back
			sin, cos := math.Sincos(2 * math.Pi * s)
			return knobs("lyapunovmap-x", 0.4+0.3*cos, "lyapunovmap-y", 0.4+0.3*sin)
		},
	},
	"knobmap": {
		link: "lw=1&p.knobmap-flow=18&z=25", warm: 20, seconds: 12, still: 0, loopPx: 360, aspect: 1.4, whole: true, lineOwn: true,
		move: func(s float64) [][2]string { // the setting goes round Clifford's map, through chaos and rest
			sin, cos := math.Sincos(2 * math.Pi * (s + 0.36))
			return knobs("clifford-a", math.Round(240*cos)/100, "clifford-b", math.Round(240*sin)/100)
		},
	},
	"buddhabrot": {
		link: "lw=2", warm: 30, seconds: 12, still: 0, loopPx: 360, whole: true,
		move: func(s float64) [][2]string { // the place goes through the edge of the set and back
			return knobs("buddhabrot-y", -0.224+0.06*math.Sin(2*math.Pi*s))
		},
	},
	"mandelbulb": {
		link: "lw=2", warm: 6, seconds: 12, still: 0, loopPx: 360, whole: true, lineOwn: true, move: swingKnob("mandelbulb-power", 8, 4),
	},
	"mandelbox": {
		link: "lw=2", warm: 6, seconds: 12, still: 0, loopPx: 360, whole: true, lineOwn: true, move: swingKnob("mandelbox-cut", 1, 0),
	},
	"quatjulia": {
		link: "lw=2", warm: 6, seconds: 12, still: 0, loopPx: 360, whole: true, lineOwn: true, move: swingKnob("quatjulia-i", 0, -0.3),
	},
	"kleinian":       {link: "lw=2", warm: 3, seconds: 12, still: 0, loopPx: 360, whole: true, move: swingKnob("kleinian-ai", 0, 0.05)},
	"dla":            {link: "lw=2&z=20", warm: 3, seconds: 12, still: 0, loopPx: 360, whole: true, move: swingKnob("dla-grow", 8000, 500)},
	"fractalcurve":   {link: "lw=2", seconds: 12, still: 0, loopPx: 360, whole: true, move: swingKnob("fractalcurve-bend", 1, 0)},
	"roughwave":      {link: "z=20&lw=2", seconds: 12, still: 0, loopPx: 360, whole: true, move: swingKnob("roughwave-rough", 0.7, 0.2)},
	"fractaltree":    {link: "lw=2", seconds: 12, still: 0, loopPx: 360, whole: true, move: swingKnob("fractaltree-angle", 45, 20)},
	"circlepacking":  {link: "lw=2", seconds: 12, still: 0, loopPx: 360, whole: true, move: swingKnob("circlepacking-size", 0.5, 0.25)},
	"pointfractal":   {link: "gs=1&gc=4&rot=0,0,0", seconds: 12, still: 0, loopPx: 360, move: swingKnob("pointfractal-turn", 0, 30)},
	"symmetricicon":  {link: "gs=1&gc=4&rot=0,0,0&tr=60000", seconds: 12, still: 0, loopPx: 360, move: swingKnob("symmetricicon-omega", 0, 0.1)},
	"symmetricquilt": {link: "gs=1&gc=4&rot=0,0,0&tr=100000", seconds: 12, still: 0, loopPx: 360, move: swingKnob("symmetricquilt-lambda", 0, 0.1)},
	"flame": {
		link: "gs=3&gc=4", seconds: 6, still: 0.05, loopPx: 360, whole: true, aspect: 16.0 / 9,
		move: func(s float64) [][2]string { // its maps turn a little there and back
			return knobs("flame-turn", 12*math.Sin(2*math.Pi*s))
		},
	},
	"hopf": {
		link: "lw=2&rot=30,25,0&p.hopf-ring=0", seconds: 12, loopPx: 360,
		move: func(s float64) [][2]string { return knobs("hopf-turn", int(360*s+0.5)) },
	},
	"whitney": {
		link: "gs=3&gc=4&lw=2&p.whitney-join=2", seconds: 12, still: 0, loopPx: 360, whole: true,
		move: swingKnob("whitney-phase", 0.32, 0.42),
	},
	"hilbert": {
		link: played("lw=2&yz=tri"+strings.TrimPrefix(keysHeard, "&yz=sine"), songChords), warm: chordLead, seconds: 12, still: 1.5, loopPx: 360,
		whole: true, caption: chordNames(songChords),
	},
	"vibration": {
		link: "lw=2&rot=35,30,0", seconds: 6, loopPx: 360,
		move: func(s float64) [][2]string { return knobs("vibration-phase", int(360*s+0.5)) },
	},
	// Scope figures and games.
	"lissajou": {link: "lw=3&gs=3&gc=4&rot=20,30,0", seconds: 8, turn: wholeTurn,
		move: func(s float64) [][2]string {
			r := [][3]int{{3, 2, 5}, {1, 2, 3}, {2, 3, 4}, {4, 5, 6}, {5, 4, 7}, {3, 4, 5}}[min(int(s*6), 5)]
			return knobs("lissajou-a", r[0], "lissajou-b", r[1], "lissajou-c", r[2])
		}},
	"graphicartist": {link: "lw=2&gs=3&gc=4&rot=0,0,0", seconds: 6},
	"pong":          {link: "lw=6&gs=0&gc=4&rot=0,0,0&p.speed=2", seconds: 8, still: 2, aspect: 1.5},
	"scopetext": {link: "lw=5&gs=0&gc=4&rot=0,0,0", seconds: 6, still: 5.9, aspect: 2.4, loopPx: 400,
		move: func(s float64) [][2]string { return knobs("stext-harm", 1+int(63*s*s)) }},
	"scopeclock":  {link: "lw=4&gs=3&gc=4&rot=0,0,0", seconds: 10, still: 8},
	"bounceball":  {link: "lw=2&gs=3&gc=4&rot=0,0,0&tr=2000", seconds: 6, still: 4, aspect: 1.6},
	"bifurcation": {link: "gs=1&gc=4&rot=0,0,0&lw=2", seconds: 3, still: 2.9, aspect: 1.6, warm: 0.3},
	"poincare":    {link: "p.sect-view=2&p.sect-axis=0&gs=1&gc=4&lw=3&rot=0,0,0", warm: 0.8, seconds: 7, still: 6.9},
	// Maps, a parameter swept.
	// The rack draws these two whole, with no point moving, so a constant moves.
	"hyperrossler":   {link: "lw=2&gs=0&gc=4&rot=20,0,0", seconds: 6, warm: 6, turn: wholeTurn, move: swingKnob("hyperrossler-a", 0.25, 0.2)},
	"custom":         {link: "lw=2&gs=0&gc=4&rot=20,0,0", seconds: 6, warm: 6, turn: wholeTurn, move: swingKnob("custom-sigma", 10, 6)},
	"standardmap":    {link: "gs=1&gc=4&rot=0,0,0", seconds: 6, still: 3, move: swingKnob("standardmap-k", 0.4, 1.4)},
	"henon":          {link: "gs=0&gc=4&rot=0,0,0&lw=2", seconds: 6, move: swingKnob("henon-b", 0.3, 0.12)},
	"duffingmap":     {link: "gs=0&gc=4&rot=0,0,0&lw=2", seconds: 6, move: swingKnob("duffingmap-b", 0.2, 0.05)},
	"ikeda":          {link: "gs=0&gc=4&rot=0,0,0&lw=2", seconds: 6, still: 3, move: swingKnob("ikeda-u", 0.7, 0.9)},
	"clifford":       {link: "gs=1&gc=4&rot=0,0,0&tr=60000", seconds: 6, move: swingKnob("clifford-a", -1.4, -1.8)},
	"dejong":         {link: "gs=1&gc=4&rot=0,0,0&tr=60000", seconds: 6, move: swingKnob("dejong-c", 0.32, 0.6)},
	"mira":           {link: "gs=1&gc=4&rot=0,0,0&lw=2", seconds: 6, move: swingKnob("mira-mu", -0.496, -0.43)},
	"tinkerbell":     {link: "gs=1&gc=4&rot=0,0,0&lw=2", seconds: 6, move: swingKnob("tinkerbell-c", 2, 1.9)},
	"hopalong":       {link: "gs=1&gc=4&rot=0,0,0&tr=100000", seconds: 6, move: swingKnob("hopalong-a", -30, -20)},
	"glendinningmap": {link: "gs=1&gc=4&rot=0,0,0&lw=3", seconds: 6, move: swingKnob("glendinningmap-a", 0.5, 0.2)},
	"modifiedmira":   {link: "gs=1&gc=4&rot=0,0,0&lw=3", seconds: 6, move: swingKnob("modifiedmira-a", 0.15, 0.3)},
	"waveletmap":     {link: "gs=1&gc=4&rot=0,0,0&lw=3", seconds: 6, move: swingKnob("waveletmap-a", 0, 1)},
	// Geometry, building itself or changing form.
	"polyhedron": {link: "lw=3&gc=4&p.p=5&p.q=3&rot=20,30,0", turn: wholeTurn, seconds: 6,
		move: swingKnob("polyhedron-morph", 0, 2)},
	"chestahedron": {link: "lw=3&gc=4&rot=20,30,0", turn: wholeTurn, seconds: 6,
		move: swingKnob("chestahedron-morph", 1, 0)},
	"sacred": {link: "lw=2&gc=4&gs=0&rot=0,0,0", seconds: 6, still: 5.8,
		move: func(s float64) [][2]string { return knobs("sacred-morph", math.Min(1, 0.06+s*1.2)) }},
	"nestedcube": {link: "lw=3&gs=3&gc=4&rot=20,30,0", turn: wholeTurn, seconds: 5},
	"globe":      {link: "lw=2&gc=4&rot=30,20,0", turn: wholeTurn, seconds: 6, move: swingKnob("globe-twist", 0, 2)},
	"torus": {link: "lw=2&gc=4&rot=50,0,0", seconds: 6,
		move: func(s float64) [][2]string {
			return knobs("torus-roll", fmt.Sprintf("%.2f", 2*math.Sin(2*math.Pi*s)), "torus-r", fmt.Sprintf("%.2f", swing(0.5, 1.1, s)))
		}},
	"magnetosphere": {link: "lw=3&gc=4&rot=20,20,0", turn: wholeTurn, seconds: 6},
	"remainder": {
		link: "lw=2&p.remainder-seq=5&p.remainder-mod=200", seconds: 12, still: 0, loopPx: 360, whole: true,
		move: swingKnob("remainder-times", 2, 5),
	},
	"curlicue": {
		link: "z=20&lw=2&p.curlicue-steps=5000", seconds: 12, still: 0, loopPx: 360, whole: true,
		move: swingKnob("curlicue-fine", 0.1, 0.4),
	},
	"oscilloscope": {
		link: "ivm=lorenz&p.oscilloscope-input=1", seconds: 5, aspect: 1.25,
	},
	"turtle":     {link: "z=-60&lw=4&gs=3&gc=4&p.trail=2&rot=20,30,0", warm: 1.5, seconds: 10, still: 8},
	"stlfile":    {link: "gs=1&gc=4&rot=20,30,0&p.builtin=module-2slot", turn: wholeTurn, seconds: 6},
	"video":      {link: "rot=-18,28,0", turn: [3]float64{0.15, 0.45, 0}, rock: true, seconds: 5, aspect: 1.5},
	"videocube":  {link: "ivm=globe&p.faces=1&p.edges=1&gc=8&rot=25,-35,0", turn: [3]float64{0.15, 0.6, 0}, rock: true, seconds: 8, aspect: 1.5, move: swingKnob("videocube-open", 0, 1)},
	"ruttetra":   {link: "gc=8&lw=2&rot=-40,0,0", turn: [3]float64{0.2, 0.4, 0}, rock: true, seconds: 5, aspect: 1.2},
	"scanimate":  {link: "tx=SCAN+IMATE&p.scanimate-sect=2&p.scanimate-rate=0.35", turn: [3]float64{0.15, 0.35, 0}, rock: true, seconds: 5, aspect: 1.5},
	"slowscan":   {link: "rot=-18,28,0&mx=rl.cl:0,rr.cr:0,rl.fx,rr.fx&svs=robot36", turn: [3]float64{0.15, 0.45, 0}, rock: true, warm: 37, seconds: 5, aspect: 1.5},
	"videomusic": {link: "lw=4&gs=0&gc=4&rot=0,0,0&p.shape=2&p.horiz=1&p.vert=1&p.gainl=0.75&p.gainr=0.4&p.contl=0.8&p.contr=0.8", sound: bandSound, warm: 1, seconds: 8, still: 3.1, aspect: 1.3},
	"colorcloud": {link: "z=-60&rot=18,30,0", turn: wholeTurn, seconds: 6},
	"waveform3d": {link: "rot=22,32,0", turn: [3]float64{0.15, 0.6, 0}, rock: true, seconds: 5, aspect: 1.4},
	"shader":     {link: "p.pick=2", gpu: true, whole: true, sound: bandSound, warm: 1, seconds: 5, still: 2.1},
	// Others, and the terminals.
	"recurrence": {sound: bandSound, warm: 3, seconds: 6, still: 3},
	"termanim":   {link: "rot=0,0,0&tn=flow", realTime: true, warm: 3, seconds: 6, still: 3, aspect: 1.62},
	"terminal": {link: "rot=0,0,0", realTime: true, warm: 1.5, seconds: 8, still: 7.5, aspect: 1.5, loopPx: 360, typed: []typedText{
		{-0.5, "ls"}, {-0.2, "\n"}, {1.4, "cat notes.txt"}, {2, "\n"}, {3, "seq 1 6 | sort -r"}, {4, "\n"}, {5, "echo three to two"}, {6, "\n"},
	}},
	"hostterm": {link: "rot=0,0,0", realTime: true, warm: 3, seconds: 9, still: 8.5, aspect: 1.5, loopPx: 360},
	"desk": {link: "p.style=glass&rot=10,20,0", realTime: true, warm: 4, seconds: 6, turn: [3]float64{0.1, 0.45, 0}, rock: true, loopPx: 360, typed: []typedText{
		{-3.4, "apps\n"}, {-2.4, "open plasma; open cube; open flow\n"},
	}},
}

// dimFlows are the flows whose stills are too thin and dark at the pages'
// size in the figure renderer's one-pixel line and the colors their turn
// gives them. Their loops, which carry on drawing, are left as they were.
var dimFlows = []string{
	"sprottjerk", "shimizumorioka", "chenlee", "rikitake", "hindmarshrose", "wangsun",
	"rabinovich", "dequanli", "newtonleipnik", "finance", "bouali",
}

// noise is a repeatable white noise.
func noise() func() float64 {
	x := uint32(2463534242)
	return func() float64 {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		return float64(x)/float64(1<<31) - 1
	}
}

// bandSound is a small band: a bass, chords with overtones that change every
// second, and a drum on the half second.
func bandSound() func(t float64) (l, r float64) {
	white := noise()
	chords := [][]float64{{110, 220, 261.63, 329.63}, {87.31, 174.61, 220, 261.63}, {130.81, 196, 261.63, 329.63}, {98, 196, 246.94, 293.66}}
	return func(t float64) (l, r float64) {
		t += 64
		c := chords[int(t)%len(chords)]
		fade := math.Exp(-1.2 * math.Mod(t, 1))
		var s float64
		for i, f := range c {
			for h := 1.0; h <= 8; h++ {
				s += 0.07 * fade / h * math.Sin(2*math.Pi*f*h*t+float64(i))
			}
		}
		b := math.Mod(t, 0.5)
		s += 0.35 * math.Exp(-14*b) * math.Sin(2*math.Pi*(50*b+3*(1-math.Exp(-30*b))))
		n := white()
		q := math.Mod(t+0.25, 0.5)
		s += 0.1*n*math.Exp(-40*q) + 0.004*n
		return s, s
	}
}

// figureSound is a scope's: two tones whose ratio steps through the plain
// intervals, a little out of tune so that the figure rolls.
func figureSound() func(t float64) (l, r float64) {
	ratios := [][2]float64{{1, 2}, {2, 3}, {3, 4}, {3, 5}}
	return func(t float64) (l, r float64) {
		a := ratios[int(t/2+8)%len(ratios)]
		return 0.6 * math.Sin(2*math.Pi*60*a[0]*t), 0.6 * math.Sin(2*math.Pi*(60*a[1]+0.15)*t)
	}
}

// portraitVariant is another face of a model, that one still cannot show
// alongside the first: its picture, <key>-<suffix>.jpg, and the head of its
// column on the model pages.
type portraitVariant struct {
	suffix, head string
	rackPortrait
}

// modelVariants are the models' other faces. The turtle is why they exist:
// the same integer sequence walked in two dimensions and in three are not
// the same figure, and showing only the 3-D one hides half of what the mode
// does. Its modulus matters as much. Classifying the Fibonacci walk with
// pisano.Classify for m = 2..40 says the default 25 is one of the open ones,
// which drift. 30 closes after two passes with a half turn, 120 terms.
var modelVariants = map[string][]portraitVariant{
	"turtle": {
		{"2d", "in 2-D (mod 30, closed)", rackPortrait{link: "z=-30&p.dim=2&p.mod=30&lw=3&gs=3&gc=4&rot=0,0,0", warm: 20}},
		{"dragon", "folding paper: the dragon curve", rackPortrait{link: "p.turtle-seq=5&p.turtle-dim=2&p.turtle-tint=6&p.turtle-turn=1&lw=2&gs=3&gc=4&z=-30&rot=0,0,0", warm: 4}},
		{"koch", "the Thue-Morse sequence at 60 degrees: the Koch curve", rackPortrait{link: "p.turtle-seq=6&p.turtle-dim=2&p.turtle-angle=60&p.turtle-tint=6&lw=2&gs=3&gc=4&z=-30&rot=0,0,0", warm: 4}},
	},
	"remainder":      {{"order", "the Fibonacci numbers, MOD 25", rackPortrait{link: "lw=2"}}},
	"curlicue":       {{"golden", "the turn growing by the golden ratio", rackPortrait{link: "lw=2&p.curlicue-turn=0.618&p.curlicue-fine=0.034&p.curlicue-steps=2000"}}},
	"lorenz":         {{"swarm", "as a swarm (POINTS S)", rackPortrait{link: "sw=1&gc=4&rot=20,60,0", warm: 8}}},
	"hopalong":       {{"density", "density (POINTS D)", rackPortrait{link: "dn=1&gc=4", warm: 8}}},
	"clifford":       {{"density", "density (POINTS D)", rackPortrait{link: "dn=1&gc=4", warm: 8}}},
	"dejong":         {{"density", "density (POINTS D)", rackPortrait{link: "dn=1&gc=4", warm: 8}}},
	"chestahedron":   {{"sphere-top", "inside its sphere, from above", rackPortrait{link: chestSphereTop}}},
	"polyhedron":     {{"2d", "dim 2: the pentagon, kis −0.43: a pentagram", rackPortrait{link: dimTwoLink("p.p=5&p.kis=-0.43")}}},
	"globe":          {{"2d", "dim 2: the circle", rackPortrait{link: dimTwoLink("")}}},
	"torus":          {{"2d", "dim 2: the annulus, 6 stacks", rackPortrait{link: dimTwoLink("p.stacks=6&p.slices=6")}}},
	"nestedcube":     {{"2d", "dim 2: the squares", rackPortrait{link: strings.Replace(dimTwoLink(""), "gs=0", "gs=3", 1)}}},
	"symmetricicon":  {{"density", "density (POINTS D)", rackPortrait{link: "dn=1&gc=4", warm: 8}}},
	"symmetricquilt": {{"density", "density (POINTS D)", rackPortrait{link: "dn=1&gc=4", warm: 8}}},
}

// chestSphereTop is the link fields of the Chestahedron's sphere from above:
// FORM sphere, turned 90° about X, auto-rotate off.
const chestSphereTop = "z=41&ar=0&p.form=3&lw=3&gc=4&rot=90,0,0"

// dimTwoLink is a geometry model's DIM 2 link fields, with any of its own
// added first: the flat figure is drawn face-on and held still, because a flat
// figure turning shows its edge half the time.
func dimTwoLink(own string) string {
	if own != "" {
		own += "&"
	}
	return own + "p.dim=2&ar=0&lw=3&gs=0&gc=4&rot=0,0,0"
}

// turnOnly are the models whose loops only turn, having nothing of their own
// that moves: no knob changes their form and no signal drives them.
var turnOnly = map[string]string{
	"nestedcube":    "two cubes and nothing else",
	"magnetosphere": "a fixed set of field lines",
	"stlfile":       "a solid read from a file",
	"video":         "a test card, of which only a spot moves",
	"slowscan":      "a received test card, of which only a spot moves",
}

// fullFrame are the pictures that reach the edges of the frame because what
// they show is a whole screen.
var fullFrame = map[string]bool{
	"spectrogram": true, "recurrence": true, "shader": true, "rta": true, "xfer": true,
	"termanim": true, "terminal": true, "hostterm": true, "desk": true, "ruttetra": true, "scanimate": true, "video": true, "slowscan": true,
	"oscilloscope": true,
}

// openingStills are the flows whose still is their opening view: at the render's
// own pose and colors they are one hue, or nearly edge-on.
var openingStills = []string{
	"rossler", "lorenz", "aizawa", "halvorsen", "chen", "burkeshaw", "lu", "lorenzmod2", "simone",
	"lorenz84", "duffing", "sprottb", "sprottc", "sprottf", "sprottg", "sprotti",
	"sprottj", "sprottk", "sprottn", "sprotto", "sprottq", "sprottr", "sprotts",
}

// openingLink is the link fields of a model in its opening view.
const openingLink = "op=1&lw=2"

// flowLinks are the flows whose loops drifted off or stayed small in the
// figure renderer's frame, and those whose still needs a pose of its own.
var flowLinks = map[string]string{
	"dequanli":     "p.dequan-e=65&lw=2&gs=1&gc=4&rot=20,0,0",
	"moorespiegel": "lw=2&gs=0&gc=4&rot=-90,50,90",
	"chua":         "lw=2&gs=0&gc=4&rot=90,0,0", "arneodo": "lw=2&gs=0&gc=4&rot=20,0,0",
	"finance": "z=-30&lw=2&gs=1&gc=4&rot=20,0,0", "bouali": "z=-55&lw=2&gs=1&gc=4&rot=20,0,0",
	"wangsun": "z=-30&lw=2&gs=0&gc=4&rot=90,0,0",
}

// pictureSources are the gradient sources of the models pictured as their own
// Picture says, where the rack's, Z, does not run across the figure: a flat one,
// or one whose corners are all at its ends.
var pictureSources = map[string]int{"quasicrystal": 1, "polychora": 3}

// rackPortraitOf is how the rack pictures key, and whether it does.
func rackPortraitOf(key string) (rackPortrait, bool) {
	if p, ok := rackPortraits[key]; ok {
		return p, true
	}
	if p := attractor.ModelOf(key).Picture; p.Knob != "" {
		source := ""
		if gs, ok := pictureSources[key]; ok {
			source = "gs=" + strconv.Itoa(gs) + "&"
		}
		return rackPortrait{link: source + "gc=4&rot=" + poseLink(p.Pose), turn: wholeTurn, seconds: 6, move: swingKnob(p.Knob, p.From, p.To)}, true
	}
	if slices.Contains(openingStills, key) {
		return rackPortrait{link: openingLink, warm: 8, figureLoop: true}, true
	}
	link, own := flowLinks[key]
	dim := slices.Contains(dimFlows, key)
	if !own && !dim {
		return rackPortrait{}, false
	}
	if !own {
		link = "lw=2&gs=1&gc=4&rot=20,0,0"
	}
	return rackPortrait{link: link, turn: wholeTurn, warm: 6, seconds: 6, figureLoop: dim}, true
}

// roomSound is noise on the left and on the right the same noise as a wall
// sends it back, later and quieter, the wall coming closer and going again.
// The echo is nearly as loud as the sound, so that the notches it cuts are deep
// and are seen to move.
func roomSound() func(t float64) (l, r float64) {
	white := noise()
	past := make([]float64, 512)
	i := 0
	return func(t float64) (l, r float64) {
		n := 0.3 * white()
		past[i%512] = n
		far := int(swing(8, 120, math.Mod(t+roomSeconds, roomSeconds)/roomSeconds))
		d, e := past[(i+512-6)%512], past[(i+512-6-far)%512]
		i++
		return n, 0.55*d + 0.45*e
	}
}

// roomSeconds is how long the wall takes to come and go.
const roomSeconds = 7

// pagePictures are the models whose picture is one of the page, which the
// portraits leave as it is, and why.
var pagePictures = map[string]string{
	"lattice":     "the page draws the cells' edges and faces, the native rack their points",
	"spectrogram": "it takes minutes of music to fill, and was photographed over a song",
}

// pageLink is the link a reader opens: without the camera move closer, which
// the capture's own framing undoes and the page, half under its panel, would
// show as a figure cut off.
func (p rackPortrait) pageLink() string {
	var kept []string
	for f := range strings.SplitSeq(p.link, "&") {
		if z, ok := strings.CutPrefix(f, "z="); !ok || strings.HasPrefix(z, "-") {
			kept = append(kept, f)
		}
	}
	return strings.Join(kept, "&")
}

// poseLink is a pose as a link's rot field has it, in whole degrees.
func poseLink(pose [3]float64) string {
	var out [3]string
	for i, a := range pose {
		out[i] = strconv.Itoa(int(math.Round(a * 180 / math.Pi)))
	}
	return strings.Join(out[:], ",")
}

// poseAngle is model key's own pose as render's --angle takes it, "" for a
// model without one. A published flow's is the side it opens on.
func poseAngle(key string) string {
	p := attractor.ModelOf(key).Picture.Pose
	if f := dynamics.NamedFlowFor(key); f != nil {
		for i, degrees := range f.Pose {
			p[i] = degrees * math.Pi / 180
		}
	}
	if p == [3]float64{} {
		return ""
	}
	var out [3]string
	for i, a := range p {
		out[i] = strconv.FormatFloat(a, 'g', -1, 64)
	}
	return strings.Join(out[:], ",")
}
