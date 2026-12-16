# Open Media Transport

`--video-out omt` publishes the rack as an [Open Media Transport](https://github.com/openmediatransport)
(OMT) source on the local network: its picture as VMX1 video and, from the
native rack, its sound as FPA1 audio. OMT is an open alternative to NDI.
OBS (with the OMT plugin), vMix and other OMT receivers find the source by
DNS-SD and take it with no capture device or driver.

`--camera omt:SOURCE` goes the other way and reads an OMT source as the
rack's camera.

Everything is Go. There is no libomt, libvmx, .NET or Avahi under it:
`pkg/vmx` is a port of libvmx, the VMX1 codec, and `pkg/omt` a port of
libomtnet's sender, receiver and discovery. NOTICE credits both.

## Sending

    chaosrack gio start --video-out omt
    chaosrack tui --video-out omt:Stage
    chaosrack mcp --video-out omt
    chaosrack render --model lorenz --width 1280 --height 720 --fps 30 --video-out omt:lorenz

The source is named `HOST (NAME)`, with this machine's name in capitals
as libomtnet makes it, and NAME `chaosrack` unless given. It listens on
the first free TCP port from 6400 to 6600 and is advertised over
multicast DNS as `_omt._tcp`. `--video-size` and `--video-fps` set the
picture, as for the other outputs ([video-out.md](video-out.md)).

A frame is encoded only while a receiver takes video, so an unwatched
source costs nearly nothing. The quality follows what receivers suggest,
the highest of them, and the bitrate adapts as libvmx's does.

The native rack also sends its sound, 48 kHz stereo, whatever the Mixer
puts on the speakers. It plays on this machine's speakers too. With no
sound server it is still made, on a clock of its own, for the receivers.
As on the speakers, there is no sound while nothing is heard, so a
receiver gets audio frames only while something plays. `chaosrack render`
sends the picture only.

## Receiving

    chaosrack gio start --camera omt:127.0.0.1:6400
    chaosrack gio start --camera "omt:OTHERHOST (Camera 1)"

`omt:HOST:PORT` or `omt:omt://HOST:PORT` connects straight to a source.
`omt:MACHINE (Name)` finds it by DNS-SD first, for up to five seconds.
The picture is scaled down to the camera's size, as a file's is
([camera.md](camera.md)).

## Discovery

DNS-SD is done by a small multicast DNS responder and browser in
`pkg/omt` (mdns.go), on 224.0.0.251 port 5353, beside any Avahi or
Bonjour daemon already there. It publishes the source's PTR, SRV, an empty
TXT and the host's IPv4 addresses, as libomtnet's Avahi code does, under
a host name of its own so as not to answer for the machine's. It uses
golang.org/x/net/ipv4 (BSD-3-Clause), which chaosrack already vendored.
A firewall that drops inbound mDNS, such as firewalld's public zone without
the mdns service, hides sources from receivers on other machines; connect
by address then.

`pkg/omt` also has the discovery server and client (libomtnet's
OMTDiscoveryServer, TCP port 6399 by default) for networks without
multicast. chaosrack does not run or use one yet.

## What was verified

The port has been checked against the reference codec, the protocol
document and the C# source only. It has not been tried against OBS, vMix
or libomt itself.

- VMX1. A test harness (`go test -tags vmxref ./pkg/vmx/`, which builds
  libvmx with cgo from a checkout; see pkg/vmx/internal/vmxref) encodes
  the same pictures with libvmx and the port and requires the encoded bytes
  to be identical, and each side's decoding of either side's frames to
  give identical pixels, in UYVY, YUY2, UYVA, BGRA and BGRX, full size and
  preview. It passes for every profile, qualities 0 to 100, both color
  spaces, and sizes from 64x64 to 3840x2160 with widths that are multiples
  of 32 and heights that are not multiples of 16. This was on libvmx's SSE
  path. Its AVX2 path was not run, as the machine had no AVX2.
  At widths that are not a multiple of 32 (UYVY in) or 16 (BGRA in), libvmx
  reads memory it never wrote into the padding columns, so its own output
  differs from run to run there and cannot be compared byte for byte.
- The protocol. Framing, the metadata commands (subscribe, preview, tally,
  suggested quality, sender information), FPA1 audio, the order a receiver
  connects in, and the discovery server's XML follow PROTOCOL.md and,
  where it is silent, libomtnet, cited in the code. Tests run a sender and
  a receiver over loopback, mDNS between a responder and browsers, and the
  discovery server with two clients.
- End to end, `chaosrack render --video-out omt:e2e` was found by name by
  an `omt` receiver over real multicast sockets, in a network namespace,
  and gave 1280x720 frames at the render's pace.

### Speed

The port is about ten times slower than libvmx's SSE path, as Go has no
SIMD here. On an i7-3770K with two threads each, OMT_SQ, the median of
five runs:

| | Go | libvmx (SSE) |
|---|---|---|
| encode 1280x720 | 16.7 ms | 1.48 ms |
| encode 1920x1080 | 37.9 ms | 3.29 ms |
| decode 1280x720 | 8.3 ms | 0.91 ms |
| decode 1920x1080 | 16.6 ms | 2.00 ms |

The sender encodes with every core. With all eight threads of the same
machine a 1920x1080 frame encodes in 19 ms and decodes in 8 ms, so 1080p
at 30 fps fits on a four core machine. `go test -bench . ./pkg/vmx/`
measures another.

## Trying it with OBS or vMix

Run `chaosrack gio start --video-out omt` and in OBS with the OMT plugin
(github.com/openmediatransport) add an OMT Source and pick `HOST
(chaosrack)`, or in vMix add an input, choose OMT and pick the same name.

## Not done

- Receiving audio as the rack's input, and metadata beyond the commands.
- libomtnet's other codecs: the receiver takes VMX1 video and FPA1 audio
  only, which is all libomtnet sends.
- IPv6 addresses in mDNS answers, and the discovery server in chaosrack.
- The browser build. The page cannot open sockets, so `pkg/omt` builds for
  js/wasm but has no mDNS there.
