# The canvas-only rack

The canvas-only rack is chaosrack drawn on one WebGL 2 canvas and nothing else
of the page. It is the reference a CX port is checked against
([0magnet/chaosrack-cx](https://github.com/0magnet/chaosrack-cx)).

Its boundary is a deliberate choice, not a limit of CX. When this mode was
proposed CX had no JavaScript library, and the subset was what a CX program
could reach: one canvas, WebGL 2, a requestAnimationFrame loop, keyboard and
mouse input and localStorage. CX has since gained a `sys/js` library, which
chaosrack-cx already uses for getUserMedia. The boundary stays as it is so the
port has a small, fixed surface to match: one canvas, no DOM, no URL hash, and
sound only through narrow functions the page calls. A port may do more than
this mode, and this mode does not say it cannot.

It is not the page (pkg/attractor), which builds its panel in the DOM, and not
the Gio window (docs/gio-wasm.md), which runs a terminal with websh. It draws
the same panel as the Gio window, with the same code.

## Open it

- On the website: https://chaosrack.magnetosphere.net/canvas/
- From your own machine: `chaosrack serve`, then http://127.0.0.1:8080/canvas/

Its wasm is a download of its own, so the default page's does not grow. The
website's page loads it when it is opened. A `chaosrack` binary does not carry it:
the first time /canvas/ is opened the server downloads it from the GitHub
release (the build of its own commit, or the newest) and keeps it in the user's
cache directory. The page shows how much has come, then "starting", until the
first frame is drawn. If it cannot run it says why.

With `chaosrack serve --audio` the page takes the computer's sound from the
server's /ws feed, at the rack's own rate (`?rate=`), and hands it to
chaosrackAudioIn. The Mixer's CAP pins send it to the audio models.

## Build and serve

```bash
make canvas-wasm                          # into assets/canvaswasm
go build . && ./chaosrack serve           # that binary carries it at /canvas/
make canvas-wasm CANVASWASM=/some/dir     # or a directory of its own
skywire cli util serve -a 127.0.0.1:8091 /some/dir
```

Any static file server works. The directory holds `index.html`,
`wasm_exec.js`, `chaosrack-canvas.wasm` (about 25.7 MB) and its size in
`chaosrack-canvas.size`. Without a checkout, compile it with go install and give
it to `serve --wasm` ([install.md](install.md#compile-the-page-yourself)).

CI builds it on every push and publishes it on the `wasm` release as
`chaosrack-canvas-COMMIT.tar.gz` and `chaosrack-canvas.tar.gz`, the newest.

It was 58.0 MB, 14.9 MB compressed, until 2026-12-22. It carried the shells
(websh, the desk) and goja, the engine of the shader scripts, none of which it
can run. They are left out by the tag, and the linker drops the names only a
browser's own stack traces read.

## The opt in is a build tag

The mode is the `canvasonly` build tag, and the command
`cmd/chaosrack-canvas` builds only with it. A link key such as `?canvas`
would choose the mode at run time, but the module would still carry the whole
DOM page, so nothing could check that the mode does not reach it. With the tag
the page's browser files are not compiled at all, and `go list` can show it.

The tag leaves out every js file of pkg/attractor, pkg/audiosrc, pkg/led,
pkg/ssfscript and pkg/videoin, and uses their native halves instead. It also
leaves out goja and pkg/rackhost's shells and desk (shell_none.go).
pkg/rackhost needs attractor's pure Go figures, and without the tag those
brought the whole page with them. A new js file in those packages needs
`!canvasonly` in its build line; the boundary test below fails if it is
missing and the file reaches the DOM.

## What it is made of

| Part | Package | Browser |
|---|---|---|
| The rack: models, sound, controls, the model's lines for the GPU | pkg/rackhost, with pkg/attractor's pure Go half | none |
| The panel, knobs and displays drawn into an image, input to controls | pkg/rackcanvas (its Run loop on a Surface), pkg/controlsurface, pkg/panelatlas | none |
| The canvas: the panel's image as a texture, the model's lines over its pane, settings, audio in and out | pkg/canvasrack, drawing with pkg/framegl | none |
| The binding | pkg/canvasweb | the canvas, WebGL 2, pointer, wheel and key events on the canvas, requestAnimationFrame, localStorage, one audio function in and one out |
| The command | cmd/chaosrack-canvas | none |

pkg/canvasrack asks a front end for five things, and these are the whole of
what a port supplies.

- `canvasrack.GL` (pkg/framegl's GL): pkg/linedraw's GL interface (programs, uniforms,
  buffers, vertex arrays, textures, draws) and `Viewport`, `Clear`,
  `TextureAlloc`, `TextureSubUpload`, `FramebufferNew`, `FramebufferBind`
  and `Uniform2f`. All of it is WebGL 2.
- `canvasrack.Store`: `Load` and `Save` of strings, which is localStorage.
- `Rack.Event`: pointer, wheel and key events in device pixels, as glterm's
  event types. `Rack.Resize` gives the canvas's size. `Rack.Touch` takes a
  finger's down, move and up instead: one finger is the pointer, and two
  are a pinch, which zooms the panel, or the model when it begins on the
  model's pane, as the page's pinch does.
- `Rack.AudioIn([]float32)`: interleaved stereo frames at `SampleRate()`.
  This is the one way sound comes in. pkg/canvasweb gives the page
  `chaosrackAudioIn(Float32Array)` and `chaosrackSampleRate` for it, and the
  page decides where the samples come from. The rack calls the samples its
  capture (`rackhost.CaptureStartSet`), so the Mixer's CAP pins send them to
  the audio models. Until something is handed in, the capture is what the
  rack itself plays.
- `Rack.LinkLoad(string)`: a permalink of the page, set over the kept settings.
  The page leaves its own fragment in `chaosrackLink` before the module runs,
  and calls `chaosrackLinkLoad(link)` when it changes.
- `Rack.AudioOut([]float32)`: the rack's sound as interleaved stereo frames
  at `SampleRate()`, pulled by whatever plays it (Sound out below).

Each display frame the binding sizes the canvas's pixels to its box on the
screen, calls `Rack.Resize` if that changed and then `Rack.Frame`, which
draws the canvas again only if the panel or the model changed and asks for
the model's next frame, so the model moves every display frame. A window
resized while the rack runs lays the panel out again at once: in headless
Brave, a window taken from 1600x900 to 1000x700, 1900x1000 and 800x1100
gave a canvas of the same size each time, the panel refit to its width and
the model's pane above it.

Settings are the controls a permalink carries, the model and the Mixer's
pins. They are kept in the store under `chaosrack.canvas.controls` every two
seconds when they change, and set again when the page loads. Nothing is read
from or written to the URL.

### Lists and fingers

A click on a selector's display opens the list of what it can be set to, as
the page's does, drawn by the rack over its panel (pkg/rackcanvas
optionlist.go). It scrolls by a finger, the wheel and the arrow keys. A tap
or Enter chooses, and a tap outside it or Escape closes it. The Gio, X11 and
Android racks have it too. MODEL has two lists: the categories on its upper
display, and every model under its category on its lower one and on its name.
A list is written in the dots and the colors of the display it opens from, the
option in use dark on lit. A name with a character that the displays' font does
not have, as some radio stations', is in plain letters.

A finger is treated as one, and a pen with it. `Rack.Touch` marks its events
(`rackcanvas.ModFinger`), and the rules are in pkg/controlhand's finger.go.

- A tap on a selector's knob opens its list. It is a tap until the finger has
  gone 8 pixels, so a finger that wanders a little steps nothing. A selector
  of two is thrown like a switch.
- On MODEL a tap on either knob lists every model, and one on the upper display
  the categories. The cap in the middle of the large knob, which turns the
  categories for a mouse, is too small for a finger and counts as the knob.
- A turn steps one option for every 6 pixels along the rim, or the mouse's
  detent where that is more. A finger can start 14 pixels outside the knob
  and slide off it, where the same angle is a longer way and so finer.
- On MODEL the large knob turns the models, 24 a turn, and the small one goes a
  model for every 12 pixels of a drag down, or back for up.
  The cell names what the turn stands at, and the model is drawn when the
  finger rests or lifts.
- A switch is thrown when the finger lifts, so a pinch that begins on one
  leaves it.

The page (pkg/attractor selectorfinger_js.go) turns by the same rules. Its lists
look the same and are its own (optionlist_js.go), as a select's own list
can be styled in full (`appearance: base-select`) only from Chrome 135 and Safari 27 on,
which leaves out older iPads and Firefox. Each is of a select laid unseen over the
display or the knob, which has the keyboard: Enter, Space and Alt with an arrow
open it, the arrows and letters go through it. A tap on a printed position there
turns to it.

### Sound out

The rack's sound comes out through one function, the mirror of the one it
comes in by. The rack is its own `rackhost.Speaker`: Play and Pause only
record whether anything is heard, and while it is
`Rack.AudioOut(frames []float32)` has `Rack.Fill` make the interleaved stereo
frames asked for, there and then. pkg/canvasweb gives the page
`chaosrackAudioOut(n)`, which returns a Float32Array of n frames at
`chaosrackSampleRate`, or of none while nothing plays, and
`chaosrackAudioPlaying()`.

The page plays them. assets/canvaswasm/index.html starts an AudioContext
at the rack's rate on the first press or key on the canvas, as browsers
require, and an AudioWorklet plays what the page pulls every 10 ms, keeping
80 ms queued. The rack makes its sound on the page's one thread, so on a busy
computer that can run dry: each time it does, more is kept, up to 400 ms, and
the gap is faded. A key is then heard that much later. Where there is no AudioWorklet (an origin that is not secure)
it uses a ScriptProcessor. The Go side never touches Web Audio, and a port
plays the same frames however its runtime can.

Holding Z plays middle C on the Keys. In headless Brave, the frames the page
pulled while Z was held peaked at 0.42, and were all zero before it and a
few seconds after it was let go.

## The boundary, checked

pkg/canvasrack's boundary_test.go lists the canvasonly js build of
cmd/chaosrack-canvas with `go list` and fails on any of these.

- A package of the DOM page is linked: pkg/dom, pkg/glctx, pkg/wtaudio,
  pkg/audioroute, pkg/wasmfetch, desk, winbox-go, rack-go, websh. So does
  mvdan.cc/sh's interpreter or goja.
- A package outside the standard library imports `syscall/js` without being
  on its list. The list has pkg/canvasweb, pkg/linedraw and pkg/shaderdraw
  (WebGL 2 only), pkg/eventloop (setTimeout, the Go runtime's turn to the
  browser), and the third-party packages reached through rackhost's terminal
  demos and racktui (tcell, xterm-go), which are linked and never called by
  the canvas page. The list only shrinks: an entry no longer
  needed fails too.
- A chaosrack file in the build that imports `syscall/js` names `document`,
  `window`, `location`, `hash`, `AudioContext`, `AudioWorkletNode`,
  `getUserMedia`, `mediaDevices`, `readPixels`, `createElement`,
  `getElementById`, `querySelector`, `innerHTML` or `style`.

A CX porter can take the code in scope to be the chaosrack packages that
`go list -deps -tags canvasonly ./cmd/chaosrack-canvas` names with
GOOS=js GOARCH=wasm, less pkg/canvasweb, whose part CX's own runtime plays.

## What it draws

The model's lines, its models with linedraw's own shaders (rasterview's
Models, the page's line shader) and model persistence (linedraw's Ring),
and past them the passes the Gio window draws with the same shaders
(linedraw's FrameComposeFragment and FrameDisplayFragment): the XY's GLOW
and Display's Persist over the last frame, the BEHIND backdrop, the
Palette's tint, the water and the Style module's phosphor tube. A frame
that needs none of them is drawn straight onto the pane. One that does is
drawn into textures through framebuffers and then shown on the pane, and
the passes take a step only for a new frame of the model, not when the
panel alone changed. In headless Brave, Lorenz with Persist on kept its
trails, with model persistence it built up into its shape, the animation
backdrop showed behind it, P3 amber drew it in amber and the XY scope
with GLOW 0.9 left fading traces.

Measured on 2026-12-18 in headless Brave on the GPU (Intel HD 4000 through
ANGLE on GL ES 3.0, `--use-angle=gl-egl`), window 1600x900, one device pixel
a CSS pixel. The frame statistics are from `chaosrackFrameStats()`: the time
between drawn frames, which counts only frames where something changed.

| Model | Drawn frames a second | Median | CPU per draw |
|---|---|---|---|
| Globe (the opening model, turning) | 34 to 45 | 17 to 24 ms | 0.3 to 0.6 ms |
| Lorenz | 23 to 27 | 31 to 32 ms | 0.5 to 0.7 ms |
| Henon (a map) | 21 to 32 | 27 to 33 ms | 0.4 to 0.6 ms |
| Takens, fed a 220 Hz test signal through chaosrackAudioIn | 11 to 22 | 37 to 64 ms | 0.4 to 0.6 ms |
| Polar, the same signal | 14 to 20 | 42 to 49 ms | 0.6 to 0.7 ms |

The ranges are over two to four runs on one machine. The model was then
recorded at most 30 times a second (rackcanvas's sceneGap, which the
terminal tab keeps for its picture drawn on the CPU); a drawn frame also
counts a change of the panel, such as a meter, so the Globe passes 30.
The draw itself is under a millisecond; the time goes to the rack's work on
the page's one thread.

Since 2026-12-19 the model is recorded once a display frame (rackcanvas's
`Options.SceneTick`, sent by `Rack.Frame`). `chaosrackFrameStats()` also
reports `model_frames` and `model_fps`, the drawn frames that showed a new
frame of the model. On the same machine with the opening model, over 10 s
windows of three runs each, the model went from 27 new frames a second to
52 to 55, against 52 to 55 requestAnimationFrame callbacks a second, and
the median time between drawn frames from 18 to 23 ms to 16.6 to 16.7 ms.
The CPU per draw rose from 0.8 to 1.1 ms to 1.2 to 1.5 ms.

## Left out

- The camera and Rutt-Etra's picture, and the microphone. The page hands
  in whatever audio it wants. MEASURE listens to that, and says so when there is none.
  LOAD CAL can open no file.
  The Video bay's test patterns are there, with the Broadcast and the effects on
  them, which Rutt-Etra and the Video scopes read. A frame of the Broadcast is a few
  tenths of a second's work here, done between the rack's own frames, so a picture
  that rolls does it in steps, and the rack's frames come about every 50 ms.
  The Slow scan is there whole, and sends and receives as the page does, and the Drawn
  sound plays the pictures that are there.
- The model's shader passes: the Shader model, which says so in its place,
  BEHIND's shader, SKIN and the XY beam's halo. A model that is a picture (the spectrogram, the
  recurrence plot, Terminal Animation) is drawn on the CPU and shown as that
  picture.
- The chrome's windows: Info, the manual and the equation editor. Text
  controls are still typed in their fields on the panel, and Enter with
  the pointer over a knob opens a field to type its value.
- Docking, floating, the desk, websh and the terminals. The Terminal, Host
  Shell and Desk models show a screen that says so.
- Recording (the Record module reads the GPU's picture back) and permalinks.
- The second window of the Looks and the crossfade over the picture. A pad brings its look
  at once, and OUT shows the lines alone, as nothing reads the picture back.
- Tooltips as boxes by the pointer. The page and the Gio window on a page
  show them through their windows (rackcanvas's Chrome), which this mode
  has none of. The page's title for what is under the pointer goes on the
  status line below the panel instead, and nothing of the panel is drawn
  over the model's pane, so no text is under its lines.
