// Subcommand readme: regenerate the README's generated regions — the table of
// contents, the model reference, and the module reference.
//
//	chaosrack uitool readme            # rewrite README.md in place
//	chaosrack uitool readme --check     # exit 1 if it is out of date, changing nothing
//
// Three regions are marked in the file and rewritten wholesale, the way
// gendocs.sh rewrites the dependency graph — a patched section drifts, a
// replaced one cannot:
//
//	<!-- BEGIN TOC -->     … <!-- END TOC -->
//	<!-- BEGIN MODELS -->  … <!-- END MODELS -->
//	<!-- BEGIN MODULES --> … <!-- END MODULES -->
//
// The model reference comes from attractor.Catalog(), which is the same
// ordered structure the mode-selector knobs turn through, so the sections and
// their order match the control surface by construction. The module reference
// comes from the manifest `uitool modules` writes out of the live DOM.

package uitool

import (
	"encoding/json"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

var (
	readmePath  = fs.String("readme", "README.md", "the file to rewrite")
	readmeCheck = fs.Bool("check", false, "report whether the file is up to date; write nothing")
	modelImgDir = fs.String("model-img", "docs/img/model", "where the per-model stills and loops live")
	moduleImgD  = fs.String("module-img", "docs/img/module", "where the module shots and their manifest live")
)

func runReadme() {
	src, err := os.ReadFile(*readmePath) //nolint:gosec // the path is the file this command was told to rewrite
	if err != nil {
		fmt.Fprintln(os.Stderr, "readme:", err)
		os.Exit(1)
	}
	out, err := regenerate(string(src))
	if err != nil {
		fmt.Fprintln(os.Stderr, "readme:", err)
		os.Exit(1)
	}
	if *readmeCheck {
		if out != string(src) {
			fmt.Fprintln(os.Stderr, "readme: out of date — run `go run . uitool readme`")
			os.Exit(1)
		}
		fmt.Println("readme: up to date")
		return
	}
	if out == string(src) {
		fmt.Println("readme: already up to date")
		return
	}
	if err := os.WriteFile(*readmePath, []byte(out), 0o600); err != nil { //nolint:gosec // the path is the README this command was told to rewrite, from its own flag
		fmt.Fprintln(os.Stderr, "readme:", err)
		os.Exit(1)
	}
	fmt.Println("readme: rewrote", *readmePath)
}

// regenerate fills the three marked regions. The contents region is filled
// last, from the finished document, so it lists the headings the other two
// regions just produced.
func regenerate(src string) (string, error) {
	out, err := replaceRegion(src, "MODELS", modelsSection())
	if err != nil {
		return "", err
	}
	out, err = replaceRegion(out, "MODULES", modulesSection())
	if err != nil {
		return "", err
	}
	return replaceRegion(out, "TOC", tableOfContents(out))
}

// replaceRegion swaps what lies between <!-- BEGIN name --> and
// <!-- END name -->, markers included in neither.
func replaceRegion(src, name, body string) (string, error) {
	begin := "<!-- BEGIN " + name + " -->"
	end := "<!-- END " + name + " -->"
	i := strings.Index(src, begin)
	j := strings.Index(src, end)
	if i < 0 || j < 0 {
		return "", fmt.Errorf("missing %s / %s markers", begin, end)
	}
	if j < i {
		return "", fmt.Errorf("%s appears before %s", end, begin)
	}
	return src[:i+len(begin)] + "\n\n" + strings.TrimSpace(body) + "\n\n" + src[j:], nil
}

// modelsSection writes one section per category of the mode selector and one
// subsection per model, in knob order.
func modelsSection() string {
	var b strings.Builder
	b.WriteString("Every position of the MODEL selector, in knob order; a model in two\n")
	b.WriteString("categories is listed in both. Per model: its bank as programmed for it,\n")
	b.WriteString("a still, an animated loop, its description (the Info overlay's text) and\n")
	b.WriteString("its equations. Images are captured by `uitool portraits`.\n")

	seen := map[string]bool{}
	for _, g := range attractor.Catalog() {
		fmt.Fprintf(&b, "\n### %s\n\n", g.Label)

		// A compact index of the category, so the contents can stay at
		// section depth without hiding sixty models behind it.
		links := make([]string, 0, len(g.Models))
		for _, m := range g.Models {
			links = append(links, fmt.Sprintf("[%s](#%s)", mdEscape(m.Label), anchor(m.Label)))
		}
		b.WriteString(strings.Join(links, " · ") + "\n")

		for _, m := range g.Models {
			if seen[m.Key] {
				fmt.Fprintf(&b, "\n#### %s\n\nSee [%s](#%s) above.\n", mdEscape(m.Label), mdEscape(m.Label), anchor(m.Label))
				continue
			}
			seen[m.Key] = true
			b.WriteString(modelEntry(m))
		}
	}
	return b.String()
}

func modelEntry(m attractor.CatalogModel) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n#### %s\n\n", mdEscape(m.Label))

	// The images a model can have. Every one is optional and included only if
	// it was captured, so a model with no parameters of its own simply has no
	// Parameters column rather than a broken image.
	//
	// The loops are not in the repository: they are on the media branch and
	// served by Pages, as the gallery is (make publish-gifs), so they are
	// linked there, and a model has one when it has a still — the file a
	// checkout does have, so this section reads the same in every clone.
	// Every picture is a link to the page showing what it pictures: the
	// model, or a variant with the controls that make it.
	//
	// path is the file that must exist for the picture to be shown, src
	// where it is served from, and href the page it opens.
	type shot struct{ head, alt, path, src, href string }
	still := filepath.Join(*modelImgDir, m.Key+".jpg")
	picture, _ := rackPortraitOf(m.Key)
	page := appLink(m.Key, picture.pageLink())
	shots := []shot{
		{mdEscape(m.Label), mdEscape(m.Label), still, still, page},
		{"animated", mdEscape(m.Label) + ", animated", still, *siteBase + "/" + filepath.ToSlash(filepath.Join(*modelImgDir, m.Key+".gif")), page},
	}
	// Named variants: a second face of the same model that a still cannot
	// show at the same time as the first. The turtle's is the big one — the
	// same walk in two dimensions and in three are different figures.
	for _, v := range modelVariants[m.Key] {
		p := filepath.Join(*modelImgDir, m.Key+"-"+v.suffix+".jpg")
		shots = append(shots, shot{v.head, mdEscape(m.Label) + " — " + v.head, p, p, appLink(m.Key, v.link)})
	}
	// The model's bank as it stands for THIS model, over the figures and the
	// full width of the page: a twelve-column bank in a third of a table row
	// was too small to read.
	if p := filepath.Join(*modelImgDir, m.Key+"-params.jpg"); fileExists(p) {
		fmt.Fprintf(&b, "[![%s parameters](%s)](%s)\n\n", mdEscape(m.Label), p, appLink(m.Key, ""))
	}

	var have []shot
	for _, s := range shots {
		if fileExists(s.path) {
			have = append(have, s)
		}
	}
	if len(have) > 0 {
		var heads, seps, cells []string
		for _, s := range have {
			heads = append(heads, s.head)
			seps = append(seps, "---")
			cells = append(cells, fmt.Sprintf("[![%s](%s)](%s)", s.alt, s.src, s.href))
		}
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

// splitDescription separates the prose from the equations the descriptions
// carry after a blank line, so the equations can be set as a code block and
// keep their line breaks — in a paragraph they would run together.
func splitDescription(d string) (prose, equations string) {
	d = strings.TrimSpace(d)
	// The last blank line: the prose before the equations may be more than
	// one paragraph.
	i := strings.LastIndex(d, "\n\n")
	if i < 0 {
		return d, ""
	}
	head, tail := strings.TrimSpace(d[:i]), strings.TrimSpace(d[i+2:])
	// Only a trailing block that looks like equations is set as code; the
	// scope modes use the same separator for a second paragraph of prose.
	if looksLikeEquations(tail) {
		return head, tail
	}
	return d, ""
}

func looksLikeEquations(s string) bool {
	if s == "" {
		return false
	}
	for line := range strings.SplitSeq(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !strings.Contains(line, "=") {
			return false
		}
	}
	return true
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

// modulesSection writes the module reference from the manifest. Absent a
// manifest it says so rather than writing an empty section, because an empty
// section reads like "there are no modules".
func modulesSection() string {
	path := filepath.Join(*moduleImgD, "modules.json")
	data, err := os.ReadFile(path) //nolint:gosec // a generated manifest at a path this command owns
	if err != nil {
		return "_No module manifest yet — run `go run . uitool modules` against a\n" +
			"running tab to capture the rack._"
	}
	var mods []panelModule
	if err := json.Unmarshal(data, &mods); err != nil {
		return "_Module manifest could not be read: " + err.Error() + "._"
	}
	var b strings.Builder
	b.WriteString("Every module, captured from the running rack by `uitool modules`. Each\n")
	b.WriteString("description is the module header's tooltip; addresses are\n")
	b.WriteString("bay.column.row. Expand **Controls** for every cell's tooltip.\n")
	left := true
	for _, m := range mods {
		fmt.Fprintf(&b, "\n### %s\n\n", mdEscape(m.Label))
		desc := tableText(m.Title)
		w, h := imageSize(m.Image)
		switch {
		case w > 0 && w <= moduleFloatMax:
			// Beside its text at its own size: every shot is the same height,
			// so the modules read at one scale, and the text wraps round the
			// shot instead of being squeezed into a table cell. Sides
			// alternate down the page.
			side := "left"
			if !left {
				side = "right"
			}
			left = !left
			fmt.Fprintf(&b, "<img src=\"%s\" alt=\"The %s module\" width=\"%d\" height=\"%d\" align=\"%s\">\n\n",
				m.Image, mdEscape(m.Label), w, h, side)
			b.WriteString(desc + "\n")
			b.WriteString(controlsList(m.Controls))
			b.WriteString("\n<br clear=\"all\">\n")
		case w > 0:
			// Too wide to share the row: across the page, over its text.
			fmt.Fprintf(&b, "![The %s module](%s)\n\n", mdEscape(m.Label), m.Image)
			b.WriteString(desc + "\n")
			b.WriteString(controlsList(m.Controls))
		default:
			b.WriteString(desc + "\n")
			b.WriteString(controlsList(m.Controls))
		}
	}
	return b.String()
}

// moduleFloatMax is the widest module shot set beside its text, in pixels:
// half of GitHub's 880-pixel content column, so the text keeps the other half.
const moduleFloatMax = 440

// imageSize is a JPEG's pixel size, or zeros when there is none.
func imageSize(path string) (w, h int) {
	if path == "" {
		return 0, 0
	}
	f, err := os.Open(path) //nolint:gosec // a module shot this tool wrote
	if err != nil {
		return 0, 0
	}
	defer f.Close() //nolint:errcheck // opened for reading only
	c, err := jpeg.DecodeConfig(f)
	if err != nil {
		return 0, 0
	}
	return c.Width, c.Height
}

// controlsList renders a module's cells: each one's label and its own tooltip,
// and under a rotary switch one line per detent.
//
// This is the reference the README did not have. Every one of these sentences
// was already written — they are what the panel says when you hover it — and
// none of them were anywhere in the documentation: of the 223 distinct
// explanations the app carries, the README repeated 22. A control surface whose
// only documentation is the control surface is fine until somebody wants to
// read about it before they have it open.
func controlsList(cs []panelControl) string {
	if len(cs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n<details><summary>Controls</summary>\n\n")
	told := map[string]bool{}
	for _, c := range cs {
		name, text := controlText(c)
		// A position of a bank with nothing on it for this model, and the
		// same cell told once already.
		if text == "" && len(c.Positions) == 0 || told[name+text] || strings.HasPrefix(text, "Unassigned") || strings.Contains(text, "this model has no parameter at this position") {
			continue
		}
		told[name+text] = true
		if text == "" {
			fmt.Fprintf(&b, "- **%s**\n", mdEscape(name))
		} else {
			fmt.Fprintf(&b, "- **%s** — %s\n", mdEscape(name), tableText(text))
		}
		// A position that only names itself goes on one line with the others
		// like it; one with something to say gets a line of its own. A
		// continuous knob's printed ends ("the lowest this knob goes") are
		// not positions at all, and are left out.
		var plain []string
		for _, p := range c.Positions {
			pl := strings.TrimSpace(p.Label)
			say := positionText(p.Title)
			switch {
			case strings.Contains(say, "this knob goes"):
			case say == "" || !strings.Contains(say, " — ") && len([]rune(say)) <= 24:
				if say == "" {
					say = pl
				}
				if say != "" {
					plain = append(plain, "`"+say+"`")
				}
			case pl == "":
				fmt.Fprintf(&b, "  - %s\n", tableText(say))
			default:
				fmt.Fprintf(&b, "  - `%s` — %s\n", pl, tableText(say))
			}
		}
		if len(plain) > 0 {
			fmt.Fprintf(&b, "  - %s\n", strings.Join(plain, " · "))
		}
	}
	b.WriteString("\n</details>\n")
	return b.String()
}

// positionText is a position's tooltip without the cell address it starts
// with ("5.1.3 · 500 mFS" is "500 mFS"): what is left is what the position
// says beyond its own name, if anything.
func positionText(t string) string {
	t = strings.TrimSpace(t)
	if i := strings.Index(t, " · "); i > 0 && strings.Trim(t[:i], "0123456789.abcdefghijklmnopqrstuvwxyz") == "" && strings.ContainsAny(t[:i], "0123456789") {
		t = strings.TrimSpace(t[i+len(" · "):])
	}
	return t
}

// tableOfContents lists every heading in the document at depth 2 and 3.
//
// Depth 4 is where the individual models are, and sixty of them would bury
// the sections they belong to; each category section carries its own inline
// index of them instead.
func tableOfContents(doc string) string {
	var b strings.Builder
	b.WriteString("<!-- generated by `uitool readme` — do not edit by hand -->\n")
	counts := map[string]int{}
	inFence := false
	for line := range strings.SplitSeq(doc, "\n") {
		if strings.HasPrefix(line, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		level, text := heading(line)
		// Every heading is counted, even the ones not listed: GitHub's anchor
		// numbering counts them all, so skipping them here would hand out the
		// wrong suffix to a later duplicate.
		if level == 0 {
			continue
		}
		slug := uniqueAnchor(text, counts)
		if level < 2 || level > 3 {
			continue
		}
		fmt.Fprintf(&b, "%s- [%s](#%s)\n", strings.Repeat("  ", level-2), mdEscape(text), slug)
	}
	return b.String()
}

// heading returns the level and text of an ATX heading line, or 0.
func heading(line string) (int, string) {
	if !strings.HasPrefix(line, "#") {
		return 0, ""
	}
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	if n > 6 || n >= len(line) || line[n] != ' ' {
		return 0, ""
	}
	return n, strings.TrimSpace(line[n+1:])
}

// uniqueAnchor is anchor() plus GitHub's duplicate suffixing: the second
// heading that slugs the same way gets -1, the third -2.
func uniqueAnchor(text string, counts map[string]int) string {
	base := anchor(text)
	n := counts[base]
	counts[base]++
	if n == 0 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, n)
}

// anchor slugs a heading the way GitHub does: strip the markdown, lowercase,
// drop everything that is not a letter, digit, underscore, hyphen or space,
// then turn spaces into hyphens.
//
// The punctuation rule is the one that matters here: an em dash is dropped but
// the spaces around it are not, so "FVF — Harmonic Wobbulator" becomes
// "fvf--harmonic-wobbulator", with the double hyphen.
func anchor(text string) string {
	text = stripInlineMarkdown(text)
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch {
		case r == ' ':
			b.WriteRune('-')
		case r == '-' || r == '_':
			b.WriteRune(r)
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// stripInlineMarkdown removes the emphasis, code and link syntax a heading may
// carry, keeping the text GitHub slugs.
func stripInlineMarkdown(s string) string {
	s = strings.NewReplacer("**", "", "`", "", "*", "", "_", "").Replace(s)
	// [text](href) → text
	for {
		i := strings.Index(s, "](")
		if i < 0 {
			break
		}
		open := strings.LastIndex(s[:i], "[")
		end := strings.Index(s[i:], ")")
		if open < 0 || end < 0 {
			break
		}
		s = s[:open] + s[open+1:i] + s[i+end+1:]
	}
	return s
}

// mdEscape protects the few characters that would otherwise be read as
// markup in a link label or a table cell.
func mdEscape(s string) string {
	return strings.NewReplacer("|", "\\|", "[", "\\[", "]", "\\]").Replace(s)
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// appLink is the page showing model key, with set (link fields joined by
// '&') added when the link is for a particular setting of it.
func appLink(key, set string) string {
	if set != "" {
		key += "&" + set
	}
	return *siteBase + "/#" + key
}

// tableText flattens a description into something that survives a markdown
// table cell: no raw newlines, no pipes, and equations kept on their own
// lines as code rather than run together into a sentence.
func tableText(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	prose, equations := splitDescription(s)
	out := strings.ReplaceAll(mdEscape(prose), "\n", " ")
	if equations != "" {
		var lines []string
		for l := range strings.SplitSeq(equations, "\n") {
			if l = strings.TrimSpace(l); l != "" {
				lines = append(lines, "<code>"+mdEscape(l)+"</code>")
			}
		}
		out += "<br><br>" + strings.Join(lines, "<br>")
	}
	return out
}

// controlText is a cell's name and what it does: its tooltip without the
// cell's address, and for a readout, whose own text is whatever its digits
// stood at, the name its tooltip gives it.
func controlText(c panelControl) (name, text string) {
	name = strings.Join(strings.Fields(c.Label), " ")
	text = positionText(c.Title)
	if strings.Trim(text, "0123456789.abcdefghijklmnopqrstuvwxyz") == "" && strings.Count(text, ".") >= 2 {
		text = "" // an address and nothing else
	}
	if p := strings.SplitN(text, " / ", 4); len(p) == 4 && p[2] == "LED readout" {
		return p[1], p[3]
	}
	letters := strings.IndexFunc(name, unicode.IsLetter) >= 0
	if head, rest, ok := strings.Cut(text, " — "); ok && (!letters || strings.ContainsAny(name, "0123456789") || strings.HasSuffix(name, "--")) && len(head) < 40 {
		return head, rest
	}
	if !letters {
		name = "—"
	}
	return name, text
}

// equationsFenced is prose with a paragraph of it that is equations set as
// code.
func equationsFenced(prose string) string {
	paras := strings.Split(prose, "\n\n")
	for i, p := range paras {
		if looksLikeEquations(p) && strings.Contains(p, "\n") && !strings.Contains(p, ". ") {
			paras[i] = "```\n" + p + "\n```"
		}
	}
	return strings.Join(paras, "\n\n")
}
