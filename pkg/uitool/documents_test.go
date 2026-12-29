package uitool

import (
	"bytes"
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

const documentTestRoot = "../.."

func documentTestPages(t *testing.T) (*documentSet, map[string]string) {
	t.Helper()
	set, err := documentsRead(documentTestRoot)
	if err != nil {
		t.Fatal(err)
	}
	pages, err := documentPages(documentTestRoot)
	if err != nil {
		t.Fatal(err)
	}
	return set, pages
}

func documentTestTree(t *testing.T, page string) *html.Node {
	t.Helper()
	tree, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestEveryDocumentHasAPageTheIndexLeadsTo(t *testing.T) {
	set, pages := documentTestPages(t)
	index := map[string]int{}
	list := nodeFind(documentTestTree(t, pages[documentIndex]), func(n *html.Node) bool { return n.DataAtom == atom.Main })
	for n := range list.Descendants() {
		if n.DataAtom == atom.A {
			index[nodeAttribute(n, "href")]++
		}
	}
	count := 0
	for source := range repositoryPages(t, documentTestRoot) {
		if !strings.HasPrefix(source, "docs/") && !strings.HasPrefix(source, "manual/") {
			continue
		}
		count++
		d := set.bySource[source]
		if d == nil || pages[d.page] == "" {
			t.Errorf("%s has no page", source)
			continue
		}
		if d.title == "" || d.description == "" {
			t.Errorf("%s: title %q, description %q", source, d.title, d.description)
		}
		if n := index[documentAddress(d.page, "docs")]; n != 1 {
			t.Errorf("the index has %s %d times", d.page, n)
		}
	}
	if len(pages) != count+1 {
		t.Errorf("%d pages of %d documents and an index", len(pages), count)
	}
	if index["compare.html"] != 1 {
		t.Error("the index does not lead to the comparison page")
	}
}

// Every link and picture of every page leads to a page, a file or a place in
// this repository that is there.
func TestEveryLinkInTheDocumentPagesLeadsSomewhere(t *testing.T) {
	_, pages := documentTestPages(t)
	names := map[string]map[string]bool{}
	trees := map[string]*html.Node{}
	for page, text := range pages {
		names[page], trees[page] = map[string]bool{}, documentTestTree(t, text)
		for n := range trees[page].Descendants() {
			for _, a := range n.Attr {
				if a.Key == "id" && names[page][a.Val] {
					t.Errorf("%s: two places are named %q", page, a.Val)
				}
				if a.Key == "id" || a.Key == "name" && n.DataAtom == atom.A {
					names[page][a.Val] = true
				}
			}
		}
	}
	for source, text := range repositoryPages(t, documentTestRoot) {
		names[source] = pageAnchors(text)
	}
	there := func(file string) bool {
		_, err := os.Stat(filepath.Join(documentTestRoot, file))
		return pages[file] != "" || err == nil
	}
	models := attractor.CatalogKeys()
	checked := 0
	for page, tree := range trees {
		for n := range tree.Descendants() {
			for _, a := range n.Attr {
				if a.Key != "href" && a.Key != "src" {
					continue
				}
				checked++
				u, err := url.Parse(a.Val)
				if err != nil {
					t.Errorf("%s: %s: %v", page, a.Val, err)
					continue
				}
				to := page
				switch file, ours := strings.CutPrefix(a.Val, documentGitHub+"blob/main/"); {
				case ours:
					to, _, _ = strings.Cut(file, "#")
				case strings.HasPrefix(a.Val, *siteBase+"/"):
					if key, _, _ := strings.Cut(u.Fragment, "&"); u.Path == "/" && slices.Contains(models, key) && !there("models/"+key+".html") {
						t.Errorf("%s: %s has no page in models/", page, a.Val)
					}
					continue
				case u.Scheme != "" || u.Host != "":
					continue
				case u.Path != "":
					to = path.Join(path.Dir(page), u.Path)
					if strings.HasSuffix(u.Path, "/") {
						to = path.Join(to, "index.html")
					}
					if path.Ext(to) == ".md" {
						t.Errorf("%s: %s is markdown, which a browser shows as text", page, a.Val)
					}
				}
				if !there(to) {
					t.Errorf("%s: %s leads to no file", page, a.Val)
				}
				if known := names[to]; known != nil && u.Fragment != "" && !known[u.Fragment] {
					t.Errorf("%s: %s: no such place on %s", page, a.Val, to)
				}
			}
		}
	}
	if checked < 5000 {
		t.Errorf("only %d links checked", checked)
	}
}

// documentVoid are the elements that have no end tag.
var documentVoid = []string{"area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr"}

// documentTagsOpen names the first tag of text that is not closed in its place.
func documentTagsOpen(text string) string {
	var open []string
	for z := html.NewTokenizer(strings.NewReader(text)); ; {
		kind := z.Next()
		if kind == html.ErrorToken {
			return strings.Join(open, " ")
		}
		switch token := z.Token(); {
		case kind == html.StartTagToken || kind == html.SelfClosingTagToken:
			if !slices.Contains(documentVoid, token.Data) {
				open = append(open, token.Data)
			}
		case kind == html.EndTagToken:
			if len(open) == 0 || open[len(open)-1] != token.Data {
				return "</" + token.Data + "> after " + strings.Join(open, " ")
			}
			open = open[:len(open)-1]
		}
	}
}

// documentTagsWritten counts the HTML elements written into markdown, by what
// its own reader takes for HTML.
func documentTagsWritten(markdown string) map[string]int {
	source := []byte(markdown)
	var written strings.Builder
	doc := goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser().Parse(text.NewReader(source))
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) { //nolint:errcheck // the walker returns none
		if entering {
			switch n := n.(type) {
			case *ast.RawHTML:
				written.Write(n.Segments.Value(source))
			case *ast.HTMLBlock:
				written.Write(n.Lines().Value(source))
			}
		}
		return ast.WalkContinue, nil
	})
	return documentTagsCount(written.String())
}

func documentTagsCount(text string) map[string]int {
	count := map[string]int{}
	for z := html.NewTokenizer(strings.NewReader(text)); ; {
		switch z.Next() {
		case html.ErrorToken:
			return count
		case html.StartTagToken, html.SelfClosingTagToken:
			count[z.Token().Data]++
		}
	}
}

// Each page is well formed, the markup of its markdown is too before the
// parser could mend it, and no HTML written into a document is lost or unknown.
func TestDocumentPagesAreWellFormed(t *testing.T) {
	set, pages := documentTestPages(t)
	for page, text := range pages {
		if wrong := documentTagsOpen(text); wrong != "" {
			t.Errorf("%s: %s", page, wrong)
		}
		if !strings.HasPrefix(text, "<!DOCTYPE html>") || strings.Count(text, "<h1") != 1 {
			t.Errorf("%s: no doctype, or %d first headings", page, strings.Count(text, "<h1"))
		}
	}
	written := 0
	for source, d := range set.bySource {
		markdown, err := set.markdown(source)
		if err != nil {
			t.Fatal(err)
		}
		markup, err := documentMarkup(markdown)
		if err != nil {
			t.Fatal(err)
		}
		if wrong := documentTagsOpen(string(markup)); wrong != "" {
			t.Errorf("%s: its markup: %s", source, wrong)
		}
		count := documentTagsCount(pages[d.page])
		for tag, n := range documentTagsWritten(markdown) {
			written += n
			if atom.Lookup([]byte(tag)) == 0 {
				t.Errorf("%s: <%s> is no tag, and a browser drops it: write it as code", source, tag)
			}
			if count[tag] < n {
				t.Errorf("%s: %d <%s> written, %d on its page", source, n, tag, count[tag])
			}
		}
	}
	if written < 1000 {
		t.Errorf("only %d tags found in the markdown", written)
	}
}

func TestDocumentAddresses(t *testing.T) {
	set, _ := documentTestPages(t)
	for _, c := range []struct{ source, link, want string }{
		{"docs/midi.md", "audio.md#links", "audio.html#links"},
		{"docs/midi.md", "models/README.md", "models/"},
		{"docs/midi.md", "#here", "#here"},
		{"docs/midi.md", "img/hero.jpg", "img/hero.jpg"},
		{"docs/midi.md", "video/four.sh", documentGitHub + "blob/main/docs/video/four.sh"},
		{"docs/midi.md", "../README.md#run", documentGitHub + "blob/main/README.md#run"},
		{"docs/midi.md", "../pkg/uitool", documentGitHub + "tree/main/pkg/uitool"},
		{"docs/midi.md", "../manual/keys.md", "../manual/keys.html"},
		{"docs/midi.md", documentGitHub + "blob/main/docs/osc.md#x", "osc.html#x"},
		{"docs/midi.md", documentGitHub + "issues", documentGitHub + "issues"},
		{"docs/midi.md", *siteBase + "/#lorenz&lw=2", *siteBase + "/#lorenz&lw=2"},
		{"docs/models/maps.md", "README.md", "./"},
		{"docs/models/maps.md", "../features.md", "../features.html"},
		{"docs/models/maps.md", *siteBase + "/docs/compare.html", "../compare.html"},
	} {
		if got, _ := set.address(c.link, c.source, path.Dir(documentPagePath(c.source))); got != c.want {
			t.Errorf("%s in %s is %s, want %s", c.link, c.source, got, c.want)
		}
	}
}

// documentTestFiles is a small repository with files in it.
func documentTestFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	base := map[string]string{
		"README.md": "# x\n\n## <a name=\"old\"></a>Where to read more\n\n**Play**\n\n- [One](docs/one.md)\n\n**Build**\n\n- [Models](docs/models/README.md)\n\n## End\n\n[Two](docs/two.md)\n",
		lookPath:    "", "docs/document.css": "", "manual/keys.md": "# Keys\n",
		"sitemap.xml": "<urlset>\n  <url><loc>" + *siteBase + "/</loc></url>\n</urlset>\n",
		"docs/one.md": "# One\n\n[three](three.md)\n", "docs/three.md": "# Three\n", "docs/ideas.md": "# Ideas :tada:\n\n## A `b_c` & d\n\n## A `b_c` & d\n",
		"docs/models/README.md": "# Models\n", "docs/models/maps.md": "# Maps\n",
	}
	maps.Copy(base, files)
	for name, text := range base {
		if err := pageWrite(filepath.Join(root, name), text); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// A document nobody listed is in the index: with the one that links it, in its
// folder's line, or at the end.
func TestDocumentGroupsTakeANewDocument(t *testing.T) {
	set, err := documentsRead(documentTestFiles(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	groups, err := set.groups()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, g := range groups {
		got = append(got, "/"+g.Title)
		for _, e := range g.Entries {
			got = append(got, e.Title)
			for _, p := range e.Parts {
				got = append(got, "-"+p.Title)
			}
		}
	}
	if want := []string{"/Play", "One", "Three", "/Build", "Models", "-Maps", "/More", "Ideas 🎉", "Keys"}; !slices.Equal(got, want) {
		t.Errorf("groups %q, want %q", got, want)
	}
	var ids []string
	for n := range set.bySource["docs/ideas.md"].body.Descendants() {
		if n.DataAtom == atom.H2 {
			ids = append(ids, nodeAttribute(n, "id"))
		}
	}
	if want := []string{"a-b_c--d", "a-b_c--d-1"}; !slices.Equal(ids, want) {
		t.Errorf("ids %q, want %q", ids, want)
	}
}

func TestDocumentsWriteOverNothingElse(t *testing.T) {
	root := documentTestFiles(t, nil)
	var listed []byte
	for range 2 {
		pages, err := documentPages(root)
		if err != nil {
			t.Fatal(err)
		}
		if err := documentsWrite(root, pages); err != nil {
			t.Fatal(err)
		}
		again, err := os.ReadFile(filepath.Join(root, "sitemap.xml")) //nolint:gosec // the test's own file
		if err != nil {
			t.Fatal(err)
		}
		if listed != nil && !bytes.Equal(listed, again) {
			t.Errorf("a second run changes the sitemap:\n%s", again)
		}
		listed = again
	}
	for _, address := range []string{"/", "/docs/", "/docs/ideas.html", "/docs/models/", "/manual/keys.html"} {
		if n := bytes.Count(listed, []byte("<loc>"+*siteBase+address+"</loc>")); n != 1 {
			t.Errorf("the sitemap has %s %d times", address, n)
		}
	}
	for file, text := range map[string]string{"docs/one.html": "mine", "docs/index.md": "# Index\n", "README.md": "# No list\n"} {
		root := documentTestFiles(t, map[string]string{file: text})
		pages, err := documentPages(root)
		if err == nil {
			err = documentsWrite(root, pages)
		}
		if err == nil {
			t.Errorf("no error with %s in the way", file)
		}
	}
}
