# Sources of sound

[← README](../README.md)

| source | |
|---|---|
| microphone | the default without `--audio`; `getUserMedia`, read once a frame |
| generators | synthesized in the page, no buffer |
| system audio | `chaosrack serve --audio`: the PulseAudio/PipeWire monitor (WASAPI loopback on Windows, ScreenCaptureKit on macOS, both untested), as float32 over WebSocket, or WebTransport datagrams (`?audio=wt`) on lossy links |
| a stream | `?audio=<url>`: a station's stream or any audio URL, played and drawn; the URL must allow other sites to read it (CORS), or `chaosrack serve --stream <url>` relays it at `/stream` (`?audio=/stream`) |
| a radio station | the Radio module, the right half of the receiver under the Console, beside the Video: stations from the [Radio Browser](https://www.radio-browser.info) directory by country, state, name or genre, played into the rack in place of the microphone. Most stations allow it; one that does not says so. HLS stations are offered where the browser plays HLS itself (Chromium, Safari), not in Firefox. `chaosrack serve` relays the directory at `/radiobrowser`, waiting out its busy spells and keeping answers; a static copy of the page asks it directly. The station on air is in the link (`#…&station=<id>`), so a link opens on it |
| an address | paste the address of a sound or a stream into the Radio's FIND and press Enter ([below](#an-address-in-find)) |
| a SoundCloud, Bandcamp or YouTube page | the same, on the page of `chaosrack serve --page-links` ([below](#the-page-of-a-track-or-a-video)) |
| songs of your own | the Radio's FILE band: press LOAD, or drop songs or a folder on the page, and they stand on the dial in place of stations. They stay on this device, no link names one, and the page has to be given them again on its next visit. `chaosrack serve --music <folder>` has that folder's songs on the dial on every visit. Give `--music` again for more folders: the dial has them one after another, by name. A folder that is not there, as on a drive not plugged in, is looked for again each time the page is loaded. Shuffle, under Loop, plays the songs in a random order without end. Only a page of this server, in a browser on this machine, can read them; other files in the folder, hidden ones and links are never served. What plays depends on the browser: MP3, AAC, FLAC, Ogg and WAV do nearly everywhere. On a native rack, `chaosrack tui --music <folder>`: WAV plays by itself, other kinds need ffmpeg installed, and the dial says so when it is missing |
| a video, a TV station or a shared tab | the Video module, the left half of the same bay: what is on its monitor is heard where the Radio is, one of the two at a time ([camera.md](camera.md#the-video-bay)) |

`?models=audio` makes it an audio rack: the model knobs offer only the eleven
models drawn from sound (Audio, Embeddings, the Shader and the XY scope), it starts on
the spectrogram, and only the modules they use stay: the model bank, how the
picture is drawn, the Console, Record, Presets, Loudness and Features.
`chaosrack serve --stream <url>` prints a link to it, playing the stream.

## An address in FIND

The Radio's FIND takes the address of a sound or of a stream as well as a
name, and the FIND of the [Video](camera.md#the-video-bay) that of a video, a picture or an
HLS stream (`.m3u8`). It has to begin with `http://` or `https://`, or at least
look like an address, as `example.com/live` does. What looks like one is never
sent to the station directory, a half typed one included.

The Radio plays it as a station. It stands on the dial by itself, MEM stores it on
a preset, and the link carries it (`#…&radio=<url>`). An address with a user name
or a password in it is not played and is never in a link. A linked address waits on
the dial until POWER is pressed, as whoever made the link chose it. A file has a
length, so POS and LOOP work on it and it goes off at its end.

The browser reads the address from its own site first. Many sites let no other
page read what they have (CORS). Then the page of `chaosrack serve` gets it
through its server, at `/relay`:

- Only a page of this server, in a browser on this machine, can ask for it.
- It reads `http` and `https` addresses, sends the site no cookies, no password
  and no page's address, and follows it on at most five times.
- It never connects to this machine itself or to link-local addresses,
  whatever name or redirect leads there. Other machines on the network are allowed.
- It answers with sound, video, pictures (PNG, JPEG, WebP, GIF and AVIF, not SVG) and
  HLS playlists and nothing else. The parts of a
  playlist come through it too. An encrypted stream does not.
- It does not use a proxy set in the environment.

A copy of the page on another site has no relay, and says so when an address
cannot be read. A playlist (`.m3u`, `.pls`) does not play, but the addresses inside it
do.

The native rack takes the same addresses, playlists too, under the same rules, and plays
them through ffmpeg ([below](#the-native-rack)).

### The page of a track or a video

The page of a sound is not the sound, so the address of a SoundCloud, a Bandcamp or
a YouTube page does not play by itself. With [yt-dlp](https://github.com/yt-dlp/yt-dlp)
installed, start the server with

    chaosrack serve --page-links

and FIND takes such addresses too: the Radio's plays the sound, the Video's the
video with its sound. POS, LOOP and MEM work as with a file, and the link carries the
address of the page. The tracks of an album or a set stand on the Radio's dial in
their order and play one after another, up to 100 of them. Finding what is on
a page takes a few seconds.

- It is off unless asked for, and then for a page on this machine alone, as the
  relay is.
- It is played and not saved. yt-dlp only says where the sound is, and the relay
  above fetches it, under the same rules.
- yt-dlp runs without its own settings file, and is asked only about sites it knows.
- What is copy protected or wants a login does not play, as Spotify's does not.
  The status line says why.
- Sites change often. When one stops working, a newer yt-dlp is the first thing to
  try. What it said is in the server's terminal. A site's terms may have something
  to say about playing it elsewhere.
- YouTube's videos come as HLS with the sound apart, up to 720 lines, and need a browser
  that plays HLS (Chromium, Brave, Edge, Safari). SoundCloud's sounds do too.

Without yt-dlp there is SHARE on the Video: play the page in another tab and share that
tab with its sound.

## The native rack

The rack of `chaosrack gio start`, `x11 start` and `tui` plays stations, TV and
addresses through [ffmpeg](https://ffmpeg.org), which has to be installed (the package
`ffmpeg` of most systems). Without it the status lines of the Radio and the Video say
so. WAV songs play without it.

- MP3, AAC, Ogg, Opus and FLAC streams, HLS, and the playlists that stations hand out
  (`.m3u`, `.pls`). The title a station sends is on the line under its status.
- The rack makes every request itself, under the rules of the relay above, and gives
  ffmpeg one address of its own on this machine. ffmpeg may read nothing else, no
  file either.
- A station that drops out is asked again, at most once a minute.
- TV is at most 640 by 480 and has the filter of the page: what the list
  marks as adult is out whatever ALL says ([camera.md](camera.md#the-video-bay)).
- `--page-links` has FIND play web pages, as it does for `chaosrack serve`.
- LOAD opens the desktop's own file chooser, through xdg-desktop-portal on Linux. Where
  there is none, `--music` and `--videos` name folders. On X11, files and folders dropped
  on the Gio window load as ones dropped on the page do. A file is known by its ending there.

A rack that draws its own panel in a browser (`/canvas/`, `/gio/`) has no ffmpeg. Its
dial shows the stations and says that they play on the page.

## The page's own sound

What a page plays goes out of the speakers with everything else, so a
recording of the speakers has it too, a tenth of a second late. With
`chaosrack serve --audio` on PulseAudio or PipeWire the server leaves out what
the page itself plays and sends the rest, and the page adds its own sound as it
makes it. Nothing is counted twice. The native rack does the same with its own
sound.

The server records each program that plays by itself and adds them up, all but
the page's. To the sound server the pages of a browser look alike: one name and
one process for all. The server finds the page's among them by time. The page
says when it starts or stops its audio, and the stream that starts or stops
just then is its own. A page's audio starts at the first click or key.

If two start at the same moment, or the server was started after the page, it
cannot tell. Then everything is sent and ECHO in the Mixer reads `ECHO?` until
it is settled, in one of two ways:

- While the page sounds, it sends the server a short print of what it plays, a
  sixth of a second. The server looks for it in each of the browser's streams.
  The one that has it twice in a row is the page's, some two seconds after
  the first. Nothing is stopped for it. A sound with nothing below 2 kHz in it
  cannot be found so, nor one that two tabs play alike.
- Once the page has been silent for a second it stops its audio for 60 ms, up to
  eight times, waiting longer after each, and from the fourth on for a quarter
  of a second. Nothing is stopped while it sounds or records.

A program that is paused is recorded from when it goes on. The server's log says
what is sent whenever that changes: all but which stream, or everything and why.

To have everything, always: ECHO on in the Mixer, `?own=keep` in the address,
or `--audio-all` for every page of a server. The default is to leave the page's
own sound out, because your notes are then drawn as you press them even while
music plays. Without it they are only when nothing else does.

A page on another machine plays into other speakers, so there is nothing to
leave out. On Windows and macOS everything is sent. Several tabs at one server
each get everything but their own. A muted tab has no stream to leave out, and
its notes are drawn all the same.

## Effects on what is heard

The [Effects bay](modules/effects.md) changes the sound of the page itself, with
nothing to set up on the machine: the radio, the Keys, the Drums, the Matrix,
the Looper, a scene, or everything at once. What is heard is changed, and the
models draw the changed sound. With no effect up the bay does nothing.

Beside the wobbulator, the drive and fold, the vowel, the echo and the reverb
there are a filter sweep, a phaser and a flanger, a bit crusher, a frequency
shifter and a stutter, a freeze, grains and a tape, a vocoder that speaks with
the Keys, strings tuned to the chord held, a pitch shifter with a harmony, and
the running model itself, whose signal the sound is multiplied by. Each has its
own knob that turns it on, and off at the end of its travel.

The captured sound of the machine is drawn and not played, since it is playing
already. It is heard through the effects in two cases:

- `chaosrack serve --wobbulate`, or SOURCE on `system`, sends the machine's
  sound to an output nobody hears, and the page plays it back
  ([fvf.md](fvf.md)). Only a page on the same machine does.
- `?hear=mic` in the address plays the microphone while it is the input. Wear
  headphones, or the microphone hears the speakers and howls.

SOUNDS in the Mixer (its speaker pins) is how loud either is.

## How late the picture is

From the press of a key, or from a sound leaving the sound server, to the first
frame of the XY scope that shows it. Medians in ms, each the middle one of two to five runs
of some 20 sounds, in headless Brave on one laptop (load 5 to 29).

| | before | now |
|---|---|---|
| Keys | 45 | 26 |
| Keys while other music plays (`--audio`) | 94 | 56 |
| the numpad drums | 50 | 31 |
| MIDI in, a message made in the page | 53 | 29 |
| another program, over WebSocket | 51 | 41 |
| another program, over WebTransport | 59 | 37 |
| a microphone's stream, from where the page gets it | 15 to 34 | 17 |

A frame lasts 17 ms at 60 a second, and one is always spent on putting the
picture on the screen. You hear the same key after about 44 ms, so your own
notes are now drawn before you hear them, never by more than 40 ms: a picture
less than 45 ms ahead of its sound is not noticed (ITU-R BT.1359-1).

The server sends the sound in pieces of 11 ms, where it was 50, and those reach
the page 10 ms after they sound instead of 31.

A model that measures pitch or level needs some sound to measure, and that is
its own delay: the lower the note, the longer.

`?audio=mic` and `?audio=ws` force a source. The wire format and the
spectrogram engine are [audioprism-go](https://github.com/0magnet/audioprism-go)'s.

