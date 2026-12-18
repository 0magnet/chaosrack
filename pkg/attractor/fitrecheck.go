package attractor

// fitOutgrownFactor is how far past its fit a figure reaches before it is
// fitted again. Well past 1, so a figure that only breathes never moves the
// camera.
const fitOutgrownFactor = 2

// fitOutgrown reports whether a figure that now reaches extent should be
// fitted again, the camera having been fitted to fitExtent with the zoom
// dial at zoom. A turned zoom says the framing is wanted as it is, and a fit
// to nothing (0) is a camera not fitted yet, which is not this check's to do.
func fitOutgrown(extent, fitExtent, zoom float32) bool { //nolint:unused // only the js build draws, so the native one never calls it
	return zoom == 0 && fitExtent > 0 && extent > fitOutgrownFactor*fitExtent
}
