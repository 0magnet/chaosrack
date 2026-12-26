package attractor

// fitOutgrownFactor is how far past the fit of a model at its defaults a link's
// settings may take it before the link is fitted for itself.
const fitOutgrownFactor = 2

// fitOutgrown reports whether a link's figure, which reaches extent, is to be
// fitted for itself, the camera having been fitted to fitExtent with the zoom
// dial at zoom. A turned zoom says the framing is wanted as it is.
func fitOutgrown(extent, fitExtent, zoom float32) bool {
	return zoom == 0 && fitExtent > 0 && extent > fitOutgrownFactor*fitExtent
}
