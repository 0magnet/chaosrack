// Package rackedit is what a rack tells its editor: the bays there are, as they stand,
// and the setups kept under a name. The page's editor and the window's are both shown it.
package rackedit

// What a hand does in the editor.
const (
	Look     = ""         // nothing: how does the rack stand
	Open     = "open"     // the editor is opened, which is what Undo goes back to
	Undo     = "undo"     // the rack as it was then
	Put      = "put"      // the bay before another one, or last
	Away     = "away"     // the bay is put away
	Back     = "back"     // and back on the rack
	Standard = "standard" // the rack as it is made
	Load     = "load"     // the setup of that name
	Save     = "save"     // the rack as it stands, under that name
	Forget   = "forget"   // the setup of that name is no more
)

// Bay is one bay.
type Bay struct {
	Key     string   `json:"key"`
	Number  int      `json:"n,omitempty"` // on the rack, none for one that is away
	Title   string   `json:"title"`
	Modules []string `json:"modules"`
	Away    bool     `json:"away,omitempty"`
	// Copy is a bay that is away and has this one's knobs for one layer, or "".
	Copy string `json:"copy,omitempty"`
	// Plates are where its modules are in the editor's picture, for one that paints them.
	Plates [][4]float64 `json:"-"`
}

// Layer is a layer of the model on the screen, for its menu: what LAYER chooses it by, its
// name, whether it is chosen, and whether it is Dead, with nothing there to choose.
type Layer struct {
	Layer string `json:"layer"`
	Text  string `json:"text"`
	On    bool   `json:"on"`
	Dead  bool   `json:"dead,omitempty"`
}

// State is all that the editor shows.
type State struct {
	Bays     []Bay    `json:"bays"`
	Setups   []string `json:"setups"`
	Name     string   `json:"name,omitempty"` // of the setup the rack is in
	Standard bool     `json:"standard"`
}

// Shown are the bays on the rack.
func (s *State) Shown() []Bay { return s.bays(false) }

// Gone are the bays that are put away.
func (s *State) Gone() []Bay { return s.bays(true) }

func (s *State) bays(away bool) (out []Bay) {
	for _, b := range s.Bays {
		if b.Away == away {
			out = append(out, b)
		}
	}
	return out
}

// Bay is the one called key.
func (s *State) Bay(key string) (b Bay, ok bool) {
	for _, b := range s.Bays {
		if b.Key == key {
			return b, true
		}
	}
	return Bay{}, false
}
