# Camera

The rack can read a camera as a picture that changes. **CAM**, on the
Console under Video, turns it on. It is off when the rack starts and is
never turned on by itself, as MIC is not.

## Where the picture comes from

- **On the page**, CAM asks the browser for the camera (`getUserMedia`,
  640 by 480 at 30 frames a second if the camera offers it). A video or a
  picture dropped on the page, or named in the address as `?camera=URL`, is
  played in its place, looping. `window.rackcamera("")` goes back to the
  camera.
- **Natively** (`chaosrack gio start`, the X11 window and `chaosrack tui`),
  CAM opens `/dev/video0`, or what `--camera` names:
  - `/dev/videoN`, a V4L2 camera on Linux, read in Go with no library:
    YUYV, or MJPEG if the camera has no YUYV, at 640 by 480 and 30 frames a
    second;
  - a `.y4m` file, read in Go, looping;
  - a picture (PNG, JPEG, GIF);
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

## What reads it

- **BEHIND = camera** (Layers module) draws the camera behind the model,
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
  THR the darkness below which a line is left out, CONT the contrast the
  brightness is read with, and COL colors the lines by the rack's gradient
  or by the picture. With CAM off it scans a test picture. The lines are a
  wireframe like the globe's, so they turn, persist (PERSIST's model
  position) and export to STL as its do.
- **SKIN = camera** (Layers module) wraps the camera round a solid model:
  the globe by longitude and latitude, the whole picture on each face of
  the cube, the torus by its two angles. Natively the rack paints it on the
  CPU, so it shows in the Gio rack, the X11 window and the terminal alike.
- **SRC = cam** (the gradient's source, Layers module) colors any line
  model by the camera: each point takes the camera's color where it lands
  on the screen, the picture cut to the stage as BEHIND's is. With CAM off
  the lines are colored by Z.

## The camera as a modulation source

The Mod matrix has a CAM group of four sources, routed as the sound's are:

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
