# The page and the native rack

chaosrack's interface is a browser page (pkg/attractor). The same rack also
runs with no browser: pkg/rackhost is the engine, and a Gio window, an X11
window and a terminal show it. This page says how those are put together, what
they do differently from the page, and how the two are compared. The page is
the reference: a difference is closed in the native rack unless it is meant.

## How a front end binds to the rack

A front end talks to `*rackhost.Rack` through a few methods.

| Method | What it gives |
|---|---|
| `Modules()`, `Controls()` | the modules, and every control with its value, its range or options and its page address (bay.column.row) |
| `Set(id, value)`, `Act(...)` | moves a control, or does what a press, a drag or a wheel does at a place on the panel |
| `Picture()`, `PictureChanges(gen)` | the page's panel as a picture, item by item. `PictureChanges` also runs the meters, the games and the Matrix |
| `SceneFrame`, `Scene` | the model, as lines for a GPU or drawn on the CPU |
| `SceneAct`, `SceneHover` | a hand on the model |
| `Canvases(gen, want)` | the panel's own screens |
| `TextScene`, `TypeKey`, `GameKey`, `Prompt`, `Manual` | the Terminal, the games' keys, what a text control asks for, the manual |
| `LinkNow`, `LinkLoad`, `ResetAll` | the rack as a link, a link taken, and everything put back |
| `Fill`, `SetSpeaker`, `SetAudioSource` | the sound, which pkg/hostaudio plays |

The panel comes from the catalog (pkg/rackcatalog), a capture of the page with
the place, the look and the mark of every part. The mark says what a press on a
part does. The keys beside the knobs that the page works in its own code have no
mark, and pkg/rackhost/panelkeys.go says what each does.

pkg/rackcanvas draws the picture on the CPU and turns the pointer and the keys
into those calls, for both windows. pkg/racktui draws the controls in a
terminal. What a hand does to a control is pkg/controlhand, which the page
calls too. The Gio window is under `gio/` and builds only with the `gio` tag,
as it needs cgo. In it the GPU draws the model with the page's own line shader
(pkg/linedraw) and passes (gio/scenegl). Without OpenGL ES 3 or WebGL 2, and in
the other front ends, pkg/rasterview draws it on the CPU.

## What is different

What is not listed here is meant to be the same, and a difference that is not
listed is a bug. The list is `pkg/rackhost/testdata/differences.tsv`. A test fails
when a control of the panel is neither known to work natively
(`testdata/felt.txt`) nor accounted for.

<!-- differences: written by DIFFERENCES_WRITE=1 go test ./pkg/rackhost -run TestTheDifferences -->

Left to close, most noticed first:

| What | Page | Native rack | Why | Size |
|---|---|---|---|---|
| MIDI input off Linux | a keyboard or a controller plays the Keys and turns knobs, on any system whose browser has WebMIDI | the same on Linux. On Windows, macOS and Android the switch goes back off and says so. A scene's own controls are turned on the page only | each system takes a driver of its own. Linux has one, through the ALSA sequencer | middle |
| Dropped files off X11, and scenes | songs, MIDI files, videos, pictures, shaders and scenes | the same but scenes, in the Gio window on X11. On Wayland, Windows and macOS nothing | the Gio fork takes a drop on X11 alone, and each other system needs code of its own. A native rack plays no scene file | middle |
| Sound of other programs in the effects | EFFECTS takes the machine's sound through the server, and a scene's own sound has pins (SCENE) | neither: the pins are there and carry nothing | a native rack has no server of its own, and plays no scene file | middle |
| The Lattice's cells | a letter or a block in each, as large as its cell, on glass or as light | a point of the cell's color | the glyphs come from a texture the scene's pipeline has no pass for | middle |
| The Turtle with weight, by hand | a hand on the scene picks it up, throws it, spins it and tilts the floor | a drag turns the view | not made: pkg/attractor turtlegrab_js.go is the page's | middle |
| A model or a backdrop with no video | says how to put a picture, a video or a station on | draws the test picture and says nothing | not made: webcam_js.go offSay has the words | small |
| A link of a station | a link carries the station or the address on air | a link says neither, and one that does is skipped | not made: LinkLoad would have the station looked up by its id | small |
| Several scenes in a row | scene_set crossfades one into the next | one scene at a time | not made | middle |
| Smoothness of a recorded video | up to 60 pictures a second, as many as the screen shows | up to 30 | the native windows draw the model 30 times a second at most, and a take has what they draw | small |
| The recorder's lamps | RECORD is lit and a lamp blinks during a take, and the MEDIA bar fills as a GIF does | neither: the monitor says REC, and a GIF's pictures are counted at its foot | not made | small |
| The terminal's size | Ctrl with the wheel, + or − makes its letters larger | nothing | those keys zoom the panel natively | small |
| The Monitors of a model with a picture on it | show the faces of the Video Solids and a model with Reveal as the scene does | show the lines alone: a solid's edges, and nothing of channels that stand free or of a model with Reveal | the window's monitors draw the lines and not the textures | small |

Meant:

| What | Page | Native rack | Why |
|---|---|---|---|
| TV and radio | the browser decodes a station | ffmpeg decodes it, and has to be installed: without it the status line says so | there is no browser to decode it |
| Lists | a click on a selector's readout opens its list | the same in the window; in a terminal each click is the next position | a terminal has no list |
| Desk | the panel is a desk's window over the browser tab | nothing | a native window stands on the person's own desktop |
| Build | the Console chooses between the two wasm builds | no such section | there is one build |
| Lag of a second axis | makes a figure of a source with one channel | nothing | a native capture always has two channels |
| Lines kept in the model's space | kept | kept in the window; X11, a terminal and chaosrack render draw the live trace | only a GPU keeps them |
| Two MCP tools | latency_probe times the displays against the sound | render_passage and compare_passages render sound off the clock | each measures or does what only its own side has |

<!-- end of the differences -->

## The parity check

`chaosrack uitool parity` compares the page's panel with the native rack's,
control by control, and CI runs it as the parity job. It opens the page in a
private headless browser at 1920x1080 and one device pixel a CSS pixel, with
`?panelgl=off` as the catalog is captured, and `chaosrack gio start` on an
Xvfb of its own at the same size, drawn by Mesa. Both start on the same
pose (`#rot=` on the page, `--pose` natively), with Auto-rot and the
monitors off. Each panel is scrolled through twice and stitched; pixels that
change between a front end's two passes (meter readouts, the Timing meter)
are left out. Every control's box from the page's own picture is then
scored by the mean difference of its pixels, 0 to 255, against its limit in
`pkg/uitool/testdata/parity.tsv`.

The baseline holds the differences known and accepted, each with a note
where one is known: the switch thumb's drop shadow, the Monitor labels'
proportional face, the mini knobs' ring LEDs and letters, the mixer pins a
pixel low. A run passes as things are and fails on anything new. On a
failure the job's artifact has `rank.tsv` (worst first), the worst controls
side by side (page, native, their difference) and `parity.tsv`, the
baseline the run would write, to commit when a difference is meant.

A label is a hundredth of its control's pixels, so one that is turned, moved or
missing does not show in that mean. Every word of the panel is therefore scored
by itself, and so is every tile of 16 pixels, by how much of what stands out
from the ground is not the same: 0 for the same drawn twice, 1 for nothing in
common. Both are blurred over 3 pixels first and one may be a pixel off, so the
smoothing of an edge counts for little. The worst of a control's tiles and each
of its words must stay under one limit, and `pkg/uitool/testdata/parity-parts.tsv`
names those that may not, and why. `parts.tsv` in the artifact has all of them.
The rules between a module's columns must each be seen, on both panels.

Last, the page is asked for every style of every part that the panel's picture
does not have. `pkg/rackpic/styles.txt` lists what becomes of each style: in the
picture, in where the part is, without effect, or left out and why. A style that
is on no line there fails the run, and one that only the stylesheet sets fails
`go test ./pkg/rackpic` too. The fix is to record it in `collect.js` or to say
in the list why it is left out.

The captures are kept beside the results, and `--parity-from DIR` compares them
again with nothing started, to try a limit or a change of the check itself.

The page's terminal sizes its cells, and with them the panel's dock, from
the system's monospace font, so the job pins the generic families to the
catalog machine's Noto (`testdata/parity-fonts.conf`). Without that the
panel docked 4 pixels lower and 3 narrower on the runner, and every control
on the right half was 2 pixels off.

Locally, with a GPU: `go build -tags gio -o /tmp/cr . && /tmp/cr uitool
parity --serve /tmp/cr --browser brave --parity-angle gl-egl`.

## The hands check

`chaosrack uitool hands` gives the page and the Gio window the same mouse,
wheel and keys, and compares what each control stands at after, and what its
cell shows: its display, the lamps of its ring and its buttons. It takes one
control of every kind (`--hands-each 0` for all of them), and on it round and
straight drags, slow and fast, begun off its middle, past the ends of its
range and with Shift; notches of the wheel on the knob, the fine cap, the step
knob and the readout; the arrow keys; and clicks on the ring, the readout, the
names round it, the three buttons and the reset. Both racks are asked for the
control's value, the page through its `rackctl` and the window through a probe
that only a run with `CHAOSRACK_PROBE` set, or a page opened with `?probe`,
has (pkg/rackcanvas/probe.go).

The window is `chaosrack gio start` on an Xvfb of its own, with the pointer
moved as an X client may (XTest). `--hands-window web` takes the build for a
browser instead. `--hands-size 1366x768` makes both windows another size, and
`--hands-part 2/3` tries a third of the controls, as CI does side by side in
its hands job, with the few movements `--hands-moves` names there. A part with
all of them takes 20 minutes. `--hands-pictures DIR` saves the cell on both after every
movement. A difference fails the run unless
`pkg/uitool/testdata/hands.tsv` names it and says why it stays. One in a drag
counts only when it comes out three times, as an encoder steps further the
faster it is turned and a slow window takes moves in bunches.

## The turns check

`chaosrack uitool turns` sets the page and the Gio window alike and takes a
picture of the scene on both, for looking at. `--turns-file` is a table with a
name and the controls to set on each line, and `--turns-out` gets a picture for
each, the page over the window, and turns.tsv with how far apart they are. The
word `wait` on a line has both draw what is set so far before the rest. It
is run by hand, as most models never stand still.

## The trials

`TestControlsAreFelt` in pkg/rackhost turns each control natively, in a state
where it matters, and fails when neither the picture nor the sound changes. A
plain run tries one in five, and `CONTROL_ONLY=prefix` those whose ids begin so.
`TestEveryButtonIsTaken` presses every button drawn on the panel.
