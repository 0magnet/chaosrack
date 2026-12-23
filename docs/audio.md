# Sources of sound

[← README](../README.md)

| source | |
|---|---|
| microphone | the default without `--audio`; `getUserMedia`, 1024-frame buffers (21 ms at 48 kHz) |
| generators | synthesized in the page, no buffer |
| system audio | `chaosrack serve --audio`: the PulseAudio/PipeWire monitor (WASAPI loopback on Windows, ScreenCaptureKit on macOS, both untested), as float32 over WebSocket, or WebTransport datagrams (`?audio=wt`) on lossy links |
| a stream | `?audio=<url>`: a station's stream or any audio URL, played and drawn; the URL must allow other sites to read it (CORS), or `chaosrack serve --stream <url>` relays it at `/stream` (`?audio=/stream`) |
| a radio station | the Radio module, a bay of its own: stations from the [Radio Browser](https://www.radio-browser.info) directory by country, state, name or genre, played into the rack in place of the microphone. Most stations allow it; one that does not says so. HLS stations are offered where the browser plays HLS itself (Chromium, Safari), not in Firefox. `chaosrack serve` relays the directory at `/radiobrowser`, waiting out its busy spells and keeping answers; a static copy of the page asks it directly. The station on air is in the link (`#…&station=<id>`), so a link opens on it |

`?models=audio` makes it an audio rack: the model knobs offer only the twelve
models drawn from sound (Audio, Embeddings, the Shader and the XY scope), it starts on
the spectrogram, and only the modules they use stay: the model bank, how the
picture is drawn, the Console, Record, Presets, Loudness and Features.
`chaosrack serve --stream <url>` prints a link to it, playing the stream.

`?audio=mic` and `?audio=ws` force a source. The wire format and the
spectrogram engine are [audioprism-go](https://github.com/0magnet/audioprism-go)'s.

