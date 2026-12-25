# Scenes

A scene is a small Go program, compiled to wasm, that says what the rack
shows over time. It picks the models, turns their controls, turns them and
fades between them, with every layer drawn by a rack of its own. It can
carry its own music, as a recording or as a synthesizer and a score, and it
can follow whatever sound it is fed at the same time.

```
chaosrack render --scene loop.wasm -o loop.mov
chaosrack scene info loop.wasm
chaosrack serve --scene loop.wasm
```

Twenty-two examples are in `scenes/`, among them these.

- `showreel` is what a chaosrack can do in 81 seconds, as the story of one
  beam. A spot becomes a ring, the knots of a few chords and the rack's own
  name, all of it the sound itself on the XY scope. Then the drums come in
  and the line runs through attractors, the models that draw the music, four
  pieces of mathematics and a grid of sixteen models that change on every
  beat, and the sound writes the name once more over the whole picture. It ends
  as a spot, and the rack comes up under it to be played. Watch
  it at
  <https://chaosrack.magnetosphere.net/?scene=/scenes/showreel.wasm&panel=rise>.
  It has fast cuts and flickering light.
- `embeddings` is Takens and then the polar embedding, drawn by whatever sound
  it is fed and played by their own knobs. The knobs turn on the phrases of a
  146 second track at 142 BPM, which it does not carry, so give it one with
  `--audio-file`. The two models trade places unseen, and DRIVE then swells
  the cloud into a sphere.
- `takens` is Takens alone on the same track. The sound moves the figure all
  the time, so the rack stands still and turns to another side now and then.
- `embedding-grid` is sixteen embeddings of the one sound, each cell with
  settings of its own that never change, half of them lines and half points.
- `monkeyrag` is a monkey at the rack while it plays the Maple Leaf Rag: other
  models, knobs and synth voices at random, the same every time, between a wall of
  knobs and the rack's name.
- `orbit` is a 12 second loop with no sound.
- `pulse` follows the sound of `--audio-file`: hits, the bass's clock and
  the beat.
- `nightdrive` plays its own music from `pkg/scenekit/synth` and moves on
  its notes, with three controls.
- `intervals` and `spectra` are drawn by the models that draw sound itself,
  not by attractors the sound moves. In `intervals` two sines a just
  interval apart trace that ratio's Lissajous figure on the XY scope, and in
  `spectra` a groove builds while the waterfall, the octave bands, the
  recurrence plot and the spectrogram take turns drawing it.
- `tunnel` shows the frame effects: Thomas folded four ways by the mirror,
  its trails drawn into a turning tunnel by feedback, glowing with bloom.
- `radio` is for a stream it does not make, such as a radio station. It
  holds one of the models drawn from sound, then moves to the next on a
  strong beat, and its glow follows the level. Each look waits in a hidden
  layer, so a spectrogram has its history when it is shown.
- `chaos-tour` is a 48 second loop in four parts: Lorenz with ρ swinging
  across the onset of chaos at 24.74, Duffing with its forcing climbing
  through period doubling, three Clifford sets drawn as density, and chords
  drawn as Lissajous knots. It shows every kind of transition: each part
  comes in its own way, and the Clifford sets and the chords morph.
- `first-light` is night to dawn and back in 64 seconds, with its own score.
  Thomas' b is the time of day: a lone loop in a window of order at night,
  a knot before dawn, the labyrinth of b 0.08 when E minor turns to E
  major at sunrise, and a pinwheel, another window, at dusk. The bells
  light the sky and the colors go from night blue through gold and back.
- `parameter-space` is a 32 second D minor groove that travels a closed
  path through Clifford's four parameters, so the figure melts from shell
  to wings to horns and back. The path's one periodic window, where the
  picture all but vanishes, falls on the break, so picture and music go
  dark together before a kaleidoscope and a feedback tunnel.
- `transitions` shows every transition, one per part of a 48 second loop
  at 120 BPM: a cut, a dissolve, fades through black and through amber, a
  zoom, wipes from the left, on the diagonal and from the top, and a morph
  of Thomas' b on a cue. Each change is asked for a beat early and waits for
  the bar, so it lands on a downbeat with a crash.
- `masks` is a 77 second loop at 124 BPM that comes into each of its
  twenty parts another way: through each of the sixteen mask shapes, the
  last a petal swirl the scene carries as a PNG, and by pixelate, ripple,
  glitch and slit scan. It ends on three split screens: blinds of Lorenz
  and Thomas, an iris of Clifford inside Halvorsen, and noise between
  Dadras and Aizawa.
- `keyslides` slides a hand along the rack's Keys through every synth
  preset, two octaves at 4, 8, 16 and 32 keys a second and a chromatic
  flurry at 48, while Takens draws the rack's own sound. It is 99 seconds
  and not a loop, so give it `--duration 99`.
- `rounds` builds a slow waltz on the Looper, one part at a time, in pure
  tuning. Each part is a Sound Tube drawn from its own sound in its own
  color, large as it comes in and then beside the others, and at the end the
  four wind through each other. Captions say what is happening. It is not a
  loop, so give it `--duration 72`.
- `adrift` plays one bar over and over while the Wander module moves its
  tone, and draws that voltage as a scope would. The voltage never repeats, so
  neither does the bar, until LOOP holds it on a closed path. Let go, it comes
  apart again. It is not a loop, so give it `--duration 63`.

## Writing one

A scene is a main package that imports `pkg/scenekit` and registers its
functions from a package variable, because a WASI reactor never runs main.

```go
package main

import "github.com/0magnet/chaosrack/pkg/scenekit"

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{Title: "Loop", LoopSeconds: 12}
}

func frame(in scenekit.In) scenekit.Out {
	return scenekit.Out{Layers: []scenekit.Layer{{
		Model: "lorenz",
		Set:   map[string]any{"lorenz-r": scenekit.Lerp(26, 34, scenekit.Swing(in.Phase))},
		Pose:  scenekit.Turn(in.Phase, [3]float64{0.6, 0, 0}, [3]int{0, 1, 0}),
	}}}
}

func main() {}
```

Go or TinyGo builds it.

```
GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o loop.wasm .
tinygo build -target=wasip1 -buildmode=c-shared -no-debug -o loop.wasm .
```

TinyGo's build is a quarter of the size and runs a synth several times
faster. `nightdrive` is 1 MB from TinyGo and 4.5 MB from Go, and its 16
seconds draw in 30 s against 49 s at 640×360. Both make the same sound to
the sample.

## The plan

`Init` is told the frame rate, the size, the sample rate and the models a
layer may name. It answers with a `Plan`, which says what the scene is and
what it needs. `chaosrack scene info` prints it.

- `Title`, `Credit`, `Description`, `License`, `Categories` and a
  `Thumbnail` asset say what it is, for a library.
- `LoopSeconds` makes it a loop. A render with no length draws one loop,
  after drawing it once unrecorded so its trails are as full where it starts
  as where it ends. `In.Phase` runs from 0 up to 1 over it.
- `Seconds` is how long a scene that is not a loop lasts. A render with no
  length draws that much, and a set plays it that long.
- `BPM` and `BeatOffset` give the tempo, which then counts exactly instead
  of being detected.
- `Controls` are knobs for whoever plays it: sliders, toggles and choices,
  each with a default and a range. `render --control name=value` turns them,
  and the values arrive in `In.Controls`.
- `Spectrum` and `Wave` ask for the spectrum and waveform at that many
  values.
- `Track` names a recording the scene carries, and `Synth` says it makes
  its own sound.
- `Background` is the color under the layers.
- `Rack` has the rack itself come up under the scene, below.

`ABI` is filled in by scenekit. A host refuses a scene built for a later one.

## Sound

A scene hears up to four sounds, by name in `In.Sound`.

| name | what it is |
|---|---|
| `in` | what the host feeds: `--audio-file`, `--signal`, or what is playing with `--audio` |
| `track` | the scene's own recording |
| `synth` | what the scene's `Audio` function made |
| `mix` | the three together |

The host measures each one every frame. Nothing about where the sound comes
from reaches the scene, only what it is doing now, so the same scene follows
a whole song, a clip of one, or sound not yet played.

```
chaosrack render --scene pulse.wasm --audio 30 -o set.mp4
```

draws 30 seconds of what is playing as it plays, and `--audio 0` until
Ctrl+C. `Setup.Live` is then true and `Setup.Seconds` may be 0. A loop is
drawn once before the recording starts, and the render runs as long as the
recording, not the loop.

- `Level`, `Bands`, `L` and `R` are the loudness, overall, in eight bands
  low to high and on each side, each against its own recent peak. They are
  what the Mod matrix routes.
- `Hit` and `Hits` jump to 1 on a sudden rise and fall quickly: a drum, a
  pluck.
- `Presence` is slow, high while a band has been strong for a few seconds.
- `Relative` is each band against its own average over several seconds, 1
  usual, 0.7 quiet, 1.3 loud.
- `Clock` and `Clocks` are seconds that pass faster the louder the sound or
  band and stop in silence: motion that follows the sound smoothly, because
  a clock never jumps back the way a level does.
- `Spectrum` and `Wave` when the plan asks.

`Bass()`, `Mid()` and `High()` group the bands below 160 Hz, to 2 kHz and
above.

`In.Beat` is the tempo. With `Plan.BPM` it counts exactly. Without, it is
detected in `mix`: the onset strength is measured on its own 10 ms hop,
whatever the frame rate, the tempo is the strongest period of its
autocorrelation between 60 and 200 BPM, and the beat's phase is the comb of
that period holding the most onset. `Count` is beats with the fraction,
`On` is 1 on a beat, and `Sine` and `Of` are waves and bar positions on it.
A detected beat cannot know which beat begins a bar, so a scene that needs
bars gives a BPM.

`In.T` is the clock to move by, and `In.DT` the seconds since the last
frame. Live, frames come unevenly, so motion is worked out from `T` and
`DT`, never by counting frames. `Envelope` takes `DT` for the same reason.

## Carrying music

A scene can carry a recording. `chaosrack scene pack` cuts it to the
stretch the scene plays and encodes it as Opus, so it carries only what it
uses.

```
chaosrack scene pack song.flac --start 61.5 --length 16 -o track.opus
```

```go
//go:embed track.opus
var track []byte

var _ = scenekit.Use(scenekit.Scene{
	Init: func(scenekit.Setup) scenekit.Plan {
		return scenekit.Plan{LoopSeconds: 16, Track: &scenekit.Track{Asset: "track.opus", Loop: true}}
	},
	Frame:  frame,
	Assets: map[string][]byte{"track.opus": track},
})
```

A 16 second track at 96 kb/s is about 200 KB. The host decodes it, with
ffmpeg in a render. A scene with a song in it is a copy of that song, so
handing it to others needs the rights to the music.

Or a scene can carry a synthesizer and a score, kilobytes for a whole
track, as a demoscene intro does. `pkg/scenekit/synth` has two oscillators
a voice, a resonant filter with its own envelope, a pitch sweep for drums,
a tempo-synced ping-pong delay and a small reverb, with patches for a kick,
snare, hat, bass, lead, pad and pluck.

```go
var song = &synth.Song{BPM: 120, Beats: 16, Parts: []*synth.Part{
	{Name: "kick", Patch: synth.Kick(), Notes: synth.Steps("X...x...X...x...", 36, 0.25)},
	{Name: "bass", Patch: synth.Bass(), Notes: synth.Melody("a1 . a2 a1 . f1 f2 .", 0.5)},
}}

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame, Audio: song.Audio(48000)})
```

A song is addressed by its sample position, so it plays the same every
time and a loop wraps without a seam. `song.Level("kick")` and
`song.Since("kick")` tell the visuals how loud a part is and how long since
its last note, so a scene moves on the notes themselves, not on a measure
of the sound.

## A layer

Each frame a scene answers with its layers, bottom first. A field a layer
leaves out keeps what it had, so a scene names only what moves.

- `Model` is a key from `chaosrack models`. Changing it clears what was set
  for the last model.
- `Set` takes the ids `chaosrack render --params` lists.
- `Pose` is the X→Y→Z euler pose in radians.
- `Route` takes what `--mod` takes, `source~bands~depth[~shape]`.
- `Listen` is which sound the layer's rack hears, `mix` by default.
- `Fade` is 0 for a layer shown fully and 1 for one hidden.
- `Blend` is `add`, `screen`, or `over`, which keys the layer from its black
  as `render --alpha` does.
- `Shader` names the shader the layer's Shader model draws: a carried one
  (`plasma`) or a shader file in the scene's `Assets`. It is the model with
  `Model: "shader"`, and behind another with `Set: {"bg-visual": "shader"}`.
  `ShaderSet` turns the shader's own controls by name. Shaders draw on the
  GPU: in the page, and in `render` with the Gio build on Linux, as
  docs/shaders.md says, which has the format too. `scenes/glowfield` puts one behind Lorenz.

## Playing the Keys

`Out.Keys` plays notes on the Keys, the rack's own synthesizer, which the
page's keyboard plays. Each `KeyNote` is a key (`Midi`), how hard
(`Vel`, 127 when 0), when it starts in seconds from the start of the
frame it is sent with (`At`), how long it is held (`Len`) and which
layer's rack plays it (`Layer`). render plays each on the sample it
falls on, through the same voices as the native rack.

A layer sets its rack's synth like any other control: `Set` takes
`syn-preset` and each `syn-*` knob and `keys-lvl`. A preset turns every
knob, so set it in a frame before the knobs it should not override.

A scene can press the Looper's buttons. Set `loop-rec` to 1 for a frame and
to 0 after it, for each press. `loop` set to what a link carries as `loop=`
loads finished layers, stopped, and one press of `loop-rec` then plays them.

`ListenSpeakers` on a layer has its rack hear its own speakers as well as
the sound named by `Listen`, as the page's rack hears the machine it
plays on. An audio model, Takens or the XY, then draws the Keys. Unlike
the other fields of a layer it is read every frame, and false is off.

`scenekit.KeySlide` is a hand dragged along the keyboard, a glissando.
Its notes are the ones a drag across the page's keyboard sounds: the keys
crossed since the last pointer event are short notes spread over
`keysynth.GlideSpan`, and the key landed on is held until the pointer
leaves it. `White` crosses only the white keys. `KeyNotesDue` hands a
frame the notes that start in it.

```go
var notes = scenekit.KeySlide{From: 48, To: 72, Seconds: 1.5, Curve: scenekit.CurveLinear, White: true}.Notes()

func frame(in scenekit.In) scenekit.Out {
	return scenekit.Out{
		Layers: []scenekit.Layer{{Model: "takens", Set: map[string]any{"syn-preset": "epiano"}, ListenSpeakers: true}},
		Keys:   scenekit.KeyNotesDue(notes, in),
	}
}
```

`render --set` turns every layer's rack before the scene turns anything,
so a scene can be drawn with a tab's settings:

```
chaosrack render --scene loop.wasm --set takens-tau=72 --set gradient-colors=4 -o loop.mp4
```

The page plays `Out.Keys` for a scene whose plan has a `Rack`, and has
its rack hear the Keys for the whole of it. For any other scene the page
does neither, and the standalone player never does. Render the scene to
hear them.

## A model in each cell

On a grid (`view-n`) every cell can draw a model of its own. `Set`
`grid-cells` gives them all at once, in the form a page link's `cs=` has:

```go
Set: map[string]any{
	"view-n":     2, // four cells
	"grid-cells": "B:.m:aizawa;C:.m:hopf,rings:12;D:.m:harmony,.gc:4",
}
```

Cells are lettered from the top left. `.m` is the cell's model, `.gs`,
`.gc`, `.rf` and `.ps` its color source, map, period and shift, and any
other name is one of the model's knobs without the model's own name in
front. A cell left out draws the layer's model, and what a cell does not
say it has from the rack. An empty text gives every cell back. A cell or
a model there is none of stops the render.

## Ending in the rack

A scene can end in the instrument that played it. With `Rack` in its plan
the page keeps the panel below the window, and the scene brings it up
when it likes:

```go
scenekit.Plan{Seconds: 80, Rack: &scenekit.RackRise{Module: "Keys"}}

scenekit.Out{RackUp: scenekit.Ease((in.T - 74) / 2)} // from 74 s to 76 s
```

`RackUp` is 0 with the panel out of sight and 1 with it all the way up.
Its rows come out of the dark one after another, and the picture moves up
into the room it leaves. `Module` is the module at the panel's top. It is
the real panel: it turns and plays from the moment it is seen.

The page gets the panel ready when it first leaves 0, which takes a slow
machine a second or more. Set it to 0.001 over a still picture a few beats
before the rise and after the last change of model, so that the rise does not
pay for it.

After `Seconds` the scene lets go. The model and its controls stay as the
last frame had them, and the Keys go to the speakers and to the rack, so
that a Takens or an XY draws what is played on them.

A browser lets a page make sound only after a press. Until then such a
scene holds its first picture and the page says "click to begin".
`?panel=rise` keeps the panel below the window from the start, before the
scene is loaded:

```
/?scene=/scene.wasm&panel=rise
```

The ▤ button in the corner brings the panel up at once. `render` draws the
same panel rising in the video, but on Windows and in the standalone player
there is no panel and the scene plays alone.

## Captions

`Out.Caption` writes a few words over the finished frame, in plain letters
on a dark band. `Position` is bottom, top or middle, `Size` a multiple of
the usual height, and `Fade` runs from 0, shown, to 1, hidden, so a scene
brings its words in and out itself. render and the page draw it, and the
standalone player does not. With the panel up (`RackUp`), the words stand
over what is left of the picture, and are larger there.

## Effects

`Out.FX` works on the whole frame once every layer is laid down, in this
order.

- `Feedback` keeps this much of the last frame, 0 to 1, under the new one.
  The last frame is grown by `Zoom` about the center and turned by `Turn`
  radians first, as MilkDrop warps its frame, so trails drift outward and
  spin. It is kept by lighten, not add, so it fades and a background never
  builds up.
- `Mirror` folds the frame: `x` puts the left half's reflection on the
  right, `y` the top's on the bottom, and `xy` both.
- `Bloom` adds a blurred copy of the bright parts, 0 to about 2. It comes
  after the frame is kept for feedback, so a glow never feeds itself.

Nil `FX` is no effect. `scenes/tunnel` uses all three. At 1920 by 1080
they cost about 50 ms a frame on 8 cores in a render. The page draws
them on the GPU (`pkg/attractor/scenefx_js.go`).

## Transitions

`Out.Transition` says how the picture goes when the shown layer's model
changes. The old picture is held as it last was, effects and all, and given
up over the new one, which plays from the start.

```go
return scenekit.Out{Layers: layers, Transition: &scenekit.Transition{Kind: scenekit.TransitionWipe, Seconds: 1.5}}
```

| `Kind` | what it does |
|---|---|
| `dissolve` | the old picture fades out over the new. The default |
| `fade` | the old picture fades to `Color` (black when empty), and `Color` to the new |
| `zoom` | the old picture grows to `Zoom` times its size (4 when 0) as it fades, laid under the new by lighten, as feedback lays its last frame |
| `wipe` | an edge sweeps across, the new picture behind it. `Angle` is the way it travels in radians: 0 from the left, π/2 from the top |
| `morph` | each number the layer sets glides, eased, from its old value to its new one. Between two models it dissolves |
| `cut` | no transition |
| `mask` | the new picture shows through `Mask` as its threshold sweeps from 0 to 1: a luma wipe (see Masks below). An iris when `Mask` is nil |
| `pixelate` | the old picture grows into blocks, up to a twentieth of the longer side, the new one takes their place at the coarsest, and the blocks shrink away. Each block is the brightest of sixteen samples mixed with their mean, so thin lines stay lit |
| `ripple` | a ring wave pushes both pictures outward and back from the center while the old one dissolves into the new |
| `glitch` | the colors split apart and bands of the picture slide sideways in a new pattern 14 times over, each of 24 bands flipping to the new picture at its own moment |
| `slitscan` | a slit sweeps from the left, freezing each column of the new picture as it passes, so its motion is smeared across the frame, and the frozen columns then dissolve into the live picture |

`Seconds` is how long it lasts, 1 when 0.

The transition is read on the frame the model changes, so a scene can give
the same one every frame. Nil is a cut, as before transitions, and a host
from before them cuts.

`Cue` starts the transition when it changes, without a model change: a
morph between two settings of one model, or a fade through black between
two parts. Give each part its own cue and keep it the same through the
part, or a new cue cuts short the transition before it.

`Beats` waits for the beat. A change, of model or of cue, shows on the
next whole multiple of `Beats` in `In.Beat.Count`, and the host keeps
drawing the layers from before it until then, so a scene can ask for a new
model on any frame and have it land on the bar:

```go
out.Transition = &scenekit.Transition{Kind: scenekit.TransitionWipe, Beats: 4}
```

With no tempo, a `Plan.BPM` of 0 and no beat heard, it changes at once. A
detected beat does not know where a bar starts, so a scene that waits for
the bar gives a BPM. A set's crossfades are timed by its `--each` and do
not wait for the beat.

`chaos-tour` uses them all. Each part comes in its own way: Lorenz wipes
in over the last Lissajous knot, Duffing dissolves in, Clifford comes up
from black and the knots come out of a zoom through Clifford. Within a
part, Clifford's three parameter sets and the three chords' ratios morph
one into the next.

`transitions` shows them one at a time, with nothing else changing, so each
can be watched on its own: a cut, a dissolve, fades through black and
amber, a zoom, three wipes at different angles, and a morph on a cue.

render, the page and the player draw a transition from the same numbers
(`scene.TransitionUniforms`), the page and the player on the GPU with one
shader (`linedraw.TransitionFragment`) and render on the CPU
(`scene.TransitionCanvas`), so they look alike. What differs:

- The page draws at the screen's size, so a wipe's soft edge, 4% of the
  longer side, is wider in pixels there.
- The page's zoom samples the held picture bilinearly on the GPU, and
  render with feedback's own warp, a half pixel apart at the center.
- The page times a transition by its audio clock, frame by frame. render
  times it by the scene's time, which is the same clock counted in frames.
- A slit scan freezes the columns its slit passed since the last frame
  drawn, so its strips are as wide as the slit moves in a frame: a page
  drawing 60 frames a second cuts finer strips than a render at 30.

A shown layer is not a model change when the scene crossfades two layers by
their `Fade` itself. render and the player draw that crossfade as it is.
The page, which shows one layer at a time, holds the old layer's last
picture and fades it by the old layer's `Fade`, so it crossfades there too
instead of cutting.

## Masks

A `scenekit.Mask` is a grayscale level from 0 to 1 at each pixel, the
matte a luma wipe uses (SMPTE 258M's bars, iris, clock and matrix wipes;
OBS and MLT call them luma wipes). A threshold swept over the level is a
transition, and a threshold held still splits the screen.

```go
mask := scenekit.Mask{Shape: scenekit.MaskHex, Count: 14, Soft: 0.06}
out.Transition = &scenekit.Transition{Kind: scenekit.TransitionMask, Seconds: 1.6, Mask: &mask}
```

| `Shape` | its level | `Count`, and its default |
|---|---|---|
| `bars` | rises across each bar along `Angle`, so all wipe at once: one bar is a plain wipe, more are venetian blinds | bars, 1 |
| `barndoor` | the distance from a line through the middle, so two doors open | |
| `checker` | half the cells of a checkerboard wipe, then the other half | cells across the longer side, 8 |
| `matrix-zigzag` | cells one after another, row by row, each row back the way the last came | cells across, 8 |
| `matrix-spiral` | cells from the top left corner, clockwise round and in to the middle | cells across, 8 |
| `iris` | the distance from the middle, a circle | |
| `diamond` | the distance along both axes, a square on its point | |
| `star` | a star's size | points, 5 |
| `polygon` | a regular polygon's size | sides, 6 |
| `clock` | the turn from the top, clockwise | hands, 1 |
| `fan` | the turn from the middle of each sector, opening both ways | sectors, 1 |
| `spiral` | the place along a spiral out from the middle | turns, 3 |
| `hex` | hexagonal cells in an order picked by `Seed`, leaning outward | cells across, 12 |
| `noise` | smooth value noise by `Seed`, three octaves | features across, 4 |
| `radial` | the square of the distance from the middle, quick at first; meant with a wide `Soft` | |
| `image` | the luma of `Image`, a grayscale PNG among the scene's `Assets`, stretched over the frame | |

`Angle` turns a shape, `Center` moves its middle in shares of the frame,
`Invert` turns the level over and `Soft` widens the edge, in level units
(0.03 when 0, a hard edge below 0). The round shapes reach a level of 1 at
the frame's farthest corner, so a sweep covers the whole frame.

![Each mask shape halfway through a wipe from Lorenz to Thomas, in the
order of the table](img/scene-masks.jpg)

`Layer.Mask` shows a layer only where its mask is lit, above `Phase` (0
shows it all, 1 none). Two layers with one mask, one of them inverted,
share the screen, each where the other is not:

```go
iris := scenekit.Mask{Shape: scenekit.MaskIris, Phase: 0.36, Soft: 0.015}
inside := iris
inside.Invert = true
layers := []scenekit.Layer{
	{Model: "halvorsen", Mask: &iris},   // outside the circle
	{Model: "clifford", Mask: &inside, Fade: 0.001}, // inside it
}
```

The hair of `Fade` on the second layer keeps the first the shown layer
(`scene.ShownLayer` picks the least faded), so changing the first one's
model starts the scene's transition rather than a crossfade of layers.

The level is one pure function of the pixel, `scenemask.Uniforms.Level`
in Go and `maskLevel` in GLSL, worked out in the same float32 steps.
`pkg/scenemask`'s browser test draws every shape with WebGL 2 and reads
it back against the Go level at every pixel: they agree within 0.002, the
image to within 0.006 since a GPU weighs its linear samples coarsely.

`scenes/masks` uses every shape, each distortion and three split screens.
render draws a mask on the CPU from levels it works out once per mask, so
a held split screen costs a smoothstep a pixel a frame. The whole scene,
2323 frames at 1280 by 720, rendered in 8 minutes 25 seconds on a desktop
CPU, 4.6 frames a second. In the player the mask is a shader pass: two
Lorenz layers split by a mask drew 4.1 frames a second on an Intel HD
4000 against 6.6 for the same two layers unmasked.

## scenekit's helpers

- `Swing`, `Tri`, `Sine` and `Turn` are periodic in the phase, so a loop
  built from them closes.
- `Keys` interpolates keyframes along a smooth, linear, step, ramp, ease-out
  or exponential curve,
  over seconds, beats or the phase, as GNU Rocket's tracks do.
- `Envelope` jumps on a level and settles, with time constants in seconds.
- `Lerp`, `Ease`, `Wrap`.

## Keys

Keys move a scene's controls over its time, as a sync tracker's tracks do
(GNU Rocket). A sheet holds a track of keys for each control it moves, and
a control with keys follows them instead of its knob. A loop's keys play
again each time round.

```json
{
  "tracks": {
    "drive": [
      {"at": 0, "v": 0.2},
      {"at": 8, "v": 1, "curve": "step"},
      {"at": 12, "v": 0.5, "curve": "linear"}
    ]
  }
}
```

`at` is in seconds, or in beats with `"beats": true`. A key moves to the
next along its curve: `smooth` (the default), `linear`, `step`, `ramp`,
`easeout` or `exp`. `ramp` starts slowly and `easeout` slows into the next
key. `exp` moves by a constant ratio, so a frequency or a zoom changes
evenly, and is linear when the two values are not on the same side of
zero.

The page writes a sheet. Press keys on a playing scene's bar for a lane
for each control, under a ruler of the scene's time.

- Click the ruler, or drag along it, to seek the scene and its music.
- Click a lane to add a key, and drag a key to move it.
- Shift-click a key to change its curve, shown by its color. White is
  smooth, green linear, yellow step, pink ramp, blue ease-out and orange
  exponential.
- Right-click or double-click a key to take it away.
- ▶ and ❚❚ play and pause. While paused, a key moved or a seek shows on
  the rack at once.
- ● rec records the knobs. While it is lit, a knob turned on the bar
  writes keys at the time heard, as a pass of automation does: a turn
  that goes on replaces the keys it passes over, and keys it does not
  reach stay. Paused, a turn sets one key at the playhead.

With the console's MIDI switch on, a hardware controller's CC 1 and up turn
the scene's controls, in the order its plan lists them, through the knobs
on the bar. So a performance on a controller records into the sheet and
plays back the same from `render --keys`.

Save downloads the sheet as `keys.json`. Open reads one back, and so does a
`.json` dropped on the page while a scene plays.

`chaosrack render --scene loop.wasm --keys keys.json` renders with a sheet.
A scene can carry its own by embedding it and naming it in `Plan.Keys`, as
it names a track. `--keys` takes its place.

`--caption "text"` writes one line over the whole video, whatever the scene.

## A set

Several `--scene` play one after another, each fading into the next, as a
live set does.

```
chaosrack render --scene orbit.wasm --scene tunnel.wasm --crossfade 3 -o set.mp4
chaosrack render --scene orbit.wasm --scene tunnel.wasm --crossfade 3 --transition wipe -o set.mp4
chaosrack render --scene pulse.wasm --scene tunnel.wasm --each 20 --audio 0 -o live.mp4
```

Each scene plays for `--each` seconds, or else for its loop or its track,
with its fades counted in. `--crossfade` is 2 seconds unless it is given.
The picture crosses by brightness and the sound by equal power, so the
overlap is neither dimmer nor quieter. `--transition` crosses the picture
another way, with any kind above: `fade`, `fade:#ffffff` for a color,
`zoom` or `zoom:6`, `wipe` or `wipe:90` in degrees, or `cut` at the
middle of the crossfade. Both scenes play on through it, so here the old
picture moves while it goes, where a transition within a scene holds it.
A morph between two scenes dissolves. A set given a length, by
`--duration`, `--audio-file` or `--audio`, plays round to the first scene
again for as long as that. Otherwise it plays once through. A `--control`
goes to every scene in the set that has it.

## Playing one in the page

The page plays a scene as render does, in the browser's own WebAssembly.

```
chaosrack serve --scene loop.wasm
```

serve prints the page link, `/?scene=/scene.wasm`, and reads the file fresh
on each load, so a rebuilt scene plays on reload. A scene can also be named
by any URL with `?scene=`, dropped on the page as a `.wasm` file, or started
from the console with `rackscene("loop.wasm")`. `rackscene("")` stops it.

A bar at the top shows the scene's title, a knob for each of its controls,
and a stop. `?panel=none` hides it with the rest of the panel.

The page draws one model, so it shows the scene's most visible layer: the
least faded, and the topmost of ties. That layer's model, controls, routes
and pose are set on the rack as a hand would set them, and only where they
changed. The other layers are not drawn here, so render them with
render. The effects are drawn, over the whole frame, by a pass on the GPU,
and a transition over them by one more (`pkg/attractor/scenetransition_js.go`).
It copies the canvas once when it starts and once a frame while it plays,
and costs nothing otherwise.

A model chosen by hand from the panel cuts, as it always has. A hand on
the model select wants the model it picked now, and a picture lingering
after it would read as lag. A dissolve is the scene's to ask for.

A scene's own sound, its synth and its track, plays on the Mixer's SCENE
columns. A scene pins them to the speakers and to the rack's two sides, and
one with a sound of its own takes the capture off the rack's sides while it
plays, so the models draw what is heard. Stopping puts the pins back.

The scene runs a little ahead of the audio clock, its sound scheduled for
when it is due, and each frame's answer is applied when that sound is heard.

With `--stream` as well, serve prints a link that plays the stream in the
audio rack (`?models=audio`) with the scene directing it:

```
chaosrack serve --stream <url> --scene radio.wasm
```

## A set in the page

The page plays a set as render does, each scene crossfading into the
next, and goes round for as long as it plays.

```
chaosrack serve --scene first-light.wasm --scene parameter-space.wasm --each 20 --crossfade 4 --transition wipe
```

serve takes the set's `--each`, `--crossfade` and `--transition` as render
does, and prints its link. The link names the scenes in `?scene=`,
separated by commas, with `each`, `crossfade` and `transition` as the
flags have them:

```
/?scene=/scene/1.wasm,/scene/2.wasm&each=20&crossfade=4&transition=wipe
```

From the console, `rackscene(["a.wasm", "b.wasm"], {each: 20, crossfade:
4, transition: "fade:#ffffff"})`, and for an agent, the MCP tool
`scene_set` ([mcp.md](mcp.md)).

Both scenes play through a crossfade, and their sound crosses by equal
power on the Mixer's SCENE columns, as render's does. The next scene is
loaded while one plays, so it starts on time. The bar shows which scene of
the set plays.

The page draws one model, so the picture crosses as a transition within a
scene does: the old scene's last picture is held and given up over the new
one by the set's transition, while render moves both pictures. A morph
between two scenes dissolves, and a cut cuts at the middle of the
crossfade, as in render. A pause or a seek lets go of the scene a
crossfade was leaving.

## Standalone pages

`chaosrack scene export loop.wasm -o loop` writes a folder that plays the
scene on its own, full window, with its sound and no panel.

```
loop/index.html     the page: a canvas, the title and a play prompt
loop/player.wasm    the player (cmd/chaosrack-player)
loop/wasm_exec.js   Go's loader for it
loop/scene.wasm     the scene
```

Serve the folder from any static file server, with no chaosrack behind it.
A browser starts sound only after a click or a key, so the page shows the
title until then. F or a double-click toggles full screen.

Several scenes make a playlist, written as scene-1.wasm, scene-2.wasm and
on. `--each`, `--crossfade` and `--transition` time it as they time
`serve --scene`. `--control name=value` sets a scene's control, and is
refused when no scene has it. The page's link sets the same at play time,
`?each=20&crossfade=4&transition=wipe:90`, and any other key is a
control, as in `?drive=0.8`.

`--bundle ./scenes/x` compiles the scene's Go source into the player
instead: one player.wasm and no scene.wasm, so there is one Go runtime and
nothing is encoded between the scene and the player each frame. It builds
the scene's package as it stands with an overlay that renames its `main`
and adds the player's, tagged `scenelinked`, which leaves pkg/scenekit's
wasip1 exports out (`scene.LoadLinked` calls the scene in process). It
needs the scene's folder and Go on PATH, and the scene's module must
require chaosrack. It plays one scene, not a playlist.

The player is the page's scene path without the panel. It links
pkg/scene, rackhost, linedraw's WebGL and pkg/framegl, the model's
drawing, and calls the browser only from pkg/sceneplayerweb.
pkg/sceneplayer/boundary_test.go keeps it there. The page's own
JavaScript is the AudioWorklet that pulls the sound, the track decoder and
the prompt.

The binary carries player.wasm as it carries the page's wasm. CI builds it
(`make sceneplayer`, part of `make wasms`) into the bundle a release
binary embeds. A binary built without it says so, and how to build one.

Where the player and the page differ:

- The player draws every layer as render does: one rack each, drawn into
  a texture of its own and blended on the GPU by the layer's `Blend`,
  `Fade` and `Mask`, then the effects and the transition. Every rack
  hears the one sound the shown layer listens to. On an Intel HD 4000
  in headless Brave, a Lorenz layer at a time drew 11.3 frames a second,
  two 4.1 (6.6 without a mask), three 3.1 and four 0.5, with other work
  running on the machine. Each rack's trail is most of a frame, so a
  layer costs about what the first did. The page still shows one layer,
  the most visible, and draws no layer mask, because it has one rack and
  one picture pipeline shared with the rest of the page.
- The `in` sound, the microphone or a stream a scene listens to, is left
  out, because a page that opens on a click should not ask for the
  microphone. A scene hears its own synth and track.
- Shader layers, keys (`render --keys`), MIDI, preroll and seeking are the
  page's only.

The player is built with the `sceneplayer` tag, which leaves out what it
never draws: rackhost's terminal models, the desk and the shells, and
goja for shader scripts (`pkg/rackhost/terminal_sceneplayer.go` stands in
with a blank screen). From Go it is 18.9 MB and 6.65 MB gzipped, where it
was 54.7 MB and 13.9 MB with them. `make tinysceneplayer` builds it with
TinyGo, 10.2 MB and 5.0 MB gzipped. CI publishes both, and scene export
writes TinyGo's where the binary carries it, Go's with `--go`.

In headless Brave on the machine above, at a load average of 2 to 8, the
medians of three runs in frames a second:

| scene           | 54.7 MB player |   Go | `--bundle` | TinyGo |
|-----------------|---------------:|-----:|-----------:|-------:|
| first-light     |            4.8 | 10.2 |       11.7 |   17.1 |
| parameter-space |           17.7 | 16.1 |       20.8 |   37.6 |
| transitions     |            9.3 | 15.0 |       18.0 |   24.5 |

The scene, its synth and the model's trail all run on the page's one
thread, so a slow machine draws fewer frames while the sound keeps time:
the scene's moments follow the sound heard, not the frames drawn. A slow
frame runs the trail on by at most two windows rather than by every point
the frames it stood for would have run, since all but the last window are
dropped anyway. Render runs every point, so its frames do not change. If
the page's sound starts more than 1.5 s late, the player keeps time by
the wall clock until it does start.

## The host

`pkg/scene` runs the module under wazero, with the same ABI as skywire's
wasm routing policies (`pkg/router/policy/wasm` there). JSON crosses for
`scene_init` and `scene_frame`. The host calls `alloc` for room in the
module's memory, writes there and calls the export, whose answer comes back
packed as `ptr | len<<32`. `scene_audio` answers raw float32 samples, and
`scene_asset` a carried file. A call that runs longer than ten seconds stops
the render with an error. In the page the browser compiles and runs the
module, with the little of WASI a Go or TinyGo reactor asks for
(`scene.BrowserModule`), and a scene stuck in a loop holds the page as any
script would.

Each layer is a `rackhost.Offline` rack, turned only where a value changed,
drawn on black and laid on the background in order, up to 8.

## Where the ideas come from

- Synesthesia's scenes: hits, presence and sound-driven clocks beside the
  level, and declared controls.
- ISF: a scene says what it is and which inputs it takes, the host binds
  them, and a version says what a scene needs.
- MilkDrop: a level against its own average, 1 being usual.
- GNU Rocket: the music is the clock, and keyframes follow its curves.
- 4klang and Sointu: music as a synth and a score, with note levels the
  visuals read.
