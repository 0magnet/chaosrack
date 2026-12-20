package scene

import (
	"context"
	"errors"
	"fmt"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// Linked is a scene compiled into this program, as `chaosrack scene export
// --bundle` builds the player: its scenekit.Use registered it here, and each
// call goes straight to its functions with nothing encoded between.
type Linked struct {
	s      scenekit.Scene
	source string
}

// LoadLinked is the scene this program was built with, named source in
// errors.
func LoadLinked(source string) (*Linked, error) {
	s := scenekit.Registered()
	if s.Frame == nil {
		return nil, errors.New("this player was built with no scene: scenekit.Use registered none")
	}
	return &Linked{s: s, source: source}, nil
}

// Source names the scene in errors.
func (m *Linked) Source() string { return m.source }

// Init is the scene's plan for setup.
func (m *Linked) Init(_ context.Context, setup scenekit.Setup) (scenekit.Plan, error) {
	var p scenekit.Plan
	if m.s.Init != nil {
		p = m.s.Init(setup)
	}
	p.ABI = scenekit.ABI
	return p, nil
}

// Frame is the scene's answer for one frame.
func (m *Linked) Frame(_ context.Context, in scenekit.In) (scenekit.Out, error) {
	return m.s.Frame(in), nil
}

// Audio is n samples of the scene's own sound from sample at.
func (m *Linked) Audio(_ context.Context, at int64, n int) (l, r []float32, err error) {
	l, r = make([]float32, n), make([]float32, n)
	if m.s.Audio != nil && n > 0 {
		m.s.Audio(at, l, r)
	}
	return l, r, nil
}

// Asset is the file the scene carries by name.
func (m *Linked) Asset(_ context.Context, name string) ([]byte, error) {
	b := m.s.Assets[name]
	if len(b) == 0 {
		return nil, fmt.Errorf("scene %s carries no asset %q", m.source, name)
	}
	return b, nil
}
