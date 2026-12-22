# Streaming to Twitch

[← README](../README.md)

`chaosrack stream` runs `chaosrack serve` and broadcasts the page, picture
and sound, to Twitch or any other RTMP server. Every serve flag works with
it, `--mcp` included, so an agent can play the rack while it is on air.

## Going live

1. Copy the stream key from Twitch's dashboard (Settings, Stream) into a
   file only you can read:

       printf '%s\n' 'live_…' > ~/.config/chaosrack-twitch.key
       chmod 600 ~/.config/chaosrack-twitch.key

   `--key-file` names another file, and `$CHAOSRACK_STREAM_KEY` is used
   instead when it is set. The key is never taken as a flag, and chaosrack
   never prints it: it is cut out of ffmpeg's messages too.

2. Test without going live. Twitch's bandwidth test takes the stream but
   does not show it:

       chaosrack stream --bandwidth-test

   Twitch's Inspector (inspector.twitch.tv) shows what arrives.

3. Go live:

       chaosrack stream --mcp 7400

   Stop it with Ctrl+C.

## How it works

A headless browser of the stream's own opens the page with
`?panel=none&broadcast=…`, so it shows the picture alone. The page records
its picture and its sound with MediaRecorder, as the Record module does, and
sends the WebM to the server over a WebSocket as it is made. ffmpeg reads
it, encodes H.264 and AAC and pushes FLV to the RTMP server.

The page records itself because that needs no display server, no screen
grab and no audio sink, and the browser keeps picture and sound in step in
one file. The browser is muted, so the stream is not heard on this machine
and `--audio` does not record it again.

When the RTMP connection drops, ffmpeg stops and the page starts a new
recording. The server lets it try after 2 s, then 4, 8 and so on up to a
minute, and back to 2 s after a session that lasted a minute. If the
browser dies, or its page has sent nothing for two minutes when it could
have, the browser is started again the same way.

| flag | |
|---|---|
| `--rtmp` | the server, `rtmp://live.twitch.tv/app` unless given; `rtmps://` works too. The key is added after it |
| `--key-file` | the key's file, `~/.config/chaosrack-twitch.key` unless given, mode 600 |
| `--quality` | `720p60` (default) or `1080p30` |
| `--bitrate` | the video's constant bitrate in kbit/s, 6000 unless given |
| `--encoder` | `auto` (default): the first of `vaapi`, `qsv` and `nvenc` that works on this machine, else `x264` |
| `--bandwidth-test` | Twitch's bandwidth test, off the air |
| `--browser` | the Chromium-family browser to run; `$CHROME`, then Brave, Chromium or Chrome |
| `--twitch-chat` | read this channel's chat (below) |
| `--chat-config` | let chat move controls, as this file allows (below) |
| `--chat-server` | another chat server, IRC over a WebSocket, for a rehearsal against one of your own |

The video is H.264 High with a keyframe every 2 s at a constant bitrate,
and the sound AAC at 160 kbit/s, 48 kHz, as Twitch's broadcasting
guidelines ask. The page sends a frame each time it draws one, and frames
are repeated to keep the rate constant: once a minute the server says how
many it repeated, which is how far the page fell short of the frame rate.

VAAPI needs the driver for your GPU, such as `libva-intel-driver` for an
older Intel GPU or `intel-media-driver` for a newer one; `auto` falls back
to x264 without it.

The stream key is in ffmpeg's command line, which other users of this
machine can read in the process list. Do not stream from a shared machine.

While a broadcast is on air, chat and every MCP call go to its page, even when
another page of the rack is opened after it. If the broadcast's page is gone,
they go to the newest page open until it is back.

## Chat

`--twitch-chat CHANNEL` reads the channel's chat with no account, as
Twitch's anonymous login `justinfanNNNNN`, and sends nothing. The MCP tool
`chat_read` gives the recent lines, so an agent playing the rack can answer
the room.

With `--chat-config FILE` chat can also move the controls the file names,
and only those:

```json
{
  "controls": [
    {"name": "rho", "id": "lorenz-rho", "min": 14, "max": 30, "step": 0.5, "vote_seconds": 15, "vote": "average"},
    {"name": "trail", "id": "trail", "min": 200, "max": 4000, "step": 200}
  ],
  "user_seconds": 5,
  "global_per_minute": 30,
  "bits_per_step": 100,
  "bits_steps_most": 10,
  "caption": true,
  "caption_position": "top"
}
```

A command is `!` and a name: `!rho up` and `!rho down` move one step,
`!rho 22` moves one step toward 22. `controls_list` gives the ids.

- `min`, `max` and `step` bound what chat can do, inside the control's own
  range. Only dials can be named.
- `user_seconds` is how long one viewer waits between commands, 5 unless
  given. `global_per_minute` is the most changes chat makes in a minute,
  all viewers together, 30 unless given.
- Bits push further: a cheer moves one more step for every `bits_per_step`
  Bits (100 unless given), up to `bits_steps_most` steps (10). A cheer is
  not held to the viewer's own wait. In a vote, it weighs as many votes.
- `vote_seconds` collects commands for that long from the first one, then
  moves the control once: `average` to the weighted mean of where the
  commands ask for, `majority` to the place asked for most. Without it each
  command moves the control at once.
- `caption` shows each change over the picture for 4 s, as the MCP tool
  `caption_set` does, at `caption_position`: top (default), bottom or middle.
- `prefix` changes the `!`.

`chat_read` gives what chat said, each command with what came of it (set,
voted, or why it was refused), the votes still open with where they lean,
the last change and the whitelist. Pass the answer's `seq` as `since` to
read only what is new.

Channel-point rewards need a login to Twitch's EventSub and are not read.
A reader of them would hand each redemption to the same controller.

## Tested

On this machine (an i7-3770S with Intel HD 4000, no VAAPI driver, so x264),
into a local RTMP server (`ffmpeg -listen 1 -i rtmp://127.0.0.1:19350/live/test`)
with the key `test`, over six minutes: the stream arrived as H.264 High
1280x720 at a constant 60 fps with a keyframe every 2.0 s and 6.0 Mbit/s,
and AAC 48 kHz stereo. It kept pace with the clock, 42.5 s of stream in
42.8 s. A note played every second showed in the picture a median 42 ms
after it was heard. Killing the server stopped the session, the retries
backed off from 2 s, and the stream carried on when the server came back.
Chat commands from a local chat server moved the control and showed their
caption in the stream.

The machine was busy with other work (load 17 to 27 on 8 threads), and the
page drew only 15 to 20 frames a second at 720p and about 11 at 1080p, the
rest repeated. The browser took about 1.5 cores and x264 about 1 to 1.3.
On a quieter machine, or with VAAPI, expect better; the server's
once-a-minute line says how many frames it repeated.

Not tested against Twitch itself, nor with VAAPI, QSV or NVENC.
