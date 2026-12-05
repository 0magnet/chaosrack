# Scenes (design)

Status: proposed, not built.

A scene is a small Go program, compiled to wasm, that says what the rack
shows over time. It picks the models, turns their controls, moves the
camera and cuts or fades between them. The same module runs in two places.

- `chaosrack render --scene loop.wasm -o loop.mov` draws it off the clock,
  to a video.
- The page loads it and plays it live, against the audio the rack hears.

Today `render` sets each control once, before the first frame. `--mod`
routes audio to a control, and that is the only thing that changes during a
render. A scene is the missing way to say what happens at 0:10.

## Why wasm

It is the pattern skywire uses for routing policies
(`pkg/router/policy/wasm` there). A scene is ordinary Go, it is sandboxed,
and it draws the same frames every time it runs, so a loop can be rendered
again exactly. The page and `render` share one module, so a scene made for
a video can also be played live.

## The module

A scene exports the same small ABI as a skywire policy. Values cross as
JSON, and a result comes back packed as `ptr | len<<32` in an i64.

- `alloc(size i32) i32` and `free(ptr i32, size i32)`
- `scene_init(in_ptr i32, in_len i32) i64`, called once
- `scene_frame(in_ptr i32, in_len i32) i64`, called for every frame

TinyGo builds it with `//export` and `-target wasm-unknown`. Go 1.24 and
later can build it with `//go:wasmexport` for `GOOS=wasip1`. The host runs
it under wazero with a step limit on each call, as skywire does, so a scene
that loops forever stops the render with an error instead of hanging it.

### scene_init

The host passes the render's settings. The scene answers with what it needs.

```json
in:  {"fps": 30, "width": 3840, "height": 2160, "live": false,
      "models": ["lorenz", "aizawa", "..."]}
out: {"loop_seconds": 16, "layers": 2}
```

`loop_seconds`, when set, is the length of a seamless loop. The host then
renders exactly that many seconds, and the scene is expected to compute its
motion from the phase `t / loop_seconds` so the last frame leads into the
first.

### scene_frame

```json
in:  {"frame": 120, "t": 4.0, "phase": 0.25,
      "audio": {"mono": [0.62, 0.55, 0.40, 0.31, 0.22, 0.15, 0.12, 0.08],
                "L": [...], "R": [...]}}
out: {"layers": [
        {"model": "lorenz",
         "set": {"lorenz-r": "31.5", "phosphor": "P31 green"},
         "pose": [0.6, 1.2, 0.0],
         "route": {"lorenz-rho": "st~0,0,0,0,0,0,0,0~0.4~swing"},
         "opacity": 1.0, "blend": "add"},
        {"model": "aizawa", "opacity": 0.35, "blend": "screen"}
      ]}
```

`audio` holds the rack's signals as the Mod matrix sees them, by the
names `attractor.ModChannels` gives them, each as its level in the EQ's
eight bands, low to high. In a render they come from the recording. Live,
they come from the capture.

`set` takes the ids `chaosrack render --params` lists, and the values
`--set` takes today. `route` takes the form `--mod` takes. A layer that
leaves a key out keeps what it had, so a scene only names what moves.

## The host

`render` already draws video through `rackhost.Offline`, which has every
call a scene needs: `SelectModel`, `Set`, `SetPose`, `Route` and `Frame`.
The scene host is a loop around it.

1. Instantiate the module and call `scene_init`.
2. Make one `Offline` rack per layer.
3. For each frame, call `scene_frame`, apply each layer's changes to its
   rack, draw every rack with `Frame`, blend the pictures in layer order and
   hand the result to ffmpeg with the audio.

`Set` is called only for values that changed since the last frame, because
it turns a control the way a hand does, and some controls react to being
turned.

## Changes the rack needs

- `Offline.SetBackground` sets a package variable, `sceneBack`, so every
  rack in the process shares one background. Layers each need their own,
  and every layer above the first wants black, so that `add` and `screen`
  blend cleanly. This becomes a field of the rack.
- A layer can only be a model the rack draws without a browser. The models
  that return `ErrBrowserOnly` (WebGL, Web Audio or the DOM) are refused by
  `scene_init`'s model list, which names only the ones that draw.
- An alpha output for VJ use. `.mov` with ProRes 4444 or HAP Alpha keeps the
  black as transparency. Both come from ffmpeg. DXV3, which Resolume uses,
  has not been checked.

## Live in the page

The page loads the same module with `WebAssembly.instantiate` and calls
`scene_frame` once per animation frame, with the live levels. The page
draws one model, so it plays a scene's first layer and ignores the rest.
Its controls are set through the same path the console's `ctl` command uses.
That keeps multi-model work out of the web interface entirely.

## scenekit

A small Go package for writing scenes, imported by the module.

- easing curves and keyframes over time or over phase
- LFOs whose period divides the loop, so a loop stays seamless
- an envelope follower for the audio levels, so a control can rise on a
  beat and fall back slowly
- the wire types and the export glue, so a scene is only its
  `Frame(in) Out` function

A scene then reads like this.

```go
func Frame(in scenekit.In) scenekit.Out {
	r := scenekit.Lerp(26, 34, scenekit.Ease(scenekit.Tri(in.Phase)))
	return scenekit.Out{Layers: []scenekit.Layer{{
		Model: "lorenz",
		Set:   scenekit.Set{"lorenz-r": r},
		Pose:  scenekit.Turn(in.Phase, 0, 2*math.Pi, 0),
	}}}
}
```

## Later

- Effects on the blended frame: mirror and kaleidoscope, feedback, bloom,
  color grading.
- `render --check-loop`, which compares the last frame with the first and
  reports a visible seam.
- Cuts on beats, once the audio carries onsets as well as levels.

## Open questions

- Whether `audio` should carry the band levels only, or also onsets and a
  tempo estimate.
- Whether a scene may change a layer's model mid-render, or only fade
  between layers that each keep one model.
