//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/sacred"
)

// Drawing the Sacred Geometry model (pkg/sacred): FORM picks a figure, MORPH
// draws its construction (1 is the figure as it is usually shown, past it a
// vortex), DETAIL is how much there is and DIM whether it is drawn flat or
// as the solid whose shadow the flat one is.

var sacredK = struct {
	formF, morphF, detailF, dimF float32
}{formF: sacred.Flower, morphF: 1, detailF: 1, dimF: 2}

// sacredBuilt is the knob settings the mesh on the GPU was built from.
var sacredBuilt [4]float32

func sacredKnobs() (form int, morph, detail float64, dim int) {
	return int(sacredK.formF + 0.5), float64(sacredK.morphF), float64(sacredK.detailF), sacredDim(int(sacredK.dimF + 0.5))
}

// generateSacred draws the knobs' figure as a wireframe.
func generateSacred() {
	want := [4]float32{sacredK.formF, sacredK.morphF, sacredK.detailF, sacredK.dimF}
	if sacredBuilt == want && gpu.staticGeomCached(glctx.Types.Line) {
		return
	}
	sacredBuilt = want
	equationLinesRefresh("sacred")
	g := sacred.Form(sacredKnobs()).Geom()
	gpu.uploadBuffersIndexed(g.Vertices, g.Indices, glctx.Types.Line)
}
