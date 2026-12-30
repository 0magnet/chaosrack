//go:build !js || canvasonly

package ffmpeg

import (
	"runtime"
	"strconv"
)

// WebMArgs are the picture's and the sound's encoder for a .webm, VP9 and Opus, at
// quality crf, where lower is better.
func WebMArgs(crf int) (video, sound []string) {
	return []string{"-c:v", "libvpx-vp9", "-crf", strconv.Itoa(crf), "-b:v", "0", "-row-mt", "1", "-pix_fmt", "yuv420p"}, webmSound()
}

func webmSound() []string { return []string{"-c:a", "libopus", "-b:a", "160k"} }

// liveThreadsMost is how many threads encode a live picture. The rest of the machine
// draws it.
const liveThreadsMost = 4

// WebMLiveArgs is WebMArgs for a picture encoded as it is made, at bits a second.
func WebMLiveArgs(bits int) (video, sound []string) {
	threads := max(min(runtime.NumCPU()/2, liveThreadsMost), 1)
	return []string{
		"-c:v", "libvpx-vp9", "-b:v", strconv.Itoa(bits), "-row-mt", "1", "-pix_fmt", "yuv420p",
		"-deadline", "realtime", "-cpu-used", "8", "-lag-in-frames", "0", "-tile-columns", "2", "-threads", strconv.Itoa(threads),
		"-g", "240",
	}, webmSound()
}
