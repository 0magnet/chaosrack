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
  RTA, transfer function, LUFS, wow & flutter, waterfall. A room or a loudspeaker
  by one press and one microphone: a sweep, its response and decay, RT60, six kept
  curves and the microphone's calibration file.
- **Custom systems** typed as derivatives, maps, surfaces or shapes; permalinks and presets;
  WebM/GIF recording.

## One by one

- **Flows** are integrated in the page every frame; every built-in flow's
  defaults are tested in CI for a positive largest Lyapunov exponent under the
  app's own integrator.
- **Maps** have no dt and are drawn as points. Hénon's determinant (−b) and
  Chirikov's (1) are asserted in tests. The standard map is drawn as an
  ensemble of orbits; its invariant curves break up as K passes 0.9716.
  77 published ones, from the logistic map to the gingerbreadman, stand in five
  families. A map of one number is drawn over a range of its constant.
- **Custom equations**: type `dx/dt`, `dy/dt`, `dz/dt` (optional 4th
  dimension); every named parameter gets a knob. **iterate** reads the same
  expressions as a map, **surf** draws F(x, y, z) = 0, and **shape** draws a
  curve or a surface from x, y and z in terms of `u` and `v`. Editing the
  equation of a built-in flow, map, torus, one-sided surface, knot or
  Lissajous figure starts from that model.
- **Turtle Path** walks an integer sequence mod *m* (period: the Pisano
  period) in 2-D or 3-D, classifies the result (closed, drifting, helical), and
  can be given mass and dropped into a box. Built on
  [0magnet/pisano](https://github.com/0magnet/pisano).
  It turns by any angle, reads paper folding, Thue-Morse and pi too, and walks
  to the notes on the Keys.
- **Remainder Circle** joins the remainders of a sequence, or *n* to *kn*, as
  chords of a circle, and the **Curlicues** are a path whose turn grows by the
  same amount at every step.
- **Symmetric Icons** and **Symmetric Quilts** are chaos with the symmetry of a
  flower or of a tiled floor, after Field and Golubitsky, best seen with POINTS at D.
- **Whitney's Dots** go round once, twice, three times and so on, after John Whitney's
  Digital Harmony. Stars form and dissolve, and each dot can play a note as it passes.
- **Fractals**: 21 **Fractal Curves**, **Rough Waves** after Weierstrass and
  Takagi, **Fractal Trees** and **Circle Packings** are drawn by the beam and are
  waveforms for Model Out and the Keys. The **Chaos Game** draws 44 figures as
  points. The **Escape Map** has the Mandelbrot set and nineteen relatives, and goes
  from each to its Julia sets. The **Lyapunov Map** shows order and chaos for two
  settings that take turns, by any of twelve words. The **Knob Map** is a landscape of
  two knobs of a flow or a map: where it rests, goes round, is chaotic or runs away. A
  press on it sets them, and the figure is beside it. The **Buddhabrot** adds up the
  ways of all numbers that leave the Mandelbrot set, or of those that stay, as
  one count or as three in red, green and blue. The **Mandelbulb**, the
  **Mandelbox** and the **Quaternion Julia** sets are solids, lit and shaded, that
  can be turned, cut open and picked on for a way to hear. The **Kleinian Groups**
  are the limit sets of Indra's Pearls, spirals of circles drawn as one line, flat or
  on the sphere, and the **DLA Cluster** grows branches of specks that wander until
  they stick, as far as a knob or the sound says.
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
- **Video bay**: public TV stations, your own videos, a screen or a window, and
  the camera, on a monitor in the rack beside the Radio, which plays along or in
  place of it. The monitor turns off by itself. What is on is a model of its own, on a plane that
  turns, and goes behind a model, onto it or through a shader, and its sound through the Effects. The picture has effects of
  its own: mirror, key, color, edges, feedback and trails ([how](camera.md#the-video-bay)).
  A focus and a negative in the feedback grow cells, stripes and spirals.
- **Magnet**: a magnet to drag over the monitor, which bends the picture and throws its
  colors onto the wrong dots, as one on a color television did.
- **Levels**: the video's negative, brightness, contrast, gamma, shades and strength of
  color, before the other effects, for the Rutt-Etra as well. No route of the Mod matrix
  can make them flash more than three times a second.
- **Reveal**: what the lines of a model open on the video channels: a wipe from one to
  another that the model makes, another film on its far half than on its near one, older
  pictures in its depth, holes only where the video is bright or while it is loud, a model
  of bent glass, and a brush whose paint dries ([how](camera.md#the-video-bay)).
- **Inside**: any other model drawn out of sight as the Video bay's picture, for all that
  takes a video, turned and sized by knobs of its own. The Rutt-Etra can lift its lines by
  that model's true depth, as the face on a coin is raised, or by the rack's own spectrogram
  ([how](camera.md#a-model-as-the-picture)).
- **Broadcast**: the picture sent as a real NTSC television signal and received
  again, with snow, ghosts, a lost color and hold knobs to tear and roll it.
- **Oscilloscope**: the picture drawn line by line on a tube with one phosphor, or a model
  whose own line steers the beam, or the sound ([how](camera.md#a-video-on-an-oscilloscope)).
- **Slow scan**: the picture sent as sound, as radio amateurs send one, and drawn again
  from the sound alone, line by line. Effects on the sound are faults of the picture,
  and real transmissions are drawn too ([how](camera.md#slow-scan)).
- **Drawn sound**: the picture played as a spectrogram, after the ANS synthesizer: left
  to right is time, low to high is pitch, bright is loud. It plays a drawing, a photo, a
  video or the camera, and the Spectrogram shows the picture again
  ([how](camera.md#drawn-sound)).
- **Atari Video Music**: the box of 1977 that showed a stereo's two channels as
  colored diamonds on a television, as a model drawn after its patent, its
  schematic and a recording of a real one ([how](models/video.md#atari-video-music)).
- **Looper**: play, press LOOP, and it repeats while you play over it, in up
  to four layers. Each keeps its own sound, has its own Mixer column and can be
  drawn as a figure of its own ([how](modules/play.md#looper)).
  [A waltz in four layers](https://chaosrack.magnetosphere.net/?panel=hidden#soundtube&op=1&z=17&vw=2&wp=8&p.soundtube-round=0.6&p.soundtube-thick=1.3&p.soundtube-loud=0.45&loop=AYCk6AMAEASpAWtleXMtbHZsPTc2JnN5bi1zdHI9MCZzeW4tZm09MSZzeW4tcmF0bz0yJnN5bi1uc2U9MC4xMiZzeW4tdG9uZT0xNCZzeW4tbmRlYz0wLjAzJnN5bi1hdGs9MC4wMDMmc3luLWRlYz0yLjUmc3luLWt0cms9MC43NSZzeW4tcmVsPTAuNSZzeW4tdHVuZT0xJnN5bi12ZXJiPTAuMTgmc3luLXJvb3Q9ZBABMk7ee6oVOTyzZqsVPkKJUdUqQjyzJtYqL07ee6oVNjyzZqsVPkKJUdUqQjyzJtYqK07ee6oVMjyzZqsVO0KJUdUqPjyzJtYqLU7ee6oVNDyzZqsVPUKJUdUqQDyzJnZrZXlzLWx2bD01NiZzeW4tc3RyPTAmc3luLXdhdmU9MSZzeW4tbnNlPTAmc3luLWF0az0wLjEmc3luLXN1cz0xJnN5bi1yZWw9MC41JnN5bi10dW5lPTEmc3luLXNoYXBlPXRyaWFuZ2xlJnN5bi1yb290PWQIASZw3nsALVzee4CAASNw3nsAKlzee4CAAR903nsAK1bee4CAASFw3nsAKFzee4UBa2V5cy1sdmw9OTImc3luLXN0cj0wJnN5bi13YXZlPTEmc3luLW5zZT0wJnN5bi1hdGs9MC4wMyZzeW4tc3VzPTEmc3luLXJlbD0wLjQmc3luLXR1bmU9MSZzeW4tdmVyYj0wLjIyJnN5bi1zaGFwZT10cmlhbmdsZSZzeW4tcm9vdD1kEAFOUJpTAEo6mlOqVVFQxCgATjrEKNYqU1CaUwBOOppTqlVRUMQoAE46xCjWKk9QmlMASjqaU6pVTlDEKABKOsQo1ipMUJpTAEk6mlOqVUlQxCgARTrEKLUBa2V5cy1sdmw9OTYmc3luLXN0cj0wJnN5bi1mbT0xJnN5bi1yYXRvPTQmc3luLWluZHg9MS4yJnN5bi1uc2U9MC4xMiZzeW4tdG9uZT0xNCZzeW4tbmRlYz0wLjAzJnN5bi1hdGs9MC4wMDMmc3luLWRlYz0yLjUmc3luLWt0cms9MC43NSZzeW4tcmVsPTEuMiZzeW4tdHVuZT0xJnN5bi12ZXJiPTAuMyZzeW4tcm9vdD1kCIFAVjree6oVXTKzZtZqUzree6oVWjKzZtZqUzree6oVVjSzZtZqVTree6oVWDSzZg)
  opens with the loop stopped and only the picture up. Press the words on it, or
  the `[` key, to play it, and ▤ to bring the rack out.
- **Wander**: slow voltages that move like an LFO's and never quite repeat, from
  one of five chaotic flows. They move the Keys' filter, FM and string, any knob
  through the Mod matrix, or a scope's beam. LOOP holds one on a path that closes,
  and the pattern repeats exactly ([how](modules/mix-and-modulate.md#wander)).
  [A Lissajous figure that drifts](https://chaosrack.magnetosphere.net/?panel=hidden#lissajou&op=1&lw=3&p.a=3&p.b=2&p.c=1&wnr=-24&m.a=wx~0,0,0,0,0,0,0,0~0.03&m.c=wz~0,0,0,0,0,0,0,0~0.02&yxt=strk&yxd=0.8&rot=0,0,0)
  opens silent. Play the Keys, and the same voltage moves their tone. ▤ brings
  the rack out, where RATE, LOOP and FREEZE on the Wander module steer it.
- **Voice**: what the hand does to the Keys, and what is done to their notes.
  Glide, bend, touch and aftertouch, from the panel or MIDI; one wave restarting
  or multiplying the other; drive and wave folding, with their curve drawn; and a
  mouth that sings from ah to ee
  ([how](modules/mix-and-modulate.md#voice)). FEEDBACK sends the figure's own
  sound through all of that, with a guard on how loud it gets.
  [Four chords, sung](https://chaosrack.magnetosphere.net/?panel=hidden#lorenz&loop=AYCS9AEACAKIAWtleXMtbHZsPTgwJnN5bi1zdHI9MCZzeW4tbnNlPTAmc3luLXdhdmU9MC43JnN5bi1zaGFwZT1zYXd0b290aCZzeW4tc3VzPTAuOSZzeW4tYXRrPTAuMDYmc3luLXJlbD0wLjMmc3luLXZvd2w9MSZzeW4tbW91dD0wJnN5bi12ZXJiPTAuMgYALVrNeQA0Ws15ADlazXmAgAIpWs15ADBazXkAOVrNeYgBa2V5cy1sdmw9ODAmc3luLXN0cj0wJnN5bi1uc2U9MCZzeW4td2F2ZT0wLjcmc3luLXNoYXBlPXNhd3Rvb3RoJnN5bi1zdXM9MC45JnN5bi1hdGs9MC4wNiZzeW4tcmVsPTAuMyZzeW4tdm93bD0xJnN5bi1tb3V0PTEmc3luLXZlcmI9MC4yBoCAAS1azXkANFrNeQA5Ws15gIACKVrNeQAwWs15ADlazXk) opens with the loop
  stopped. Press the `[` key to play it.
- **Generators**: four, sine to noise plus test signals (pink noise, log
  sweep, polarity pulse, …), 0.107 Hz – 28 160 Hz on an octave-a-turn encoder.
  Below ~20 Hz they are modulators.
- **Model Out** runs the model's equations at audio rate; its x, y, z are
  Mixer columns, playable and measurable.
- **Mixer**: every source (capture, generators, Model Out, keys, drums, tone
  matrix, Wander, the Looper's layers) is a column
 of one pin matrix; rows are the speakers, the rack's
  signal (read by the scopes, meters and models) and two modulation sends.
- **Mod matrix**: any model or view parameter driven by the rack's signal, a
  send or the model's own position, with depth, EQ band weighting and a shape
  (push, swing, flip, or wave — the signal itself).
- **Terminals and desk**: [websh](https://github.com/0magnet/websh) (Bash
  compiled to wasm) on a quad in the scene; a
  [desk](https://github.com/0magnet/desk) window manager over or inside the
  scene, with four reproduced 3-D desktops. See [desk.md](desk.md).
- **Looks**: sixteen pads in four banks that each hold a whole look and bring it on the
  beat over a crossfade, and a window with the picture alone for a projector
  ([manual/looks.md](../manual/looks.md)).
- **State**: permalinks carry the full state; named presets use the same
  serialization; the rack layout persists.
- **Recording**: WebM with the sound, through the browser or natively ffmpeg, or GIF encoded in Go, full canvas or
  a region.
- **Audio transport**: float32 samples over WebSocket, or unreliable
  WebTransport datagrams for lossy links, with automatic fallback.
