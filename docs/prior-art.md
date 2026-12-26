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

Audio-reactive visuals and VJ tools:

- [Synesthesia](https://synesthesia.live/) — audio-reactive shader scenes (SSF);
  chaosrack's shader sound inputs follow its measures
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
- [Scan processors](https://www.videohistoryproject.org/node/7044) and
  [Rutt/Etra: notes on development](https://www.videohistoryproject.org/node/6910)
  — the Video History Project on the deflection-bending machines
- [Dan Sandin](https://www.evl.uic.edu/dan/) — the Sandin Image
  Processor, an analog video computer, 1971–74

Video synthesis and cameras:

- [Hydra](https://hydra.ojack.xyz/) ([source](https://github.com/hydra-synth/hydra))
  — a live-coded video synth in the browser, with camera input
- [ImWeb](https://github.com/imweb-project/ImWeb) — a browser video synth with
  a Rutt-Etra generator
- [Rutt/Etra Video Synthesizer](https://en.wikipedia.org/wiki/Rutt/Etra_Video_Synthesizer)
  — scan lines displaced by brightness
- [LZX Industries](https://lzxindustries.net/) — modular analog video synthesis

Delay embedding of sound:

- [TISEAN](https://arxiv.org/abs/chao-dyn/9810005) — the nonlinear time series
  package: delay embedding, Lyapunov exponents
- [Audio Visualization via Delay Embedding & Subspace Learning](https://dafx.de/paper-archive/2024/papers/DAFx24_paper_66.pdf)
  (DAFx24) — a delay-embedded display that follows the music
- [Topology in Sound Synthesis and Digital Signal Processing](https://arxiv.org/abs/2211.05821)
  — delay embedding of audio, and the delays that fold a signal flat
- [Bird-song attractors](https://sites.google.com/view/bird-song-attractors/home)
  — embedding dimension and lag explored in 3D

Instrument panels and controls in the browser:

- [webaudio-controls](https://github.com/webmusicdevelopersjp/webaudio-controls)
  ([demo](https://www.g200kg.com/webaudio-controls/test.html)) — knob, slider,
  switch and keyboard web components
- [input-knobs](https://github.com/g200kg/input-knobs) — `<input>` elements
  styled as knobs and switches
- [precision-inputs](https://www.npmjs.com/package/precision-inputs) and
  [NexusUI](https://github.com/nexus-js/ui) — knob, dial and matrix widgets
- [iO-808](https://io808.com/) — a TR-808 in Web Audio
- [Ableton Learning Synths](https://learningsynths.ableton.com/) — a guided synth tour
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

