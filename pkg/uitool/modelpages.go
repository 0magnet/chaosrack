package uitool

import (
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// modelTabled are the models told as rows of one table: Sprott's systems A to
// S, which are nineteen of a kind.
var modelTabled = regexp.MustCompile(`^sprott[a-s]$`)

// modelPageName is the page of a group of the selector.
func modelPageName(group string) string { return anchor(group) + ".md" }

// modelPlace is where a model is told: a page, and the anchor on it.
func modelPlace(group string, m attractor.CatalogModel) string {
	return modelPageName(group) + "#" + anchor(m.Label)
}

// modelPages are the model reference by path: a page for each group of the
// MODEL selector, in knob order, and an index of small pictures.
func modelPages() map[string]string {
	pages := map[string]string{}
	place := map[string]string{}
	groups := attractor.Catalog()

	var index strings.Builder
	index.WriteString(pageNote)
	fmt.Fprintf(&index, "# The %d models\n\n[← README](../../README.md)\n\n", len(attractor.CatalogKeys()))
	index.WriteString("A model is what the rack draws. They stand here in the order the MODEL knob\n")
	index.WriteString("turns through them. Click a picture to read about its model, and there click\n")
	index.WriteString("the larger picture to open it running in the browser.\n\n")
	links := make([]string, 0, len(groups))
	for _, g := range groups {
		links = append(links, fmt.Sprintf("[%s](#%s)", g.Label, anchor(g.Label)))
	}
	index.WriteString(strings.Join(links, " · ") + "\n")

	for i, g := range groups {
		var page strings.Builder
		page.WriteString(pageNote)
		fmt.Fprintf(&page, "# Models: %s\n\n[← All models](README.md)", g.Label)
		if i > 0 {
			fmt.Fprintf(&page, " · [%s](%s)", groups[i-1].Label, modelPageName(groups[i-1].Label))
		}
		if i < len(groups)-1 {
			fmt.Fprintf(&page, " · [%s](%s)", groups[i+1].Label, modelPageName(groups[i+1].Label))
		}
		page.WriteString("\n\nThe strip of knobs above a model is its bank. Click any picture to open the\nmodel running in the browser.\n\n")

		links = links[:0]
		var entries strings.Builder
		var tabled []attractor.CatalogModel
		for _, m := range g.Models {
			to, told := place[m.Key]
			if !told {
				to = modelPlace(g.Label, m)
				place[m.Key] = to
			}
			links = append(links, fmt.Sprintf("[%s](%s)", mdEscape(m.Label), strings.TrimPrefix(to, modelPageName(g.Label))))
			switch {
			case told:
				fmt.Fprintf(&entries, "\n## %s\n\nSee [%s](%s).\n", mdEscape(m.Label), mdEscape(m.Label), to)
			case modelTabled.MatchString(m.Key):
				tabled = append(tabled, m)
			default:
				entries.WriteString(modelEntry(m))
			}
		}
		page.WriteString(strings.Join(links, " · ") + "\n")
		page.WriteString(entries.String())
		page.WriteString(modelTable(tabled))
		pages[filepath.Join(modelPagesDir, modelPageName(g.Label))] = page.String()

		old := ""
		if g.Label == modelPagesFlows[0] {
			old = `<a name="attractors"></a>` + "\n\n"
		}
		fmt.Fprintf(&index, "\n%s## %s\n\n[%s in full](%s)\n\n", old, g.Label, g.Label, modelPageName(g.Label))
		index.WriteString(modelThumbs(g, place))
	}
	pages[filepath.Join(modelPagesDir, "README.md")] = index.String()
	modelPagesMoved(pages, place)
	return pages
}

// modelPagesFlows are the groups that were one, Attractors, whose page is linked to
// from elsewhere.
var modelPagesFlows = []string{"Classics", "Sprott", "Jerk", "4-D Flow", "Circuits", "Physics", "Life"}

// modelsMoved are the models of Fractals by the group whose page they were on.
var modelsMoved = map[string][]string{
	"Maps": {"pointfractal", "flame", "buddhabrot", "lyapunovmap", "knobmap", "mandelbulb", "mandelbox", "quatjulia"},
	"Math": {"fractalcurve", "fractaltree", "circlepacking", "mandelbrot", "escape"},
}

// modelPagesMoved leaves word at each place a model was told before its group was
// divided, so that a link to it there still leads to it.
func modelPagesMoved(pages, place map[string]string) {
	var flows strings.Builder
	flows.WriteString(pageNote + "# Models: Attractors\n\n[← All models](README.md)\n\nThe attractors stand under their kinds now.\n")
	for _, g := range attractor.Catalog() {
		if slices.Contains(modelPagesFlows, g.Label) {
			fmt.Fprintf(&flows, "\n## [%s](%s)\n\n", g.Label, modelPageName(g.Label))
			for _, m := range g.Models {
				flows.WriteString(modelMovedTo(m.Key, place))
			}
		}
	}
	pages[filepath.Join(modelPagesDir, modelPageName("Attractors"))] = flows.String()
	for group, keys := range modelsMoved {
		moved := "\n## Moved to Fractals\n\n"
		for _, key := range keys {
			moved += modelMovedTo(key, place)
		}
		pages[filepath.Join(modelPagesDir, modelPageName(group))] += moved
	}
}

// modelMovedTo is a line at the old anchor of model key that links to its new one.
func modelMovedTo(key string, place map[string]string) string {
	label := attractor.ModelLabel(key)
	return "- <a name=\"" + anchor(label) + "\"></a>[" + mdEscape(label) + "](" + place[key] + ")\n"
}

// modelThumbs is a group's part of the index, five small pictures to a row.
func modelThumbs(g attractor.CatalogGroup, place map[string]string) string {
	const cols = 5
	var b strings.Builder
	b.WriteString("|" + strings.Repeat("   |", cols) + "\n|" + strings.Repeat(" :---: |", cols) + "\n")
	for i := 0; i < len(g.Models); i += cols {
		row := make([]string, cols)
		for j := range cols {
			if i+j >= len(g.Models) {
				continue
			}
			m := g.Models[i+j]
			row[j] = fmt.Sprintf("[%s](%s)", mdEscape(m.Label), place[m.Key])
			if still := filepath.Join(*modelImgDir, m.Key+".jpg"); fileExists(still) {
				row[j] = imageLink(
					place[m.Key], fromPage(modelPagesDir, still), m.Label, 130) + "<br>" + row[j]
			}
		}
		b.WriteString("| " + strings.Join(row, " | ") + " |\n")
	}
	return b.String()
}

// modelTable tells models a row each: a picture, the equations, and what sets
// each apart. What all of them say of themselves is told once, above.
func modelTable(models []attractor.CatalogModel) string {
	if len(models) == 0 {
		return ""
	}
	opening := map[string]int{}
	for _, m := range models {
		_, said := modelOpening(m)
		opening[said]++
	}
	var shared, from, to string
	var rows strings.Builder
	for _, m := range models {
		prose, equations := splitDescription(m.Description)
		first, said := modelOpening(m)
		if opening[said] > 1 {
			shared = said
			if from == "" {
				from = m.Label
			}
			to = m.Label
			prose = strings.TrimSpace(strings.TrimPrefix(prose, first))
		}
		page := appLink(m.Key, pictureLink(m.Key))
		still := filepath.Join(*modelImgDir, m.Key+".jpg")
		cell := `<a name="` + anchor(m.Label) + `"></a>**` + mdEscape(m.Label) + "**"
		if fileExists(still) {
			cell += "<br>" + imageLink(
				page, fromPage(modelPagesDir, still), m.Label, 200) + "<br>[moving](" + loopAddress(m.Key) + ")"
		}
		if params := filepath.Join(*modelImgDir, m.Key+"-params.jpg"); fileExists(params) {
			cell += fmt.Sprintf(" · [knobs](%s)", fromPage(modelPagesDir, params))
		}
		lines := strings.Split(equations, "\n")
		for i, l := range lines {
			lines[i] = "<code>" + strings.ReplaceAll(mdEscape(strings.TrimSpace(l)), " ", "&nbsp;") + "</code>"
		}
		fmt.Fprintf(&rows, "| %s | %s | %s |\n", cell, strings.Join(lines, "<br>"), tableText(prose))
	}
	letter := func(label string) string { return label[strings.LastIndex(label, " ")+1:] }
	head := fmt.Sprintf("\n## %s to %s\n\n", models[0].Label, letter(models[len(models)-1].Label))
	if shared != "" {
		head += fmt.Sprintf("Each of %s to %s is %s\n\n", letter(from), letter(to), shared)
	}
	return head + "| system | equations | what sets it apart |\n| --- | --- | --- |\n" + rows.String()
}

// modelOpening is a description's first paragraph, and what it says after the
// model's name.
func modelOpening(m attractor.CatalogModel) (first, said string) {
	prose, _ := splitDescription(m.Description)
	first, _, _ = strings.Cut(prose, "\n\n")
	_, said, _ = strings.Cut(first, " — ")
	return first, said
}

// pictureLink is the link fields of the model's own picture.
func pictureLink(key string) string {
	picture, _ := rackPortraitOf(key)
	return picture.pageLink()
}

// loopAddress is where the site serves a model's loop. The loops are not in
// the repository: they are on the media branch and served by Pages, as the
// gallery is (make publish-gifs).
func loopAddress(key string) string {
	return *siteBase + "/" + filepath.ToSlash(filepath.Join(*modelImgDir, key+".gif"))
}

func modelEntry(m attractor.CatalogModel) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n## %s\n\n", mdEscape(m.Label))

	// The images a model can have. Every one is optional and included only if
	// it was captured, so a model with no parameters of its own simply has no
	// strip of knobs rather than a broken image.
	//
	// A model has a loop when it has a still, the file a checkout does have,
	// so this section reads the same in every clone. Every picture is a link
	// to the page showing what it pictures: the model, or a variant with the
	// controls that make it.
	//
	// path is the file that must exist for the picture to be shown, src
	// where it is served from, and href the page it opens.
	type shot struct{ head, alt, path, src, href string }
	still := filepath.Join(*modelImgDir, m.Key+".jpg")
	picture, _ := rackPortraitOf(m.Key)
	page := appLink(m.Key, picture.pageLink())
	shots := []shot{
		{mdEscape(m.Label), mdEscape(m.Label), still, fromPage(modelPagesDir, still), page},
		{"moving", mdEscape(m.Label) + ", moving", still, loopAddress(m.Key), page},
	}
	// Named variants: a second face of the same model that a still cannot
	// show at the same time as the first. The turtle's is the big one — the
	// same walk in two dimensions and in three are different figures.
	for _, v := range modelVariants[m.Key] {
		p := filepath.Join(*modelImgDir, m.Key+"-"+v.suffix+".jpg")
		shots = append(shots, shot{v.head, mdEscape(m.Label) + " — " + v.head, p, fromPage(modelPagesDir, p), appLink(m.Key, v.link)})
	}
	// The model's bank as it stands for THIS model, over the figures and the
	// full width of the page: a twelve-column bank in a third of a table row
	// was too small to read.
	if p := filepath.Join(*modelImgDir, m.Key+"-params.jpg"); fileExists(p) {
		fmt.Fprintf(&b, "[![%s parameters](%s)](%s)\n\n", mdEscape(m.Label), fromPage(modelPagesDir, p), appLink(m.Key, ""))
	}

	var heads, seps, cells []string
	for _, s := range shots {
		if fileExists(s.path) {
			heads = append(heads, s.head)
			seps = append(seps, "---")
			cells = append(cells, fmt.Sprintf("[![%s](%s)](%s)", s.alt, s.src, s.href))
		}
	}
	if len(cells) > 0 {
		fmt.Fprintf(&b, "| %s |\n| %s |\n| %s |\n\n",
			strings.Join(heads, " | "), strings.Join(seps, " | "), strings.Join(cells, " | "))
	}

	if strings.Contains(picture.link, "&midi=") {
		b.WriteString("The pictures are of notes played on the Keys, and the link on them carries the notes: press Play on the Player to hear them.\n\n")
	} else if picture.sound != nil {
		b.WriteString("The pictures are of a test sound. The page shows whatever it hears.\n\n")
	}

	prose, equations := splitDescription(m.Description)
	if prose != "" {
		b.WriteString(equationsFenced(prose) + "\n")
	}
	if equations != "" {
		fmt.Fprintf(&b, "\n```\n%s\n```\n", equations)
	}
	if g := formsGallery(m.Key); g != "" {
		b.WriteString("\n" + g)
	}
	fmt.Fprintf(&b, "\n`#%s` · %s\n", m.Key, m.Class)
	return b.String()
}

// imageLink is a picture of a given width that opens an address, for the
// cells of a table, where Markdown cannot give a picture its width.
func imageLink(address, src, alt string, width int) string {
	return `<a href="` + html.EscapeString(address) + `"><img src="` + html.EscapeString(src) +
		`" alt="` + html.EscapeString(alt) + `" width="` + strconv.Itoa(width) + `"></a>`
}
