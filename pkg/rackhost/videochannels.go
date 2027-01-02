package rackhost

import (
	"maps"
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
	at int // the one at the knobs, from 0
	// started is that they had something put on, or that a link said what.
	started bool
	kept    [attractor.VideoChannels]*videoChannelKept
	sheet   *videoin.Frame // the six side by side
	drawn   [attractor.VideoChannels]videoChannelDrawn
	made    uint64
}

// videoChannelDrawn is the frame that a face's part of the sheet is of.
type videoChannelDrawn struct {
	of  *videoin.Frame
	seq uint64
}

const (
	videoChannelSide = 512 // of a face's part, in pixels
	videoChannelSeqs = 1 << 43
)

// videoChannelKnobs are the controls that say what a channel has on.
var videoChannelKnobs = []string{
	videoBand, videoCountry, videoKind, videoTune,
	attractor.InsideModel, attractor.InsideSize, attractor.InsideFrame, attractor.InsideX, attractor.InsideY, attractor.InsideZ,
	attractor.InsidePosX, attractor.InsidePosY,
}

// videoChannelsFollow has the bay be of the channel that the Video Cube's knob stands
// at. Called with r.mu held, once a frame.
func (r *Rack) videoChannelsFollow() {
	v := &r.videoChannels
	if _, ok := r.byID[attractor.VideoCubeChannel]; !ok || r.model() != attractor.VideoCubeModel || !r.powered() {
		return
	}
	if !v.started && r.videoChannelsShown() {
		r.videoChannelsStart()
	}
	r.videoChannelTurnTo(int(r.knob(attractor.VideoCubeChannel)+0.5) - 1)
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

// videoChannelTurnTo has channel at be the one at the knobs, and reports whether it is.
// Called with r.mu held.
func (r *Rack) videoChannelTurnTo(at int) bool {
	v := &r.videoChannels
	if at == v.at || at < 0 || at >= len(v.kept) {
		return at == v.at
	}
	s, c := r.sound, &r.cam
	s.mu.Lock()
	defer s.mu.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if k := v.kept[at]; r.videoIn.opening() || k != nil && k.feed.opening() {
		return false // until it knows whose it is
	}
	v.kept[v.at] = r.videoChannelLeave()
	v.at = at
	if k := v.kept[at]; k != nil {
		v.kept[at] = nil
		r.videoChannelTake(k)
	}
	r.videoChannelsHeard()
	return true
}

// videoChannelPicture is the picture of channel at now, whether or not it is the one at the
// knobs, or nil. Called with r.mu held.
func (r *Rack) videoChannelPicture(at int) *videoin.Frame {
	v := &r.videoChannels
	if at == v.at {
		return r.camFrame()
	}
	if at < 0 || at >= len(v.kept) || v.kept[at] == nil {
		return nil
	}
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	r.cam.mu.Lock()
	defer r.cam.mu.Unlock()
	return v.kept[at].frame()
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

// linkChannelsSet is videoChannelsLinked for a link that may say nothing of them.
func (r *Rack) linkChannelsSet(text string) bool {
	if text == "" {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.videoChannelsLinked(text)
}

// videoChannelsLinked puts on what a link says. Called with r.mu held.
func (r *Rack) videoChannelsLinked(text string) bool {
	at, on, ok := attractor.VideoChannelsRead(text)
	i, has := r.byID[attractor.VideoCubeChannel]
	if !ok || !has {
		return false
	}
	r.ctls[i].Value = strconv.Itoa(at + 1)
	r.turn(&r.ctls[i])
	r.videoChannels.at, r.videoChannels.started = at, true
	if p, test := attractor.VideoChannelPattern(on[at]); test {
		_ = r.set(videoBand, videodeck.BandTest)     //nolint:errcheck // one of its positions
		_ = r.set(videoTune, strconv.Itoa(int(p)+1)) //nolint:errcheck // as above
	}
	r.videoChannelsFill(on)
	return true
}

// videoChannelsSay is what a link says of them, or "" where that is what they start with.
func (r *Rack) videoChannelsSay() string {
	if !r.videoChannelsShown() && r.videoChannelsColoring() == nil && !r.reveal.on() {
		return ""
	}
	v, on := &r.videoChannels, attractor.VideoChannelSources{}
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
	if v.at == 0 && on == attractor.VideoChannelsStart {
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
	s.videoKept, s.faces.banks = nil, [attractor.VideoCubeSides][]*songBank{}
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
		if k == nil || !faces && k != color && !(r.reveal.on() && (i == r.reveal.first || i == r.reveal.second)) {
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

// videoChannelsShown reports whether the faces of the Video Cube have a channel each.
func (r *Rack) videoChannelsShown() bool {
	return attractor.VideoCubeShows(r.model(), true, r.number) == attractor.VideoCubeChannels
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
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	r.cam.mu.Lock()
	defer r.cam.mu.Unlock()
	return k.frame()
}

// videoChannelsSheet is the six pictures side by side, each on its face's part, live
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
	var next *videoin.Frame
	for i, f := range frames {
		now := videoChannelDrawn{of: f}
		if f != nil {
			now.seq = f.Seq
		}
		if v.sheet != nil && now == v.drawn[i] {
			continue
		}
		if next == nil { // what was given out is another's
			next = &videoin.Frame{W: 3 * videoChannelSide, H: 2 * videoChannelSide}
			next.Pix = make([]byte, 4*next.W*next.H)
			if v.sheet != nil {
				copy(next.Pix, v.sheet.Pix)
			}
		}
		v.drawn[i] = now
		column, row := attractor.VideoCubeTile(i)
		videoChannelPaint(next, f, column*videoChannelSide, row*videoChannelSide)
	}
	if next != nil {
		v.made++
		next.Seq = videoChannelSeqs + v.made
		v.sheet = next
	}
	return v.sheet
}

// videoChannelPaint draws the middle of f, or black for none, in the part of sheet from
// x and y on: a face is a square.
func videoChannelPaint(sheet, f *videoin.Frame, x, y int) {
	side := 0
	if f != nil {
		side = min(f.W, f.H)
	}
	for row := range videoChannelSide {
		to := sheet.Pix[4*((y+row)*sheet.W+x):][:4*videoChannelSide]
		if side == 0 {
			clear(to)
		} else {
			from := f.Pix[4*(((f.H-side)/2+(2*row+1)*side/(2*videoChannelSide))*f.W+(f.W-side)/2):]
			for column := range videoChannelSide {
				copy(to[4*column:4*column+3], from[4*((2*column+1)*side/(2*videoChannelSide)):])
			}
		}
		for i := 3; i < len(to); i += 4 {
			to[i] = 255
		}
	}
}
