# Scenes

A scene is a small Go program, compiled to wasm, that says what the rack
shows over time. It picks the models, turns their controls, turns them and
fades between them, with every layer drawn by a rack of its own.

```
chaosrack render --scene loop.wasm -o loop.mov
```

Without a scene, `render` sets each control once, before the first frame,
and `--mod` routing the sound to a control is the only thing that changes
during it. A scene is how to say what happens at 0:10.

Two examples are in `scenes/`. `orbit` is a 12 second loop. `pulse`
follows the sound of `--audio-file`.

## Writing one

A scene is a main package that imports `pkg/scenekit` and registers its
functions from a package variable, because a WASI reactor never runs main.

```go
package main

import "github.com/0magnet/chaosrack/pkg/scenekit"

var _ = scenekit.Use(scenekit.Scene{Init: setup, Frame: frame})

func setup(scenekit.Setup) scenekit.Plan {
	return scenekit.Plan{LoopSeconds: 12}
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

The Go build of `orbit` is 4.4 MB and the TinyGo build 1 MB. Both draw the
same frames.

## What a scene is told and answers

`Init` is told the frame rate, the size, the render's length when one was
given and the models a layer may name. It answers with a `Plan`.

- `LoopSeconds` makes the scene a loop. A render with no `--duration` then
  draws exactly one loop, and `In.Phase` runs from 0 up to 1 over it. The
  loop is first drawn once unrecorded, so its trails are as full where it
  starts as where it ends.
- `Background` is the color under every layer, black by default.

`Frame` is told the frame, the time, the phase and the sound, and answers
with its layers, bottom first. A field a layer leaves out keeps what it had,
so a scene names only what moves.

- `Model` is a key from `chaosrack models`. Changing it clears what was set
  for the last model.
- `Set` takes the ids `chaosrack render --params` lists, with a number, a
  selector's name or a switch.
- `Pose` is the X→Y→Z euler pose in radians.
- `Route` takes what `--mod` takes, `source~bands~depth[~shape]`.
- `Fade` is 0 for a layer shown fully and 1 for one hidden.
- `Blend` is `add` (the default), `screen`, or `over`, which keys the layer
  from its black as `render --alpha` does.

`In.Audio` is the sound as the Mod matrix hears it, `mono`, `L` and `R`,
each its level in eight bands, low to high, each band divided by its own
recent peak and smoothed. It is measured from what the render plays, the
recording with whatever the racks' generators add.

## scenekit

- `Swing`, `Tri`, `Sine` and `Turn` are periodic in the phase, so a loop
  built from them closes.
- `Lerp`, `Ease` and `Keys` for keyframes over time or phase.
- `Envelope`, which jumps on a level and settles slowly.
- `In.Level`, a channel's average over a range of bands.

## The host

`pkg/scene` runs the module under wazero, with the same ABI as skywire's
wasm routing policies (`pkg/router/policy/wasm` there). Values cross as
JSON. The host calls `alloc` for room in the module's memory, writes the
JSON there and calls `scene_init` or `scene_frame`, whose answer comes back
packed as `ptr | len<<32`. A call that runs longer than ten seconds stops
the render with an error.

Each layer is a `rackhost.Offline` rack. Every frame the player turns only
the controls whose values changed, because `Set` turns a control the way a
hand does. It draws every rack on black, lays them on the background in
order and hands the frame and the sound to ffmpeg. Up to 8 layers.

Every model `Offline.Models` lists draws on the offline rack. All 93 were
drawn for six frames each without an error (2026-12-04).

## Not built yet

- Playing a scene live in the page. The page draws one model, so it would
  play the first layer, through the same path the console's `ctl` uses.
- Effects on the blended frame: mirror and kaleidoscope, feedback, bloom,
  color grading.
- Onsets and a tempo in `In.Audio`, for cuts on beats.
- HAP Alpha output beside ProRes 4444. DXV3, which Resolume uses, has not
  been checked.
