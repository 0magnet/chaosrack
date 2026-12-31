//go:build !js

package ansi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// httpClientTimeout is the timeout used for fetching remote images. It is
	// kept low because fetching happens synchronously while rendering.
	httpClientTimeout = 10 * time.Second

	// maxRemoteImageBytes is the maximum size of a remote image download.
	// Larger downloads are rejected, so a huge image cannot exhaust memory
	// or block rendering for minutes, and neither can a server that lies
	// about its content type.
	maxRemoteImageBytes = 32 << 20 // 32 MiB
)

var httpClient = &http.Client{
	Timeout: httpClientTimeout,
}

func downloadImage(url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("glamour: error creating request: %w", err)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("glamour: error fetching image: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("glamour: unexpected status code %d fetching image", resp.StatusCode)
	}
	if resp.ContentLength > maxRemoteImageBytes {
		return nil, fmt.Errorf("glamour: remote image is too large (%d bytes, limit is %d)", resp.ContentLength, maxRemoteImageBytes)
	}

	// Read the body into a buffer so we can inspect the content type.
	// The limit keeps a huge image, or a server that never stops
	// sending, from exhausting memory.
	buf, err := io.ReadAll(io.LimitReader(resp.Body, maxRemoteImageBytes+1))
	if err != nil {
		return nil, fmt.Errorf("glamour: error reading image body: %w", err)
	}
	if len(buf) > maxRemoteImageBytes {
		return nil, fmt.Errorf("glamour: remote image exceeds %d bytes", maxRemoteImageBytes)
	}

	return buf, nil
}
