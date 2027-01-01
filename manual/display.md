# Display

## Layers · Colors

<!-- key: layers -->
Layers · Colors — how the picture is made up and colored.
BEHIND draws a second picture filling the canvas behind the model and SKIN paints one onto its surface;
BG is the color behind it all.
SRC is what the color follows, MAP how a value becomes a color, PERIOD and SHIFT the window on the map, and START, MID and END the gradient's own colors.
The buttons: F (fill) and B (back) on BEHIND, I (invert) on MAP, H (held) and N (negative back) on SRC.

### Backdrop

<!-- key: bg-cell -->
Backdrop — what is drawn behind the model, filling the canvas: the scrolling spectrogram, the XY oscilloscope, a live terminal, the whole desk, the video or the Rutt-Etra's lines.
Water is the exception: it is a LENS, drawn through the finished frame rather than behind it — drag on the canvas to make waves.
One at a time, or off.

<!-- key: rst-bg-visual -->
Reset the backdrop to off

### Backdrop

<!-- key: bg-visual -->
Backdrop — what is drawn behind the model

- <!-- key: bg-visual=off --> off — nothing behind the model; the background color alone
- <!-- key: bg-visual=spectrogram --> spectrogram — the scrolling spectrogram of the live audio fills the canvas behind the model
- <!-- key: bg-visual=xy --> xy scope — the stereo XY oscilloscope (a goniometer) behind the model
- <!-- key: bg-visual=terminal --> terminal — a live terminal, running a real shell, behind the model
- <!-- key: bg-visual=termanim --> animation — a terminal animation plays behind the model
- <!-- key: bg-visual=desk --> desk — the whole 3-D desktop, windows and all, behind the model
- <!-- key: bg-visual=shader --> shader — the Shader model's shader, on its own knobs, behind the model
- <!-- key: bg-visual=camera --> video — what the Video bay has on, or the camera (CAM, on the Console), cut to the canvas's shape and filling it, behind the model
- <!-- key: bg-visual=ruttetra --> rutt-etra — the Rutt-Etra's lines behind the model, of what the Video bay has on or of the sound, on their own knobs (B puts them in the bank).
  They are seen as the Rutt-Etra opens and stay so, whatever the view does. With the Rutt-Etra itself as the model there is nothing more behind it.
- <!-- key: bg-visual=water --> water (lens) — the exception: water is drawn THROUGH the finished frame rather than behind it; drag on the canvas to make waves

### Skin

<!-- key: skin-cell -->
Skin — what is painted ON the model's own surface, wrapped round it, for the models that have a surface to take it: the live spectrogram, a terminal, a terminal animation, the whole desk, the shader or the video.
Off leaves the wireframe.
The globe, the torus, the cube, the Polyhedron and the Chestahedron have a surface to take one, and so do the 4-D Solids, the One-Sided Surfaces, the Soap Films, the Knots, the Vibrating Shapes and Custom's drawn shapes that use v. On any other, every position looks like off.
The same pictures the Behind knob draws in the background;
this puts one on the object instead.

<!-- key: rst-skin-visual -->
Reset the skin to off

### Skin

<!-- key: skin-visual -->
Skin — what is painted on the model's surface

- <!-- key: skin-visual=off --> off — the model keeps its wireframe; nothing is painted on it
- <!-- key: skin-visual=spectrogram --> spectrogram — the live spectrogram is wrapped round the model's surface
- <!-- key: skin-visual=terminal --> terminal — a live terminal is wrapped round the model's surface
- <!-- key: skin-visual=termanim --> animation — a terminal animation (the Program picker's, matrix rain by default) is wrapped round the model's surface
- <!-- key: skin-visual=desk --> desk — the whole 3-D desktop is wrapped round the model's surface
- <!-- key: skin-visual=shader --> shader — the shader that BEHIND and the Shader model draw, square, wrapped round the surface as the video is. It needs WebGL 2 (the page) or GL ES 3 (the Gio window). The rack drawn on the CPU says so on its status line. BEHIND's B button shows the shader's knobs in the bank
- <!-- key: skin-visual=camera --> video — what the Video bay has on, or the camera (CAM), wrapped round the surface:
  round the sphere by longitude and latitude, the whole picture on each face of the cube, the torus by its two angles, a soap film without bending an angle, a knot's tube as often as fits along it, the faces of a 4-D Solid, with one picture round the 120-cell and the 600-cell

### Background color behind the model

<!-- key: grp-cbg -->
Background color behind the model — swatch or Hue / Level knob

<!-- key: color-bg -->
Background color

<!-- key: rst-color-bg -->
Reset background color

<!-- key: grp-cstart -->
Gradient START color (low end of the source axis) — pick with the swatch or dial it with the Hue (outer) / Level (inner) knob.
Used with MAP on 2-color or 3-color, and it is the whole color of the trace with SRC off. The hue sweep and the colormaps have colors of their own, so there it changes nothing.

<!-- key: color-base -->
Gradient start color

<!-- key: rst-color-base -->
Reset start color

<!-- key: grp-cmid -->
Gradient MIDDLE color — swatch or Hue / Level knob.
Used only with MAP on 3-color, and with SRC on something other than off.

<!-- key: color-mid -->
Gradient middle color

<!-- key: rst-color-mid -->
Reset middle color

<!-- key: grp-cend -->
Gradient END color (high end of the source axis) — swatch or Hue / Level knob.
Used with MAP on 2-color or 3-color, and with SRC on something other than off.

<!-- key: color-top -->
Gradient end color

<!-- key: rst-color-top -->
Reset end color

### Source

<!-- key: src-cell -->
Source — what the color follows.
OFF is a flat trace in the start swatch: the color follows nothing.
X / Y / Z follow a coordinate of the figure;
on the three delay embeddings those axes are one signal at three lags, so they color along different directions of the same figure rather than showing three different quantities.
TRAIL follows age along the window.
AUDIO paints the short-time spectral CENTROID along the trail — which frequency each moment sits at.
LEVEL paints the short-time LEVEL instead, which is the quantity the spectrogram backdrop is painting, so with one of the colormap palettes behind it the figure and the backdrop say the same thing in the same language;
AUDIO deliberately does not, and a figure colored by centroid over a spectrogram is not supposed to match it.
Only the Takens, stereo and polar embeddings have a trail that is a time axis, so elsewhere both are one flat tint.
The spectrogram, the RTA and the transfer function color a value of their own, so with one of those as the model this knob changes nothing; MAP still does.
A phosphor chosen on Style (Display) draws in its own color, and then this, MAP and the three swatches change nothing.

<!-- key: rst-gradient-source -->
Reset the color source

### Source

<!-- key: gradient-source -->
Source — what decides the color at each place of the figure, such as its height, its age or the sound.

- <!-- key: gradient-source=5 --> OFF — a flat trace in the start swatch; the color follows nothing at all
- <!-- key: gradient-source=0 --> X — the color follows the figure's X coordinate
- <!-- key: gradient-source=1 --> Y — the color follows the figure's Y coordinate
- <!-- key: gradient-source=2 --> Z — the color follows the figure's Z coordinate
- <!-- key: gradient-source=3 --> TRAIL — the color follows age along the trail, newest to oldest
- <!-- key: gradient-source=4 --> AUDIO — the color follows the short-time spectral centroid of the sound: which frequency the moment sits at, not how loud it is
- <!-- key: gradient-source=6 --> LEVEL — the color follows the short-time level, which is the quantity the spectrogram backdrop paints.
  Put a colormap palette behind it (heat, turbo, viridis, magma) and the figure and the backdrop agree: loud is the hot end in both
- <!-- key: gradient-source=11 --> dB — LEVEL on a decibel scale, −60 dB to full scale, FIXED: half way up the ramp is always −30 dB, so two moments can be compared.
  Linear level spends most of its range on the loudest few percent
- <!-- key: gradient-source=7 --> CORRELATION — how much L and R agree, at each point of the sweep.
  Fixed scale: the bottom of the ramp is out of phase (what vanishes when summed to mono), the middle uncorrelated, the top identical.
  A correlation meter says something in here is out of phase;
  this says WHICH PART
- <!-- key: gradient-source=8 --> SIDE — the level of (L−R)/2, the width of the image moment by moment.
  Auto-ranged: it answers which parts are wider than which.
  Turn WIDE and watch it respond
- <!-- key: gradient-source=9 --> BALANCE — which side the energy is on, hard left to hard right, FIXED with centered at the middle of the ramp.
  Meant for a diverging palette, where an image drifting off center shows as a color drift
- <!-- key: gradient-source=13 --> POSITION — the ANGLE of the (L,R) vector: hue IS the stereo position of the sample rather than a quantity computed about it.
  On a hue palette the figure's arms take a color per direction
- <!-- key: gradient-source=10 --> FLUX — how much the spectrum CHANGED from the previous slice, rectified so only increases count.
  Steady tones go flat and transients flash: onsets painted onto the trace
- <!-- key: gradient-source=12 --> PITCH — the centroid folded into one octave, so the same note is the same color in any register.
  Fixed, and least like the others on a hue palette: a melody becomes a sequence of hues that repeats when it does
- <!-- key: gradient-source=15 --> NOTE — the note being played, C at the bottom of the ramp and round to C at the top, the same color in every octave and on every instrument.
  Set MAP to HUE SWEEP and PERIOD to 1 to give each of the twelve its own hue. PITCH beside it follows how bright the sound is; this follows the period it repeats at.
  A chord takes one color, and noise keeps the color of the last note. Along the trail on Takens, Stereo and Polar, and line by line on Rutt-Etra drawing the sound; other models have no time along them and take one tint from the brightness
- <!-- key: gradient-source=14 --> VIDEO — what the Video bay has on, or the camera (CAM, on the Console): each line takes the color of the picture where it lands on the screen, the picture cut to the stage as BEHIND's video is. With CAM off the lines are colored by Z.
  Rutt-Etra's lines take the color of the place each point was scanned from, and of its test picture with nothing on.
  A model inside another takes the picture of the next of the Video bay's channels that has one on
- <!-- key: gradient-source=17 --> WRAP — the same picture over the model's front, where it turns with the model. PERIOD is its size and SHIFT its place.
  Rutt-Etra and Scanimate have it as on VIDEO

With a model of the rack as the picture of the Video bay, this module colors that model while Video shows it, and while Rutt-Etra does with its COLOR on model.

Each model comes up on its own colors: Z through 2-color for a figure in space, AUDIO through turbo for Takens and polar, which draw one channel, and CORRELATION through diverge for stereo, which draws two and is a goniometer: there Z is a delayed channel or the time sweep, an axis already drawn, while the correlation is the reading the drawing can lose (WIDE squeezes it out of the figure, and side-on the L/R plane is edge on). Correlation is on a fixed scale — red agreeing, gray unrelated, blue out of phase — so a color always means the same thing; audio is auto-ranged, so it says which parts of the trail were brighter than which. Neither map reaches black, where heat would lose quiet passages and draw out-of-phase material invisibly, and heat for the spectrogram. The rings follow the model only until you turn a knob in this module — from then on a change of model leaves them where you put them, until Reset All. A ring's reset button returns it to the running model's position.

### Map

<!-- key: map-cell -->
Map — how a value becomes a color, for every display in the rack including the spectrogram.
The list groups them by kind: your colors, the hue circle, ramps, even steps and signed.
2 and 3 mix the START, MID and END swatches;
HUE is a raw hue sweep;
heat, blue, gray, turbo, viridis and magma are the published colormaps, and DIVERGE is one for signed values.
Turbo and viridis are the even ones — equal steps in the value look like equal steps in color, which a hue sweep does not give you.
With SRC off there is no value to map, and the trace is the START swatch whatever this is on; the spectrogram, the RTA and the transfer function are mapped even then.
A phosphor chosen on Style (Display) takes over the colors, and then this changes nothing.

<!-- key: rst-gradient-colors -->
Reset the color map

### Map

<!-- key: gradient-colors -->
Map — which set of colors is used, from the lowest value to the highest.
It is how a value becomes a color.

- <!-- key: gradient-colors=2 --> 2-color — a straight mix between the start and end swatches
- <!-- key: gradient-colors=3 --> 3-color — the start, middle and end swatches mixed in turn
- <!-- key: gradient-colors=4 --> hue sweep — a raw sweep round the hue circle: vivid, and not perceptually even
- <!-- key: gradient-colors=5 --> heat — black through red and orange to white
- <!-- key: gradient-colors=6 --> blue — the cool counterpart of heat
- <!-- key: gradient-colors=7 --> gray — luminance alone: the map for reading shape rather than value
- <!-- key: gradient-colors=8 --> turbo — an even rainbow; equal steps in the value look like equal steps in color
- <!-- key: gradient-colors=9 --> viridis — even, and readable with color-blindness
- <!-- key: gradient-colors=10 --> magma — even, black through purple and red to cream
- <!-- key: gradient-colors=11 --> diverge — blue through gray to red, for a SIGNED value: correlation, balance, position. The two directions take opposite hues and the neutral middle is a lit gray, so out of phase is never drawn in black

### Palette period

<!-- key: grp-rainbow -->
Palette period — how many times the palette is crossed across the trail (low = a narrow slice of it, which the shift knob then sweeps).
Used with MAP on the hue sweep or a colormap (heat to diverge); on 2-color and 3-color the swatches are crossed once, and this changes nothing.

### Palette period value

<!-- key: slider-value-rfreq -->
Palette period value — type or scroll

### Palette period

<!-- key: rainbow-freq -->
Palette period — how many times the colors run through across what SRC follows, such as from one end of the line to the other.
With SRC on WRAP, or on VIDEO with a model inside, it is the size of the picture: below 1 larger, above 1 smaller.
In palette crossings.

<!-- key: rst-rfreq -->
Reset palette period

### Palette drift

<!-- key: grp-pdrift -->
Palette drift — the palette turned with time, in palette crossings a second, for every source and every map but mono.
The color index is the source's value times the period, plus the drift's turn: on TRAIL the bands ride with the beam, and a negative drift sends them back against it, which the period and MAP's I cannot.
0 leaves the picture as it was. Past either end of the palette the colors turn back rather than wrapping, as with SHIFT, so no seam crosses the figure.
It shares its place with FOAM, which takes it while BEHIND is the water.

### Palette drift value

<!-- key: slider-value-pdrift -->
Palette drift value — signed: negative runs against the beam

### Palette drift

<!-- key: palette-drift -->
Palette drift — makes the colors flow through the figure, either way. 0 holds them still.
In palette crossings a second, −4 to +4.

<!-- key: rst-pdrift -->
Reset palette drift to 0

### Palette shift

<!-- key: grp-pshift -->
Palette shift — where the window sits on the colormap, or how far the 2-color, 3-color and hue maps are moved along.
Turn the period down to a slice and this sweeps that slice along heat / blue / gray / turbo / viridis / magma;
route it from audio in the Mod module and the sound moves the figure THROUGH the map instead of only tinting it.
Past either end the map turns back rather than wrapping — turbo's two ends are different colors, and joining them puts a hard seam across the figure — so ±1 is the reversed map, not a dead stop.
It turns every MAP. DRIFT turns it with time.

### Palette shift value

<!-- key: slider-value-pshift -->
Palette shift value — type or scroll

### Palette shift

<!-- key: palette-shift -->
Palette shift — moves the colors along, so another one comes first.
It is where the colormap window starts.

<!-- key: rst-pshift -->
Reset palette shift

### Foam

<!-- key: grp-foam -->
Foam — bubbles on the water, where the model moves through its surface.
It needs two other controls: BEHIND on water, and FORE (on Zoom) near its middle so the model is part-way through the rack, since that is where it meets the water. Without both it changes nothing.
Each bubble comes up where the model churns the water and rides the water's own flow, round with each passing wave and a little onward; neighbors drift together into rafts; and after a second to a quarter of a minute of the tank's clock each bursts at once, leaving a ring of ripples. Most are tiny and a few are large.
A floating bubble is seen by how it bends what is under it: the collar of water it lifts gathers the scene into a rim, and the hollow beneath it shrinks the scene, as a fisheye does. Only its film's edge shines, faintly, with the model's light.
Zero is clear water.

### Foam value

<!-- key: slider-value-foam -->
Foam value — type or scroll

### Foam

<!-- key: water-foam -->
Foam — how many bubbles the waterline makes, in percent

<!-- key: rst-foam -->
Reset foam

### Persist

<!-- key: persist-cell -->
Persist — the model's traced lines kept and fading, rather than the screen.
With M on, each frame's newest lines are kept in the model's own coordinates, stamped with when they were traced, and drawn every frame through the view as it is now: a turned view shows them where they were traced and nothing smears.
Each kept line fades out over the knob's seconds and is added to what is under it, so where the trace passes often it glows brighter.
TRAIL's + keeps the screen instead, a picture that moves with nothing; M and TRAIL's + are one or the other.
The page and the native rack keep the same lines. The terminal, X11 and render front ends draw only the live trace.

### Persist value

<!-- key: slider-value-fade -->
Persist value — type or scroll, in seconds

### Persist

<!-- key: persist-fade -->
Persist — how many seconds a kept line lasts, 1 to 60. It needs M on.
The kept lines are held in a ring of 524288 vertices on the GPU; a long time on a fast model keeps fewer lines a frame so the ring always covers it.

<!-- key: rst-fade -->
Reset persist time

<!-- key: persist-model -->
Model persistence — keeps the traced lines where they were drawn on the figure, fading over PERSIST's seconds. Turning the view does not smear them.
It is PERSIST's M button, and turns TRAIL's + off.

<!-- key: persist-sweep -->
Sweep — the rotation knobs turn the figure inside the lines it leaves, so a turning ring fills out a solid shape. Turning it on turns M on, and turning M off turns it off.
It is PERSIST's S button.

<!-- key: persist-export -->
Export — saves the kept lines as a file for a 3D printer and a 3D model. It needs M on.
It is PERSIST's E button; the files are an STL and an OBJ.

### P-unit buttons in Layers · Colors

The module's switches are buttons on the P-units they concern.

- <!-- key: trio.persist-fade=0 --> M (PERSIST): model — keep the traced lines in the model's coordinates, fading over the knob's seconds. Turns TRAIL's + off.
- <!-- key: trio.persist-fade=1 --> S (PERSIST): sweep — turns M on; the rotation knobs and auto-rotate turn the model inside what is kept, so the kept lines are what it swept through: a torus turning about one axis becomes a solid. A drag turns the view of all of it. Off, the rotation turns the view as always.
- <!-- key: trio.persist-fade=2 --> E (PERSIST): export — what is kept, as an STL to print and an OBJ.
  When the sweep turned the model a full turn about one axis (S on, auto-rotate or one rotation knob), the export is that surface of revolution, closed so it prints.
  It is the figure's profile against the axis, revolved, so a chestahedron turning becomes a bell.
  Anything else, an attractor or a sweep about more than one axis, is the kept lines as thin six-sided prisms (at most 10000 lines, radius 0.4% of the figure's size), or its points as small octahedra.
  The STL is fitted to 100 mm across; the OBJ is in the model's own units and holds the kept lines too.
  The page downloads both; a native rack saves them in its working directory, beside its recordings, and the Record module's log says where.
- <!-- key: trio.bg-visual=0 --> F (BEHIND): fill — the Spectrogram or the Video model drawn as the whole screen, face-on, instead of on a plane that turns.
  The video is cut to the screen's shape. Only those two models;
  either picture behind another model always fills.
- <!-- key: trio.bg-visual=1 --> B (BEHIND): back — Layers · Colors edits the backdrop's colors instead of the model's, and the bank shows the backdrop's controls.
  Applies to a flat backdrop, to the Rutt-Etra BEHIND, and to the shader BEHIND or on SKIN.
- <!-- key: trio.gradient-colors=0 --> I (MAP): invert — reverse the palette direction (start and end swapped)
- <!-- key: trio.gradient-colors=1 --> K (MAP): key — the color key at the top left of the model: what the color follows, and what the bottom, middle and top of the ramp mean now; dark until pressed
- <!-- key: trio.gradient-source=0 --> H (SRC): held — the color range stops refitting to the source
- <!-- key: trio.gradient-source=1 --> N (SRC): negative — the half of the model that is turned away has its colors inverted

### Fill

<!-- key: spect-fill-cell -->
Fill the screen with the spectrogram or the video (face-on) instead of the rotatable plane

<!-- key: gradient-reverse-cell -->
Reverse the color-gradient direction (swap start and end)

<!-- key: color-key-sw-cell -->
Show the color key: the source, and what the ramp's ends mean.
A fixed scale is labeled with its marks (correlation −1 / 0 / +1, balance R / center / L, dB −60 / −30 / 0, pitch A / D♯ / A);
an auto-ranged one with the span it is being mapped across right now (the centroid in Hz, level and side in dB), which moves with the music;
a coordinate with what that axis is in the model (s(t−2τ) in Takens, time on the Stereo goniometer positions).

### Held

<!-- key: color-lock-sw-cell -->
Held — stop the color range refitting itself.
Auto stretches the ramp to what is in view, which keeps a quiet passage visible and means the same color says different things a minute apart;
held freezes it, so color is comparable between moments.
No effect on sources already on a fixed scale (dB, corr, bal, pos, pitch).

### Negative back

<!-- key: back-negative-sw-cell -->
Negative back — the half of the model that is turned away from you has its colors inverted, whatever SRC is on. It is SRC's N button.

### Back

<!-- key: edit-back-cell -->
Back — point Layers · Colors at the BACKDROP instead of the model: its map, its start, mid and end, its period, each kept apart from the model's.
The MODEL knob and the bank show the backdrop's own controls while it is on, and choose among the backdrops.
With src OFF a terminal, animation, desk or scope keeps its own colors;
any other src redraws it through the map by brightness.
The shader, BEHIND or on SKIN, puts its picker, MIX, SPD and knobs A to H in the bank and keeps its own colors.
The Rutt-Etra BEHIND puts its own knobs there, SOURCE and those of a model inside the picture as well. With src OFF it has the colors it opens with.
Off, the panel is on the model again.
With BEHIND off and nothing on SKIN there is no backdrop to edit, and it changes nothing.

### Color range

<!-- key: color-lock -->
Color range — auto keeps stretching the colors to fit the sound, held keeps them as they are now. It matters where the figure is drawn from sound and SRC follows it.

- <!-- key: color-lock=0 --> AUTO — the ramp refits itself to what is in view
- <!-- key: color-lock=1 --> HELD — the ramp stays where it is, so color is comparable between moments

## Spectro

<!-- key: spectro -->
Spectro — the spectrogram's own controls, wherever it is: the model (Spectrogram), the skin painted on a surface (SKIN on spectrogram), or the backdrop filling the canvas behind the model (BEHIND on spectrogram).
They are positions in the model bank, the same for every model, and change nothing until one of those three puts a spectrogram on screen.

## Record

<!-- key: record -->
Record — a monitor showing exactly what will be captured, and the transport that captures it.
The picture is the recorded area, not the whole canvas, so what you see here is what lands in the file.

### Monitor

<!-- key: rec-preview-cell -->
Monitor — the recorded area, live.
Letterboxed, so the shape of the picture is the shape of the region.
Timecode and status are burned into the picture the way a field monitor overlays them.

### Monitor

<!-- key: rec-mon-on-cell -->
Monitor — power to this module's screen.
The picture is a copy out of the model's own drawing buffer every frame, which is not free;
the rack shows every module in a bay now, so a screen you are not watching needs a switch of its own rather than relying on the module being put away.
Off, the glass goes dark and the module costs nothing.

### Format

<!-- key: rec-format -->
Format — WebM video with the rack's sound (small, and plays anywhere a browser does; a native rack makes it with ffmpeg, which has to be installed) or animated GIF (256 colors, larger per second, plays anywhere at all, and silent: a GIF has no sound).
The sound is what the speakers play, from the Mixer's speaker pair: the Keys, the Drums, the Matrix, the generators, the Player, and the mic or line where the Mixer puts them on the speakers.
The GIF's palette is built from the clip itself, so gradients do not band.

### Format

<!-- key: rec-gif-sw -->
Format — webm records video with the sound the speakers play; gif records an animated GIF, bigger, with fewer colors and no sound, but it plays anywhere an image does.

### Area

<!-- key: rec-area -->
Area — the whole canvas, or a region you drag on it.
Switching to region takes the canvas's drag until you have chosen an area, then gives it back; the monitor shows what you picked.

<!-- key: rec-region-sw -->
What gets recorded: the full canvas, or a region of it.
On region, drag on the canvas to choose the area — that drag picks the region instead of turning the model, and the camera comes back as soon as you let go.
The dashed outline stays to show the choice;
switch back to full to clear it.

### Record

<!-- key: rec-btn -->
Record — starts capturing the area on the monitor. Press again, or Stop, to end the take and save the file.

### Stop

<!-- key: rec-stop-btn -->
Stop — ends the take and saves. A GIF is encoded when it stops, which takes a moment for a long clip.

### Still

<!-- key: screenshot-btn -->
Still — saves a PNG of what is on the monitor, at full resolution.
Honors the area switch, so with a region set it captures the region and not the whole canvas.

### Record sound

<!-- key: rec-wav-btn -->
Record sound — saves what the speakers play as a WAV file, uncompressed: 16 bits, left and right. Press to start and again, or Stop, to save.
It runs beside a take of the picture. After five minutes it ends and saves by itself.

### Media

<!-- key: rec-meter-fill-cell -->
Media — how much of a GIF's frame budget the take has used.
A GIF is held in memory until it is encoded, so it has a hard ceiling and stops there on its own;
WebM has no such budget, and the bar stays empty for it.

### Last take

<!-- key: rec-log-cell -->
Last take — what the previous recording came out as.
A GIF is encoded when the take ends, so its size is not known until then; this is where it appears.

## View

<!-- key: view -->
View — orientation: per-axis angle knobs and continuous spin rates

### X axis

<!-- key: knob-x-cell -->
X axis — the angle knob and its spin rate (ω)

### Layer buttons

<!-- key: layer-pick=outer -->
Layer 1 — the View and bay 1's knobs have the model on the screen, as LAYER on outer

<!-- key: layer-pick=inner -->
Layer 2 — the View and bay 1's knobs have the model inside it, as LAYER on inner. Dead with no model inside

### Layer bays

<!-- key: layer-bay-view -->
The View of one layer, whatever LAYER is on: its angles, its place and its size.
Layer 1 is the model on the screen and layer 2 the one inside it. The standard rack has both bays put away: the right button on the rack opens the editor, which puts them on it.

### Layer bay's model

<!-- key: layer-bay-model -->
The knobs of the model of one layer, whatever LAYER is on. They are bay 1's: a knob turned in either place turns in both.
Layer 2 is dark with no model inside.

### Layer bay's empty place

<!-- key: layer-bay-blank -->
Unassigned — the model of this layer has no control here

### X rotation angle

<!-- key: knob-x -->
X rotation angle — drag or turn to tilt about X

### X rotation angle in degrees

<!-- key: led-x -->
X rotation angle in degrees — drag the model or turn the outer ring to change

### X spin rate

<!-- key: rotation-controls-x -->
X spin rate — continuous rotation about X

### X spin rate value

<!-- key: slider-value-x -->
X spin rate value — type or scroll

<!-- key: rst-rx -->
Reset X angle + spin rate

<!-- key: normalize-x-btn -->
Normalize X+ — turn the model's X axis straight toward you and stop any spin

<!-- key: normalize-x-back-btn -->
Normalize X− — look from the other end of X, and stop any spin

### Y axis

<!-- key: knob-y-cell -->
Y axis — the angle knob and its spin rate (ω)

### Y rotation angle

<!-- key: knob-y -->
Y rotation angle — drag or turn to tilt about Y

### Y rotation angle in degrees

<!-- key: led-y -->
Y rotation angle in degrees — drag the model or turn the outer ring to change

### Y spin rate

<!-- key: rotation-controls-y -->
Y spin rate — continuous rotation about Y

### Y spin rate value

<!-- key: slider-value-y -->
Y spin rate value — type or scroll

<!-- key: rst-ry -->
Reset Y angle + spin rate

<!-- key: normalize-y-btn -->
Normalize Y+ — turn the model's Y axis (up) straight toward you, looking down on its top, and stop any spin

<!-- key: normalize-y-back-btn -->
Normalize Y− — look from straight below, and stop any spin

### Z axis

<!-- key: knob-z-cell -->
Z axis — the angle knob and its spin rate (ω)

### Z rotation angle

<!-- key: knob-z -->
Z rotation angle — drag near the rim to roll about Z

### Z rotation angle in degrees

<!-- key: led-z -->
Z rotation angle in degrees — drag near the rim or turn the outer ring to change

### Z spin rate

<!-- key: rotation-controls-z -->
Z spin rate — continuous rotation about Z

### Z spin rate value

<!-- key: slider-value-z -->
Z spin rate value — type or scroll

<!-- key: rst-rz -->
Reset Z angle + spin rate

<!-- key: normalize-btn -->
Normalize Z+ — the default (identity) orientation, square to the screen, with no spin

<!-- key: normalize-z-back-btn -->
Normalize Z− — look from behind, and stop any spin

### X position

<!-- key: slider-value-panx-cell -->
X position — slides the model sideways.
The knob turns once round, its middle the center: half a turn either way is the edge of its travel, and the readout is how far it has turned, in degrees, like the angle knob beside it.

<!-- key: slider-value-panx -->
X position, in degrees of the knob's turn — type or scroll

### X position

<!-- key: pan-x -->
X position — slide the model horizontally

<!-- key: rst-panx -->
Reset X position

### Y position

<!-- key: slider-value-pany-cell -->
Y position — slides the model up and down.
The knob turns once round, its middle the center: half a turn either way is the edge of its travel, and the readout is how far it has turned, in degrees, like the angle knob beside it.

<!-- key: slider-value-pany -->
Y position, in degrees of the knob's turn — type or scroll

### Y position

<!-- key: pan-y -->
Y position — slide the model vertically

<!-- key: rst-pany -->
Reset Y position

<!-- key: slider-value-zoom-cell -->
Zoom, and Fore nested on top of it.
ZOOM is the camera's distance, on a knob that turns once round like the position knobs, its readout in degrees of that turn.
FORE is where the model sits relative to the rack, as a moving partition rather than a switch.
Fully back and all of it is behind the controls;
fully forward and all of it is in front;
anywhere between and the panel cuts through it, near half in front and far half behind.
The cut is a plane parallel to the screen, so it stays put as you turn the model.
A flat picture — the spectrogram, the terminal — has no depth to cut, so it moves whole.
The reset puts both back.

### Zoom, in degrees of the knob's turn

<!-- key: slider-value-zoom -->
Zoom, in degrees of the knob's turn — type or scroll

### Zoom

<!-- key: camera-zoom -->
Zoom — how near you are to the model.
It is the camera's distance.
The view is framed when a model is chosen, and then nothing but your hand moves it: a figure that a knob makes larger is drawn larger. ↺ frames the figure as it is now.

### Fore

<!-- key: slider-value-fore -->
Fore — -1 is entirely behind the rack, +1 entirely in front, 0 cuts through the middle

### Fore

<!-- key: model-fore -->
Fore — brings the model out in front of the rack's panel, or puts it back behind it.
It slides the model through the rack. With BEHIND on water the rack is the water's surface: in front is out of the water, behind is under it. The rack in a terminal or an X11 window draws nothing over its panel, so there it shows only with water

<!-- key: rst-zoom -->
Reset zoom and Fore

## Monitor

<!-- key: view-monitor -->
Monitor — the picture on a screen of its own at the head of the display bay, beside the knobs that turn, move and zoom it, as the Record monitor heads the console bay and the model's monitor the model bay.
Turn the view, pan it or change how it is drawn and the result is in front of you, without looking away from the knobs to the canvas.
Under it are the knob and the buttons that give the model other settings: at random, a little changed, or sixteen to pick from.

### Screen

<!-- key: view-preview-cell -->
Screen — the picture as the Record monitor frames it (its area), fitted, a copy every tenth of a second.

### Monitor

<!-- key: view-mon-on-cell -->
Monitor — power to this screen. Off, it goes dark and costs nothing; the copy out of the drawing buffer is not free.

### Random

<!-- key: mutate-random -->
Random — new settings for the model that is running. Only its own settings change: a flow's or a map's constants, or the numbers that make a shape. The figure or form chosen by a selector stays, and so do the view, the colors, the sound and the routes.
A flow's constants are picked around their usual values, as most of a constant's range gives no figure at all. A shape's are picked from anywhere on their knobs.
Each pick is run out of sight first. One that flies off, comes to rest or fills next to nothing is passed over and another is tried, up to sixteen. A plain loop is taken only when the model has nothing fuller to give. If none is good, nothing changes. A model drawn from the sound is not judged this way, as it has no figure until there is a sound.
The view stays where it is, unless the new figure would run off the picture, or is less than half as large as the one the view was fitted to. Then it is fitted once.
With Focus on a cell of the Grid, only that cell changes. While Vary is on, the new settings become the first cell and the others are made from it.
The settings go into the link like any others, so a find can be shared. Back undoes it.

### Mutate

<!-- key: mutate-near -->
Mutate — moves each of the model's settings a little, up or down. Amount says how far at most. It changes the same knobs as Random and passes over the same bad picks, and it never moves the view.
With Focus on a cell of the Grid, only that cell changes. While Vary is on, the changed settings become the first cell and the others are made from it.

### Amount

<!-- key: mutate-amount -->
Amount — how far Mutate and Vary may move a knob, in percent of its range. At 10 a knob that goes from 1 to 60 moves by up to about 6 either way. A knob that covers a wide span of sizes, such as 0.01 to 1, moves by a share of its doublings.
The V button beside it switches Vary on and off.

- <!-- key: trio.mutate-amount=0 --> vary — sixteen cells, the present settings and fifteen others up to Amount away from them; click the one you like best and the next fifteen are made from it. Lit while the sixteen are shown. Press again to go back to one picture with the settings of the first cell

<!-- key: rst-mutate-amount -->
Reset Amount (10)

### Vary

<!-- key: mutate-sheet -->
Vary — sixteen cells: the present settings in the first one, top left, and fifteen others a little away from them, by up to Amount.
More are tried than are shown. One that looks like another cell, or is a plain loop when yours is not, is left out for a better one. Where a small change hardly shows, as on the Lorenz, turn Amount up for cells that differ more.
Click the cell you like best. It moves to the first place, its settings go onto the knobs, and fifteen new ones are made from it. A few clicks lead a long way, and as the first cell is always the one you had, nothing good is lost. A second click soon after the first keeps the cell and closes the sheet.
Without a pointer, pick the cell with Focus and press Take.
While a cell is in focus its knobs can be turned by hand, as in any grid. Set Grid to another size and the next Take fills that many cells.
Switched off, the Grid goes back to what it was before, and the model keeps the settings of the first cell. Choosing another model switches it off too.
The link carries all sixteen cells.

### Take

<!-- key: mutate-take -->
Take — makes the cell that Focus is on the first of the next sixteen, as a click on it does while Vary is on. With Focus on all, it makes sixteen others from the same settings. On a grid that shows something else, such as a sweep, it switches Vary on with that cell as the first.

### Back

<!-- key: mutate-back -->
Back — goes back to the settings before the last Random, Mutate, Take or Vary, up to 32 presses deep. It is the same Back as the B button on from, so it also undoes a click on a cell of the Grid.

### Settings that cannot be changed at random

<!-- key: mutate-why -->
Not on this model: {why}.

## Grid

<!-- key: grid -->
Grid — how many views of the model are drawn, what differs between them, and which of them the knobs are pointed at.
It sits beside View, Display and Layers · Colors because it is a question about the picture, not about the signal: Display is how one trajectory is drawn, View is where the camera is, and this is how many cameras there are.

### Grid

<!-- key: view-n-stack-cell -->
Grid — how many views of the model are drawn: 1, 2, 3, 4, 6, 8, 9, 12 or 16. Two and three stand in a row, 6 is three by two, 8 four by two and 12 four by three; on a stage taller than wide the sheet turns on its side, so a strip runs down it.
A grid is not that many instruments configured by hand: pick what varies with the Sweep dial and the cells draw that parameter's range, which is a contact sheet of one setting rather than sixteen panels to fill in.
The camera stands off far enough for the largest cell to fit, so the figures in a sheet are to one scale. They fill their cells as they are posed; figures that turn are fitted all the way round, so that none is cut off.
A sweep of a list shorter than the grid leaves the cells it does not need out, and the others take their room.
Each cell shows what it holds in its top left corner, in the parameter's own units (R 2.45 on the torus, or R 2.45 · r 1.2 with two sweeps), or the coloring's name, and its model's when they differ. GRID's L hides them.
A click on a cell focuses it. A shift click narrows from and to to the values of the cells either side of it, so the sheet zooms into the parameter space there. A double click makes the cell the model's own setting: its values go onto the knobs and the grid goes back to one cell. B on from puts back what the last of these changed.

- <!-- key: view-n=0 --> 1 — a single view
- <!-- key: view-n=1 --> 2 — side by side
- <!-- key: view-n=5 --> 3 — a strip of three
- <!-- key: view-n=2 --> 4 — two by two
- <!-- key: view-n=6 --> 6 — three by two
- <!-- key: view-n=7 --> 8 — four by two
- <!-- key: view-n=3 --> 9 — three by three
- <!-- key: view-n=8 --> 12 — four by three
- <!-- key: view-n=4 --> 16 — four by four

<!-- key: rst-view-n -->
Reset the grid (1)

### Grid buttons

- <!-- key: trio.view-n=0 --> T: tile — the cells side by side, each in its own part of the screen (lit while tiled)
- <!-- key: trio.view-n=1 --> O: overlay — every cell drawn over the whole screen, one on top of another; each cell after the first in a color of its own, unless the sweep is of the coloring
- <!-- key: trio.view-n=2 --> L: labels — each cell's swept values in its corner, on the scene and in a screenshot (lit while shown)

### Labels

<!-- key: grid-lbl -->
Labels — each cell's swept values in its top left corner, in the parameter's own units, or the source's or map's name for a coloring sweep. What a cell has by hand is said after it, in place of what it is swept to.
Overlaid, they stand one under another, each in its cell's color.
On the scene and in screenshots. A recording of the page leaves them out, as the page records its canvas and the labels are drawn over it. The native rack's takes and chaosrack render carry them only with R on from.
The L button on GRID.

### Labels in recordings

<!-- key: grid-lbl-rec -->
Labels in recordings — the cells' labels in the native rack's takes and in chaosrack render's output too. Off by default, so a render is the picture alone. The R button on from.

### Overlay

<!-- key: grid-ovl -->
Overlay — the grid's cells drawn one over another on the whole screen instead of side by side.
Cells after the first are drawn each in a single color of its own (the second green, then further hues) so they can be told apart, except where the sweep is of the coloring, which is what differs then.
With a start sweep of two cells this is the twin-trajectory display: the model and a copy started ε away, separating at the attractor's own rate.
The O button on GRID.

### Sweep

<!-- key: sweep-p-stack-cell -->
Sweep — which parameter varies across the grid, and the from and to knobs beside this one say over how much of its range.
This is what makes a grid of sixteen usable: rather than sixteen panels to fill in, one dial says what differs and the cells draw that parameter's space, like a contact sheet.
The list is the CURRENT model's own parameters, so it changes with the mode.
A flow offers start too: each cell integrates its own trajectory, started ε from the model's own.
A flow's and a map's constants stand at the end of the list: each cell then runs a path of its own at its value, fitted to the cell.
csrc and cmap sweep the COLORING instead of a number — the same figure read another way, or in another palette, in every cell — which is the case a grid is most worth having for.
csrc offers only the sources that color this model: the axes it spreads along, the trail where it is drawn in time, and the sound; an embedding of sound has the sources that follow the sound along it first. A model with colors of its own, as the spectrogram has, has none, and csrc changes nothing there.
cmap goes through the maps in MAP's order, kind by kind. Both show one entry a cell in reading order, none twice. With more entries than cells a next button stands at the bottom right (Page); with fewer, a sweep on its own leaves the cells left over out of the grid; beside a second sweep, and on the last of several pages, they stay empty.
Last come the color settings that are numbers: period and shift, as on the Palette knobs, and hue st, hue mid and hue end, the hues of the START, MID and END swatches at the levels they are set to. Period needs MAP on the hue sweep or a colormap, shift a colormap, and the hues 2-color or 3-color (MID only 3-color); elsewhere those cells are alike.

- <!-- key: sweep-p=0 --> none — every cell the same

<!-- key: rst-sweep-p -->
Reset sweep (none)

### Page

<!-- key: grid-pager -->
Next page — the next cells' worth of the sources or maps being swept, and from the last page the first again. It shows only while there are more of them than cells.

<!-- key: grid-page -->
Page — which page of a csrc or cmap sweep the grid shows, 0 the first. It needs a sweep of more sources or maps than there are cells, and goes back to the first when the sweep, from, to or the grid's size changes. With both swept the pages turn across first, then down. Set by the next button on the scene, or by ctl, a link or MCP.

### Sweep buttons

The same three on Sweep down.

- <!-- key: trio.sweep-p=0 --> the next parameter in the list
- <!-- key: trio.sweep-p=1 --> none — stop sweeping in this direction
- <!-- key: trio.sweep-p=2 --> the parameter before it in the list

### Sweep down

<!-- key: sweep2-p-stack-cell -->
Sweep down — a SECOND parameter, varying down the grid while the first varies across it.
This is what the second direction of a grid is for: with one sweep a three by three of nine delays wasted its rows, and asking for nine palettes meant giving up the nine delays.
Set both and each column is one value of across, each row one value of down, and the cell where they meet is the pair — nine delays read in three palettes, say.
Set only this one and it behaves exactly like the sweep beside it.
The two cannot name the same parameter: rows and columns varying the same thing is not a comparison.

- <!-- key: sweep2-p=0 --> none — the grid varies in one direction only

<!-- key: rst-sweep2-p -->
Reset sweep down (none)

### Sweep from

<!-- key: sweep-lo-cell -->
Sweep from — where in the swept parameter's own range the first cell sits. Its readout shows the parameter's value there, and a value typed into it is taken in those units; with nothing swept, or csrc or cmap, it reads as a fraction, 0 the minimum or the first of the list. A link keeps the fraction.
It needs a grid of more than one cell and something chosen on a Sweep dial.
Turn both this and to inward and the contact sheet covers a slice of the range in detail rather than all of it coarsely, which is how a sweep is used once you know roughly where the interesting part is.
For a start sweep the fraction sets ε: 0 is ε = 0, the model's own trajectory, and above 0 the scale is logarithmic, 10⁻⁹ to 10⁻¹.

### Sweep from buttons

- <!-- key: trio.sweep-lo=0 --> B: back — put back what the last click on a cell changed: a shift click's from and to, or a double click's knobs and grid
- <!-- key: trio.sweep-lo=1 --> G: geometric — space a parameter's values in equal ratios rather than equal steps, where its range lies above zero (a delay, a gain, a window); lit while on
- <!-- key: trio.sweep-lo=2 --> R: record labels — the cells' labels in the native rack's takes and in chaosrack render too (lit while on)

### Back

<!-- key: grid-back -->
Back — puts back what the last click on a cell changed, or what Focus's C cleared. A press, not a state: it springs back. The B button on from.

### Geometric sweep

<!-- key: grid-log -->
Geometric sweep — spaces the Grid's settings by doubling rather than by adding, so the small values get as much room as the large ones.
A parameter's values go in equal ratios rather than equal steps, so a delay from 1 to 512 spends as many cells below 20 as above it. Only where the range lies above zero; elsewhere the steps stay even. The G button on from.

### Sweep start value

<!-- key: slider-value-swlo -->
Sweep start value — type or scroll

<!-- key: sweep-lo -->
Sweep start — the setting the first picture of the Grid has, from the bottom of the knob's range at 0 to its top at 1.
It is a fraction of the parameter's range.

<!-- key: rst-swlo -->
Reset sweep start

### Sweep to

<!-- key: sweep-hi-cell -->
Sweep to — where in the swept parameter's own range the last cell sits, read and typed in the parameter's units as from is; 1 is the maximum as a fraction.
It needs a grid of more than one cell and something chosen on a Sweep dial.
Below the from knob and the sweep runs backwards, which is worth having when the interesting end should be read first.

### Sweep to buttons

- <!-- key: trio.sweep-hi=0 --> +: drift — carry the sheet on through its span, a twentieth of it a second, to the end and back (lit while drifting this way)
- <!-- key: trio.sweep-hi=1 --> 0: still — stop the drift and put the sheet back where from and to put it (lit while still)
- <!-- key: trio.sweep-hi=2 --> −: drift back — the drift the other way (lit while drifting this way)

### Drift

<!-- key: sweep-drift -->
Drift — keeps every picture of the Grid slowly changing, there and back. 0 holds them still.
How fast the sheet moves through its span, in spans a second, −0.5 to 0.5: every cell's place along the sweep is carried on by it and folded back at each end, so the sheet runs to the end of from and to and back with no jump in any cell. The labels follow. A csrc or cmap sweep drifts one entry at a time, round its list.
A start sweep does not drift. Set by to's buttons, or to any rate by ctl, a link or MCP.

### Sweep end value

<!-- key: slider-value-swhi -->
Sweep end value — type or scroll

<!-- key: sweep-hi -->
Sweep end — the setting the last picture of the Grid has, from the bottom of the knob's range at 0 to its top at 1.
It is a fraction of the parameter's range.

<!-- key: rst-swhi -->
Reset sweep end

### Focus

<!-- key: grid-focus-cell -->
Focus — whose settings the knobs turn: all, for every cell of the grid, or one cell, from A at the top left.
With a cell chosen it has an outline, and MODEL, the model's knobs and the Colors module's SRC, MAP, PERIOD, SHIFT and START, MID and END colors show that cell's settings and change that cell only.
A click on a cell chooses it, and a click on the one chosen goes back to all. A drag still turns the figures.
MODEL turned with a cell chosen gives that cell a model of its own, with all of its knobs, and Focus stays there. With all, MODEL is the model of every cell without one of its own. MODEL's reset, ↺, gives the cell the shared one again.
Each model is framed for its cell and holds. They all turn together, but for the flat ones, as the maps and the scopes: those are seen face-on, or they would turn into a line.
Every cell hears the same sound at the same moment, and the Keys light in each that shows notes. Model Out plays the chosen cell's model at its settings. With all, it plays the shared model.
Some models stand only once, and are shown with Focus on all. A cell that asks for one stays empty and says so. They are the games, the terminals and the Desk, the Lattice, the Shader, Custom and STL File,
and Bifurcation, Poincaré Section, Spectrogram, Recurrence Plot, Video, Slow-scan TV, Oscilloscope, Rutt-Etra, RTA and Transfer Function.
Two or four models run nearly as smoothly as one flow. With nine or more, and with sound, the picture may run at half its rate.
What is set for a cell by hand beats the sweep there. So a dial can be at positions far apart: Number Tree's LEVEL at 1 in A, 4 in B and 8 in C. Its reset, ↺, gives that one knob back to the sweep, or to what every cell has.
The blue marks say whose a knob is. With a cell chosen, a dashed rim is a knob the cell can have for itself, and a whole rim with the cell's letter one it has. With all, the letters are of the cells that have their own, and B-P stands for all from B to P.
A knob without a blue mark is every cell's, and stays so whatever Focus is on: the view and its turning, zoom, the sound and its modules, the Mixer, the Modulation routes, Model Out, TRAIL, SPEED and INTG.
Of the shared model, so are knobs that go on from the frame before, as Sound Tube's do, and those of a model that stands only once. A cell with a model of its own has all of that one's knobs.
A flow or a map with a constant of its own in a cell runs a path of its own there. It is fitted to its cell when the cell gets it, and then holds, so that a knob shows how much larger it makes the figure. A flow that settles on a point shows the way it came there. With many cells the trails run on more slowly, so that the picture stays smooth.
A route moves a knob in every cell, each about its own setting.
The knobs set for a cell are kept with their model, and are there again when it is chosen again. With fewer cells the settings of those left out are kept for when they return.
Links, presets and scenes keep the settings of the cells shown.
It needs a grid of more than one cell.

- <!-- key: grid-focus=0 --> all — the knobs are every cell's

<!-- key: rst-grid-focus -->
Reset focus (all)

### Focus buttons

- <!-- key: trio.grid-focus=0 --> the next cell
- <!-- key: trio.grid-focus=1 --> C: clear — take away what was set by hand in the chosen cell, its own model too, or in every cell with Focus on all (lit while there is something to clear). B on from puts it back
- <!-- key: trio.grid-focus=2 --> the cell before, and before the first all of them

### Clear a cell

<!-- key: cell-clear -->
Clear — gives the chosen cell of the grid back to the sweep, or every cell with Focus on all. A press, not a state: it springs back. The C button on focus.

## Display

<!-- key: display -->
Display — trace rendering: line width, point decimation, trail length and mode, and the overlays drawn on the trace (Poincaré section, graticule).
Three P-units; the switches are on their buttons.

### LINE

<!-- key: line-cell -->
LINE — trace line width, 1 to 10 pixels. Buttons: S Poincaré section, G graticule; each is an independent switch.

<!-- key: slider-value-line -->
Line width value — type or scroll

<!-- key: line-width -->
Line width — how thick the line is drawn, in pixels

<!-- key: rst-line -->
Reset line width

### LINE buttons

- <!-- key: trio.line-width=0 --> S: Poincaré section overlay
- <!-- key: trio.line-width=1 --> G: graticule behind a scope trace
- <!-- key: trio.line-width=2 --> Z: the beam at rest — a spot while there is no signal, as a scope shows with its Z axis not blanked

### POINTS

<!-- key: points-cell -->
POINTS — point decimation.
At 0 the trace is a solid line.
Any other setting draws the trace as that many points, evenly spaced along it;
a setting at or above the trail's vertex count is equivalent to a solid line.
Useful where the figure folds over itself and a solid line obscures its structure.

<!-- key: slider-value-dash -->
Point count — type or scroll; 0 is the solid line

<!-- key: dash-duty -->
Point count — draws the figure as this many separate dots; 0 draws its line solid

<!-- key: rst-dash -->
Reset point count (0, solid line)

### POINTS buttons

- <!-- key: trio.dash-duty=0 --> dots: draw every vertex as a point
- <!-- key: trio.dash-duty=1 --> line: solid line (dots off, point count 0)
- <!-- key: trio.dash-duty=2 --> swarm: carry TRAIL's count of particles through the flow at once (3-D flows)
- <!-- key: trio.dash-duty=density --> density: show how often the map's orbit lands where, instead of a frame's points (maps)

### Dots

<!-- key: use-points -->
Dots — draws the figure as dots instead of joining them up.
A point is drawn at every vertex of the trace.

### Swarm

<!-- key: swarm-sw -->
Swarm — instead of one line, a cloud of dots all carried along by the figure at once.
It carries TRAIL's count of particles through the flow, the way spectrometry.mp4's attractor engine draws.
Each switch-on starts them as a tight ball on the attractor, so you first see the ball smear out along the flow, then the attractor as the place they crowd.
Nearer particles are drawn larger and brighter, which separates the front of the figure from the back. SPEED sets how far they move each frame.
Works on the 3-D flows, and how many particles is TRAIL. On a map the same button is D, the density view; on any other model it does nothing.

### Density

<!-- key: density-sw -->
Density — shows where the dots land most often, brighter the more often they have. It works on the maps.
Instead of a frame's points, how often the orbit has landed in each part of the plane since the view was switched on, on a log scale and in the trace's colors, the way ratwolfzero/hopalong_python draws.
It fills in over a few seconds, ten iterates for every TRAIL point each frame, and brings out the folds a point plot shows only as a flat cloud.
A parameter change, or switching it on again, starts the count over.

### TRAIL

<!-- key: trail-controls -->
TRAIL — trail length, in vertices, and trail mode. The buttons select the mode: persist, scan or ring.

<!-- key: slider-value-trail -->
Trail length value (vertices) — type or scroll

<!-- key: trail-slider -->
Trail length — how many points are drawn. A chaotic flow is a short comet with few and shows its whole figure with many; a cloud of dots grows denser.
On a line that is still being drawn, they are the most recent ones.

<!-- key: rst-trail -->
Reset trail length

### TRAIL buttons

- <!-- key: trio.trail-slider=0 --> persist: the frame is not cleared; the trace accumulates until the mode is changed
- <!-- key: trio.trail-slider=1 --> scan: the whole trail is recomputed and redrawn each frame (default)
- <!-- key: trio.trail-slider=2 --> ring: only the trail head is integrated each frame and the trail is its history, so parameter changes take effect from the head onward

### Persist

<!-- key: persist-trail-cell -->
Persist — the frame is not cleared; the trace accumulates. TRAIL's + button.

### Ring

<!-- key: ring-sw-cell -->
Ring — the trail is what the moving head left behind: turning a knob bends the line from the head on and leaves the rest as it was. Off, the whole line changes at once.
Beam mode: only the advancing head is integrated each frame and the trail is its history, so long trails cost little.
TRAIL's − button.

### Poincaré section

<!-- key: sect-sw-cell -->
Poincaré section — samples the trajectory where it crosses a plane in one direction and draws the accumulated intersections in gold.
Each crossing is interpolated between the two samples that straddle the plane.
The section's positions in the model bank (AXIS, POS, DIR, after a flow's constants) set the plane and direction, and the ON on AXIS is this switch too, as is the S button on LINE.
The Poincaré Section model (Maps) shows the same section as a separate display, with the first-return map.

### Graticule

<!-- key: scope-grat-cell -->
Graticule — the scale behind a scope trace: 8 × 10 divisions, heavier center axes, minor ticks at fifths of a division, and the 0/10/90/100 % rise-time markers.
On by default.
Drawn only on Lissajous and Graphic Artist, and on any other model while a phosphor is chosen on Style.

### Beam at rest

<!-- key: beam-rest-cell -->
Beam at rest — with no signal the beam of XY, Takens, Stereo and Polar stands still in the middle of the screen.
Off, it is blanked, as a scope's Z axis blanks it: nothing is drawn, in lines or in points. On, it is a spot.
It is the Z button on LINE, and off by default.

### Grid SWEEP positions

- <!-- key: grid-sweep=none --> none — every cell the same
- <!-- key: grid-sweep=src --> color source — a different reading of the same figure per cell
- <!-- key: grid-sweep=map --> color map — the same reading in a different palette per cell
- <!-- key: grid-sweep=start --> start — each cell a trajectory of its own, started ε from the model's (from and to set ε); flows only
- <!-- key: grid-sweep=loop --> loops — each cell draws one layer of the Looper, in that layer's color; only the models drawn from a stretch of sound (Takens, Stereo, Polar, Quad, the Sound Tube and the like). Set GRID to 4 for all four: the layers that hold something share the picture, so one alone fills it, and the layer you are playing draws the Keys as you play them

### Cell mark

<!-- key: grid-cellset -->
Set for {cell} — this setting is that cell's own, whatever the sweep or the other cells have. Focus chooses a cell; this knob's reset gives it back.

### Swept mark

<!-- key: grid-swept -->
Swept {dir} — this parameter's value comes from where each cell sits in the grid, not from this knob.
The from and to knobs beside the Sweep dials say which part of its range the cells cover.

### Hue

<!-- key: hue-knob -->
Hue — turn all the way around the spectrum

### Color knobs

Every color on the panel is set by a stacked pair: Hue round the outside,
Level inside it. `{name}` is the color the knob sets.

<!-- key: color-knob -->
{name} knob — outer ring = Hue (rainbow scale), inner ring = Level (black → color → white)

<!-- key: color-knob.hue -->
{name} — Hue: turn all the way around the spectrum

<!-- key: color-knob.level -->
{name} — Level (black → color → white)

### Every knob's printed scale

<!-- key: knob-quarter -->
{deg}° — a quarter-turn mark on the angle scale

<!-- key: knob-min -->
{v} — the lowest this knob goes; turned fully counter-clockwise

<!-- key: knob-max -->
{v} — the highest this knob goes; turned fully clockwise

### Fine trim

<!-- key: knob-fine -->
Fine trim — {control}

<!-- key: knob-fine.plain -->
fine trim

### Endless knobs

<!-- key: knob-endless -->
An endless knob: {what}. Each turn lights the ring in the next LED color, sweeping over the last.

## Lattice

<!-- key: lattice -->
Lattice — any model drawn in depth by terminals, at the Lattice position of the MODEL knob.
Each sheet of the stack is a real terminal running [lattice](https://github.com/0magnet/lattice), and each draws its own slice of the volume: one of its own solids, or the model SRC chooses, whatever it is.
The model's trail, mesh or dots are the figure every program is handed, and a voxel is lit where the figure passes through it, written as the way the figure runs across the sheet.
The model in it is still the model running, with its own knobs where they always are in bay 1;
the lattice's seven stand after them: SRC, and six for how the lattice draws.
Pictures and terminals, which are flat already, are not drawn in it.

### SRC

<!-- key: lattice-src-cell -->
SRC — what is in the lattice: one of its own solids (cube, gyroid, octahedron, sphere, torus), or any model the rack draws in three dimensions, which then runs as itself with its constants in the bank.
Turning the MODEL knob away from the Lattice takes the model out of it; turning it back returns to what SRC was on.

<!-- key: lattice-src -->
SRC — the lattice's own solid, or the model it draws

<!-- key: rst-lattice-src -->
Reset src (sphere)

### ROWS

<!-- key: lattice-n-cell -->
ROWS — each terminal's height in rows, which is its resolution: the programs read their terminal's size, as programs do, and draw that many voxels across.
A family has as many sheets as a terminal has rows, so this is the volume's resolution in all three dimensions: more rows is a terminal zoomed out to smaller characters, and a finer volume.
3 × rows terminals of 2 × rows columns;
finer costs more.

<!-- key: slider-value-latrows -->
Rows — type or scroll

<!-- key: lattice-n -->
Rows — each terminal's height, and the volume's resolution

<!-- key: rst-lattice-n -->
Reset rows (12)

<!-- key: lat-on -->
The running model, drawn by the lattice: set by SRC and the MODEL knob, and by la=1 in a link

### STYLE

<!-- key: lattice-style-cell -->
STYLE — how each terminal writes what crosses its sheet.

<!-- key: lattice-style -->
Style — how each terminal writes what crosses its sheet

- <!-- key: lattice-style=0 --> lines — the line a surface makes across the sheet, or the way a figure runs across it, ─ │ ╱ ╲, and · where it lies along the sheet or runs through it
- <!-- key: lattice-style=1 --> ascii — the same in - | / \ and .
- <!-- key: lattice-style=2 --> shade — how squarely it crosses the sheet, .:-=+*# from lying in it to standing across it
- <!-- key: lattice-style=3 --> solid — every voxel it passes through, filled

<!-- key: rst-lattice-style -->
Reset style (lines)

### LOOK

<!-- key: lattice-look-cell -->
LOOK — how the sheets are put together on screen.

<!-- key: lattice-look -->
Look — how the sheets are put together on screen

- <!-- key: lattice-look=0 --> glass — as a desktop composites translucent terminal windows: each sheet's default background at OPAC, its text and any background color a program sets opaque, every piece laid over what is behind it, back to front
- <!-- key: lattice-look=1 --> light — a volumetric display rather than terminals: no backgrounds, each character added to what is behind it as light, and each family of sheets faded as it turns edge on

<!-- key: rst-lattice-look -->
Reset look (glass)

### OPAC

<!-- key: lattice-opac-cell -->
OPAC — every terminal's background opacity, in percent: the setting a translucent terminal emulator has (kitty's background_opacity, alacritty's window.opacity), never something a program asks for.
It applies to the default background, which is black;
text stays opaque.
At 0 only the text is there;
higher, each sheet darkens what is behind it, so the far side is dimmer than the near.

<!-- key: slider-value-latopac -->
Opacity — type or scroll, in percent

<!-- key: lattice-opac -->
Opacity — every terminal's background, in percent

<!-- key: rst-lattice-opac -->
Reset opacity (10%)

### STACKS

<!-- key: lattice-stacks-cell -->
STACKS — which families of sheets there are.
Fewer families are fewer terminals and less to draw: a family that is not shown does not run its programs either.

<!-- key: lattice-stacks -->
Stacks — which families of sheets there are

- <!-- key: lattice-stacks=0 --> xyz — all three, so the volume has depth from every side
- <!-- key: lattice-stacks=1 --> auto — all three while they face you, a family dropped as it turns within about 12° of edge on, where it shows next to nothing;
  the family facing you most is always kept
- <!-- key: lattice-stacks=2 --> xz — the two upright families: seen from above or below, you look along their edges
- <!-- key: lattice-stacks=3 --> z — the front sheets alone: a stack of terminals, seen best from the front or behind

<!-- key: rst-lattice-stacks -->
Reset stacks (xyz)

### TURN

<!-- key: lattice-turn-cell -->
TURN — what turning the view turns.
The programs are told the way any program is told anything, on their input: each is sent a pose, the view's turn or its inverse, which lattice applies to what it draws.

<!-- key: lattice-turn -->
Turn — what turning the view turns

- <!-- key: lattice-turn=0 --> both — the stack and what is in it turn together
- <!-- key: lattice-turn=1 --> lattice — the stack turns and what is in it holds still: it moves through the grid as the grid turns round it, every terminal redrawing as it goes
- <!-- key: lattice-turn=2 --> solid — the stack stays square to the screen and what is in it turns inside

<!-- key: rst-lattice-turn -->
Reset turn (both)
