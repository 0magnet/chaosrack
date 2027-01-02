# Related work and prior art

[← README](../README.md)

[The comparison page](https://chaosrack.magnetosphere.net/docs/compare.html) sets
chaosrack beside other software, feature by feature. [Its sources](compare/evidence.md)
say where each answer comes from.

Browser attractor visualizers and audio tools:

- [ibiblio e-notes — Lorenz / Rössler (WebGL, incl. GPU 1M-point)](https://www.ibiblio.org/e-notes/webgl/gpu/chaos/lorenz_gpu.html)
- [Harvard/Knill — animated Lorenz](https://people.math.harvard.edu/~knill/pedagogy/techdemo2/webgl/lorenz.html)
- [daybarr/lorenz-webgl](https://github.com/daybarr/lorenz-webgl)
- [Simulations4All — Lorenz with σ/ρ/β sliders](https://simulations4all.com/simulations/lorenz-attractor-3d)
- [KinnyTools — audio-reactive Lorenz](https://www.kinnytools.com/lorenz-attractor.html)
- [jujiplay — interactive Rössler](https://strange-attractors.jujiplay.com/rossler)
- [Shashank Tomar — Strange Attractors](https://blog.shashanktomar.com/posts/strange-attractors)
  — fourteen systems as GPU particle systems; chaosrack's Arneodo, Chen–Lee,
  Dequan Li, Three-Scroll, Wang–Sun, Lorenz Mod 2 and Simone come from its
  catalog ([discussion](https://github.com/shashanktomar/blog-discussion/discussions/1))
- [libpd-wasm](https://github.com/hyrfilm/libpd-wasm) — Pure Data in an AudioWorklet
- [SuperSonic](https://sonic-pi.net/supersonic/demo.html) — SuperCollider's scsynth in WebAssembly
- [The Analog Computer Museum's library](https://www.analogmuseum.org/english/library.html) — manuals of EAI, Telefunken, Dornier and other analog computers
- [Reconfigurable Analog Computers](https://arxiv.org/abs/2510.25942) — digitally reconfigured analog computers as co-processors
- [GitHub `strange-attractors` topic](https://github.com/topics/strange-attractors)

Collections of chaotic systems, which also lead to the paper of each:

- [dysts](https://github.com/williamgilpin/dysts) — William Gilpin's Python library
  of 222 flows and 26 maps, each with its source, a start, a time step and measured
  exponents ([paper](https://arxiv.org/abs/2110.05266)), under the Apache License 2.0. It
  showed us which papers to look for. chaosrack takes the equations from the papers, or
  from another place that prints them where a paper isn't free, and no code or text from
  dysts. It was the largest collection of named systems we knew of when we began
- [Meier's pages on attractors](http://www.3d-meier.de/tut19/Seite0.html) — in German,
  over 100 flows and over 100 maps with formulas, constants and pictures, made with
  plugins for Cinema 4D. The second source of many of chaosrack's flows, and the only one
  we have for 43 of its maps, each of which says so
- [Meier's pages on curves and IFS](http://www.3d-meier.de/tut24/Seite1.html) — in German,
  the tiles, the maple leaf, the labyrinth, the dendrites, the spirals and more of the Chaos
  Game's figures
- [Larry Riddle's Classic Iterated Function Systems](https://larryriddle.agnesscott.org/ifs/ifs.htm)
  — each with its construction, its dimension and its history: the source of most of the
  Fractal Curve's and the Chaos Game's figures. His
  [IFS Construction Kit](https://larryriddle.agnesscott.org/ifskit/) draws your own, on Windows
- [Wikipedia's list of fractals by dimension](https://en.wikipedia.org/wiki/List_of_fractals_by_Hausdorff_dimension)
  — the dimensions that chaosrack's curves are tested against
- [Plane-filling curves on all uniform grids](https://arxiv.org/abs/1607.02433) by J. Arndt
  and J. Handl, for Dekking's quintet curve, and
  [Robert Dickau's L-systems](https://www.robertdickau.com/lsys2d.html), for the one of 32 segments
- [Paul Bourke's pages on fractals](http://paulbourke.net/fractals/) — formulas and pictures
  of maps such as [Svensson's](https://paulbourke.net/fractals/peterdejong/), of ferns and of
  most rules of the Escape Map
- [symmetryinchaos](https://github.com/sophonet/symmetryinchaos), a
  [set of scripts for MATLAB](https://github.com/Nicetouuuu/symmetry-in-chaos-matlab) and
  [Quilts](https://github.com/metawops/quilts), which goes back to a program of 1996 — each
  draws the figures of Field and Golubitsky's book Symmetry in Chaos. chaosrack has the
  settings of its Symmetric Icons and Quilts from them and no code, and the icons' equation
  from [Paul Bourke's page](https://paulbourke.net/fractals/symmetryinchaos/) on the book
- [Kalles Fraktaler's manual](https://mathr.co.uk/kf/manual.html) and
  [Ultra Fractal's](https://ultrafractal.com/help/formulas/standard/magnet.html) — many more
  rules like the Escape Map's, for programs that zoom far deeper: its Buffalo and Magnet II
- [Fractint](https://fractint.net/) — the fractal program of the 1990s, whose documentation
  has the formulas of the Popcorn, Martin's and Pickover's 3-D map, and
  [XaoS](https://xaos-project.github.io/), which zooms into such sets without a stop
- [Melinda Green's Buddhabrot](https://superliminal.com/fractals/bbrot/) of 1993, and
  [Alexander Boswell's](http://www.steckles.com/buddha/) way to zoom into one, which looks for
  the next number beside the last that came by
- The [Mandelbulb](https://en.wikipedia.org/wiki/Mandelbulb) of Daniel White and Paul Nylander, 2009,
  drawn after [Inigo Quilez](https://iquilezles.org/articles/mandelbulb/), and the
  [Mandelbox](https://en.wikipedia.org/wiki/Mandelbox) of Tom Lowe, 2010
- [Quaternion Julia sets](https://paulbourke.net/fractals/quatjulia/): the constants of Paul Bourke's
  gallery, and [Keenan Crane's](https://www.cs.cmu.edu/~kmcrane/Projects/QuaternionJulia/) way to draw
  them on a graphics card
- [Indra's Pearls](https://en.wikipedia.org/wiki/Indra%27s_Pearls_(book)) by Mumford, Series and
  Wright, 2002, whose recipes and search through the words the Kleinian Groups follow, by way of
  [Heinrich Apfelmus's page on quasi-Fuchsian groups](https://diagrams.github.io/gallery/Quasifuchsian.html),
  and the [Riley slice](https://en.wikipedia.org/wiki/Riley_slice) of Keen and Series, 1994
- [Diffusion-limited aggregation](https://en.wikipedia.org/wiki/Diffusion-limited_aggregation) of
  Witten and Sander, 1981, with the seeds and the stickiness of
  [Paul Bourke's page](https://paulbourke.net/fractals/dla/), and
  [Bowler and Ball](https://arxiv.org/abs/cond-mat/0404650) for its dimension in space
- [Lyapunov fractals](https://en.wikipedia.org/wiki/Lyapunov_fractal) after
  [Markus and Hess](https://doi.org/10.1016/0097-8493%2889%2990019-8), 1989, and
  [Inigo Quilez's page](https://iquilezles.org/articles/lyapunovfractals/) on drawing them fast
- [ChaosVision](https://github.com/Sheng254/ChaosVision), whose map of two parameters, blue for
  order and amber for chaos, is where the Knob Map comes from, and
  [Quantitative quasiperiodicity](https://arxiv.org/abs/1601.06051) by Das, Saiki, Sander and
  Yorke for how it averages
- [Zeraoulia and Sprott's rational map](https://doi.org/10.1142/S0218127411028325) of 2011,
  [quasiperiodically forced maps](https://arxiv.org/abs/nlin/0506047) by Jalnine, Kuznetsov
  and Osbaldestin, and [maps that are zero far out](https://arxiv.org/abs/1310.5417) by Joshi
  and Blackmore — papers behind three of the maps
- [Stirring by chaotic advection](https://doi.org/10.1017/s0022112084001233), H. Aref, 1984 —
  the two whirls that take turns, chaosrack's Blinking Vortex
- [A blinking rotlet model for chaotic advection](https://doi.org/10.1063/1.869128) by Meleshko
  and Aref, 1996, [finite-time Lyapunov exponents and the double gyre](https://doi.org/10.1016/j.physd.2005.10.007)
  by Shadden, Lekien and Marsden, 2005, [Blake's squirming cylinder](https://doi.org/10.1017/s0004972700047134)
  of 1971 and [braids in a lid-driven cavity](https://doi.org/10.1063/1.4768666) by Grover, Ross,
  Stremler and Kumar, 2012 — four more ways to stir. dysts has them too, and showed us them
- [New chaotic and hyperchaotic systems: a literature survey](https://doi.org/10.15388/NA.2016.6.3)
  — A. Lassoued and O. Boubaker's list of 2016, with equations and constants, and the
  second source of most of chaosrack's hyperchaotic flows
- [A Gallery of Strange Attractors in WebXR](https://analyticphysics.com/Catastrophe%20Theory/A%20Gallery%20of%20Strange%20Attractors%20in%20WebXR.htm)
  — 62 flows, each drawn in 3-D in the browser and in a headset
- [J. C. Sprott's papers](https://sprott.physics.wisc.edu/pubs.htm) — free to read, and
  the source of chaosrack's Sprott A to S and of its twelve other sets of simple flows,
  such as [seventeen without any equilibrium](https://sprott.physics.wisc.edu/pubs/paper392.pdf)
- [Dynamics of Chaotic Attractors](https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1)
  by whydenyscry — 101 flows in MATLAB, each with its paper. Eighteen of chaosrack's flows were found
  there, and eight of them checked in the papers, such as
  [Sundarapandian's](https://doi.org/10.25103/jestr.064.06) and
  [Vaidyanathan's](https://doi.org/10.25103/jestr.064.07) of 2013,
  [Neamah and Shukur's](https://doi.org/10.3390/sym15081511) of 2023 and
  [Qiu, Xu and others'](https://doi.org/10.1038/s41598-023-28509-z) of 2023
- [PredefinedDynamicalSystems.jl](https://github.com/JuliaDynamics/PredefinedDynamicalSystems.jl)
  — about 60 systems in Julia, for DynamicalSystems.jl
- [Strange Attractors for Blender](https://extensions.blender.org/add-ons/strange-attractors/)
  — an add-on that draws about 60 as curves

Audio-reactive visuals and VJ tools:

- [Synesthesia](https://synesthesia.live/) — audio-reactive shader scenes (SSF);
  chaosrack's shader sound inputs follow its measures
- [VS](https://www.imaginando.pt/products/vs-visual-synthesizer) by Imaginando
  — a visual synthesizer played like a polyphonic one: eight layers of shaders,
  particles, video and text, a copy of a layer for each MIDI note held, and for
  every layer a matrix of LFOs, envelopes and sound
- [ISF](https://isf.video/) and [Shadertoy](https://www.shadertoy.com/) — the
  shader formats chaosrack reads
- [modV](https://github.com/vcync/modV) — modules of ISF and GLSL shaders,
  any parameter bound to an audio feature
- [OpenVJ](https://github.com/openwave-studio/openvj) and
  [Fosfora](https://github.com/kevinraymond/fosfora) — open-source VJ engines
  in Rust with audio-reactive shaders
- [CaYaDev SoundVisualizer](https://github.com/CaYatur/SoundVisualizer) — a
  desktop visualizer whose modes include audio-reactive strange attractors
- [projectM](https://github.com/projectM-visualizer/projectm),
  [Butterchurn](https://github.com/jberg/butterchurn) and
  [MangoWave](https://github.com/Louis-Mascari/MangoWave) — MilkDrop presets,
  natively and in the browser
- [TouchDesigner](https://derivative.ca/) and [cables.gl](https://cables.gl/)
  — node-based real-time visuals, desktop and browser
- [pmiloslavsky/strange_attractor_visualizer](https://github.com/pmiloslavsky/strange_attractor_visualizer)
  — attractors with GPU trails and bloom in the browser

Pads that launch a whole look, crossfades on the beat and a window for the
projector (the Looks module):

- [Resolume](https://www.resolume.com/support/en/clips) — a grid of clips
  launched by their stills, with Beat Snap to wait for the beat or the bar, an
  autopilot to the next clip or a random one, and a
  [second output, full screen or windowed](https://www.resolume.com/support/en/output-setup)
- [ArKaos GrandVJ](https://cdn.inmusicbrands.com/arkaos/downloads/ArKaos_GrandVJ_UserGuide.pdf)
  — cells and two decks with a crossfader, beat synchronization and an autoplay
- [VDMX](https://vidvox.net/) — clips and presets restored by any control, timed
  by the beat it hears
- [Synesthesia's presets](https://synesthesia.live/docs/manual/presets.html)
  — a preset holds the scene, its controls and its media, and a playlist runs
  through them
- [MilkDrop](https://en.wikipedia.org/wiki/MilkDrop) — Ryan Geiss's visualizer
  of 2001, whose presets run into one another

Oscilloscope graphics:

- [osci-render](https://github.com/jameshball/osci-render) — 3D objects, text
  and scripts drawn as XY oscilloscope audio
- [Oscilloscope Music](https://oscilloscopemusic.com/) — Jerobeam Fenderson's
  music that draws pictures on an XY scope
- [The Oscilloscope Graphic Artist](https://gammaelectronics.xyz/p-e_elec-exp-hb-1980a_oscope.html)
  — Mitchell Waite's 1975 Popular Electronics article, as reprinted in 1980;
  chaosrack's Graphic Artist model follows it
- [psyingo/OGA](https://github.com/psyingo/OGA) — the Graphic Artist as a
  PCB, with Gerbers and a bill of materials
- [Oscilloscope Graphic Artist module](https://modulargrid.com/e/modules/view/49109)
  — a DIY Eurorack version adapted by Phil Baljeu for his workshops
- [The Oscilloscope Artist](https://makezine.com/article/technology/the-oscilloscope-artist)
  — Make: on building one 24 years after reading the article
- [Rotator](https://modulargrid.com/e/modules/view/39853) — an analog module
  that rotates an XY image in 3D, spun by quadrature LFOs
- [Composite video on an analog oscilloscope](https://www.electronicdesign.com/technologies/test-measurement/video/21240193/electronic-design-composite-video-on-an-analog-oscilloscope-using-xyz)
  — Alan Wolke's circuit, which makes the ramps for X and Y from the sync pulses and puts
  the picture on the brightness input. The Oscilloscope model on `video` is this
- [Oscilloscope demo at Revision 2025](https://hackaday.com/2025/04/26/amazing-oscilloscope-demo-scores-the-win-at-revision-2025)
  — the demoparty winner, made partly with osci-render

Analog oscillographics and scan processors:

- [Ben F. Laposky](https://www.wikipedia.org/wiki/Ben_F._Laposky)
  ([Symmetry gallery](https://www.symmetrymagazine.org/article/april-2007/ben-laposky-visual-music))
  — Oscillons, photographs of scope figures from analog circuits, 1950–66
- [Mary Ellen Bute and Ted Nemeth](https://www.centerforvisualmusic.org/ButePhotography.htm)
  — oscilloscope films such as [Abstronic](https://canyoncinema.com/catalog/film/?i=5183) (1952);
  [Analog Circuit Palettes, Cathode Ray Canvases](https://muse.jhu.edu/article/479264)
  places them at the start of analog computer film
- [Lee Harrison III](https://en.wikipedia.org/wiki/Lee_Harrison_III) —
  [ANIMAC](https://webarchive.ars.electronica.art/20jahre/archiv/1992102/E1992b_092.html)
  (1962), stick figures on a CRT driven by a dancer's sensors, and its
  successor [Scanimate](https://en.wikipedia.org/wiki/Scanimate), which bent
  a picture's deflection with an analog computer
- [Scanimate Central](http://scanimate.com/) — by Dave Sieg, once chief engineer
  at a studio that ran them; his [article](http://scanimate.com/article.html)
  says how oscillators and ramps bent the picture's scan. He
  [still runs two](https://hackaday.com/2021/03/31/scanimate-analog-video-synths-produced-oceans-of-motion-graphics),
  with a film of one at work. chaosrack's Scanimate model bends a text or a video this way
- Nam June Paik's Wobbulator — a television whose picture sound bends through
  extra coils: [how to build one](https://www.videohistoryproject.org/raster-manipulation-unit-operation-and-construction)
  (1980), and [the one at the Smithsonian](https://americanart.si.edu/blog/nam-june-paik-wobbulator)
- Nam June Paik's [Magnet TV](https://whitney.org/collection/works/6139) (1965) — a large
  magnet on a television, which the visitor moves. The Magnet module is after it. Paik's
  set was black and white, so the colors a magnet makes on a color tube are added here
- [Scan processors](https://www.videohistoryproject.org/node/7044) and
  [Rutt/Etra: notes on development](https://www.videohistoryproject.org/node/6910)
  — the Video History Project on the deflection-bending machines
- [Dan Sandin](https://www.evl.uic.edu/dan/) — the Sandin Image
  Processor, an analog video computer, 1971–74

Video synthesis and cameras:

- Golan Levin, [An Informal Catalogue of Slit-Scan Video Artworks](http://www.flong.com/archive/texts/lists/slit_scan/index.html)
  — works that lay time across a picture. Among them is the
  [Khronos Projector](https://history.siggraph.org/experience/khronos-projector-by-cassinelli-and-ishikawa)
  of Alvaro Cassinelli and Masatoshi Ishikawa, a cloth screen that moves the film in time where
  it is pressed. DEPTH of the Reveal module has the depth of a model do that
- [Track matte transitions](https://obsproject.com/kb/track-matte-stinger-transitions) of OBS
  Studio — from one scene to another by a mask that is itself a video. IRIS of the Reveal
  module has the model that is playing for the mask
- James Crutchfield, [Space-time dynamics in video feedback](https://csc.ucdavis.edu/~cmg/papers/Crutchfield.PhysicaD1984)
  (Physica D 10, 1984) — a camera at its own monitor as a system in space and time, with
  the stripes, mazes, pinwheels and spirals it grows. FOCUS and NEGATIVE of the Feedback
  module come from its list of controls. His inverted the whole picture; here a blurred
  negative is laid over it, which grows the like and does not flash
- [Hydra](https://hydra.ojack.xyz/) ([source](https://github.com/hydra-synth/hydra))
  — a live-coded video synth in the browser, with camera input
- [ImWeb](https://github.com/imweb-project/ImWeb) — a browser video synth with
  a Rutt-Etra generator
- [Theia](https://github.com/jayhill90/Theia) — a picture or a video on a cube or a
  ball, as the Video Solids have one on each face of theirs
- [Projective texture mapping](https://en.wikipedia.org/wiki/Projective_texture_mapping) — a
  picture cast on a scene as if by a slide projector. FACES on held throws the model inside
  on the solid this way, from where the Camera module has its camera
- [Virtual Mapper](https://github.com/baku89/VirtualMapper) — shows how a picture will look
  on the surfaces of a scene made in another program, from any of that scene's cameras
- [Rutt/Etra Video Synthesizer](https://en.wikipedia.org/wiki/Rutt/Etra_Video_Synthesizer)
  — scan lines displaced by brightness
- [Digital bas-relief from 3D scenes](https://history.siggraph.org/?p=115341)
  (Weyrich and others, SIGGRAPH 2007) — a scene squeezed into a nearly flat relief.
  HEIGHT on depth makes a plainer one, of the model inside's depth alone
- [TouchDesigner's Depth TOP](https://docs.derivative.ca/Depth_TOP) — how deep a scene
  drawn to a picture is, as a picture
- [LZX Industries](https://lzxindustries.net/) — modular analog video synthesis

Television as a signal (the Broadcast module) and as sound (the Slow scan module):

- [ntsc-rs](https://ntsc.rs/) ([source](https://github.com/ntsc-rs/ntsc-rs)) — a
  model of NTSC television and VHS tape, as a program, a plugin and a web page
- [composite-video-simulator](https://github.com/joncampbell123/composite-video-simulator)
  — puts a video file through a simulated composite signal, slowly, to be accurate;
  ntsc-rs builds on it
- [NTSC-CRT](https://github.com/LMP88959/NTSC-CRT) — encodes a picture to an NTSC
  signal and decodes it again, in C with whole numbers only
- [AnalogTV](https://hackaday.io/project/206639-analogtv-signal-domain-analog-tv-simulator)
  — notes on a simulator that goes from the camera tube through radio
  interference to the screen
- [Slow-scan television](https://en.wikipedia.org/wiki/Slow-scan_television) — a
  still picture sent as sound, by radio amateurs since Copthorne Macdonald's
  first system of 1957–58
- [Proposal for SSTV Mode Specifications](https://www.darc.de/fileadmin/filemounts/distrikte/q/ortsverbaende/01/images/SSTV/Dayton_Paper.pdf)
  — JL Barber's paper of 2000, with the timings of the Martin, Scottie, Robot and
  other modes
- [Robot36](https://github.com/xdsopl/robot36) (Android),
  [slowrx](https://github.com/windytan/slowrx) (Linux, no longer maintained) and
  [colaclanth/sstv](https://github.com/colaclanth/sstv) (sound files) — free
  decoders; [Open-SSTV](https://github.com/bucknova/Open-SSTV) sends as well

Sound as a picture, and a picture as sound (the Atari Video Music model draws its
diamonds, and the Drawn sound module plays a picture):

- Atari Video Music (model C240, 1976–77) — a box between the stereo and the
  television that drew the two channels as colored diamonds:
  [Robert J. Brown's patent](https://patents.google.com/patent/US4081829A/en),
  [the one at the Computer History Museum](https://www.computerhistory.org/collections/catalog/102667151),
  [its history and a restoration](https://ctrl-alt-rees.com/2022-01-30-atari-video-music-history-s-video-mod-uk-230v-power-mod-restoration.html),
  [Atari's schematics and a page of the manual](https://atarimuseum.ctrl-alt-rees.com/videogames/dedicated/videomusic/videomusic.html),
  [a recording of its picture](https://commons.wikimedia.org/wiki/File:Atari_Video_Music.webm), which the colors here are measured in,
  and [a film of one running](https://www.youtube.com/watch?v=wle0eqBwtL8)
- [Pixelmusic 3000](https://ctrl-alt-rees.com/2020-11-26-pixelmusic-3000-modern-atari-video-music-clone-parallax.html)
  — an open source copy of the Atari box on a microcontroller
- [The ANS synthesizer](https://en.wikipedia.org/wiki/ANS_synthesizer) — Evgeny
  Murzin's machine, finished in the 1950s, that plays a spectrogram scratched
  into a coated glass plate
- [Virtual ANS](https://warmplace.ru/soft/ans/) — a program after it, which also
  turns any sound into such a picture
- [UPIC](https://en.wikipedia.org/wiki/UPIC) — Iannis Xenakis' tablet of 1977, which
  plays what is drawn on it: time across and pitch up

Delay embedding of sound:

- [TISEAN](https://arxiv.org/abs/chao-dyn/9810005) — the nonlinear time series
  package: delay embedding, Lyapunov exponents
- [Audio Visualization via Delay Embedding & Subspace Learning](https://dafx.de/paper-archive/2024/papers/DAFx24_paper_66.pdf)
  (DAFx24) — a delay-embedded display that follows the music
- [Topology in Sound Synthesis and Digital Signal Processing](https://arxiv.org/abs/2211.05821)
  — delay embedding of audio, and the delays that fold a signal flat
- [Bird-song attractors](https://sites.google.com/view/bird-song-attractors/home)
  — embedding dimension and lag explored in 3D

Measuring rooms and loudspeakers (the Measure module):

- [Farina, "Simultaneous measurement of impulse response and distortion with a
  swept-sine technique"](https://air.unipr.it/handle/11381/1453666) (2000) — the
  exponential sweep, after which a loudspeaker's harmonics land ahead of the response.
- [Room EQ Wizard](https://www.roomeqwizard.com/features.html) — the program that most
  people measure a room with. [Its calibration files](https://www.roomeqwizard.com/help/help/html/calfiles.html)
  are the ones that LOAD CAL reads.
- Lundeby, Vigran, Bietz and Vorländer, "Uncertainties of measurements in room
  acoustics" (*Acustica* 81, 1995) — where a decay meets the noise, and how to make up
  for what is cut. [Tronchin](https://cris.unibo.it/handle/11585/404563) (2013)
  compares it with the other ways.

Number sequences drawn as paths and circles:

- [0magnet/pisano](https://github.com/0magnet/pisano)
  ([gallery](https://pisano.magnetosphere.net/gallery/)) — Fibonacci remainders
  joined up on a circle and walked as a turtle's path; Turtle Path is built on it
- [A New Way to Look at Fibonacci Numbers](https://www.youtube.com/watch?v=o1eLKODSCqw)
  — Jacob Yatsko's video, which pisano was built after
- [Pisano periods](https://oeis.org/A001175) — how soon the remainders repeat,
  for each modulus
- [How Much String to String a Cardioid?](https://arxiv.org/abs/2311.15101) —
  David Richeson on times-table circles: join each point k to a·k and the lines
  outline a cardioid or another epicycloid
- [Mathologer's multiplication on a circle](https://www.redblobgames.com/x/1847-mathologer-modulo-circle/)
  — the same to play with, after
  [his video](https://www.youtube.com/watch?v=qhbuKbxJsk8)
- [Introduction to Spirolaterals](https://www.mi.sanu.ac.rs/vismath/krawczyk/spdesc01.htm)
  — Robert Krawczyk on Frank Odds's figures: steps of 1, 2, 3 and so on with the
  same turn after each
- [The paperfolding sequence](https://en.wikipedia.org/wiki/Regular_paperfolding_sequence)
  — the folds of a strip of paper, which as turns draw the
  [dragon curve](https://en.wikipedia.org/wiki/Dragon_curve)
- [Von Koch and Thue–Morse revisited](https://arxiv.org/abs/math/0610791) —
  Allouche and Skordev on the link between that sequence and the Koch curve
- [Walking on Real Numbers](https://www.davidhbailey.com/dhbpapers/tools-walk.pdf)
  — Aragón Artacho, Bailey and the Borweins draw the digits of pi and other
  numbers as walks
- [Renormalisation of curlicues](https://iopscience.iop.org/article/10.1088/0951-7715/1/1/001)
  — Berry and Goldberg, 1988: the spirals within spirals that the partial sums of
  exp(iπθn²) draw. [Moore and van der Poorten](https://maths.anu.edu.au/files/CMAProcVol22-MoorePoorten.pdf)
  cover the same with many figures, and [Oliver Knill's page](https://people.math.harvard.edu/~knill/teaching/math154_2026/exhibits/curlicue/index.html)
  draws a new one each time it is opened

Differential motion, where each dot goes round once more than the last:

- John Whitney, [Digital Harmony](https://archive.org/details/DigitalHarmony_201611) (1980) —
  the pattern, its rose curves and the listing that Whitney's Dots is checked against
- Jim Bumgardner's [Whitney Music Box](https://whitneymusicbox.org/)
  ([paper](https://jbum.com/papers/whitney_paper.pdf),
  [examples in many languages](https://github.com/jbum/Whitney-Music-Box-Examples)) — has
  each dot play a note as it comes to the line. chaosrack has the idea from it, and no code

Synthesizers, free to play in the browser or to download:

- [Ableton Learning Synths](https://learningsynths.ableton.com/) (browser) — a guided
  synth tour, with a playground at its end
- [WebSynths Microtonal](https://www.websynths.com/microtonal/) (browser) — a large
  synth whose keys can each be tuned; TUNE on chaosrack's Synth bay has eight
  scales, from the harmonic series to the tuning of The Well-Tuned Piano
- [Chisper](https://chisper.qvantor.org/) ([source](https://github.com/qvantor/chisper),
  browser, PolyForm Noncommercial) — two wavetable oscillators whose waves change
  shape as a note sounds, with a patch in a link
- [Web Audio Modules](https://webaudiomodules.org/wamsynths/) (browser) — a DX7, OB-Xd
  and Yoshimi, native synths made to run in a page
- [Web Synth](https://synth.ameo.dev/) ([source](https://github.com/Ameobea/web-synth),
  browser, GPL) — patches, code and a looper; its
  [FM synth](https://synth.ameo.dev/fm.html) with eight operators has a page of its own
- [Viktor NV-1](https://nicroto.github.io/viktor/)
  ([source](https://github.com/nicroto/viktor), browser, MIT) — oscillators, a filter
  and envelopes on one panel
- [Minimoog](https://www.minimoog.app/)
  ([source](https://github.com/stevebarakat/Minimoog), browser, MIT with third-party
  terms) — an unofficial emulation of the Model D, drawn as its panel
- [Pink Trombone](https://dood.al/pinktrombone/) (browser, MIT) — Neil Thapen's model of
  a throat and mouth, bent by hand; VOWEL in chaosrack has only the way from ah to ee
- [BeepBox](https://www.beepbox.co/) ([source](https://github.com/johnnesky/beepbox),
  browser, MIT) — a song sketchpad that keeps the whole song in the link, as a
  chaosrack link keeps a short MIDI file
- [Strudel](https://strudel.cc/) ([source](https://codeberg.org/uzu/strudel), browser,
  AGPL) — music written as code that changes while it plays, with synths to play it
- [Surge XT](https://surge-synth-team.org/surge-xt/)
  ([source](https://github.com/surge-synthesizer/surge), native, GPL-3.0) — twelve kinds
  of oscillator, strings among them, drawn envelopes and any tuning from a Scala file
- [Rings](https://pichenettes.github.io/mutable-instruments-documentation/modules/rings/)
  ([source](https://github.com/pichenettes/eurorack/tree/master/rings), hardware, MIT) —
  Mutable Instruments' resonator, whose modal model goes from strings to bars and
  plates on one knob; BODY on chaosrack picks one of seven bodies
- [Odin 2](https://thewavewarden.com/odin2)
  ([source](https://github.com/TheWaveWarden/odin2), native, GPL-3.0) — three oscillators,
  each of a kind you choose, with waves you can draw yourself
- [Six Sines](https://github.com/baconpaul/six-sines) (native, MIT) — six sines that
  modulate each other and themselves; chaosrack's FM layer has two
- [Dexed](https://asb2m10.github.io/dexed/)
  ([source](https://github.com/asb2m10/dexed), native, GPL-3.0) — modeled closely on the
  Yamaha DX7, and reads its patches
- [Wavetable synthesis](https://en.wikipedia.org/wiki/Wavetable_synthesis) — a row of
  waveforms that a held note moves along, by Wolfgang Palm in the late 1970s and then in
  the synths of PPG and Waldorf. [Vector synthesis](https://en.wikipedia.org/wiki/Vector_synthesis),
  in the Prophet VS of 1986, mixes four waves with a joystick. MORPH on chaosrack goes
  between two, each the outline of a shape, lined up so that the figure on a scope turns
  from the one into the other
- [Yoshimi](https://yoshimi.sourceforge.io/)
  ([source](https://github.com/Yoshimi/yoshimi), native, for Linux) — additive,
  subtractive and pad engines in one, forked from
  [ZynAddSubFX](https://zynaddsubfx.sourceforge.io/)
- [OB-Xf](https://surge-synth-team.org/ob-xf/)
  ([source](https://github.com/surge-synthesizer/OB-Xf), native, GPL-3.0) — inspired by
  the Oberheim OB-X, and carries on from the last open source OB-Xd
- [Geonkick](https://quamplex.com/geonkick/)
  ([source](https://github.com/quamplex/geonkick), native, GPL-3.0) — builds drum sounds
  and draws them. The ready-made free version has one instrument, the full one is
  sold or built from source

Instrument panels and controls in the browser:

- [webaudio-controls](https://github.com/webmusicdevelopersjp/webaudio-controls)
  ([demo](https://www.g200kg.com/webaudio-controls/test.html)) — knob, slider,
  switch and keyboard web components
- [input-knobs](https://github.com/g200kg/input-knobs) — `<input>` elements
  styled as knobs and switches
- [precision-inputs](https://www.npmjs.com/package/precision-inputs) and
  [NexusUI](https://github.com/nexus-js/ui) — knob, dial and matrix widgets
- [iO-808](https://io808.com/) — a TR-808 in Web Audio
- [Audiotool](https://www.audiotool.com/devices/heisenberg) — hardware-style devices patched with cables
- [Cardinal](https://minicardinal.kx.studio/) (VCV Rack in WebAssembly),
  [Patchcab](https://github.com/spectrome/patchcab),
  [DreamRack](https://github.com/chrisgr99/DreamRack) — Eurorack-style racks
- [woscope](https://github.com/m1el/woscope) — WebGL XY oscilloscope

Wave simulations:

- [WaveDude Next](https://github.com/graealex/WaveDudeNext) — a 2D wave optics
  simulator; the same leapfrog wave equation as chaosrack's `?waves=fd`
  fallback, with the wave speed set per cell so lenses and fibers bend waves
- [Falstad Ripple Tank](https://www.falstad.com/ripple/)
  ([WebGL source](https://github.com/pfalstad/ripplegl)) — interference,
  diffraction, refraction and Doppler in the browser

Water surfaces:

- [Evan Wallace — WebGL Water](https://madebyevan.com/webgl-water/)
  ([caustics write-up](https://medium.com/@evanwallace/rendering-realtime-caustics-in-webgl-2a99a29a0b2c))
  — a height-field pool rendered with refraction, reflection and caustics;
  WebGPU port: [jeantimex/webgpu-water](https://github.com/jeantimex/webgpu-water)
- [David Li — Waves](https://david.li/waves/) ([source](https://github.com/dli/waves))
  and [jbouny/fft-ocean](https://github.com/jbouny/fft-ocean) — FFT oceans
- [Ten Minute Physics — height-field water](https://matthias-research.github.io/pages/tenMinutePhysics/20-heightFieldWater.html)
  ([notes](https://matthias-research.github.io/pages/tenMinutePhysics/20-heightFieldWater.pdf))
  — water and floating bodies that push each other
- [Celeris](https://plynett.github.io/) ([source](https://github.com/plynett/plynett.github.io))
  — shallow-water and Boussinesq coastal waves over real depth, in WebGPU

Fluid flow (dye and smoke):

- [Pavel Dobryakov — WebGL Fluid Simulation](https://paveldogreat.github.io/WebGL-Fluid-Simulation/)
- [Jamie Wong — Fluid Simulation (with WebGL demo)](https://jamie-wong.com/2016/08/05/webgl-fluid-simulation/)
  — how that kind of solver works
- [Ten Minute Physics — Eulerian fluid](https://matthias-research.github.io/pages/tenMinutePhysics/17-fluidSim.html)
- [kishimisu/WebGPU-Fluid-Simulation](https://github.com/kishimisu/WebGPU-Fluid-Simulation),
  [Amanda Ghassaei — FluidSimulation](https://apps.amandaghassaei.com/FluidSimulation/),
  [haxiomic/GPU-Fluid-Experiments](https://github.com/haxiomic/GPU-Fluid-Experiments)
- [Dan Schroeder — Fluid Dynamics](https://physics.weber.edu/schroeder/fluids/)
  — a lattice Boltzmann wind tunnel

Particle liquids:

- [Ten Minute Physics — FLIP](https://matthias-research.github.io/pages/tenMinutePhysics/18-flip.html)
- [David Li — Fluid Particles](https://david.li/fluid/) and [Flow](https://david.li/flow/)
- [matsuoka-601/WebGPU-Ocean](https://github.com/matsuoka-601/WebGPU-Ocean)
  ([write-up](https://tympanus.net/codrops/2025/01/29/particles-progress-and-perseverance-a-journey-into-webgpu-fluids/))

