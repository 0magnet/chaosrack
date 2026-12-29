//go:build !js

package uitool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/racksurface"
)

// TestModuleIndexHasEveryBay holds the index of the modules to the rack as it
// was last captured: every bay with its picture, all as wide as each other, and
// in it every module that stands there, from left to right.
func TestModuleIndexHasEveryBay(t *testing.T) {
	t.Chdir(filepath.Join("..", ".."))
	c, err := rackcatalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	rack := racksurface.Build(c.Modules, c.SlotsPerRow, nil, racksurface.DefaultMetrics)
	panels := slices.Clone(rack.Panels)
	slices.SortFunc(panels, func(a, b racksurface.Panel) int { return a.X - b.X })
	standing := make([][]string, len(rack.Bays))
	for _, p := range panels {
		standing[p.Bay] = append(standing[p.Bay], strings.ToLower(c.Modules[p.Item].Key))
	}

	pages, err := modulePages()
	if err != nil {
		t.Fatal(err)
	}
	index := pages[filepath.Join(modulePagesDir, "README.md")]
	data, err := os.ReadFile(filepath.Join(*moduleImgD, "modules.json"))
	if err != nil {
		t.Fatal(err)
	}
	var mods []panelModule
	if err := json.Unmarshal(data, &mods); err != nil {
		t.Fatal(err)
	}
	for _, m := range mods {
		if !strings.Contains(index, "["+mdEscape(m.Label)+"](") {
			t.Errorf("the index has no link to %s", m.Label)
		}
	}

	bays, _, err := moduleBays(mods)
	if err != nil {
		t.Fatal(err)
	}
	if len(bays) != len(standing) {
		t.Errorf("the index has %d bays, the rack %d", len(bays), len(standing))
	}
	width, _ := imageSize(bayPicture(1))
	for i, bay := range bays {
		var labels []string
		for _, m := range bay.modules {
			labels = append(labels, strings.ToLower(m.Label))
		}
		if i < len(standing) && !slices.Equal(labels, standing[i]) {
			t.Errorf("bay %d: the index has %q, the rack %q", bay.number, labels, standing[i])
		}
		if !strings.Contains(index, "\n## Bay "+strconv.Itoa(bay.number)+": ") || !strings.Contains(index, bayPictureName(bay.number)) {
			t.Errorf("the index does not show bay %d", bay.number)
		}
		if w, _ := imageSize(bayPicture(bay.number)); w == 0 || w != width {
			t.Errorf("%s is %d pixels wide, the first bay's %d", bayPicture(bay.number), w, width)
		}
	}
}
