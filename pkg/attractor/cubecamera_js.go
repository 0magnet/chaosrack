//go:build js && wasm && !canvasonly

package attractor

// The page's half of the camera at the Video Solids (modulecubecamera.go).

type cubeCameraRack struct {
	CubeCamera
	at     map[string]*float64
	rates  [3]float64
	screen string
	hand   InsideHand
	held   bool
}

var cubeCamera = cubeCameraRack{screen: cubeCameraRoom, at: map[string]*float64{
	CubeCameraX: new(float64), CubeCameraY: new(float64), CubeCameraZ: new(float64),
}}

func (c *cubeCameraRack) page() modulePage {
	out := modulePage{turned: map[string]func(float64){}, picked: map[string]func(string){
		CubeCameraScreen: func(v string) { c.screen = v },
	}}
	for id, at := range c.at {
		out.turned[id] = func(v float64) { *at = v }
	}
	for i, id := range CubeCameraRates {
		out.turned[id] = func(v float64) { c.rates[i] = v }
	}
	return out
}

// knob is where a knob of the module's stands, or one of the Video Solids'.
func (c *cubeCameraRack) knob(id string) float64 {
	if at := c.at[id]; at != nil {
		return *at
	}
	return videoCubeKnob(id)
}

func (c *cubeCameraRack) set(deg [3]float64) {
	for i, id := range CubeCameraAngles {
		setParamSlider(id, deg[i])
	}
}

// outer is where the picture on the faces is right from.
func (c *cubeCameraRack) outer() Turn {
	return c.Turn(run.selectedMode, c.knob, viewTurn(), c.set)
}

// seen is how the scene has the cube, where that is as the camera has it.
func (c *cubeCameraRack) seen() (Turn, bool) {
	return c.Seen(run.selectedMode, insides.on, c.screen, c.knob)
}

// turn has it go on by its speeds.
func (c *cubeCameraRack) turn(seconds float64) {
	if c.stands && cubeCameraFilms(run.selectedMode, c.knob) {
		anglesAdvance(CubeCameraAngles, c.rates, seconds, func(id string, v float64) { *c.at[id] = v })
	}
}

// handBegin starts a drag of the camera, where the scene is what it sees.
func (c *cubeCameraRack) handBegin(x, y float64) bool {
	if _, c.held = c.seen(); c.held {
		sx, sy, w, h := handAt(x, y)
		c.hand.Begin(CubeCameraView(c.knob), sx, sy, w, h)
	}
	return c.held
}

func (c *cubeCameraRack) handMove(x, y float64) bool {
	if _, seen := c.seen(); !seen || !c.held {
		return false
	}
	sx, sy, _, _ := handAt(x, y)
	c.set(c.hand.Turned(CubeCameraView(c.knob), run.selectedMode, turnIdentity, sx, sy))
	return true
}
