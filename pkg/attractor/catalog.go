package attractor

// The catalog is the mode registry read from outside the package: the same
// ordered groups the mode-selector knob turns through, with each model's
// label and description attached. chaosrack uitool generates the model
// reference and captures its per-model images from this, so the documentation
// and the control surface cannot disagree about what exists — adding a mode
// to modeGroups puts it on the pages, and a mode with no description fails
// catalog_test.go rather than shipping an empty section.

// CatalogModel is one model — one position of the model-selector knob.
type CatalogModel struct {
	Key         string    // hash/mode key, e.g. "lorenz"
	Label       string    // display label, e.g. "Lorenz"
	Class       ModeClass // behavior family
	Description string    // the info overlay's prose; equations after a blank line
}

// CatalogGroup is one category — one position of the category knob, and one
// optgroup of the plain <select>.
type CatalogGroup struct {
	Label  string
	Models []CatalogModel
}

// Catalog returns the mode selector's full layout in knob order. A key that
// appears in more than one group (xy in Scope and Audio, custom in Attractors
// and Custom) is repeated, because that is what the selector does.
func Catalog() []CatalogGroup {
	out := make([]CatalogGroup, 0, len(modeGroups))
	for _, g := range modeGroups {
		models := make([]CatalogModel, 0, len(g.Keys))
		for _, k := range g.Keys {
			info := modeInfo[k]
			models = append(models, CatalogModel{
				Key:         k,
				Label:       info.Label,
				Class:       info.Class,
				Description: attractorDescriptions[k],
			})
		}
		out = append(out, CatalogGroup{Label: g.Label, Models: models})
	}
	return out
}

// CatalogKeys returns every model key once, in catalog order — the list to
// iterate when capturing one image per model.
func CatalogKeys() []string {
	seen := map[string]bool{}
	var out []string
	for _, g := range Catalog() {
		for _, m := range g.Models {
			if !seen[m.Key] {
				seen[m.Key] = true
				out = append(out, m.Key)
			}
		}
	}
	return out
}

// String names the class for documentation.
func (c ModeClass) String() string {
	switch c {
	case ClassFlow3D:
		return "3-D flow"
	case ClassFlow4D:
		return "4-D flow"
	case ClassParametric:
		return "parametric"
	case ClassGeometry:
		return "geometry"
	case ClassAudio:
		return "audio"
	case ClassMap:
		return "discrete map"
	}
	return "unknown"
}

// catTooltips say what each category IS, one line per category.
//
// The row header carries it: a rack bay per model category, and the header
// is the only thing on the row that names what the category is FOR. It used
// to be the tooltip on a short tag around the Console's category knob, which
// is where the table comes from and why it lives here, beside the catalog it
// describes and with no build tag — everything worth checking about it is
// pure data. reachable_test.go is the guard.
//
// The short-tag table that used to sit beside this one went with the knob:
// four-character labels like SPRT and ANLY existed only because a dial ring
// has room for four characters, and a row header has room for the name.
var catTooltips = map[string]string{
	"Visual":     doc("cat.Visual"),
	"Classics":   doc("cat.Classics"),
	"Sprott":     doc("cat.Sprott"),
	"Jerk":       doc("cat.Jerk"),
	"4-D Flow":   doc("cat.4-D-Flow"),
	"Circuits":   doc("cat.Circuits"),
	"Physics":    doc("cat.Physics"),
	"Life":       doc("cat.Life"),
	"Maps":       doc("cat.Maps"),
	"Fractals":   doc("cat.Fractals"),
	"Scope":      doc("cat.Scope"),
	"Embeddings": doc("cat.Embeddings"),
	"Geometry":   doc("cat.Geometry"),
	"Sequences":  doc("cat.Sequences"),
	"Solids":     doc("cat.Solids"),
	"Audio":      doc("cat.Audio"),
	"Math":       doc("cat.Math"),
	"Video":      doc("cat.Video"),
}
