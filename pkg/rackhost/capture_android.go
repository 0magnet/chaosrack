//go:build android && cgo

package rackhost

import "github.com/0magnet/chaosrack/pkg/hostaudio"

// hostCapture records the microphone through AAudio when the Mixer's MIC
// switch asks for it (captureMic). Android lets no app hear what others
// play, so any other source is refused, and the rack hears its own sound
// instead (needCapture).
func hostCapture(source string, write func([]float32) error) (func(), error) {
	if source != captureMic {
		return nil, errCaptureNone
	}
	return hostaudio.CaptureStart(sampleRate, write)
}

// hostCaptureApart is nil: there is no capture of the machine to leave the
// rack's own sound out of.
var hostCaptureApart func(source string, write func([]float32) error, apart func(bool)) (func(), error)

// roomFiles reports whether the rack can read a file by its path.
const roomFiles = true
