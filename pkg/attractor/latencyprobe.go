package attractor

// The latency probe's arithmetic (latencyprobe_js.go runs it in the page):
// a generator plays the polarity pulse, and each display that draws the
// rack's audio says where in the samples it drew this frame the newest
// pulse peaks.

// ClickNewest is how many samples before x's last one the newest whole
// pulse in x peaks, or -1 when x holds none. A pulse cut by either end of x
// is not whole and is passed over, since its peak may be outside x.
func ClickNewest(x []float32) int {
	var top float32
	for _, v := range x {
		top = max(top, v)
	}
	if top < clickFloor {
		return -1
	}
	th := top * clickThreshold
	k := len(x) - 1
	for k >= 0 && x[k] > th {
		k--
	}
	for k >= 0 && x[k] <= th {
		k--
	}
	if k < 0 {
		return -1
	}
	peak := k
	for k >= 0 && x[k] > th {
		if x[k] > x[peak] {
			peak = k
		}
		k--
	}
	if k < 0 {
		return -1
	}
	return len(x) - 1 - peak
}

// What a pulse is: at least clickFloor high, and the samples above
// clickThreshold of the window's highest.
const (
	clickFloor     = 0.02
	clickThreshold = 0.6
)
