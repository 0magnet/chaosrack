package attractor

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// permaFmt is a number as links spell it.
func permaFmt(v float32) string { return strconv.FormatFloat(float64(v), 'g', 6, 32) }

// linkUnescaped are what a browser's encodeURIComponent leaves and url.QueryEscape does
// not.
var linkUnescaped = strings.NewReplacer("+", "%20", "%21", "!", "%27", "'", "%28", "(", "%29", ")", "%2A", "*")

// LinkTextEscape is s as a link carries a text, which LinkTextUnescape undoes.
func LinkTextEscape(s string) string { return linkUnescaped.Replace(url.QueryEscape(s)) }

// LinkString is the Custom model as a link carries it: its kind, its equations and their
// constants.
func (c *CustomSystem) LinkString() string {
	var b strings.Builder
	// The kind first: it decides what the expressions mean.
	if c.iterate {
		b.WriteString("&cit=1")
	}
	if c.surface {
		b.WriteString("&csf=1&cex=" + permaFmt(c.extent))
	}
	if c.shape {
		b.WriteString("&csh=1")
		for _, k := range c.ShapeKnobsNow() {
			b.WriteString("&" + k.LinkKey + "=" + permaFmt(c.ShapeValue(k)))
		}
	}
	n := 3
	if c.useW {
		n = 4
	}
	parts := make([]string, n)
	for i := range n {
		parts[i] = LinkTextEscape(c.eq[i])
	}
	b.WriteString("&eq=" + strings.Join(parts, ";"))
	for _, name := range c.paramList {
		if at := c.paramVal[name]; at != nil {
			b.WriteString("&cp." + name + "=" + permaFmt(*at))
		}
	}
	if c.Kind() == CustomFlow {
		b.WriteString("&cdt=" + permaFmt(c.dt))
		if c.RK4() {
			b.WriteString("&crk=1")
		}
	}
	return b.String()
}

// bifFlowDefault is the flow the diagram is of until another has been shown.
const bifFlowDefault = "lorenz"

// BifSweepLink is the id of the constant swept, number idx of flow's, or "" where a link
// need not say it.
func BifSweepLink(flow string, idx int) string {
	ps := dynamics.Constants(flow)
	i := SweepParam(ps, idx)
	if i < 0 || flow == bifFlowDefault && i == SweepParam(ps, -1) {
		return ""
	}
	return ps[i].ID
}

// PlayerLinkMost is the largest MIDI file a link carries, in bytes.
const PlayerLinkMost = 1024
