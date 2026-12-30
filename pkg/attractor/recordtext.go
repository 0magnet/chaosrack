package attractor

import (
	"strconv"
	"strings"
)

// What the Record module's displays say, shared by the page
// (recordmodule_js.go) and a native rack's recorder.

// RecTimecode is secs as the record counter shows it: hh:mm:ss.
func RecTimecode(secs int) string {
	secs = max(secs, 0)
	return pad2(secs/3600) + ":" + pad2((secs/60)%60) + ":" + pad2(secs%60)
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// RecLogLine is the log line a finished take leaves: what it was written as,
// how long it ran, and how big it came out — for a GIF, encoded as the take
// ends, the only moment its size exists.
func RecLogLine(ext string, secs, bytes int) string {
	return strings.ToUpper(ext) + "  " + RecTimecode(secs) + "  " + humanBytes(bytes)
}

// humanBytes is a size a person reads, not a byte count.
func humanBytes(n int) string {
	switch {
	case n >= 1<<20:
		return strconv.Itoa(n/(1<<20)) + "." + strconv.Itoa((n%(1<<20))*10/(1<<20)) + " MB"
	case n >= 1<<10:
		return strconv.Itoa(n/(1<<10)) + " KB"
	default:
		return strconv.Itoa(n) + " B"
	}
}

// RecWAVSecondsMost is how long a take of the sound runs before it ends
// itself: it is held in memory until it is written.
const RecWAVSecondsMost = 300

// A GIF take's frames a second, its most frames and its longest side: a GIF is held in
// memory until it is written.
const (
	RecGIFRate       = 12
	RecGIFFramesMost = 720
	RecGIFSideMost   = 640
)

// RecGIFScale is how much a picture w by h is shrunk for a GIF, 1 at most.
func RecGIFScale(w, h float64) float64 {
	longest := max(w, h)
	if longest <= RecGIFSideMost {
		return 1
	}
	return RecGIFSideMost / longest
}

// RecVideoRate is the most frames a second a WebM take keeps.
const RecVideoRate = 60

// RecBitrate is how many bits a second a video w by h at fps is encoded at: from its
// size, as thin bright lines on black leave a codec nothing to save on. A tenth of a
// bit a pixel, but enough for a small picture and no more than keeps up.
func RecBitrate(w, h float64, fps int) int {
	const (
		bitsPerPixel = 0.10
		least, most  = 8_000_000, 40_000_000
	)
	if w <= 0 || h <= 0 {
		return 12_000_000
	}
	return min(max(int(w*h*float64(fps)*bitsPerPixel), least), most)
}

// RecMonitorFoot is what the monitor says along its foot: the format, the size w by h of
// what is recorded, whether that is a region, and a GIF's frames so far.
func RecMonitorFoot(format string, w, h int, region bool, frames int) string {
	foot := strings.ToUpper(format) + "  " + strconv.Itoa(w) + "×" + strconv.Itoa(h) + "  "
	if region {
		foot += "REGION"
	} else {
		foot += "FULL"
	}
	if frames >= 0 {
		foot += "  " + strconv.Itoa(frames) + "f"
	}
	return foot
}
