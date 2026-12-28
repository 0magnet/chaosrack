package dynamics

import (
	"maps"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
)

// ParamSet is one rack's own setting of what this package keeps in variables:
// every constant, the integrator, and the system typed into Custom.
//
// The equations read package variables, so two racks in one process would
// share every constant. Instead each keeps its values in a set, and Use puts
// them in the variables around a piece of its work, one set at a time, and
// puts back what was there. Everything outside a set sees the variables as
// they would be with no rack running.
//
// A nil set has no values of its own and works with the variables as they
// stand.
type ParamSet struct {
	kept paramState
}

// paramState is a copy of the variables a set stands for.
type paramState struct {
	values []float32 // in paramCells' order
	flows4 *map[string]FlowSys4
	typed  *MapSys
}

// paramSetMu is held while a set's values are in the variables, and
// paramSetWaiting counts who is waiting for it. It is taken after every other
// lock and nothing under it takes another set.
var (
	paramSetMu      sync.Mutex
	paramSetWaiting atomic.Int32
	paramSetBase    paramState // what the set in use displaced
)

// paramCells are the variables a set keeps, and paramCellAt where each is
// among them.
var (
	paramCells = sync.OnceValue(func() []*float32 {
		cells := []*float32{&IntegratorKnob}
		for _, mode := range ParamModes() {
			for _, p := range params[mode] {
				if p.Value != nil {
					cells = append(cells, p.Value)
				}
			}
		}
		for _, mode := range slices.Sorted(maps.Keys(steerKnobsOf)) {
			k := steerKnobsOf[mode]
			cells = append(cells, &k.hold, &k.loop)
		}
		return cells
	})
	paramCellAt = sync.OnceValue(func() map[*float32]int {
		at := map[*float32]int{}
		for i, p := range paramCells() {
			at[p] = i
		}
		return at
	})
)

// save copies the variables into s, and load copies s into them.
func (s *paramState) save() {
	cells := paramCells()
	if s.values == nil {
		s.values = make([]float32, len(cells))
	}
	for i, p := range cells {
		s.values[i] = *p
	}
	s.flows4, s.typed = flowSystems4Now.Load(), customMapSys.Load()
}

func (s *paramState) load() {
	for i, p := range paramCells() {
		*p = s.values[i]
	}
	flowSystems4Now.Store(s.flows4)
	customMapSys.Store(s.typed)
}

func paramSetLock() {
	paramSetWaiting.Add(1)
	paramSetMu.Lock()
	paramSetWaiting.Add(-1)
}

// NewParamSet is a set at the values the variables have now.
func NewParamSet() *ParamSet {
	s := &ParamSet{}
	paramSetLock()
	defer paramSetMu.Unlock()
	s.kept.save()
	return s
}

// Copy is another set, at the values s has now.
func (s *ParamSet) Copy() *ParamSet {
	if s == nil {
		return NewParamSet()
	}
	paramSetLock()
	defer paramSetMu.Unlock()
	return &ParamSet{kept: paramState{values: slices.Clone(s.kept.values), flows4: s.kept.flows4, typed: s.kept.typed}}
}

// Use runs f with the set's values in the variables, and keeps what f leaves
// there as the set's. f must not call Use, or take a lock that is held
// anywhere Use is called. A long f calls Yield between its steps.
func (s *ParamSet) Use(f func()) {
	paramSetLock()
	s.install()
	defer func() {
		s.remove()
		paramSetMu.Unlock()
	}()
	f()
}

func (s *ParamSet) install() {
	if s == nil {
		return
	}
	paramSetBase.save()
	s.kept.load()
}

func (s *ParamSet) remove() {
	if s == nil {
		return
	}
	s.kept.save()
	paramSetBase.load()
}

// Rest has the variables be as they are outside the set while f runs, for as long as f
// sleeps. As with Yield, only an f that Use is running may call it.
func (s *ParamSet) Rest(f func()) {
	s.remove()
	paramSetMu.Unlock()
	f()
	paramSetLock()
	s.install()
}

// Yield lets another set have its turn, when one is waiting, and comes back
// with this one's values as they are then. Only an f that Use is running may
// call it, so that a long analysis does not hold up a speaker.
func (s *ParamSet) Yield() {
	if paramSetWaiting.Load() == 0 {
		return
	}
	s.remove()
	paramSetMu.Unlock()
	runtime.Gosched()
	paramSetLock()
	s.install()
}

// Value is what the set has for the constant p points to.
func (s *ParamSet) Value(p *float32) float32 {
	paramSetLock()
	defer paramSetMu.Unlock()
	if i, ok := paramCellAt()[p]; ok && s != nil {
		return s.kept.values[i]
	}
	return *p
}

// ValuesSet gives the set new values, each by the variable it is of.
func (s *ParamSet) ValuesSet(values map[*float32]float32) {
	paramSetLock()
	defer paramSetMu.Unlock()
	for p, v := range values {
		if i, ok := paramCellAt()[p]; ok && s != nil {
			s.kept.values[i] = v
			continue
		}
		*p = v
	}
}

// Integrator is how the set's flows are stepped.
func (s *ParamSet) Integrator() Integrator { return integratorAt(s.Value(&IntegratorKnob)) }

// IntegratorSet chooses how the set's flows are stepped.
func (s *ParamSet) IntegratorSet(i Integrator) {
	s.ValuesSet(map[*float32]float32{&IntegratorKnob: float32(i)})
}
