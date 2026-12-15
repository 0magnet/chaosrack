package rackhost

import (
	"errors"
	"sync"
)

// micSwitch is the Mixer's MIC switch: on, the capture records the
// microphone, as the page's getUserMedia does; off, what the machine plays.
const micSwitch = "mixer-mic"

// captureMic is the capture's source while MIC is on (hostCapture).
const captureMic = "mic"

// micState is MIC: on, asking for the permission to record, and why it went
// back off.
type micState struct {
	on, asking bool
	err        error
}

// micPermissionAsk asks the user for the microphone and answers done, for a
// front end that must (MicPermissionAskSet); nil records with no asking.
var (
	micPermissionMu  sync.Mutex
	micPermissionAsk func(done func(granted bool))
)

// MicPermissionAskSet is how a front end whose platform asks the user before
// an app records, as Android does, gives the rack its asking. ask calls done
// once with the answer, on any goroutine.
func MicPermissionAskSet(ask func(done func(granted bool))) {
	micPermissionMu.Lock()
	micPermissionAsk = ask
	micPermissionMu.Unlock()
}

// errMicRefused is MIC's error when the user does not let the app record.
var errMicRefused = errors.New("the microphone: permission refused; MIC asks again")

// micSet reads MIC: on, it asks for the permission where it must, and the
// capture opens again on the microphone. Called with r.mu and the sound's
// lock held.
func (r *Rack) micSet() {
	s := r.sound
	on := r.number(micSwitch) > 0.5
	if on == s.mic.on {
		return
	}
	s.mic = micState{on: on}
	s.capt.close()
	s.capt.err = nil
	micPermissionMu.Lock()
	ask := micPermissionAsk
	micPermissionMu.Unlock()
	if !on || ask == nil {
		return
	}
	s.mic.asking = true
	go ask(func(granted bool) { r.micAnswer(granted) })
}

// micAnswer takes the user's answer to MIC's asking: the microphone opens
// at the next look, or MIC goes back off and says why.
func (r *Rack) micAnswer(granted bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.mic.on || !s.mic.asking {
		return
	}
	s.mic.asking = false
	if !granted {
		s.mic = micState{err: errMicRefused}
		r.switchOffQuiet(micSwitch)
	}
	s.capt.close()
	s.capt.err = nil
}

// switchOffQuiet puts switch id off with none of what a hand setting it
// does: for the rack putting a switch back. Called with r.mu held.
func (r *Rack) switchOffQuiet(id string) {
	if i, ok := r.byID[id]; ok {
		r.ctls[i].Value = "0"
	}
}
