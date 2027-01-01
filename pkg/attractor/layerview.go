package attractor

import "math"

// The View module's position and zoom on the layer inside. Its knobs turn once round and
// read in degrees on both layers, so there each has a control of its own over that turn,
// whose other side is the Inside module's.

// LayerKnob is such a control: ID turns Of, and stands at the degrees of Turned.
type LayerKnob struct {
	ID, Label, Of string
	// Turned is where the knob stands with Of at v, and Value what Of is there.
	Turned, Value func(v float64) float64
}

// layerTurn is the knob's end, either way.
const layerTurn = 180

// LayerKnobs are the View's X, Y and ZOOM.
var LayerKnobs = []LayerKnob{
	{"layer-pan-x", "X", InsidePosX, layerPlaceTurned, layerPlaceValue},
	{"layer-pan-y", "Y", InsidePosY, layerPlaceTurned, layerPlaceValue},
	{"layer-zoom", "Zoom", InsideSize, layerZoomTurned, layerZoomValue},
}

func layerPlaceTurned(v float64) float64  { return tenth(v * layerTurn / insidePlaceMost) }
func layerPlaceValue(deg float64) float64 { return tenth(deg * insidePlaceMost / layerTurn) }

// layerZoomEnd is how many times larger than at 0 the model is at the end that deg is on.
func layerZoomEnd(larger bool) float64 {
	c := moduleInside.control(InsideSize)
	if larger {
		return c.Max / c.Def
	}
	return c.Def / c.Min
}

func layerZoomValue(deg float64) float64 {
	return tenth(moduleInside.control(InsideSize).Def * math.Pow(layerZoomEnd(deg > 0), deg/layerTurn))
}

func layerZoomTurned(v float64) float64 {
	times := math.Log(v / moduleInside.control(InsideSize).Def)
	return tenth(times / math.Log(layerZoomEnd(times > 0)) * layerTurn)
}

func tenth(v float64) float64 { return math.Round(v*10) / 10 }
