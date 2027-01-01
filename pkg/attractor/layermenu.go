package attractor

import "github.com/0magnet/chaosrack/pkg/rackedit"

// The menu of the model on the screen: which layer the hand and the knobs have, where the
// eye already is. It stands where LAYER does.

// LayerChoices are the layers of model on the screen, which has the model inside inside it
// ("" for none), with LAYER on layer. A model that can have none inside is one layer.
func LayerChoices(model, inside, layer string) []rackedit.Layer {
	inner := InsideHanded(model, inside != "", layer)
	out := []rackedit.Layer{{Layer: InsideLayerOuter, Text: "1  " + modeLabel(model), On: !inner}}
	switch {
	case !BankSourced(model):
	case inside == "":
		out = append(out, rackedit.Layer{Layer: InsideLayerInner, Text: "2  nothing inside (SOURCE: model)", Dead: true})
	default:
		out = append(out, rackedit.Layer{Layer: InsideLayerInner, Text: "2  " + modeLabel(inside) + ", inside", On: inner})
	}
	return out
}
