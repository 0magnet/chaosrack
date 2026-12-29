package uitool

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// modulePage is a page of the module reference, which its modules name by its
// file (attractor.RackModule).
type modulePage struct {
	name, title, about string
}

// modulePageList are the pages in the panel's order. The first has the models' own
// modules, which no list names.
var modulePageList = []modulePage{
	{"model.md", "Model", "What is drawn, and the knobs of its own."},
	{"display.md", "Display", "How the picture is turned, drawn and colored."},
	{"looks.md", "Looks", "Pads that each hold a whole look, a crossfade from one to the next on the beat, and the picture for a projector."},
	{"record-and-measure.md", "Record and measure", "Recording, presets, the look of the panel, and the meters."},
	{"scopes-and-generators.md", "Scopes and generators", "Four oscilloscopes, and four generators to feed them or anything else."},
	{"synth.md", "Synth", "The sound of the Keys and the Matrix, layer by layer."},
	{"play.md", "Play", "What plays: the video and the radio, which share a bay, the keyboard, the step sequencer, the MIDI file player, the drums and the looper."},
	{"mix-and-modulate.md", "Mix and modulate", "Where every sound goes, how sound moves a knob, and a source of slow movement that never repeats."},
	{"effects.md", "Effects", "The rack's own sound changed as it plays: the wobbulator, drive and echo, and thirteen more, from a filter sweep to a tape that stops."},
}

// panelModule is one entry of the manifest `uitool modules` writes.
type panelModule struct {
	ID    string `json:"id"`    // element id, e.g. "record-module"
	Label string `json:"label"` // header text, e.g. "Record"
	Title string `json:"title"` // the header's tooltip — the module's own description
	Image string `json:"image"` // path to its shot, relative to the repo root
	// Sel is the data-uitool stamp used to find the element again in the DOM.
	// It is cleared before the manifest is written — it means nothing outside
	// the pass that stamped it — but it cannot be `json:"-"`, because that
	// also stops it being READ back out of the browser, which left every
	// selector empty and photographed nothing at all.
	Sel  string `json:"sel,omitempty"`
	Mode string `json:"mode"` // the model it was photographed under
	// Controls is what the module's panel actually offers, harvested from the
	// live rack at the same moment the shot is taken. Each entry is a cell's
	// label and its tooltip, and — for a rotary switch — one line per detent,
	// because the detents are where a selector says what it does.
	Controls []panelControl `json:"controls,omitempty"`
}

// panelControl is one cell of a module's panel, and panelPos one position of a
// selector within it.
//
// The text is the panel's own: these are the tooltips, read out of the DOM
// rather than written again here. That is the point — a description that has to
// be written twice is a description that can disagree with itself, which is how
// the module reference came to list 23 of 35 modules and how the category ring
// came to deny that Maps existed.
type panelControl struct {
	Label     string     `json:"label"`
	Title     string     `json:"title"`
	Positions []panelPos `json:"positions,omitempty"`
}

type panelPos struct {
	Label string `json:"label"`
	Title string `json:"title"`
}

// modulePages are the module reference by path, written from the manifest: a
// page for each part of the rack, and an index that goes from bay to bay.
func modulePages() (map[string]string, error) {
	path := filepath.Join(*moduleImgD, "modules.json")
	data, err := os.ReadFile(path) //nolint:gosec // a generated manifest at a path this command owns
	if err != nil {
		return nil, fmt.Errorf("no module manifest, run `go run . uitool modules`: %w", err)
	}
	var mods []panelModule
	if err := json.Unmarshal(data, &mods); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	pageOf := func(m *panelModule) int {
		name := strings.TrimSuffix(modulePageList[0].name, ".md")
		if d := attractor.ModuleOf(strings.ToLower(m.Label)); d != nil {
			name = d.Page
		}
		return slices.IndexFunc(modulePageList, func(p modulePage) bool { return p.name == name+".md" })
	}
	onPage := make([][]panelModule, len(modulePageList))
	for _, m := range mods {
		i := pageOf(&m)
		if i < 0 {
			return nil, fmt.Errorf("module %s is on a page modulePageList has not", m.ID)
		}
		onPage[i] = append(onPage[i], m)
	}

	bays, loose, err := moduleBays(mods)
	if err != nil {
		return nil, err
	}
	pages := map[string]string{}
	var index strings.Builder
	index.WriteString(pageNote)
	fmt.Fprintf(&index, "# The %d modules\n\n[← README](../../README.md)\n\n", len(mods))
	index.WriteString("The panel is a rack of modules, as in a synthesizer or a laboratory. Its\n")
	index.WriteString("bays stand here from top to bottom, and under each its modules from left to\n")
	index.WriteString("right. Click a module's name to read what each of its controls does, or a\n")
	index.WriteString("picture to see it at full size.\n\n")
	index.WriteString("A module can be dragged by its header, and the Console's **Modules** switches\n")
	index.WriteString("hide or show each one. [rack-go](https://github.com/0magnet/rack-go) arranges\n")
	index.WriteString("them and [winbox-go](https://github.com/0magnet/winbox-go) docks and floats the\n")
	index.WriteString("panel. [desk.md](../desk.md) describes the window modes and the rack frame, and\n")
	index.WriteString("[dimensions.md](../dimensions.md) the sizes in millimeters.\n")
	for i, p := range modulePageList {
		pages[filepath.Join(modulePagesDir, p.name)] = modulePageBody(p, onPage[i])
	}
	index.WriteString("\nThe modules by what they do:\n\n")
	for _, p := range modulePageList {
		fmt.Fprintf(&index, "- [%s](%s): %s\n", p.title, p.name, p.about)
	}
	linkTo := func(m *panelModule) string {
		return fmt.Sprintf("[%s](%s#%s)", mdEscape(m.Label), modulePageList[pageOf(m)].name, anchor(m.Label))
	}
	for _, bay := range bays {
		fmt.Fprintf(&index, "\n## Bay %d: %s\n\n", bay.number, bay.name)
		var labels, links []string
		for _, m := range bay.modules {
			labels = append(labels, m.Label)
			links = append(links, m.place()+" "+linkTo(&m))
		}
		if picture := bayPicture(bay.number); fileExists(picture) {
			src := fromPage(modulePagesDir, picture)
			alt := fmt.Sprintf("Bay %d of the rack: %s", bay.number, strings.Join(labels, ", "))
			index.WriteString(imageLink(src, src, alt, bayPictureWidth) + "\n\n")
		}
		index.WriteString(strings.Join(links, " · ") + "\n")
	}
	if len(loose) > 0 {
		index.WriteString("\n## Not in the rack as it opens\n\n")
		links := make([]string, 0, len(loose))
		for _, m := range loose {
			links = append(links, linkTo(&m))
		}
		index.WriteString(strings.Join(links, " · ") + "\n")
	}
	pages[filepath.Join(modulePagesDir, "README.md")] = index.String()
	return pages, nil
}

// bayPictureWidth is how wide the index shows every bay, in pixels: GitHub's
// column of text. One width for all has a knob the same size in each.
const bayPictureWidth = 880

// moduleShotPart is what part of its size every module's picture is shown at,
// so that a knob is as large in one as in another: the widest, 1645 pixels,
// then fits GitHub's column.
const moduleShotPart = 0.52

// moduleBay is a bay of the rack: its number from the top, the name on it and
// its modules from left to right.
type moduleBay struct {
	number  int
	name    string
	modules []panelModule
}

// place is where the rack says module m stands, "2.3" for column 3 of bay 2, or
// nothing. The rack writes it in front of the header's tooltip.
func (m *panelModule) place() string {
	place, _, found := strings.Cut(m.Title, " · ")
	bay, column, dotted := strings.Cut(place, ".")
	_, errBay := strconv.Atoi(bay)
	_, errColumn := strconv.Atoi(column)
	if !found || !dotted || errBay != nil || errColumn != nil {
		return ""
	}
	return place
}

// moduleBays are the rack's bays from top to bottom, as its modules say where
// they stand, and the modules that stand nowhere.
func moduleBays(mods []panelModule) (bays []moduleBay, loose []panelModule, err error) {
	in := map[int][]panelModule{}
	column := func(m panelModule) int {
		_, c, _ := strings.Cut(m.place(), ".")
		n, _ := strconv.Atoi(c) //nolint:errcheck // place has checked it
		return n
	}
	for _, m := range mods {
		bay, _, standing := strings.Cut(m.place(), ".")
		if !standing {
			loose = append(loose, m)
			continue
		}
		n, _ := strconv.Atoi(bay) //nolint:errcheck // place has checked it
		in[n] = append(in[n], m)
	}
	for n := 1; len(in) > 0; n++ {
		here, ok := in[n]
		if !ok {
			return nil, nil, fmt.Errorf("the manifest has no module in bay %d, and has bays below it", n)
		}
		delete(in, n)
		slices.SortStableFunc(here, func(a, b panelModule) int { return column(a) - column(b) })
		var names []string
		for _, m := range here {
			if name := bayName(m.Label); !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
		bays = append(bays, moduleBay{n, strings.Join(names, " and "), here})
	}
	return bays, loose, nil
}

// bayName is the name on the bay the module label stands in, in small letters
// after the first.
func bayName(label string) string {
	name := attractor.ModuleBayTitle(label)
	return name[:min(1, len(name))] + strings.ToLower(name[min(1, len(name)):])
}

// bayPicture is where shots leaves the picture of bay number.
func bayPicture(number int) string {
	return filepath.Join(filepath.Dir(*moduleImgD), "ui", bayPictureName(number))
}

func bayPictureName(number int) string { return fmt.Sprintf("bay-%02d.jpg", number) }

func modulePageBody(p modulePage, mods []panelModule) string {
	var b strings.Builder
	b.WriteString(pageNote)
	fmt.Fprintf(&b, "# Modules: %s\n\n[← All modules](README.md)\n\n%s\n\n", p.title, p.about)
	links := make([]string, 0, len(mods))
	for _, m := range mods {
		links = append(links, fmt.Sprintf("[%s](#%s)", mdEscape(m.Label), anchor(m.Label)))
	}
	b.WriteString(strings.Join(links, " · ") + "\n\n")
	b.WriteString("The number in front is the module's place on the panel: bay, column. Open\n")
	b.WriteString("**Controls** for every control's tooltip.\n")
	left := true
	for _, m := range mods {
		fmt.Fprintf(&b, "\n## %s\n\n", mdEscape(m.Label))
		desc := tableText(m.Title)
		src := fromPage(modulePagesDir, m.Image)
		w, h := imageSize(m.Image)
		w, h = int(math.Round(moduleShotPart*float64(w))), int(math.Round(moduleShotPart*float64(h)))
		picture := func(more string) string {
			return fmt.Sprintf("<a href=%q><img src=%q alt=%q width=\"%d\" height=\"%d\"%s></a>\n\n",
				src, src, "The "+mdEscape(m.Label)+" module", w, h, more)
		}
		switch {
		case w > 0 && w <= moduleFloatMax:
			// Beside its text, which wraps round the shot instead of being
			// squeezed into a table cell. Sides alternate down the page.
			side := "left"
			if !left {
				side = "right"
			}
			left = !left
			b.WriteString(picture(" align=\"" + side + "\""))
			b.WriteString(desc + "\n")
			b.WriteString(controlsList(m.Controls))
			b.WriteString("\n<br clear=\"all\">\n")
		case w > 0:
			// Too wide to share the row: across the page, over its text.
			b.WriteString(picture(""))
			b.WriteString(desc + "\n")
			b.WriteString(controlsList(m.Controls))
		default:
			b.WriteString(desc + "\n")
			b.WriteString(controlsList(m.Controls))
		}
	}
	return b.String()
}
