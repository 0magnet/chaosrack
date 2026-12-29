package effectchain

// The knobs and switches of the chain, by their places in Settings.Knobs. A
// switch is 1 or 0 there.
const (
	FilterOn = iota
	FilterKind
	FilterCutoff
	FilterResonance
	FilterRate
	FilterDepth

	PhaserOn
	PhaserRate
	PhaserDepth
	PhaserFeedback
	PhaserCenter
	PhaserWidth

	FlangerOn
	FlangerRate
	FlangerDepth
	FlangerFeedback
	FlangerTime
	FlangerWidth

	CrusherOn
	CrusherBits
	CrusherRate

	ShifterOn
	ShifterHertz
	ShifterFeedback

	StutterOn
	StutterTime
	StutterTimes

	ModelOn
	ModelDepth
	ModelSignals

	VocoderOn
	VocoderFormant
	VocoderResponse
	VocoderMix

	StringsOn
	StringsRing
	StringsTone

	PitchOn
	PitchTune
	PitchHarmony
	PitchHarmonySource // 0 has the harmony counted from the note PITCH gives, 1 from the sound

	FreezeOn
	FreezeEvery
	FreezeMix

	GrainsOn
	GrainsSize
	GrainsDensity
	GrainsSpray
	GrainsTune
	GrainsMix
	GrainsWidth

	TapeOn
	TapeWobble
	TapeRate
	TapeTime
	TapeStop
	TapeBackwards

	KnobCount
)

// ChordSize is how many notes of the held chord the chain is told.
const ChordSize = 6

// Settings is how the chain is set: its knobs, and the held chord in hertz,
// 0 for a place with no note.
type Settings struct {
	Knobs [KnobCount]float64
	Chord [ChordSize]float64
}

// Sides are the sounds the chain listens to beside the one it changes, each as
// long as that or empty: the model's x, y and z, and the Keys' left and right.
type Sides struct {
	Model [3][]float32
	Keys  [2][]float32
}
