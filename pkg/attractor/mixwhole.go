package attractor

// MixRepeats reports whether a source pinned at own to a row that reads the
// capture would be on it twice while the capture is the rack's own speakers:
// once by its pin and, a little later, out of the speakers. spk is its gain on
// each speaker, and capture the row's on each side of the capture.
func MixRepeats(own float32, spk, capture [2]float32) bool {
	return own != 0 && (spk[0] != 0 && capture[0] != 0 || spk[1] != 0 && capture[1] != 0)
}
