package linedraw

// A beam's light, 1 as a trace is, reaches the shader as the dwell of a trail
// does, which goes to 1.8. Past 1 a light starts over at 2: from there a line
// is as bright as its color gets and turns whiter, as a spot does that is too
// bright for its phosphor.

// LightDwell is a light as the shader's dwell.
func LightDwell(light float32) float32 {
	if light <= 1 {
		return light
	}
	return 1 + light
}

// LightWhite is how much white a light adds to its line's color.
func LightWhite(light float32) float32 { return max(light-1, 0) * lightWhitens }

// lightWhitens is the white a light of 2 adds (FragmentShader has it too).
const lightWhitens = 0.6
