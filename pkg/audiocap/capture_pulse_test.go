//go:build !js && !windows && !darwin

package audiocap

import (
	"errors"
	"strings"
	"testing"

	"github.com/jfreymuth/pulse"
)

// sourcesNone is a sound server with no output and no source.
type sourcesNone struct{}

func (sourcesNone) DefaultSink() (*pulse.Sink, error) { return nil, errors.New("no such entity") }
func (sourcesNone) SourceByID(string) (*pulse.Source, error) {
	return nil, errors.New("no such entity")
}

// A source that is not there is an error that says which, never a recording
// of the default input, which is usually the microphone.
func TestAMissingSourceIsAnError(t *testing.T) {
	for source, want := range map[string]string{"monitor": "monitor", "fvf_in.monitor": `"fvf_in.monitor"`} {
		opts, err := Options{Source: source}.withDefaults().recordOptions(sourcesNone{})
		if err == nil || !strings.Contains(err.Error(), want) || opts != nil {
			t.Errorf("%s: %d options, error %v; want an error naming it", source, len(opts), err)
		}
	}
	if _, err := (Options{Source: "default"}).withDefaults().recordOptions(sourcesNone{}); err != nil {
		t.Errorf("the default input: %v", err)
	}
}
