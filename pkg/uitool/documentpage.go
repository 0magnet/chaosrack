// A document's markdown as the tree of its page, and the page around it
// (documents.go).

package uitool

import (
	"bytes"
	htmpl "html/template"
	"image"
	_ "image/gif" // the sizes of the pictures
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	emoji "github.com/yuin/goldmark-emoji"
	"github.com/yuin/goldmark/extension"
	markdownhtml "github.com/yuin/goldmark/renderer/html"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// documentServed are the files of docs/ a browser shows, which a page links on
// the site. Any other file is linked on GitHub.
var documentServed = []string{".jpg", ".png", ".gif", ".svg", ".mp4", ".webm", ".html"}

// documentMarkup is markdown as HTML, read as GitHub reads it: with tables, bare
// addresses, emoji, and the HTML written into it.
func documentMarkup(markdown string) ([]byte, error) {
	var text bytes.Buffer
	reader := goldmark.New(goldmark.WithExtensions(extension.GFM, emoji.Emoji), goldmark.WithRendererOptions(markdownhtml.WithUnsafe()))
	err := reader.Convert([]byte(markdown), &text)
	return text.Bytes(), err
}

// documentTree is markdown as a tree of HTML under a <main>, its headings with
// the ids GitHub gives them. Comments are left out.
func documentTree(markdown string) (*html.Node, error) {
	text, err := documentMarkup(markdown)
	if err != nil {
		return nil, err
	}
	body := &html.Node{Type: html.ElementNode, Data: "main", DataAtom: atom.Main}
	nodes, err := html.ParseFragment(bytes.NewReader(text), body)
	if err != nil {
		return nil, err
	}
	for _, n := range nodes {
		body.AppendChild(n)
	}
	counts := map[string]int{}
	for _, n := range nodesAll(body) {
		switch {
		case n.Type == html.CommentNode:
			n.Parent.RemoveChild(n)
		case headingLevel(n) > 0:
			nodeAttributeSet(n, "id", anchorNumbered(anchorSlug(nodeText(n)), counts))
		}
	}
	return body, nil
}

func headingLevel(n *html.Node) int {
	return slices.Index([]atom.Atom{atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6}, n.DataAtom) + 1
}

// nodesAll are the nodes under n, in order.
func nodesAll(n *html.Node) []*html.Node { return slices.Collect(n.Descendants()) }

// nodeFind is the first node under n that wanted says yes to, or nil.
func nodeFind(n *html.Node, wanted func(*html.Node) bool) *html.Node {
	for below := range n.Descendants() {
		if wanted(below) {
			return below
		}
	}
	return nil
}

func nodeAttribute(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func nodeAttributeSet(n *html.Node, key, value string) {
	for i := range n.Attr {
		if n.Attr[i].Key == key {
			n.Attr[i].Val = value
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: key, Val: value})
}

// nodeText is the text under n on one line.
func nodeText(n *html.Node) string {
	var b strings.Builder
	for below := range n.Descendants() {
		if below.Type == html.TextNode {
			b.WriteString(below.Data)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// relink turns the links and pictures under n, as source has them, into those
// of a page in pageDir. It returns the pages of the site's documents it links.
func (set *documentSet) relink(n *html.Node, source, pageDir string) []string {
	var linked []string
	for below := range n.Descendants() {
		for i, a := range below.Attr {
			if a.Key != "href" && a.Key != "src" {
				continue
			}
			address, page := set.address(a.Val, source, pageDir)
			below.Attr[i].Val = address
			if page != "" {
				linked = append(linked, page)
			}
		}
	}
	return linked
}

// address is a link of source as a page in pageDir has it, and the page of the
// documents it leads to, if it does.
func (set *documentSet) address(link, source, pageDir string) (address, page string) {
	u, err := url.Parse(link)
	if err != nil {
		return link, ""
	}
	target := path.Join(path.Dir(source), u.Path)
	switch file, ours := strings.CutPrefix(link, documentGitHub+"blob/main/"); {
	case ours:
		target, _, _ = strings.Cut(file, "#")
		if set.bySource[target] == nil {
			return link, ""
		}
	case u.Scheme != "" || u.Host != "":
		if file, ours := strings.CutPrefix(link, *siteBase+"/"); ours && file == comparePagePath {
			return documentAddress(comparePagePath, pageDir), comparePagePath
		}
		return link, ""
	case u.Path == "":
		return link, ""
	}
	fragment := ""
	if u.Fragment != "" {
		fragment = "#" + u.EscapedFragment()
	}
	if d := set.bySource[target]; d != nil {
		return documentAddress(d.page, pageDir) + fragment, d.page
	}
	if strings.HasPrefix(target, "docs/") && slices.Contains(documentServed, path.Ext(target)) {
		return fromPage(pageDir, target) + fragment, ""
	}
	kind := "blob"
	if st, err := os.Stat(filepath.Join(set.root, target)); err == nil && st.IsDir() {
		kind = "tree"
	}
	return documentGitHub + kind + "/main/" + target + fragment, ""
}

// picturesSize gives every picture its width and height, so that the text does
// not move as they load, and has a browser load them as they come into view.
func (set *documentSet) picturesSize(n *html.Node, pageDir string) {
	for img := range n.Descendants() {
		if img.DataAtom != atom.Img {
			continue
		}
		nodeAttributeSet(img, "loading", "lazy")
		wide, _ := strconv.Atoi(nodeAttribute(img, "width"))  //nolint:errcheck // 0 without one
		high, _ := strconv.Atoi(nodeAttribute(img, "height")) //nolint:errcheck // 0 without one
		if wide > 0 {
			nodeAttributeSet(img, "class", "sized")
		}
		if wide > 0 && high > 0 {
			continue
		}
		file, ours := strings.CutPrefix(nodeAttribute(img, "src"), *siteBase+"/")
		if !ours {
			file = path.Join(pageDir, file)
		}
		w, h := pictureSize(filepath.Join(set.root, file))
		switch {
		case w == 0 || h == 0:
			// The look's height:auto would undo a height alone.
			if high > 0 {
				nodeAttributeSet(img, "style", "height:"+strconv.Itoa(high)+"px")
			}
			continue
		case wide > 0:
			w, h = wide, (h*wide+w/2)/w
		case high > 0:
			w, h = (w*high+h/2)/h, high
		}
		nodeAttributeSet(img, "width", strconv.Itoa(w))
		nodeAttributeSet(img, "height", strconv.Itoa(h))
	}
}

// pictureSize is a picture file's size, or 0, 0 without one it can read.
func pictureSize(file string) (w, h int) {
	f, err := os.Open(file) //nolint:gosec // a picture of the site
	if err != nil {
		return 0, 0
	}
	defer f.Close() //nolint:errcheck // only read
	c, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0
	}
	return c.Width, c.Height
}

// tablesScroll puts every table in a box that scrolls sideways, and takes away
// a head with nothing in it, which markdown cannot leave out.
func tablesScroll(n *html.Node) {
	for _, table := range nodesAll(n) {
		if table.DataAtom != atom.Table {
			continue
		}
		head := nodeFind(table, func(n *html.Node) bool { return n.DataAtom == atom.Thead })
		if head != nil && nodeText(head) == "" && nodeFind(head, func(n *html.Node) bool { return n.DataAtom == atom.Img }) == nil {
			head.Parent.RemoveChild(head)
		}
		box := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div, Attr: []html.Attribute{{Key: "class", Val: "scroll"}}}
		table.Parent.InsertBefore(box, table)
		table.Parent.RemoveChild(table)
		box.AppendChild(table)
	}
}

// documentDescription is the start of the first paragraph that says something:
// a line of links does not, nor does the way back at the head of a document.
func documentDescription(body *html.Node) string {
	for p := range body.Descendants() {
		if p.DataAtom != atom.P {
			continue
		}
		text, linked := nodeText(p), 0
		for a := range p.Descendants() {
			if a.DataAtom != atom.A {
				continue
			}
			name := nodeText(a)
			linked += utf8.RuneCountInString(name)
			if strings.HasPrefix(name, "←") {
				text = strings.TrimSpace(strings.Replace(text, name, "", 1))
			}
		}
		if n := utf8.RuneCountInString(text); n >= 30 && linked < n/2 {
			return blurb(text)
		}
	}
	return ""
}

// documentView is a page for the template.
type documentView struct {
	Title, Description, Canonical, Image string
	Source, Markdown                     string // the document, and its address on GitHub
	Start, Index, Icon                   string // the site's start page, the index and the icon, from here
	Folder, FolderTitle                  string // the page of the document's folder, if it has one
	Manual                               string // the manual on the rack, for one of its chapters
	CSS                                  htmpl.CSS
	Body                                 htmpl.HTML
	Groups                               []documentGroup
	Models                               string
	Count                                int
}

func documentViewOf(page, source, css string) documentView {
	dir := path.Dir(page)
	return documentView{
		Canonical: documentCanonical(page), Image: *siteBase + "/docs/img/hero.jpg",
		Source: source, Markdown: documentGitHub + "blob/main/" + source,
		Start: documentAddress("index.html", dir), Index: documentAddress(documentIndex, dir), Icon: fromPage(dir, "assets/favicon.svg"),
		CSS: htmpl.CSS(css), //nolint:gosec // our own stylesheet, not user input
	}
}

func (set *documentSet) documentHTML(d *document, css string) (string, error) {
	var body bytes.Buffer
	if err := html.Render(&body, d.body); err != nil {
		return "", err
	}
	v := documentViewOf(d.page, d.source, css)
	v.Title, v.Description = d.title, d.description
	for _, other := range set.bySource {
		if other != d && d.description != "" && other.description == d.description {
			v.Description = d.title + ". " + d.description
			break
		}
	}
	dir := path.Dir(d.page)
	if head := set.byPage[path.Join(dir, "index.html")]; head != nil && head != d {
		v.Folder, v.FolderTitle = documentAddress(head.page, dir), head.title
	}
	if dir == "manual" {
		v.Manual = v.Start + "?manual"
	}
	v.Body = htmpl.HTML(body.String()) //nolint:gosec // our own documents, not user input
	out, err := render(documentTemplate, v)
	return string(out), err
}

func documentIndexHTML(groups []documentGroup, count int, css string) (string, error) {
	v := documentViewOf(documentIndex, documentFront, css)
	v.Title, v.Groups, v.Count, v.Models = "Documents", groups, count, documentAddress("models/index.html", "docs")
	v.Description = "How chaosrack works, how to install and play it, every model and every module, and the operator's manual."
	out, err := render(documentTemplate, v)
	return string(out), err
}

var documentTemplate = htmpl.Must(htmpl.New("document").Funcs(htmpl.FuncMap{
	"generated": func(source string) htmpl.HTML {
		return htmpl.HTML(documentGenerated + source + ", do not edit by hand -->") //nolint:gosec // our own text
	},
}).Parse(`<!DOCTYPE html>
{{generated .Source}}
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} · chaosrack</title>
<meta name="description" content="{{.Description}}">
<link rel="canonical" href="{{.Canonical}}">
<link rel="icon" type="image/svg+xml" href="{{.Icon}}">
<meta property="og:type" content="article">
<meta property="og:title" content="{{.Title}} · chaosrack">
<meta property="og:description" content="{{.Description}}">
<meta property="og:url" content="{{.Canonical}}">
<meta property="og:image" content="{{.Image}}">
<style>
{{.CSS}}</style>
</head>
<body>
<nav><span><a href="{{.Start}}">chaosrack</a> › {{if .Groups}}documents{{else}}<a href="{{.Index}}">documents</a>{{if .Folder}} › <a href="{{.Folder}}">{{.FolderTitle}}</a>{{end}}{{end}}</span>
{{- if .Manual}} <a href="{{.Manual}}">The manual on the rack, beside its controls</a>{{end}}</nav>
{{if .Groups}}<main>
<h1>Documents</h1>
<p>All {{.Count}} documents of chaosrack. <a href="{{.Start}}">Open the rack</a> to play it, or see <a href="{{.Models}}">a page for each model</a>.</p>
{{range .Groups}}<h2>{{.Title}}</h2>
<ul class="documents">
{{range .Entries}}<li><a href="{{.Address}}">{{.Title}}</a>{{if .Description}}<span>{{.Description}}</span>{{end}}
{{- if .Parts}}<div class="parts">{{range $i, $part := .Parts}}{{if $i}} · {{end}}<a href="{{.Address}}">{{.Title}}</a>{{end}}</div>{{end}}</li>
{{end}}</ul>
{{end}}</main>{{else}}{{.Body}}{{end}}
<footer><a href="{{.Markdown}}">{{if .Groups}}The front page{{else}}This page{{end}} on GitHub</a>, as markdown{{if not .Groups}} · <a href="{{.Index}}">All documents</a>{{end}}</footer>
</body>
</html>
`))
