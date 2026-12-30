package attractor

// The rack's dot matrix displays are few parts, each fitting one cutout in the panel:
//
//	upright, a cell's name down its left edge      labelChars
//	level, a number or a name over or under a knob dispFullChars
//	level, half as wide, where four stand abreast  dispHalfChars
//
// and the two long lines of the TV and the Radio. pkg/rackcatalog's
// TestTheDisplaysAreFewParts names the places of the half ones.
const (
	// labelChars holds the longest name there is ("feedback") and ends over the step
	// knob of the lowest cell. A longer name is shortened, not given a longer display.
	labelChars    = 8
	dispFullChars = 8
	dispHalfChars = 4
)
