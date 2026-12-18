package rackmcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/chatcontrol"
)

// ChatSource is a stream's chat as chat_read reads it: a
// *chatcontrol.Controller is one.
type ChatSource interface {
	Feed(since int64, limit int) chatcontrol.Feed
}

// ChatFeed is the chat of the stream this server plays on, set by chaosrack
// stream --twitch-chat; nil where no chat is read.
var ChatFeed ChatSource

// ChatReadArgs is chat_read's input.
type ChatReadArgs struct {
	Since int64 `json:"since,omitempty" jsonschema:"only what came after this seq, the seq of the last chat_read; everything kept unless given"`
	Limit int   `json:"limit,omitempty" jsonschema:"the newest this many chat lines and commands; 50 unless given"`
}

// chatReadLimit is chat_read's limit when none is given.
const chatReadLimit = 50

func chatTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "chat_read", Description: "Read the stream's Twitch chat: the recent lines (user, text, bits), the chat commands and what came of each " +
		"(set, voted, or why refused), the votes still open with where they lean, the last change chat made, and the controls chat may move. " +
		"Pass the answer's seq as since to read only what is new. Only on chaosrack stream with --twitch-chat."}, chatRead)
}

func chatRead(_ context.Context, _ *mcp.CallToolRequest, a ChatReadArgs) (*mcp.CallToolResult, chatcontrol.Feed, error) {
	if ChatFeed == nil {
		return nil, chatcontrol.Feed{}, chatcontrol.ErrNoChat
	}
	limit := a.Limit
	if limit <= 0 {
		limit = chatReadLimit
	}
	return nil, ChatFeed.Feed(a.Since, limit), nil
}
