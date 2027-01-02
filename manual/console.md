# Console

## Console

<!-- key: console -->
Console — Reset All, MIDI, the camera, and the switches for the rack itself and for motion.
The model is chosen with the MODEL knob in bay 1.

<!-- key: console.equation -->
Model — Reset All, which puts the whole rack back as it starts. Normalizing the view is on the View module's X, Y and Z knobs.

<!-- key: reset-all-btn -->
Reset parameters, colors, view pose, trail, gradient, effect switches (Fill, backdrops, the section and the Turtle's weight), display style, and the signal generator to their defaults (keeps your dock layout, interface size and stored looks, and the picture that a projector gets)

### Audio

<!-- key: console.audio -->
Audio — the subsystems that are switched on rather than patched in: hardware control over the rack (MIDI).
Where every sound goes is the Mixer's, in the routing bay.

### MIDI

<!-- key: midi-sw-cell -->
MIDI — a MIDI keyboard or controller plugged into the computer: CC 1 and up drive the model's continuous knobs in order, CC 21 to 29 the view (zoom, pan X, pan Y, spin X, Y and Z, period, trail and shift).
Notes play the Keys, as hard as they are struck, and the sustain pedal (CC 64) holds them; channel 10 plays the Drums, and a program change hops to a flow.
While a scene plays on the page, CC 1 and up turn its controls instead, and the key editor can record them.
The page takes the devices from the browser (WebMIDI). The native rack hears them on Linux only so far; elsewhere, or with no device to open, the switch goes back off and says why.

### Video

<!-- key: console.video -->
Video — the camera, which the rack reads as a picture: behind the model, on its surface, as a shader's image, and as modulation.

### Cam

<!-- key: cam-sw-cell -->
CAM — the camera. Off as the rack opens, so nothing watches the room until asked;
on, the page asks the browser for it, and the native rack opens /dev/video0 on Linux or the file its --camera flag names.
What the Video bay has on is the camera too, and CAM is on with it; so is a picture dropped on the page, or a video or picture named with ?camera=.
A refusal or no camera puts CAM back off and says why. Not on Android yet.

### Solo

<!-- key: gen-solo -->
Solo — you hear only the generator you pick; the others go quiet and keep their settings.
It alone is on the rack's signal and the speakers.

### Rack

<!-- key: console.rack -->
Rack — Power, Rack bay, Info, Fullscreen and Desk: the frame itself and the window it is drawn in, rather than anything in the signal path.

### Power

<!-- key: power-sw-cell -->
Power — the power of the whole rack.
Off, every display, lamp and screen goes dark, nothing sounds, and nothing is worked out, so the rack costs next to nothing.
Every setting is as it was when the power comes back. Notes and echoes that were sounding are gone, the Matrix goes on from its first step, the Looper keeps its layers and stands stopped, the Player is at the start of its song, and a scene stands paused where it was.

Without power you can still move what stays where you put it: the switches and the knobs with a pointer. They count when the power comes back.
A knob with a ring of LEDs has no position of its own, so it does nothing, and nor do the buttons, Reset All among them.

A module with a switch of its own, such as a scope, a monitor, the Radio or the Video, comes back as that switch then stands. A radio that was playing plays again. A shared screen does not: the browser asks for it anew.
A recording under way is finished and saved as the power goes.

To have no model and the rest of the rack on, turn the MODEL knob to OFF instead.

### Rack bay

<!-- key: handles-on-cell -->
Rack bay — draw the 19-inch frame each ROW of modules sits in: rails above and below, an ear each side, and blank panels filling the leftover at the end of the row on the same slot pitch.
The modules wrap, and a row is a bay, so a rack that has spilled onto a second row gets a second frame.
While it is on, a click on one of a bay's top screws moves the bay up a place, on a bottom screw down one;
the order is kept on this machine, and the addresses on a moved bay follow it.
A module can be carried by its header, with the frame shown or not. Most have a set place in their bay and go back to it as you let go. Sweep, Crush, Blend, Freeze, Keys, Player, Drums, Looper, Voice and Equation stay where you put them.

### Info

<!-- key: show-info-cell -->
Info — opens the Info window: the model playing, described, or, while the rack is off, the manual's page for the bay last worked at.

### Fullscreen

<!-- key: fullscreen-sw-cell -->
Fullscreen — the browser's full screen: the canvas fills the display, and the panel stays available

### Desk

<!-- key: desk-contain-cell -->
Desk — run this app inside a desktop: the desk becomes the environment, its panel takes the bottom of the screen, and the rack floats as a window on it with a task button beside the desk's own.
The scene keeps running behind.
Open a terminal, the host shell or the file manager from the desk's Applications menu.
The OTHER way to have the desk is as a MODEL (Solids → desk), where the whole desktop is drawn into the scene and turns with it.
This switch is the page's alone. A native window already stands on your own desktop, so there it does nothing.

### Motion

<!-- key: console.motion -->
Motion — whether the model is moving, and what is moving it: the Y spin, a freeze, and Jam, which plays the rack by itself.

<!-- key: auto-rotate-cell -->
Continuously spin the model about the vertical (Y) axis — it adds to the Y spin rate (ω, View). Off, the model stands still: the X, Y and Z rates go to 0

<!-- key: pause-sw-cell -->
Pause / freeze the animation

### Physics

<!-- key: phys-sw-wrap -->
Physics — give the turtle path weight: it becomes a rigid body in the plane of the screen, inside a room whose walls are the edges of the picture.
The ON button on GRAV, in the model bank after the Turtle Path's constants.
Press on the figure to pick it up and throw it;
press beside it to turn the view as usual.

### Jam / attract mode

<!-- key: jam-sw-cell -->
Jam / attract mode — the app performs itself: hops to a random attractor every 12–20 s with fresh gentle spin and occasional persist paint.
Never touches speaker outputs.

### Build

<!-- key: console.build -->
Build — which of the page's two WebAssembly builds runs it. Only on a page that has both; the native app has neither, so its Console has no Build section.

### TinyGo

<!-- key: wasm-switch-cell -->
TinyGo — run the page on its TinyGo build instead of the Go one. Flipping it reloads the page on the other build and keeps the rack's settings.

### Lyapunov

<!-- key: mro-* -->
Lyapunov — the largest exponent of the model on screen: how fast two nearby trajectories separate.
Positive means chaotic (prediction has a horizon);
about zero means periodic or quasi-periodic;
negative means the orbit is settling.
Flows are per unit time, maps per iterate.
Measured on demand, not per frame.

<!-- key: lyap-led -->
Largest Lyapunov exponent. /t = per unit time (flows), /n = per iterate (maps).

<!-- key: lyap-verdict -->
Plain reading of the exponent: chaotic, periodic, settling (converging) or diverged

<!-- key: lyap-remeasure -->
Re-measure now. A run is a few hundred thousand integration steps, so it is done on demand rather than every frame.

### Hold

<!-- key: mro-hold -->
Hold — what the flow's HOLD knob is doing, and how hard it pushes. For the flows, whose HOLD and LOOP are in the bank.

<!-- key: hold-led -->
What HOLD is doing. free: it is off.
seeking: it waits for the flow to come near the loop, or looks for the loop.
held: the flow is on it.
no loop: there is none at these constants, so the flow was let go.
refused: this flow has none that can be held

<!-- key: hold-nudge -->
How hard HOLD is pushing now, in percent of the flow's usual speed. Once the flow is held it falls almost to nothing

### Text

<!-- key: mro-scopetext -->
Text — what Fourier Text's beam writes, and the artwork of the Scanimate (A–Z, 0–9, dash, space).
In Fourier Text the harm knob in the bank sets how many harmonics each glyph keeps.

### The text field

<!-- key: stext-in -->
Text — what the beam writes: melt it with Fourier Text's harm knob, or bend it with the Scanimate

### Score

<!-- key: mro-pong -->
Score — each player's points; first past 9 resets the match.
The left and right knobs in the bank are the paddle pots.

<!-- key: pong-score-l -->
Left player's score (W/S, left-half touch, or the left pot)

<!-- key: pong-score-r -->
Right player's score (↑/↓, right-half touch, or the right pot)

### Wired

<!-- key: mro-sprottmorph -->
Wired — which two catalog systems the self-programming machine is blended between right now

### Live patch

<!-- key: smorph-led -->
Live patch — the current catalog blend, e.g. D-E 42% (100% = fully the next system); the sys knob parks it, the rate knob self-steps

### Kicks

<!-- key: mro-bounceball -->
Kicks — the machine's re-kicks since the mode started

### Machine re-kicks since the mode started

<!-- key: bounce-kicks -->
Machine re-kicks since the mode started — each is a decayed ball re-launched

### File

<!-- key: mro-stlfile -->
File — the stereolithograph on screen: load one with the load switch, or turn the solid knob in the bank to a built-in one

### Loaded STL

<!-- key: stlfile-led -->
Loaded STL — file name and triangle count (a stand-in cube shows until a file is loaded)

### Desktop style

<!-- key: desk-style-cell -->
Desktop style — four 3-D desktops reproduced over the scene.
Flat: ordinary windows.
Looking Glass (Sun, 2003): windows lean back in a legible stack;
double-click a title bar to turn one over and read its back.
Cube (Compiz, 2006): four workspaces on the faces of a cube;
the arrow keys spin it.
Metisse (2004): shift-drag a title bar to turn a window freely, and it stays live while turned.
BumpTop (2009): windows have weight and fall into a pile on top of the rack.

### Desktop style

<!-- key: desk-style -->
Desktop style — how the windows are drawn

<!-- key: rst-desk-style -->
Reset the desktop style

### Program

<!-- key: termanim-cell -->
Program — which terminal program runs on the quad, and behind or on the model when the Behind or Skin knob is set to animation: tuiwasm's animations and text demos; the list is built from what is registered, so it cannot drift from what is actually there.

### Program

<!-- key: termanim-pick -->
Program — which terminal program runs on the quad, behind the model, or on it

<!-- key: rst-termanim-pick -->
Reset the program (matrix)

### SWEEP

<!-- key: bif-sweep-cell -->
SWEEP — which parameter of the system being swept is the x axis of the diagram;
each column integrates the system fresh at that value and plots the maxima of z.
The system is the most recent flow mode.

### Swept parameter

<!-- key: bif-sweep -->
Swept parameter — which of the model's numbers runs along the diagram from left to right.
It is the x axis of the diagram.

<!-- key: rst-bif-sweep -->
Reset the swept parameter to the flow's first constant

### DRIVE

<!-- key: bif-drive-cell -->
DRIVE — what puts the system at a parameter value.
sweep is the diagram alone, computed left to right.
audio keeps the same diagram and points a cursor at it from the live audio envelope, so the branch structure under the music is lit up as it plays.
The diagram itself does not move: its x axis means something only because the parameter runs monotonically along it.
The envelope is the rack's signal, as the Mixer's RACK rows make it, and choosing audio is enough to start measuring it.

<!-- key: bif-drive -->
sweep: the diagram alone. audio: the envelope moves a cursor along it.

<!-- key: rst-bif-drive -->
Reset drive (sweep)

### Built-in solids

<!-- key: stlfile-builtin-cell -->
Built-in solids — the rack modules and the 19-inch frame at their real dimensions, the geometry as closed solids, and every attractor swept as a tube along its own trajectory.
Generated in the browser;
the same models are written as .stl files by `chaosrack stlgen`.

### Built-in solid

<!-- key: stlfile-builtin -->
Built-in solid — or a file loaded from disk

- <!-- key: stlfile-builtin=off --> file — the STL loaded with the load switch (a stand-in cube until one is)

### Lissajous keys

<!-- key: lissajou-keys -->
Keys — the notes you play draw the curve: each chord gives its own figure.
It takes a, b and c from the notes the Keys sound, the nearest small whole-number ratio within 20 cents, none over 20: a major triad draws 4:5:6 and a minor one 10:12:15.
The lowest three notes count. One note draws 1:1:2, and two draw their ratio with c the lower note an octave up.
The figure redraws as the chord changes and keeps the last chord while no key sounds. Off, the knobs come back.
A link carries it as ljk=1, and an agent throws it with control_set lissajou-keys.

### Pass-through

<!-- key: desk-pass -->
Pass-through — whether a click on the Desk goes to its windows, or turns the view.
It is where the mouse goes while the Desk MODEL is on screen.
Off: dragging turns the model, and Ctrl-drag reaches the desk.
On: dragging reaches the desk — moving windows, resizing them, pressing their buttons — and Ctrl-drag turns the model.
Control always inverts the switch, so both gestures are available either way.
The keyboard needs neither: double-click to type into the focused window, Esc to give it back.

### Restart the match

<!-- key: pong-restart -->
Restart the match — zero both scores and serve fresh

<!-- key: bounce-drop -->
Drop the ball again from the height knob's setting with a fresh drift

<!-- key: stlfile-load -->
Load an .stl file from disk (binary or ASCII)

<!-- key: dock-resize -->
Drag to resize the control panel

<!-- key: dock-controls -->
Dock the controls to an edge of the window, or detach as a floating panel

<!-- key: rack-editor -->
The rack editor — a small window with the rack in it, its bays one above the other: drag one to its place, put it away or back, and keep the setup under a name.
The right button on the rack opens it, or a long touch on bare panel. On the model they open a menu that has it too. Shift and the right button have the browser's own menu.
A click on a bay shows it on the rack. The copy button adds the same knobs for one layer.
A bay that is put away goes on working. STANDARD RACK has every bay back in its place. The setups are kept in this browser, and in the window with the window's settings.

<!-- key: dock-search -->
Find a control — the magnifying glass opens a text field over the title. Type an address as 9.4.3, a label, a module or words of the manual, and the best matches are listed by it.
Up and Down choose, Enter or a press goes there: the panel scrolls to the control and frames it for two seconds.
A model is found by its name or category and put on the rack. Escape or a second press closes the field.

<!-- key: dock-top -->
Dock the panel to the top edge

<!-- key: dock-bottom -->
Dock the panel to the bottom edge

<!-- key: dock-left -->
Dock the panel as a left sidebar

<!-- key: dock-right -->
Dock the panel as a right sidebar

<!-- key: dock-float -->
Detach the panel as a floating window

<!-- key: dock-footer -->
Dock the panel inline into the host page's footer, below its own content

## Style

<!-- key: style -->
Style — knob face + LED color, and CRT phosphor

### Knob

<!-- key: knobstyle-stack-cell -->
Knob — the face every knob in the rack wears (std / flat / vint / chrome / gold / carbon).

<!-- key: rst-knob-style -->
Reset the knob style

### Knob appearance

<!-- key: knob-style -->
Knob style — knob face appearance (std / flat / vint / chrome / gold / carbon)

- <!-- key: knob-style=std --> std — the standard knob face
- <!-- key: knob-style=flat --> flat — a matte face with no highlight
- <!-- key: knob-style=vint --> vint — a vintage cream face
- <!-- key: knob-style=chrome --> chrome — a polished metal face
- <!-- key: knob-style=gold --> gold — a brushed gold face
- <!-- key: knob-style=carbon --> carbon — a carbon-fiber face

### LED

<!-- key: ledcolor-cell -->
LED — the color of every readout in the rack.
Each dot round the knob is one color, in itself; the display under it names the one chosen.

<!-- key: rst-led-color -->
Reset the LED color

### LED color

<!-- key: led-color -->
LED color — readout color for every numeric LED readout

<!-- key: phosphor-cell -->
CRT phosphor for scope traces (Lissajous / Graphic Artist) — sets trace color + afterglow.
P31 crisp green … P7 blue→green … P33 long amber.

<!-- key: rst-phosphor -->
Reset the phosphor to off

### Phosphor

<!-- key: phosphor -->
Phosphor — CRT trace color + afterglow for scope modes (P31 crisp green … P7 blue→green … P33 long amber)

## Presets

<!-- key: preset -->
Presets — the current view, saved under a name.
A preset holds everything the permalink holds: the model, every knob and color, the effect switches, the parameters and the pose.
Recalling one resets to defaults and re-applies it, exactly as the numbered patch memories on this module do;
the difference is that these have names, and the address bar does not have to carry them.

### Preset name

<!-- key: preset-name -->
Preset name — what to file the current view under.
Saving over a name that already exists replaces it; leaving this empty files the view under the current model's name.

<!-- key: preset-save -->
Save the current view under the name beside it — the same complete state a permalink carries

<!-- key: preset-list -->
Presets saved in this browser

### Recall the selected preset

<!-- key: preset-recall -->
Recall the selected preset — resets to defaults and re-applies the saved view, and updates the address bar so it is immediately shareable

<!-- key: preset-del -->
Delete the selected preset

### Phosphor positions

- <!-- key: phosphor=0 --> no phosphor — the trace keeps the palette's own colors and CRT mode is off
- <!-- key: phosphor=1 --> P31 — the Tektronix standard: bright green, short to medium persistence
- <!-- key: phosphor=2 --> P1 — willemite yellow-green, medium persistence (about 24 ms)
- <!-- key: phosphor=3 --> P2 — yellow-green, long persistence
- <!-- key: phosphor=4 --> P3 — yellow-amber, medium persistence: the classic oscilloscope tube
- <!-- key: phosphor=5 --> P4 — television white, short persistence
- <!-- key: phosphor=6 --> P11 — photographic blue, short persistence: the tube built to expose film
- <!-- key: phosphor=7 --> P7 — two layers: a blue flash that dies fast over a green afterglow that lingers
- <!-- key: phosphor=8 --> P39 — long-persistence green, about 150 ms
- <!-- key: phosphor=9 --> P33 — radar amber: the longest persistence of the set

### LED color positions

- <!-- key: led-color=red --> red — the nixie-adjacent readout: highest contrast on black
- <!-- key: led-color=amber --> amber — the classic seven-segment LED, and the easiest on the eye
- <!-- key: led-color=green --> green — the VFD and early-terminal readout
- <!-- key: led-color=blue --> blue — bright and cold; the newest of the six as a real display
- <!-- key: led-color=cyan --> cyan — the hue the audio-mod readouts used before the LED color was a knob
- <!-- key: led-color=violet --> violet — no display was ever made in it; it is here because it reads well

### Desktop style positions

- <!-- key: desk-style=flat --> Flat — ordinary windows, lying in the plane of the screen
- <!-- key: desk-style=glass --> Looking Glass (Sun, 2003) — windows lean back in a legible stack; double-click a title bar to turn one over and read its back
- <!-- key: desk-style=cube --> Cube (Compiz, 2006) — four workspaces on the faces of a cube; the arrow keys spin it
- <!-- key: desk-style=metisse --> Metisse (2004) — shift-drag a title bar to turn a window freely, and it stays live while turned
- <!-- key: desk-style=bump --> BumpTop (2009) — windows have weight and fall into a pile on top of the rack

### Patch memories

<!-- key: patch-bank-cell -->
Patch memories — eight numbered snapshots of the whole rack. STO, then a number, stores; a number alone recalls.

<!-- key: patch-sto -->
Store mode — press STO, then a slot, to save the current patch there. Plain slot click recalls.

<!-- key: patch-slot -->
Patch memory {n} — click to recall; STO first to store the current patch

### DOCK

<!-- key: dock-label -->
DOCK — drag this label to resize the panel; the arrow buttons choose the dock edge or floating mode

### Show / hide

<!-- key: panel-toggle -->
Show / hide controls (brings them back if the model's 'Front' overlay is hiding them). While the controls are hidden the button is invisible until the pointer is over the bottom-left corner; on a touch screen, tap that corner.

## The manual page

The rack's own manual, at /manual: every bay, every module as it stands in the
rack and working, and every control by address.

<!-- key: manual-pop-bay -->
Take this bay out into a window of its own, to keep in view while you read on; closing it puts the bay back here

<!-- key: manual-away -->
This bay is in a window.

<!-- key: manual-model -->
The model, in a window of its own: closing it is OFF on the MODEL knob, and opening it brings the model back

## The reaction strip

<!-- key: agent-reactions -->
Reactions — while an AI agent plays the page over MCP, this strip lets you tell it what you think: 👍, 👎, more of this, and a short note sent with Enter.
Each is kept with the time on the rack's audio clock, so the agent can match it to what it played (reactions_read, docs/mcp.md).
The strip shows while an agent has called in the last ten minutes, or always with ?reactions in the page's address.
The Gio window has it too, for an agent on its --mcp, or always with --reactions.
