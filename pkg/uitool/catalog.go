//go:build !js

package uitool

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

var (
	catalogServer = fs.String("catalog-server", "http://127.0.0.1:8080", "catalog: the chaosrack server whose page to capture, or several that are alike, separated by commas, to share the models between their pages")
	catalogOut    = fs.String("catalog-out", "pkg/rackcatalog/catalog.json.br", "catalog: where to write the capture")
	catalogWait   = fs.Duration("catalog-call-timeout", 2*time.Minute, "catalog: how long one call waits for the page, which builds a heavy model's bank slowly")
	catalogModels = fs.String("catalog-models", "", "catalog: the models that were changed, added or removed, separated by commas; only what they change is recorded again, on top of --catalog-from")
	catalogFrom   = fs.String("catalog-from", "", "catalog: with --catalog-models, the catalog to start from (default --catalog-out)")
)

// catalogPrepare is the window a catalog is recorded in, for --headless.
func catalogPrepare() {
	picturesPrepare()
	serveFlags = nil // --audio has the effects offer the machine's own sound
	browserLook.query = "?panelgl=off"
}

// runCatalog captures the rack from a page — its modules, its controls and
// the picture of its panel — into the catalog the native rack serves.
//
// Capture from a FRESH page: one in an origin that has never run chaosrack
// (http://127.0.0.2:8080/ beside a usual 127.0.0.1), with no #hash, since
// what the page opens with becomes every control's default, and a page
// carries its last session's settings in its origin's storage. Open it with
// ?panelgl=off: a panel drawn in WebGL leaves the page's knobs transparent,
// and the capture finds no knob bodies. --headless with --serve does all that.
func runCatalog() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()
	if *headless {
		*catalogServer = "http://" + *target
	}
	var old *rackcatalog.Catalog
	if *catalogModels != "" {
		var err error
		if old, err = catalogRead(cmp.Or(*catalogFrom, *catalogOut)); err != nil {
			fail("catalog: %v", err)
		}
	}
	var pages []*catalogRecorder
	for _, server := range strings.Split(*catalogServer, ",") {
		c, err := racklink.Dial(ctx, server, racklink.ViaAuto)
		if err != nil {
			fail("catalog: reaching the rack at %s: %v (is its page open?)", server, err)
		}
		defer c.Close() //nolint:errcheck // on the way out
		c.CallTimeout = *catalogWait
		if err := catalogPageWait(c); err != nil {
			fail("catalog: %s: %v", server, err)
		}
		pages = append(pages, &catalogRecorder{page: c, sleep: time.Sleep, tell: func(format string, a ...any) { fmt.Printf(format, a...) }, spent: map[string]time.Duration{}})
	}
	r := pages[0]
	began := time.Now()
	var cat *rackcatalog.Catalog
	var err error
	if old != nil {
		cat, err = r.part(old, strings.Split(*catalogModels, ","))
	} else {
		cat, err = catalogWhole(pages)
	}
	fmt.Println()
	missing := err != nil && cat != nil
	if err != nil && !missing {
		fail("catalog: %v", err)
	}
	cat.From = *catalogServer + " at " + time.Now().UTC().Format(time.RFC3339)
	if missing {
		// What there is can be started from, with --catalog-models and --catalog-from.
		if e := catalogWrite(cat, *catalogOut+".part"); e != nil {
			fail("catalog: %v and %v", err, e)
		}
		fail("catalog: %v; the others are in %s.part", err, *catalogOut)
	}
	if err := catalogWrite(cat, *catalogOut); err != nil {
		fail("catalog: %v", err)
	}
	recorded, spent := 0, map[string]time.Duration{}
	for _, r := range pages {
		recorded += r.recorded
		for on, d := range r.spent {
			spent[on] += d
		}
	}
	fmt.Printf("catalog: %d modules, %d controls, %d picture items, %d banks (%d recorded now) in %.0f s -> %s\n", len(cat.Modules), len(cat.Controls), len(cat.Picture.Items), len(cat.Banks), recorded, time.Since(began).Seconds(), *catalogOut)
	for _, on := range slices.Sorted(maps.Keys(spent)) {
		fmt.Printf("catalog: %.1f s %s\n", spent[on].Seconds(), on)
	}
}

// catalogPageWait waits until a page answers for the rack.
func catalogPageWait(c *racklink.Client) error {
	for until := time.Now().Add(catalogPageMax); ; time.Sleep(time.Second) {
		_, _, err := c.Modules()
		if err == nil || time.Now().After(until) {
			return err
		}
	}
}

const catalogPageMax = 90 * time.Second

func catalogRead(path string) (*rackcatalog.Catalog, error) {
	f, err := os.Open(path) //nolint:gosec // the catalog the caller names
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // only read
	cat, err := rackcatalog.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cat, nil
}

// catalogWrite puts cat at path whole, or leaves what is there.
func catalogWrite(cat *rackcatalog.Catalog, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".catalog-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) //nolint:errcheck // renamed when all went well
	if err := cat.Encode(f); err != nil {
		f.Close() //nolint:errcheck,gosec // the encode error is the one to report
		return fmt.Errorf("writing %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(f.Name(), 0o644); err != nil { //nolint:gosec // a file of the repository
		return err
	}
	return os.Rename(f.Name(), path)
}

// fail reports and stops.
func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	exit(1)
}

// bankModule is the model bank's module, which a model reprograms.
const bankModule = "visual · model"

// catalogPage is the page a catalog is recorded from (racklink.Client).
type catalogPage interface {
	Modules() ([]racksurface.Item, int, error)
	Controls() ([]racktui.Control, error)
	Set(id, value string) error
	SetEach(id string, values []string) error
	Picture() (*rackpic.Picture, error)
	PictureWithin(box [4]float64) (*rackpic.Picture, error)
	Manual(bay int) (racktui.ManualPage, error)
}

// catalogRecorder records a page's rack: all of it (whole), or what some models
// change of a catalog (part, catalogpart.go).
type catalogRecorder struct {
	page  catalogPage
	sleep func(time.Duration)
	// tell says how far along it is.
	tell func(format string, a ...any)
	// spent is the time that went on each kind of call and on waiting, and
	// recorded how many banks were.
	spent    map[string]time.Duration
	recorded int
	// bays is how many bays the manual had when it was read last.
	bays int
	// bank is the box a model's bank is in, with room round it, and name the MODEL
	// knob's, whose display shows the model's name.
	bank, name [4]float64
	// mine reports whether the model n places on in the order is one to record, where
	// other pages have the rest (catalogpages.go).
	mine func(n int) bool
}

// timed adds what f takes to what was spent on something.
func (r *catalogRecorder) timed(on string, f func() error) error {
	at := time.Now()
	err := f()
	r.spent[on] += time.Since(at)
	return err
}

func (r *catalogRecorder) wait(d time.Duration) {
	_ = r.timed("waiting for the page to settle", func() error { r.sleep(d); return nil }) //nolint:errcheck // a sleep has none
}

func (r *catalogRecorder) set(id, value string) error {
	if err := r.timed("choosing models", func() error { return r.page.Set(id, value) }); err != nil {
		return fmt.Errorf("%s to %q: %w", id, value, err)
	}
	return nil
}

// whole is the page's catalog, with an error too where banks are missing.
func (r *catalogRecorder) whole() (*rackcatalog.Catalog, error) {
	return catalogWhole([]*catalogRecorder{r})
}

// record keeps the picture and the manual of the model on show in b.
func (r *catalogRecorder) record(b *catalogBanks, model string) (err error) {
	b.pics[model], b.mans[model], err = r.bankSettled(model)
	r.recorded++
	return err
}

// catalogOpened is the rack as the page opened it.
type catalogOpened struct {
	mods   []racksurface.Item
	perRow int
	ctls   []racktui.Control
	pic    *rackpic.Picture
	// man is the manual as the panel opens, each bay's page: a bank keeps only
	// the pages its model changes.
	man [][]manual.Module
	// sel is the model selector.
	sel racktui.Control
}

func (r *catalogRecorder) open() (*catalogOpened, error) {
	o := &catalogOpened{}
	var err error
	if o.mods, o.perRow, err = r.page.Modules(); err != nil {
		return nil, fmt.Errorf("modules: %w", err)
	}
	if o.ctls, err = r.page.Controls(); err != nil {
		return nil, fmt.Errorf("controls: %w", err)
	}
	if o.sel = catalogSelector(o.ctls); o.sel.ID == "" {
		return nil, errors.New("the page has no model selector in its registry")
	}
	if o.pic, err = r.panelPicture(o.ctls); err != nil {
		return nil, fmt.Errorf("picture: %w", err)
	}
	if o.man, err = r.manual(); err != nil {
		return nil, err
	}
	return o, nil
}

// catalogSelector is the model selector among ctls.
func catalogSelector(ctls []racktui.Control) (sel racktui.Control) {
	for _, ct := range ctls {
		if ct.IsSelect && strings.HasPrefix(ct.ID, "bay-") && strings.HasSuffix(ct.ID, "-sel-all") {
			sel = ct
		}
	}
	return sel
}

// catalogBanks is what going through the models gives.
type catalogBanks struct {
	// models are those gone through, in order.
	models []string
	pics   map[string]*rackpic.Picture
	mans   map[string][][]manual.Module
	// ctls is every control, the models' too: the page builds a model's knobs
	// the first time it is chosen.
	ctls []racktui.Control
}

// banks has visit look at every model, and at every member of a family (a fam-* dial,
// one position of the MODEL knob). It leaves the page on the model it found.
func (r *catalogRecorder) banks(o *catalogOpened, visit func(b *catalogBanks, model string) error) (*catalogBanks, error) {
	b := &catalogBanks{pics: map[string]*rackpic.Picture{}, mans: map[string][][]manual.Module{}}
	if err := r.each(b, o.sel.ID, o.sel.Options, visit); err != nil {
		return nil, err
	}
	if err := r.set(o.sel.ID, o.sel.Value); err != nil {
		return nil, err
	}
	// The families' dials are built with their banks, so they are in this
	// registry, after every bank has been up, and may not be in the first.
	ctls, err := r.page.Controls()
	if err != nil {
		return nil, fmt.Errorf("controls: %w", err)
	}
	for _, fam := range ctls {
		if !fam.IsSelect || !strings.HasPrefix(fam.ID, "fam-") || len(fam.Options) == 0 {
			continue
		}
		// The MODEL knob onto the family's position: it plays the first member.
		if err := r.set(o.sel.ID, fam.Options[0]); err != nil {
			return nil, err
		}
		others := slices.DeleteFunc(slices.Clone(fam.Options), func(m string) bool { return slices.Contains(o.sel.Options, m) })
		if err := r.each(b, fam.ID, others, visit); err != nil {
			return nil, err
		}
		if err := r.set(fam.ID, fam.Options[0]); err != nil {
			return nil, err
		}
	}
	if err := r.set(o.sel.ID, o.sel.Value); err != nil {
		return nil, err
	}
	if b.ctls, err = r.page.Controls(); err != nil {
		return nil, fmt.Errorf("controls: %w", err)
	}
	return b, nil
}

// bankRun is how many models are chosen in one call when nobody looks at them.
const bankRun = 8

// each chooses the models with a selector, one after another, and has visit look at
// each. With no visit the page draws and measures nothing of them, a tenth of the time.
func (r *catalogRecorder) each(b *catalogBanks, selector string, models []string, visit func(b *catalogBanks, model string) error) error {
	b.models = append(b.models, models...)
	if visit == nil {
		for run := range slices.Chunk(models, bankRun) {
			if err := r.timed("choosing models", func() error { return r.page.SetEach(selector, run) }); err != nil {
				return fmt.Errorf("%s through %q: %w", selector, run, err)
			}
		}
		return nil
	}
	first := len(b.models) - len(models)
	for i := 0; i < len(models); i++ {
		m := models[i]
		if r.mine != nil && !r.mine(first+i) {
			last := i + 1
			for last < len(models) && last-i < bankRun && !r.mine(first+last) {
				last++
			}
			if err := r.each(&catalogBanks{}, selector, models[i:last], nil); err != nil {
				return err
			}
			i = last - 1
			continue
		}
		if err := r.set(selector, m); err != nil {
			return err
		}
		if err := visit(b, m); err != nil {
			return err
		}
		r.tell("\rcatalog: %s %d of %d (%s)          ", selector, i+1, len(models), m)
	}
	return nil
}

const (
	// bankSettle is how long a page takes to build and lay out a model's bank and, once
	// it is idle, to number every control anew.
	bankSettle = 800 * time.Millisecond
	// bankRecheck is how long a bank is watched after its picture, for one built
	// more slowly, and bankSettleMax how long at most.
	bankRecheck   = 300 * time.Millisecond
	bankSettleMax = 20 * time.Second
)

// bankRoom is how far over and under the bank as it opened a model's may reach,
// in the panel's pixels.
const bankRoom = 100

// panelPicture is the picture of the whole panel as it opened.
func (r *catalogRecorder) panelPicture(ctls []racktui.Control) (*rackpic.Picture, error) {
	sel := catalogSelector(ctls)
	r.wait(bankSettle)
	p, err := r.picture(r.page.Picture)
	if err != nil {
		return nil, err
	}
	u := &boxUnion{}
	u.addControls(p.Ctls, bankControls(ctls))
	if !u.found {
		return nil, errors.New("no bank control has a box in it")
	}
	r.bank = [4]float64{0, u.edges[1] - bankRoom, p.W, u.edges[3] - u.edges[1] + 2*bankRoom}
	r.name = p.Ctls[sel.ID]
	// The bank is settled once, and the rest with it.
	if _, _, err := r.bankSettled(sel.Value); err != nil {
		return nil, err
	}
	return r.picture(r.page.Picture)
}

func (r *catalogRecorder) picture(take func() (*rackpic.Picture, error)) (p *rackpic.Picture, err error) {
	err = r.timed("pictures", func() error { p, err = take(); return err })
	return p, err
}

func (r *catalogRecorder) bankPicture() (*rackpic.Picture, error) {
	return r.picture(func() (*rackpic.Picture, error) { return r.page.PictureWithin(r.bank) })
}

// bankSettled is the picture of model's bank, and the manual with it, once a second
// picture differs in live displays only: slow banks were caught with no knobs in them.
func (r *catalogRecorder) bankSettled(model string) (*rackpic.Picture, [][]manual.Module, error) {
	r.wait(bankSettle)
	p, err := r.bankPicture()
	for waited := bankSettle; err == nil; waited += bankRecheck {
		at := time.Now()
		man, err := r.manual()
		if err != nil {
			return nil, nil, err
		}
		if rest := bankRecheck - time.Since(at); rest > 0 {
			r.wait(rest)
		}
		q, err := r.bankPicture()
		if err != nil {
			return nil, nil, err
		}
		if r.picturesSame(model, p, q) {
			return q, man, nil
		}
		if waited >= bankSettleMax {
			return nil, nil, &unsettledError{model, r.unsettled(model, p, q)}
		}
		p = q
	}
	return nil, nil, err
}

// picturesSame reports whether two pictures of model's bank differ in live
// displays only.
func (r *catalogRecorder) picturesSame(model string, p, q *rackpic.Picture) bool {
	return reflect.DeepEqual(p.Ctls, q.Ctls) &&
		reflect.DeepEqual(itemsStill(p.Items, model, r.name), itemsStill(q.Items, model, r.name))
}

// unsettled is the first display that is not alike in two pictures of model's bank.
func (r *catalogRecorder) unsettled(model string, p, q *rackpic.Picture) string {
	was, is := itemsStill(p.Items, model, r.name), itemsStill(q.Items, model, r.name)
	if len(was) != len(is) {
		return fmt.Sprintf("it has %d parts and then %d", len(was), len(is))
	}
	for i, it := range is {
		if !reflect.DeepEqual(was[i], it) && it != nil && was[i] != nil {
			return fmt.Sprintf("%q showed %q and then %q", it.Title, was[i].Text, it.Text)
		}
	}
	return "a control moved"
}

// manual is every bay's page of the manual as the panel stands. It asks for all at
// once: a page that is drawing answers one call a frame.
func (r *catalogRecorder) manual() (pages [][]manual.Module, err error) {
	const most = 64
	err = r.timed("manual pages", func() error {
		for from := 1; from <= most; {
			n := max(r.bays+1-len(pages), 1)
			got, errs := make([][]manual.Module, n), make([]error, n)
			var all sync.WaitGroup
			for i := range n {
				all.Go(func() {
					pg, err := r.page.Manual(from + i)
					got[i], errs[i] = pg.Mods, err
				})
			}
			all.Wait()
			if err := errors.Join(errs...); err != nil {
				return fmt.Errorf("the manual: %w", err)
			}
			for _, pg := range got {
				if len(pg) == 0 {
					r.bays = len(pages)
					return nil
				}
				pages = append(pages, pg)
			}
			from += n
		}
		return nil
	})
	return pages, err
}

// catalog puts together what was recorded.
func (o *catalogOpened) catalog(b *catalogBanks) (*rackcatalog.Catalog, error) {
	// The region the banks share: the union of every bank control's box.
	in, union := bankControls(b.ctls), &boxUnion{}
	for _, p := range b.pics {
		union.addControls(p.Ctls, in)
	}
	if !union.found {
		return nil, errors.New("no bank control has a box in any picture")
	}
	region := union.box()
	cat := &rackcatalog.Catalog{
		Modules: o.mods, SlotsPerRow: o.perRow, Picture: o.pic, Manual: o.man,
		Controls: controlsOpened(b.ctls, o.ctls), Banks: map[string]*rackcatalog.Bank{}, BankRegion: region,
	}
	for model, p := range b.pics {
		cat.Banks[model] = bankOf(p, manualDiff(o.man, b.mans[model]), region)
	}
	catalogStill(cat)
	return cat, nil
}

// controlsOpened is ctls, each with the value the page opened with: going through the
// models moves some (a flat scope turns Auto-rot off).
func controlsOpened(ctls, opened []racktui.Control) []racktui.Control {
	values := make(map[string]string, len(opened))
	for _, ctl := range opened {
		values[ctl.ID] = ctl.Value
	}
	out := slices.Clone(ctls)
	for i := range out {
		if v, ok := values[out[i].ID]; ok {
			out[i].Value = v
		}
	}
	return out
}

// boxUnion is the union of boxes: its left, top, right and bottom edge.
type boxUnion struct {
	edges [4]float64
	found bool
}

func (u *boxUnion) add(b [4]float64) {
	e := [4]float64{b[0], b[1], b[0] + b[2], b[1] + b[3]}
	if u.found {
		e = [4]float64{min(e[0], u.edges[0]), min(e[1], u.edges[1]), max(e[2], u.edges[2]), max(e[3], u.edges[3])}
	}
	u.edges, u.found = e, true
}

// addControls adds the boxes of the controls in.
func (u *boxUnion) addControls(boxes map[string][4]float64, in map[string]bool) {
	for id, b := range boxes {
		if in[id] {
			u.add(b)
		}
	}
}

// box is the union as x, y, w, h, to the tenth of a pixel boxes are given in.
func (u *boxUnion) box() [4]float64 {
	tenth := func(v float64) float64 { return math.Round(v*10) / 10 }
	e := u.edges
	return [4]float64{tenth(e[0]), tenth(e[1]), tenth(e[2] - e[0]), tenth(e[3] - e[1])}
}

// bankControls is the ids of the controls in the bank's module.
func bankControls(ctls []racktui.Control) map[string]bool {
	in := map[string]bool{}
	for _, ct := range ctls {
		if ct.Module == bankModule {
			in[ct.ID] = true
		}
	}
	return in
}

// bankOf is the bank a picture shows in region.
func bankOf(p *rackpic.Picture, man map[int][]manual.Module, region [4]float64) *rackcatalog.Bank {
	b := &rackcatalog.Bank{Ctls: map[string][4]float64{}, Manual: man}
	for _, it := range p.Items {
		if rackcatalog.InBank(it, region) {
			b.Items = append(b.Items, it)
		}
	}
	// Every control drawn in the region, the bank's and the bay's: the
	// model selector's window, which names the model, is there too.
	for id, box := range p.Ctls {
		if inBox(box, region) {
			b.Ctls[id] = box
		}
	}
	return b
}

// inBox reports whether a box's middle is in the region r.
func inBox(b, r [4]float64) bool {
	x, y := b[0]+b[2]/2, b[1]+b[3]/2
	return x >= r[0] && x <= r[0]+r[2] && y >= r[1] && y <= r[1]+r[3]
}

// manualDiff is the bays of pages that read otherwise than in base, by bay
// number: what a bank keeps of its manual.
func manualDiff(base, pages [][]manual.Module) map[int][]manual.Module {
	out := map[int][]manual.Module{}
	for i, pg := range pages {
		if i < len(base) && reflect.DeepEqual(base[i], pg) {
			continue
		}
		out[i+1] = pg
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
