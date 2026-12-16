package racktui

// TextTaker is a source told whether the panel is taking typed text: a
// filter begun with / or by a letter, or a text control being typed into.
// The page plays its Keys from the letters the panel would otherwise read,
// and must leave them to the panel while they are text.
type TextTaker interface {
	TextTakingSet(taking bool)
}

// textTaking reports whether the panel reads typed letters as text now.
func (p *panel) textTaking() bool { return p.edit != nil || !p.commands() }

// textTakingTell tells a TextTaker source when textTaking changes.
func (p *panel) textTakingTell() {
	tt, ok := p.src.(TextTaker)
	if !ok {
		return
	}
	if taking := p.textTaking(); taking != p.textTook {
		p.textTook = taking
		tt.TextTakingSet(taking)
	}
}

// textTakingEnd tells a TextTaker source the panel takes no text, as it
// stops.
func (p *panel) textTakingEnd() {
	if tt, ok := p.src.(TextTaker); ok && p.textTook {
		p.textTook = false
		tt.TextTakingSet(false)
	}
}
