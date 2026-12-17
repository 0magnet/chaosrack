package racklink

import (
	"encoding/json"
	"fmt"
)

// OpReactions reads what the person watching the page thought of what an
// agent played: the reaction strip's 👍, 👎, "more of this" and notes
// (pkg/rackmcp's reactions_read).
const OpReactions = "reactions"

// Reaction is one press of the reaction strip: when, on the page's audio
// clock (or -1 before the page had audio) and by the wall clock in
// milliseconds since 1970, which button (up, down, more or note) and the
// note written with it.
type Reaction struct {
	At   float64 `json:"at"`
	Wall int64   `json:"wall"`
	Kind string  `json:"kind"`
	Note string  `json:"note,omitempty"`
}

// Reactions is what OpReactions answers: the audio clock now, and the
// reactions since the time asked.
type Reactions struct {
	Now       float64    `json:"now"`
	Reactions []Reaction `json:"reactions"`
}

// PageReactor is what a page with a reaction strip offers. A page built
// before it answers "no operation".
type PageReactor interface {
	Reactions(since float64) (Reactions, error)
}

type reactionsArgs struct {
	Since float64 `json:"since"`
}

// agentOps are the calls only an agent makes, by which a page knows one is
// playing it (AgentCall).
var agentOps = map[string]bool{
	OpMeasures: true, OpModelControl: true, OpLinkLoad: true, OpRecordStart: true, OpRecordStop: true,
	OpNotesPlay: true, OpNotesStop: true, OpMIDIPlay: true, OpMIDIStop: true, OpDrumHit: true,
	OpObserveStart: true, OpObserveClock: true, OpObserveFrame: true, OpObserveStop: true, OpObserveTap: true, OpFrameProbeStart: true, OpFrameProbeStop: true, OpReactions: true,
	OpSceneRun: true, OpSceneStop: true,
}

// AgentCall reports whether the request req is a call only an agent makes,
// as opposed to a terminal panel's.
func AgentCall(req []byte) bool {
	var r struct {
		Op string `json:"op"`
	}
	return json.Unmarshal(req, &r) == nil && agentOps[r.Op]
}

// answerReactor answers OpReactions, and reports false for any other op.
func answerReactor(rack PageRack, r Request) (json.RawMessage, bool, error) {
	if r.Op != OpReactions {
		return nil, false, nil
	}
	p, ok := rack.(PageReactor)
	if !ok {
		return nil, true, fmt.Errorf("racklink: no operation %q", r.Op)
	}
	var a reactionsArgs
	if len(r.Args) > 0 {
		if err := json.Unmarshal(r.Args, &a); err != nil {
			return nil, true, err
		}
	}
	rs, err := p.Reactions(a.Since)
	if err != nil {
		return nil, true, err
	}
	if rs.Reactions == nil {
		rs.Reactions = []Reaction{}
	}
	b, err := json.Marshal(rs)
	return b, true, err
}

// Reactions are the page's reactions at or after audio clock time since,
// and its clock now.
func (cl *Client) Reactions(since float64) (Reactions, error) {
	var rs Reactions
	err := cl.play(OpReactions, reactionsArgs{Since: since}, &rs)
	return rs, err
}
