package rackhost

import (
	"image"
	"maps"
	"math"
	"slices"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Video bay's channels on this rack. The bay's knobs, its monitor and the camera are
// of one of them. What the others have on plays on here, unheard.

// videoChannelKept is a channel while another is at the knobs.
type videoChannelKept struct {
	feed       videoFeed
	video, tv  songBank
	camera     videoin.Source
	station    videodeck.TVStation
	stationAt  int
	stood      map[string]string // the bay's knobs, and the Inside module's
	insideOver map[string]float64
}

// videoChannelRack is the channels. The rack's lock guards it, and the sound's what
// the kept have to play.
type videoChannelRack struct {
	at    int // the one at the knobs, from 0
	asked int // the one that is to be, which waits for a picture on its way
	knob  int // where CHAN was last seen, from 1, or 0
	// started is that they had something put on, or that a link said what.
	started bool
	kept    [attractor.VideoChannels]*videoChannelKept
	faces   attractor.VideoFaces // which of them each face has
	sheet   *videoin.Frame       // the faces' pictures side by side as layout has them
	layout  attractor.VideoSheet
	drawn   []videoChannelDrawn
	wanted  [attractor.VideoChannels]float64 // when videoChannelPicture was last asked for it
	made    uint64
}

// videoChannelDrawn is the frame that a face's part of the sheet is of.
type videoChannelDrawn struct {
	of  *videoin.Frame
	seq uint64
}

const videoChannelSeqs = 1 << 43

// videoChannelKnobs are the controls that say what a channel has on.
var videoChannelKnobs = []string{
	videoBand, videoCountry, videoKind, videoTune,
	attractor.InsideModel, attractor.InsideSize, attractor.InsideFrame, attractor.InsideX, attractor.InsideY, attractor.InsideZ,
	attractor.InsidePosX, attractor.InsidePosY,
}

// videoChannelsFollow has the bay be of the channel asked for, by the Video Solids' CHAN
// or anything else. Called with r.mu held, once a frame.
func (r *Rack) videoChannelsFollow() {
	v := &r.videoChannels
	if !r.powered() {
		return
	}
	if _, ok := r.byID[attractor.VideoCubeChannel]; ok {
		if now := int(r.knob(attractor.VideoCubeChannel) + 0.5); now != v.knob && now >= 1 && now <= len(v.kept) {
			v.knob, v.asked = now, now-1
		}
	}
	if r.inputAt() >= 0 {
		r.inputFollow(v.asked)
	}
	if !v.started && r.videoChannelsShown() {
		r.videoChannelsStart()
	}
	r.videoChannelTurn()
	if r.model() != attractor.VideoCubeModel {
		return
	}
	on := r.videoChannelsOn()
	through := r.cam.keyed()
	if v.faces.Follow(attractor.VideoSolidOf(r.number), r.number(attractor.VideoCubeEndless) >= 0.5, through, r.videoChannelsShown(), attractor.Turn(poseOf(r.viewAngle)), on) {
		if next := attractor.VideoChannelNext(v.at, on); next >= 0 {
			r.videoChannelChoose(next)
		}
	}
}

// keyed reports whether the picture has holes in it now.
func (c *camFeed) keyed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.picture.shown != nil && c.picture.shown.Holes
}

// videoChannelsOn says which channels have something on. Called with r.mu held.
func (r *Rack) videoChannelsOn() func(channel int) bool {
	v, live := &r.videoChannels, r.videoChannelOn()
	return func(i int) bool { return v.kept[i] != nil || i == v.at && live }
}

// videoChannelPressed has the channel that stands free at x, y of a scene w by h be the
// one at the knobs, and is where it was pressed, if there is one. Called with r.mu held.
func (r *Rack) videoChannelPressed(w, h int, x, y float64) (press attractor.VideoPressed, on bool) {
	v, m := &r.videoChannels, &r.measured
	if m.w == 0 || w <= 0 || h <= 0 || r.insideShows() != attractor.VideoCubeFree {
		return press, false
	}
	press, on = attractor.VideoSolidOf(r.number).Pressed(attractor.Turn(poseOf(r.viewAngle)), m.see(float64(w), float64(h)), x, y)
	if !on || press.Face >= len(v.faces.Channels) {
		return press, false
	}
	r.videoChannelChoose(v.faces.Channels[press.Face])
	return press, true
}

// videoChannelChoose has the bay be of channel at, from 0, with any model on the screen,
// and CHAN say so. Called with r.mu held.
func (r *Rack) videoChannelChoose(at int) {
	if at < 0 || at >= len(r.videoChannels.kept) {
		return
	}
	r.videoChannels.asked = at
	r.videoChannelKnobSet(at)
	r.videoChannelTurn()
}

// videoChannelKnobSet has CHAN stand at channel at.
func (r *Rack) videoChannelKnobSet(at int) {
	if i, ok := r.byID[attractor.VideoCubeChannel]; ok {
		r.ctls[i].Value = strconv.Itoa(at + 1)
		r.turn(&r.ctls[i])
		r.videoChannels.knob = int(r.knob(attractor.VideoCubeChannel) + 0.5)
	}
}

// videoChannelsStart puts something on each channel, with nothing on any. Called with r.mu
// held.
func (r *Rack) videoChannelsStart() {
	v := &r.videoChannels
	v.started = true
	if !r.videoChannelOn() {
		_ = r.set(attractor.InsideModel, attractor.VideoChannelsStart[v.at]) //nolint:errcheck // one of its positions
	}
	r.videoChannelsFill(attractor.VideoChannelsStart)
}

// videoChannelTurnTo has channel at be the one at the knobs as soon as it can, and reports
// whether it is. Called with r.mu held.
func (r *Rack) videoChannelTurnTo(at int) bool {
	if r.videoChannels.asked != at {
		r.videoChannelChoose(at)
	}
	return r.videoChannels.at == at
}

// videoChannelTurn goes on to the channel asked for, if it can yet.
func (r *Rack) videoChannelTurn() {
	v := &r.videoChannels
	at := v.asked
	if at == v.at {
		return
	}
	s, c := r.sound, &r.cam
	s.mu.Lock()
	defer s.mu.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if k := v.kept[at]; r.videoIn.opening() || k != nil && k.feed.opening() {
		return // until it knows whose it is
	}
	v.kept[v.at] = r.videoChannelLeave()
	v.at = at
	if k := v.kept[at]; k != nil {
		v.kept[at] = nil
		r.videoChannelTake(k)
	}
	r.videoChannelsHeard()
}

// videoChannelsHeard has the sound know what is kept. Called with its lock held.
func (r *Rack) videoChannelsHeard() {
	r.sound.videoKept = nil
	for _, k := range r.videoChannels.kept {
		if k != nil {
			r.sound.videoKept = append(r.sound.videoKept, &k.video, &k.tv)
		}
	}
}

// videoChannelOn reports whether the channel at the knobs has something on.
func (r *Rack) videoChannelOn() bool {
	s, c, f := r.sound, &r.cam, &r.videoIn
	s.mu.Lock()
	defer s.mu.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	return s.video.playing() || s.tv.playing() || f.test.on || f.inside.on || f.screen.on || c.on
}

// videoChannelsFill puts on on the channels that have nothing and are not at the knobs.
// Called with r.mu held.
func (r *Rack) videoChannelsFill(on attractor.VideoChannelSources) {
	v, s := &r.videoChannels, r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, source := range on {
		if i != v.at && v.kept[i] == nil && source != "" {
			v.kept[i] = r.videoChannelOf(source)
		}
	}
	r.videoChannelsHeard()
}

// videoChannelOf is a channel with source on, as if it had been left with it.
func (r *Rack) videoChannelOf(source string) *videoChannelKept {
	s, f := r.sound, &r.videoIn
	k := &videoChannelKept{
		feed:  videoFeed{open: f.open, lists: f.lists, from: f.from, screen: screenFeed{source: f.screen.source}},
		video: s.video, tv: s.tv, stood: map[string]string{videoKind: ""}, insideOver: map[string]float64{},
	}
	for _, b := range []*songBank{&k.video, &k.tv} {
		b.on, b.tuning, b.song, b.failed = false, false, nil, nil
	}
	if p, test := attractor.VideoChannelPattern(source); test {
		k.stood[videoBand], k.stood[videoTune] = videodeck.BandTest, strconv.Itoa(int(p)+1)
		k.feed.test.start(p)
		k.feed.test.advance(1, 1, 0)
		return k
	}
	k.stood[videoBand], k.stood[attractor.InsideModel] = videodeck.BandModel, source
	k.feed.inside = insideFeed{on: true, model: source}
	for _, id := range []string{attractor.InsideSize, attractor.InsideFrame, attractor.InsideX, attractor.InsideY, attractor.InsideZ, attractor.InsidePosX, attractor.InsidePosY} {
		k.stood[id] = r.calib[id]
		if v, err := strconv.ParseFloat(r.calib[id], 64); err == nil {
			k.insideOver[id] = v
		}
	}
	for i, deg := range attractor.InsideOpening(source, nil) {
		id := attractor.InsideAngles[i]
		k.stood[id], k.insideOver[id] = strconv.FormatFloat(deg, 'f', -1, 64), deg
	}
	k.feed.inside.opened = attractor.InsideOpened{Model: source, At: attractor.InsideOpening(source, nil)}
	for _, own := range attractor.InsideKnobs(source) {
		k.insideOver[own.ID] = float64(own.Def)
	}
	return k
}

// linkChannelsSet has the channels be as a link's said by key has them, leaves CHAN out of
// defaults where it is at one, and is what it took of them.
func (r *Rack) linkChannelsSet(said, defaults map[string]string) (applied []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n, err := strconv.Atoi(said[attractor.LinkVideoPassed]); err == nil {
		r.videoChannels.faces = attractor.VideoFacesAt(n)
		applied = append(applied, attractor.LinkVideoPassed+"="+said[attractor.LinkVideoPassed])
	}
	if text := said[attractor.LinkVideoChannels]; r.videoChannelsLinked(text) {
		applied = append(applied, attractor.LinkVideoChannels+"="+text)
		delete(defaults, attractor.VideoCubeChannel)
	}
	delete(defaults, attractor.InputSelect)
	at := attractor.InputAt(said[attractor.LinkInput])
	r.inputFollow(at)
	if at >= 0 {
		_ = r.set(attractor.InsideLayer, attractor.InsideLayerInner) //nolint:errcheck // one of its positions
		delete(defaults, attractor.InsideLayer)
		applied = append(applied, attractor.LinkInput+"="+attractor.InputText(at))
	}
	return applied
}

// videoChannelsLinked puts on what a link says. Called with r.mu held.
func (r *Rack) videoChannelsLinked(text string) bool {
	at, on, ok := attractor.VideoChannelsRead(text)
	if !ok {
		return false
	}
	r.videoChannelKnobSet(at)
	r.videoChannels.at, r.videoChannels.asked, r.videoChannels.started = at, at, true
	if p, test := attractor.VideoChannelPattern(on[at]); test {
		_ = r.set(videoBand, videodeck.BandTest)     //nolint:errcheck // one of its positions
		_ = r.set(videoTune, strconv.Itoa(int(p)+1)) //nolint:errcheck // as above
	} else if in := &r.videoIn.inside; on[at] != "" && (!in.on || in.model != on[at]) {
		_ = r.set(attractor.InsideModel, on[at]) //nolint:errcheck // a link made by hand may name no model
	}
	r.videoChannelsFill(on)
	return true
}

// videoChannelsPassed is what a link says of their faces, or "" with each at its own.
func (r *Rack) videoChannelsPassed() string {
	if n := r.videoChannels.faces.Linked(r.videoChannelsOn()); n > 0 && r.videoChannelsShown() {
		return strconv.Itoa(n)
	}
	return ""
}

// videoChannelsSay is what a link says of them, or "" where that is what they start with
// or only the one at the knobs has something.
func (r *Rack) videoChannelsSay() string {
	v, on, shown := &r.videoChannels, attractor.VideoChannelSources{}, r.videoChannelsShown()
	if !shown && v.at == 0 && !slices.ContainsFunc(v.kept[:], func(k *videoChannelKept) bool { return k != nil }) {
		return ""
	}
	of := func(f *videoFeed) string {
		switch {
		case f.inside.on:
			return f.inside.model
		case f.test.on:
			return attractor.VideoChannelPatternText(f.test.pattern)
		}
		return ""
	}
	for i, k := range v.kept {
		if i == v.at {
			on[i] = of(&r.videoIn)
		} else if k != nil {
			on[i] = of(&k.feed)
		}
	}
	if shown && v.at == 0 && on == attractor.VideoChannelsStart {
		return ""
	}
	return attractor.VideoChannelsText(v.at, on)
}

// opening reports whether a picture is on its way. Called with the camera's lock held.
func (v *videoFeed) opening() bool { return v.on && v.src == nil && v.failed == nil }

// videoChannelLeave takes what is on away from the knobs, and is it, or nil with
// nothing on. Called with the rack's, the sound's and the camera's lock held.
func (r *Rack) videoChannelLeave() *videoChannelKept {
	s, c, f := r.sound, &r.cam, &r.videoIn
	if !s.video.playing() && !s.tv.playing() && !f.test.on && !f.inside.on && !f.screen.on && !c.on {
		return nil
	}
	k := &videoChannelKept{feed: *f, video: s.video, tv: s.tv, station: r.television.station, stationAt: r.television.at, stood: map[string]string{}}
	k.video.loop, k.tv.loop = true, true
	knobs := slices.Clone(videoChannelKnobs)
	if f.inside.on {
		for _, own := range attractor.InsideKnobs(f.inside.model) {
			knobs = append(knobs, own.ID)
		}
	}
	k.insideOver = map[string]float64{}
	for _, id := range knobs {
		if _, ok := r.byID[id]; ok {
			k.stood[id], k.insideOver[id] = r.value(id), r.knob(id)
		}
	}
	if f.inside.on {
		r.insideKnobsLeave()
	}
	if c.on {
		k.camera = c.src
		c.src, c.on = nil, false
	}
	for _, b := range []*songBank{&s.video, &s.tv} {
		b.on, b.tuning, b.song, b.failed = false, false, nil, nil
	}
	r.television.playing = nil
	f.src, f.on, f.failed, f.shown = nil, false, nil, ""
	f.test.on = false
	f.inside = insideFeed{made: f.inside.made}
	f.screen.on, f.screen.src = false, nil
	c.behind = nil
	r.switchOffQuiet(CameraSwitch)
	f.camera = false
	return k
}

// videoChannelTake puts what k has on at the knobs, with the same locks held.
func (r *Rack) videoChannelTake(k *videoChannelKept) {
	s, c, f := r.sound, &r.cam, &r.videoIn
	lists := f.lists
	if was := lists[f.from]; was != nil {
		was.at = s.video.at
	}
	mute, loop := s.video.mute, s.video.loop
	s.video, s.tv = k.video, k.tv
	s.video.mute, s.tv.mute, s.video.loop, s.tv.loop = mute, mute, loop, loop
	screen, test, inside := f.screen, f.test.made, f.inside.made
	*f = k.feed
	f.listed, f.shown = "", ""
	f.test.made, f.inside.made = max(test, f.test.made), max(inside, f.inside.made)
	f.screen.views, f.screen.asking, f.screen.why = screen.views, screen.asking, screen.why
	f.screen.shares = max(screen.shares, f.screen.shares)
	r.television.station, r.television.at, r.television.stale = k.station, k.stationAt, true
	on := k.camera != nil || f.camera
	f.camera = f.camera && k.camera == nil
	c.src, c.on, c.err = k.camera, k.camera != nil, nil
	for id, v := range k.stood {
		if i, ok := r.byID[id]; ok { // as they stood, with nothing started anew
			r.ctls[i].Value = v
			r.turn(&r.ctls[i])
		}
	}
	if i, ok := r.byID[CameraSwitch]; ok && on {
		r.ctls[i].Value = "1"
	}
}

// videoChannelsForget lets go of what the kept have. Called with r.mu held.
func (r *Rack) videoChannelsForget() {
	s, c := r.sound, &r.cam
	s.mu.Lock()
	defer s.mu.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, k := range r.videoChannels.kept {
		if k == nil {
			continue
		}
		k.video.stop()
		k.tv.stop()
		for _, src := range []videoin.Source{k.feed.src, k.feed.screen.src, k.camera} {
			if src != nil {
				src.Close() //nolint:errcheck,gosec // let go
			}
		}
	}
	s.videoKept, s.faces.banks = nil, [attractor.VideoChannels][]*songBank{}
	r.videoChannels = videoChannelRack{made: r.videoChannels.made}
}

// videoChannelsAdvance draws the models inside of the kept, and opens the picture of a
// video that began anew. Called with r.mu held, once a frame.
func (r *Rack) videoChannelsAdvance() {
	if !r.powered() {
		return
	}
	faces, color := r.videoChannelsShown(), r.videoChannelsColoring()
	for i, k := range r.videoChannels.kept {
		wanted := r.videoChannels.wanted[i] > float64(r.sound.now().UnixNano())/1e9-insideUnread
		revealed := r.reveal.on() && (i == r.reveal.first || i == r.reveal.second)
		if k == nil || !(faces && r.videoChannels.faces.Shown(i)) && k != color && !wanted && !revealed {
			continue
		}
		if t := &k.feed.test; t.on && t.shown == nil {
			t.advance(1, 1, 0)
		}
		if k.feed.inside.on {
			r.videoChannelInside(k, insideStage+2+i)
		}
		r.sound.mu.Lock()
		on, starts, name, at := k.video.pictureWanted()
		r.sound.mu.Unlock()
		r.cam.mu.Lock()
		if f := &k.feed; on && f.open != nil && !(f.on && f.starts == starts) {
			r.cam.pictureOpen(f, starts, name, at)
		}
		r.cam.mu.Unlock()
	}
}

// videoChannelInside draws the model of k as the one at the knobs is drawn.
func (r *Rack) videoChannelInside(k *videoChannelKept, stage int) {
	now := float64(r.sound.now().UnixNano()) / 1e9
	n := &k.feed.inside
	since := now - n.last
	if n.shown != nil && since < max(1./videoin.FPS, n.cost/insideShare) && !r.grid.offline {
		return
	}
	n.last, n.stage, n.thick = now, stage, r.insideThick()
	was, over, shared := r.videoIn.inside, r.cellOver, r.grid.hand.shared
	r.videoIn.inside = *n
	r.cellOver, r.grid.hand.shared = maps.Clone(over), maps.Clone(shared)
	if r.cellOver == nil {
		r.cellOver = map[string]float64{}
	}
	if r.grid.hand.shared == nil {
		r.grid.hand.shared = map[string]string{}
	}
	maps.Copy(r.cellOver, k.insideOver)
	maps.Copy(r.grid.hand.shared, k.stood)
	from := r.sound.now()
	f := r.videoIn.inside.draw(r, min(max(since, 1./60), 0.25))
	*n = r.videoIn.inside
	r.videoIn.inside, r.cellOver, r.grid.hand.shared = was, over, shared
	n.cost = r.sound.now().Sub(from).Seconds()
	if f != nil {
		n.made++
		f.Seq = insideSeqs + n.made
		n.shown = f
	}
}

// videoChannelsShown reports whether the faces of the Video Solids have a channel each.
func (r *Rack) videoChannelsShown() bool {
	return attractor.VideoChannelled(attractor.VideoCubeShows(r.model(), true, r.number))
}

// videoChannelPicture is the picture of channel at now, whatever is at the knobs, or nil
// for none. What is asked for is drawn on for as long as it is. Called with r.mu held.
func (r *Rack) videoChannelPicture(at int) *videoin.Frame {
	v := &r.videoChannels
	if at < 0 || at >= len(v.kept) {
		return nil
	}
	v.wanted[at] = float64(r.sound.now().UnixNano()) / 1e9
	if at == v.at {
		return r.camFrame()
	}
	k := v.kept[at]
	if k == nil {
		return nil
	}
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	r.cam.mu.Lock()
	defer r.cam.mu.Unlock()
	return k.frame()
}

// frame is the picture that k has now, or nil.
func (k *videoChannelKept) frame() *videoin.Frame {
	switch st := k.tv.station(); {
	case st != nil:
		return st.Frame()
	case k.feed.screen.on:
		return k.feed.screen.frame()
	case k.feed.test.on:
		return k.feed.test.frame()
	case k.feed.inside.on:
		return k.feed.inside.shown
	case k.feed.src != nil:
		return k.feed.src.Frame()
	case k.camera != nil:
		return k.camera.Frame()
	}
	return nil
}

// videoChannelsColored reports whether a channel's picture is on the model inside: by SRC,
// or by the Reveal module, which says itself of which. Called with r.mu held.
func (r *Rack) videoChannelsColored() bool {
	return attractor.SourcePictured(int(r.number("gradient-source"))) == rasterview.SourceCamera || r.reveal.on()
}

// videoChannelsColoring is the channel whose picture colors the model inside where SRC is
// on VIDEO, or nil. Called with r.mu held.
func (r *Rack) videoChannelsColoring() *videoChannelKept {
	v := &r.videoChannels
	at := attractor.VideoChannelNext(v.at, func(i int) bool { return v.kept[i] != nil })
	if r.revealInside() {
		at = r.reveal.first
	}
	if at < 0 || !r.videoIn.inside.on || !r.videoChannelsColored() {
		return nil
	}
	return v.kept[at]
}

// videoChannelColors is that picture, or nil.
func (r *Rack) videoChannelColors() *videoin.Frame {
	k := r.videoChannelsColoring()
	if k == nil {
		return nil
	}
	return r.videoChannelPicture(slices.Index(r.videoChannels.kept[:], k))
}

// videoChannelsSheet is the faces' pictures side by side, each on its part, live
// being the one at the knobs. Called with r.mu held.
func (r *Rack) videoChannelsSheet(live *videoin.Frame) *videoin.Frame {
	v, s := &r.videoChannels, r.sound
	frames := [attractor.VideoChannels]*videoin.Frame{}
	s.mu.Lock()
	r.cam.mu.Lock()
	for i, k := range v.kept {
		if k != nil {
			frames[i] = k.frame()
		}
	}
	r.cam.mu.Unlock()
	s.mu.Unlock()
	frames[v.at] = live
	solid := attractor.VideoSolidOf(r.number)
	layout := solid.Sheet()
	wide, high := layout.Columns*layout.Wide, layout.Rows*layout.High
	if v.sheet == nil || v.layout != layout || len(v.drawn) != layout.Columns*layout.Rows {
		v.sheet, v.layout, v.drawn = nil, layout, make([]videoChannelDrawn, layout.Columns*layout.Rows)
	}
	var next *videoin.Frame
	for i := range v.drawn {
		f := (*videoin.Frame)(nil)
		if i < min(solid.Faces(), len(v.faces.Channels)) {
			f = frames[v.faces.Channels[i]]
		}
		now := videoChannelDrawn{of: f}
		if f != nil {
			now.seq = f.Seq
		}
		if v.sheet != nil && now == v.drawn[i] {
			continue
		}
		if next == nil { // what was given out is another's
			next = &videoin.Frame{W: wide, H: high, Holes: solid.Free(), Pix: make([]byte, 4*wide*high)}
			if v.sheet != nil {
				copy(next.Pix, v.sheet.Pix)
			}
		}
		v.drawn[i] = now
		videoChannelPaint(next, f, layout.Tile(i, wide, high), solid.Free())
	}
	if next != nil {
		v.made++
		next.Seq = videoChannelSeqs + v.made
		v.sheet = next
	}
	return v.sheet
}

// videoChannelPaint draws the middle of f, or black for none, over part at of sheet. With
// whole set it is all of f within, and what is black of it is clear.
func videoChannelPaint(sheet, f *videoin.Frame, at image.Rectangle, whole bool) {
	wide, high := at.Dx(), at.Dy()
	scale, left, top := 0., 0., 0.
	if f != nil && f.W > 0 && f.H > 0 {
		across, down := float64(f.W)/float64(wide), float64(f.H)/float64(high)
		if scale = min(across, down); whole {
			scale = max(across, down)
		}
		left, top = (float64(f.W)-float64(wide)*scale)/2, (float64(f.H)-float64(high)*scale)/2
	}
	for y := range high {
		to := sheet.Pix[4*((at.Min.Y+y)*sheet.W+at.Min.X):][:4*wide]
		clear(to)
		row := math.Floor(top + (float64(y)+0.5)*scale)
		if scale > 0 && row >= 0 && int(row) < f.H {
			from := f.Pix[4*int(row)*f.W:][:4*f.W]
			for x := range wide {
				if column := math.Floor(left + (float64(x)+0.5)*scale); column >= 0 && int(column) < f.W {
					copy(to[4*x:4*x+3], from[4*int(column):])
				}
			}
		}
		for i := 0; i < len(to); i += 4 {
			if to[i+3] = 255; whole {
				to[i+3] = 2 * min(max(to[i], to[i+1], to[i+2]), 127)
			}
		}
	}
}
