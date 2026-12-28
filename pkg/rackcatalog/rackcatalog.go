// Package rackcatalog is the rack as a page last laid it out: its modules
// and their widths, its controls with their defaults, and the picture the
// panel's page look draws.
//
// A front end without a browser needs all three and can make none of them.
// The panel is built by the page, in DOM, and a module's width is measured
// from it, so what the page shows is recorded here instead: captured from a
// fresh page by `chaosrack uitool catalog` and committed, as the embedded
// wasm builds are. The native rack (pkg/rackhost) serves it with values of
// its own.
package rackcatalog

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"

	"github.com/andybalholm/brotli"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

//go:embed catalog.json.br
var data []byte

// Catalog is one capture of the rack.
type Catalog struct {
	// From says which page it was captured from: the server and its build.
	From string `json:"from"`
	// Modules is every module with its width in slots and its bay, and
	// SlotsPerRow how many slots a row of the rack has.
	Modules     []racksurface.Item `json:"modules"`
	SlotsPerRow int                `json:"slotsPerRow"`
	// Controls is the whole surface with the values it opens with.
	Controls []racktui.Control `json:"controls"`
	// Picture is the panel as the page draws it, with those values.
	Picture *rackpic.Picture `json:"picture"`
	// Banks is the model bank as the page draws it for each model, by the
	// model selector's value. The bank is one grid of cells that a model
	// reprograms — its legends, its knobs, its readouts — so the picture
	// differs from model to model only inside BankRegion (x, y, w, h).
	Banks      map[string]*Bank `json:"banks,omitempty"`
	BankRegion [4]float64       `json:"bankRegion"`
	// Manual is each bay's page of the manual, as the page's Info window
	// reads it off the panel, bay 1 first; a bank's own pages are its.
	Manual [][]manual.Module `json:"manual,omitempty"`
}

// Bank is the picture's items inside the bank region for one model, and the
// boxes of the controls drawn there.
type Bank struct {
	Items []*rackpic.Item       `json:"items"`
	Ctls  map[string][4]float64 `json:"ctls"`
	// Manual is the pages of the bays that read otherwise with this model,
	// by bay number.
	Manual map[int][]manual.Module `json:"manual,omitempty"`
}

// InBank reports whether an item belongs to the model bank of region r: in
// the region, or one of the model's own readouts (Mark "mro", "led ID" for
// its displays or "btn ID" for its ↻), which the page shows under the
// monitor for that model alone.
func InBank(it *rackpic.Item, r [4]float64) bool {
	if it != nil && (it.Mark == "mro" || strings.HasPrefix(it.Mark, "led ") || strings.HasPrefix(it.Mark, "btn ")) {
		return true
	}
	return InRegion(it, r)
}

// InRegion reports whether an item's middle is in the region r.
func InRegion(it *rackpic.Item, r [4]float64) bool {
	if it == nil {
		return false
	}
	x, y := it.X+it.W/2, it.Y+it.H/2
	return x >= r[0] && x <= r[0]+r[2] && y >= r[1] && y <= r[1]+r[3]
}

// embeddedOnce guards embedded and errEmbedded, decoded on the first Load.
// A sync.Once and not a package-level sync.OnceValues: the latter is made
// at init, which kept data in every binary importing this package, used or
// not (1.4 MB of the page's wasm, which imports it through panelatlas).
var (
	embeddedOnce sync.Once
	embedded     *Catalog
	errEmbedded  error
)

// Load is the catalog built into this binary. It is shared: a caller that
// changes it changes it for every other.
func Load() (*Catalog, error) {
	embeddedOnce.Do(func() { embedded, errEmbedded = Decode(bytes.NewReader(data)) })
	return embedded, errEmbedded
}

// Decode reads a catalog written by Encode.
func Decode(r io.Reader) (*Catalog, error) {
	var file catalogFile
	if err := json.NewDecoder(brotli.NewReader(r)).Decode(&file); err != nil {
		return nil, err
	}
	c, err := banksUnpool(&file)
	if err != nil {
		return nil, err
	}
	if c.Picture == nil || len(c.Controls) == 0 || len(c.Modules) == 0 {
		return nil, errors.New("the rack catalog is empty: capture one with `chaosrack uitool catalog`")
	}
	return c, nil
}

// Encode writes the catalog compressed, each different item of the banks once.
// What still repeats does so megabytes apart, which brotli's window spans.
func (c *Catalog) Encode(w io.Writer) error {
	file, err := banksPool(c)
	if err != nil {
		return err
	}
	z := brotli.NewWriterOptions(w, brotli.WriterOptions{Quality: 9, LGWin: 24})
	if err := json.NewEncoder(z).Encode(file); err != nil {
		return err
	}
	return z.Close()
}
