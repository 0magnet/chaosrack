//go:build !js

package server

import (
	"context"
	"errors"
	"net"

	"github.com/0magnet/chaosrack/pkg/chatcontrol"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackmcp"
	"github.com/0magnet/chaosrack/pkg/twitchchat"
)

// broadcastChatStart reads --twitch-chat's channel while ctx lasts, keeps it
// for the MCP tool chat_read, and with --chat-config lets it move the page
// newest linked to hub as the file allows.
func broadcastChatStart(ctx context.Context, hub *racklink.Hub) error {
	if !broadcastOn || streamFlags.twitchChat == "" {
		return nil
	}
	cfg := chatcontrol.ReadOnly()
	if streamFlags.chatConfig != "" {
		var err error
		if cfg, err = chatcontrol.ConfigRead(streamFlags.chatConfig); err != nil {
			return err
		}
	}
	if hub == nil {
		return errors.New("--twitch-chat plays the page over the rack link, which --rack-link=false turns off")
	}
	a, b := net.Pipe()
	go hub.ServeTerminal(racklink.LineConn(a))
	cl := racklink.NewClient(racklink.LineConn(b), "in-process")
	context.AfterFunc(ctx, func() { _ = cl.Close() }) //nolint:errcheck // on the way out
	ctl, err := chatcontrol.New(cfg, cl, logStderr)
	if err != nil {
		return err
	}
	rackmcp.ChatFeed = ctl
	go ctl.Run(ctx)                                                                                                       //nolint:errcheck // ends with ctx
	go twitchchat.Reader{Channel: streamFlags.twitchChat, URL: streamFlags.chatServer, Log: logStderr}.Run(ctx, ctl.Hear) //nolint:errcheck // ends with ctx
	return nil
}
