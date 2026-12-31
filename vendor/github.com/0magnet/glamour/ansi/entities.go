package ansi

import (
	"html"

	"github.com/0magnet/glamour/internal/controls"
)

// unescapeEntities decodes the entities in s, and removes terminal commands
// again, as &#27; could otherwise start one.
func unescapeEntities(s string) string {
	return controls.Remove(html.UnescapeString(s))
}
