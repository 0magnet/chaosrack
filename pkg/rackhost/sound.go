package rackhost

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/looper"
	"github.com/0magnet/chaosrack/pkg/videotake"
	"github.com/0magnet/chaosrack/pkg/wander"
)

// The rack's sound: the four signal generators, made here as the page's
// rack signal makes them (audiosrc.FuncGen), Model Out, the model's own
// equations run at audio rate, the Matrix and its drums (matrix.go), the Keys
// (keys.go), and the Mixer's speaker pins that put each on the left or the right. What plays
// the samples is the host's (a Speaker); the rack only makes them.

// Speaker is what plays the rack: told when there is something to hear, it
// asks the rack for samples (Fill) at the rack's SampleRate.
type Speaker interface {
	Play() error
	Pause()
}

// genIDs are the generators' control prefixes, Gen 1 to 4, in the
// oscillators' order.
var genIDs = [audiosrc.OscCount]string{"gen-x", "gen-y", "gen-z", "gen-v"}

// The Mixer's columns the rack makes sound for: the four generators, the
// model's x, y and z, the Matrix's pads and drums, the Keys, the games' blips
// (SOUNDS), Wander's x, y and z, and the Looper's layers.
var mixKeys = [...]string{"g1", "g2", "g3", "g4", "mx", "my", "mz", "tm", "dr", "ky", "fx", "wx", "wy", "wz", "l1", "l2", "l3", "l4"}

const (
	srcModel = audiosrc.OscCount // the first of the model's columns
	srcTM    = srcModel + 3 + busTM
	srcDR    = srcModel + 3 + busDR
	srcKY    = srcDR + 1
	srcFX    = srcKY + 1
	srcW     = srcFX + 1 // Wander's x
	srcL1    = srcW + 3  // the first of the Looper's layers
	nSources = len(mixKeys)
)

// spkRows are the Mixer's speaker rows, left and right.
var spkRows = [2]string{"sl", "sr"}

// sampleRate is the rate the rack's sound is made at.
const sampleRate = 48000

// levelShare is how far a sample takes a level to where its knob is: the
// page's speakers glide to a new gain (setTargetAtTime) rather than jump to
// it, which would click.
var levelShare = keysynth.LevelGlideShare(sampleRate, keysynth.LevelGlideSeconds)

// sound is what the rack makes and where it goes. Its lock is taken after
// r.mu and after the scene's, never before either.
type sound struct {
	mu sync.Mutex
	// limiter is the last thing the speakers' samples go through.
	limiter audiosrc.Limiter
	// unpowered is the rack without power, and power how much of the sound it
	// still lets through, 0 to 1 (power.go).
	unpowered bool
	power     float64
	fg        *audiosrc.FuncGen
	level     [audiosrc.OscCount]float64 // each generator's level, 0..1
	gain      [audiosrc.OscCount]float64 // the level as it glides there
	on        [audiosrc.OscCount]bool    // its wave is not off
	// spk is each column's pin to the left and right speaker: the Mixer's
	// SPK rows, as the mix-sl-* and mix-sr-* controls hold them.
	spk [2][nSources]float64
	// pins is spk as the speakers follow it: a pin that jumps clicks.
	pins    [2][nSources]keysynth.LevelGlide
	spkNow  [2][nSources]float64
	model   modelVoice
	speaker Speaker
	tap     func(left, right []float32) // takes what the speakers play as well
	// speakersHeard has the capture carry what the speakers play, as a
	// machine's capture of its own sound does (Offline.CaptureSpeakersSet).
	speakersHeard bool
	err           error          // why the speaker could not play
	outlineErr    error          // why the Keys have no outline to play, or FREEZE took none
	wav           wavTake        // the take of the sound running (recordwav.go)
	take          videotake.Take // the Record module's of the picture, which has the sound too
	mat           matrix
	// effects is the Effects bay (effects.go), and columns a buffer's worth
	// of what the Mixer takes, on its way through it.
	effects effectsBank
	columns []soundMade
	vals    [audiosrc.OscCount]float64
	mo      [3][]float32
	bus     [2][]float32 // the Matrix's pads and drums, a buffer's worth
	keys    keyBank
	feed    keyFeed
	ky      []float32 // the Keys, a buffer's worth
	// drums is the Drums bay (drums.go), dr a buffer's worth of it, and player
	// the MIDI file player that plays it and the Keys (player.go).
	duck   ducking // DUCK (duck.go)
	drums  drumBank
	dr     []float32
	player player
	songs  songBank // the Radio's FILE band (songs.go)
	video  songBank // the Video bay's HOST band (video.go)
	// stations is the Radio's other bands (tuner.go) and tv the Video bay's TV
	// (television.go), a bank of one station each.
	stations, tv songBank
	// videoKept are those of the Video bay's other channels (videochannels.go).
	videoKept []*songBank
	faces     faceSounds
	air       *songBank  // which of the two was made last
	loop      *loopBank  // the Looper (looper.go)
	wander    wanderBank // Wander (wander.go)
	games     games
	fx        []float32       // the games' blips, a buffer's worth
	slow      slowScanVoice   // the Slow scan's, on the same column (slowscan.go)
	drawn     drawnSoundVoice // the Drawn sound, there too (drawnsound.go)
	sweep     *roomSweep      // the Measure module's, past the effects (room.go)
	// touched is a hand having been on the rack, which lets the ball's
	// blips be heard, as a gesture lets the page's audio start.
	touched bool
	// rack is the rack's signal (bus.go), capt the capture it mixes, and
	// capL, capR a buffer's worth of it.
	rack rackBus
	// mod is the Mixer's sends to modulation, MOD A and MOD B, mixed as the
	// rack's signal is (modmatrix.go reads them).
	mod  rackBus
	capt capture
	// heardLead is how many of the newest samples made are still to be heard
	// (leadSet).
	heardLead int
	mic       micState // the Mixer's MIC switch (mic.go)
	midiErr   error    // why MIDI went back off (midi.go)
	// midiOn keeps the speaker open for a keyboard: opened by a key, it would
	// have the note late.
	midiOn     bool
	capL, capR []float32
	// now is the clock; filled is when the speaker last asked for samples,
	// made when the rack's signal was last made up to; idle is where a look
	// makes it while the speakers are idle.
	now          func() time.Time
	filled, made time.Time
	idle         [2][]float32
	// told is whether the speaker was last told there is something to hear.
	told bool
	// observed is what the speakers play while an agent observes the rack,
	// and held keeps them playing then (observe.go).
	observed observedSound
	// heardKY and heardDR are a buffer's worth of the Keys and the Drums
	// as the speakers hear them, while an observation runs.
	heardKY, heardDR []float32
	held             bool
	// observeTap is the point the next observation hears (ObserveTap), and
	// tapL, tapR a buffer's worth of the point while one hears it.
	observeTap string
	tapL, tapR []float32
}

func newSound(c *chance) *sound {
	fg := audiosrc.NewFuncGen()
	fg.SetSampleRate(sampleRate)
	for i := range audiosrc.OscCount {
		// The level is applied here, where it can glide.
		fg.SetAmp(i, 1)
	}
	s := &sound{power: 1, fg: fg, mat: newMatrix(), keys: newKeyBank(), drums: newDrumBank(), games: newGames(c), effects: newEffectsBank(), wander: newWanderBank(), now: time.Now}
	s.songs = songBank{way: 1, effects: s.effects.songs}
	s.video = songBank{way: 1, effects: s.effects.songs, round: true}
	s.stations = songBank{way: 1, effects: s.effects.songs, live: true}
	s.tv = songBank{way: 1, effects: s.effects.songs, live: true}
	s.air = &s.songs
	s.wireGames()
	s.loopWire()
	s.loopKit()
	s.duckWire()
	return s
}

// genOf is the generator a control belongs to and the part of it (freq,
// lvl, wave, atk, dcy, env), or -1.
func genOf(id string) (int, string) {
	for i, p := range genIDs {
		if rest, ok := strings.CutPrefix(id, p+"-"); ok {
			return i, rest
		}
	}
	return -1, ""
}

// pinOf is the speaker side and the column of a Mixer pin control the rack
// makes sound for, or ok false.
func pinOf(id string) (side, src int, ok bool) {
	for side, row := range spkRows {
		for src, k := range mixKeys {
			if id == "mix-"+row+"-"+k {
				return side, src, true
			}
		}
	}
	return 0, 0, false
}

// pinID is the control of column src's pin to speaker side.
func pinID(side, src int) string { return "mix-" + spkRows[side] + "-" + mixKeys[src] }

// moduleSounds are the modules whose sound takes each of their controls by itself,
// as it is turned and as the rack starts.
var moduleSounds = []struct {
	takes func(id string) bool
	set   func(r *Rack, id string) (more [][2]string)
}{
	{wander.Control, (*Rack).wanderSet},
	{attractor.EffectsControl, (*Rack).effectsSet},
	{attractor.SlowScanSounds, (*Rack).slowScanSet},
	{attractor.DrawnSoundControl, (*Rack).drawnSoundSet},
	{attractor.InsideControl, (*Rack).insideSet},
	{attractor.InputControl, (*Rack).inputSet},
}

// soundSet puts a control's new value into the sound, if the sound uses it,
// and says which other controls to set as well, to what: a generator's OUT
// sets its pins, and its pins turn its OUT, as the page's do (mixSetGenOut,
// mixShowGenOut); a rhythm preset moves the Matrix's steps. Called with r.mu
// held.
func (r *Rack) soundSet(id string) (more [][2]string) {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range moduleSounds {
		if m.takes(id) {
			return m.set(r, id)
		}
	}
	switch i, part := genOf(id); {
	case isMatrixControl(id):
		more = r.matrixSet(id)
		if id == "tm-run" && s.mat.run {
			// Run switched on is a hand on the Matrix, which starts it.
			s.mat.armed = true
		}
	case slices.Contains(duckControls, id):
		r.duckSet(id)
	case isDrumControl(id):
		r.drumSet(id)
	case isPlayerControl(id):
		more = r.playerSet(id)
	case slices.Contains(radioControls, id):
		more = r.songsSet(id)
	case strings.HasPrefix(id, attractor.BroadcastControls):
		// Read as each picture is made (pictureeffects.go).
	case strings.HasPrefix(id, attractor.PictureEffectControls):
		// They are read as each picture is made (pictureeffects.go).
		more = r.effectTurned(id)
	case strings.HasPrefix(id, attractor.VideoControls):
		more = r.videoSet(id)
	case looper.Control(id):
		more = r.loopSet(id)
	case isKeysControl(id):
		more = r.keysSet(id)
	case isGameControl(id):
		r.gameSet(id)
	case strings.HasPrefix(id, "model-sw-"):
		more = r.modelSwitchSet(id)
	case id == attractor.CustomKindID:
		more = r.customKindTurned()
	case id == micSwitch:
		r.micSet()
	case id == attractor.MixEchoID:
		if on := r.number(id) > 0.5; on != r.sound.capt.echo {
			// Opened again the other way.
			r.sound.capt.close()
			r.sound.capt.echo, r.sound.capt.err = on, nil
		}
	case id == attractor.MixSpreadID:
		more = r.spreadSet()
	case id == "gen-solo":
		solo := -1
		for j, p := range genIDs {
			if p == "gen-"+r.value(id) {
				solo = j
			}
		}
		s.fg.SetSolo(solo)
	case i >= 0 && part == "out":
		more = r.genOutSet(i)
	case i >= 0:
		r.genSet(i, part)
	case id == r.selector || isFamily(id) || id == "mo-spd" || id == "mo-lvl" || strings.HasPrefix(id, "coupled-"):
		r.modelSet()
	default:
		if side, src, ok := pinOf(id); ok {
			s.spk[side][src] = r.number(id)
		} else {
			r.rackPinSet(id)
		}
		if g := genOfPin(id); g >= 0 {
			more = append(more, [2]string{genIDs[g] + "-out", strconv.Itoa(r.genOut(g))})
		}
	}
	return more
}

// genSet reads part of generator i off its control. Called with r.mu and
// the sound's lock held.
func (r *Rack) genSet(i int, part string) {
	s, id := r.sound, genIDs[i]
	switch part {
	case "freq":
		s.fg.SetFreq(i, attractor.FreqFromKnob(r.number(id+"-freq")))
	case "lvl":
		s.level[i] = r.number(id+"-lvl") / 100
	case "wave":
		v := r.value(id + "-wave")
		s.on[i] = v != "off"
		s.fg.SetOn(i, s.on[i])
		if w, err := strconv.Atoi(v); err == nil {
			s.fg.SetWave(i, w)
		}
	case "atk", "dcy", "env":
		s.fg.SetEnv(i, r.value(id+"-env") == "rpt", r.number(id+"-atk")/1000, r.number(id+"-dcy")/1000)
	}
}

// modelSet reads Model Out off its knobs and the model selector. Called with
// r.mu and the sound's lock held.
func (r *Rack) modelSet() {
	m := &r.sound.model
	m.speed = math.Pow(2, r.number("mo-spd")/12)
	m.level = r.number("mo-lvl") / 100
	r.modelHeardSet()
}

// soundStart puts every control the sound uses into it. Called with r.mu
// held.
func (r *Rack) soundStart() {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range genIDs {
		for _, part := range []string{"freq", "lvl", "wave", "env"} {
			r.genSet(i, part)
		}
		s.gain[i] = s.level[i]
	}
	for side := range spkRows {
		for src := range mixKeys {
			s.spk[side][src] = r.number(pinID(side, src))
		}
	}
	for _, row := range append(rackRows[:], modRows[:]...) {
		for _, k := range append(mixKeys[:], capKeys[:]...) {
			r.rackPinSet("mix-" + row + "-" + k)
		}
	}
	r.modelSet()
	// The Matrix as the catalog opened it, preset and all; the steps were
	// captured already fitted to the preset.
	for _, id := range append(slices.Clone(matrixKnobs), "tm-run", "rhythm-preset", "tm-clock") {
		r.matrixSet(id)
	}
	for _, id := range duckControls {
		r.duckSet(id)
	}
	// The Synth bay as the catalog opened it: the preset's knobs are set
	// already, so the preset itself is not applied again.
	for _, c := range r.ctls {
		if isKeysControl(c.ID) && c.ID != "syn-preset" {
			r.keysSet(c.ID)
		}
		for _, m := range moduleSounds {
			if m.takes(c.ID) {
				m.set(r, c.ID)
			}
		}
		if isGameControl(c.ID) && c.ID != "model-sw-0" && !strings.HasPrefix(c.ID, "pong-pad-") {
			r.gameSet(c.ID)
		}
	}
}

// pinned reports whether column src is on either speaker.
func (s *sound) pinned(src int) bool { return s.spk[0][src] != 0 || s.spk[1][src] != 0 }

// heard reports whether anything reaches a speaker: without power, what is
// still fading. Called with the sound's lock held.
func (s *sound) heard() bool {
	if s.unpowered {
		return s.held || s.told && s.power > 0
	}
	return s.sweep != nil || s.heardPowered()
}

// heardPowered is heard with the power on: a generator switched
// on, let through by the solo and pinned to one, a model with equations to
// play whose output is pinned, a Matrix running with pads or drum steps
// lit and pinned, a key sounding while the Keys are pinned, or an agent
// observing the rack. Called with the sound's lock held.
func (s *sound) heardPowered() bool {
	if s.held || s.wav.on || s.take != nil {
		return true
	}
	for i := range genIDs {
		if s.on[i] && s.fg.Audible(i) && s.pinned(i) {
			return true
		}
	}
	if s.model.plays() {
		for c := range 3 {
			if s.pinned(srcModel + c) {
				return true
			}
		}
	}
	if m := &s.mat; m.playing() {
		pads, drums := m.lit()
		if pads && m.lvl > 0 && s.pinned(srcTM) || drums && m.dlvl > 0 && s.pinned(srcDR) {
			return true
		}
	}
	if (s.games.heard(s.touched) || s.slow.mode != nil || s.drawn.on) && s.pinned(srcFX) {
		return true
	}
	if s.loop.sounding() {
		return true
	}
	if s.effects.ringing() || s.bankPlaying() {
		return true
	}
	if s.drums.flow.On() && s.drums.p.Level > 0 && s.pinned(srcDR) && s.model.plays() {
		return true
	}
	if s.player.playing() || len(s.drums.hits) > 0 && s.drums.p.Level > 0 && s.pinned(srcDR) {
		return true
	}
	for c := range wander.Columns {
		if s.pinned(srcW + c) {
			return true
		}
	}
	if s.feed.sounding() && s.pinned(srcKY) && s.model.plays() {
		return true
	}
	return s.keys.sounding() && s.keys.lvl > 0 && s.pinned(srcKY)
}

// speakerWanted reports whether the speaker is to run: something is heard, or a
// MIDI keyboard may be played. Called with the sound's lock held.
func (s *sound) speakerWanted() bool { return s.heard() || s.midiOn && !s.unpowered }

// tell tells the speaker whether there is anything to hear. It takes the
// sound's lock only to look, and is called without it: a speaker starting
// to play asks for samples (Fill), which need the lock.
func (s *sound) tell() {
	s.mu.Lock()
	sp, heard := s.speaker, s.speakerWanted()
	s.told = heard
	s.mu.Unlock()
	if sp == nil {
		return
	}
	if !heard {
		sp.Pause()
		return
	}
	err := sp.Play()
	s.mu.Lock()
	s.err = err
	s.mu.Unlock()
}

// settle tells the speaker again if what is heard has changed with no hand
// on the rack: a key let go rings on after it, and stops by itself. Called
// without the sound's lock, each time the panel looks.
func (s *sound) settle() {
	s.mu.Lock()
	changed := s.speaker != nil && s.speakerWanted() != s.told
	s.mu.Unlock()
	if changed {
		s.tell()
	}
}

// SetSpeaker gives the rack something to play its sound on.
func (r *Rack) SetSpeaker(sp Speaker) {
	s := r.sound
	s.mu.Lock()
	s.speaker = sp
	s.mu.Unlock()
	s.tell()
}

// SoundErr is why the rack cannot be heard, when it cannot, why its camera,
// microphone or MIDI went back off, why a take was not kept, or why there is no
// outline to play.
func (r *Rack) SoundErr() error {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := r.recordErr(s.now()); err != nil {
		return err
	}
	if err := r.camErr(); s.err == nil && err != nil {
		return err
	}
	if s.err == nil && s.mic.err != nil {
		return s.mic.err
	}
	if s.err == nil && s.midiErr != nil {
		return s.midiErr
	}
	if s.err == nil && s.outlineErr != nil {
		return fmt.Errorf("the outline: %w", s.outlineErr)
	}
	if s.err == nil && s.capt.err != nil {
		return fmt.Errorf("the capture: %w", s.capt.err)
	}
	return s.err
}

// AudioTapSet has tap take every sample the speakers are given as well,
// from the speaker's goroutine, as a sound-carrying video out wants them.
func (r *Rack) AudioTapSet(tap func(left, right []float32)) {
	s := r.sound
	s.mu.Lock()
	s.tap = tap
	s.mu.Unlock()
}

// SampleRate is the rate Fill makes samples at.
func (r *Rack) SampleRate() int { return sampleRate }

// Fill makes the next len(left) samples of the speakers.
func (r *Rack) Fill(left, right []float32) {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	s.filled = s.now()
	s.made = s.filled
	if s.unpowered {
		n := min(int(math.Ceil(s.power*powerFade)), len(left))
		clear(left[n:])
		clear(right[n:])
		if n == 0 {
			if s.tap != nil {
				s.tap(left, right)
			}
			return
		}
		s.renderFaded(left[:n], right[:n])
		return
	}
	s.renderFaded(left, right)
}

// renderFaded is Fill's work with the power on or going.
func (s *sound) renderFaded(left, right []float32) {
	s.render(left, right)
	if s.sweep != nil && !s.sweep.render(left, right) {
		s.sweep = nil
	}
	s.limiter.Limit(left, right, sampleRate)
	s.powerShare(left, right)
	if s.observed.tapping() {
		s.observed.add(s.tapL[:len(left)], s.tapR[:len(left)], s.heardKY, s.heardDR, s.player.clock)
	} else {
		s.observed.add(left, right, s.heardKY, s.heardDR, s.player.clock)
	}
	s.wav.add(left, right)
	if s.take != nil {
		s.take.SoundTake(left, right, s.filled)
	}
	if s.tap != nil {
		s.tap(left, right)
	}
}

// uses reports whether column src is heard, in the rack's signal or sent to
// modulation.
func (s *sound) uses(src int) bool {
	return s.pinned(src) || s.rack.gain[0][src] != 0 || s.rack.gain[1][src] != 0 ||
		s.mod.gain[0][src] != 0 || s.mod.gain[1][src] != 0
}

// grown is b at n samples, made bigger if it must be.
func grown[T float32 | float64](b []T, n int) []T {
	if cap(b) < n {
		return make([]T, n)
	}
	return b[:n]
}

// modelUsed reports whether anything hears Model Out.
func (s *sound) modelUsed() bool {
	on := s.feed.sounding() || s.effects.ModelHeard() || strings.HasPrefix(s.observed.tap, "model-") && s.observed.tapping()
	for c := range 3 {
		on = on || s.uses(srcModel+c)
	}
	return on
}

// matRender makes the Matrix's next n samples, if it sounds.
func (s *sound) matRender(n int) bool {
	if !s.mat.ticking() && !s.mat.sounding() {
		return false
	}
	s.mat.synth.p, s.mat.tuning, s.mat.chord = s.keys.p, s.keys.p.Tuning, -1
	s.mat.synth.touch.press = s.keys.touch.press
	s.mat.synth.p.Stereo = keysynth.Stereo{} // the Keys alone
	if low, ok := s.keys.tuningLowest(s.keys.clock); ok {
		s.mat.chord = low
	}
	for b := range s.bus {
		s.bus[b] = grown(s.bus[b], n)
	}
	s.mat.render(s.bus[busTM], s.bus[busDR], n)
	return true
}

// captured makes the capture's next n samples, if they are heard: the song on
// air, or what the machine plays. own is there where that is the rack's own
// speakers, and passes whether they may be read past it.
func (s *sound) captured(n int, heard bool) (own *speakersOwn, passes bool) {
	s.capL, s.capR = grown(s.capL, n), grown(s.capR, n)
	if s.airTake(n) {
		return nil, false // airThrough puts it in capL and capR
	}
	if heard {
		s.capt.take(s.capL, s.capR, n)
	} else {
		clear(s.capL)
		clear(s.capR)
	}
	if s.speakersHeard || s.capt.loopback {
		own = &speakersOwn{spk: &s.spkNow}
	}
	return own, s.capt.passes(s)
}

// airThrough puts the song or video on air through the effects, which listen to the
// other columns, and in the capture's place.
func (s *sound) airThrough() {
	if !s.air.heard {
		return
	}
	s.effects.songs.Run(s.effects.Effects, s.effects.On(attractor.EffectsRadio), s.air.l, s.air.r)
	copy(s.capL, s.air.l)
	copy(s.capR, s.air.r)
}

// render makes the next len(left) samples of every source: the speakers'
// mix into left and right, and the rack's signal into its ring. Called with
// the sound's lock held.
func (s *sound) render(left, right []float32) {
	n := len(left)
	tapping := s.observed.tapping()
	modelOn := s.modelUsed() || s.modelFading()
	if modelOn {
		s.model.render(&s.mo, n)
	}
	s.wanderRender(n)
	s.loopDue(n)
	s.due(n)
	s.clockShare()
	s.keys.arpClock(&s.mat)
	matOn := s.matRender(n)
	keysOn := s.keys.sounding()
	if keysOn {
		s.ky = grown(s.ky, n)
		s.keys.render(s.ky, n)
	}
	s.feedRun(n)
	dealing := keysOn && s.keys.spread.on
	s.drumFlow(n)
	drumsOn := len(s.drums.hits) > 0
	s.levelsRest(keysOn, drumsOn)
	if drumsOn {
		s.dr = grown(s.dr, n)
		s.drums.render(s.dr, n)
	}
	s.loopRender(n)
	busOn, modOn := s.rack.on(), s.mod.on()
	own, passes := s.captured(n, busOn && s.rack.capOn() || modOn && s.mod.capOn() || s.observedCapture())
	fxOn := s.games.sounding() || s.slow.sounding() || s.drawn.sounding()
	if fxOn {
		s.fx = grown(s.fx, n)
		s.games.render(s.fx, n)
		s.slow.render(s.fx)
		s.drawn.render(s.fx)
	}
	observing := s.observed.on
	if observing {
		s.heardKY, s.heardDR = grown(s.heardKY, n), grown(s.heardDR, n)
		s.tapL, s.tapR = grown(s.tapL, n), grown(s.tapR, n)
	}
	kyPin := (s.spk[0][srcKY] + s.spk[1][srcKY]) / 2
	drPin := (s.spk[0][srcDR] + s.spk[1][srcDR]) / 2
	k := levelShare
	s.rack.own, s.mod.own = own, own
	speakers := speakersOwn{spk: &s.spkNow}
	if cap(s.columns) < n {
		s.columns = make([]soundMade, n)
	}
	s.columns = s.columns[:n]
	clear(s.columns)
	for j := range n {
		v := &s.columns[j].v
		s.fg.Next(&s.vals)
		for i, x := range s.vals {
			s.gain[i] += (s.level[i] - s.gain[i]) * k
			v[i] = x * s.gain[i]
		}
		if modelOn {
			for c := range 3 {
				v[srcModel+c] = float64(s.mo[c][j])
			}
		}
		if matOn {
			v[srcTM], v[srcDR] = float64(s.bus[busTM][j]), float64(s.bus[busDR][j])
		}
		if drumsOn {
			v[srcDR] += float64(s.dr[j])
		}
		ky := &s.columns[j].keys
		if keysOn {
			v[srcKY] = float64(s.ky[j])
			ky[0], ky[1] = s.keys.stereo.at(v[srcKY], j)
		}
		s.feed.add(j, &v[srcKY], ky)
		if fxOn {
			v[srcFX] = float64(s.fx[j])
		}
		s.loopNext(j, k, v, &s.columns[j].layers)
	}
	s.effectsChord()
	s.effects.columns(s.columns)
	s.airThrough()
	looping := s.loop.looping || s.effects.looping()
	for j := range n {
		v, ky, layers := &s.columns[j].v, s.columns[j].keys, &s.columns[j].layers
		s.rack.layers, s.mod.layers = layers, layers
		s.rack.keys, s.mod.keys = ky, ky
		if dealing {
			dealt := &s.keys.spread.dealt
			s.rack.keys = [2]float64{float64(dealt[0][j]), float64(dealt[1][j])}
			s.mod.keys = [2]float64{float64(dealt[2][j]), float64(dealt[3][j])}
		}
		s.pinsFollow()
		volts, l, rt := s.wanderNext(j, v)
		for i, x := range v[:srcW] {
			xl, xr := x, x
			if i == srcKY {
				xl, xr = ky[0], ky[1]
			}
			l += xl * s.spkNow[0][i]
			rt += xr * s.spkNow[1][i]
		}
		if looping {
			for i := range layers {
				l += layers[i][0] * s.spk[0][srcL1+i]
				rt += layers[i][1] * s.spk[1][srcL1+i]
			}
		}
		l, rt = s.air.beside(j, l, rt)
		s.loopWatched(ky, layers)
		l, rt = s.ducked(l, rt, v[srcDR])
		left[j], right[j] = float32(l), float32(rt)

		loopback := s.capt.loopback
		if passes {
			own, loopback = s.ownPassed(j, left[j], right[j], &speakers)
		}
		cl, cr := own.next(ky, volts, left[j], right[j], s.capL[j], s.capR[j], loopback)
		if observing {
			s.heardKY[j], s.heardDR[j] = float32(v[srcKY]*kyPin), float32(v[srcDR]*drPin)
			if tapping {
				s.tapL[j], s.tapR[j] = s.tapSample(v, ky, cl, cr)
			}
		}
		if busOn {
			s.rack.push(v, cl, cr)
		}
		if modOn {
			s.mod.push(v, cl, cr)
		}
	}
	s.effects.whole(left, right, &s.rack)
	if tapping && s.observed.tap == "rack" && busOn {
		s.rack.last(s.tapL[:n], s.tapR[:n])
	}
	if s.capt.loopback {
		// The rack hears its own speakers, as a monitor hears the machine's.
		s.capt.feed(left, right, n)
	}
}

// genOutRows are the Mixer's rows a generator's OUT sets, left then right:
// the speakers' and the rack's.
var genOutRows = [2][2]string{{"sl", "rl"}, {"sr", "rr"}}

// genOfPin is the generator whose OUT a Mixer pin control is one of, or -1.
func genOfPin(id string) int {
	for g := range genIDs {
		for _, side := range genOutRows {
			for _, row := range side {
				if id == "mix-"+row+"-"+mixKeys[g] {
					return g
				}
			}
		}
	}
	return -1
}

// genOut is generator g's OUT as its pins make it (attractor.GenOutOf).
func (r *Rack) genOut(g int) int {
	pin := func(row string) float32 { return float32(r.number("mix-" + row + "-" + mixKeys[g])) }
	return attractor.GenOutOf(pin("sl"), pin("sr"), pin("rl"), pin("rr"))
}

// genOutSet is the pins generator g's OUT sets, or, at MIX, the OUT its pins
// make, which turns the knob back. Called with r.mu held.
func (r *Rack) genOutSet(g int) (more [][2]string) {
	pos := int(r.number(genIDs[g]+"-out") + 0.5)
	l, rt, ok := attractor.GenOutPins(pos)
	if !ok {
		return [][2]string{{genIDs[g] + "-out", strconv.Itoa(r.genOut(g))}}
	}
	for side, gain := range [2]float32{l, rt} {
		for _, row := range genOutRows[side] {
			more = append(more, [2]string{"mix-" + row + "-" + mixKeys[g], strconv.FormatFloat(float64(gain), 'g', -1, 32)})
		}
	}
	return more
}

// modelFading reports whether a speaker's pin from Model Out is still on its
// way down.
func (s *sound) modelFading() bool {
	for side := range s.pins {
		for c := range 3 {
			if s.pins[side][srcModel+c].At() != 0 {
				return true
			}
		}
	}
	return false
}

// pinsFollow moves the speakers' pins a sample on toward where they are set.
func (s *sound) pinsFollow() {
	for side := range s.pins {
		for i := range s.pins[side] {
			s.spkNow[side][i] = s.pins[side][i].Next(s.spk[side][i], levelShare)
		}
	}
}

// levelsRest has the levels nothing sounds at be where they are set at once.
func (s *sound) levelsRest(keysOn, drumsOn bool) {
	if !keysOn {
		s.keys.level.Rest()
	}
	if !drumsOn {
		s.drums.level.Rest()
	}
}
