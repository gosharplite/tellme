package steps

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

// Round 099 (ADR 0069; tasks.md T007): decoders over the fake provider's recorded
// request bodies for the video Thens in chat/dsl.md `## Then (round 099)`.

// recordedMedia is one media part the fake provider recorded, on either wire.
type recordedMedia struct {
	mime string
	data []byte
	// part is the wire part type that carried it: `image_url` / `video_url`
	// (OpenAI-compatible) or `inlineData` (Vertex).
	part string
}

// recordedMediaParts returns every media part in a recorded body, IN ORDER, on
// either wire: the OpenAI-compatible `image_url` / `video_url` data-URI parts and
// the Vertex `inlineData` blobs (with their own `mimeType`).
func recordedMediaParts(body string) []recordedMedia {
	var out []recordedMedia
	var oai struct {
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if json.Unmarshal([]byte(body), &oai) == nil {
		for _, m := range oai.Messages {
			var parts []struct {
				Type     string `json:"type"`
				ImageURL struct {
					URL string `json:"url"`
				} `json:"image_url"`
				VideoURL struct {
					URL string `json:"url"`
				} `json:"video_url"`
			}
			if json.Unmarshal(m.Content, &parts) != nil {
				continue
			}
			for _, p := range parts {
				uri := ""
				switch p.Type {
				case "image_url":
					uri = p.ImageURL.URL
				case "video_url":
					uri = p.VideoURL.URL
				}
				if img, ok := decodeDataURI(uri); ok {
					out = append(out, recordedMedia{mime: img.mime, data: img.data, part: p.Type})
				}
			}
		}
	}
	var vertex struct {
		Contents []struct {
			Parts []struct {
				InlineData *struct {
					MIMEType string `json:"mimeType"`
					Data     string `json:"data"`
				} `json:"inlineData"`
			} `json:"parts"`
		} `json:"contents"`
	}
	if json.Unmarshal([]byte(body), &vertex) == nil {
		for _, c := range vertex.Contents {
			for _, p := range c.Parts {
				if p.InlineData == nil {
					continue
				}
				// A part whose data does not decode is still a media part (data nil),
				// so "carried no video" cannot pass on a malformed video/* blob
				// (PR #213 review).
				data, _ := base64.StdEncoding.DecodeString(p.InlineData.Data)
				out = append(out, recordedMedia{mime: p.InlineData.MIMEType, data: data, part: "inlineData"})
			}
		}
	}
	return out
}

// recordedVideos returns the recorded body's VIDEO parts only: an OpenAI-compatible
// `video_url` part, or a Vertex `inlineData` part whose `mimeType` starts with
// `video/`. An `image_url` part is never a video, whatever its data URI says.
func recordedVideos(body string) []recordedMedia {
	var out []recordedMedia
	for _, m := range recordedMediaParts(body) {
		switch {
		case m.part == "video_url":
			out = append(out, m)
		case m.part == "inlineData" && strings.HasPrefix(m.mime, "video/"):
			out = append(out, m)
		}
	}
	return out
}

// videoFollowUpBody returns the FOLLOW-UP request — the first recorded request
// whose conversation already holds a `read_video` call (so it carries that call's
// result and media) — or "" when none was recorded.
func videoFollowUpBody(sc *scenarioContext) string {
	f := sc.onlyFake()
	if f == nil {
		return ""
	}
	for i := 0; i < f.RequestCount(); i++ {
		if b := f.BodyAt(i); len(readVideoCallResults(b)) > 0 {
			return b
		}
	}
	return ""
}

// readVideoToolResult returns the FIRST `read_video` result in body (see
// readVideoCallResults for the binding).
func readVideoToolResult(body string) (string, bool) {
	results := readVideoCallResults(body)
	if len(results) == 0 {
		return "", false
	}
	return results[0], true
}

// readVideoCallResults returns the `read_video` results in body, in CALL ORDER,
// bound structurally — never by scanning message text (the ADR 0032 F-062-5a
// binding):
//   - OpenAI-compatible: each assistant `tool_calls` entry named read_video, then
//     the `tool` message whose tool_call_id equals that call's id;
//   - Vertex: the n-th `functionCall` named read_video pairs with the n-th
//     `functionResponse` named read_video (the name plus its position in call
//     order — the name alone is ambiguous once a step makes two read_video calls).
func readVideoCallResults(body string) []string {
	if results, ok := oaiReadVideoResults(body); ok {
		return results
	}
	return vertexReadVideoResults(body)
}

// oaiReadVideoResults binds each assistant `tool_calls` entry named read_video
// to the `tool` message carrying its tool_call_id; ok is false when body is not
// an OpenAI-compatible request (no `messages`).
func oaiReadVideoResults(body string) ([]string, bool) {
	var req struct {
		Messages []struct {
			Role       string          `json:"role"`
			Content    json.RawMessage `json:"content"`
			ToolCallID string          `json:"tool_call_id"`
			ToolCalls  []struct {
				ID       string `json:"id"`
				Function struct {
					Name string `json:"name"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"messages"`
	}
	if json.Unmarshal([]byte(body), &req) != nil || len(req.Messages) == 0 {
		return nil, false
	}
	byID := map[string]string{}
	for _, r := range req.Messages {
		if r.Role != "tool" {
			continue
		}
		var s string
		if json.Unmarshal(r.Content, &s) != nil {
			s = string(r.Content)
		}
		byID[r.ToolCallID] = s
	}
	var out []string
	for _, m := range req.Messages {
		for _, tc := range m.ToolCalls {
			if r, found := byID[tc.ID]; tc.Function.Name == readVideoName && found {
				out = append(out, r)
			}
		}
	}
	return out, true
}

// vertexReadVideoResults pairs the n-th `functionCall` named read_video with the
// n-th `functionResponse` named read_video (name + position in call order).
func vertexReadVideoResults(body string) []string {
	var vertex struct {
		Contents []struct {
			Parts []struct {
				FunctionCall *struct {
					Name string `json:"name"`
				} `json:"functionCall"`
				FunctionResponse *struct {
					Name     string `json:"name"`
					Response struct {
						Content string `json:"content"`
					} `json:"response"`
				} `json:"functionResponse"`
			} `json:"parts"`
		} `json:"contents"`
	}
	if json.Unmarshal([]byte(body), &vertex) != nil {
		return nil
	}
	calls := 0
	var responses []string
	for _, c := range vertex.Contents {
		for _, p := range c.Parts {
			if p.FunctionCall != nil && p.FunctionCall.Name == readVideoName {
				calls++
			}
			if p.FunctionResponse != nil && p.FunctionResponse.Name == readVideoName {
				responses = append(responses, p.FunctionResponse.Response.Content)
			}
		}
	}
	if len(responses) > calls {
		responses = responses[:calls]
	}
	return responses
}

// readVideoName is the wire tool name the video Thens bind on.
const readVideoName = "read_video"
