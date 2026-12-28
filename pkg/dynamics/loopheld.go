package dynamics

// LoopHeld is the loop that mode's HOLD and LOOP ask for at its constants as
// they are, whether the flow is on it yet or not. Without one, state says why:
// HoldSeeking is one still being looked for, so ask again.
func LoopHeld(mode string) (l *Loop, state HoldState) {
	switch {
	case HoldRefusal(mode) != "":
		return nil, HoldRefused
	case HoldAsked(mode) == 0:
		return nil, HoldOff
	}
	if s := steerFor(mode, false); s != nil {
		return s.loop, HoldHeld
	}
	if steerLost(mode) {
		return nil, HoldLost
	}
	return nil, HoldSeeking
}
