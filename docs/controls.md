# Which control does what, on which model

[← README](../README.md)

Every knob on the rack is always there, because the rack is a fixed panel and a
control that comes and goes is a control nobody learns. The cost is that some of
them do nothing on some models and the panel does not say so. This is the map.

## Turning a knob

The same on the page, on the canvas-only page and in the native window:

| What the hand does | What the knob does |
|---|---|
| Drag round it, with the left button or a finger | turns. No other button turns a knob |
| Drag with **Shift** held | turns a tenth as far. A knob of whole steps goes a step every ten detents |
| Drag its fine cap | the same, a tenth of a step at a time |
| Turn the wheel over it | a step a notch, up for up, with Shift held too |
| Slide two fingers on a touchpad over it | a step for every 100 pixels |
| Press an arrow key over it | a step |
| Click it with **Ctrl** held | puts its default back. On a step knob, the step it came with |

Under X11 the native window gets a touchpad as notches of a wheel, already
counted by the X server, so a slide there may go further than on the page.

## Finding a control

The magnifying glass left of DOCK, in the bar over the panel, opens a text
field. Type any of these, and the best matches are listed by the field:

| What you type | What it finds |
|---|---|
| an address, `9.4.3` or the start of one | the controls at that place |
| part of a label, a module or an id, `cutoff`, `echo time` | controls, in any case. Every word has to match |
| words the manual uses, `fifth` | the controls whose entry has them, after the ones named so |
| a model or a category, `lorenz`, `maps` | the model, marked MODEL, after the controls that match as well |

Up and Down choose, Enter or a press goes there. The panel scrolls to the
control, comes back first if it was hidden, and frames the control for two
seconds. A knob of a model that is not on the panel says which model has it,
and Enter then puts that model on. Escape or a second press of the glass closes
the field, and the keys go back to where they were.

The Info window and the manual page (`?manual`) have the same field over the
whole manual. An Info window that lies over the control it went to, as on a
phone, closes. `chaosrack manual --search "echo time"` lists the same matches in
a terminal. The native window has the glass too. The X11 window and the
canvas-only page have no bar of their own, and so no glass.

A click or a tap on a selector's display opens the list of its positions, in the
characters of the display. So do Enter, the space bar, F4 and Alt with an arrow key while
it has the focus. In the list the arrow keys, Page Up, Page Down, Home and End move,
letters go to the next name that starts with them, Enter chooses and Escape leaves it as
it was. The list of the display below the MODEL knob has every model of every category,
under the names of the categories.

A model with more knobs than its bank has positions has them on pages. The display beside
the MODEL knob says which is up, as `pg 1/2`, and the 0 button of that cell turns to the
next. Knobs keep their values on a page that is not up, and links, Reset All and routes
reach them there.

## The global controls

| Control | What it sets | Where it does nothing |
|---|---|---|
| **Speed** (View) | The integration rate: sub-steps per frame at ×1 and above, a dt multiplier below it | Everything that is not integrated — the maps, all four audio-driven models (XY Scope, Takens, Stereo, Polar), Spectrogram, Recurrence, Bifurcation, Scope Clock, the polyhedra and the solids |
| **Trail** (Colors) | The **vertex budget**: how many points a model may draw into. On an integrated model that is also a length; on an audio embedding it is a resolution (below) | Hidden on the modes that are a texture rather than a trail — Spectrogram, XY Scope, Recurrence |
| **Persist** (TRAIL's +, and PERSIST's M in Layers · Colors) | TRAIL's + stops the color buffer being cleared, so successive frames pile up; PERSIST's M keeps the traced lines themselves instead (below). One or the other | Forced off while a backdrop visualizer is painting, and while the Fore knob is splitting the draw across two canvases |
| **Points** (Trace) | Draws the trail as separated points rather than a joined line | The texture-plane modes |
| **Line** (Display) | `gl.lineWidth`, which most browsers and drivers cap at 1 — so usually nothing, anywhere | — |
| **Phosphor** (Style) | Trace color plus per-channel afterglow; on an integrated model, also a short advancing beam instead of the whole curve | The afterglow needs a frame that is not cleared, so the audio modes (Spectrogram, Recurrence) take the color and not the glow — the XY Scope has its own **glow** knob instead. The beam is skipped on the three audio embeddings, where the budget is a resolution and shortening it would decimate the window rather than the figure |
| **src** (Colors) | Which quantity the gradient follows: an axis, trail age, or the sound | `aud` needs an audio source. Where the trail is a time axis it paints the spectrum ALONG the figure; everywhere else it tints the whole figure with one feature |
| **Zoom / X / Y** (Position) | The camera | Fixed face-on on the texture-plane modes |

### The view on flat models

A flat model is a plane figure: the maps (Hénon, Tinkerbell and the rest),
Bifurcation, the Scope Clock, Pong, Bouncing Ball and Fourier Text, and the
Poincaré section in its **flat** and **map** views, and the Coupled Pair in its
**x1 x2** view. Edge-on a plane is a
line, and turned past edge-on it is read from behind, so a clock runs
backwards. Each one comes up face-on and still when it is chosen, when the
page opens on it, and when the section's view knob turns to flat or map:
the angles go to 0, the rate knobs to 0 and auto-rotate off. The pose and
spin another model left are not carried over. Only the choosing does this,
so a drag, the rotation knobs or the rate knobs still turn the figure on
purpose afterwards, and a permalink with `rot=` keeps the pose it saved
and holds it still, unless the link also has `ar=1`. The
texture-plane models (Spectrogram, Recurrence) have their own fixed
face-on camera.

The pose is also a set of controls for agents and scenes, though not on the
panel: `view-angle-x`, `view-angle-y` and `view-angle-z` read and set the
X, Y and Z angles in degrees (0 to 360, wrapping), and `view-face-on` set to
1 puts the model face-on and still. `chaosrack ctl`, the MCP tools and the
native rack all take them.

### The opening view

A model that is simply chosen, with the MODEL knob or by a link that names it
and nothing else, comes up turned to a good side, in colors that suit it, and
fitted to the stage around its own middle (`Opens` in its descriptor,
pkg/attractor/opening.go). Its parameters are the same as ever. The Colors
knobs and the rotation knobs, once turned, are kept over it.

A link with settings opens as it did before there was an opening view: in the
rack's own colors and at the older framing. A link made from an opening view says
so with `op=1`. Scenes and `chaosrack render` show models without it.

A model drawn from sound writes a line low on the stage when it has heard
nothing for a second and a half, saying what it needs. The line is not in
recordings.

### The view holds still

No view zooms by itself. A model is framed once: when it is chosen, when a link
or a patch is opened, and when Reset All or Zoom's own reset, ↺, is pressed. After
that a knob, a route, a scene or a sound may make the figure larger or smaller,
and the camera stays where it is. A flow is framed to its whole run and a figure
to its size, as their knobs stood then. A grid is framed again when what its
cells differ by changes, and not when from, to or a cell's knob is turned. A new
STL file, a new equation in Custom, a new text in Fourier Text and Rutt-Etra's
source are other figures, and are framed. So are another table of the Billiard,
another prime of the Number Tree, another pattern of the Unit Distances, and
those that have it in 2-D or 3-D. Two things are always as wide as the picture,
whatever is turned: the Hilbert Curve's line, which BEND would otherwise make
thirty times as long, and the walk of a turtle whose camera is set to fit.

XY, Takens, Stereo and Polar are framed for the stroke of a key on the Keys, or
for the first sound if that is louder, and hold there: a louder sound is drawn
larger. GAIN sizes the figure and Zoom frames it by hand. The Spectrogram, in its
opening view, draws a column a pixel, as audioprism does: the last half minute
of a wide window. It is taken at 24000 samples a second whatever rate the sound
comes at, unless a server or `?wsrate=` says another.
The Recurrence Plot alone follows the level, in its threshold, which
is a share of the sound's own swing, unless a link or a scene says a zoom or the
threshold (pkg/attractor/soundfit.go).

### Model persistence

**PERSIST** (Layers · Colors) keeps the lines the model traced rather than the
pixels it left. With its **M** button on, each frame's newest lines go into a
ring on the GPU, in the model's own coordinates and stamped with the time they
were traced, and the whole ring is drawn every frame through the view as it is
now. Turning the view turns the kept lines with it, so nothing smears. Each line
fades out over the knob's seconds (1 to 60, default 10) and is added to what is
under it. M and TRAIL's + (the screen kept) are one or the other.

PERSIST's **S** button is the **sweep**, and turns M on. With it on, the rotation knobs and
auto-rotate turn the model inside the kept frame, so what is kept is everything
the model swept through, and a drag turns the view of all of it. With it off,
rotation turns the view as it always has.

- [Torus swept into a solid](https://chaosrack.magnetosphere.net/#torus&pm=1&pw=1&pd=30&ar=1)
- [Chestahedron swept into a solid](https://chaosrack.magnetosphere.net/#chestahedron&pm=1&pw=1&pd=30&ar=1)
- [Lorenz filling in](https://chaosrack.magnetosphere.net/#lorenz&pm=1&pd=30&ar=1)

The ring holds 524288 vertices (12 MB). Each frame pushes at most enough lines
for the ring to cover the knob's seconds at 60 frames a second, and a still
model under a still sweep pushes nothing, so the cost is one draw of the ring a
frame. The page and the native rack (`chaosrack gio`) keep the same lines with
the same shaders. The terminal, X11 and render front ends draw on the CPU and
show the live trace only. With the Grid showing more than one cell, model
persistence is off.

**Trail is not a duration on the audio embeddings.** On an integrated model it is
both — more points is more trajectory. On Takens, Stereo and Polar the span comes
from **WIN**, and Trail only decides how finely that span is sampled. A long WIN
against a small Trail decimates, and the trace is then spline-smoothed through
samples further apart than the signal's own detail.

## The audio-driven models

**XY Scope**, **Takens Embedding**, **Stereo Embedding** and **Polar Embedding**
all read the live audio source, and none of them integrate anything — so **Speed
is inert on all four**.

The XY Scope's deflection is squared against the shorter side of the canvas, so
a correlated pair reads at 45° and a quarter-cycle phase difference draws a
circle whatever shape the window is. Its own grid:

| | |
|---|---|
| **axes** | L/R, or mid/side — the 45° rotation broadcast goniometers ship in, where width is an extent along one axis rather than the eccentricity of a tilted ellipse |
| **gain** | deflection |
| **win** | time base, ms — short for the instantaneous phase relationship, long for the width of a whole mix |
| **glow** | afterglow. At zero the frame is cleared as it always was; above it the trace decays instead, which is the control a hardware vectorscope is actually used through |
| **lag** | how far a mono source is delayed against itself, ms |
| **smth** | Catmull-Rom steps per sample — how hard the beam is slew-limited |
| **corr** | correlation meter, −1…+1, measured on L against R whatever **axes** is set to |

The other three share a grid:

| | Takens | Stereo | Polar |
|---|---|---|---|
| **src** | which signal of the live pair is embedded: mix, left, right, mid or **side** — what the channels do *not* share, which on a real mix is the room rather than the instruments | — | the same |
| **τ** | delay, in samples at a 48 kHz reference (so: a duration) | the same, on the two delay positions only | the same |
| **win** | span of the figure, ms | span, ms (capped at 250 — the snapshot cannot outrun the source's ring) | span, ms |
| **gain** | world units per full-scale sample | the same | the sphere's radius |
| **axes** | — | which signal each of x, y, z carries | — |
| **algn** | — | inter-channel delay, ±2 ms. Dial an offset out until the figure collapses onto the diagonal and it reads how far apart the channels were | — |
| **wide** | — | side against mid, applied to the drawing rather than the audio — what widening would do, and what would collapse in mono | — |
| **map / drv** | — | — | the radius curve and how hard the length is driven into it. **dB** is a decibel radius: full scale at the surface, **drv** the window in decades below it |
| **meas / corr** | measures τ and the FNN dimension — once by itself, then on the button | correlation meter, −1…+1, read on the source as it is whatever **algn** and **wide** are doing | — |

**τ is counted in samples at a fixed 48 kHz reference**, so one knob position is
one *duration*: the same delay whether the sound is arriving from a 48 kHz
microphone or a 24 kHz server feed. Read as raw samples — which is what it was —
the same setting was twice the delay on the feed that it was on the microphone,
and a permalink meant different things on two machines with nothing saying so.
The default of 72 is 1.5 ms, and the MEAS readout gives the current setting in
milliseconds.

The Takens mode **measures τ by itself, once**, as soon as it has enough audio —
and again if the source is swapped, because τ is a property of what is playing.
Once is the whole of it: nothing re-tunes per frame, because a knob that moves
with the music makes the figure move with it. Press **MEAS** to measure again,
or turn the knob and it stays where you put it. It is worth pressing after a
change of material: the estimator asked for 1.52 ms on a three-tone signal and
the difference between that and a τ that is too short is the difference between
an open reconstruction and a streak along the diagonal.



## Controls that pull in the same direction

Several pairs change the same thing on screen by different means, which is worth
knowing before reaching for the second one.

- **GAIN and Zoom** both make the figure bigger. GAIN scales the model against
  the fixed bound the camera is framed to; Zoom moves the camera, and changes how
  much of the frame you are looking at. Reach for Zoom unless it is the headroom
  you want to change.
- **WIN and Trail** both change how much is on screen: WIN adds signal, Trail
  adds resolution. A dense tangle wants less WIN; a coarse, angular figure wants
  more Trail.
- **WIN and Persist** both make the picture denser. WIN draws one longer window;
  Persist superimposes many different ones. A drifting figure fills in under
  Persist and merely blurs under WIN.
- **τ and AXES** (Stereo) both change the figure's shape, but τ is inert on the
  two `time` positions — there is no delay coordinate there to delay.
- **DRV and GAIN** (Polar) both change how large a loud passage draws. DRV moves
  where the radius curve saturates; GAIN sets the size of the sphere it
  saturates against. DRV does nothing on the `unit` map, where the length has
  already been thrown away.

