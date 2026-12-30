# Recording, rendering and sending the picture out

[← README](../README.md)

The **Record** module records the scene as **WebM**, a video with the sound the
speakers play, or as **GIF**, encoded in Go; the whole scene or a region dragged
on it; and saves a single frame as a still, or the sound alone as a WAV file.
Video bitrate is ~0.10 bits per pixel per frame, at least 8 Mbps.

The page's video comes from the browser (`MediaRecorder`). A native rack's comes
from ffmpeg, which has to be installed. Without it the status line says so, and
GIF still works. The rack feeds ffmpeg the pictures and the sound with their times,
so a picture the encoder has no time for is left out and the sound stays in step.
The video has the size of the scene as the take starts, up to 30 pictures a second,
and fits the scene into that if the window changes size. Files go in the directory
the rack was started in, or the one `--recordings` names, and never over another
file. A take ends with the window or the rack's power, and is saved. If ffmpeg
ends early, what it had written is kept. With no sound server the video is silent.

A link with `?panel=none` shows the picture alone, with no panel, button or
switch on the page, for a stream overlay, a screen capture or a projector.
`?panel=hidden` hides the rack behind the ▤ button instead.

`chaosrack render --alpha` writes a `.mov` or `.mkv` as ProRes 4444 with the
black background as transparency, for layering in VJ software.

`chaosrack render --scene loop.wasm` draws a scene, a Go program compiled to
wasm that picks the models, turns their controls and fades between them over
time, with one rack per layer. A scene hears the beat, the hits and the bands
of the sound it is fed, can carry its own music as a recording or as a
synthesizer and a score, and offers knobs to whoever plays it. When its
model changes it can dissolve, fade through a color, zoom through, wipe,
reveal through one of sixteen mask shapes, pixelate, ripple, glitch, slit
scan or morph its parameters, drawn alike in a render and live. A mask on
a layer holds a split screen.
`chaosrack serve --scene loop.wasm` plays one live in the page, and several
`--scene`, in render or live, make a set, each crossfading into the next by
any of those transitions. The page's key editor
keyframes a scene's controls against its music, for `render --keys`.
`chaosrack scene export loop.wasm -o loop` writes a folder that plays a
scene, or a playlist of them, full window with its sound and no panel,
from any static file server with no chaosrack behind it.
[scenes.md](scenes.md) tells how to write one, and `scenes/` holds
eighteen examples, among them `first-light` and `parameter-space`, two
loops with their own music.

The **Shader** model draws a full-screen GLSL fragment shader on the GPU,
moved by the sound as Synesthesia measures it: four bands each with a
level, hits, presence and a clock, the beat counted, and the spectrum and
waveform as textures. It reads the rack's own shaders, ISF files and
Shadertoy's, and draws one as the model or behind any other (BEHIND's
shader), and plays Synesthesia scenes (below). Drop a `.fs`, `.glsl`,
`.frag` or Shadertoy `.json` on the page, link one with `?shader=URL`, or
start with `chaosrack serve --shader FILE`
or `chaosrack gio start --shader FILE`. `chaosrack shader info FILE` lists
what a shader takes and what the importer left out.
[shaders.md](shaders.md) has the format and every uniform.
`chaosrack render --shader FILE` draws one to a picture or a video, on the
GPU with no window, in the Gio build on Linux.

`--video-out` sends the picture out as live video while it is drawn, from
`chaosrack render` or the native rack: y4m on a pipe for ffmpeg or OBS, or
straight to a v4l2loopback camera or as a PipeWire video source on Linux,
or as an Open Media Transport source with the rack's sound
([omt.md](omt.md)).
The page cannot.
[video-out.md](video-out.md) has the setup.

`--osc` plays the native rack over Open Sound Control, and sends what it hears
and sees: [osc.md](osc.md).

The Player plays MIDI files, channel 10 on the Drums and the rest on the
Keys, and the numeric keypad plays the Drums: [midi.md](midi.md).

`chaosrack mcp` lets an AI agent play the rack over the Model Context Protocol:
[mcp.md](mcp.md).

`chaosrack stream` broadcasts the page, picture and sound, to Twitch or
another RTMP server, while it serves the page and MCP as `serve` does.
`--twitch-chat` reads the channel's chat with no account, and
`--chat-config` lets chat move the controls a file allows, with rate
limits, votes and Bits. The key comes from a file or the environment,
never a flag. [stream.md](stream.md) has the setup.

