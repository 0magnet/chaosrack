package uitool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// Each model is still found at the page and the anchor it had before the flows
// and the maps were divided.
func TestOldModelPlacesLeadToTheModels(t *testing.T) {
	listed, err := os.ReadFile("../attractor/testdata/models-one-category.tsv")
	if err != nil {
		t.Fatal(err)
	}
	pages := modelPages()
	anchors := map[string]map[string]bool{}
	for line := range strings.Lines(string(listed)) {
		key, group, _ := strings.Cut(strings.TrimSpace(line), "\t")
		page := filepath.Join(modelPagesDir, modelPageName(group))
		if anchors[page] == nil {
			anchors[page] = pageAnchors(pages[page])
		}
		if at := anchor(attractor.ModelLabel(key)); !anchors[page][at] {
			t.Errorf("%s has no #%s", page, at)
		}
	}
}
