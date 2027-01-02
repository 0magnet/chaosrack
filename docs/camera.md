# Camera

The rack can read a camera as a picture that changes. **CAM**, on the
Console under Video, turns it on. It is off when the rack starts and is
never turned on by itself, as MIC is not.

## Where the picture comes from

- **On the page**, CAM asks the browser for the camera (`getUserMedia`,
  640 by 480 at 30 frames a second if the camera offers it). A video or picture
  named in the address as
  `?camera=URL`, is shown in its place, a video looping and silent.
  `window.rackcamera("")` lets go of it.
- **The Video bay**, below: whatever it has on is the camera, and CAM is on
  with it.
- **Natively** (`chaosrack gio start`, the X11 window and `chaosrack tui`),
  CAM opens `/dev/video0`, or what `--camera` names:
  - `/dev/videoN`, a V4L2 camera on Linux, read in Go with no library:
    YUYV, or MJPEG if the camera has no YUYV, at 640 by 480 and 30 frames a
    second;
  - a `.y4m` file, read in Go, looping;
  - a picture (PNG, JPEG, WebP, GIF), upright as its EXIF says. AVIF, and WebP
    that moves, need `ffmpeg`;
  - any other video file, through `ffmpeg` if it is installed, looping.
  - `omt:HOST:PORT` or `omt:MACHINE (Name)`, an Open Media Transport
    source on the network ([omt.md](omt.md)).

  `--camera` also turns CAM on as the rack starts:

      chaosrack gio start --camera clip.mp4 --set bg-visual=camera

- **Android** does not read a camera yet. CAM says so and turns off again.
- **The Gio rack in a browser** (`/gio/`) does not read one either. The page
  itself does.

If the camera is refused, missing or busy, CAM turns off again and the
reason shows where the rack shows why its sound is off: the status line on
the page, the error line natively.

## The Video bay

The bay under the Console is a receiver: the Video module, with a monitor and a
tuner, and the Radio beside it, with a dial and a tuner of its own. The two work
apart, so the Radio can play while the monitor shows a test pattern. SOURCE says
where the picture comes from.

- **TV** has public stations from the list of
  [iptv-org](https://github.com/iptv-org/iptv), by COUNTRY and KIND, or by
  name with FIND. The page asks for the list when the band is first chosen, and
  plays each station from where it is. A station that gives no picture within
  8 seconds is passed over, and left out until the page is opened again.
- **FILE** has videos and pictures of your own: press LOAD, or drop files or a folder on
  the page. They stay on this device, and no link names one. Which files play
  is up to the browser.
  FIND also takes the address of a video, of a picture or of an HLS stream (`.m3u8`), which
  plays here, after the videos loaded
  ([audio.md](audio.md#an-address-in-find)). With `chaosrack serve --page-links` it takes
  the page of a video too, as YouTube's.
- **SCREEN** shows a screen, a window or a tab, once SHARE is pressed and the
  browser has asked which.
- **CAM** is the camera, as CAM on the Console turns it on.
- **HOST** has the videos and pictures in a folder of the server's:

      chaosrack serve --videos ~/Videos

  Only a page of this server, in a browser on this machine, can read them:
  nothing else in the folder is listed or served, and links in it are not
  followed. `chaosrack gio start --videos ~/Videos`, the X11 window and
  `chaosrack tui` play them on the native rack, the videos through `ffmpeg`.

The native rack has the same bands, and the same filter on TV. TV needs `ffmpeg`
([audio.md](audio.md#the-native-rack)), and so does SCREEN. There, TUNE chooses the
whole screen or one of the windows and SHARE shows it. Only SHARE does, so neither a
link nor an agent can. It works under X11: Wayland lets no program read the screen
without its portal's video, which `ffmpeg` does not take. A window that changes its size
or closes ends the picture, and SHARE shows it again.

**Still pictures.** A picture on FILE or HOST stands in for a video in everything
under "What reads it", in the effects and on the Video scopes. It stays until TUNE
turns, so a folder of photos can be gone through with the knob. One is read when
TUNE comes to it, never the folder at once.

- PNG, JPEG, WebP and GIF, and AVIF in a browser that decodes it, which the current
  ones do. Of one that moves the first picture is shown. SVG is not taken: it can
  hold script and name other files. HEIC is not either, as most browsers cannot
  read it.
- A photo is turned upright as its EXIF says.
- One longer than 2048 pixels is scaled down to that as it comes in. Every graphics
  card with WebGL 2 takes a texture of that size, and it is more than a stage of
  1920 by 1080 shows. A photo of 24 megapixels then takes 11 MB in place of 96. A
  native rack scales it to 640 by 480, as it does the camera.
- What is transparent is black.
- It has no movement: the source mv is 0, and cx and cy are 0.5. It has no length and
  no sound: POS goes back to 0, and the Radio plays on.
- FEEDBACK and TRAILS go on by the clock, until they have come to rest. That takes 3
  seconds as FEEDBACK opens, and at most 45, with TRAILS all the way up. From then on
  nothing is worked out or sent to the graphics card until a knob or a route turns.
- In a folder with both, a video that ends is followed by the next video.

**What TV leaves out.** A station is on the band if the list has an entry for its
channel. The channels the list marks as adult, by `is_nsfw` or the category `xxx`,
are dropped as the list is read, and so are streams at the same address and
unlisted ones with such a channel's name. No control, link, scene or agent can
bring them back. The switch ALL, off as the rack opens, adds the streams
with no entry and the channels that are for grown-ups though not marked, such as
Adult Swim and Music Box Sexy. No link or scene turns it on. The list is other
people's work, and a channel it does not mark is taken at its word.

**Monitor.** The switch MONITOR turns the screen off and nothing else: what is on
goes on being the camera, for the skin, the models and the Video scopes, and is
heard as before. Links and presets keep it off (`vmn=0`).

**Sound.** What is on is heard where the Radio is, with the Effects on it, and the
models can draw it. The Radio and the Video take turns: the one put on last is
heard. With SOUND off a video plays silently beside the Radio. A tab's sound
comes with it if the browser can silence the tab itself. The sound of a window or
a whole screen is left out, as this page's own would be in it.

**Effects on the picture.** The module Picture, beside the monitor, has
six, each with a knob that turns it on, all off as the rack opens. In their order:
MIRROR folds it into a kaleidoscope, KEY makes one color of it transparent, COLOR
turns its colors and pulls red and blue apart, EDGES leaves its outlines, FEEDBACK
films its own monitor, and TRAILS lets what moves fade behind it. They work on
whatever the camera has, from any band, and everything under "What reads it" gets
what they make. The page runs them on the graphics card, at up to 1280 pixels
across, and a native rack on the CPU at the camera's size. The two do the same
sums (`pkg/videochain`). FEEDBACK and TRAILS go by the picture's own time, so
they stand while it is paused. On a still picture they go by the clock until they
have come to rest. The knobs are on the Mod matrix while their effect
is on. A picture that no page may read goes without them.

FEEDBACK has three more knobs on the module Feedback, in the last bay. FOCUS blurs the
picture that comes back, NEGATIVE lays a blurred negative of it over it, and UP moves it
up. With NEGATIVE near the middle the feedback grows cells, stripes and spirals, which go
on by themselves. No setting of it makes the whole picture flash. In links they are `xff`,
`xfn` and `xfu`.

**A magnet.** The module Magnet, beside it, holds a bar magnet to the tube and is the
last of what is done to the picture. STRENGTH is above 0 with the north pole at the glass,
and at 0 there is none. DISTANCE, TILT, X, Y and TURN say where it is and how it lies, and
a drag on the monitor moves it. `pkg/tubemagnet` sums up what the field of its two poles
does to an electron on its last way to the glass, which has a closed form. The three
beams are thrown nearly alike, but over the dots of the shadow mask, so each color goes
through the others the farther it is thrown. In links they are `xgs`, `xgd`, `xgt`, `xgx`,
`xgy` and `xgr`.

**Levels.** The module Levels, in the last bay too, is the first of the effects: INVERT to
the negative, BRIGHT, CONTRAST, GAMMA, STEPS for how many shades are left, and COLOR for
how strong the colors are. It comes before KEY, which so finds its color in the leveled
picture, and before FEEDBACK, which would be its own negative at every picture if it came
through them. The holes of KEY are left alone. In links they are `xli`, `xlb`, `xlc`,
`xlg`, `xls` and `xlo`.

A route of the Mod matrix can turn INVERT and BRIGHT, and a whole picture that goes back
and forth is flashing light. WCAG 2.3.1 has
[at most three flashes in any second](https://www.w3.org/WAI/WCAG22/Understanding/three-flashes-or-below-threshold.html).
So the levels take at least a sixth of a second from end to end, and go back no sooner
than 0.18 seconds after they last turned. With several routes at once, they wait where a
gray or a strong color would get brighter and darker more than three times in a second.
`videochain.Calm` does this on the page and in a native rack. A hand is followed as it
turns, and a jump takes that sixth of a second.

**Reveal.** The module Reveal, in the last bay as well, makes a picture of two of the video
channels and of where the lines of a model are. The model is drawn as for the porthole,
with how near it is beside its light, so drawing lines costs no more than it did. The rest
is `pkg/reveal`, once as shaders and once for a rack without a GPU, with one clock for
both. What the lines opened is kept and fades, and what is beside them (WIDTH, the iris,
a beat) is worked out on a grid about 240 cells high.
Depth keeps 24 pictures of 480 by 270, which take 12.4 MB while it is on. Glass closes the
gaps between the lines on that grid first, and then bends the picture by the slope of what
is there. A beat opens the lines at most three times a second.
In links the knobs are `rve`, `rvf`, `rvt`, `rva`, `rvw` and `rvs`.

**Broadcast.** The module Broadcast sends the picture as NTSC television and receives
it again, before the effects of Picture. Its knobs are what goes wrong on the way:
SNOW, GHOST and its DELAY, CUTOFF, H HOLD, V HOLD, TINT and COLOR, and DECODER is how
the receiver finds the color. With all at rest nothing is sent. The signal is made as
SMPTE 170M-2004 has it, 910 samples to a line, and `pkg/ntsc` does the same sums in Go
for a native rack and as WebGL 2 passes on the page; `chaosrack uitool videochain`
compares the two. It comes first because everything it does happens before the rack
has the picture: what KEY makes transparent stays so, which no signal could carry,
and the test bars show each fault by itself. Without WebGL 2 the page has neither it
nor the effects. On a slow computer a native rack leaves some of the 29.97 frames a
second out, so that no more than half of its time goes on them. The page at /canvas/
shows a few a second.

**What does not work.** Some stations let no page read their picture (CORS). The
monitor shows it without sound and says so, and the models have no camera. TV
streams are HLS, which Chromium, Brave, Edge and Safari play by themselves and
Firefox does not. On an https page only https stations are there.

## A model as the picture

[A model on another model](models-inside.md) says step by step how to set one up.

MODEL on the Inside module, beside Measure, puts a second model where a station
or a video would be. It is drawn out of sight, 640 by 480, and all that takes the
picture takes it: the monitor, the Video model's plane, the Rutt-Etra, KEY and the
other effects, the Broadcast, BEHIND, SKIN, SRC on video, the shaders, the Video
scopes and the Mod matrix's br, mv, cx and cy. The Video bay's SOURCE on MODEL has the
same models on TUNE.

SIZE, X, Y and Z are the inside model's alone, and are on the Mod matrix. FRAME says
what it is turned against. On rack the thing inside stands still in the room while the
plane or the relief turns round it, and the picture is the thing as seen straight from
the plane's face. On picture it is fixed to the picture and turns with it.

With the Rutt-Etra on the screen, HEIGHT on depth raises its lines by how near each
part of that model stands. THR 0 shows the flat ground round it.

COLOR, beside FRAME in the model's bank, says what the Colors module colors. On model it is
the model inside, as by itself, and the lines show it; on lines it is the lines, by their
own places, as in the links below. In links it is `p.rutt-paints`.

With Video or Rutt-Etra as the model, its bank has SOURCE as well, and KIND and TUNE
where the source uses them. With SOURCE on model a second MODEL cell stands in KIND's
place and picks the model inside. The knobs of this module follow, and then that model's
own. Those have values apart from the rack's knobs of the same model: they turn the
picture only, are at their defaults when another model is chosen, and can be routed from
the Mod matrix. The Rutt-Etra has them on a second page, which the 0 button of either
MODEL cell turns to. The Spectrogram inside shares the rack's knobs of it, since the rack
has one analysis of the sound.

In links the module is `ivm` (the model), `ivs`, `ivf`, `ivx`, `ivy` and `ivz`. A knob of
the model inside is its name in a link after `ip.`, as `ip.r=35` with the Lorenz model
inside.

An embedding is a thin line, so give it more scan lines and a larger size:
[the Takens embedding as a relief](https://chaosrack.magnetosphere.net/#ruttetra&ivm=takens&ivs=250&p.rutt-height=2&p.rutt-paints=1&p.rutt-lines=220&p.rutt-step=10&lw=2&gc=8&ar=0&rot=-20,55,0),
which needs a sound to draw. On bright the same line is a wall of spikes.

The Spectrogram, the Recurrence Plot, the RTA and the Transfer Function are among them as
flat pictures of the rack's sound, which MAP colors by level. The Rutt-Etra makes a
landscape of them, by the level and not by the colors, so it is the same on every MAP:
[the spectrogram as a relief](https://chaosrack.magnetosphere.net/#ruttetra&ivm=spectrogram&p.spect-axis=1&p.rutt-paints=1&p.rutt-lines=200&p.rutt-disp=0.8&gc=8&lw=2&ar=0&rot=-50,0,20)
with its pitch in notes. Time goes across and the newest is at the right. Play a sound for
some seconds first. MIN and MAX of the spectrogram set which levels are flat and which are
the peaks. With AXIS on hertz most of music is in the lowest lines. A thin tone is never
lost between two lines, as each has the loudest level in its part of the picture. With the
picture turned or sized, or with an effect or the magnet on, the lines are lifted by the
brightness of the colors.

### A model on the faces of a cube

With Video Solids as the model and SOURCE on MODEL, FACES says how the model inside lies on
the cube:

- **cams** has [one in the middle of each face](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=1&rot=335,35,0),
  each seen from its own side.
- **wind** has [one that seems to be inside the cube](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=2&rot=335,35,0).
  The faces are drawn again for wherever you look from.
- **held** keeps that picture as it was when the knob came to it. Turn the cube, and it is
  [paint on the faces](https://chaosrack.magnetosphere.net/#videocube&ivm=globe&ar=0&p.faces=4&vce=-25,35,0&rot=335,75,0),
  right from one side only. The Camera module moves the spot it is right from, and shows
  the cube as seen from there.

LAYER on outer has the mouse turn the cube, and on inner the model on it.
[A model on another model](models-inside.md) has all of it step by step, with the other
solids, the camera and the rack's twenty inputs.

## A video on an oscilloscope

The model **Oscilloscope** is one beam on a tube with one phosphor (`pkg/oscilloscope`).
INPUT says what steers it. On `video` it draws the picture line by line, 192 lines of 256
places, and the brightness of the picture is that of the beam. It takes the picture with
all its effects but the magnet's. On `model` the line of the model that the Inside module
has on steers the beam itself, with the beam off between pieces that do not meet. A model
that is a solid or a picture has no line, so its picture is drawn, and the display BEAM
says `no line`. On `sound` left moves the beam sideways and right up, which is the XY
Scope: both are drawn by the same code.

PHOS has the phosphors of Style, INT is the brightness of the beam, FOCUS its sharpness
and GRAT the light of the ten by eight graticule. The magnet throws the beam. There is
one phosphor all over the glass, so it changes no color. The XY Scope in the category
Scope has none of these knobs and is not moved by the magnet. In links they are
`p.oscilloscope-input`, `-phosphor`, `-intensity`, `-focus` and `-graticule`.

A fast beam is as bright here as a slow one, which it is not on a real tube.

## Slow scan

The module Slow scan sends the picture as sound, as radio amateurs send one to each
other, and draws it again from the sound (`pkg/sstv`). SEND is off as the rack opens;
at a mode it takes the picture that is on, with the effects on it, sends it line by
line, and then takes the next. The sound is on the Mixer's SOUNDS column, where the
scopes, the embeddings and the analyzers have it as they have any other.

The receiver has nothing but the rack's signal. It hears its own sender after the
effects (SOURCE at all), so noise is snow, an echo leaves streaks, and the
tape's wobble makes the edges zigzag. Whatever else is in the mix is a fault too. It also
draws the pictures of others: play a recording on this machine, or put a radio beside
the microphone and turn MIC on.

- **RECEIVE** at auto knows the mode by the header each picture begins with (its VIS
  code), or by the line pulses when it joins halfway. `free` goes by its own clock, so
  a sound that is a little fast gives a picture that leans. At a mode it draws all
  that it hears in that mode, music as well.
- **TUNE** has it take the sound for higher or lower than it is, as a radio beside
  the station does.

The modes are Robot 8 to 72, Martin 1 and 2, Scottie 1, 2 and DX, and PD 50 to 180,
with the timings of [Barber's paper](prior-art.md) of 2000. The model **Slow-scan TV**
shows the received picture on a plane. Nothing is worked out while SEND is off,
RECEIVE is at auto and the model is not on. A page in a tab that is not looked at
draws nothing, so it misses what is sent meanwhile. One that stands still for about
half a second loses some of the sound too, and lines of the picture tear.

## Drawn sound

The module Drawn sound plays the picture as a spectrogram, as Evgeny Murzin's ANS plays
its glass plate (`pkg/drawnsound`): left to right is time, low to high is pitch, and
bright is loud. PLAY is off as the rack opens. It plays whatever the Video bay has on,
with the effects on it, and a video as it moves; the line on the PICTURE screen of the
Video scopes is the place it plays. The sound is on the Mixer's SOUNDS column.

- **PLAY** has the place go from left to right, back, there and back, in time with the
  rack's clock, or stay. At `hold` one column sounds on as a chord, and POSITION moves
  through the picture by hand or by a route of the Mod matrix, as the ANS's plate is
  moved.
- **ROWS** at `notes` gives each octave the same height, with the ANS's 72 tones to
  the octave. At `hertz` the rows are as the Spectrogram's, which then draws the
  picture again from the sound.
- **INK** at `dark` plays a drawing on white paper, and **FLOOR** keeps a gray
  background silent.

Every tone is a pure one and glides from one column to the next in about ten
milliseconds. They are all made together by an inverse Fourier transform, up to 792 of them,
and not one by one. A second of sound takes a processor of 2012 about 12 to 16 ms.

## What reads it

The panel calls the picture "video", whichever source it comes from. In links and
in `--set` its value is still `camera`.

- **Video**, in the MODEL selector's Video category, is the picture itself on a
  plane that turns and zooms, at its own shape and in its own colors. What KEY
  makes transparent is seen through. F, beside BEHIND, fills the screen with it.
  The view is framed to a box of 16 to 9 that every picture is fitted into, so
  another picture does not move it. With nothing on it shows a test picture. It
  has nothing to export to STL: it is flat.
- **BEHIND = rutt-etra** draws the Rutt-Etra's lines of it behind the model,
  on their own knobs, which BEHIND's B puts in the bank.
- **BEHIND = video** (Layers module) draws the picture behind the model,
  filling the stage and cut to its shape rather than stretched.
- **Shaders.** `rackCamera` is the camera as a texture, and `rackCameraOn`
  is 1 while there is one. ISF `image` inputs read the camera while CAM is
  on, and the spectrum history while it is off. Synesthesia's `syn_Media`
  and its media functions read the camera, and `_isMediaActive()` is true
  while CAM is on. A Shadertoy channel of kind video or webcam reads it too.
  [shaders.md](shaders.md) lists the uniforms.
- **Rutt-Etra**, in the MODEL selector's Video category, scans the camera
  line by line and pushes each line toward the viewer as far as the picture
  is bright under it, after the Rutt/Etra Scan Processor. LINE is the
  number of lines (4 to 240), DISP how far the brightest point stands out,
  THR the darkness below which a line is left out, and CONT the contrast
  the brightness is read with. SRC on video, in the Colors module, gives
  each point the color of the picture under it. HEIGHT on color lifts each
  point by the place its color has on the ramp instead, so the relief moves
  with the colors, whatever SRC follows. With CAM off it scans a test picture. The lines are a
  wireframe like the globe's, so they turn, persist (PERSIST's model
  position) and export to STL as its do.
- **SKIN = video** (Layers module) wraps the picture round a model that has a
  surface. The globe takes it by longitude and latitude, the torus by its two
  angles, a cube on each face, the Polyhedron and the Chestahedron as if they
  were round. The knots' tube and the One-Sided Surfaces have it as often along
  them as leaves its shape right. A soap film has it from the plane its
  equation is of, which keeps every angle as the film bends. Each face of a 4-D
  Solid is a pane with the picture on it, and what is behind shows between the
  panes; the 120-cell and the 600-cell have one picture round the whole solid.
  A vibrating plate has it whole, and Custom's drawn shapes once across u and
  once up v.
- Models without a surface stay as they are: the Minimal Surfaces and the
  Algebraic Surface are found by their contours and have no coordinates to lay
  a picture on, and Sacred Geometry, the Quasicrystal, the Magnetosphere, the
  flows and the scopes are lines.
- Natively the skin is painted on the CPU, so it shows in the Gio rack, the X11
  window and the terminal alike.
- **SRC = video** (the gradient's source, Layers module) colors any line
  model by the picture: each point takes the picture's color where it lands
  on the screen, the picture cut to the stage as BEHIND's is. With CAM off
  the lines are colored by Z. Rutt-Etra takes the color of the place it
  scanned instead, wherever the line has gone, and of its test picture.

## The camera as a modulation source

The Mod matrix has a VIDEO group of four sources, routed as the sound's are:

- **br**, how bright the picture is;
- **mv**, how much of it changed since the last frame;
- **cx** and **cy**, where it changed, across and up.

They are measured once a frame on a copy of the picture about 64 pixels
across, so they cost little. With CAM off they rest: dark, still, and the
middle.

## Testing without a camera

The native V4L2 path has not been run against a real camera: the machine
it was written on has none. `y4m` files and ffmpeg's test sources stand in
for it:

    ffmpeg -f lavfi -i testsrc2=size=640x480:rate=30 -t 5 -pix_fmt yuv420p test.y4m
    chaosrack gio start --camera test.y4m

A Chromium browser can play the same file as its camera:

    brave --use-fake-device-for-media-stream --use-fake-ui-for-media-stream --use-file-for-fake-video-capture=test.y4m
