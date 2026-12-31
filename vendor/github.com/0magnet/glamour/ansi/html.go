package ansi

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"regexp"
	"strings"

	xansi "github.com/charmbracelet/x/ansi"
	"github.com/yuin/goldmark/ast"

	"github.com/0magnet/glamour/internal/controls"
)

// htmlLineBreak matches a <br> tag along with the newlines next to it, as those
// are kept in HTML blocks and would add empty lines.
var htmlLineBreak = regexp.MustCompile(`(?i)([ \t]*\n)?[ \t]*<br/?>([ \t]*\n)?`)

// htmlElement renders the text and the images of a piece of HTML.
type htmlElement struct {
	HTML  string
	Style StylePrimitive
}

// Render renders an htmlElement.
func (e *htmlElement) Render(w io.Writer, ctx RenderContext) error {
	// Only images and line breaks are left as tags, see keepImages.
	source := strings.TrimSpace(htmlLineBreak.ReplaceAllString(keepImages(e.HTML, true), "\n"))
	render := func(el ElementRenderer) error {
		if err := el.Render(w, ctx); err != nil {
			return fmt.Errorf("glamour: error rendering HTML: %w", err)
		}
		return nil
	}
	for source != "" {
		text, rest, found := strings.Cut(source, "<")
		if text != "" {
			// Decoding entities can make a command.
			token := controls.Remove(html.UnescapeString(text))
			if err := render(&literalElement{Token: token, Style: e.Style}); err != nil {
				return err
			}
		}
		if !found {
			break
		}
		_, attrs, end := parseTag("<"+rest, 0, false)
		if err := render(htmlImage(ctx, attrs)); err != nil {
			return err
		}
		source = rest[end-1:]
	}
	return nil
}

// htmlImage returns the image of an <img> tag with attrs.
func htmlImage(ctx RenderContext, attrs []htmlAttr) *ImageElement {
	image := &ImageElement{BaseURL: ctx.options.BaseURL}
	for _, attr := range attrs {
		switch value := controls.Remove(attr.value); attr.key {
		case "src":
			image.URL = lineBreaks.Replace(strings.TrimSpace(value))
		case "alt":
			image.Text = strings.Join(strings.Fields(value), " ")
		}
	}
	image.TextOnly = image.URL == ""
	return image
}

// htmlBlockElement renders an HTML block on a line of its own.
type htmlBlockElement struct {
	content ElementRenderer
	newLine *newLineElement
}

// Render renders an htmlBlockElement.
func (e *htmlBlockElement) Render(w io.Writer, ctx RenderContext) error {
	var b bytes.Buffer
	if err := e.content.Render(&b, ctx); err != nil {
		return fmt.Errorf("glamour: error rendering HTML: %w", err)
	}

	// A comment shows nothing, and some images start a line themselves.
	if b.Len() > 0 && b.Bytes()[0] != '\n' {
		if err := e.newLine.Render(w, ctx); err != nil {
			return err
		}
	}
	if _, err := b.WriteTo(w); err != nil {
		return fmt.Errorf("glamour: error writing HTML: %w", err)
	}
	return nil
}

// newLineElement starts a new line for node, unless it is at the start of one or
// nothing comes before it in its block.
type newLineElement struct {
	node   ast.Node
	source []byte
}

// Render renders a newLineElement.
func (e *newLineElement) Render(w io.Writer, ctx RenderContext) error {
	if !e.needed(ctx) {
		return nil
	}
	_, err := renderText(w, ctx.blockStack.Current().Style.StylePrimitive, "\n")
	return err
}

func (e *newLineElement) needed(ctx RenderContext) bool {
	if onNewLine(ctx) {
		return false
	}
	// Otherwise only the marker of a list item or a prefix is there.
	return followsShown(e.node, e.source)
}

// followsShown reports whether a block before node, in the same parent, is
// shown.
func followsShown(node ast.Node, source []byte) bool {
	prev := node.PreviousSibling()
	for prev != nil && showsNothing(prev, source) {
		prev = prev.PreviousSibling()
	}
	return prev != nil
}

// onNewLine reports whether nothing is on the last line of the current block.
func onNewLine(ctx RenderContext) bool {
	written := ctx.blockStack.Current().Block.Bytes()
	return xansi.Strip(string(written[bytes.LastIndexByte(written, '\n')+1:])) == ""
}

// showsNothing reports whether node is a block without any output, such as a
// comment.
func showsNothing(node ast.Node, source []byte) bool {
	if n, ok := node.(*ast.HTMLBlock); ok {
		return strings.TrimSpace(keepImages(string(n.Text(source)), false)) == "" //nolint: staticcheck
	}
	return node.Kind() == ast.KindLinkReferenceDefinition
}
