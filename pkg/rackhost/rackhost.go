// Package rackhost is the rack without a browser: what `chaosrack` runs on a
// host, where there is no page to drive.
//
// The panel is the page's, as the catalog recorded it (pkg/rackcatalog): its
// modules, its controls and the picture the page look draws. The values are
// this Rack's own — set by the panel, kept here, and shown by turning the
// picture's knob pointers — and the model is drawn here too, from the same
// figures and trajectories `chaosrack render` draws, with no GPU.
//
// The sound is made here too and played on the host's speakers (sound.go):
// the signal generators, Model Out, the Matrix with its drum lanes, the keys
// with the Synth bay, and the scope games' blips (games.go), through the
// Mixer's speaker pins. The Mixer's RACK rows mix them, and the capture of
// the machine's audio, into the rack's signal, which the audio models draw
// (bus.go). The Effects bay (effects.go) is on its way to both.
package rackhost

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/0magnet/lattice"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/preset"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/takens"
	"github.com/0magnet/chaosrack/pkg/videochain"
)

// Rack is a rack held in this process.
type Rack struct {
	mu sync.Mutex
	// frames is when the scene was drawn, for the measures (measures.go).
	frames frameClock
	cat    *rackcatalog.Catalog
	// sceneWide and sceneHigh are the pixels of the scene that is drawn.
	sceneWide, sceneHigh int
	screenHand           screenHand
	// zoomCarry is what the wheel has moved the zoom that has not yet come
	// to a step of it (zoomWheel).
	zoomCarry float64
	// modelTouched is the model a hand on the figure has chosen (figurehand.go).
	modelTouched string

	ctls []racktui.Control // the catalog's, with this rack's values
	byID map[string]int
	// families are the families' dials among the first familiesRead of ctls (familyDials).
	families     []int
	familiesRead int

	// store is where what is saved is kept, synthPresets the synth presets
	// saved, and synthPresetQuiet while PRST turns and moves no knob.
	store        Store
	synthPresets preset.List
	// looks is the Looks bay (looks.go).
	looks            looksDeck
	room             roomRack
	synthPresetQuiet bool

	pic   *rackpic.Picture
	parts *partIndex // while calibrate runs
	stand rackStand  // where the modules stand (rackstand.go)

	setupsNamed attractor.RackSetups // those kept under a name
	setupOpened attractor.RackSetup  // how the rack stood as its editor was opened
	// reactions is the reaction strip's (reactions.go).
	reactions reactions
	ptrs      map[string]pointer // each dial's pointer, by control id
	reads     map[string]readout // each control's display, by control id

	effectPanel *attractor.EffectPanel // the effects' knobs that have an off
	lamps       map[string]int         // each Mixer pin's lamp, by control id
	rings       map[string]ledRing     // each knob's LED ring, by control id
	modelAt     map[string]modelCell   // the MODEL cells' parts, by selector
	paging      bankPager              // the bank's pages (bankpages.go)
	optRings    map[string]optionRing  // each selector's ring of option words, by control id
	smallKnobs  map[string]int         // the pointer of each selector on a small knob, by control id
	ladders     featureLadders         // the Features module's ladders
	changed     map[int]int            // item index → the generation it last changed in
	full        int                    // the generation the picture was last rebuilt in

	// The model bank. The picture's items are those outside the bank region
	// (the first outside of them, in the catalog's order, never moved) and
	// then the bank as the page draws it for the model chosen; inBank is the
	// controls drawn in the region now, and calib what each was captured at.
	outside    int
	recorded   []*rackpic.Item // those as the catalog has them, whatever the rack writes on them
	outsideBox map[string][4]float64
	inBank     map[string]bool
	// layerShown is that the View's cells are of the layer inside (layerview.go).
	layerShown, layerDrawing bool
	calib                    map[string]string
	// flatTurning is the model auto-rotate was turned on for by hand or by a
	// link. A plane figure turns only then, as the page switches it off when
	// one is chosen.
	flatTurning string
	// modelSwitchOn is the switch a model chosen by a name it had once has
	// turned on (modelNamed), "" for none.
	modelSwitchOn string
	selector      string
	// opening is whether and how it shows models in their opening view.
	opening opening
	// framings counts the times the view was asked to be framed anew.
	framings int

	scene scene
	// caption is narration over the scene (caption.go).
	caption captionState

	// params is this rack's own values of the constants, its integrator and
	// Custom's equations. Whatever runs a flow or a map does it in Use.
	params *dynamics.ParamSet
	// flow is each flow constant the rack can set, by id: the value the
	// integrator reads (dynamics.Params). refigure says one has changed
	// since the figure was built.
	flow      map[string]dynamics.Param
	flowDials []flowDial // of flow, for flowValues
	refigure  atomic.Bool
	// trailAnew has the model's own trail start again.
	trailAnew atomic.Bool
	// mutate is RANDOM, MUTATE and the sheet of variations (mutate.go).
	mutate attractor.Mutate

	sound    *sound
	chance   *chance    // what it picks at random draws from (random.go)
	mx       matrixPic  // the Matrix's parts in the picture
	keys     keysPic    // the keys in the picture, and the one the pointer holds
	drumPads drumsPic   // the Drums bay's pads in the picture
	radio    radioShown // the Radio's stations and its dial (RadioLookup)
	// audioSource is what the capture records: "monitor" (what is playing),
	// "default" (the input), or a source's ID.
	audioSource string
	// stereo is the Stereo Embedding's scope, which keeps its trigger's
	// memory from frame to frame (bus.go).
	stereo stereoView
	// turning is how far the Takens Embedding's TURN has turned it.
	turning takens.Turning
	// outline is which closed curve the Keys go round (keyoutline.go), and
	// outlineQuiet is set while FREEZE is turned to show it.
	outline      attractor.OutlineSource
	outlineQuiet bool
	// grid is the Grid's cells (grid.go), and cellOver the values the cell
	// being drawn has in place of the knobs'.
	grid     gridView
	cellOver map[string]float64
	// cellLayer is the layer of the Looper's, from 1, that the cell being
	// worked out draws instead of the rack's signal, and 0 for none.
	cellLayer int
	loopPic   loopPic
	// color is what the audio gradient sources color from (audiocolor.go).
	color colorFeed
	// colorKey is the color key as last drawn (colorkey.go).
	colorKey colorKeyDrawn
	// back is the backdrop's own colors (backlayer.go).
	back backLayer
	// behind is BEHIND's picture as last drawn (backdrop.go).
	behind backdropShown
	// behindLines is the Rutt-Etra BEHIND as it was last drawn.
	behindLines ruttBehindShown
	// mod is the Mod module's matrix and what its routes make (modmatrix.go).
	mod modView
	// knobParts are the picture's knobs, which KNOB restyles (knobstyle.go).
	knobParts knobParts
	// caps are the letters on knobs' caps that turn with each pointer
	// item (findCaps).
	caps map[int][]int
	// modelWas is the model MODEL's OFF left (modelOnSet).
	modelWas string
	// analyzers are the flat analyzers, which keep their meters and averages
	// from frame to frame (analyzers.go).
	analyzers analyzers
	// legendItem is each programmable switch's legend display (modelsw.go).
	legendItem map[string]int
	skinKept   skinMade // SKIN's mesh (skinmesh.go)
	// faceFigures are the models on the Video Solids' faces, the picture loop's alone.
	faceFigures attractor.FaceFigures
	// custom is Custom's system, compiled and registered (custom.go).
	custom *attractor.CustomSystem
	// stl is the STL File model's wireframe (stl.go).
	stl stlView
	// lattice is the Lattice's stack of terminals (lattice.go).
	lattice *attractor.LatticeStack
	// latFig is the model chosen on SRC as it is handed to the Lattice
	// (latticefig.go).
	latFig latticeFig
	// anim is the terminal animation running (termanim.go).
	anim animView
	// shell is the Host Terminal's shell (hostterm.go).
	shell shellView
	// websh is the Terminal's shell (websh_linux.go).
	websh shellView
	// desk is the Desk's windows (desk.go).
	desk deskView
	// meters are the measurement modules (meters.go).
	meters meterBank
	// rec is the Record module's take, region the part of the scene it takes, and recSaved
	// where the last one was written (record.go).
	rec      recorder
	region   recordRegion
	recSaved string
	// recSaving counts the takes being written, and recTrouble is what the status line
	// says of the last.
	recSaving  sync.WaitGroup
	recTrouble atomic.Pointer[recordTrouble]
	// recDone, when set, is told where the take being ended went (RecordStop).
	recDone chan recordResult
	// saveDir is where takes and exports are written, "" for the working
	// directory (SaveDirSet).
	saveDir string
	// still is STILL, views the Presets module, and pressed what the button just pressed
	// does with no lock held (Act).
	still stillShot
	views presetDeck
	// measured is MEASURE, and keysAt the small keys of the panel (panelkeys.go).
	measured  figureMeasure
	panelKeys []panelKey
	keysAt    []panelKeyAt
	pressed   func() error
	// persistSaved is where PERSIST's E last wrote its STL (persistexport.go).
	persistSaved string
	// video is the scene as live video, nil without --video-out (videoout.go).
	video *videoLive
	// jamNext is when Jam next hops, 0 for at once (jam.go).
	jamNext float64
	// water is BEHIND's water lens, and waterEnv the loudness that drives
	// it (water.go).
	water    waterLens
	waterEnv envFollower
	// shaders is the Shader model's sound, clock and loaded file (shader.go).
	shaders shaderView
	// drift is the palette's turn with time (look.go).
	drift paletteDriftClock
	// rainbow is how far the rainbow has moved along the figure (look.go).
	rainbow paletteDriftClock
	// cam is CAM's camera (camera.go).
	cam         camFeed
	pictureCalm videochain.Calm // how fast its levels swing (pictureeffects.go)
	videoIn     videoFeed       // the Video bay's picture (video.go)
	// videoChannels are what its other channels have on (videochannels.go).
	videoChannels videoChannelRack
	reveal        revealRack
	cubeCamera    attractor.CubeCamera
	cubeHand      cubeCameraHand
	tuner         radioTuner       // the Radio's stations (tuner.go)
	television    television       // the Video bay's (television.go)
	loader        loader           // LOAD (load.go)
	dropping      sync.Mutex       // held while dropped files are taken (drop.go)
	midi          midiInput        // MIDI (midi.go)
	videoScopes   videoScopeBank   // the scopes on it (videoscopes.go)
	slow          slowScanReceiver // what the Slow scan receives (slowscan.go)
	scanimate     scanimateView
	// turtleAim is what the Turtle's VIEW last turned the scene for, and
	// poseTo the pose it asks for, taken by the next Scene (turtleview.go).
	turtleAim turtleAim
	poseTo    *[3]float64
	// canvasKinds is what each of the panel's screens is, and tubes the
	// scopes' phosphors (canvases.go, scopes.go).
	canvasKinds map[int]panelCanvas
	// monitorPictures are the monitors' to draw in, by size (monitorFrame).
	monitorPictures map[image.Point]*image.RGBA
	tubes           [scopeCount]scopeTube
	// prompt is the text control the panel is to ask for (text.go).
	prompt string
	// viewAngle is the scene's pose as last drawn, for what turns with the view
	// (the Lattice's programs).
	viewAngle [3]float64
	viewEye   [3]float64 // and where the camera then stood, in the figure's axes
	// settings are the names of the controls whose positions have them, where
	// the catalog has none (settings.go).
	settings map[string]attractor.Setting
	// fed is a rack whose capture is handed to it (offline.go) rather than
	// recorded from this machine.
	fed bool
}

// New is a rack at the catalog's defaults.
func New() (*Rack, error) {
	cat, err := rackcatalog.Load()
	if err != nil {
		return nil, err
	}
	return NewOf(cat)
}

// NewOf is a rack at the defaults of catalog cat, which it leaves as it is.
func NewOf(cat *rackcatalog.Catalog) (*Rack, error) {
	c := newChance()
	r := &Rack{
		chance:      c,
		mutate:      attractor.Mutate{Chance: c.Float64},
		cat:         cat,
		ctls:        append([]racktui.Control(nil), cat.Controls...),
		byID:        map[string]int{},
		ptrs:        map[string]pointer{},
		reads:       map[string]readout{},
		lamps:       map[string]int{},
		rings:       map[string]ledRing{},
		optRings:    map[string]optionRing{},
		smallKnobs:  map[string]int{},
		changed:     map[int]int{},
		audioSource: "monitor",
		stereo:      stereoView{scope: attractor.NewStereoScope()},
		back:        backLayer{pal: attractor.DefaultBackPalette},
		analyzers:   newAnalyzers(c),
		custom:      attractor.NewCustomSystem(),
		lattice:     attractor.NewLatticeStack(),
		desk:        newDesk(),
		meters:      newMeterBank(),
		effectPanel: attractor.NewEffectPanel(),
		params:      dynamics.NewParamSet(),
	}
	r.scene.trail.params, r.scene.cloud.params, r.grid.params = r.params, r.params, r.params
	for i, c := range r.ctls {
		r.byID[c.ID] = i
	}
	r.addFlowParams()
	r.figuresRead()
	r.nameSettings()
	r.addViewControls()
	r.addLissajousKeys()
	r.effectsSourceName()
	r.calib = map[string]string{}
	for _, c := range r.ctls {
		r.calib[c.ID] = c.Value
	}
	r.selector = r.modelControl()
	r.looks.start(r)
	r.analyzers.xfer.Room, r.analyzers.wfall.w.Room = &r.room.meter, &r.room.meter

	p := *cat.Picture
	p.Gen = 1
	r.pic = &p
	r.standStart()
	r.outsideBox = map[string][4]float64{}
	if cat.Banks == nil {
		// A catalog without banks: the one picture, whole.
		p.Items = append([]*rackpic.Item(nil), cat.Picture.Items...)
		r.outside = len(p.Items)
		for id, b := range cat.Picture.Ctls {
			r.outsideBox[id] = b
		}
	} else {
		// Only the items outside the bank: the copy of the picture still has
		// the catalog's, which would stay under every later bank.
		p.Items = nil
		for _, it := range cat.Picture.Items {
			if !rackcatalog.InBank(it, cat.BankRegion) {
				p.Items = append(p.Items, it)
			}
		}
		r.outside = len(p.Items)
		for id, b := range cat.Picture.Ctls {
			if !inBox(b, cat.BankRegion) {
				r.outsideBox[id] = b
			}
		}
	}
	r.recorded = slices.Clone(p.Items)
	p.Ctls = r.outsideBox
	r.findCaps()
	r.calibrate(0, r.outside, func(string) bool { return true }, nil)
	r.params.Use(r.custom.Compile)
	r.seedCustomKnobs()
	r.addTextControls()
	r.addModControls()
	r.findLegends()
	r.panelKeys = panelKeysAll()
	r.bankControls()
	r.layerControls()
	r.useBank(r.model())
	r.scene.start()
	r.sound = newSound(c)
	r.sound.model.params = r.params
	r.soundStart()
	r.followMode(r.colorsModel())
	r.showModelSwitches(r.model())
	r.gridTargets(r.model())
	r.gridCells()
	r.findMatrix()
	r.findKeys()
	r.findDrums()
	r.findLooper()
	r.panelKeysMark(0, r.outside)
	r.presetParts()
	return r, nil
}

// inBox reports whether a box's middle is in the region rg.
func inBox(b, rg [4]float64) bool {
	x, y := b[0]+b[2]/2, b[1]+b[3]/2
	return x >= rg[0] && x <= rg[0]+rg[2] && y >= rg[1] && y <= rg[1]+rg[3]
}

// useBank draws the model bank as the page draws it for model: its items in
// place of the last model's, its controls' boxes, and their pointers and
// readouts calibrated to it and turned to this rack's values.
func (r *Rack) useBank(model string) {
	r.grid.hand.panelOf = model
	if model != "turtle" {
		r.releaseTurtleAim()
	}
	b := r.cat.Banks[model]
	if b == nil {
		return
	}
	r.layerBoxes()
	b = r.bankPaged(model, b)
	for id := range r.inBank {
		delete(r.ptrs, id)
		delete(r.reads, id)
		delete(r.rings, id)
	}
	r.pic.Items = append(r.pic.Items[:r.outside:r.outside], b.Items...)
	ctls := make(map[string][4]float64, len(r.outsideBox)+len(b.Ctls))
	for id, box := range r.outsideBox {
		ctls[id] = box
	}
	r.inBank = map[string]bool{}
	for id, box := range b.Ctls {
		ctls[id] = box
		r.inBank[id] = true
	}
	r.pic.Ctls = ctls
	// The bank was captured with each control at its default, and the
	// selector on this model.
	captured := func(c *racktui.Control) string {
		switch c.ID {
		case r.selector:
			return model
		case bankInside:
			return c.Value
		}
		return r.calib[c.ID]
	}
	r.findCaps()
	r.calibrate(r.outside, len(r.pic.Items), func(id string) bool { return r.inBank[id] && bankFaceOf(id) == id }, captured)
	r.bankFacesFind()
	for id := range r.inBank {
		i, ok := r.byID[id]
		if !ok || bankFaceOf(id) != id {
			continue
		}
		c := &r.ctls[i]
		if r.headed(id) || c.Value != captured(c) {
			r.turn(c)
		}
	}
	r.cellsLight()
	for i := range r.changed {
		if i >= r.outside {
			delete(r.changed, i)
		}
	}
	r.findKnobs(r.outside)
	r.lookKnobs()
	r.findReadouts()
	r.findMeters()
	r.findLadders()
	r.colorLEDs()
	r.paintRings()
	r.pic.Gen++
	r.full = r.pic.Gen
	// The bank's items replaced the overlays; they go back over it.
	r.grid.markAt, r.grid.marked = -1, ""
	// The Mod matrix is in the bank: its parts are found again, its rows
	// pointed at this model.
	r.findMod()
	r.modRetarget(model)
	r.placeSweptMarks()
	r.panelKeysMark(r.outside, len(r.pic.Items))
	r.layerShow()
}

var (
	_ racktui.Source   = (*Rack)(nil)
	_ racktui.Pictured = (*Rack)(nil)
	_ racktui.Paced    = (*Rack)(nil)
	_ racktui.GameKeys = (*Rack)(nil)
	_ racktui.Typist   = (*Rack)(nil)
	_ racktui.Prompter = (*Rack)(nil)
)

// Modules is the catalog's, as they stand (rackstand.go).
func (r *Rack) Modules() ([]racksurface.Item, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stand.items(r.cat.Modules), r.cat.SlotsPerRow, nil
}

// Controls is every control with its value now. Of the models that can be inside, it has
// the knobs of the one that is.
func (r *Rack) Controls() ([]racktui.Control, error) {
	all, err := r.ControlsInto(nil)
	return slices.DeleteFunc(all, func(c racktui.Control) bool { return bankOnly(c.ID) }), err
}

// ControlsInto is Controls in the storage of into, which is written over, and with them
// the bank's faces of controls that stand elsewhere, for a front end with a panel.
func (r *Rack) ControlsInto(into []racktui.Control) ([]racktui.Control, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	into = into[:0]
	for i := range r.ctls {
		if id := r.ctls[i].ID; !r.insideKnobRefused(id) && (!bankOnly(id) || r.inBank[id] || r.layerShown && layerFaceAt(id) != nil) {
			into = append(into, r.ctls[i])
		}
	}
	r.viewControlsShow(into)
	if r.stand.moved {
		for i := range into {
			into[i].Loc = r.stand.address(into[i].Loc)
		}
	}
	return into, nil
}

// Set moves one control, as a hand would. A value the control cannot take is
// refused, as the page refuses it: a select takes one of its options, a
// switch 1 or 0, and a dial a number, held to its travel.
func (r *Rack) Set(id, value string) error {
	id = bankFaceOf(id)
	r.mu.Lock()
	r.effectPanel.Asked(id)
	r.mu.Unlock()
	err := r.setPlain(id, value)
	if id == "auto-rotate" && value == "0" && err == nil { // it stands still, as on the page
		err = r.rotationStop()
	}
	if id == rackBaySwitch && err == nil {
		r.mu.Lock()
		r.rackBayKeep()
		r.mu.Unlock()
	}
	return err
}

// rotationStop has the rate knobs turn the model no longer.
func (r *Rack) rotationStop() error {
	for _, id := range rotationKnobs {
		if err := r.setPlain(id, "0"); err != nil {
			return err
		}
	}
	return nil
}

// setPlain is Set for what does not ask for that control in so many words.
func (r *Rack) setPlain(id, value string) error {
	return r.setProbed(id, func() error { return r.setHeld(id, value) })
}

// setHeld is Set's work, which takes the rack's locks itself.
func (r *Rack) setHeld(id, value string) error {
	r.sound.hand()
	switch id {
	case stlPath:
		return r.stlFileSet(value)
	case midiPath:
		return r.midiFileSet(value)
	case roomPath:
		return r.roomFileSet(value)
	case controlspec.ModelOnID:
		return r.modelOnSet(value != "0")
	}
	if id == attractor.GridCellsControl {
		return r.cellsNamed(value)
	}
	if _, on := attractor.ModelNow(value); on != "" && id == r.ModelControl() {
		return r.ModelSelect(value)
	}
	if id == attractor.LinkLoop { // a loop as a link carries it, for a scene
		return r.linkLoopLoad(value)
	}

	r.mu.Lock()
	r.opening.setNoted(id)
	err := r.set(id, value)
	// A knob in the Colors module turned: the rings are the
	// operator's from now on (followMode).
	if i, ok := r.byID[id]; ok && err == nil && !r.back.editing && r.ctls[i].Module == attractor.ColorsModule {
		r.analyzers.colors.Choose()
	}
	r.mu.Unlock()
	// The speaker is told what to play with no lock held: a speaker that
	// starts asks for samples (Fill) before it returns.
	r.sound.tell()
	return err
}

// flatTurningNote keeps what model auto-rotate was turned on for, control id
// having been set to v. Another model, or the section posed anew (poseKey),
// comes up still. Called with r.mu held.
func (r *Rack) flatTurningNote(id, v string) {
	switch {
	case id == "auto-rotate":
		if v == "1" {
			r.flatTurning = r.model()
		}
	case id == r.selector || isFamily(id) || id == "lattice-src" || id == "sect-view":
		r.flatTurning = ""
	}
}

// turningAxes are the axes the model turns about, and whether auto-rotate
// turns it: a flat model only when it was turned on for it.
func turningAxes(auto, flat, flatTurning bool, rate [3]float64) (turns bool, axes [3]bool) {
	turns = auto && (!flat || flatTurning)
	return turns, [3]bool{rate[0] != 0, rate[1] != 0 || turns, rate[2] != 0}
}

// lookSet paints what the panel's look id is of.
func (r *Rack) lookSet(id string) {
	switch id {
	case "knob-style":
		r.lookKnobs()
		return
	case rackBaySwitch:
		r.metalMake()
		r.pic.Gen++
		r.full = r.pic.Gen
		return
	}
	r.colorLEDs()
	r.paintRings()
}

// setElsewhere is set for what is no control of the catalog's: a pad of the Looks, the
// view, the bank's second MODEL cell, and the Grid's old controls.
func (r *Rack) setElsewhere(id, value string) (handled bool, err error) {
	if id == bankInside {
		return true, r.set(attractor.InsideModel, value)
	}
	if handled, err = r.layerSet(id, value); handled {
		return true, err
	}
	if r.insideKnobRefused(id) {
		return true, fmt.Errorf("%q is a knob of %s, and the model inside is %s", id, strings.Join(r.paging.insideOf[id], " and "), r.insideModel())
	}
	if i, ok := attractor.LooksPadOf(id); ok {
		if value == "0" {
			return true, nil
		}
		return true, r.looksPress(i)
	}
	if handled, err = r.viewControlSet(id, value); handled {
		return true, err
	}
	return r.gridOldControl(id, value), nil
}

// set is Set with r.mu held.
func (r *Rack) set(id, value string) error {
	if id = bankFaceOf(id); id == "mode-select" && r.selector != "" {
		id = r.selector // the page's model select, which this rack keeps in a bay
	}
	if taken, err := r.backTakes(id, value); taken {
		return err
	}
	if id == r.selector && id != "" {
		// A family's member, by its own key (a link's #sprottb): the family's
		// position, with its lettered dial on it.
		if dial, first := r.familyOf(value); dial != "" && value != first {
			return r.playModel(value)
		}
	}
	if handled, err := r.setElsewhere(id, value); handled {
		return err
	}
	i, ok := r.byID[id]
	if !ok {
		return fmt.Errorf("the rack has no control %q", id)
	}
	c := &r.ctls[i]
	v, err := r.settled(c, value)
	if err != nil {
		return fmt.Errorf("%s: %w", id, err)
	}
	if r.cellModelTakes(id, v) || r.cellTakes(c, v) {
		return nil // one cell's
	}
	if v == c.Value {
		return nil
	}
	if attractor.OutlineFreezeSwitch(id) && !r.outlineQuiet {
		return r.outlineFreeze(id) // which turns the switch if it froze anything
	}
	if id == r.selector || isFamily(id) || id == "lattice-src" {
		r.focusAll() // the model is every cell's
		r.mutate.ModelChosen(mutateRack{r})
	}
	c.Value = v
	r.mirrorIntegrator(id, v)
	r.mirrorColorLock(id, v)
	r.flatTurningNote(id, v)
	for _, s := range r.soundSet(id) {
		// A generator's OUT moves its pins, as a hand on the Mixer would, so
		// their lamps light too, and the pins turn OUT; a preset moves the
		// steps.
		if err := r.set(s[0], s[1]); err != nil {
			return err
		}
	}
	if c.Module == modelModule && !figureFree(id) {
		r.refigure.Store(true)
	}
	r.persistSet(id, v)
	if attractor.EffectsRouted(id) {
		r.modRetarget(r.panelModel())
	}
	if over, err := r.setFollow(id, v); over {
		return err
	}
	if c.IsText {
		r.textSet(id, v)
	}
	if _, ok := r.flow[id]; ok {
		// The scene puts it in the rack's constants before its next step
		// (flowValues).
		r.refigure.Store(true)
	}
	if id == r.selector || isFamily(id) || id == "lattice-src" {
		return r.modelEntered(id, v)
	}
	r.turnCells(c)
	return nil
}

// setFollow does what control id going to v asks for besides, over when that is all of
// it. Called with r.mu held.
func (r *Rack) setFollow(id, v string) (over bool, err error) {
	switch id {
	case controlspec.PowerID:
		r.powerSet()
	case "led-color", "knob-style", rackBaySwitch:
		r.lookSet(id)
	case midiSwitch:
		r.midiSet()
	case radioBand:
		r.tunerBandSet()
	case attractor.OutlineShapeID, attractor.OutlineFrozenID:
		if err := r.outlineSet(); err != nil {
			return true, err
		}
	case "modmx-dest", "modmx-depth", "modmx-src", "modmx-shape":
		r.modSet(id)
	case attractor.MeasureControl:
		r.measured.Turned()
	case attractor.InputSelect:
		r.videoChannelChoose(r.inputAt())
	case presetSaved:
		if err := r.set(presetName, v); err != nil {
			return true, err
		}
		r.presetText(id)
	case recordRegionSwitch, recordSwitch:
		return true, r.recordSwitched(id)
	case "bg-visual", "skin-visual":
		r.backFollow()
	default:
		r.gridControlSet(id, v)
	}
	return false, nil
}

// modelEntered brings the rack to the model the selectors now say, id being at v. Called with
// r.mu held.
func (r *Rack) modelEntered(id, v string) error {
	if id == "lattice-src" {
		if err := r.latticeShapeSet(v); err != nil {
			return err
		}
	}
	m := r.model()
	r.opening.chosen(m)
	r.followMode(r.colorsModel())
	r.openingPose(m)
	r.gridTargets(m)
	// Takens measures τ once on entry, as the page re-arms it on every
	// mode change: the signal may have changed while it was away.
	r.analyzers.tau.Arm()
	r.frameAnew()
	if m != "sprottmorph" {
		r.analyzers.morph.run.Leave() // coming back enters it afresh, as the page does
	}
	// In the Lattice, its bank: SRC and how it draws.
	bank := m
	if r.value(r.selector) == "lattice" {
		bank = "lattice"
	}
	r.useBank(bank)
	r.showModelSwitches(m)
	return nil
}

// latticeShapeSet turns SHAPE to the lattice's own solid that SRC is on; a model
// there is played.
func (r *Rack) latticeShapeSet(source string) error {
	name, solid := strings.CutPrefix(source, latticeSolid)
	i := slices.Index(lattice.ShapeNames(), name)
	if !solid || i < 0 {
		return nil
	}
	return r.set("lattice-shape", strconv.Itoa(i))
}

// settle is value as control c holds it, or why it cannot be.
func (r *Rack) settle(c *racktui.Control, value string) (string, error) {
	if mode, ok := dynamics.SteerParam(c.ID); ok && dynamics.HoldRefusal(mode) != "" {
		return strconv.FormatFloat(c.Def, 'g', -1, 64), nil // disabled: its tooltip says why
	}
	if c.IsText {
		return value, nil // as it was typed
	}
	value = attractor.SettleText(knobKind(c.ID), strings.TrimSpace(value))
	switch {
	case c.IsSwitch:
		switch strings.ToLower(value) {
		case "1", "on", "true", "yes", "y":
			return "1", nil
		case "0", "off", "false", "no", "n":
			return "0", nil
		}
		return "", fmt.Errorf("%q is not on or off", value)
	case c.IsSelect:
		if r.settingNumbered(c) {
			if f, err := strconv.ParseFloat(value, 64); err == nil && !math.IsNaN(f) {
				return settingAt(c, f), nil
			}
		}
		for _, o := range c.Options {
			if o == value {
				return value, nil
			}
		}
		return "", fmt.Errorf("%q is not one of: %s", value, strings.Join(c.Options, " "))
	}
	f, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return "", fmt.Errorf("%q is not a number", value)
	}
	if c.Max > c.Min {
		f = r.held(c.ID, c.Min, c.Max, f)
	}
	return strconv.FormatFloat(f, 'f', -1, 64), nil
}

// number is a control's value as a number, 0 when it is not one: or the
// value a grid cell being drawn has in its place (grid.go).
func (r *Rack) number(id string) float64 {
	routed, moved := r.mod.over[id] // a route's, this frame (modmatrix.go)
	if v, ok := r.cellOver[id]; ok {
		if !moved {
			return v
		}
		// Moved as far about the cell's own value.
		v += routed - r.knob(id)
		if c := &r.ctls[r.byID[id]]; c.Max > c.Min {
			v = min(max(v, c.Min), c.Max)
		}
		return v
	}
	if moved {
		return routed
	}
	return r.knob(id)
}

// exactly is f, read from control c's text, or the default that text is short for: one may
// lie between two stops of its knob, and stands until the knob is turned, as on the page.
func (r *Rack) exactly(c *racktui.Control, text string, f float64) float64 {
	if c.Def != 0 && !c.IsSelect && math.Abs(c.Def-f) <= c.Step && text == r.calib[c.ID] {
		return c.Def
	}
	return f
}

// knob is the number a control stands at, whatever a route does to it.
func (r *Rack) knob(id string) float64 {
	value := r.value(id)
	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	if i, ok := r.byID[id]; ok {
		return r.exactly(&r.ctls[i], value, f)
	}
	return f
}

// value is a control's value, "" when the rack has none. One the panel shows
// for a cell of the Grid has what it is for all of them (gridHand.shared).
func (r *Rack) value(id string) string {
	if v, ok := r.back.front[id]; ok {
		return v // the panel shows the backdrop's (backlayer.go)
	}
	if v, ok := r.grid.hand.shared[id]; ok {
		return v
	}
	if i, ok := r.byID[id]; ok {
		return r.ctls[i].Value
	}
	return ""
}

// ── the picture ─────────────────────────────────────────────────────────

// pointer is a dial's pointer in the picture, and where the page drew it.
type pointer struct {
	item int     // the picture item
	at   float64 // its angle in the catalog, in degrees
	v0   float64 // the dial's value then
}

// calibrate finds the pointers and readouts of the controls only picks among
// the picture's items lo to hi, against the values captured gives (each
// control's value now, when nil): what the page drew for those values is
// where a new value is drawn from.
func (r *Rack) calibrate(lo, hi int, only func(id string) bool, captured func(c *racktui.Control) string) {
	r.parts = r.partIndexed(lo, hi)
	defer func() { r.parts = nil }()
	if captured == nil {
		captured = func(c *racktui.Control) string { return c.Value }
	}
	for i := range r.ctls {
		c := &r.ctls[i]
		if !only(c.ID) {
			continue
		}
		box, ok := r.pic.Ctls[c.ID]
		if !ok {
			continue
		}
		v := captured(c)
		if p, ok := r.findPointer(c, v, box, lo, hi); ok {
			r.ptrs[c.ID] = p
		}
		names, ringed := r.findOptionRing(c, v, box, lo, hi)
		if ringed && !r.headed(c.ID) {
			r.optRings[c.ID] = names
		}
		if r.headed(c.ID) {
			r.findModelCell(c.ID, box, lo, hi)
		} else if ringed && !names.skirt {
			delete(r.reads, c.ID) // the lit name alone says it
		} else if ro, ok := r.findDisplay(c, v, box, lo, hi); ok {
			r.reads[c.ID] = ro
		}
		r.stepShow(c, box, lo, hi)
		r.smallKnobFind(c, box, lo, hi)
		if rg, ok := r.findRing(box, lo, hi); ok {
			rg.dormant = r.ringDormant(rg, c, v)
			r.rings[c.ID] = rg
		}
		if !isPin(c.ID) {
			continue
		}
		if l, ok := r.findLamp(box, lo, hi); ok {
			r.lamps[c.ID] = l
		}
	}
}

// findDisplay is the display that says c's value v.
func (r *Rack) findDisplay(c *racktui.Control, v string, box [4]float64, lo, hi int) (readout, bool) {
	if ro, ok := r.markedReadout(c); ok {
		return ro, true
	}
	if ro, ok := r.smallReadout(c, lo, hi); ok {
		return ro, true
	}
	if ro, ok := r.findReadout(c, v, box, lo, hi); ok {
		return ro, true
	}
	if ro, ok := r.besideReadout(c, v, box, lo, hi); ok {
		return ro, true
	}
	return r.darkReadout(c, box, lo, hi)
}

// findPointer is a dial's pointer: of the items in the dial's box that carry
// an angle, the one nearest the box's middle. A box is a whole P-unit, which
// can hold a neighbor's knob or a second pointer as well — and a palette
// knob's hue ring and level knob share one middle, so of pointers within a
// pixel of the nearest, the one the size of the dial's box is its own.
func (r *Rack) findPointer(c *racktui.Control, value string, box [4]float64, lo, hi int) (pointer, bool) {
	if c.IsSwitch || c.IsSelect || c.Max <= c.Min {
		return pointer{}, false
	}
	v0, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return pointer{}, false
	}
	mx, my := box[0]+box[2]/2, box[1]+box[3]/2
	best, dist, fit := -1, math.Inf(1), math.Inf(1)
	for _, i := range r.partsIn(box, lo, hi) {
		it := r.pic.Items[i]
		if !it.Pointer() || !inside(it, box) {
			continue
		}
		if i > 0 && r.pic.Items[i-1] != nil && r.pic.Items[i-1].Mark == "stepknob" {
			continue // the step's pointer (stepShow), not the value's
		}
		d := math.Hypot(it.X+it.W/2-mx, it.Y+it.H/2-my)
		f := math.Abs(it.W - box[2])
		if d < dist-1 || math.Abs(d-dist) <= 1 && f < fit {
			best, dist, fit = i, d, f
		}
	}
	if best < 0 {
		return pointer{}, false
	}
	return pointer{item: best, at: *r.pic.Items[best].Angle, v0: v0}, true
}

// inside reports whether an item's middle is in box (x, y, w, h).
func inside(it *rackpic.Item, box [4]float64) bool {
	x, y := it.X+it.W/2, it.Y+it.H/2
	return x >= box[0] && x <= box[0]+box[2] && y >= box[1] && y <= box[1]+box[3]
}

// angle is where a dial's pointer stands for value v: where the page drew it
// for the catalog's value, moved by the share of the travel v is from there
// across the knob's sweep, bent as the page bends it (controlhand.Taper). That
// is the page's turn for its dials, and keeps the default exact for the rest
// (level knobs in decibels, detented inputs), whose curves the catalog does
// not record.
func (p pointer) angle(c *racktui.Control, v float64) float64 {
	if isFullTurn(c.ID) {
		return math.Mod(math.Mod(p.at+360*(v-p.v0)/(c.Max-c.Min), 360)+360, 360)
	}
	of := knobKind(c.ID)
	turned := func(v float64) float64 { return controlhand.TurnOf(controlhand.Taper(of), v, c.Min, c.Max) }
	sweep := controlhand.SweepDeg(of)
	return min(max(p.at+sweep*(turned(v)-turned(p.v0)), -sweep/2), sweep/2)
}

// isFullTurn reports whether dial id turns all the way round over its
// travel: a palette knob's hue ring, whose pointer is the hue itself.
func isFullTurn(id string) bool {
	return strings.HasPrefix(id, "ck-") && strings.HasSuffix(id, "-hue")
}

// rotationKnobs are the View module's X, Y and Z: a rate is what they set,
// but what their pointers show is the model's angle about that axis, as it
// turns. Their pointers follow the scene (Scene), not their values.
var rotationKnobs = [3]string{"rotation-controls-x", "rotation-controls-y", "rotation-controls-z"}

func isRotationKnob(id string) bool {
	for _, k := range rotationKnobs {
		if k == id {
			return true
		}
	}
	return false
}

// turn shows a control's new value in the picture.
func (r *Rack) turn(c *racktui.Control) {
	if r.layerHides(c.ID) {
		return
	}
	r.colorKnobFollow(c)
	if l, ok := r.lamps[c.ID]; ok {
		r.light(l, c)
	}
	if ro, ok := r.reads[c.ID]; ok {
		r.write(ro.item, r.reading(ro, c))
		r.displayLight(c)
	}
	if isFamily(c.ID) {
		// The MODEL display says which member the family's position plays.
		if i, ok := r.byID[r.selector]; ok && r.byID[c.ID] != i {
			r.turn(&r.ctls[i])
		}
	}
	if r.headed(c.ID) {
		r.modelCellTurn(c)
	}
	if or, ok := r.optRings[c.ID]; ok {
		r.lightOptions(or, c)
	}
	if rg, ok := r.rings[c.ID]; ok {
		r.paintRing(rg, c)
	}
	if i, ok := r.smallKnobs[c.ID]; ok && attractor.AngleRated(c.ID) {
		v, _ := strconv.ParseFloat(c.Value, 64) //nolint:errcheck // it was settled
		r.point(i, controlhand.SweepDeg(c.ID)*(controlhand.TurnOf(controlhand.Taper(c.ID), v, c.Min, c.Max)-0.5))
	} else if ok {
		r.point(i, controlhand.StopDeg(slices.Index(c.Options, c.Value), len(c.Options)))
	}
	p, ok := r.ptrs[c.ID]
	if !ok || isRotationKnob(c.ID) {
		return
	}
	v, err := strconv.ParseFloat(c.Value, 64)
	if err != nil {
		return
	}
	r.point(p.item, p.angle(c, v))
}

// turnCells is turn, and the cells that c switches on or off with it.
func (r *Rack) turnCells(c *racktui.Control) {
	r.turn(c)
	if slices.Contains(cellSwitches, c.ID) {
		r.cellsLight()
	}
}

// write sets a text item to s, as the next patch's.
func (r *Rack) write(item int, s string) {
	if r.pic.Items[item].Text == s {
		return
	}
	r.pic.Gen++
	it := *r.pic.Items[item]
	it.Text = s
	r.pic.Items[item] = &it
	r.changed[item] = r.pic.Gen
}

// point turns a pointer item to a, in degrees, as the next patch's.
func (r *Rack) point(item int, a float64) {
	if old := r.pic.Items[item].Angle; old != nil && math.Abs(*old-a) < 0.05 {
		return
	}
	r.pic.Gen++
	it := *r.pic.Items[item]
	it.Angle = &a
	r.pic.Items[item] = &it
	r.changed[item] = r.pic.Gen
	// The letter on its cap turns with it (findCaps).
	for _, c := range r.caps[item] {
		t := *r.pic.Items[c]
		t.TextTurn = &a
		r.pic.Items[c] = &t
		r.changed[c] = r.pic.Gen
	}
}

// showAngles turns the rotation knobs' pointers to the model's angles.
func (r *Rack) showAngles(angle [3]float64) {
	r.viewAngle = angle
	angle = r.layerAngles(angle)
	for i, id := range rotationKnobs {
		if p, ok := r.ptrs[id]; ok {
			turn := math.Mod(angle[i]*180/math.Pi+360*8, 360)
			r.point(p.item, turn)
			if display := r.angleDisplay(id, p.item); display >= 0 {
				r.write(display, fmt.Sprintf("%03d°", int(math.Round(turn))%360))
			}
		}
	}
}

// angleDisplay is the item of the degrees over a View knob's rate, which the page
// has right after the knob's pointer, or -1.
func (r *Rack) angleDisplay(id string, pointer int) int {
	box, own := r.pic.Ctls[id]
	if !own {
		box = r.pic.Ctls[id+layerFaceMark]
	}
	for i := max(pointer-40, 0); i < min(pointer+40, len(r.pic.Items)); i++ {
		if it := r.pic.Items[i]; it != nil && strings.HasSuffix(it.Text, "°") && it.FontFace == "dseg" && inside(it, box) {
			return i
		}
	}
	return -1
}

// Picture is the whole panel now.
func (r *Rack) Picture() (*rackpic.Picture, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.powered() {
		return r.panel(), nil
	}
	r.playGames()
	r.showMatrix()
	r.showKeys()
	r.showDrums()
	r.showPlayer()
	r.showSongs()
	r.showVideo()
	r.showLooper()
	r.bankFollow()
	r.runMeters(float64(r.sound.now().UnixNano()) / 1e6)
	return r.panel(), nil
}

// PictureChanges is what changed since the picture of generation gen.
func (r *Rack) PictureChanges(gen int) (*rackpic.Patch, error) {
	// After the lock is let go: a key let go stops ringing with no hand on
	// the rack, and the speaker is told so here, as the panel looks.
	defer r.sound.settle()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.powered() {
		r.panelRun()
	}
	if gen < r.full {
		// The picture was rebuilt since: a new model's bank. All of it.
		return &rackpic.Patch{Gen: r.pic.Gen, Full: r.panel()}, nil
	}
	d := &rackpic.Patch{Gen: r.pic.Gen}
	for i, g := range r.changed {
		if g > gen {
			if d.Items == nil {
				d.Items = map[int]*rackpic.Item{}
			}
			d.Items[i] = r.seen(i)
		}
	}
	return d, nil
}

// panelRun brings the panel up to now. Called with r.mu held.
func (r *Rack) panelRun() {
	r.panelKeysLight()
	r.playGames()
	r.needCapture()
	r.sound.busLook()
	r.showMatrix()
	r.showKeys()
	r.showDrums()
	r.showPlayer()
	r.showSongs()
	r.showVideo()
	r.showLooper()
	r.bankFollow()
	nowMs := float64(r.sound.now().UnixNano()) / 1e6
	r.runMeters(nowMs)
	r.runLadders()
	// Before the picture is handed over: a hop puts up a new bank, and the
	// full picture goes with it.
	r.jamTick(nowMs)
	r.roomStep()
}

// Act does what a click or a turn of the wheel at x, y of the picture does to
// the control there: a click throws a switch or steps a selector, and the
// wheel turns a dial by its step or a selector by one detent. On the
// keys, a click holds a key down, a drag plays the keys it crosses, and a
// release lets go.
func (r *Rack) Act(_ int, x, y float64, kind string, delta float64) error {
	r.sound.hand()
	r.mu.Lock()
	if r.standAct(x, y, kind) {
		r.mu.Unlock()
		return nil
	}
	x, y = r.stand.catalogPoint(x, y)
	if !r.powered() && !r.unpoweredTakes(x, y, kind) {
		r.mu.Unlock()
		return nil
	}
	if r.keysAct(x, y, kind) {
		r.mu.Unlock()
		r.sound.tell()
		return nil
	}
	if sets, taken := r.magnetAct(x, y, kind); taken {
		r.mu.Unlock()
		for _, s := range sets {
			if err := r.Set(s[0], s[1]); err != nil {
				return err
			}
		}
		return nil
	}
	if r.screenHand.takes(r, x, y, kind) {
		r.mu.Unlock()
		r.screenHand.act(r, x, y, kind)
		return nil
	}
	if kind == "click" || kind == "wheel" {
		// A cell's resets and its step knob (step.go).
		if m := r.handAt(x, y); m != "" {
			if ok, err := r.hand(m, x, y, kind, delta); ok {
				r.mu.Unlock()
				r.sound.tell()
				return err
			}
		}
	}
	if kind != "click" && kind != "wheel" {
		// A drag or a release that was not on the keys.
		r.mu.Unlock()
		return nil
	}
	if kind == "wheel" && r.dialAct(x, y, kind, delta) {
		r.mu.Unlock()
		r.sound.tell()
		return nil
	}
	if kind == "click" {
		if r.modPressAt(x, y) {
			r.mu.Unlock()
			return nil
		}
		if r.dialAct(x, y, kind, delta) {
			r.mu.Unlock()
			r.sound.tell()
			return nil
		}
		// The Matrix's pads, tabs and Clear, which are not controls.
		if m := r.markAt(x, y); m != "" && r.press(m) {
			then := r.pressed
			r.pressed = nil
			r.mu.Unlock()
			r.sound.tell()
			if then != nil {
				return then()
			}
			return nil
		}
	}
	id := r.controlAt(x, y)
	if id == "" {
		r.mu.Unlock()
		return nil
	}
	c := r.ctls[r.byID[id]]
	r.mu.Unlock()
	switch {
	case isPin(id) && kind == "click":
		// A Mixer pin, clicked, is pinned at full gain or unpinned, as the
		// page's is; the wheel trims its gain.
		if c.Value != "0" {
			return r.Set(id, "0")
		}
		return r.Set(id, "1")
	case c.IsSwitch && kind == "click":
		if c.Value == "1" {
			return r.Set(id, "0")
		}
		return r.Set(id, "1")
	case c.IsSelect:
		if len(c.Options) == 0 {
			return nil
		}
		step := 1
		if kind == "wheel" && delta < 0 {
			step = -1
		}
		return r.Set(id, stepOption(c, step))
	case kind == "wheel" && !c.IsSwitch:
		s := c.Step
		if s <= 0 {
			s = (c.Max - c.Min) / 100
		}
		f, _ := strconv.ParseFloat(c.Value, 64) //nolint:errcheck // a dial's value is a number, and 0 is a fine start if not
		if delta > 0 {
			s = -s
		}
		to := f + s
		if d := attractor.ModuleControl(knobKind(id)); d != nil {
			to = d.Stepped(f, to)
		}
		return r.Set(id, strconv.FormatFloat(to, 'f', -1, 64))
	}
	return nil
}

// RefreshEvery is how often a panel should ask this rack for its picture: it
// answers in microseconds, and the Matrix's playhead moves every sixteenth.
func (r *Rack) RefreshEvery() time.Duration { return 50 * time.Millisecond }

// stepOption is the option step places from c's, wrapping around.
func stepOption(c racktui.Control, step int) string {
	n := len(c.Options)
	if n == 0 {
		return c.Value
	}
	at := 0
	for i, o := range c.Options {
		if o == c.Value {
			at = i
		}
	}
	return c.Options[((at+step)%n+n)%n]
}

// controlAt is the smallest control box holding x, y.
func (r *Rack) controlAt(x, y float64) string {
	best, area := "", math.Inf(1)
	for id, b := range r.pic.Ctls {
		if x >= b[0] && x <= b[0]+b[2] && y >= b[1] && y <= b[1]+b[3] && b[2]*b[3] < area {
			best, area = id, b[2]*b[3]
		}
	}
	return bankFaceOf(best)
}

// ── the scene ───────────────────────────────────────────────────────────

// scene is the model behind the panel, drawn here.
type scene struct {
	porthole portholeKept
	reveal   revealRaster
	// mu guards the rest: the panel draws on its loop, and a drag turns the
	// model from another goroutine. It is taken before r.mu, never under it:
	// drawScene and SceneAct hold it and then take the rack's.
	mu       sync.Mutex
	key      string
	posed    string // the figure pose last put face-on: its key, and for the section its view
	fig      attractor.Figure
	err      error
	angle    [3]float64
	last     time.Time
	turned   bool // a drag has set the angle since the last frame
	ball     trackball
	dragging bool
	// trail is the flow running live, and last the frame drawn, which
	// Display's Persist draws over and Pause draws again.
	trail trail
	shown *image.RGBA
	// monitor is shown again, for the monitor screen, which Canvases reads
	// holding r.mu and so may not take mu for (setShown).
	monitor atomic.Pointer[image.RGBA]
	// near is the part of the last picture drawn on the CPU that is out of the
	// water, for sceneMade, which holds r.mu, to lay over it.
	near atomic.Pointer[image.RGBA]
	// monitorLines is the frame the GPU was last given, whose lines the
	// monitor shows when no frame was drawn on the CPU (SceneFrame).
	monitorLines atomic.Pointer[sceneframe.Frame]
	// monitorRaster is monitorLines drawn small for the monitor, kept
	// until another frame comes or the monitor resizes.
	monitorRaster monitorRaster
	// crtGPUAt is when the GPU's tube was last given a frame.
	crtGPUAt time.Time
	// crt is the phosphor tube's afterglow (crt.go).
	crt crtState
	// roll is the torus tube's phase, which its ROLL knob turns.
	roll float64
	// liss is the Lissajous beam, which runs on frame by frame (lissajous.go).
	liss attractor.LissajousBeam
	// cloud is the swarm and the density view, Display's POINTS S and D
	// (cloud.go).
	cloud cloudState
	// heard is what draws a model with Lines that the sound shapes this frame.
	heard *heardLinesView
	// framing is what the view is fitted to (framing.go).
	framing sceneFraming
	// scale is how much of the view the last frame gave what it was framed to,
	// framed, or a picture on the whole view (Offline.CameraScale). 0 is a frame
	// with no camera.
	scale  float64
	framed [][3]float64
	// gradient is the coloring of the last frame, for the color key.
	gradient rasterview.Gradient
	// bands is a hand on the Rubber Bands' dots (bandsdrag.go).
	bands bandsDrag
	// persist is model persistence (modelpersist.go).
	persist modelPersist
	// beam is the vector display (beam.go).
	beam beamView
}

// start opens the scene on openPose.
func (s *scene) start() {
	s.angle = openPose()
	s.last = time.Now()
}

// openPose is the pose a rack opens on: randomPose, which tests hold still.
var openPose = randomPose

// randomPose is a random pose, as the page opens on one each load (attractor's
// randomizeOrientation): a model is seen from a new side each time.
func randomPose() [3]float64 {
	var a [3]float64
	for i := range a {
		a[i] = (2*rand.Float64() - 1) * math.Pi //nolint:gosec // a view, not a secret
	}
	return a
}

// sceneBack is what the model is drawn on: the panel's own near-black.
var sceneBack = color.RGBA{10, 13, 20, 255}

// coverColor is c for a picture that hides what is behind it: a step of blue
// off the scene's background, which is seen through, where it is that.
func coverColor(c color.RGBA) color.RGBA {
	if c == sceneBack {
		c.B ^= 1
	}
	return c
}

// modelControl is the id of the control that says what the model is: the
// model bay's selector.
func (r *Rack) modelControl() string {
	for _, c := range r.ctls {
		if c.IsSelect && strings.HasPrefix(c.ID, "bay-") && strings.HasSuffix(c.ID, "-sel-all") {
			return c.ID
		}
	}
	return ""
}

// ErrBrowserOnly is a model only the page can draw: it needs WebGL, Web Audio
// or the DOM.
var ErrBrowserOnly = errors.New("draws only in a browser")

// Scene is the model as w x h pixels, each shape times as tall as wide: on
// the chosen phosphor's tube, when one is (crt.go).
func (r *Rack) Scene(w, h int, shape float64) (*rackpic.Image, error) {
	return r.sceneMade(w, h, shape, true)
}

// ScenePlain is Scene without the crossfade of a look, for a caller that lays it itself
// (SceneFrame, whose frame says it).
func (r *Rack) ScenePlain(w, h int, shape float64) (*rackpic.Image, error) {
	return r.sceneMade(w, h, shape, false)
}

func (r *Rack) sceneMade(w, h int, shape float64, crossed bool) (*rackpic.Image, error) {
	r.looksStep()
	r.mu.Lock()
	whole := recordWholeCPU(w, h, shape)
	rec := r.recordBegin(whole, r.sound.now())
	take, area := r.rec.take, r.rec.area
	r.mu.Unlock()
	dw, dh, dshape := w, h, shape
	if rec {
		// A take is drawn at its own size, square pixels, and the panel's
		// scene shrunk from it: the model is drawn once a frame either way.
		drawn, _ := recordFit(area, whole, take.Size())
		dw, dh = drawn.X, drawn.Y
		dshape = 1
	}
	m, err := r.drawScene(dw, dh, dshape, nil)
	at := r.sound.now()
	r.mu.Lock()
	p, on := r.tubePhosphor()
	powered := r.powered()
	on = on && powered // and no afterglow goes on without it
	if r.waterOn() && m != nil && powered {
		// The finished frame, seen through the water (water.go).
		d := r.waterSettings()
		r.water.step(r.sound.now(), r.waterDrive(), d, r.chance)
		if near := r.scene.near.Swap(nil); near != nil || !r.foreNow().all() {
			r.water.refract(m, d, near)
			frontLaid(m, near)
		}
	}
	r.mu.Unlock()
	if m != nil && on {
		r.scene.mu.Lock()
		r.scene.crt.crt(m, p, r.sound.now())
		r.scene.mu.Unlock()
	} else {
		r.scene.mu.Lock()
		r.scene.crt = crtState{} // a tube switched off keeps no afterglow
		r.scene.mu.Unlock()
	}
	if m != nil {
		if crossed && powered {
			r.looksBlend(m)
		}
		r.mu.Lock()
		v := r.video
		r.mu.Unlock()
		now := r.sound.now()
		if _, due := r.looksOutputWants(m.W, m.H, now); due && powered {
			r.looksOutputTake(rgbaOfPic(m), now)
		}
		if v.due(now) {
			v.keep(m, now)
		}
	}
	if !powered {
		return m, err
	}
	r.mu.Lock()
	still := m != nil && r.stillTake()
	r.mu.Unlock()
	if still {
		r.stillSave(rgbaOfPic(m))
	}
	// After the video monitor keeps the frame, so narration is not fed back.
	// The Grid's labels under it, in a take only with their own switch.
	r.gridLabelsDraw(m, rec)
	r.captionDraw(m)
	if rec && m != nil {
		r.mu.Lock()
		t := r.recordFrame(whole, at)
		r.mu.Unlock()
		recordPicture(t, m)
		m = shrink(m, w, h)
		r.mu.Lock()
		again := r.gridLabelsWanted(r.gridNow(w, h), false) && !r.gridLabelsWanted(r.gridNow(w, h), true)
		r.mu.Unlock()
		if again {
			r.gridLabelsDraw(m, false) // on the scene, though not in the take
		}
	}
	r.sceneNotesDraw(m)
	r.recordLineDraw(m)
	return m, err
}

// sceneFigure is model key's figure as its knobs stand, with what heard has
// of the sound in it.
func (r *Rack) sceneFigure(key string, heard *heardLinesView) (attractor.Figure, error) {
	switch {
	case key == dynamics.CustomKey:
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.customFigure()
	case key == "stlfile":
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.stlFigure()
	case heard != nil:
		return attractor.HeardFigure(heard.lines, heard.knobs, heard.still), nil
	}
	return figureFor(r.params, key, r.knobs(), r.scene.roll)
}

// rollRate is how fast model key's tube rolls: the Torus's alone does. Called with r.mu held.
func (r *Rack) rollRate(key string) float64 {
	if key != "torus" {
		return 0
	}
	return r.number("torus-roll")
}

// rollOn rolls the tube on for dt seconds, and reports whether it moved. The page turns
// it rate/20 a frame, at sixty frames a second.
func (s *scene) rollOn(rate, dt float64) bool {
	s.roll += rate * attractor.SpinPerUnit * dt
	return rate != 0
}

// heardTake has the scene draw from lines, held still until the model is framed.
func (s *scene) heardTake(lines *heardLinesView, framed bool) {
	if s.heard = lines; lines != nil {
		lines.still = !framed
	}
}

// sceneDark is a frame with nothing in it, for a model that cannot be drawn.
func sceneDark(rec *sceneRecord, w, h int) *rackpic.Image {
	if rec != nil {
		rec.used = true
		return nil
	}
	return &rackpic.Image{W: w, H: h, Px: make([]byte, 3*w*h)}
}

// drawScene is the model as w x h pixels, each shape times as tall as wide.
// With rec set, a model the GPU can draw has its lines recorded in rec
// instead (SceneFrame), and the image is nil.
func (r *Rack) drawScene(w, h int, shape float64, rec *sceneRecord) (*rackpic.Image, error) {
	r.frames.drawn(time.Now())
	r.mu.Lock()
	if !r.powered() {
		r.mu.Unlock()
		return r.sceneUnlit(w, h, rec), nil
	}
	key := "globe"
	if r.selector != "" {
		key = r.model()
	}
	// The routed knobs' values this frame, before anything reads them.
	r.modulate(key)
	r.sceneWide, r.sceneHigh = w, h
	r.camSync()
	r.pictureSync()
	r.slowScanSync()
	r.drawnSoundSync()
	auto := r.value("auto-rotate") != "0"
	flatTurning := r.flatTurning == key
	tbc := r.value("tbc-sw") != "0"
	rate := [3]float64{r.number("rotation-controls-x"), r.number("rotation-controls-y"), r.number("rotation-controls-z")}
	zoom := r.number("camera-zoom")
	look := r.look()
	paused := r.value("pause-sw") == "1"
	skin := r.value("skin-visual")
	ring := r.value("ring-sw") == "1"
	persist, pl, porthole := r.persistsNow(key)
	swarmOn, densOn := r.value("swarm-sw") == "1", r.value("density-sw") == "1"
	densConsts := r.constantsAt(key, "")
	inOpening := r.opening.on()
	inLat := (r.value("lat-on") == "1" || r.value(r.selector) == "lattice") && key != "lattice"
	run, speed := r.beamRun(key, int(r.number("trail-slider"))), r.number("speed-slider")
	beamSet := r.beamSettings(key, look.dots, ring, inLat)
	refigure := r.refigure.Swap(false)
	rollRate := r.rollRate(key)
	r.playGames()
	r.needCapture()
	r.sound.busLook()
	audio := figureEachFrame(key)
	heard := r.hear(key, w)
	r.oscilloscopeHear(key, &heard, &look, h, float64(w)/float64(max(h, 1))/shape)
	heard.faced = r.scopeFaceShown(key)
	heardLines, heardAnew := r.heardLinesNow(key)
	refigure = refigure || heardAnew
	// The Grid's cells, each worked out from what the models were just
	// fed (grid.go).
	r.gridDrift()
	g := r.gridNow(w, h)
	r.gridPageFollow(g)
	plans := r.planCells(key, g)
	sheet := r.sheetOf(key, g, inLat)
	src := r.gradientSource(g)
	revealed := r.revealScene(key, g.n, w, h)
	bd := r.backdrop(key, w, h)
	shd, shdErr := r.shaderFrame(key, true)
	bd = r.shaderBehind(bd, key, shd, rec, w, h)
	fore := r.foreNow()
	poseTo := r.poseTo
	r.poseTo = nil
	var consts map[*float32]float32
	if refigure {
		consts = r.trailValues()
	}
	r.mu.Unlock()

	s := &r.scene
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(consts) > 0 {
		r.params.ValuesSet(consts)
	}
	s.scale, s.framed, s.trail.ring = 0, nil, ring
	s.gradient = look.gradient
	dt := s.frameTime(r.sound.now(), tbc)
	refigure = s.rollOn(rollRate, dt) || refigure
	// A picture on a plane comes up face-on and holds still, as the page sets
	// its textured planes up: a hand or the rate knobs still turn it.
	posed, flat, poseTo := r.poseWanted(key, s.posed, poseTo)
	flat = flat || heard.quad != nil || len(heard.quads) > 0
	turns, turning := turningAxes(auto, flat, flatTurning, rate)
	s.pose(posed, flat, !paused, turns, rate, dt)
	if poseTo != nil {
		s.angle = *poseTo
	}
	drawn := s.drawnAngle(pl.model && pl.sweep)
	angle := s.angle
	r.mu.Lock()
	r.showAngles(angle)
	angle, drawn = r.cubeCameraShown(angle, drawn)
	r.viewEye = s.framing.eyeAt(angle, zoom)
	r.outlineLook()
	r.chordsFollow()
	r.mu.Unlock()

	recording := rec != nil
	// Nothing drawn at MODEL's OFF, and the Shader model drawn on the GPU
	// alone (shader.go).
	if img, shown, err := r.shaderScene(key, true, shd, shdErr, rec, look.bg, w, h); shown {
		return img, err
	}
	if drawnFlat(key) {
		// A flat analyzer, or a terminal animation's screen, drawn over the whole scene as the page draws it
		// over its canvas (analyzers.go).
		s.key, s.err = key, nil
		s.setShown(nil)
		v := rasterview.View{
			AngleX: drawn[0], AngleY: drawn[1], AngleZ: drawn[2],
			Scale:       zoomScale(zoom),
			Lens:        attractor.ViewTan,
			PixelAspect: 1 / shape,
			PanX:        look.pan[0],
			PanY:        look.pan[1],
		}
		heard.snugView(&v, w, h)
		s.scale = v.Scale
		stagesPose(plans, drawn, zoom)
		r.pathFigures(key, sheet, plans, paused, run, speed, attractor.FramesElapsed(dt*1000), look.dots)
		return flatPicture(heard, v, g, w, h, look.bg, bd, rec, r.stagesBeside(plans, look, shape, w)), nil
	}
	framingOf := sheet + "|" + strconv.FormatFloat(float64(w)/float64(max(h, 1))/shape, 'f', 3, 64)
	framed := s.framedAlready(key, framingOf)
	s.heardTake(heardLines, framed)
	game := isGame(key)
	var gameFit [][3]float64
	switch {
	case game:
		// A scope game, drawn as it plays (games.go).
		r.sound.mu.Lock()
		s.fig, gameFit = r.sound.games.figure()
		r.sound.mu.Unlock()
		s.key, s.err = key, nil
	case audio:
		// An audio model, drawn from the rack's signal (bus.go).
		s.fig, gameFit = heard.fig, heard.fit
		s.key, s.err = key, nil
	case key != s.key || refigure:
		s.key = key
		s.fig, s.err = r.sceneFigure(key, heardLines)
	}
	if s.err != nil {
		// Dark, and why: the panel shows the reason on its status line.
		s.setShown(nil)
		return sceneDark(rec, w, h), s.err
	}
	o := attractor.DrawOptions{
		Width: w, Height: h,
		View: rasterview.View{
			AngleX: drawn[0], AngleY: drawn[1], AngleZ: drawn[2],
			Lens:        attractor.ViewTan,
			Scale:       0.85,
			PixelAspect: 1 / shape,
			PanX:        look.pan[0],
			PanY:        look.pan[1],
			LineWidth:   lineWidth(look.line, w),
		},
		Gradient:   look.gradient,
		Background: sceneBack,
	}
	fig := s.fig
	var reached [][3]float64 // what an opening view is fitted to
	if game || audio {
		// Framed to its court or its full scale, not to what it draws now.
		o.Fit, reached = heard.fitIn(gameFit, g.n)
	}
	if attractor.OnTube(key) {
		// From straight ahead, as the page draws a scope's own beam. The others are turned by hand.
		o.View.AngleX, o.View.AngleY, o.View.AngleZ = 0, 0, 0
	}
	holdTexts := &s.trail.holdTexts
	if !game && !audio {
		// POINTS S and D (cloud.go): the swarm on a flow, the density view
		// on a map, each in the running trail's place where it applies.
		pts, swarmed := s.cloud.swarmFigure(key, swarmOn, paused, run, speed, dt)
		mfig, mfit, mapped := s.cloud.mapFigure(fig, key, densConsts, densOn, paused, run, look.gradient)
		switch {
		case swarmed:
			holdTexts = &s.cloud.holdTexts
			o.Fit = fig.Points // framed to the attractor, not to where the ball is
			fig = attractor.Figure{Kind: attractor.FigurePoints, Points: pts}
			// The page's depth cue is the swarm's alone (swarm_js.go setDepthCue).
			o.View.BackDim = 0.5
		case mapped:
			fig = mfig
			o.Fit, reached = r.mapFit(key, framed, inOpening && !densOn, mfit, mfig.Points, run)
		default:
			fig, o.Fit = s.running(fig, o.Fit, key, r.knobs, r.sound.keysSounding, paused, run, speed, attractor.FramesElapsed(dt*1000), look.dots)
			o.Fit, reached = r.trailFit(key, framed, inOpening, o.Fit, fig.Points, run)
		}
	}
	stagesPose(plans, drawn, zoom)
	r.pathFigures(key, sheet, plans, paused, run, speed, attractor.FramesElapsed(dt*1000), look.dots)
	if inLat {
		// SRC: the model drawn by the Lattice instead (latticefig.go).
		r.mu.Lock()
		fig, o.Fit = r.latticeOf(fig, key)
		r.mu.Unlock()
	}
	if !framed {
		r.sceneFrame(framingOf, key, plans, fig, o, func(o attractor.DrawOptions) (dist, aspect float64) {
			return r.sceneSnug(key, g, plans, fig, o, turning, inLat, inOpening, reached)
		})
	}
	o.Fit = s.framing.fit
	r.mu.Lock()
	r.analyzers.ro.hold = *holdTexts
	r.modFollow(fig.Points, o.Fit)
	o.View.Scale = s.framing.scale(key, inLat, zoom)
	heard.face = s.framing.reach / max(s.framing.far, 1e-9)
	r.mu.Unlock()
	heard.tubeView(&o.View, inLat, float64(w)/float64(max(h, 1))/shape)
	s.scale, s.framed = o.View.Scale, o.Fit
	s.bands.drawn(key, g.n, inLat, o)
	r.mu.Lock()
	r.measureDrawn(key, g.n <= 1 && !inLat, fig, o, farthest(o.Fit, attractor.BoundsMid(o.Fit)))
	r.mu.Unlock()
	cut := fore.cutAt(key, s.framing.reach, rec.panelOver())
	// SKIN's camera or shader, on the surface under the wireframe (skin.go).
	since := dt
	if paused {
		since = 0
	}
	skin, fig = r.videoCubeWorn(key, skin, fig, drawn, since)
	worn := skinWorn{skin: skin, key: key, shader: shd, fig: fig, o: o, roll: s.roll, cut: cut}
	skinTris, bd, skinErr := r.skinWear(worn, recording, bd)
	if !inLat {
		fig = r.beamFigure(key, fig, o, beamSet, dt)
	}
	draw1 := func(f attractor.Figure, o attractor.DrawOptions) *image.RGBA { return heard.draw(look.beaded(f, o)) }
	draw := func(side rasterview.Cut, again bool, into *sceneframe.Frame) *image.RGBA {
		o := o
		o.View.Cut = side
		if g.n > 1 {
			return r.drawCells(key, g, plans, fig, o, draw1, paused || again, run, speed, look, into)
		}
		if into == nil {
			r.mu.Lock()
			fig := r.audioColored(fig, &o.Gradient, src, 0)
			r.mu.Unlock()
			return draw1(look.dotted(fig, o, audio, game))
		}
		fig, o := look.dotted(fig, o, audio, game)
		o.View.Spill = rec.around
		r.recordOne(key, fig, o, src, draw1, into)
		return nil
	}
	masked := func(g rasterview.Gradient) *image.RGBA {
		f, o := look.dotted(fig, o, audio, game)
		o.Gradient, o.Background = g, color.RGBA{A: 255}
		return draw1(f, o)
	}
	porthole.cut, porthole.cells, porthole.reveal = cut.on, g.n, revealed
	draw, pl = porthole.revealLines(draw, w, h), pl.unless(porthole.revealed())
	bd, persist = s.portholeThrough(porthole, persist, look, bd, masked)
	r.waterStand(fore, cut, fig, o, s.framing.eye(zoom), g.n)
	if recording {
		// The GPU draws in the page's own pixels, and the page asks WebGL
		// for lineWidth(Line) in them (main.go), a device pixel at Line 1.
		o.View.LineWidth = heard.lineWidth(look.line)
		// The lines, for the GPU to draw with what follows them here.
		cut.record(rec, draw)
		if g.n <= 1 {
			r.skinRecord(rec, worn, skinTris)
			s.persistFrame(rec.frame, key, pl.unless(cut.on), time.Now())
		}
		s.setShown(nil)
		s.monitorLines.Store(rec.whole())
		rec.used, rec.glow, rec.persist, rec.backdrop, rec.tint = true, glowKeep(heard.glow, dt), persist && !cut.on, bd, look.bg
		return nil, nil
	}
	m := draw(cut.behind(), false, nil)
	s.afterglow(m, glowKeep(heard.glow, dt), persist && !cut.on)
	img := &rackpic.Image{W: w, H: h, Px: make([]byte, 3*w*h)}
	toPixels(img, look.bg, withBackdrop(m, bd))
	if cut.on {
		near := draw(cut.before(), true, nil)
		s.near.Store(near)
		over(m, near)
	}
	s.setShown(m)
	return img, skinErr
}

// draw is fig drawn as o describes, with what was heard laid on it: LINE S's
// crossings over the trail, the Stereo Embedding's graticule behind it.
func (heard heard) draw(fig attractor.Figure, o attractor.DrawOptions) *image.RGBA {
	n := len(fig.Points)
	if fig.Kind == attractor.FigureLines {
		n = len(fig.Edges)
	}
	if o.View.Record != nil {
		return heard.record(fig, n, o)
	}
	m := attractor.DrawFigure(fig, 0, n, o)
	if len(heard.overlay.Points) > 0 {
		// LINE S: the section's crossings in gold where they are, over
		// the trail, framed as the flow is.
		ov := o
		ov.Gradient = rasterview.Gradient{Colors: 1, Base: sectGold}
		if ov.Fit == nil {
			ov.Fit = fig.Points
		}
		over(m, attractor.DrawFigure(heard.overlay, 0, len(heard.overlay.Points), ov))
	}
	if len(heard.grat.Edges) > 0 {
		under(m, attractor.DrawFigure(heard.grat, 0, len(heard.grat.Edges), heard.graticuleLook(o)))
	}
	for _, face := range slices.Backward(heard.scopeFace(o)) {
		under(m, face)
	}
	return m
}

// afterglow keeps what the last frame showed under m, the frame just drawn,
// where the two are the same size. keep is the XY's GLOW, the share of the
// last frame that survives; persist is Display's Persist.
func (s *scene) afterglow(m *image.RGBA, keep float64, persist bool) {
	if s.shown == nil || s.shown.Bounds() != m.Bounds() {
		return
	}
	if keep > 0 {
		// The XY's GLOW: the last frame fades like a phosphor and the trace
		// is drawn over it, as the page multiplies its frame down rather
		// than clearing it.
		fade(m, s.shown, keep)
	}
	if persist {
		// Display's Persist: the old trails stay, and the new one is drawn
		// over them, as the page leaves its color buffer uncleared.
		for i := 0; i < len(m.Pix); i += 4 {
			if isBack(m.Pix[i : i+3]) {
				copy(m.Pix[i:i+3], s.shown.Pix[i:i+3])
			}
		}
	}
}

// toPixels copies m into img, which is as big, with the Palette's bg tint
// added to what shows only the background: the page clears its canvas to
// that color at no opacity, so it tints what shows through and leaves what
// is drawn alone.
func toPixels(img *rackpic.Image, bg [3]float32, m *image.RGBA) {
	var tint [3]uint8
	for c := range tint {
		tint[c] = uint8(min(max(bg[c], 0), 1) * 255)
	}
	for i := range img.W * img.H {
		p := m.Pix[4*i : 4*i+3]
		if tint != ([3]uint8{}) && isBack(p) {
			for c := range 3 {
				img.Px[3*i+c] = p[c] + min(tint[c], 255-p[c]) // saturating
			}
			continue
		}
		img.Px[3*i], img.Px[3*i+1], img.Px[3*i+2] = p[0], p[1], p[2]
	}
}

// zoomScale is the fraction of the frame a model fills at the View module's
// Zoom: 0.85 at zero, grown as the page's camera grows it by coming nearer
// (zoomGrow).
func zoomScale(zoom float64) float64 {
	return 0.85 * zoomGrow(zoom, 0)
}

// zoomGrow is how much larger the model's middle shows at zoom than at
// zero. The page stands its camera fitDist off and zoom brings it nearer,
// in units from a fit of 100 or more and as a share of a nearer fit
// (pkg/attractor zoomedDist), so a model shows fit/distance times larger.
func zoomGrow(zoom, reach float64) float64 {
	fit := float64(attractor.FitDist(float32(reach), 1))
	if fit < 100 {
		zoom *= fit / 100
	}
	return fit / (fit - zoom)
}

// figureFor is a model's geometry, as `chaosrack render` builds it, with the
// model's own knobs where the rack carries them out (knob is a control's
// value, 0 when the rack has none), and roll the torus tube's phase. A flow
// or a map is run at params.
func figureFor(params *dynamics.ParamSet, key string, knob func(id string) float64, roll float64) (attractor.Figure, error) {
	var run attractor.Figure
	known := false
	params.Use(func() {
		switch {
		case dynamics.HasFlow(key):
			o := dynamics.DefaultTrajectoryFor(key)
			o.Pause, o.Free = params.Yield, true // the live trail is the held one
			var pts [][3]float64
			if sys, ok := dynamics.FlowFor4(key); ok && sys.Settle > 0 {
				whole := o
				whole.Transient, whole.Duration = sys.Settle, sys.Settle/2
				pts = dynamics.Trajectory(key, whole)
			}
			if len(pts) == 0 { // no such flow, or one its constants throw off
				pts = dynamics.Trajectory(key, o)
			}
			run, known = attractor.Figure{Kind: attractor.FigurePath, Points: pts}, true
		case dynamics.IsMap(key):
			run, known = attractor.StaticFigure(key, 20000)
		}
	})
	if known {
		return run, nil
	}
	if knob != nil {
		// A shape as its knobs make it: the globe's rings and twist, the
		// torus's radii and roll, the solid {p,q} and what is done to it.
		if f, ok := attractor.ShapeFigure(key, knob, roll); ok {
			return f, nil
		}
	}
	if f, ok := attractor.StaticFigure(key, 20000); ok {
		return f, nil
	}
	return attractor.Figure{}, fmt.Errorf("%s %w", key, ErrBrowserOnly)
}

// knobs is the model bank's values now, routes and all, for figureFor.
func (r *Rack) knobs() func(id string) float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	v := map[string]float64{}
	for _, c := range r.ctls {
		if c.Module == modelModule {
			if _, err := strconv.ParseFloat(r.value(c.ID), 64); err == nil {
				v[c.ID] = r.number(c.ID) // a route's value, when one moves it
			}
		}
	}
	return func(id string) float64 { return v[id] }
}

// modelModule is the model bank's module: a change there redraws the model.
const modelModule = "visual · model"

// figureFree is whether a bank control is read as it is used, each frame,
// rather than being one a figure is made from: the water lens, Model Out and
// the spectrogram's analysis, which share the bank with the models, and the Rutt-Etra's,
// whose lines are new each frame, or are behind the model. Moving
// one remade the figure every frame of the drag, for nothing.
func figureFree(id string) bool {
	for _, p := range []string{"water-", "mo-", "spect-", "rutt-"} {
		if strings.HasPrefix(id, p) {
			return true
		}
	}
	return false
}

// SceneAct turns the model with a drag and zooms it with the wheel, as the
// page's own canvas does: x and y are in units of a w by h scene, each shape
// times as tall as wide, and a unit is turned as the page turns a CSS pixel.
// delta is the wheel's, in the page's pixels, positive down.
// A click, a press that comes up where it went down, points at a cell of
// the Grid; "up-shift" is a release with Shift held, "move-shift" a move with it, and
// "pan-begin" and "pan" are two fingers.
func (r *Rack) SceneAct(w, h int, shape float64, x, y float64, kind string, delta float64) error {
	if kind != "up" && kind != "up-shift" && !r.poweredNow() {
		return nil
	}
	s := &r.scene
	if r.insideHanded(w, h, x, y, kind, delta) || r.cubeCameraHanded(w, h, x, y, kind) {
		return nil
	}
	switch kind {
	case "move-shift":
		kind = "move"
	case "pan-begin", "pan":
		return nil
	}
	if kind != "wheel" {
		r.mu.Lock()
		taken := r.region.hand(w, h, x, y, kind)
		r.mu.Unlock()
		if taken {
			return nil
		}
	}
	if kind != "wheel" {
		defer r.modelTouchedShow() // once the scene is let go
		s.mu.Lock()
		defer s.mu.Unlock()
	}
	if kind != "wheel" && w > 0 && h > 0 {
		// On water, a hand on the scene disturbs it too (water.go), unless
		// DRIVE's P is off.
		r.mu.Lock()
		if r.waterOn() && r.value("water-touch") != "0" {
			r.water.touch(kind, x, y, w, h)
		}
		r.mu.Unlock()
	}
	if kind != "wheel" && r.gamePointer(w, h, x, y, kind) {
		r.sound.tell()
		return nil
	}
	if r.measurePointer(w, h, x, y, kind) {
		return nil
	}
	if kind != "wheel" && r.shaderPointer(w, h, x, y, kind) {
		return nil
	}
	if kind != "wheel" && r.bandsPointer(w, h, x, y, kind) {
		return nil
	}
	if kind != "wheel" && r.figureHand(w, h, x, y, kind) {
		r.sound.tell()
		return nil
	}
	if kind != "wheel" && w > 0 && h > 0 {
		r.gridPointer(w, h, x, y, kind) // a click on a cell of the Grid (gridlabel.go)
	}
	if kind == "up-shift" {
		kind = "up"
	}
	if shape <= 0 {
		shape = 1
	}
	switch kind {
	case "down":
		s.ball = trackballBegin(float64(w), float64(h), shape, x, y)
		s.dragging = true
	case "move":
		if s.dragging && w > 0 && h > 0 {
			s.handMoved(float64(w), float64(h), shape, x, y)
		}
	case "up":
		s.dragging = false
	case "wheel":
		r.mu.Lock()
		z, moved := zoomWheel(r.number("camera-zoom"), &r.zoomCarry, delta)
		r.mu.Unlock()
		if !moved {
			return nil
		}
		return r.Set("camera-zoom", strconv.FormatFloat(z, 'f', -1, 64))
	}
	return nil
}

// handMoved turns the model with the drag that s.ball has, now at x, y. Called with s.mu held.
func (s *scene) handMoved(w, h, shape, x, y float64) {
	if s.persist.sweep {
		// MODEL with the sweep on: a hand turns the view, the knobs the model.
		s.persist.viewTurn(s.ball.step(w, h, shape, x, y))
	} else {
		s.angle = s.ball.move(w, h, shape, x, y, s.angle)
	}
	s.turned = true
}

// zoomStep is the zoom control's step, which the page's slider snaps to.
const zoomStep = 0.25

// zoomPerPixel is the zoom a pixel of the wheel, two a notch.
const zoomPerPixel = 0.02

// zoomWheel is the zoom after a wheel's delta, in the page's pixels, as the
// page's applyZoomDelta moves it (pkg/attractor/input_js.go): 0.02 a pixel,
// so 2 a notch of 100, in whole steps, carrying what is left to the next.
// moved is false when the zoom stays.
func zoomWheel(zoom float64, carry *float64, delta float64) (z float64, moved bool) {
	*carry += delta * zoomPerPixel
	steps := math.Trunc(*carry / zoomStep)
	if steps == 0 {
		return zoom, false
	}
	*carry -= steps * zoomStep
	return max(-95, min(95, zoom-steps*zoomStep)), true
}

// glowKeep is how much of the last frame the XY's GLOW knob keeps after dt
// seconds: up to linedraw.GlowMax of it a frame, as the page keeps.
func glowKeep(glow, dt float64) float64 {
	if !(glow > 0) || !(dt > 0) {
		return 0
	}
	return linedraw.GlowKeep(glow, min(dt, 1)*60)
}

// under puts src's pixels where dst shows only the background.
func under(dst, src *image.RGBA) {
	for i := 0; i+3 < len(dst.Pix) && i+3 < len(src.Pix); i += 4 {
		if isBack(dst.Pix[i:i+3]) && !isBack(src.Pix[i:i+3]) {
			copy(dst.Pix[i:i+3], src.Pix[i:i+3])
		}
	}
}

// fade adds what was shown, k of the way up from the background, onto dst.
func fade(dst, shown *image.RGBA, k float64) {
	back := [3]uint8{sceneBack.R, sceneBack.G, sceneBack.B}
	for i := 0; i+3 < len(dst.Pix); i += 4 {
		for c := range 3 {
			v := float64(dst.Pix[i+c]) + k*(float64(shown.Pix[i+c])-float64(back[c]))
			dst.Pix[i+c] = uint8(min(max(v, 0), 255))
		}
	}
}

// isBack reports whether a pixel is the scene's background.
func isBack(p []uint8) bool {
	return p[0] == sceneBack.R && p[1] == sceneBack.G && p[2] == sceneBack.B
}

// model is the model the rack plays: the MODEL knob's, or, on a family's
// position (Sprott A–S), the member its lettered dial is on, as the page's
// family position plays the member it stands for; on the Lattice's, the model
// its SRC is on. Called with r.mu held.
func (r *Rack) model() string {
	m := r.value(r.selector)
	// The Lattice's position plays what its SRC is on, when that is a model.
	if m == "lattice" {
		if src := r.value("lattice-src"); src != "" && !strings.HasPrefix(src, latticeSolid) {
			return src
		}
	}
	return r.familyMember(m)
}

// familyMember is the member a family's lettered dial is on for the family's
// position on the MODEL knob, and any other model itself. Called with r.mu
// held.
func (r *Rack) familyMember(key string) string {
	if dial := r.familyDial(key); dial != "" {
		return r.value(dial)
	}
	return key
}

// familyShown is familyMember by where the dial stands on the panel, which may
// be a cell's (cellModelShow).
func (r *Rack) familyShown(key string) string {
	if dial := r.familyDial(key); dial != "" {
		return r.ctls[r.byID[dial]].Value
	}
	return key
}

// familyDial is the lettered dial of the family key is the first of.
func (r *Rack) familyDial(key string) string {
	for _, i := range r.familyDials() {
		if c := &r.ctls[i]; len(c.Options) > 0 && c.Options[0] == key {
			return c.ID
		}
	}
	return ""
}

// familyDials are the places of the families' lettered dials in r.ctls, which only
// grows. Called with r.mu held.
func (r *Rack) familyDials() []int {
	for ; r.familiesRead < len(r.ctls); r.familiesRead++ {
		if isFamily(r.ctls[r.familiesRead].ID) {
			r.families = append(r.families, r.familiesRead)
		}
	}
	return r.families
}

// latticeSolid marks the Lattice's own solids on its SRC, as the page does.
const latticeSolid = "solid:"

// familyOf is the lettered dial that has model key among its members, and the
// member that stands for them all on the MODEL knob, or "". Called with r.mu
// held.
func (r *Rack) familyOf(key string) (dial, first string) {
	for _, i := range r.familyDials() {
		if c := &r.ctls[i]; len(c.Options) > 0 && slices.Contains(c.Options, key) {
			return c.ID, c.Options[0]
		}
	}
	return "", ""
}

// isFamily reports whether id is a family's lettered dial.
func isFamily(id string) bool { return strings.HasPrefix(id, "fam-") }

// pose turns the model on by dt: by the rate knobs while it runs, at the
// page's speed (attractor.SpinPerUnit), with auto-rotate's share added to
// the Y rate whatever they say, unless it is flat, which comes up face-on
// when it is chosen and holds still. Paused, it holds still and a hand still
// turns it, as the page's does. key is the figure as posed: the model,
// and for the Poincaré section its view too. Called with s.mu held.
func (s *scene) pose(key string, flat, running, auto bool, rate [3]float64, dt float64) {
	if flat && key != s.posed {
		s.angle = [3]float64{}
	}
	s.posed = key
	if running && !s.turned {
		if auto {
			rate[1] += attractor.AutoRotY
		}
		for i := range s.angle {
			s.angle[i] += rate[i] * attractor.SpinPerUnit * dt
		}
	}
	s.turned = false
}

// liveTrail is a flow's figure as it runs on, its trail run on for frames
// 60 Hz frames (trail.advance), framed by its whole trajectory so the camera
// holds still while it moves; with Display's Dots, its points unjoined.
// Called with s.mu held.
func (s *scene) liveTrail(fig attractor.Figure, fit [][3]float64, key string, paused bool, run int, speed, frames float64, dots bool) (attractor.Figure, [][3]float64) {
	if (paused && s.trail.key == key && len(s.trail.pts) > 0) || (!paused && s.trail.advance(key, run, speed, frames)) {
		fit = fig.Points
		fig.Points = s.trail.pts
	}
	if dots {
		fig.Kind = attractor.FigurePoints
	}
	return fig, fit
}

// frameTime is how long the frame at now stands for, in seconds: the time
// since the last, with Timing's TBC on; off, a frame is a frame, however long
// it took — a sixtieth of a second's turn, as the page turned before the
// correction. Called with s.mu held.
func (s *scene) frameTime(now time.Time, tbc bool) float64 {
	dt := now.Sub(s.last).Seconds()
	s.last = now
	if !tbc {
		return 1.0 / 60
	}
	return dt
}

// over puts src's drawn pixels over dst's.
func over(dst, src *image.RGBA) {
	for i := 0; i+3 < len(dst.Pix) && i+3 < len(src.Pix); i += 4 {
		if !isBack(src.Pix[i : i+3]) {
			copy(dst.Pix[i:i+3], src.Pix[i:i+3])
		}
	}
}

// setShown records m as the frame last drawn: for Persist and Pause, under
// mu, and for the monitor, which reads it without. A frame is never written
// once it is shown. Called with s.mu held.
func (s *scene) setShown(m *image.RGBA) {
	s.shown = m
	s.monitor.Store(m)
	s.monitorLines.Store(nil)
}

// reachOf is how far from the origin a model reaches along any axis, as
// the page measures it to fit its camera (attractor's autoFitCamera).
func reachOf(pts [][3]float64) float64 { return reachFrom(pts, [3]float64{}) }

// reachFrom is the same from the point from.
func reachFrom(pts [][3]float64, from [3]float64) float64 {
	reach := 0.0
	for _, p := range pts {
		reach = max(reach, math.Abs(p[0]-from[0]), math.Abs(p[1]-from[1]), math.Abs(p[2]-from[2]))
	}
	return reach
}

// poseWanted is poseKey for a scene last posed as was, and the pose the model
// is to turn to, if any: to, or the opening one when its knob takes it back
// into space.
func (r *Rack) poseWanted(key, was string, to *[3]float64) (posed string, flat bool, turnTo *[3]float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	posed, flat = r.poseKey(key)
	if was == key+":flat" && posed == key {
		r.openingPose(key)
		to, r.poseTo = r.poseTo, nil
	}
	held := posed == key && attractor.ModelOf(key).Opens.Pose != [3]float64{} // still, and not face-on
	if flat && !held && to == r.opening.posed {
		to = nil // chosen in space, and laid flat before it was drawn
	}
	return posed, flat, to
}

// poseKey is model key as posed and whether it is a plane figure. The
// section is one in its flat and map views, and the turn of its view knob
// is posed as a choosing (docs/controls.md).
func (r *Rack) poseKey(key string) (posed string, flat bool) {
	flatNow := attractor.OpeningFlat(key, r.number)
	if flatNow && r.opening.on() {
		return key + ":flat", true
	}
	if key != "poincare" {
		return key, attractor.IsFlatScope(key) || r.opening.on() && attractor.OpeningStill(key, flatNow)
	}
	return key + ":" + r.value("sect-view"), r.number("sect-view") >= 0.5 || r.opening.on() && attractor.OpeningStill(key, flatNow)
}
