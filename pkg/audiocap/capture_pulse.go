//go:build !js && !windows && !darwin

package audiocap

import (
	"fmt"
	"log"

	"github.com/jfreymuth/pulse"
)

// start is Start for PulseAudio or PipeWire, on o with its defaults set.
func (o Options) start(write func([]float32) error) (func(), error) {
	client, err := pulse.NewClient()
	if err != nil {
		return nil, fmt.Errorf("pulse.NewClient: %w (is PulseAudio/PipeWire running?)", err)
	}

	opts, err := o.recordOptions(client)
	if err != nil {
		client.Close()
		return nil, err
	}

	stream, err := client.NewRecord(pulse.Float32Writer(func(p []float32) (int, error) {
		if len(p) == 0 {
			return 0, nil
		}
		if err := write(p); err != nil {
			return 0, err // closed connection — unwinds the record stream
		}
		return len(p), nil
	}), opts...)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("NewRecord: %w", err)
	}
	stream.Start()
	return func() {
		stream.Stop()
		client.Close()
	}, nil
}

// sources is what a sound server answers about its outputs and inputs, as
// *pulse.Client does.
type sources interface {
	DefaultSink() (*pulse.Sink, error)
	SourceByID(name string) (*pulse.Source, error)
}

// recordOptions is how o is recorded from s: from the source asked for or an
// error, never from another, which could be the microphone.
func (o Options) recordOptions(s sources) ([]pulse.RecordOption, error) {
	opts := []pulse.RecordOption{pulse.RecordSampleRate(o.SampleRate)}
	if o.Channels == 2 {
		// Interleaved L,R,L,R… — pulse writes the stream as it is recorded, and
		// the reader de-interleaves. Nothing here mixes: what the display makes
		// of two channels is the display's decision, not the capture's.
		opts = append(opts, pulse.RecordStereo)
	}
	if o.Latency > 0 {
		opts = append(opts, pulse.RecordLatency(o.Latency))
	}
	switch o.Source {
	case "", "default":
	case "monitor":
		sink, err := s.DefaultSink()
		if err != nil {
			return nil, fmt.Errorf("no monitor of what is playing: %w", err)
		}
		opts = append(opts, pulse.RecordMonitor(sink))
		log.Printf("audiocap: capturing monitor of default sink %s", sink.ID())
	default:
		src, err := s.SourceByID(o.Source)
		if err != nil {
			return nil, fmt.Errorf("source %q: %w", o.Source, err)
		}
		opts = append(opts, pulse.RecordSource(src))
		log.Printf("audiocap: capturing source %s", src.ID())
	}
	return opts, nil
}
