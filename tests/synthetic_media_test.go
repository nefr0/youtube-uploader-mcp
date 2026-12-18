package tests

import (
	"io"
	"mime"
	"mime/multipart"
	"net/http"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/therewardstore/httpmatter"
)

// uploadArgs returns upload_video arguments, plus any extra entries.
func uploadArgs(extra mcp.Params) mcp.Params {
	args := mcp.Params{
		"channel_id":  "mock-channel-id",
		"file_path":   "./data/videos/video_1.mp4",
		"description": "mock-description",
		"title":       "mock-title",
		"tags":        "mock-tag1",
		"category_id": "mock-category-id",
	}
	for key, val := range extra {
		args[key] = val
	}
	return args
}

func (s *YumSuite) runUpload(args mcp.Params) string {
	var captured string
	reqAssert := func(req *http.Request) int {
		_, params, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
		s.NoError(err)
		part, err := multipart.NewReader(req.Body, params["boundary"]).NextPart()
		s.NoError(err)
		raw, err := io.ReadAll(part)
		s.NoError(err)
		captured = string(raw)
		return 0
	}
	s.mock.Add("upload_video_request", "upload_video_response").Respond(
		httpmatter.RequestResponse(reqAssert))
	s.mock.Init()

	_, err := s.OnServer("default").
		WithMethod("tools/call").
		WithParams(mcp.Params{"name": "upload_video", "arguments": args}).
		ExpectSuccessText(s.Ctx())
	s.NoError(err)
	return captured
}

func (s *YumSuite) TestUploadVideoContainsSyntheticMediaTrue() {
	body := s.runUpload(uploadArgs(mcp.Params{"contains_synthetic_media": true}))
	s.JSONEq(`{
		"snippet": {"title": "mock-title", "description": "mock-description", "tags": ["mock-tag1"], "categoryId": "mock-category-id"},
		"status": {"privacyStatus": "private", "selfDeclaredMadeForKids": false, "containsSyntheticMedia": true}
	}`, body)
}

func (s *YumSuite) TestUploadVideoContainsSyntheticMediaFalse() {
	body := s.runUpload(uploadArgs(mcp.Params{"contains_synthetic_media": false}))
	s.Contains(body, `"containsSyntheticMedia":false`)
}

func (s *YumSuite) TestUploadVideoSyntheticOmittedByteIdentical() {
	body := s.runUpload(uploadArgs(nil))
	s.Equal(`{"snippet":{"categoryId":"mock-category-id","description":"mock-description","tags":["mock-tag1"],"title":"mock-title"},"status":{"privacyStatus":"private","selfDeclaredMadeForKids":false}}`+"\n", body)
}

func (s *YumSuite) TestUpdateVideoContainsSyntheticMedia() {
	assertReq := func(req *http.Request) int {
		s.Equal("PUT", req.Method)
		body, err := io.ReadAll(req.Body)
		s.NoError(err)
		s.JSONEq(`{
			"id": "video_id_12345",
			"status": {
				"privacyStatus": "private",
				"license": "creativeCommon",
				"embeddable": false,
				"publicStatsViewable": false,
				"selfDeclaredMadeForKids": false,
				"containsSyntheticMedia": true
			}
		}`, string(body))
		return 0
	}

	s.mock.Add("get_video_request", "get_video_response").Respond(nil)
	s.mock.Add("schedule_video_request", "schedule_video_response").Respond(
		httpmatter.RequestResponse(assertReq))
	s.mock.Init()

	text, err := s.OnServer("default").
		WithMethod("tools/call").
		WithParams(mcp.Params{
			"name": "update_video",
			"arguments": mcp.Params{
				"channel_id":               "mock-channel-id",
				"video_id":                 "video_id_12345",
				"contains_synthetic_media": true,
			},
		}).
		ExpectSuccessText(s.Ctx())
	s.NoError(err)
	s.Contains(text.Text, `"contains_synthetic_media_status":"success"`)
}
