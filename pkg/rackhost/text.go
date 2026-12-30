package rackhost

import (
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// Text a hand types into the rack: Custom's equations, Fourier Text's
// banner, and the path of an STL file to load, which the page asks for with
// a file picker and the native rack asks for on the panel's status line.

// stlPath is the native rack's own control for the STL file to load: the
// page has none, since its picker hands it the file itself.
const stlPath = "stlfile-path"

// addTextControls adds the text controls the native rack has and the
// catalog does not. Called once, from New.
func (r *Rack) addTextControls() {
	r.addControl(racktui.Control{ControlInfo: controlspec.ControlInfo{
		ID: stlPath, Label: "file", IsText: true, Module: modelModule,
	}})
	r.addControl(roomPathControl)
	r.addControl(racktui.Control{ControlInfo: controlspec.ControlInfo{ID: midiPath, Label: "file", IsText: true, Module: "player"}})
}

// addControl adds a control the catalog does not have, if the rack does not
// have it already.
func (r *Rack) addControl(c racktui.Control) {
	if _, ok := r.byID[c.ID]; ok {
		return
	}
	r.byID[c.ID] = len(r.ctls)
	r.ctls = append(r.ctls, c)
}

// textSet acts on a text control just typed. Called with r.mu held.
func (r *Rack) textSet(id, v string) {
	switch {
	case strings.HasPrefix(id, "custom-eq-"):
		i, err := strconv.Atoi(strings.TrimPrefix(id, "custom-eq-"))
		if err != nil {
			return
		}
		r.custom.SetEquation(i, v)
		r.params.Use(r.custom.Compile)
		r.customControls()
		r.refigure.Store(true)
	case id == radioFind:
		r.findShow("Radio", v)
		r.tunerFind()
	case id == videoFind:
		r.findShow("Video", v)
		r.televisionFind()
	case id == presetName:
		r.presetText(id)
	case id == synthPresetField || id == attractor.OutlineFrozenID:
		r.fieldShow(id, v)
	case id == stlPath:
		if v == "" {
			return
		}
		name := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(v), ".stl"), ".STL")
		r.stl.wire, r.stl.label, r.stl.built = r.stl.read, name, ""
		r.stl.read = attractor.STLWire{}
		// The picker back on the file, so it is what is shown.
		if i, ok := r.byID["stlfile-builtin"]; ok && r.ctls[i].Value != "" {
			r.ctls[i].Value = ""
			r.turn(&r.ctls[i])
		}
		r.refigure.Store(true)
	}
}

// fieldShow writes text in the field of text control id, or what the field says in its
// place when it is empty.
func (r *Rack) fieldShow(id, text string) {
	box, ok := r.pic.Ctls[id]
	if !ok {
		return
	}
	for i, hint := range r.cat.Picture.Items {
		if hint == nil || hint.Text == "" || hint.Border == nil || hint.FontFace == "dmd" || hint.FontFace == "dseg" || !inside(hint, box) {
			continue
		}
		if text == "" {
			r.fieldHintShow(i)
			return
		}
		it, ink := *r.pic.Items[i], fieldInk
		it.Ink, it.Text = &ink, text
		if hint.FontSize > 0 {
			it.Text = textEnd(text, int(hint.W/(hint.FontSize*0.6))-1)
		}
		r.setItem(i, &it)
		return
	}
}

// fieldInk is the color of a word typed in a field.
const fieldInk = 0xd8dde2

// stlFileMax is the largest STL file read: five million triangles, and the
// model draws some twenty thousand of them.
const stlFileMax = 256 << 20

// stlFileRead reads and parses the STL file at path.
func stlFileRead(path string) (attractor.STLWire, error) {
	f, err := fileOpen(path)
	if err != nil {
		return attractor.STLWire{}, err
	}
	defer f.Close() //nolint:errcheck // only read
	data, err := io.ReadAll(io.LimitReader(f, stlFileMax+1))
	if err != nil {
		return attractor.STLWire{}, err
	}
	if len(data) > stlFileMax {
		return attractor.STLWire{}, fmt.Errorf("%s is larger than %d MB", path, stlFileMax>>20)
	}
	return attractor.STLFileWire(data)
}

// stlFileSet is Set for stlPath: the file is read with no lock held, so the
// rack goes on meanwhile, and a file refused leaves the control as it was.
func (r *Rack) stlFileSet(path string) error {
	r.mu.Lock()
	same := path == r.value(stlPath)
	r.mu.Unlock()
	if same {
		return nil
	}
	var w attractor.STLWire
	if path != "" {
		var err error
		if w, err = stlFileRead(path); err != nil {
			return fmt.Errorf("%s: %w", stlPath, err)
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stl.read = w
	return r.set(stlPath, path)
}

// customControls gives each constant the equations name a knob, a surface its
// size and a shape its ranges, as the page builds them, seeded with the value.
// Called with r.mu held.
func (r *Rack) customControls() {
	for _, k := range r.custom.ShapeKnobsNow() {
		r.addControl(racktui.Control{
			ControlInfo: controlspec.ControlInfo{
				ID: k.ID, Label: k.Label, Module: modelModule,
				Min: float64(k.Min), Max: float64(k.Max), Step: float64(k.Step), Def: float64(k.Def),
			},
			Value: strconv.FormatFloat(float64(r.custom.ShapeValue(k)), 'g', -1, 32),
		})
	}
	if _, surface, _ := r.custom.Flavor(); surface {
		r.addControl(racktui.Control{
			ControlInfo: controlspec.ControlInfo{
				ID: "custom-extent", Label: "size", Module: modelModule,
				Min: 0.2, Max: 10, Step: 0.1, Def: 1.5,
			},
			Value: strconv.FormatFloat(float64(r.custom.Extent()), 'g', -1, 32),
		})
	}
	for _, name := range r.custom.Params() {
		v, _ := r.custom.Param(name)
		r.addControl(racktui.Control{
			ControlInfo: controlspec.ControlInfo{
				ID: "custom-" + name, Label: name, Module: modelModule,
				Min: -10, Max: 10, Step: 0.01, Def: 1,
			},
			Value: strconv.FormatFloat(float64(v), 'g', -1, 32),
		})
	}
}

// TextInUse is the text controls the model takes now, each with the module
// a surface shows it in: the page shows them in the model's bank, and its
// picture places none of them. Custom's fourth equation is there while it
// has one, as the page builds it only while 4d w is on.
func (r *Rack) TextInUse() map[string]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var ids []string
	switch r.panelModel() {
	case "custom":
		for i := range 4 {
			id := "custom-eq-" + strconv.Itoa(i)
			if i < 3 || r.value(id) != "" {
				ids = append(ids, id)
			}
		}
	case "scopetext", attractor.ScanimateModel:
		ids = []string{"stext-in"}
	case "stlfile":
		ids = []string{stlPath}
	}
	if len(ids) == 0 {
		return nil
	}
	out := make(map[string]string, len(ids))
	for _, id := range ids {
		if _, ok := r.byID[id]; ok {
			out[id] = modelModule
		}
	}
	return out
}

// Prompt is the text the rack is waiting for, once: the path that STL File's
// load switch asks for, the Player's LOAD or Measure's.
func (r *Rack) Prompt() (id, ask string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.prompt == "" {
		return "", "", false
	}
	id, r.prompt = r.prompt, ""
	switch id {
	case midiPath:
		return id, "MIDI file to load", true
	case roomPath:
		return id, "calibration file to load", true
	}
	return id, "STL file to load", true
}
