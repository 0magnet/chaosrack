package ansi

import (
	"html"
	"strings"
)

// The scanner here replaces bluemonday and the golang.org/x/net/html tokenizer,
// whose tables are a large share of a TinyGo build. It splits HTML as they do.

// htmlRawText are the elements whose content has no tags in it. It has no
// entities either where the value is true.
var htmlRawText = map[string]bool{
	"iframe": true, "noembed": true, "noframes": true, "noscript": true, "plaintext": true,
	"script": true, "style": true, "textarea": false, "title": false, "xmp": true,
}

// htmlHidden are the elements whose content is dropped along with their tags.
var htmlHidden = map[string]bool{
	"frame": true, "frameset": true, "iframe": true, "noembed": true, "noframes": true,
	"noscript": true, "nostyle": true, "object": true, "title": true,
}

type htmlAttr struct{ key, value string }

// stripTags removes every HTML tag from s and keeps the text between them, with
// its entities as they are.
func stripTags(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	scanHTML(s, func(text string) { b.WriteString(text) }, func(string, []htmlAttr) {})
	return b.String()
}

// keepImages removes all HTML from s other than images, and line breaks if they
// are asked for. A '<' in the result always starts one of those.
func keepImages(s string, breaks bool) string {
	var b strings.Builder
	b.Grow(len(s))
	scanHTML(s, func(text string) {
		b.WriteString(strings.ReplaceAll(text, "<", "&lt;"))
	}, func(name string, attrs []htmlAttr) {
		switch {
		case name == "br" && breaks:
			b.WriteString("<br>")
		case name == "img":
			var kept string
			for _, a := range attrs {
				if a.key == "src" || a.key == "alt" {
					kept += " " + a.key + `="` + html.EscapeString(a.value) + `"`
				}
			}
			if kept != "" {
				b.WriteString("<img" + kept + ">")
			}
		}
	})
	return b.String()
}

// scanHTML calls text for each piece of text in s that is shown, and tag for
// each start tag outside of hidden elements.
func scanHTML(s string, text func(string), tag func(name string, attrs []htmlAttr)) {
	hidden := 0
	start := 0
	flush := func(end int) {
		if hidden == 0 && end > start {
			text(s[start:end])
		}
	}
	for i := 0; i < len(s); {
		if s[i] != '<' || i+1 == len(s) || !opensTag(s[i+1:]) {
			i++
			continue
		}
		flush(i)
		closing := s[i+1] == '/'
		if !closing && !isLetter(s[i+1]) || closing && !isLetter(s[i+2]) {
			i = skipComment(s, i)
			start = i
			continue
		}
		name, attrs, end := parseTag(s, i, closing)
		if end < 0 {
			return // The rest is part of a tag that does not end.
		}
		i, start = end, end
		if closing {
			if htmlHidden[name] && hidden > 0 {
				hidden--
			}
			continue
		}
		if hidden == 0 {
			tag(name, attrs)
		}
		if htmlHidden[name] && s[end-2] != '/' {
			hidden++
		}
		if literal, ok := htmlRawText[name]; ok {
			i = rawTextEnd(s, i, name)
			switch {
			case name == "script" || name == "style":
				// Code is not text.
			case hidden == 0 && literal:
				// An entity here is shown as it is written.
				text(strings.ReplaceAll(s[start:i], "&", "&amp;"))
			default:
				flush(i)
			}
			start = i
		}
	}
	flush(len(s))
}

// opensTag reports whether a '<' before s begins a tag rather than being text,
// as in "a < b".
func opensTag(s string) bool {
	if s[0] == '/' {
		return len(s) > 1
	}
	return s[0] == '!' || s[0] == '?' || isLetter(s[0])
}

// skipComment returns the end of the comment, or of what is taken for one, that
// starts at i.
func skipComment(s string, i int) int {
	rest, ok := strings.CutPrefix(s[i:], "<!--")
	if !ok {
		if end := strings.IndexByte(s[i:], '>'); end >= 0 {
			return i + end + 1
		}
		return len(s)
	}
	i += len("<!--")
	for _, short := range []string{">", "->"} {
		if strings.HasPrefix(rest, short) {
			return i + len(short)
		}
	}
	end := len(s)
	for _, long := range []string{"-->", "--!>"} {
		if at := strings.Index(rest, long); at >= 0 {
			end = min(end, i+at+len(long))
		}
	}
	return end
}

// rawTextEnd returns where the closing tag of the raw text element name is.
func rawTextEnd(s string, i int, name string) int {
	if name == "plaintext" {
		return len(s)
	}
	for ; i < len(s); i++ {
		end := i + len("</") + len(name)
		if end < len(s) && s[i] == '<' && s[i+1] == '/' &&
			strings.EqualFold(s[i+2:end], name) && (isSpace(s[end]) || s[end] == '/' || s[end] == '>') {
			return i
		}
	}
	return len(s)
}

// parseTag returns the name and the attributes of the tag at i and the index
// after it, which is -1 if the tag does not end.
func parseTag(s string, i int, closing bool) (string, []htmlAttr, int) {
	i++
	if closing {
		i++
	}
	start := i
	for i < len(s) && !isSpace(s[i]) && s[i] != '/' && s[i] != '>' {
		i++
	}
	name := strings.ToLower(s[start:i])
	var attrs []htmlAttr
	for {
		for i < len(s) && isSpace(s[i]) {
			i++
		}
		if i == len(s) {
			return name, nil, -1
		}
		if s[i] == '>' {
			return name, attrs, i + 1
		}
		var a htmlAttr
		a, i = parseAttr(s, i)
		if a.key != "" {
			attrs = append(attrs, a)
		}
	}
}

// parseAttr returns the attribute at i, whose key is empty for a lone '/', and
// the index after it.
func parseAttr(s string, i int) (htmlAttr, int) {
	start := i
	for i < len(s) && !isSpace(s[i]) && s[i] != '/' && s[i] != '>' && (s[i] != '=' || i == start) {
		i++
	}
	a := htmlAttr{key: strings.ToLower(s[start:i])}
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	if i == len(s) || s[i] != '=' {
		if i < len(s) && s[i] == '/' {
			i++
		}
		return a, i
	}
	i++
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	if i == len(s) || s[i] == '>' {
		return a, i
	}
	start = i
	if quote := s[i]; quote == '"' || quote == '\'' {
		end := strings.IndexByte(s[i+1:], quote)
		if end < 0 {
			return a, len(s)
		}
		a.value = html.UnescapeString(s[start+1 : start+1+end])
		return a, start + 1 + end + 1
	}
	for i < len(s) && !isSpace(s[i]) && s[i] != '>' {
		i++
	}
	a.value = html.UnescapeString(s[start:i])
	return a, i
}

func isLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\r' || c == '\t' || c == '\f'
}
