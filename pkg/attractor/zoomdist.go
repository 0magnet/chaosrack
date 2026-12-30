package attractor

const (
	// ViewTan is the tangent of half the camera's field of view, 45 degrees.
	ViewTan = 0.41421356
	// fitDistMost is the farthest a figure is fitted from.
	fitDistMost = 6000
)

// FitDist is how far the camera stands from a figure that reaches ext along an
// axis, in a view aspect times as wide as high: three times that, and more in a
// view narrower than high.
func FitDist(ext, aspect float32) float32 {
	dist := ext * 3
	if aspect > 0 && aspect < 1 {
		dist /= aspect
	}
	// Room for the largest figures: Dequan Li reaches ±173 and Hopalong
	// ±170 at first, which want about 520. Hopalong's orbit spreads with TRAIL
	// and passes ±300 at a million.
	return min(max(dist, 5), fitDistMost)
}

// SnugDist is how far off a figure whose points span so much of the view
// (GridSpan) fills this share of it.
func SnugDist(span, fill float32) float32 { return min(max(span/(fill*ViewTan), 2), fitDistMost) }

// zoomedDist is the camera's distance from the model for a zoom setting.
//
// The zoom knob is in world units: a permalink's z is how many units nearer
// the camera stands than the fitted distance. That reads well for a model
// fitted from a hundred units or more away, and the knob's ±95 was sized for
// one. But fits run from 5 to 300, and for anything fitted nearer than the
// zoom reaches — a torus, a polyhedron, the maps, the flat planes — the same
// units walked the camera through the model and out the other side: the
// distance went negative, the model was drawn from behind the camera, and
// turning the zoom up made it a dot.
//
// So a near fit takes the zoom as a share of its own distance instead: at 95
// the camera is 95% of the way in, never past. At a fit of 100 and over the
// units are exactly what they were, so the links saved for those mean what
// they always did.
func zoomedDist(fit, zoom float32) float32 {
	if fit < 100 {
		zoom *= fit / 100
	}
	return fit - zoom
}

// SnugZoom is how much of a zoom in counts for a view fitted snugly (ZoomDist).
const SnugZoom = 0.35

// ZoomDist is the camera's distance at zoom from a figure that wants own by how
// far it reaches and fills the view at snug. The figure is as large as it can
// be already, so zooming in starts slowly, and goes on as it would have from
// own: a link that zoomed in to fill the view still shows all of the figure.
func ZoomDist(own, snug, zoom float32) float32 {
	if snug <= 0 {
		return zoomedDist(own, zoom)
	}
	if zoom <= 0 {
		return zoomedDist(snug, zoom)
	}
	return min(zoomedDist(own, zoom), zoomedDist(snug, zoom*SnugZoom))
}
