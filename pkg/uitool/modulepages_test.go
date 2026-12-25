package uitool

import (
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

func TestEveryModuleNamesAPageThereIs(t *testing.T) {
	for _, m := range attractor.RackModules() {
		if !slices.ContainsFunc(modulePageList, func(p modulePage) bool { return p.name == m.Page+".md" }) {
			t.Errorf("%s is on page %q, which modulePageList has not", m.Title, m.Page)
		}
	}
}
