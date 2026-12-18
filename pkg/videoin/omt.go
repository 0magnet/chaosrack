//go:build !js || canvasonly

package videoin

import (
	"context"
	"fmt"
	"image"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/omt"
)

// OMTPrefix starts a camera that is an Open Media Transport source:
// omt:HOST:PORT, omt:omt://HOST:PORT, or omt:MACHINE (Name) found by DNS-SD.
const OMTPrefix = "omt:"

// omtFindWait is how long a source named by its full name is looked for.
const omtFindWait = 5 * time.Second

// omtCamera takes an OMT source's video as the camera.
type omtCamera struct {
	latest
	r      *omt.Receiver
	browse *omt.Browser
	cancel context.CancelFunc
	done   chan struct{}
}

func omtOpen(address string) (Source, error) {
	c := &omtCamera{done: make(chan struct{})}
	cfg := omt.ReceiverConfig{Address: address, Types: omt.FrameVideo, Format: omt.CodecBGRA}
	if _, _, ok := omt.AddressSplit(address); ok {
		b, err := omt.Browse()
		if err != nil {
			return nil, err
		}
		c.browse, cfg.Browser = b, b
	}
	ctx, cancel := context.WithTimeout(context.Background(), omtFindWait)
	r, err := omt.ReceiverDial(ctx, cfg)
	cancel()
	if err != nil {
		c.browseClose()
		return nil, fmt.Errorf("omt %s: %w", address, err)
	}
	c.r = r
	ctx, c.cancel = context.WithCancel(context.Background())
	go c.run(ctx)
	return c, nil
}

func (c *omtCamera) run(ctx context.Context) {
	defer close(c.done)
	for {
		v, err := c.r.VideoReceive(ctx)
		if err != nil {
			if ctx.Err() == nil {
				c.fail(err)
			}
			return
		}
		// BGRA to RGBA in place, then scaled to the camera's size.
		for i := 0; i+3 < len(v.Data); i += 4 {
			v.Data[i], v.Data[i+2] = v.Data[i+2], v.Data[i]
		}
		m := &image.RGBA{Pix: v.Data, Stride: v.Stride, Rect: image.Rect(0, 0, v.Width, v.Height)}
		w, h := FitSize(v.Width, v.Height)
		c.put(Scaled(m, w, h))
	}
}

func (c *omtCamera) browseClose() {
	if c.browse != nil {
		c.browse.Close()
	}
}

func (c *omtCamera) Close() error {
	c.cancel()
	c.r.Close()
	<-c.done
	c.browseClose()
	return nil
}

// omtSpec reports whether spec names an OMT source, and its address.
func omtSpec(spec string) (string, bool) {
	a, ok := strings.CutPrefix(spec, OMTPrefix)
	return a, ok && a != ""
}
