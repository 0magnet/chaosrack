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
	if opt, desc, err := o.sourceOption(client); err != nil {
		log.Printf("audiocap: source %q: %v — falling back to default source", o.Source, err)
	} else if opt != nil {
		opts = append(opts, opt)
		log.Printf("audiocap: capturing %s", desc)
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

func (o Options) sourceOption(client *pulse.Client) (pulse.RecordOption, string, error) {
	switch o.Source {
	case "", "default":
		return nil, "", nil
	case "monitor":
		sink, err := client.DefaultSink()
		if err != nil {
			return nil, "", err
		}
		return pulse.RecordMonitor(sink), "monitor of default sink " + sink.ID(), nil
	default:
		src, err := client.SourceByID(o.Source)
		if err != nil {
			return nil, "", err
		}
		return pulse.RecordSource(src), "source " + src.ID(), nil
	}
}
