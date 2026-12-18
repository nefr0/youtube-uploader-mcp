package tests

import (
	"io"
	"net/http"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/therewardstore/httpmatter"
)

func (s *YumSuite) TestCreatePlaylist() {
	reqAssert := func(req *http.Request) int {
		s.Equal("POST", req.Method)
		s.Contains(req.URL.String(), "youtube/v3/playlists")
		s.Equal("Bearer mock-access-token", req.Header.Get("Authorization"))

		b, err := io.ReadAll(req.Body)
		s.NoError(err)
		s.JSONEq(`{
			"snippet": {
				"title": "mock-playlist-title",
				"description": "mock-playlist-description"
			},
			"status": {
				"privacyStatus": "unlisted"
			}
		}`, string(b))
		return 0
	}

	s.mock.Add("create_playlist_request", "create_playlist_response").Respond(
		httpmatter.RequestResponse(reqAssert))
	s.mock.Init()

	text, err := s.OnServer("default").
		WithMethod("tools/call").
		WithParams(mcp.Params{
			"name": "create_playlist",
			"arguments": mcp.Params{
				"channel_id":     "mock-channel-id",
				"title":          "mock-playlist-title",
				"description":    "mock-playlist-description",
				"privacy_status": "unlisted",
			},
		}).
		ExpectSuccessText(s.Ctx())
	s.NoError(err)
	s.JSONEq(`{"playlist_id":"playlist_id_new_1"}`, text.Text)
}

func (s *YumSuite) TestCreatePlaylistRejectsBadPrivacy() {
	s.mock.Init()

	resp, err := s.OnServer("default").
		WithMethod("tools/call").
		WithParams(mcp.Params{
			"name": "create_playlist",
			"arguments": mcp.Params{
				"channel_id":     "mock-channel-id",
				"title":          "x",
				"privacy_status": "secret",
			},
		}).
		Send(s.Ctx())
	s.NoError(err)
	result, ok := resp.Result.(mcp.CallToolResult)
	s.True(ok)
	s.True(result.IsError)
}
