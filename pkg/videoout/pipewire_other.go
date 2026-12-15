//go:build !linux || android || !cgo || !pipewire

package videoout

import "errors"

func pipewireOpen(string, int, int, int) (frameSink, error) {
	return nil, errors.New("this chaosrack was built without PipeWire: build it with -tags pipewire and cgo on Linux (docs/video-out.md), or give --video-out - and pipe it to ffmpeg")
}
