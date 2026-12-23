package attractor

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

// SnugZoom is how much of a zoom in counts for a view fitted snugly (snugDist).
const SnugZoom = 0.35

// snugDist is the camera's distance at zoom from a figure that wants own by how
// far it reaches and fills the view at snug. The figure is as large as it can
// be already, so zooming in starts slowly, and goes on as it would have from
// own: a link that zoomed in to fill the view still shows all of the figure.
func snugDist(own, snug, zoom float32) float32 {
	if snug <= 0 {
		return zoomedDist(own, zoom)
	}
	if zoom <= 0 {
		return zoomedDist(snug, zoom)
	}
	return min(zoomedDist(own, zoom), zoomedDist(snug, zoom*SnugZoom))
}
