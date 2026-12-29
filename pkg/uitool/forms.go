package uitool

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/chester"
	"github.com/0magnet/chaosrack/pkg/flame"
	"github.com/0magnet/chaosrack/pkg/implicit"
	"github.com/0magnet/chaosrack/pkg/knottube"
	"github.com/0magnet/chaosrack/pkg/onesided"
	"github.com/0magnet/chaosrack/pkg/polychora"
	"github.com/0magnet/chaosrack/pkg/quasicrystal"
	"github.com/0magnet/chaosrack/pkg/sacred"
	"github.com/0magnet/chaosrack/pkg/soapfilm"
)

// Some models are many figures behind one knob — the Chestahedron's FORM
// picks among fourteen of Frank Chester's demonstrations — and one still of
// the default says nothing about the other thirteen. Each such figure gets a
// still of its own and a link that opens the page with it up, from the one
// list below, so the pictures and the links cannot disagree.

// formPreset is one figure of a model: its name (the knob's label for it)
// and the controls that bring it up, in the order they are set.
type formPreset struct {
	name string
	set  [][2]string // control id, value
}

// modelForms are the models shown figure by figure.
var modelForms = map[string][]formPreset{
	"chestahedron": chestForms(),
	"sacred":       sacredForms(),
	"gyroid":       gyroidForms(),
	"algebraic":    algebraicForms(),
	"soapfilm": formsOf("soapfilm-form", soapfilm.FormNames,
		formPreset{"helicoid", [][2]string{{"soapfilm-bend", "1"}}},
		formPreset{"scherk-tower", [][2]string{{"soapfilm-form", strconv.Itoa(soapfilm.Scherk)}, {"soapfilm-bend", "1"}}}),
	"polychora": formsOf("polychora-form", polychora.FormNames,
		formPreset{"tesseract-turned", [][2]string{{"polychora-xw", "30"}, {"polychora-yw", "15"}}}),
	"onesided": formsOf("onesided-form", onesided.FormNames,
		formPreset{"mobius-3", [][2]string{{"onesided-twists", "3"}}},
		formPreset{"roman-to-boy", [][2]string{{"onesided-form", strconv.Itoa(onesided.Roman)}, {"onesided-morph", "0.5"}}}),
	"flame": formsOf("flame-form", flame.FormNames),
	"knots": formsOf("knots-form", knottube.FormNames,
		formPreset{"torus-3-5", [][2]string{{"knots-around", "3"}, {"knots-through", "5"}, {"knots-thick", "0.08"}}},
		formPreset{"torus-3-6", [][2]string{{"knots-around", "3"}, {"knots-through", "6"}, {"knots-thick", "0.08"}}}),
	"quasicrystal": append(formsOf("quasicrystal-form", quasicrystal.FormNames[:quasicrystal.Icosahedral]),
		formPreset{"icosahedral", [][2]string{{"quasicrystal-form", strconv.Itoa(quasicrystal.Icosahedral)}, {"quasicrystal-cells", "3"}}},
		formPreset{"penrose-roof", [][2]string{{"quasicrystal-roof", "0.6"}}}),
	"vibration": {
		{"square", nil},
		{"round", [][2]string{{"vibration-form", "1"}, {"vibration-a", "3"}}},
		{"ball", [][2]string{{"vibration-form", "2"}, {"vibration-a", "3"}}},
		{"sand", [][2]string{{"vibration-a", "7"}, {"vibration-b", "3"}, {"vibration-show", "1"}}},
	},
}

// formsOf is a still of every form on the FORM knob id, then more.
func formsOf(id string, names []string, more ...formPreset) []formPreset {
	out := make([]formPreset, 0, len(names)+len(more))
	for i, n := range names {
		out = append(out, formPreset{n, [][2]string{{id, strconv.Itoa(i)}}})
	}
	return append(out, more...)
}

// chestForms is every FORM at the MORPH and DETAIL that show it best: the
// form as Chester shows it (MORPH 1) with what he finds inside or around it.
func chestForms() []formPreset {
	show := map[string][2]float64{ // morph, detail
		"solid": {1, 3}, "star": {1, 1}, "inner": {1, 4}, "sphere": {1, 4},
		"bell": {1.5, 2}, "air": {1, 0}, "deca": {1, 1}, "heart": {1, 1},
		"spin": {0.5, 2}, "first": {1, 1}, "roll": {1, 6}, "fire": {1, 2},
		"beat": {1, 2}, "bubble": {1, 2},
	}
	out := make([]formPreset, 0, len(chester.FormNames))
	for i, n := range chester.FormNames {
		md, ok := show[n]
		if !ok {
			md = [2]float64{1, 1}
		}
		num := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
		out = append(out, formPreset{n, [][2]string{
			{"chestahedron-form", strconv.Itoa(i)},
			{"chestahedron-morph", num(md[0])},
			{"chestahedron-detail", num(md[1])},
		}})
	}
	return out
}

// formStill is a figure's still in dir.
func formStill(dir, key, name string) string {
	return filepath.Join(dir, key+"-form-"+name+".jpg")
}

// formLink is the page with the figure up: the model, then each control as
// the page writes it into a link (p.<id less the model's prefix>=<value>).
func formLink(key string, f formPreset) string {
	parts := make([]string, 0, len(f.set))
	for _, s := range f.set {
		parts = append(parts, "p."+strings.TrimPrefix(s[0], key+"-")+"="+s[1])
	}
	return appLink(key, strings.Join(parts, "&"))
}

// renderForms draws each of key's figures with chaosrack render, posed as the
// model's own still, in the rainbow that shows the figure best.
func renderForms(key string) error {
	forms := modelForms[key]
	if len(forms) == 0 {
		return nil
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	for _, f := range forms {
		args := []string{"render", "--model", key, "--crop", "--angle", formAngle(key, f), "--width", "300", "--height", "300"}
		for _, s := range portraitSets[key] {
			args = append(args, "--set", s)
		}
		for _, s := range f.set {
			args = append(args, "--set", s[0]+"="+s[1])
		}
		if *portColors {
			coloring, line, err := stillRender(args)
			if err != nil {
				return fmt.Errorf("%s form %s: %w", key, f.name, err)
			}
			args = append(args, "--walk", coloring.walkStep(), "--line", strconv.Itoa(line))
		}
		still := formStill(*portDir, key, f.name)
		args = append(args, "-o", still)
		if out, err := exec.Command(self, args...).CombinedOutput(); err != nil { //nolint:gosec // this binary, with arguments built here
			return fmt.Errorf("%s form %s: %w: %s", key, f.name, err, strings.TrimSpace(string(out)))
		}
		if err := stillFileFault(key+"-form-"+f.name, still); err != nil {
			return err
		}
		fmt.Printf("  +%s", f.name)
	}
	return nil
}

// formsGallery is the table of a model's figures, four to a row,
// each a still (when captured) and its name, both linked to the page.
func formsGallery(key string) string {
	forms := modelForms[key]
	if len(forms) == 0 {
		return ""
	}
	const cols = 4
	var b strings.Builder
	b.WriteString("Its forms, each opening the page with that form up:\n\n")
	b.WriteString("|" + strings.Repeat("   |", cols) + "\n|" + strings.Repeat(" --- |", cols) + "\n")
	for i := 0; i < len(forms); i += cols {
		row := make([]string, cols)
		for j := range cols {
			if i+j >= len(forms) {
				continue
			}
			f := forms[i+j]
			link := formLink(key, f)
			cell := fmt.Sprintf("[%s](%s)", f.name, link)
			if p := formStill(*modelImgDir, key, f.name); fileExists(p) {
				cell = fmt.Sprintf("[![%s](%s)](%s)<br>", f.name, fromPage(modelPagesDir, p), link) + cell
			}
			row[j] = cell
		}
		b.WriteString("| " + strings.Join(row, " | ") + " |\n")
	}
	return b.String() + "\n"
}

// formAngle is the pose a form is rendered in: a solid tilted so its depth
// shows, a flat construction face-on, as it is drawn on paper.
func formAngle(key string, f formPreset) string {
	if key == "sacred" {
		if f.name == "sriyantra-3d" {
			return "-1.1,0,0.3" // the Meru from the side, rising to its summit
		}
		for _, s := range f.set {
			if s == [2]string{"sacred-dim", "3"} {
				return "0.5,0.6,0"
			}
		}
		return "0,0,0"
	}
	if a := poseAngle(key); a != "" {
		return a
	}
	return "0.349066,0,0"
}

// gyroidForms is every periodic surface at the number of periods it reads
// best at, then what the other knobs make of the gyroid.
func gyroidForms() []formPreset {
	cells := map[string]string{"schwarz-p": "2", "neovius": "1.5", "fischer-koch-s": "1", "lidinoid": "1", "schwarz-d": "1", "schwarz-h": "1", "schwarz-clp": "1"}
	var out []formPreset
	for i, n := range implicit.PeriodicNames {
		c, ok := cells[n]
		if !ok {
			c = "1.5"
		}
		out = append(out, formPreset{n, [][2]string{{"gyroid-form", strconv.Itoa(i)}, {"gyroid-cells", c}}})
	}
	return append(out,
		formPreset{"gyroid-to-p", [][2]string{{"gyroid-morph", "0.5"}}},
		formPreset{"cheese", [][2]string{{"gyroid-level", "0.5"}, {"gyroid-cells", "2"}, {"gyroid-cut", strconv.Itoa(implicit.CutBlock)}}},
		formPreset{"cheese-ball", [][2]string{{"gyroid-level", "0.2"}, {"gyroid-cut", strconv.Itoa(implicit.CutSolidBall)}}},
		formPreset{"wall", [][2]string{{"gyroid-wall", "0.2"}, {"gyroid-cells", "1"}, {"gyroid-cut", strconv.Itoa(implicit.CutBlock)}}},
	)
}

// algebraicForms is every algebraic surface as it is known, then two with
// their nodes opened.
func algebraicForms() []formPreset {
	out := make([]formPreset, 0, len(implicit.AlgebraicNames)+2)
	for i, n := range implicit.AlgebraicNames {
		out = append(out, formPreset{n, [][2]string{{"algebraic-form", strconv.Itoa(i)}}})
	}
	open := func(name string, form int, level string) formPreset {
		return formPreset{name, [][2]string{{"algebraic-form", strconv.Itoa(form)}, {"algebraic-level", level}}}
	}
	return append(out, open("kummer-open", implicit.KummerQuartic, "0.5"), open("barth-open", implicit.BarthSextic, "0.5"))
}

// sacredForms is every Sacred Geometry figure drawn whole (MORPH 1), at the
// DETAIL that shows it as it is usually drawn: flat, and then in space.
func sacredForms() []formPreset {
	flat := map[string]float64{
		"vesica": 2, "seed": 1, "flower": 1, "fruit": 0, "metatron": 1, "golden": 3, "sunflower": 3, "merkaba": 1, "kepler": 0, "penrose": 2, "sriyantra": 3,
	}
	space := map[string]float64{
		"vesica": 0, "seed": 0, "flower": 0, "fruit": 1, "metatron": 0, "golden": 1, "sunflower": 3, "merkaba": 0, "kepler": 0, "penrose": 0, "sriyantra": 3,
	}
	var out []formPreset
	for _, dim := range []struct {
		n      string
		suffix string
		detail map[string]float64
	}{{"2", "", flat}, {"3", "-3d", space}} {
		for i, n := range sacred.FormNames {
			out = append(out, formPreset{n + dim.suffix, [][2]string{
				{"sacred-form", strconv.Itoa(i)},
				{"sacred-morph", "1"},
				{"sacred-detail", strconv.FormatFloat(dim.detail[n], 'g', -1, 64)},
				{"sacred-dim", dim.n},
			}})
		}
	}
	return out
}
