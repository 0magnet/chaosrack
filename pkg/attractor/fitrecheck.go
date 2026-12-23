package attractor

// fitOutgrownFactor is how far past its fit a figure reaches before it is
// fitted again. Well past 1, so a figure that only breathes never moves the
// camera.
const fitOutgrownFactor = 2

// fitOutgrown reports whether a figure that now reaches extent should be
// fitted again, the camera having been fitted to fitExtent with the zoom
// dial at zoom. A turned zoom says the framing is wanted as it is, and a fit
// to nothing (0) is a camera not fitted yet, which is not this check's to do.
func fitOutgrown(extent, fitExtent, zoom float32) bool {
	return zoom == 0 && fitExtent > 0 && extent > fitOutgrownFactor*fitExtent
}

// fitGrown is the fits a moved parameter made: the fit there was before the
// first of them, and the last one, both 0 while there is none.
type fitGrown struct{ before, last float32 }

// next is what to fit the camera to now, or 0 to leave it: to a figure that
// outgrew its fit, and back when the parameter that grew it is turned back,
// though never closer than before. A figure that only shrinks is left to.
func (g *fitGrown) next(extent, fitExtent, zoom float32) float32 {
	if fitExtent != g.last {
		*g = fitGrown{} // fitted since by something else, as a new model is
	}
	switch {
	case fitOutgrown(extent, fitExtent, zoom):
		if g.before == 0 {
			g.before = fitExtent
		}
		g.last = extent
		return extent
	case g.before > 0 && zoom == 0 && extent*fitOutgrownFactor < fitExtent:
		g.last = max(extent, g.before)
		if g.last == fitExtent {
			return 0
		}
		return g.last
	}
	return 0
}
