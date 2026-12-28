package rackcatalog

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// catalogFile is a catalog as it is written. The models' banks repeat most of
// their items, so each different one is written, and kept in memory, once.
type catalogFile struct {
	Catalog
	BankItems   []*rackpic.Item        `json:"bankItems,omitempty"`
	BankPages   []manual.Module        `json:"bankPages,omitempty"`
	PooledBanks map[string]*pooledBank `json:"pooledBanks,omitempty"`
}

// pooledBank is a Bank with places in BankItems and BankPages for what they
// hold. Its items' places are written as the step from the one before.
type pooledBank struct {
	Items  []int                 `json:"items"`
	Ctls   map[string][4]float64 `json:"ctls"`
	Manual map[int][]int         `json:"manual,omitempty"`
}

// placesOf gives each different value of a list its place in it.
type placesOf[T any] struct {
	list  []T
	place map[string]int
}

func (p *placesOf[T]) of(v T) (int, error) {
	text, err := json.Marshal(v)
	if err != nil {
		return 0, err
	}
	at, ok := p.place[string(text)]
	if !ok {
		if p.place == nil {
			p.place = map[string]int{}
		}
		at = len(p.list)
		p.place[string(text)] = at
		p.list = append(p.list, v)
	}
	return at, nil
}

// banksPool is c as it is written.
func banksPool(c *Catalog) (*catalogFile, error) {
	file := &catalogFile{Catalog: *c, PooledBanks: map[string]*pooledBank{}}
	file.Banks = nil
	var items placesOf[*rackpic.Item]
	var pages placesOf[manual.Module]
	for _, model := range slices.Sorted(maps.Keys(c.Banks)) {
		b := c.Banks[model]
		stored := &pooledBank{Ctls: b.Ctls, Items: make([]int, len(b.Items))}
		last := 0
		for i, it := range b.Items {
			at, err := items.of(it)
			if err != nil {
				return nil, err
			}
			stored.Items[i], last = at-last, at
		}
		for _, bay := range slices.Sorted(maps.Keys(b.Manual)) {
			if stored.Manual == nil {
				stored.Manual = map[int][]int{}
			}
			stored.Manual[bay] = make([]int, len(b.Manual[bay]))
			for i, page := range b.Manual[bay] {
				at, err := pages.of(page)
				if err != nil {
					return nil, err
				}
				stored.Manual[bay][i] = at
			}
		}
		file.PooledBanks[model] = stored
	}
	file.BankItems, file.BankPages = items.list, pages.list
	return file, nil
}

// banksUnpool is the catalog of a file. One written before the pool has its
// banks whole.
func banksUnpool(file *catalogFile) (*Catalog, error) {
	c := file.Catalog
	if file.PooledBanks == nil {
		return &c, nil
	}
	c.Banks = make(map[string]*Bank, len(file.PooledBanks))
	for model, stored := range file.PooledBanks {
		b := &Bank{Ctls: stored.Ctls, Items: make([]*rackpic.Item, len(stored.Items))}
		at := 0
		for i, step := range stored.Items {
			at += step
			if at < 0 || at >= len(file.BankItems) {
				return nil, fmt.Errorf("the rack catalog's bank of %s names item %d of %d", model, at, len(file.BankItems))
			}
			b.Items[i] = file.BankItems[at]
		}
		for bay, places := range stored.Manual {
			if b.Manual == nil {
				b.Manual = make(map[int][]manual.Module, len(stored.Manual))
			}
			pages := make([]manual.Module, len(places))
			for i, place := range places {
				if place < 0 || place >= len(file.BankPages) {
					return nil, fmt.Errorf("the rack catalog's bank of %s names page %d of %d", model, place, len(file.BankPages))
				}
				pages[i] = file.BankPages[place]
			}
			b.Manual[bay] = pages
		}
		c.Banks[model] = b
	}
	return &c, nil
}
