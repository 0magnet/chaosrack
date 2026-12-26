# chaosrack

Chaosrack draws sound and plays shapes.
It is a rack of 44 instruments and **126 models** to look at, listen to and turn by hand, and it runs in your web browser.

<p align="center">
<a href="https://chaosrack.magnetosphere.net/"><img src="https://chaosrack.magnetosphere.net/docs/img/model/takens.gif" width="420" alt="Chords played one after another, each drawn as a moving figure by its own sound"></a>
</p>

One note is a ring.
Two notes make a knot, and each chord makes its own.
The picture is the sound itself, drawn by the [Takens model](docs/models/embeddings.md#takens-embedding).

**[Open it now](https://chaosrack.magnetosphere.net/)**. There is nothing to install.

Give it some music, and it can draw the same sound sixteen ways at once: [a grid of sixteen embeddings](https://chaosrack.magnetosphere.net/#takens&vw=4&cs=A:win:85,tau:218;B:.m:polar,win:140,drive:3,.gs:4,.gc:4,.ps:0.15;C:win:18,tau:120,smooth:12,.ps:0.3;D:win:200,tau:300,.gs:12,.ps:0.1;E:win:60,tau:40,smooth:10,.rf:2;F:.m:stereo,axes:0,gain:26,win:60,.gs:13,.gc:4;G:win:120,tau:480,.gs:12,.rf:1.5;H:.m:polar,win:40,map:3,.gs:4,.gc:4,.ps:0.5;I:.m:polar,win:85,drive:8,.gs:12,.gc:4;J:win:85,tau:150,dim:5,axes:5,.ps:0.6;K:.m:stereo,axes:2,gain:26,win:120,.gs:4,.gc:4;L:win:35,tau:260,smooth:10,.gs:6,.ps:0.2;M:win:300,tau:218,.gs:4,.rf:3;N:win:50,tau:360,dim:5,axes:8,.gs:12,.ps:0.7;O:win:85,tau:90,chan:4,gain:38,.ps:0.4;P:.m:polar,win:220,map:2,drive:2,.gs:12,.gc:4,.ps:0.3&gs=4&gc=4&vt=0&pt=1&ar=0&rot=35.5,22.9,0&p.win=85&p.tau=218&p.gain=15), each cell with settings of its own. Click a cell to turn the knobs for that one alone, and set FOCUS back to all to clear the box around it.

## Try this first

Each picture opens the page doing what the line under it says.
Three of them can make sound. They stay silent until you click or press a key.

<table>
<tr>
<td width="50%" valign="top"><a href="https://chaosrack.magnetosphere.net/?panel=hidden#takens&amp;op=1&amp;yz=tri&amp;mx=rl.cl:0,rr.cr:0,rl.ky,rr.ky,ma.ky,mb.ky"><img src="https://chaosrack.magnetosphere.net/docs/img/model/takens.gif" alt="A chord drawn as a moving figure by its own sound"></a><br><b>Sound as a shape.</b> Hold down one of the keys from Z to M and see its ring. Then hold two or three.</td>
<td width="50%" valign="top"><a href="https://chaosrack.magnetosphere.net/?panel=hidden#soundtube&amp;op=1&amp;ar=0&amp;rot=20,-45,0&amp;yz=tri&amp;ytn=1&amp;ysp=1&amp;mx=rl.cl:0,rr.cr:0,rl.ky,rr.ky,ma.ky,mb.ky"><img src="docs/img/front/chord.jpg" alt="A chord drawn as a tube in many colors"></a><br><b>A chord you can see.</b> Hold down the keys Z, C and B. The three notes are tuned exactly, so their knot stands still.</td>
</tr>
<tr>
<td width="50%" valign="top"><a href="https://chaosrack.magnetosphere.net/?panel=hidden#polyhedron&amp;op=1&amp;p.p=4&amp;ar=1&amp;lw=4&amp;yz=outline"><img src="docs/img/front/cube.jpg" alt="A cube of colored lines"></a><br><b>A cube you can hear.</b> Hold down Z and drag the cube. Its edges are the sound, so the tone changes as it turns.</td>
<td width="50%" valign="top"><a href="https://chaosrack.magnetosphere.net/?panel=hidden#lorenz&amp;op=1&amp;ar=0&amp;lw=3&amp;sp=-0.7&amp;tr=10000&amp;rot=0,-90,0&amp;z=-5&amp;p.hold=0.15"><img src="docs/img/front/lorenz.jpg" alt="The Lorenz flow, caught on one loop"></a><br><b>Chaos, tamed.</b> The Lorenz flow never repeats by itself. Watch tiny pushes settle it into one loop and hold it there.</td>
</tr>
<tr>
<td width="50%" valign="top"><a href="https://chaosrack.magnetosphere.net/?panel=hidden#padic&amp;op=1&amp;ar=1&amp;lw=2"><img src="docs/img/front/number-tree.jpg" alt="A tree with whole numbers on its branches"></a><br><b>A tree of numbers.</b> Whole numbers sit close together when they share many factors of 2. Drag to walk around it.</td>
<td width="50%" valign="top"><a href="https://chaosrack.magnetosphere.net/?panel=hidden#algebraic&amp;op=1&amp;vw=3&amp;wp=1&amp;ar=1&amp;gc=4&amp;lw=2"><img src="docs/img/front/grid.jpg" alt="Nine versions of one surface, each at another value of one number"></a><br><b>One shape, nine ways.</b> Only one number differs from picture to picture. Drag one and they all turn.</td>
</tr>
</table>

Z, C and B are keys of a computer keyboard.

In these the knobs are out of sight.
Move the pointer to the bottom left corner and press **▤** to bring them in.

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

## Three versions

[![The Lorenz attractor above a panel of knobs](docs/img/hero.jpg)](https://chaosrack.magnetosphere.net/#lorenz)

- **The page** is the one in the picture, with everything in it. [Open it](https://chaosrack.magnetosphere.net/#lorenz), or the [smaller TinyGo build](https://chaosrack.magnetosphere.net/tinygo/) of it.
- **The desktop window** runs without a browser. On Linux type `chaosrack x11 start`, or use [the Gio build](docs/native-window.md) and type `chaosrack gio start`. The Android app is this one. You can [see it in a browser](https://chaosrack.magnetosphere.net/gio/) too.
- **The canvas version** draws the whole rack as one picture. [Open it](https://chaosrack.magnetosphere.net/canvas/), or read [what it is for](docs/canvas-only.md).

All three come from the same Go code. The program also [draws pictures and videos](docs/recording.md) from the command line.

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
- <a name="fvf--harmonic-wobbulator"></a>[The FVF Harmonic Wobbulator](docs/fvf.md), a machine from 1984, now an effect on the rack's own sound.

**Run it and change it**

- <a name="compile-the-page-yourself"></a><a name="--audio-on-windows-and-macos"></a><a name="the-live-demo-with-this-machines-audio"></a>[Install and run](docs/install.md) lists every flag. It also covers sound on Windows and macOS, and compiling the page yourself.
- <a name="remote-access"></a>[Remote access](docs/remote-access.md) puts a shell and your files in the page. Both are off until you ask for them.
- [Let an AI agent play it](docs/mcp.md), and [desk windows in the page](docs/desk.md).
- <a name="physical-dimensions"></a><a name="solid-models-stl"></a>[Sizes in millimeters](docs/dimensions.md), and the rack as solid models.
- <a name="build"></a><a name="the-wasm-and-the-host-binary"></a><a name="layout"></a><a name="testing--tooling"></a><a name="dependency-graph"></a>[Build it and test it](docs/developing.md).
- <a name="related--prior-art"></a>[Related work](docs/prior-art.md), and [a table that compares chaosrack with other software](https://chaosrack.magnetosphere.net/docs/compare.html).

Chaosrack is a homage to the analog computers at [glensstuff.com](https://glensstuff.com).
