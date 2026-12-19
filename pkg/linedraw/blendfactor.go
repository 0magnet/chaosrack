package linedraw

// BlendFactor is a factor of gl.blendFunc, by its GL enum.
type BlendFactor int

// The factors a scene's layer blends use.
const (
	BlendOne              BlendFactor = 1
	BlendOneMinusSrcAlpha BlendFactor = 0x0303
	BlendOneMinusDstColor BlendFactor = 0x0307
)
