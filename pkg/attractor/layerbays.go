package attractor

// The two bays of the layers: each has the View and the MODEL bank for one layer, whatever
// LAYER is on, so that the model outside and the one inside can have their knobs side by
// side. The standard rack has both put away (racksetup.go).

// LayerBay is such a bay and the titles of its two modules.
type LayerBay struct {
	Layer, Section string
	View, Model    string
}

const (
	secLayerOuter = "layer1"
	secLayerInner = "layer2"
)

// LayerBays are the two.
var LayerBays = []LayerBay{
	{InsideLayerOuter, secLayerOuter, "View · Layer 1", "Model · Layer 1"},
	{InsideLayerInner, secLayerInner, "View · Layer 2", "Model · Layer 2"},
}

// bayAwayAtFirst reports whether the bay key is put away until somebody has it on the rack.
func bayAwayAtFirst(key string) bool {
	s := baySection(key)
	return s == secLayerOuter || s == secLayerInner
}

// LayerBayPositions is how many cells the bank of such a bay has, as many as bay 1's.
const LayerBayPositions = 30

// LayerBayCell is a cell that bay 1 shows for a layer: the control it is for, on which
// page and at which position, down each column from the MODEL cell.
type LayerBayCell struct {
	ID       string
	Page, At int
	Idle     bool // of a module that is out of play
}

// LayerBayPlaces are the places of cells in the bay of layer, in their order. Those of the
// model outside are where bay 1 has them. Those of the one inside stand together, its
// MODEL first. The place of a cell that the bay does not have is before all of them.
func LayerBayPlaces(layer string, cells []LayerBayCell) (out []BankSpot) {
	if layer == InsideLayerOuter {
		for _, c := range cells {
			s := BankSpot{c.Page, c.At}
			if LayerBayLeaves(c.ID) || c.At < 0 || c.At >= LayerBayPositions {
				s = BankSpot{BankNoPage, 0}
			}
			out = append(out, s)
		}
		return out
	}
	next := 1
	for _, c := range cells {
		switch {
		case c.ID == BankInside:
			out = append(out, BankSpot{0, 0})
		case c.At == 0 || c.Idle || layerBayOutput(c.ID) || c.ID == BankSource || c.ID == RuttColor || LayerBayLeaves(c.ID) || next == LayerBayPositions:
			out = append(out, BankSpot{BankNoPage, 0})
		default:
			out = append(out, BankSpot{0, next})
			next++
		}
	}
	return out
}

// layerBayOutput reports whether the control id is of what the whole rack puts out.
func layerBayOutput(id string) bool {
	return id == "mo-spd" || id == "mo-lvl" || id == MeasureControl
}

// LayerBayLeaves reports whether such a bay has no cell for the control id, which bay 1
// has: LAYER, and what its View has.
func LayerBayLeaves(id string) bool {
	switch id {
	case InsideLayer, InsideX, InsideY, InsideZ, InsideSize, InsidePosX, InsidePosY:
		return true
	}
	return false
}
