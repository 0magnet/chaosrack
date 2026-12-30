# Routing

Where every signal on the rack goes. Two modules share the routing bay: the
**Mixer**, which says where each *sound* goes, and the **Mod** matrix, which
says which *knobs* the rack's signal turns. The Mixer makes the signal the Mod
matrix reads, so they sit side by side.

The signal flow — what every source can be pinned to, and what reads each
row — is drawn at the front of the manual: [README](README.md#signal-flow).

## Mixer

<!-- key: mixer -->
Mixer — every sound on the rack, and where it goes.
Each column is a source (the capture, the generators, the model's x, y and z, the instruments);
each row is a destination: SPK L and R are the speakers, RACK L and R the rack's own signal, which the meters, the audio models, the scopes and the Mod matrix read, and MOD A and B two sends only the Mod matrix reads, for a source that should turn a knob without being heard or measured.
A pin where they cross puts the source there: press it to pin at full level, press again to take it away, and turn the wheel over it, or LVL beside the matrix, to set its gain;
a negative gain inverts it.
Several pins on a row are mixed.
The capture has no speaker pins: it is the system's own audio, already playing.

### The axes

- <!-- key: mx-from --> FROM — the columns: where a signal comes from
- <!-- key: mx-to --> TO — the rows: where it goes

### The matrix

<!-- key: mixer-matrix -->
The pins: a column for each source, a row for each place it can go.
Press a pin to put the source there at full level, press it again to take it away, turn the wheel over it to set its gain.
A dashed pin is one that cannot be made.

### The columns

- <!-- key: mix-group=cap --> CAP — the capture: what the system is playing (with chaosrack serve --audio), the rack's own speakers where that cannot be had, or the microphone with MIC on. While the rack is the only thing playing, its sound is read here directly, before it has gone out of the speakers and come back.
  Measured, never played: it has no speaker pins.
- <!-- key: mix-group=gen --> GEN — the four generators, as their knobs set them.
- <!-- key: mix-group=model --> MODEL — Model Out: the running model's x, y and z, its own equations run at audio rate.
  The model's SPD and LVL are at the top of its bank's last column.
- <!-- key: mix-group=inst --> INST — the instruments, in columns labeled KY (the keys), DR (the drums), TM (the tone matrix) and FX (the sounds a model makes itself: Pong's and Bounce's blips). FX is also how loud the machine's sound is heard while SOURCE on the Effects module is on system.
- <!-- key: mix-group=loop --> LOOP — the Looper's four layers, each in a column of its own, so a meter, a scope or a model can follow just one of them.
- <!-- key: mix-group=wander --> WANDER — the Wander module's three slow voltages. They are too slow to hear until RATE is high, and are here for the scopes and the MOD rows.
- <!-- key: mix-group=scene --> SCENE — a playing scene's own sound, its synth and its track (docs/scenes.md). It starts on both speakers and, while a scene plays, on the rack's two sides, so the models draw it.

- <!-- key: mix-src=cl --> CAP L — the capture's left channel
- <!-- key: mix-src=cr --> CAP R — the capture's right channel
- <!-- key: mix-src=g1 --> GEN 1 — the first generator
- <!-- key: mix-src=g2 --> GEN 2 — the second generator
- <!-- key: mix-src=g3 --> GEN 3 — the third generator
- <!-- key: mix-src=g4 --> GEN 4 — the fourth generator
- <!-- key: mix-src=mx --> MODEL X — the model's x, from Model Out
- <!-- key: mix-src=my --> MODEL Y — the model's y, from Model Out
- <!-- key: mix-src=mz --> MODEL Z — the model's z, from Model Out
- <!-- key: mix-src=ky --> KEYS — the keyboard, as the Synth bay voices it: its left on the L rows and MOD A, its right on the R rows and MOD B
- <!-- key: mix-src=dr --> DRUMS — the Matrix's rhythm section
- <!-- key: mix-src=tm --> MATRIX — the tone matrix's pings
- <!-- key: mix-src=fx --> SOUNDS — the running model's own sounds: Pong, Bounce. Its speaker pins are also how loud the machine's sound is heard while SOURCE on the Effects module is on system
- <!-- key: mix-src=wx --> WANDER X — the first of the Wander module's voltages. The speakers get it without its slowest movement, which they cannot play
- <!-- key: mix-src=wy --> WANDER Y — the second, as X
- <!-- key: mix-src=wz --> WANDER Z — the third, as X
- <!-- key: mix-src=l1 --> LOOP 1 — the Looper's first layer: its left on the L rows and MOD A, its right on the R rows and MOD B
- <!-- key: mix-src=l2 --> LOOP 2 — the Looper's second layer, as LOOP 1
- <!-- key: mix-src=l3 --> LOOP 3 — the Looper's third layer, as LOOP 1
- <!-- key: mix-src=l4 --> LOOP 4 — the Looper's fourth layer, as LOOP 1
- <!-- key: mix-src=scl --> SCENE L
 — the left of a playing scene's own sound, its synth and its track
- <!-- key: mix-src=scr --> SCENE R — the right of a playing scene's own sound

### The rows

- <!-- key: mix-row=sl --> SPK L — the left speaker
- <!-- key: mix-row=sr --> SPK R — the right speaker
- <!-- key: mix-row=rl --> RACK L — the left of the rack's signal: what the meters, the audio models, the scopes' RACK L and the Mod matrix's L read
- <!-- key: mix-row=rr --> RACK R — the right of the rack's signal
- <!-- key: mix-row=ma --> MOD A — a send to the Mod matrix's A column and nothing else: a source here turns knobs without being heard and without the meters seeing it
- <!-- key: mix-row=mb --> MOD B — the Mod matrix's B column, as MOD A is its A

A limiter guards the two speakers: sound that would peak over full scale, as a loud chord on the harpsichord does, is turned down as a whole, both sides alike, for as long as it is too loud. What stays under is not touched. The rack's signal and the sends are not limited.

A source pinned to RACK or MOD that CAP hears on the speakers as well is taken once, at its own pin's gain, while CAP is the rack's own speakers.

### A pin

`{src}` and `{row}` are the column and the row it joins; `{gain}` is its gain.

<!-- key: mixer-pin -->
{src} → {row}: {gain} — press to let all of it through, press again to take it away; the wheel sets how much

<!-- key: mixer-pin.none -->
{src} cannot go to {row}: the capture is the system's own audio, already on the speakers, and playing it back would feed it to itself

### PIN

<!-- key: mixer-sel -->
PIN — the pin LVL is setting: the last one pressed or turned, as source>row

### LVL

<!-- key: mixer-lvl -->
LVL — how much of the source the selected pin lets through: ×1 is all of it, ×0.5 half as strong, ×0 takes the pin away.
Below 0 it goes through upside down. You hear that only where it meets the same sound the right way up: GEN 1 at ×1 on RACK L and ×−1 on RACK R is L−R, and nothing in a mono sum.

### MIC

While what the machine plays is quiet, or does not come at all, the rack reads its own speakers instead, so the Keys, the Drums and the rest are drawn as they sound.

<!-- key: mixer-mic -->
MIC — what CAP records: off, what the machine plays (chaosrack serve --audio, or the native rack's monitor), or where that cannot be had, as on a phone or a page with no feed, the rack's own speakers; on, the microphone, asked for first. Off as the rack opens, so nothing hears the room until you ask

### ECHO

<!-- key: mixer-echo -->
ECHO — whether what this rack plays itself is in CAP a second time, as it comes back from the speakers. Off, CAP is everything else the machine plays, and the rack draws its own sound at once. On, CAP is one recording of it all, and your notes are drawn late while other music plays

Off needs PulseAudio or PipeWire. On Windows and macOS it is always as if on.

The pages of a browser look alike to the sound server, so chaosrack sees which sound starts when this page does.

If two start together it cannot tell, and CAP has everything until it can: a few seconds while this page sounds, by what it plays, or else once it has been silent and has stopped its own audio for a moment to find out.

The switch reads ECHO? meanwhile, and its tooltip says what CAP has now and how much sooner than you hear them your notes are drawn.

### A server that does not answer

A page paired with a chaosrack server of yours ([docs/remote-access.md](https://github.com/0magnet/chaosrack/blob/main/docs/remote-access.md)) takes CAP from it. While that server sends nothing, the Mixer's title line says so:

<!-- key: mixer-pair -->
The paired server {server} does not answer, so CAP is this page alone

<!-- key: mixer-pair-forget -->
Forget it: end the pairing in this browser. A new link from the server pairs it again

### SPREAD

<!-- key: mixer-spread -->
SPREAD — deals the notes of a chord on the Keys across RACK L, RACK R, MOD A and MOD B, one note to each in turn from the lowest, instead of the whole chord to every row KY is pinned to.
The Quad Embedding draws each note on an axis of its own then.
Turning it on pins KY to those four rows and takes CAP off the rack, since CAP hears the speakers and so the whole chord; turning it off puts both back.
The speakers play the chord whole either way.
The rows get the notes without the chorus, the pan and the fan of the Synth bay, which the speakers keep.

- <!-- key: mixer-spread=0 --> off — the whole chord on every row KY is pinned to
- <!-- key: mixer-spread=1 --> on — a note to each of the four rows, the fifth on the first row again

### Generators on the Mixer

`{gen}` is the generator's number.

<!-- key: gen-solo-btn -->
solo: lit, Gen {gen} is the only generator heard and on the rack's signal; the others keep their pins and their settings

## Mod

<!-- key: mod-matrix -->
Mod — audio modulation: the rack's signal turning the rack's knobs.
Each column is a source: RACK — the rack's signal, as the Mixer makes it, both sides summed (st) or one (L, R) — SEND, the Mixer's MOD A and B, which only modulation reads — or HEAD, where the model is drawn now (x, y, z, and r, its distance from the center).
Each row is a control: the running model's parameters, then the view's.
A pin routes the column to the row;
another pin in the same row moves the route;
a lit pin pressed again takes it away.
DEST, DPTH and SHAPE beside it and EQ under it are the selected row's route: which control, how deep, which way it moves, and which frequency bands drive it.

### The matrix

<!-- key: mod-grid -->
The routes: a column for each source, a row for each control, the model's parameters in the first block and the view's controls in the second.
A model with more than nine parameters shows them nine at a time, by the buttons under them.
One route to a row: press a pin to route its column to the row, another pin in the row to move it, a lit one to take it away;
the wheel over a lit pin sets its depth.

### The columns

- <!-- key: mod-group=rack --> RACK — the rack's signal, as the Mixer's RACK rows make it
- <!-- key: mod-group=send --> SEND — the Mixer's MOD A and B rows: whatever is pinned there, and nowhere else need it be
- <!-- key: mod-group=head --> HEAD — the head of the model's trail, where it is drawn now: the model steering itself.
  Not Model Out, which is the model as sound, on the Mixer.
- <!-- key: mod-group=video --> VIDEO — what is in the Video bay's picture, or the camera's (CAM, on the Console), measured on a small copy of each frame. At rest while there is none: dark, still, and the middle.
- <!-- key: mod-group=wander --> WANDER — the three slow voltages of the Wander module, by where they are and not by how loud. BANDS and the EQ do nothing to them

- <!-- key: mod-src=st --> st — both sides of the rack's signal summed drive the control
- <!-- key: mod-src=L --> L — RACK L alone drives the control
- <!-- key: mod-src=R --> R — RACK R alone drives the control
- <!-- key: mod-src=A --> A — the Mixer's MOD A send drives the control
- <!-- key: mod-src=B --> B — the Mixer's MOD B send drives the control
- <!-- key: mod-src=x --> head x — the attractor's own current x drives the control, so the system feeds back into itself.
  Small depths drift the shape;
  large ones make a different system, which is the point.
  Smoothed, because a loop that answers within a frame of its own output is an oscillator at the frame rate.
- <!-- key: mod-src=y --> head y — as head x, on the y coordinate
- <!-- key: mod-src=z --> head z — as head x, on the z coordinate.
  The classic one to try: a Lorenz whose rho follows its own z, at a DPTH of about 0.05.
  At the 0.4 a new route starts at, rho swings far enough below 24.7 that the chaos stops and the figure settles into one wing.
- <!-- key: mod-src=r --> head r — the attractor's distance from the origin drives the control: a source that does not care which way the orbit went, only how far out it is
- <!-- key: mod-src=br --> br — how bright the picture is, its mean, from black to white
- <!-- key: mod-src=mv --> mv — how much of the picture changed since the last frame: still is 0, and a hand waved across a quarter of it reaches about 1
- <!-- key: mod-src=cx --> cx — where the picture changed, across from its left edge to its right; the middle while nothing moves
- <!-- key: mod-src=cy --> cy — where the picture changed, up from its bottom edge to its top; the middle while nothing moves
- <!-- key: mod-src=wx --> WANDER X — the first of the Wander module's voltages drives the control, up and down from where its knob is
- <!-- key: mod-src=wy --> WANDER Y — the second, as X
- <!-- key: mod-src=wz --> WANDER Z — the third, as X

### A row

`{control}` is the control the row is for, and `{src}` a column.

<!-- key: mod-row -->
{control} — select this control: DEST, DPTH, SHAPE and EQ show its route

<!-- key: mod-pin -->
{src} → {control} — press to route, again to take it away; the wheel sets its depth

`{src}`, `{depth}` and `{shape}` are a routed control's route, added to its own tooltip.

<!-- key: mod-routed -->
Routed: {src} moves it, at depth {depth}, {shape} (the Mod matrix).
Its knob reads its setting; the route moves what the model is given, frame by frame.

### The pages of rows

`{first}` and `{last}` are the page's rows. The buttons are there only for a model with more than nine parameters.

<!-- key: mod-page -->
ROWS {first} to {last} — show these parameters of the model in the block above. Outlined in gold, it holds a route that the page on show hides. DEST steps through every page, and turns to the one its control is on

### DEST

<!-- key: mod-dest -->
DEST — which control the route here is for. The matrix's row names say the same; this knob steps through them, on every page.

- <!-- key: trio.modmx-dest=0 --> the next control in the list
- <!-- key: trio.modmx-dest=1 --> the first control in the list
- <!-- key: trio.modmx-dest=2 --> the control before it in the list

### DPTH

<!-- key: mod-depth -->
DPTH — how strongly the source drives the selected control; minus inverts it, 0 is no route at all.
At 1 the source at its loudest moves the control the whole width of its range, so past 1 it spends time held at an end.
How loud the source is does not matter: each band is measured against its own recent peak, so a quiet song moves the control as far as a loud one, and a generator's LVL does not change how far, only DPTH does.

<!-- key: mod-depth.field -->
Depth of the selected route — type or scroll

### SHAPE

- <!-- key: trio.modmx-shape=0 --> the next shape
- <!-- key: trio.modmx-shape=1 --> push, the first shape
- <!-- key: trio.modmx-shape=2 --> the shape before it

<!-- key: mod-shape -->
SHAPE — which way the source moves the selected control.
push: one way, the further the louder, as a route always has.
A steady tone holds it at one place however slow it is, so to have a control follow a slow generator, use wave.
swing: both ways around the control's setting — louder than the music has lately been one way, quieter the other — so it sits at its setting on average.
flip: out on a beat, the other way on the next, back between them.
wave: the signal itself, not how loud it is — the source's newest sample, either side of the setting, as an X-Y scope's beam moves;
a frame takes one sample, so a slow signal (a generator turned down to a few hertz) is traced, and a fast one lands anywhere in its swing.
Head x, y and z are centered under every shape: the model at the middle moves nothing.

### EQ

<!-- key: mod-eq -->
EQ — which frequency bands, low to high, drive the selected control.
Drag across the bars to paint them;
with none painted, the loudest band drives it.

<!-- key: mod-eq.strip -->
EQ for {control} — drag to pick which frequency bands (low→high) drive the {control} parameter
