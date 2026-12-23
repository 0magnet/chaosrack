package uitool

import (
	iofs "io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

var (
	linkInMarkdown = regexp.MustCompile(`\]\(<?([^)\s>]+)>?(?:\s+"[^"]*")?\)`)
	linkInHTML     = regexp.MustCompile(`(?:href|src)="([^"]+)"`)
	anchorInHTML   = regexp.MustCompile(`<a (?:name|id)="([^"]+)"`)
	codeInline     = regexp.MustCompile("`[^`\n]*`")
)

// proseLines are a page's lines outside its fenced code.
func proseLines(doc string) []string {
	var out []string
	fenced := false
	for line := range strings.SplitSeq(doc, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			continue
		}
		if !fenced {
			out = append(out, line)
		}
	}
	return out
}

// pageAnchors are what a link can name on a page: its headings as GitHub slugs
// them, and the anchors written into it.
func pageAnchors(doc string) map[string]bool {
	out := map[string]bool{}
	counts := map[string]int{}
	for _, line := range proseLines(doc) {
		if level, text := heading(line); level > 0 {
			out[uniqueAnchor(text, counts)] = true
		}
		for _, m := range anchorInHTML.FindAllStringSubmatch(line, -1) {
			out[m[1]] = true
		}
	}
	return out
}

// pageLinks are the targets of a page's links and pictures.
func pageLinks(doc string) []string {
	var out []string
	prose := codeInline.ReplaceAllString(strings.Join(proseLines(doc), "\n"), "``")
	for _, re := range []*regexp.Regexp{linkInMarkdown, linkInHTML} {
		for _, m := range re.FindAllStringSubmatch(prose, -1) {
			out = append(out, strings.ReplaceAll(m[1], "&amp;", "&"))
		}
	}
	return out
}

// repositoryPages are the repository's own Markdown files, by path from root.
func repositoryPages(t *testing.T, root string) map[string]string {
	t.Helper()
	pages := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d iofs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name := d.Name(); d.IsDir() && path != root && (name == "vendor" || name == "node_modules" || strings.HasPrefix(name, ".")) {
			return filepath.SkipDir
		}
		if d.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		b, err := os.ReadFile(path) //nolint:gosec // a page of this repository
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		pages[filepath.ToSlash(rel)] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return pages
}

// Every relative link and picture of every page leads to a file that is there,
// and to a heading or an anchor that is on it. A link into the rack names a
// model it has.
func TestEveryLinkInThePagesLeadsSomewhere(t *testing.T) {
	const root = "../.."
	pages := repositoryPages(t, root)
	if len(pages) < 40 {
		t.Fatalf("found only %d pages", len(pages))
	}
	anchors := map[string]map[string]bool{}
	for path, doc := range pages {
		anchors[path] = pageAnchors(doc)
	}
	models := attractor.CatalogKeys()
	for path, doc := range pages {
		for _, link := range pageLinks(doc) {
			u, err := url.Parse(link)
			if err != nil {
				t.Errorf("%s: %s: %v", path, link, err)
				continue
			}
			if u.Host == "chaosrack.magnetosphere.net" && u.Path == "/" && u.Fragment != "" {
				model, _, _ := strings.Cut(u.Fragment, "&")
				if !slices.Contains(models, model) && !strings.Contains(model, "=") {
					t.Errorf("%s: %s opens a model the rack does not have", path, link)
				}
			}
			if u.Scheme != "" || u.Host != "" {
				continue
			}
			to := path
			if u.Path != "" {
				to = filepath.ToSlash(filepath.Join(filepath.Dir(path), u.Path))
				if _, err := os.Stat(filepath.Join(root, to)); err != nil {
					t.Errorf("%s: %s leads to no file", path, link)
					continue
				}
			}
			if known, page := anchors[to]; page && u.Fragment != "" && !known[u.Fragment] {
				t.Errorf("%s: %s: no such heading on %s", path, link, to)
			}
		}
	}
}

// The addresses of the old README's sections still land on the line of the
// front page that says where each went.
func TestTheFrontPageKeepsItsOldAnchors(t *testing.T) {
	front, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	have := pageAnchors(string(front))
	for _, a := range []string{
		"run", "compile-the-page-yourself", "--audio-on-windows-and-macos", "the-live-demo-with-this-machines-audio",
		"features", "models", "attractors", "maps", "solids", "geometry", "sequences", "scope", "embeddings", "audio", "math", "video",
		"controls-and-measurement", "remote-access", "the-rack", "physical-dimensions", "solid-models-stl", "recording",
		"camera", "synesthesia-scenes", "gallery", "audio-1", "fvf--harmonic-wobbulator", "testing--tooling", "build",
		"the-wasm-and-the-host-binary", "layout", "related--prior-art", "dependency-graph",
	} {
		if !have[a] {
			t.Errorf("README.md has no anchor %q", a)
		}
	}
}

// The front page is the first thing a visitor's connection has to carry.
func TestTheFrontPageIsLight(t *testing.T) {
	front, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	const most = 3 << 20
	var total int64
	seen := map[string]bool{}
	for _, link := range pageLinks(string(front)) {
		if seen[link] || !slices.Contains([]string{".jpg", ".png", ".gif", ".svg"}, filepath.Ext(link)) || strings.Contains(link, "://") {
			continue
		}
		seen[link] = true
		if st, err := os.Stat(filepath.Join("..", "..", link)); err == nil {
			total += st.Size()
		}
	}
	if total > most {
		t.Errorf("the pictures of README.md in the repository are %d KB, over %d KB", total>>10, most>>10)
	}
}

func TestPageAnchorsAndLinks(t *testing.T) {
	doc := "# Run\n\n<a name=\"old\"></a>**x** [a](b.md#c) `[no](link)`\n\n```\n# not one\n[no](code)\n```\n\n## Run\n<a href=\"d.md?e&amp;f\"><img src=\"g.jpg\"></a>\n"
	a := pageAnchors(doc)
	if !a["run"] || !a["run-1"] || !a["old"] || a["not-one"] {
		t.Errorf("anchors %v", a)
	}
	if got, want := pageLinks(doc), []string{"b.md#c", "d.md?e&f", "g.jpg"}; !slices.Equal(got, want) {
		t.Errorf("links %v, want %v", got, want)
	}
}
