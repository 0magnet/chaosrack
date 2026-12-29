//go:build !js

package uitool

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// unsettledError is a bank that kept moving. Another look at it later may be still.
type unsettledError struct{ model, why string }

func (e *unsettledError) Error() string {
	return fmt.Sprintf("the bank of %q did not come to rest in %s: %s", e.model, bankSettleMax, e.why)
}

// bankLooks is how many more times a bank that kept moving is looked at.
const bankLooks = 3

// catalogShare is what one of several pages recorded.
type catalogShare struct {
	o    *catalogOpened
	b    *catalogBanks
	locs map[string]map[string]string // the controls' addresses with each model on show
}

// catalogWhole is the catalog of the racks on several pages, which are alike: each
// page goes through every model, in one order, and records some. With an error there
// may be a catalog too, which lacks the banks the error names.
func catalogWhole(pages []*catalogRecorder) (*rackcatalog.Catalog, error) {
	shares, errs := make([]*catalogShare, len(pages)), make([]error, len(pages))
	var all sync.WaitGroup
	for i, r := range pages {
		all.Go(func() {
			r.mine = func(n int) bool { return n/bankRun%len(pages) == i }
			shares[i], errs[i] = r.share()
		})
	}
	all.Wait()
	err := errors.Join(errs...)
	if slices.Contains(shares, nil) {
		return nil, err
	}
	first := shares[0]
	locs := first.locs
	for i, s := range shares[1:] {
		if !slices.Equal(s.b.models, first.b.models) {
			return nil, fmt.Errorf("page %d has other models than the first", i+2)
		}
		maps.Copy(first.b.pics, s.b.pics)
		maps.Copy(first.b.mans, s.b.mans)
		maps.Copy(locs, s.locs)
	}
	first.locate(locs)
	cat, wrong := first.o.catalog(first.b)
	return cat, errors.Join(err, wrong)
}

// share records r's share of the models. A bank that kept moving is looked at again
// after the others.
func (r *catalogRecorder) share() (*catalogShare, error) {
	o, err := r.open()
	if err != nil {
		return nil, err
	}
	s := &catalogShare{o: o, locs: map[string]map[string]string{}}
	var late []string
	look := func(b *catalogBanks, model string) error {
		var moves *unsettledError
		if err := r.record(b, model); errors.As(err, &moves) {
			r.tell("\ncatalog: %v; once more later\n", err)
			delete(b.pics, model)
			delete(b.mans, model)
			late = append(late, model)
			return nil
		} else if err != nil {
			return err
		}
		s.locs[model], err = r.addresses()
		return err
	}
	if s.b, err = r.banks(o, look); err != nil {
		return nil, err
	}
	for range bankLooks {
		again := late
		late = nil
		for _, m := range again {
			back, err := r.choose(o.sel, s.b.ctls, m)
			if err != nil {
				return nil, err
			}
			if err := errors.Join(look(s.b, m), back()); err != nil {
				return nil, err
			}
		}
	}
	if err := r.set(o.sel.ID, o.sel.Value); err != nil {
		return nil, err
	}
	if len(late) > 0 {
		return s, fmt.Errorf("the banks of %s never came to rest", strings.Join(late, ","))
	}
	return s, nil
}

// addresses are the controls' as they stand.
func (r *catalogRecorder) addresses() (map[string]string, error) {
	ctls, err := r.page.Controls()
	if err != nil {
		return nil, fmt.Errorf("controls: %w", err)
	}
	locs := map[string]string{}
	for _, c := range ctls {
		locs[c.ID] = c.Loc
	}
	return locs, nil
}

// locate gives every control of the banks the address one page finds that records them
// all: the one it had when the last bank with it was on show.
func (s *catalogShare) locate(locs map[string]map[string]string) {
	at := map[string]string{}
	for _, m := range s.b.models {
		if pic := s.b.pics[m]; pic != nil {
			for id := range pic.Ctls {
				at[id] = locs[m][id]
			}
		}
	}
	in := bankControls(s.b.ctls)
	for i, c := range s.b.ctls {
		if loc, ok := at[c.ID]; ok && in[c.ID] {
			s.b.ctls[i].Loc = loc
		}
	}
}

// choose puts model on, by the MODEL knob sel or by its family's dial among ctls. back
// puts that dial where it was.
func (r *catalogRecorder) choose(sel racktui.Control, ctls []racktui.Control, model string) (back func() error, err error) {
	back = func() error { return nil }
	if model == "" {
		// Off leaves the knobs of the model before it, which is the opening one for whole.
		if err := r.set(sel.ID, sel.Value); err != nil {
			return back, err
		}
	}
	if slices.Contains(sel.Options, model) {
		return back, r.set(sel.ID, model)
	}
	for _, fam := range ctls {
		if !strings.HasPrefix(fam.ID, "fam-") || !slices.Contains(fam.Options, model) {
			continue
		}
		if err := r.set(sel.ID, fam.Options[0]); err != nil {
			return back, err
		}
		return func() error { return r.set(fam.ID, fam.Options[0]) }, r.set(fam.ID, model)
	}
	return back, nil
}
