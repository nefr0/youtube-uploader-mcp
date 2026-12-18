package tool

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/anwerj/youtube-uploader-mcp/core"
	"github.com/mark3labs/mcp-go/mcp"
)

type CreatePlaylistTool struct {
	Core *core.Core
}

func (t *CreatePlaylistTool) Name() string {
	return "create_playlist"
}

func (t *CreatePlaylistTool) Define(context.Context) mcp.Tool {
	return mcp.NewTool(t.Name(),
		mcp.WithDescription("Create a YouTube playlist on a channel and return its playlist_id. "+
			"Use update_video with playlist_id to add videos to it."),
		mcp.WithString("channel_id",
			mcp.Required(),
			mcp.Description("Channel ID that will own the playlist"),
		),
		mcp.WithString("title",
			mcp.Required(),
			mcp.Description("Playlist title (max 150 characters)"),
		),
		mcp.WithString("description",
			mcp.Description("Optional playlist description"),
		),
		mcp.WithString("privacy_status",
			mcp.Description("Playlist privacy: public, unlisted or private. Default private."),
			mcp.Enum("public", "unlisted", "private"),
		),
	)
}

type CreatePlaylistResult struct {
	PlaylistID string `json:"playlist_id"`
}

func (t *CreatePlaylistTool) Handle(
	ctx context.Context,
	request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	channelID := request.GetString("channel_id", "")
	title := request.GetString("title", "")
	if channelID == "" || title == "" {
		return mcp.NewToolResultError("channel_id and title are required"), nil
	}
	description := request.GetString("description", "")
	privacy := request.GetString("privacy_status", "private")
	switch privacy {
	case "public", "unlisted", "private":
	default:
		return mcp.NewToolResultError(fmt.Sprintf("privacy_status must be public, unlisted or private, got %q", privacy)), nil
	}

	channel, err := t.Core.GetChannelByID(channelID)
	if err != nil {
		return mcp.NewToolResultError("Failed to load token: " + err.Error()), nil
	}
	if channel == nil || channel.Token == nil {
		return mcp.NewToolResultError("channel or token is nil, please authenticate first"), nil
	}
	if channel.Token.Expiry.IsZero() || channel.Token.AccessToken == "" || channel.Token.RefreshToken == "" {
		return mcp.NewToolResultError("channel token is expired or malformed, please authenticate again"), nil
	}

	now := time.Now().In(channel.Token.Expiry.Location())
	if channel.Token.Expiry.Before(now.Add(2 * time.Minute)) {
		newToken, err := t.Core.RefreshAccessToken(channel.Token)
		if err != nil {
			return mcp.NewToolResultError("token was expiring, failed to refresh: " + err.Error()), nil
		}
		channel.Token = newToken
		if err := t.Core.SaveChannel(channel); err != nil {
			return mcp.NewToolResultError("token was expiring, failed to save refreshed token: " + err.Error()), nil
		}
	}

	playlistID, err := t.Core.CreatePlaylist(ctx, title, description, privacy, channel.Token)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	bytes, err := json.Marshal(CreatePlaylistResult{PlaylistID: playlistID})
	if err != nil {
		return mcp.NewToolResultError("Failed to marshal result: " + err.Error()), nil
	}
	return mcp.NewToolResultText(string(bytes)), nil
}
