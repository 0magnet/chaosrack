# chaosrack

An audiovisual synthesizer studio in your browser, built as a virtual hybrid computer: digital controls over emulated analog computers, oscilloscopes and video gear.
It draws the sound it hears and plays the shapes it draws, with **448 models** to choose from, from chaotic attractors to live video.

**[Open chaosrack](https://chaosrack.magnetosphere.net/)**. There is nothing to install.

[![The Halvorsen attractor in color, and the panel of knobs, displays and scopes under it](docs/img/hero.jpg)](https://chaosrack.magnetosphere.net/#halvorsen&ar=0&rot=30,40,0&py=0.35&z=-10&lw=2&gs=1&gc=4&tr=40000)

That is one bay of sixteen. [See the whole rack](#whole-rack).

## <a name="run"></a>Install and run

You only need this to run it on your own machine, or to have it draw what your machine is playing.
Get the file for your system from the [latest release](https://github.com/0magnet/chaosrack/releases/latest). Then type the lines for it.

**Linux**

```
tar xzf chaosrack-linux-amd64.tar.gz
./chaosrack serve --audio
```

**macOS**

```
tar xzf chaosrack-darwin-arm64.tar.gz
./chaosrack serve
```

**Windows**: unpack `chaosrack-windows-amd64.zip` and run

```
chaosrack.exe serve --audio
```

**Android**: install `chaosrack-android.apk`.

**Any system with Go**

```
go install github.com/0magnet/chaosrack@main
chaosrack serve --audio
```

Then open http://127.0.0.1:8080/ in a browser.
With `--audio` the rack hears what your machine is playing.
Nobody has tested that part on Windows yet. On macOS it needs [another build](docs/install.md#--audio-on-windows-and-macos).

**Flashing light:** some pictures flash or flicker, above all with Feedback, tuning snow, looks that change on the beat, and loud music. The Levels of the video never flash more than three times a second, whatever turns them, and neither does Reveal on a beat. If you have photosensitive epilepsy, take care.

## Four versions

- **The page** is the one in the picture at the top, with everything in it. [Open it](https://chaosrack.magnetosphere.net/#lorenz), or the [smaller TinyGo build](https://chaosrack.magnetosphere.net/tinygo/) of it.
- **The desktop window** runs without a browser. On Linux type `chaosrack x11 start`, or use [the Gio build](docs/native-window.md) and type `chaosrack gio start`. The Android app is this one. You can [see it in a browser](https://chaosrack.magnetosphere.net/gio/) too, or serve it yourself with `chaosrack gio serve`.
- **The canvas version** draws the whole rack as one picture. [Open it](https://chaosrack.magnetosphere.net/canvas/), or read [what it is for](docs/canvas-only.md).
- **The hybrid version** is an experiment: the page with its panel drawn on canvases. On a laptop it is slower than the page so far. [Open it](https://chaosrack.magnetosphere.net/hybrid/), or read [how it works](docs/hybrid.md).

All four come from the same Go code. The program also [draws pictures and videos](docs/recording.md) from the command line.

## Where to read more

**Learn the rack**

- [The manual](manual/README.md) explains every bay, knob and model. The rack shows the same text when you point at something.
- <a name="models"></a><a name="attractors"></a><a name="maps"></a><a name="solids"></a><a name="geometry"></a><a name="sequences"></a><a name="scope"></a><a name="embeddings"></a><a name="audio"></a><a name="math"></a><a name="video"></a>[All the models](docs/models/README.md), with pictures and equations.
- <a name="the-rack"></a>[All the modules](docs/modules/README.md), with every control.
- <a name="features"></a>[Features in detail](docs/features.md) says how the rack does what it does, and where the methods come from.
- <a name="controls-and-measurement"></a>[Which control does what on which model](docs/controls.md), and [how the meters measure](docs/measurements.md).
- <a name="gallery"></a>[The gallery](docs/gallery.md) has films of the rack.

**Sound and picture**

- <a name="audio-1"></a>[Where the sound comes from](docs/audio.md) covers the microphone, your machine and internet radio.
- [MIDI files and the drums](docs/midi.md), and [control over OSC](docs/osc.md).
- <a name="recording"></a>[Recording and rendering](docs/recording.md), [live video out](docs/video-out.md) and [streaming to Twitch](docs/stream.md).
- <a name="synesthesia-scenes"></a>[Shaders and Synesthesia scenes](docs/shaders.md), [your own scenes in Go](docs/scenes.md), and <a name="camera"></a>[the camera](docs/camera.md).
- A globe on the faces of a cube: [one in the middle of each face](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=1&rot=335,35,0), [one that seems to be inside](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=2&rot=335,35,0), and [the same as paint on the faces](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=4&vce=-25,35,0&rot=335,75,0), which looks right from one side only. [A camera that goes round it](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=4&vce=-25,35,0&vcry=0.15&rot=335,35,0) moves that side. [How to set them up](docs/models-inside.md), and how to have several streams open at once.
- <a name="fvf--harmonic-wobbulator"></a>[The FVF Harmonic Wobbulator](docs/fvf.md), a machine from 1984, now an effect on the rack's own sound.

**Run it and change it**

- <a name="compile-the-page-yourself"></a><a name="--audio-on-windows-and-macos"></a><a name="the-live-demo-with-this-machines-audio"></a>[Install and run](docs/install.md) lists every flag. It also covers sound on Windows and macOS, and compiling the page yourself.
- <a name="remote-access"></a>[Remote access](docs/remote-access.md) puts a shell and your files in the page. Both are off until you ask for them.
- [Let an AI agent play it](docs/mcp.md), and [desk windows in the page](docs/desk.md).
- <a name="physical-dimensions"></a><a name="solid-models-stl"></a>[Sizes in millimeters](docs/dimensions.md), and the rack as solid models.
- <a name="build"></a><a name="the-wasm-and-the-host-binary"></a><a name="layout"></a><a name="testing--tooling"></a>[Build it and test it](docs/developing.md).
- <a name="related--prior-art"></a>[Related work](docs/prior-art.md), and [a table that compares chaosrack with other software](https://chaosrack.magnetosphere.net/docs/compare.html).
- [Ideas not built yet](docs/ideas.md).

## <a name="whole-rack"></a>The whole rack

Every bay from top to bottom, with a test pattern on the Video bay and two generators on the scopes. Click it for full size.

[![All 18 bays of the rack, one under the other](docs/img/ui/rack.jpg)](docs/img/ui/rack.jpg)

Questions, ideas and things you have made with it are welcome in the [discussions](https://github.com/0magnet/chaosrack/discussions).

Chaosrack is a homage to the analog computers at [glensstuff.com](https://glensstuff.com).

## Dependency Graph

Made with [goda](https://github.com/loov/goda) by `make docs`. Click it for full size.

[![The packages of chaosrack and which imports which](docs/chaosrack-goda-graph.svg)](docs/chaosrack-goda-graph.svg)

## Lines of Code

Counted with [gocloc](https://github.com/hhatto/gocloc) by `make docs`, without `vendor/`:

```
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                            2528          32544          69294         336773
HTML                           454           1187            746          48677
Markdown                        87           9453           1919          24315
JSON                             9              0              0          10112
JavaScript                      20            291            649           5919
Plain Text                      14            211              0           4359
CSS                              5            100           1099           1067
XML                              1              0              0            447
Makefile                         1             54             75            374
Bourne Shell                    10             40             98            310
Objective-C                      1             20             18            203
GLSL                             6             14             81            173
YAML                             1              0             20            149
BASH                             1              8             25             79
C++                              5              8             11             60
C Header                         3              2              7             40
-------------------------------------------------------------------------------
TOTAL                         3146          43932          74042         433057
-------------------------------------------------------------------------------
```
