package rackmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CallOnce calls one tool of a server that serve runs, for a shell with no MCP
// client: args is the tool's input as JSON, @FILE to read it from a file or -
// from in. The answer's text goes to out, and its pictures and sounds to files
// in dir named after the tool, each said on out.
func CallOnce(ctx context.Context, serve func(context.Context, mcp.Transport) error, tool, args, dir string, in io.Reader, out io.Writer) error {
	input, err := callInput(args, in)
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	st, ct := mcp.NewInMemoryTransports()
	served := make(chan error, 1)
	go func() {
		err := serve(ctx, st)
		stop() // a server that could not start has no one to answer
		served <- err
	}()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "chaosrack", Version: Version}, nil).Connect(ctx, ct, nil)
	if err != nil {
		stop()
		return errors.Join(<-served, err)
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: input})
	if err == nil {
		err = answerWrite(res, tool, dir, out)
	}
	_ = cs.Close() //nolint:errcheck // the answer is in
	stop()
	<-served //nolint:errcheck // ended by stop
	return err
}

func callInput(args string, in io.Reader) (map[string]any, error) {
	b := []byte(args)
	var err error
	switch {
	case args == "-":
		b, err = io.ReadAll(in)
	case strings.HasPrefix(args, "@"):
		b, err = os.ReadFile(args[1:])
	case args == "":
		b = []byte("{}")
	}
	if err != nil {
		return nil, err
	}
	var input map[string]any
	if err := json.Unmarshal(b, &input); err != nil {
		return nil, fmt.Errorf("the tool's input is not a JSON object: %w", err)
	}
	return input, nil
}

// answerWrite writes a tool's answer.
func answerWrite(res *mcp.CallToolResult, tool, dir string, out io.Writer) error {
	n := 0
	keep := func(b []byte, mime string) error {
		ext := ".bin"
		if _, kind, ok := strings.Cut(mime, "/"); ok {
			ext = "." + strings.TrimPrefix(kind, "x-")
		}
		n++
		file := filepath.Join(dir, fmt.Sprintf("%s-%d%s", tool, n, ext))
		if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // a directory for the user's pictures
			return err
		}
		if err := os.WriteFile(file, b, 0o644); err != nil { //nolint:gosec // a picture the user asked for
			return err
		}
		_, err := fmt.Fprintln(out, file)
		return err
	}
	var said []string
	for _, c := range res.Content {
		var err error
		switch c := c.(type) {
		case *mcp.ImageContent:
			err = keep(c.Data, c.MIMEType)
		case *mcp.EmbeddedResource:
			if c.Resource != nil && len(c.Resource.Blob) > 0 {
				err = keep(c.Resource.Blob, c.Resource.MIMEType)
			}
		case *mcp.TextContent:
			said = append(said, c.Text)
		}
		if err != nil {
			return err
		}
	}
	text := strings.Join(said, "\n")
	if res.IsError {
		return fmt.Errorf("%s: %s", tool, text)
	}
	_, err := fmt.Fprintln(out, text)
	return err
}
