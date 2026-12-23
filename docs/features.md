# Features in detail

[← README](../README.md)

What the rack can do, how it does it, and where the methods come from.

## In short

- **Models.** Flows (Lorenz, Rössler, Chua, forced Duffing, Sprott A–S, 4-D hyper-Rössler, …),
  maps (Hénon, Ikeda, Clifford, de Jong, Gumowski–Mira, Tinkerbell, Hopalong, Chirikov),
  parametric figures, an integer-sequence turtle with rigid-body physics,
  geometry and STL solids, terminals and a desktop drawn into the scene, delay
  embeddings of live audio, audio analyzers, and a ripple tank.
- **A rack control surface.** Programmable encoder banks, selector knobs with
  LED rings, seven-segment and dot-matrix displays, a pin-matrix Mixer and Mod
  matrix, four oscilloscopes and four signal generators.
- **Audio in and out.** Microphone, built-in generators (0.1 Hz – 28 kHz), or
  this machine's audio streamed by the server (`--audio`). Any parameter can be
  driven by the signal; Model Out plays the model's own equations.
- **Measurement.** Largest Lyapunov exponent, bifurcation, recurrence; THD+N,
  RTA, transfer function, LUFS, wow & flutter, waterfall.
- **Custom systems** typed as derivatives or maps; permalinks and presets;
  WebM/GIF recording.

## One by one

- **Flows** are integrated in the page every frame; every built-in flow's
  defaults are tested in CI for a positive largest Lyapunov exponent under the
  app's own integrator.
- **Maps** have no dt and are drawn as points. Hénon's determinant (−b) and
  Chirikov's (1) are asserted in tests. The standard map is drawn as an
  ensemble of orbits; its invariant curves break up as K passes 0.9716.
- **Custom equations**: type `dx/dt`, `dy/dt`, `dz/dt` (optional 4th
  dimension); every named parameter gets a knob. **iterate** reads the same
  expressions as a map.
- **Turtle Path** walks an integer sequence mod *m* (period: the Pisano
  period) in 2-D or 3-D, classifies the result (closed, drifting, helical), and
  can be given mass and dropped into a box. Built on
  [0magnet/pisano](https://github.com/0magnet/pisano).
- **Analysis**: largest Lyapunov exponent of whatever is on screen, per unit
  time for flows and per iterate for maps; a bifurcation explorer; a
  recurrence plot.
- **Delay embeddings** of live audio: Takens (τ measured by average mutual
  information, dimension by false nearest neighbors, up to five delays),
  stereo and polar. Play the Keys into them and each chord draws its own
  figure: [Takens](models/embeddings.md#takens-embedding), [stereo](models/embeddings.md#stereo-embedding),
  [polar](models/embeddings.md#polar-embedding).
- **Trails**: scan (the whole curve re-integrated each frame) or Ring (only
  the head advances); **Persist** accumulates frames; **Points** breaks the
  line into N points.
- **Color**: the gradient follows x, y, z, trail position or the audio
  spectrum, through the two-color, three-color, hue or six colormaps shared
  with the spectrogram (heat, blue, gray, turbo, viridis, magma). CRT phosphor
  presets with afterglow.
- **Water**: BEHIND on water looks at the scene through a tray of water,
  with the model's waterline making waves where Fore puts the surface. Each
  wave travels at water's own speed for its length (capillary–gravity
  dispersion), stepped exactly wave by wave through an FFT, after
  Tessendorf's [iWave](https://jtessen.people.clemson.edu/reports/papers_files/Interactive_Water_Surfaces.pdf)
  and [eWave](https://jtessen.people.clemson.edu/reports/papers_files/ewavealgorithm.pdf);
  see also Jeschke and Wojtan's
  [dispersive shallow-water waves](https://research.nvidia.com/labs/prl/shallow-water-simulation)
  and [water surface wavelets](https://pub.ista.ac.at/group_wojtan/projects/2018_Jeschke_WaterSurfaceWavelets/WaterSurfaceWavelets.pdf).
  So a splash spreads into the train of rings measured for
  [drops on water](https://resolve.cambridge.org/core/journals/journal-of-fluid-mechanics/article/abs/gravitycapillary-rings-generated-by-water-drops/329DFD5008A3D8E83EB4D01FAC19ED51)
  and worked out for a [pebble in a pond](https://arxiv.org/pdf/1407.5781).
  **Foam** rides the surface's own flow, clings into rafts and bursts on
  [measured lifetimes](https://arxiv.org/pdf/2102.06962); each bubble is seen
  as a real one is, through the lens of its meniscus
  ([Selmke, Bubble optics](https://arxiv.org/pdf/1909.04401)). Foam on open
  sea is drawn differently again, as a
  [texture where waves break](https://liris.cnrs.fr/Documents/Liris-5812.pdf).
- **Instruments**: the Keys, a synthesizer with presets played from the
  computer's keyboard or MIDI; the Drums; a tone matrix; a MIDI file player;
  and internet radio.
- **Looper**: play, press LOOP, and it repeats while you play over it, in up
  to four layers. Each keeps its own sound, has its own Mixer column and can be
  drawn as a figure of its own ([how](modules/play.md#looper)).
  [A waltz in four layers](https://chaosrack.magnetosphere.net/#takens&ar=1&vw=2&wp=12&p.gain=13&loop=AYCk6AMAEAR7a2V5cy1sdmw9OTAmc3luLXN0cj0wJnN5bi1mbT0xJnN5bi1uc2U9MC4xMiZzeW4tdG9uZT0xNCZzeW4tbmRlYz0wLjAzJnN5bi1hdGs9MC4wMDMmc3luLWRlYz0yLjUmc3luLWt0cms9MC43NSZzeW4tcmVsPTAuMzUYEDJMsyarFTk-syarFT0-syaqFUI-syarFT0-syarFTk-syaqFS9MsyarFTY-syarFTk-syaqFT4-syarFTk-syarFTY-syaqFStMsyarFTI-syarFTY-syaqFTs-syarFTY-syarFTI-syaqFS1MsyarFTQ-syarFTk-syaqFT0-syarFTs-syarFTk-syZOa2V5cy1sdmw9OTAmc3luLXN0cj0wJnN5bi13YXZlPTEmc3luLW5zZT0wJnN5bi1hdGs9MC4wOSZzeW4tc3VzPTEmc3luLXJlbD0wLjcHECZUvHeAgAEjVLx31io2MuZMqlUfVLx31io3MuZMqlUhVLx31io5PNWqAWNrZXlzLWx2bD05MCZzeW4tc3RyPTAmc3luLXdhdmU9MSZzeW4tbnNlPTAmc3luLWF0az0wLjAyNSZzeW4tc3VzPTEmc3luLXJlbD0wLjM1JnN5bi1zaGFwZT10cmlhbmdsZQoQTkiJUatVTD6zJtUqSkTeO4BASTiaE6sVSj6zJtUqR0iJUatVSj6zJtUqTEjeO4BASjiaE6sVSUCzJnprZXlzLWx2bD03MCZzeW4tc3RyPTAmc3luLWZtPTEmc3luLW5zZT0wLjEyJnN5bi10b25lPTE0JnN5bi1uZGVjPTAuMDMmc3luLWF0az0wLjAwMyZzeW4tZGVjPTIuNSZzeW4ta3Ryaz0wLjc1JnN5bi1yZWw9MC45DJBAWjqJEdYKXTKJEdUKYTiRItVqVTiJEdYKWjCJEdUKXTaRItVqVjiJEdYKWjCJEdUKWzaRItVqWDiJEdYKXTCJEdUKXzaRIg)
  opens with the loop stopped, and LOOP plays it.
- **Generators**: four, sine to noise plus test signals (pink noise, log
  sweep, polarity pulse, …), 0.107 Hz – 28 160 Hz on an octave-a-turn encoder.
  Below ~20 Hz they are modulators.
- **Model Out** runs the model's equations at audio rate; its x, y, z are
  Mixer columns, playable and measurable.
- **Mixer**: every source (capture, generators, Model Out, keys, drums, tone
  matrix, the Looper's layers) is a column
 of one pin matrix; rows are the speakers, the rack's
  signal (read by the scopes, meters and models) and two modulation sends.
- **Mod matrix**: any model or view parameter driven by the rack's signal, a
  send or the model's own position, with depth, EQ band weighting and a shape
  (push, swing, flip, or wave — the signal itself).
- **Terminals and desk**: [websh](https://github.com/0magnet/websh) (Bash
  compiled to wasm) on a quad in the scene; a
  [desk](https://github.com/0magnet/desk) window manager over or inside the
  scene, with four reproduced 3-D desktops. See [desk.md](desk.md).
- **State**: permalinks carry the full state; named presets use the same
  serialization; the rack layout persists.
- **Recording**: WebM via `MediaRecorder` or GIF encoded in Go, full canvas or
  a region.
- **Audio transport**: float32 samples over WebSocket, or unreliable
  WebTransport datagrams for lossy links, with automatic fallback.
