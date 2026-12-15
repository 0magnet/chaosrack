# Video out

`--video-out` sends the rack's picture out as live video, for OBS, a video
call, or anything else that takes a camera or a stream. It works in
`chaosrack render` and in the native rack (`chaosrack gio start`; the
X11 window and `chaosrack tui` take it too). The page cannot do it: a
browser tab has no way to write a pipe or a device.

## Where it goes

- `-` writes YUV4MPEG2 (y4m, 4:2:0) to standard output, which ffmpeg reads
  as it is: `ffmpeg -i - …`.
- A file is written as y4m too, or as raw RGB, three bytes a pixel, if its
  name ends in `.rgb` or `.raw` (`ffmpeg -f rawvideo -pix_fmt rgb24 -s WxH -r FPS -i file.rgb`).
  A named pipe made with `mkfifo` works the same way.
- `/dev/videoN` writes straight to a V4L2 output device, YUYV, with no
  ffmpeg between. This is for v4l2loopback, and Linux only.

## In chaosrack render

The frames are the render's, `--width` by `--height` at `--fps`, and go to
`--video-out` as well as to `-o`:

    chaosrack render --shader rings.synScene --audio-file song.flac -o rings.mp4 --video-out - | ffplay -i -

With `--video-out` and no `-o`, the render runs until Ctrl+C and draws at
the video's pace, one frame each 1/`--fps` second, so a reader taking it
live gets it in real time. A render of what is playing (`--audio 0`) keeps
the recording's pace.

    chaosrack render --model lorenz --video-out - | ffmpeg -i - -f v4l2 /dev/video10
    chaosrack render --scene pulse.wasm --audio 0 --video-out - | ffmpeg -i - -f v4l2 /dev/video10

## In the native rack

`--video-out` takes the scene as the window shows it, `--video-size`
(1280x720 by default) at `--video-fps` (30). The scene keeps its shape and
is letterboxed into the frame, so hide the panel (the ▤ button) to send
the whole window. A frame the window is slow to draw repeats the last, so
the video keeps its rate.

    chaosrack gio start --video-out - --video-size 1920x1080 | ffmpeg -i - -f v4l2 /dev/video10

## A camera for OBS and video calls

v4l2loopback makes a camera device that programs read like a webcam. On
Arch:

    sudo pacman -S v4l2loopback-dkms
    sudo modprobe v4l2loopback devices=1 video_nr=10 card_label=chaosrack exclusive_caps=1

Then either write to it directly or through ffmpeg:

    chaosrack gio start --video-out /dev/video10
    chaosrack gio start --video-out - | ffmpeg -i - -f v4l2 -pix_fmt yuyv422 /dev/video10

In OBS, add a Video Capture Device and pick chaosrack. `exclusive_caps=1`
makes the device show up as a camera only once something writes to it,
which Chrome and most call apps need.

The pipe into ffmpeg was tested end to end, into a file and into ffplay.
Writing to `/dev/videoN` directly was not: the machine it was written on
has no v4l2loopback. It sets the format with `VIDIOC_S_FMT` and writes a
frame a `write`, which is what v4l2loopback takes, but if it fails, pipe
through ffmpeg instead and please report what it said.
