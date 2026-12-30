# Porting the interface to Gio

chaosrack's main interface is the browser page, pkg/attractor (about 82k
lines, 191 `_js.go` files). The rack also runs without a browser:
pkg/rackhost is the engine `chaosrack` runs natively, and pkg/racktui is its
control surface in a terminal. The Gio port is a third front end over
rackhost, the way racktui is, and not a translation of pkg/attractor.

Gio needs cgo, so the Gio window (`gio/`) builds only with the `gio` build
tag: `go build -tags gio .` with cgo gives the `gio` command. The default
build and the `CGO_ENABLED=0` cross builds stay pure Go and do not link
Gio. The window itself is progterm's gioterm, a terminal running websh in
the process, and the rack is drawn by pure Go packages, so `chaosrack x11`
shows the same rack over progterm's x11term without cgo.

## How a front end binds to the rack

racktui and the Gio surface both talk to a rack through the same few
methods, which `*rackhost.Rack` has.

| Method | What it gives |
|---|---|
| `Modules()` | every module with its width in slots and its section, from the catalog |
| `Controls()` | every control with its value now, its range or options, and its page address (bay.column.row) |
| `Set(id, value)` | moves a control as a hand would |
| `Picture()`, `PictureChanges(gen)` | the page's panel as a picture. Its `Ctls` says which controls the page shows now (a bank shows only its model's). `PictureChanges` also ticks the rack's games, meters and Matrix, and a new bank comes back as a full picture |
| `Scene(w, h, shape)` | the model drawn on the CPU (pkg/rasterview) |
| `Canvases(gen, want)` | the panel's own screens (scopes, analyzers, monitor) as CPU images |
| `TextScene`, `TypeKey`, `GameKey`, `Prompt`, `Manual` | the Terminal model's cells, typing into it, the scope games' keys, a text control's prompt, the manual |
| `Fill`, `SetSpeaker`, `SetAudioSource` | the sound, played by pkg/hostaudio |

pkg/controlsurface lays the rack out with pkg/racksurface, puts each control
in its module at its page address, and binds drags, wheel steps and presses
to `Set`. pkg/rackcanvas draws it on the CPU into an `image.RGBA` from one
pkg/panelatlas atlas, redrawing only the cells whose control, hover or
scroll changed, and turns pointer and key events back into `Set`. The
`chaosrack` command, run at the window's websh prompt, opens a progterm
TabSurface on its terminal and presents those frames with the rectangles
that changed, so gioterm and x11term upload only those. Ctrl+C reaches
websh as in any command: the rack, its sound and the surface stop and the
prompt comes back.

pkg/rackcanvas has two looks. The page look, the default, paints the
page's own picture (`Picture`) item by item where the page has it: boxes,
discs, shaded knob bodies, ticks, pointers, vertical legends, displays, the
screens, keys and pads, scaled so the rack is as wide as the window, as the
page scales its panel. Items are indexed by band, so a frame repaints only
the items over what changed. A press finds the control under it from the
picture's boxes. The cell look (L) is the controlsurface layout drawn from
the atlas. The picture comes from the catalog, so the native rack looks
like the page the catalog was captured from (`make catalog`).

## Parity gaps

Found by running the page (headless Brave) and `chaosrack x11` (Xvfb) side
by side at 1564x863 on 2026-12-11, ranked by how visible each is. Closed
ones say by what.

| # | Gap | State |
|---|---|---|
| 1 | The rack drew its own layout of atlas dials at a small fixed scale, centered, where the page fills the window | closed: the page look, zoom fitted to the window (Alt+0 fits again) |
| 2 | A cell's anatomy: no vertical legends, readouts over the knobs, ↺ resets, + 0 − step buttons, mod knob and readout under each P-unit, knob ticks; the model selector a plain knob, not the category ring | closed: the page look draws the page's own items |
| 3 | Labels: raw control ids on the Visual module's switches, no "scrn", LYAP and HZ, the Console's names covered by their switches, Timing's labels missing, Loudness's displays over the lufs dial | closed: the page look, labels printed after the switch their element holds |
| 4 | No Radio bay: the catalog was captured on 2026-11-24 | closed: captured again |
| 5 | A bank's dormant cells (the page leaves them dark) showed the spectrogram's and water's controls, live | closed: the capture skips controls in a dormant cell and unlit dot-matrix words |
| 6 | The model pane: a navy ground where the page's is black, and lines drawn at half the pane's pixels, stretched in blocks | closed: the scene is on black and drawn on the GPU at the pane's full size in every mode (see The model view); only the CPU fallback is half size |
| 7 | The panel's chrome: the title bar with DOCK, the arrows, minimize and maximize, and the terminal button | closed: the panel is a winbox-go window (gio/giochrome) docked at the bottom with DOCK, the arrows, float, minimize and maximize; it floats and docks as the page's does |
| 8 | Faces: the page's dot-matrix readouts, DSEG7 displays and letter-spaced small-caps module titles; here the Go font and drawn segments | closed: the page's own WOFF2 (pkg/panelfonts) read with tdewolff/font; DSEG7 with its glow, B612 Mono with the page's letter spacing, dot-matrix displays dot by dot with the unlit dots faint |
| 9 | Info windows, tooltips and the manual: the page opens them from its buttons; here the status line names the control under the pointer | closed: Alt+I (or the show-info switch) opens the Info window, a winbox-go window in the page's colors. With a model on it is the model's description; switched off it is the manual for the bay last pressed in (or most in view), titled "Bay N — manual", as the page's. A control's title from the catalog shows as a tooltip after the pointer rests |
| 10 | Features meter blank: no native data | closed: rackhost lights twenty segments a ladder from the rack's sound, followed as the page's Audio mod follows it |
| 11 | Custom equations: the page types them in a window of its own | closed: Alt+T or a click on an equation opens the Equation window, a winbox-go window with a field a line |
| 12 | Knob faces: the page's radial gradient, border and shadows | closed: drawn from the page's `.knob` style by panelatlas.Round, in each knob's body color |
| 13 | Module names and labels in lower case where the page prints capitals; cell labels (Knob, LED, gate, the Features band names) printed across where the page writes them down, letter under letter; a bank's name under its plate | closed: the capture applies text-transform and records upright vertical writing, a word in a tall box is written down it, bare words go over the boxes |
| 14 | The model could not be turned or zoomed: a drag on the model pane did nothing | closed: rackhost's `SceneAct` turns it as the page's trackball does (0.01 rad a pixel about the screen's axes, a roll from the rim) and the View knobs follow; the wheel zooms |
| 15 | Scrolling the panel felt stuck: the wheel stepped whichever knob was under it, every scroll redrew the whole panel (41 to 80 ms in the browser), and one notch moved a fixed step | closed: the wheel steps a knob only when over one, as the page does, and otherwise scrolls by the distance the browser reports; a scroll moves the drawn pixels and paints only the strip uncovered. The browser's one thread is still busy with the scene's CPU raster, which the GPU model view removes |
| 16 | Plates: flat fills and frames where the page shades each module top to bottom with rounded corners, a lit top edge and a rule under its name | closed: the capture records the gradient, radius, highlight and rule (rackpic.Item) |
| 17 | The ↺ reset marks beside each display missing (no face here has the glyph) | closed: drawn as an arc and a head |
| 18 | Module names sit at the plate's left edge, where the page pads them 8 CSS pixels in | closed: the capture records a left text's padding |
| 19 | The page's Chakra Petch is its Thai subset, so the page's titles fall back to the browser's sans-serif; here they fall back to the Go font | closed: pkg/panelfonts ships Chakra Petch's Latin 600 and 700, the page loads them and the native rack draws titles in them |
| 20 | A selector's ring of option words (Style, the scope triggers) had the chosen word written over the first, "gold" where the page lights it in place | closed: rackhost finds the ring and moves the lit ink to the chosen word |
| 21 | The model opened pole-on and still, filling 85% of the scene, where the page opens on a random pose, turning, with the globe at about half the height; the meters' dot-matrix labels came out in capitals | closed: a random opening pose, the page's near-camera framing (rackhost nearFit), the catalog keeps the values the page opened with (Auto-rot on) and a dot-matrix display's words as drawn |
| 22 | The native window has a terminal tab strip above the scene and a hint line under the panel, which the page has neither of; the panel sits 11 pixels lower and its bottom row is cut by the hint line | closed: the rack hides the tab strip while it is the current tab, hints and errors show as tooltips, and the panel docks 580 pixels deep in the page's terminal frame (2 pixels in, whole cells, a 15 pixel scrollbar), so it lines up with the page at 1920x1080 |
| 23 | The computer keyboard: the page plays the Keys from two tracker rows (Z and Q are C) and Pong from W/S and the arrows, each held while its key is down | closed: one table for both (keysynth.TrackerNote); the Gio window sends key releases to a surface that asks for them (glterm KeyReleasesSet), and the native shortcuts the rows cover (Q, M, L, I, T, 0) moved to Alt |
| 24 | The Radio's dial empty and its count "---": the catalog caught it before the directory answered | closed: rackhost.RadioLookup asks the directory the page asks, for the page's default country, and prints the dial, the count and the TUNE frequency |
| 25 | Knob dressing: the page's pointer is a glowing bar over the knob's cap, its scale dashes thin turned bars and its angle dials' ticks conic wedges in a ring; here a short line under the cap, blobs and long spikes | closed: the pointer drawn as .knob-ptr is, over the cap; the capture records each dash's turn and size and the ring ticks are masked to |
| 26 | Faded items, such as the Matrix's steps past the pattern, drawn at full strength | closed: every item is mixed into what is under it by its opacity |
| 27 | The LED readouts' glow widened every segment, so a DSEG "1" was a thick bar; the keys were flat | closed: the glow is blurred as a text-shadow is; keys and buttons are drawn with their gradients |
| 28 | Page bugs found on the way: the CRT scanlines lay over the panel (the "ridged" knobs) and the panel scrolled 113 pixels past the rack | closed in pkg/attractor: the overlay sits just over the canvas, and the frame's container is its own formatting context |
| 29 | Close inspection at 1920x1080, page against native control by control (2026-12-13): the model's lines 2 device pixels wide; a knob half a pixel off its ring, covering its LEDs on one side; ring LEDs a pixel and a half too big, without their glow or rim; no rules between knob columns; text over the color swatch, the swatch a flat box; the step knob under each bank knob dead and its display's glow too strong; no ↺ resets, no fine caps; Fore's display and a color's hex not following; switches' thumbs small; monospace labels in a proportional face; letters on mini knobs not turning | closed: GPU lines at the page's lineWidth; knob and disc sprites placed to an eighth of a pixel; the capture records LED glow and rim, column stripes, right padding, text turn, monospace, and which controls each ↺ resets and each display shows (the page notes them, data-resets, data-shows, data-hex); rackhost turns steps, resets and caps; the text glow is a true Gaussian. The page's color ↺ left its knobs where they were, fixed in pkg/attractor |
| 30 | The Radio played no stations and the Video had no TV | closed: ffmpeg run as a child plays them, and addresses in FIND ([audio.md](audio.md#the-native-rack)). LOAD opens the desktop's file chooser and SCREEN shows the screen or a window under X11 ([camera.md](camera.md#the-video-bay)). Files dropped on the window are still on the page alone: the Gio fork has no code for drops |
| 31 | BEHIND did nothing on the RTA, the Transfer Function, the Recurrence Plot, the terminals and the desk | closed: only the Spectrogram and the two tubes fill the scene, as on the page, where the RTA and the Transfer Function had also wiped what was behind them |
| 32 | TRAIL's R (the ring trail) did nothing | closed: a frame runs the trail on by 120 points and no more |
| 33 | MAP's K (the color key) did nothing | closed: pkg/rackhost colorkey.go draws the page's key at the top left of the scene, and in no take. In a frame narrower than 464 pixels it shrinks, and in a small one, as a terminal's, it is the bar alone |
| 34 | BEHIND's B did nothing, and the spectrogram behind was in the model's colors | closed: pkg/rackhost backlayer.go. The backdrop has a palette of its own, which a link carries as the page's does |
| 35 | SPD's B and C did nothing, solids and curves had no Model Out, and there was no HZ | closed: pkg/rackhost beam.go over the page's own path (attractor's beampath.go). The native view has no perspective, so C hears the figure a little otherwise than the page |
| 36 | FORE did nothing | closed: pkg/rackhost fore.go cuts the model at the page's plane, and the frame carries the near part as a frame of its own (sceneframe.Frame.Front), which the Gio window lays over its panel and the canvas-only page over its own. The ▤ button brings the panel back over it. The X11 window and the terminal's rack have the scene above the panel and never over it, so there FORE shows only with BEHIND on water, whose surface is the plane |
| 37 | The model had no waterline: no waves where it crosses the surface, no reflection of what is over it and no Foam | closed: pkg/rackhost waterline.go, with the page's own waterline and bubbles (attractor's waterline.go), drawn on the GPU by linedraw's foam.go and in a picture made on the CPU. With more than one Grid cell there is a reflection and no waterline |
| 38 | No graticule stood under Lissajous and Graphic Artist, nor under a model shown with a phosphor | closed: pkg/rackhost scopeface.go draws the page's lines (attractor's scopeface.go). With a phosphor on, the native frame colors them with the trace, and the page keeps them gray |
| 39 | Rack bay did nothing and no module or bay could be moved | closed: pkg/rackhost rackmetal.go paints the frame and rackstand.go stands the bays as the page packs them, from the same code (attractor's bayorder.go) and the same stored keys. A phone, where one module fills the panel, has no header to carry |
| 40 | No reaction strip | closed: the Gio window has the page's, over the panel, while an agent calls on --mcp (giochrome reactions.go, rackhost reactions.go). X11 and the terminal have none |
| 41 | Desk does nothing | left: a native window stands on the person's own desktop, which has the panel, the task button and the terminal that Desk gives a browser tab |

The GPU model view (phase 3 below) closed the rest of gap 6
and freed much of the browser's thread for gap 15. The winbox-go Gio port
closed gap 7 and most of 9.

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

## Control behavior

What a hand does to a control is pkg/controlhand, called by the page's
knobs (pkg/attractor) and by the native rack (pkg/rackcanvas,
pkg/controlsurface, pkg/rackhost): a knob's sweep and its turn by the
angle the pointer goes round its middle, the fine cap's tenth, a wheel
notch or arrow key, a color's hue ring (it points where the pointer is and
a notch turns it 6 degrees), a selector's detents and its step at the ends
(round on a drag, held on the wheel), and a quantity's step knob (a decade
a notch or 12 pixels of a drag, held to its range, three figures). A reset
puts back the controls the page noted on its button (data-resets). A dial's
laps, detents, OFF and fine cap are its controlhand.Knob, which both make with
attractor.KnobHand. The outer ring of the X, Y and Z knobs is the model's angle
(pkg/rackhost/angleknob.go).

## Inventory

"Model" says whether rackhost and racktui already have the part in pure Go.
Phase 1 is done. Sizes are rough. "Gio side" means the window, which now
draws the rack on the CPU in pkg/rackcanvas for both gioterm and x11term.

### The rack ([modules](modules/README.md))

| Part | Model in pure Go today | Gio side needs | Phase |
|---|---|---|---|
| Bays, sections, module widths | yes: rackcatalog modules, racksurface packing | done: controlsurface.LayoutBuild | 1 |
| Control placement in a module | yes: page addresses (Loc) in the catalog | done: by address, P-unit cells cycle their members | 1 |
| Dials, selectors, switches | yes: Control values, Set | done: atlas knob, ring, legend and readout; push buttons | 1 |
| Lamp columns (Console, Visual) | yes | done: a lamp and label a switch | 1 |
| Mixer pin matrix | yes: 74 `mix-<row>-<col>` controls, sound.go | done: pin grid, click toggles, wheel sets gain | 1 |
| Model bank (Visual · Model) | yes: rackhost.useBank, the picture's `Ctls` | done: shows the model's controls, relayout on a new bank | 1 |
| Scrolling, resizing, zoom | racksurface.View | done | 1 |
| Module screens (Scope 1 to 4, Monitor, Grid, Mod matrix, analyzers) | yes: `Canvases` CPU images | done: the seven canvases (three monitors, four scope tubes) are fetched off the UI goroutine at 30 Hz and redrawn only when their pixels change. Grid and the analyzers draw into the scene, not the panel | 2 |
| Meter readouts (Loudness, Distortion, Wow & Flutter, Counter, Timing, Features) | yes: meters.go writes them into the picture's text items | done: `led` items in seven segments (numbers) or the bold face (words), red on #170000 as on the page. Timing reads the window's own frame loop. Features has nothing to show natively yet | 2 |
| Keys (Keys module) and Matrix pads | yes: keysPic, matrixPic, `Act` | done: keys, pads, tabs and buttons drawn from the picture and hit through `Act`. A key sounds while it is held | 2 |
| Text controls (equation, banner, STL path) | yes: `Prompt`, text.go | done: a field over the cell, opened by a click or by `Prompt`. Enter sets and Escape cancels. The model's text controls get cells in Visual · Model | 2 |
| Header drag, reorder, hide/show modules | yes: rackstand.go, kept as the page keeps it | done: a header carries its module, a screw moves its bay (rackcanvas rackhold.go) | 4 |
| Docking and floating the panel (winbox-go), Desk and Contain modes | no (page only) | a panel window over the scene, docked to an edge | 4 |
| Info windows, tooltips, manual | yes: `Manual`, catalog titles | an info pane, hover tooltips from the catalog | 3 |
| Parts catalog | yes: rackcatalog | a picker for which modules show | 4 |
| Skins: knob style, LED color, phosphor (Style module) | values yes; the looks are CSS in pkg/attractor | rebuild the atlas per style; needs the styles' computed CSS captured into the catalog (panelatlas.Round reads computed style already) | 3 |
| Looks | yes: looks.go, linknow.go; the second window in the desktop app (gio/giooutput) | a phone has one window, and OUTPUT says so | 4 |
| Presets, permalinks | permalinks: yes (rackhost link.go, linknow.go); presets: page only (pkg/attractor storage) | keep presets in a file | 4 |
| Record (Record module) | yes: record.go writes a take | done: its monitor, its state (STBY, REC) and its takes, from the picture | 2 |

### The model view

The page draws every model with WebGL (pkg/glctx, panelgl and the scene
files in pkg/attractor, about 7k lines): indexed line lists with a gradient
fragment shader, points, textured quads for the terminals and the desk, and
the phosphor afterglow.

pkg/rasterview is the software twin of that line renderer: the same pose
composition and the same gradient shader in Go, drawing into an image.RGBA.
rackhost's `Scene` uses it, with water and phosphor applied on the CPU.
Phase 1 shows that image in a pane over the rack at half the pane's
pixels, scaled up when it is composed, at up to 30 frames a second.

Measured with `--frame-stats` (`chaosrack x11 start`, `chaosrack gio start`) while XTest wiggled a knob every
8 ms for 5 s (median time between presented frames, mean CPU draw time per
frame, and the whole process's CPU):

| Window | Display | 3D pane | Median | p99 | Draw | CPU |
|---|---|---|---|---|---|---|
| `chaosrack x11` | Xvfb | on, idle | 33.2 ms | | 1.6 ms | |
| `chaosrack x11` | Xvfb | off | 17.3 ms | 35.4 ms | 1.1 ms | 13% |
| `chaosrack x11` | Xvfb | on | 17.1 ms | 34.9 ms | 1.3 ms | 20% |
| `chaosrack x11` | X.Org | off | 17.1 ms | 35.3 ms | 1.3 ms | 15% |
| `chaosrack x11` | X.Org | on | 17.0 ms | 35.2 ms | 1.4 ms | 25% |
| `chaosrack gio` | X.Org, GPU | off | 17.4 ms | 37.1 ms | 1.3 ms | 23% |
| `chaosrack gio` | X.Org, GPU | on | 17.3 ms | 35.6 ms | 1.2 ms | 27% |

With the phase 2 screens, meters, keys and text fields drawn, the same run
at 800x530 on Xvfb gave a 17.1 ms median and 35.0 to 35.6 ms p99, against
17.4 ms and 36.0 ms for the build before them.

The rack's pacer is 60 Hz, so a turning knob is shown at about 58 frames a
second, and an idle rack with the pane shows the pane's 30. Under Xvfb Gio
renders with llvmpipe, which takes 3.5 to 4.5 cores at the same frame
times, so its CPU there says nothing about a real display.

chaosrack gio now draws the model on the GPU, native and in the browser:

- rasterview records the projected lines and their colors instead of
  rasterizing them (`View.Record`), and `rackhost.SceneFrame` returns them
  at the pane's full size with the glow, persistence, backdrop and CRT
  phosphor settings.
- The Gio fork's `gpu/glimage` lets an app draw into a texture with GL in
  Gio's frame (OpenGL and WebGL 2). progterm's `TabSurface.ImageSet` puts
  such an image over the surface, leaving given parts (the panel's window)
  to the frames.
- pkg/scenelayer draws a frame each time rackcanvas asks for the scene, so
  the Timing meter counts it and a scene error shows on the pane.
  gio/scenegl runs the page's passes: the analyzers' and terminals'
  textured quads, lines with the xy halo, afterglow, persistence,
  backdrop, water refraction and CRT. The grid's cells are drawn each in
  its own viewport, and recording reads the GPU's picture back.

Without GL ES 3 or WebGL 2, and on the Vulkan, D3D and Metal backends,
the Gio fork tells the drawer (`glimage.Fallback`) and the pane shows the
CPU picture at half the pane's pixels. On WebGL 1 the whole Gio window is
still black, the panel too, which is a Gio problem and not the model's.

In a browser at 1920x1080 (Intel HD 4000, medians of three alternating
runs, frames a second before and after): globe 36 and 37, lorenz 15 and
16, analyzer 23 and 40, water 6.5 and 12, CRT 13 and 14, terminal
animation 11 and 16. A 3x3 grid went from 4.7 to 3.5, as its nine cells
are now drawn at full size. Natively on Xvfb the median frame stayed at
17.6 ms.

### Audio

| Platform | Today | Needs | Phase |
|---|---|---|---|
| Linux | pkg/hostaudio speaks the PulseAudio protocol in pure Go, so it works under PipeWire's PulseAudio server. Verified: a `chaosrack` sink input appears and the generator's pitch follows its FREQ knob | nothing | 1 |
| Linux capture | rackhost records the monitor or an input (SetAudioSource) | a source picker | 2 |
| Android | no backend: there is no PulseAudio server | an AAudio (or OpenSL ES) player behind hostaudio's fill callback, cgo through the NDK, in the gio module; capture needs the microphone permission | 4 |

### The terminal

Done. Both windows are progterm terminals running websh in the process,
with chaosrack's commands, so the rack is a command in a tab and Ctrl+C
returns to the prompt, as in the page. The Terminal, Host Shell and
Terminal Animation models are still text in rackhost (`TextScene`,
`TypeKey`), drawn into the model pane as the page draws its pictures.

### Features ([features.md](features.md))

| Feature | Model in pure Go today | Gio side | Phase |
|---|---|---|---|
| Flows, maps, custom equations, Turtle, analysis | yes: rackhost scene and dynamics | the scene pane; knobs on the surface | 1 |
| Delay embeddings of live audio | yes: bus.go, stereo scope | the scene pane | 1 |
| Trails, Persist, Points | yes | the scene pane | 1 |
| Color gradients, CRT phosphor | yes: audiocolor.go, crt | the scene pane | 1 |
| Water, foam | yes: water.go, waterline.go | the scene pane | 1 |
| Generators, Model Out, Mixer, Mod matrix | yes: sound.go, modmatrix.go | done as controls | 1 |
| Terminals and desk | partly: TextScene, desk.go | done: the window is a terminal; desk windows remain | 3 |
| State: permalinks, presets, layout | permalinks: yes, the rest is page only | see Presets above | 4 |
| Recording | yes: record.go | done as a control | 2 |
| Audio transport (WebSocket, WebTransport) | server side only | not needed natively | none |

## Page-only controls

The Console's Build section (the TinyGo switch) is the page's alone: it
reloads the page on its other wasm build, and the native app has no wasm
build to switch to. It is marked `data-page-only`, which the capture
(pkg/rackpic collect.js) leaves out, and it is the last section of the
Console, so the native panel has no gap where it was. The switch has no id,
so nothing outside the page can name or flip it.

The ▤ button fades out while the panel is hidden, on the page and here,
and comes back while the pointer is over its corner. A tap in that corner
presses it, for a touch screen with no pointer to hover.

## What pkg/attractor would need

Nothing for phase 1. Later phases may want the knob style and LED color
tables (knobstyles, ledcolors) captured into the catalog, so the atlas can
draw every style the page has. That is a uitool capture change and does not
touch the page's Go and JS calls.

## Phases

1. Done. The control surface over the real engine, with native audio and
   the CPU model pane.
2. The module screens through `Canvases`, meter readouts from the picture,
   the Keys and Matrix pads through `Act`, and text controls. About 2k lines,
   in pkg/rackcanvas.
3. The model on the GPU (done: gpu/glimage in the fork, pkg/scenelayer, gio/scenegl), the
   skins, and the info pane. About 4 to 5k lines, part of it in the
   0magnet/gio fork.
4. Windowing (docking, floating, module order), presets and permalinks,
   and an Android build with an AAudio backend. About 3k lines.
