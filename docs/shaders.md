# Shaders

The **Shader** model draws a full-screen fragment shader on the GPU, as the
model, behind any other (BEHIND's `shader` position) or on its surface
(SKIN's `shader` position). Every shader is given
the rack's time and the sound, measured once in Go (`pkg/hearing`) so the page
and the Gio window draw it alike.

## Playing one

- **SHDR** picks one of the four the rack carries (plasma, tunnel, scope,
  kaleido) or FILE, the one last loaded.
- **MIX** fades it, **SPD** runs its time from stopped to four times as fast.
- Knobs **A** to **H** are the shader's own controls, in the order it lists
  them, each named on the page when the shader loads. A point takes two
  knobs, a color knob turns its hue, a switch is on past the middle, and a
  long steps through its values. Controls past the eighth keep their
  defaults (`chaosrack shader info` says which). The Gio window's knobs keep
  the letters a to h.

To load a shader:

- drop a `.fs`, `.frag`, `.glsl`, `.isf`, a Shadertoy `.json` export or a
  Synesthesia scene (below) on the page, or on the Gio window on X11 (a page takes a
  `.json` as a key sheet while a scene plays);
- link one: `?shader=https://…/thing.fs`, or `?shader=plasma` for a carried one;
- `chaosrack serve --shader thing.fs` serves it and prints the link;
- `chaosrack gio start --shader thing.fs` opens the Gio window on it, and
  typed in a tab of the window it runs the rack there. `--set id=value`,
  again for more, starts a control where `chaosrack ctl` would set it in a
  page, as `--set mode-select=shader --set shader-pick=2`; the Gio window in
  a browser takes `--set` too;
- in the page's console, `rackshader("https://…/thing.fs")`.

`chaosrack shader info FILE` (or a carried name) lists its controls, which
knob each is on, its passes and buffers, what the importer left out, and,
with `glslangValidator` installed, whether every pass compiles.
`chaosrack shader list` names the carried ones.

A shader that does not compile leaves the last one drawing and shows the
compiler's errors, each at the line of the file it came from, over the page
(on the Gio window's status line).

### Where it draws

It needs WebGL 2 (the page) or GL ES 3 (the Gio window). The rack drawn on
the CPU, in `chaosrack x11`, `chaosrack tui` or a Gio window without GL ES 3,
says so in the pane instead. BEHIND's shader is left out there, and SKIN's
says on the status line that it needs the GPU.

`chaosrack render` draws shaders on the GPU with no window, through an EGL
context with no surface (`pkg/shaderegl`), in the Gio build on Linux
(`go build -tags gio`, which already loads EGL). It needs no display, only
`libEGL.so.1` and a GL ES 3 driver, such as Mesa's. The Shader model,
BEHIND's shader and a scene's shader layers are drawn this way, scripts
and control motions included:

    chaosrack render --shader thing.fs -o thing.png
    chaosrack render --shader trails.synScene --duration 10 -o trails.mp4
    chaosrack render --shader rings.synScene --audio-file song.flac -o rings.mp4
    chaosrack render --engine rack --model lorenz --set bg-visual=shader --shader rings.synScene -o behind.png

`--shader` alone draws the Shader model. Another build, or a machine where
EGL cannot start, says why once and draws the shader black.

### On the model

SKIN's `shader` position wraps the shader round the model's surface as the
video is wrapped: round the sphere by longitude and latitude, the whole
picture on each face of the cube (Nested Cube), and round the torus by its
two angles. [camera.md](camera.md) says how it lies on the other models. It is
the one shader BEHIND and the Shader model draw, on the same knobs, carried
and imported shaders alike (ISF, Shadertoy, Synesthesia scenes). Where
BEHIND draws it too, SKIN wears that frame; on its own it is drawn as a
square, the frame's short side between 256 and 1024 pixels, so a cube's
face is not stretched.

With another model chosen, BEHIND's B button points the bank at the
shader: SHDR, MIX, SPD and the knobs A to H, while BEHIND or SKIN is on
`shader`. They are controls of the rack either way, for `chaosrack ctl`,
MIDI and an agent's `controls_list`.

## The format

A chaosrack shader is a GLSL ES 3.00 fragment shader with an ISF style JSON
header. The header has `"CHAOSRACK": "1"`; the body writes `fragColor` and
reads the uniforms below, which the rack declares (do not write `#version`,
precision lines or the uniforms yourself).

```glsl
/*{
	"CHAOSRACK": "1",
	"TITLE": "Rings",
	"DESCRIPTION": "Rings that ride out on the bass.",
	"CREDIT": "you",
	"INPUTS": [
		{"NAME": "rings", "TYPE": "float", "DEFAULT": 8.0, "MIN": 2.0, "MAX": 24.0}
	]
}*/
void main() {
	vec2 p = (gl_FragCoord.xy - 0.5 * rackResolution) / rackResolution.y;
	float ring = sin(length(p) * rings * 6.2831 - soundBassTime * 4.0);
	fragColor = vec4(vec3(smoothstep(0.6, 1.0, ring) * soundBassLevel), 1.0);
}
```

INPUTS take ISF's types: `float`, `bool`, `long` (with `VALUES` and
`LABELS`), `color`, `point2D` and `event`, each a uniform of its name. PASSES
and PERSISTENT_BUFFERS work as in ISF: a pass with a `TARGET` draws into a
buffer of that name, which later passes and the next frame read as a
`sampler2D`; `PERSISTENT` keeps it from frame to frame, and through a
resize, stretched to the new size; `FLOAT` makes it 16
bit float where the GPU can draw into one, and `WIDTH` and `HEIGHT` take
expressions of `$WIDTH`, `$HEIGHT` and the float inputs, the frame's own size
where left out. `IMG_PIXEL`,
`IMG_NORM_PIXEL`, `IMG_THIS_PIXEL`, `IMG_SIZE` and `isf_FragNormCoord` are
there too.

The four carried shaders are in `pkg/shader/bundled/`, and
`scenes/glowfield` carries one of its own.

## Uniforms

Every shader, of any format, is given these. The last column is what
Synesthesia's SSF calls the same thing, which a Synesthesia scene reads: each
maps to one uniform here or a short expression of one.

| uniform | type | what it is | Synesthesia |
|---|---|---|---|
| `rackTime` | float | seconds since the shader started, times the speed knob | `TIME` |
| `rackTimeDelta` | float | seconds since the last frame | — |
| `rackFrame` | int | frames since the shader started | `FRAMECOUNT` |
| `rackResolution` | vec2 | the pass's size in pixels | `RENDERSIZE` |
| `rackPassIndex` | int | which pass this is, from 0 | `PASSINDEX` |
| `rackDate` | vec4 | year, month (0 to 11), day, seconds into the day | — |
| `rackMouse` | vec4 | Shadertoy's iMouse: the pointer while pressed, in pixels | — |
| `rackSampleRate` | float | the sound's sample rate | — |
| `soundLevel` | float | loudness of the whole sound against its recent peak, 0 to 1 | `syn_Level` |
| `soundHits` | float | jumps toward 1 on a sudden rise of the whole sound and falls quickly | `syn_Hits` |
| `soundPresence` | float | slow, high while the sound has been strong for a few seconds | `syn_Presence` |
| `soundTime` | float | seconds that pass faster the louder the sound, and stop in silence | `syn_Time` |
| `soundBassLevel` | float | level of 30 to 160 Hz | `syn_BassLevel` |
| `soundBassHits` | float | hits of 30 to 160 Hz: a kick | `syn_BassHits` |
| `soundBassPresence` | float | presence of 30 to 160 Hz | `syn_BassPresence` |
| `soundBassTime` | float | a clock driven by 30 to 160 Hz | `syn_BassTime` |
| `soundMidLevel` | float | level of 160 to 840 Hz | `syn_MidLevel` |
| `soundMidHits` | float | hits of 160 to 840 Hz | `syn_MidHits` |
| `soundMidPresence` | float | presence of 160 to 840 Hz | `syn_MidPresence` |
| `soundMidTime` | float | a clock driven by 160 to 840 Hz | `syn_MidTime` |
| `soundMidHighLevel` | float | level of 840 Hz to 4.4 kHz | `syn_MidHighLevel` |
| `soundMidHighHits` | float | hits of 840 Hz to 4.4 kHz: a snare, a voice | `syn_MidHighHits` |
| `soundMidHighPresence` | float | presence of 840 Hz to 4.4 kHz | `syn_MidHighPresence` |
| `soundMidHighTime` | float | a clock driven by 840 Hz to 4.4 kHz | `syn_MidHighTime` |
| `soundHighLevel` | float | level above 4.4 kHz | `syn_HighLevel` |
| `soundHighHits` | float | hits above 4.4 kHz: a hat | `syn_HighHits` |
| `soundHighPresence` | float | presence above 4.4 kHz | `syn_HighPresence` |
| `soundHighTime` | float | a clock driven above 4.4 kHz | `syn_HighTime` |
| `beatTime` | float | beats counted, with the fraction: 1 more each beat | `syn_BeatTime` |
| `beatPhase` | float | how far into the beat, 0 up to 1 | `fract(syn_BeatTime)` |
| `beatBar` | float | how far into a bar of four beats, 0 up to 1 | `fract(syn_BeatTime / 4.0)` |
| `beatTwitch` | float | beats counted, easing from one whole beat to the next just after each beat | `syn_BPMTwitcher` |
| `beatSin` | vec4 | 0 to 1 sines over 1, 2, 4 and 8 beats, 1 on the beat | `syn_BPMSin, syn_BPMSin2, syn_BPMSin4, syn_BPMSin8` |
| `beatTri` | vec4 | 0 to 1 triangles over 1, 2, 4 and 8 beats, 1 on the beat | `syn_BPMTri, syn_BPMTri2, syn_BPMTri4, syn_BPMTri8` |
| `beatBPM` | float | the tempo, 0 until one is found | `syn_BPM` |
| `beatConfidence` | float | how sure the tempo is, 0 to 1 | `syn_BPMConfidence` |
| `beatOn` | float | 1 on a beat, falling quickly to 0 | `syn_OnBeat` |
| `beatToggle` | float | 0 and 1 in turn on each beat, eased | `syn_ToggleOnBeat` |
| `beatRandom` | float | a new random 0 to 1 on each beat, eased | `syn_RandomOnBeat` |
| `soundCurvedTime` | float | like soundTime, much faster as the sound grows louder | `syn_CurvedTime` |
| `soundFade` | float | rises over seconds while there is sound and falls in silence | `syn_FadeInOut` |
| `soundIntensity` | float | builds toward 1 while the sound stays loud and busy, slowly | `syn_Intensity` |
| `soundTexture` | sampler2D | 512 by 2: the spectrum in row 0 (y 0.25), the waveform in row 1 (y 0.75), in red, as Shadertoy's audio | — |
| `soundSpectrum` | sampler2D | 512 by 1: red the raw spectrum, green juiced (log frequency, smoothed, highs lifted), blue smooth, alpha the waveform | `syn_Spectrum` |
| `soundLevelTrail` | sampler2D | 256 by 1, the last 256 frames, newest at x 0: red the level, green bass, blue mid, alpha high | `syn_LevelTrail` |
| `soundHistory` | sampler2D | 256 by 128: the juiced spectrum over the last 128 frames, newest at the top (y 1) | — |
| `rackLastFrame` | sampler2D | the last frame this shader drew, for feedback | `syn_FinalPass` |
| `rackCamera` | sampler2D | the camera while CAM is on ([camera.md](camera.md)), row 0 its bottom; black while it is off | `syn_Media` |
| `rackCameraOn` | float | 1 while CAM shows the camera, 0 while it is off | `syn_MediaType` |

The four bands are the listener's eight grouped in pairs. Each band's level
is measured against its own recent peak, so a quiet band still swings from 0
to 1. `soundSpectrum`'s green is what Synesthesia calls juiced: log
frequency from 30 Hz, smoothed, with the highs lifted so a mix reads level
across. Synesthesia's `syn_Media`, a picture or video the user picks, is the
camera while CAM is on. A scene's coordinate helpers (`_uv`, `_uvc`,
`_mouse` and the rest)
come from `gl_FragCoord`, `rackResolution` and `rackMouse`, as
[Synesthesia scenes](#synesthesia-scenes) shows.

### The mouse

While the shader is the model, a press and drag on it is the shader's
mouse, on the page and in the Gio window: `rackMouse` (Shadertoy's
`iMouse`) follows it, and the shader's first `point2D`, if it is on two
knobs, goes where the pointer is, its range spread across the frame, so its
knobs move with it. Behind another model (BEHIND's `shader`) a drag turns
that model as it always has, and the shader's mouse stays where it was
left. `iMouse.xy` is where the pointer was last while pressed, `zw` where
it was pressed, `z` turning negative once it is let go and `w` positive
only on the frame of the press, as on Shadertoy.

## ISF files

An ISF file (`.fs`) loads as it is. The importer:

- turns GLSL 1.x into ES 3.00: `gl_FragColor` and `gl_FragData[0]` write the
  output, `texture2D`, `texture2DRect`, `texture2DProj` and their `Lod` forms
  become `texture`, `sampler2DRect` becomes `sampler2D`, and `#version` lines
  are dropped;
- gives `TIME`, `TIMEDELTA`, `RENDERSIZE`, `FRAMEINDEX`, `PASSINDEX`, `DATE`
  and `isf_FragNormCoord` (and `vv_FragNormCoord`);
- maps inputs: `audio` to the waveform, a 512 by 1 texture,
  `audioFFT` to `soundSpectrum`, `image` inputs to the camera while CAM is
  on ([camera.md](camera.md)) and to `soundHistory` while it is off, and
  `IMPORTED` images to `soundHistory`, as the rack loads no pictures.
- renames what the shader calls by a name GLSL ES 3.00 takes: its own
  `round`, `texture` or `sign(a, b, c)` (only at the calls with its own
  count of arguments, so the built-in `sign(x)` stays), and an input or a
  variable called `length` or `inverse`, whose uniform is then
  `rack_length`;
- moves a value given to a global from a uniform, which ES 3.00 forbids
  outside a function, to the first line of `main`;
- gives `_NAME_imgRect` and `_NAME_imgSize` for each image, as VDMX does.

- writes the conversions of an int to a float that GLSL 1.20 makes itself
  and ES 3.00 does not, where the text makes them certain: an int literal
  that is a whole operand beside a name only ever declared `float` (`x > 0`
  becomes `x > 0.0`), given to a `float`, or returned from a function that
  returns one, and an `int(…)` compared with such a name;
- runs an ISF vertex shader, the `.vs` beside the file, as a function the
  fragment shader calls first, so its varyings are worked out at each pixel
  rather than at the corners. That is the same for what ISF's vertex
  shaders compute, offsets linear in the position. One that moves the
  corners (`gl_Position`) is drawn flat, as `info` says.

Of the 327 shaders in Vidvox's ISF-Files, 325 compile this way. The other
two use GLSL 1.30's `uint`, mixed with ints in ways only a type checker
could sort out.

A dropped `.fs` brings its `.vs` if both are dropped together; a link
fetches the `.vs` beside it, `chaosrack serve --shader` serves it, and the
Gio window and `info` read it from beside the file. Without it, its
varyings read 0, and `info` says so. Only `gl_FragData[0]` is drawn. ISF 1's
`PERSISTENT_BUFFERS` list and ISF 2's `PERSISTENT` flag both work.

## Shadertoy

A file with a `mainImage(out vec4, in vec2)` and no header is taken as
Shadertoy's. `iTime`, `iTimeDelta`, `iFrame`, `iFrameRate`, `iResolution`,
`iMouse`, `iDate`, `iSampleRate`, `iChannelTime` and `iChannelResolution`
are given. In a single file all four `iChannel`s are the rack's sound as
Shadertoy's audio input: 512 by 2, the spectrum in row 0 and the waveform in
row 1.

Shadertoy's JSON export (the API's `Shader` object, or an array of them)
brings the passes too: Common, Buffer A to D and Image. Buffers are
persistent and float, as on Shadertoy, and each `iChannel` reads what the
export names: a buffer, the music or microphone (the rack's sound), or, for
pictures the rack does not load, the spectrum history. Video and webcam
read the camera while CAM is on and black while it is off. The keyboard,
cube maps and volumes read black. Cube A and Sound passes are not
drawn. `info` lists each of these.

Files written for the VS Code Shadertoy extension load too: its
`#iChannel0 "file://…"` lines are dropped (the channel hears the rack's
sound), a channel it names `"self"` reads the shader's own last frame, and `#include` lines are named as not read, as `info` lists. A
`void main()` writing `gl_FragColor`, Shadertoy's form from before
mainImage, is taken, and so is `texture2D`. Of the extension's 28 demos,
18 compile; the rest use its own additions: includes, the keyboard,
cube maps, volumes and a camera matrix.

## Synesthesia scenes

A Synesthesia scene (SSF) is a folder, usually named `NAME.synScene`,
holding `main.glsl`, `scene.json` and an optional `script.js`. The rack
reads it from the public SSF documentation
(<https://app.synesthesia.live/docs/ssf/ssf.html>), not from the app.

To load one:

- drop the folder, or a `.zip` of it, on the page or, on X11, on the Gio window, or drop its `main.glsl`
  together with `scene.json` (and `script.js`);
- `chaosrack serve --shader NAME.synScene` serves the folder and prints the
  link, which ends in `/main.glsl`; `?shader=https://…/NAME.synScene/`
  fetches `main.glsl` and the files beside it;
- `chaosrack gio start --shader NAME.synScene` (or the `.zip`);
- `chaosrack shader info NAME.synScene` lists the controls, their knobs and
  motions, the passes, the script's uniforms and what is left out.

`scenes/ssf/` holds two of the rack's own: `rings.synScene` (every kind of
control, the spectrum) and `trails.synScene` (a feedback pass and a
`script.js`).

### main.glsl

`renderMain()` is called once a pass, with `PASSINDEX` saying which; the
last pass, the frame, has `PASSINDEX` equal to the number of `PASSES`.
Every `syn_` uniform maps to the rack's own (the table above), and:

| SSF | the rack |
|---|---|
| `TIME`, `FRAMECOUNT`, `RENDERSIZE`, `PASSINDEX` | `rackTime`, `float(rackFrame)`, `rackResolution`, `rackPassIndex` |
| `_xy`, `_uv`, `_uvc` | `gl_FragCoord.xy`, that over `RENDERSIZE`, and centered on 0 with y from -0.5 to 0.5 |
| `_mouse`, `_click`, `_muv`, `_muvc` | `rackMouse` (Shadertoy's iMouse), whether it is pressed, and both in `_uv` and `_uvc` terms |
| `syn_FinalPass` | `rackLastFrame` |
| `syn_Spectrum`, `syn_LevelTrail` | `soundSpectrum`, `soundLevelTrail`; `texture(syn_Spectrum, x)` with a float reads row 0 |
| `syn_BPMSin`…`syn_BPMTri8` | `beatSin` and `beatTri`, one component each |
| `syn_Media`, `syn_MediaType` | `rackCamera` and `rackCameraOn`: the camera while CAM is on, black and 0 while it is off |

Every function of SSF's library (`_rotate`, `_palette`, `_noise`, `_fbm`,
the `_hash` family, `_hsv2rgb`, `_edgeDetect` and the rest) is written
again from its description in `pkg/shader/ssflib.glsl`. Those for the media
read the camera, and `_isMediaActive()` is true while CAM is on. Older
names some scenes still use (`syn_UserImage`, `_loadUserImage`, `_invertImage`, `_exists`) are given
too.

Synesthesia compiles desktop GLSL, which turns an int into a float where
one is wanted; ES 3.00 does not. The importer writes those conversions
(`2` becomes `2.0`, an `int i` beside a float becomes `float(i)`, a
`1.5f` loses its `f`) with a small type pass over the scene: names by
where they are declared, the types of the scene's and SSF's functions'
parameters, and the precedence of the operators around each int.

### Controls

`scene.json`'s `CONTROLS` go on knobs A to H in order, as an ISF file's
inputs do, and are named on the page:

| SSF type | on the rack |
|---|---|
| `slider`, `knob` | a knob from MIN to MAX |
| `toggle` | a switch: on past the middle |
| `bang` | an event: MAX for one frame as the knob passes the middle |
| `xy` | two knobs, x and y |
| `color` | a knob turning the hue of `DEF_COLOR` |
| `dropdown` | a knob stepping through `LABELS`, giving its `VALUES` |

The modifiers work as SSF describes them: `smooth` eases toward the knob,
by `PARAMS` a frame at 60 frames a second; `speed` runs the knob's value
as a rate, so the uniform is its integral over time; `counter` counts the
presses of a bang or a toggle; `bang smooth` gives an envelope that jumps
to 1 and falls back. Controls past the eighth hold their defaults.

`PASSES` become buffers, kept from frame to frame and float unless
`"FLOAT": false`, as ISF's persistent buffers are; `WIDTH` and `HEIGHT`
work. They are read clamped at the edges where SSF repeats them by
default; a scene reading only 0 to 1, as most do, draws the same, and one
that asks for `repeat` or `mirror` gets a notice. `DOUBLE_BUFFER` and
`FILTER` are taken as the rack always draws: double buffered, linear.

### script.js

`script.js` runs once a frame before the frame is drawn, with SSF's API:
`setup()` and `update(dt)`, every `syn_` value, `TIME` and the controls as
globals, `setUniform`, `setControl` and `setControlNormalized`,
`randomize` and `default` (of a control or a `UI_GROUP`), `onChange`,
`onOffToOn`, `onOnToOff`, `whileOn` and `whileOff`, `print` and
`console.log`, and the older `inputs` and `uniforms` objects. A uniform
the script sets is declared from what the script and `main.glsl` show of
it: its count of numbers in `setUniform`, or the widest swizzle of it. A
control the script sets turns its knob.

- On the page the script runs in the browser's own JavaScript, in a Web
  Worker of its own: no DOM, and no `fetch`, `XMLHttpRequest`, `WebSocket`,
  `importScripts` or more workers. Its answers arrive a frame late. One
  that runs for more than 2 seconds is stopped.
- In the Gio window and the native rack it runs in
  [goja](https://github.com/dop251/goja), a JavaScript engine written in
  Go, so it needs no cgo and builds for every release target. A frame that
  takes more than 250 ms stops the script. The js/wasm builds (the page,
  TinyGo's page and the Gio window in a browser) do not carry goja; they
  use the browser's.

What `print` writes goes to the browser's console (the Gio window prints
nothing of it). An error stops the script and is shown over the page, or
on the Gio window's status line; the shader keeps drawing.

### What is not supported

- `syn_Media` is only ever the camera: the rack loads no picture or video
  file for it.
- `IMAGES` read the spectrum history, and `CUBEMAPS` are not loaded, so a
  scene reading one does not compile.
- `#include` of lygia, hg_sdf or the user's library: not read, and named.
- `HARD_TRANSITIONS` and `SMOOTH_TRANSITIONS`: the uniforms hold their first
  values, as the rack hears no song change.
- `textureFinalPass` in a script gives black.
- A function returning a `sampler2D`, which desktop GLSL allows and
  ES 3.00 does not.
- Synesthesia's meta controls (`bank: "meta"`), which are the app's own.

Of 28 public scenes tried (MIT and unlicensed, kept off the repository),
18 compile. Five return a `sampler2D` from a function, four use the old
`_Media_Contrast` helper, which the documentation no longer names, and one
uses `_invertYAxisVideo`.

## Errors

The rack compiles each pass with its own lines numbered as in the file, so
an error says `thing.fs line 12:` rather than a line of the assembled
source. One in the rack's own declarations says `prelude line N:`, usually
a uniform the shader declares again.

## Tests

`pkg/shader` tests the parsers, the translators and the knob mapping, and,
where `glslangValidator` is installed (CI installs `glslang-tools`),
compiles every carried shader and the test samples. `pkg/hearing` tests the
uniforms on made signals: a kick lands in the bass, hats in the highs, a
steady beat gives its tempo.
