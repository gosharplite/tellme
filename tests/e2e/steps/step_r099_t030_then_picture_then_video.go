package steps

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069 D9; tasks.md T030): `the step showed the picture "{image}"
// and then the video "{video}" together after the results` — chat/dsl.md
// `## Then (round 099)`. Family-aware: the recorded follow-up request carries ONE
// media turn after the round's tool results, holding the picture part and THEN
// the video part (call order), each decoding to its workspace file.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Then(`^the step showed the picture "([^"]*)" and then the video "([^"]*)" together after the results$`, t030ThenPictureThenVideoAfterResults)
	})
}

// t030Media is one media part of a single message / content entry, in order.
type t030Media struct {
	kind string // "image" or "video"
	data []byte
}

// t030ThenPictureThenVideoAfterResults (Must-check Authoritative State).
func t030ThenPictureThenVideoAfterResults(ctx context.Context, image, video string) error {
	sc := scenarioFrom(ctx)
	wantImage, err := os.ReadFile(filepath.Join(sc.workDir, filepath.FromSlash(image)))
	if err != nil {
		return err
	}
	wantVideo, err := os.ReadFile(filepath.Join(sc.workDir, filepath.FromSlash(video)))
	if err != nil {
		return err
	}
	body := videoFollowUpBody(sc)
	if body == "" {
		return fmt.Errorf("no recorded request holds a read_video result, so none can show the picture %q and the video %q", image, video)
	}
	var probe struct {
		Messages []json.RawMessage `json:"messages"`
		Contents []json.RawMessage `json:"contents"`
	}
	if err := json.Unmarshal([]byte(body), &probe); err != nil {
		return fmt.Errorf("decode the recorded request: %w", err)
	}
	switch {
	case len(probe.Messages) > 0:
		if f := sc.onlyFake(); f == nil || !toolExchangeChronologyOK(f) {
			return fmt.Errorf("the round's `tool` results are not contiguous (a non-`tool` message sits between them)")
		}
		return t030CheckOpenAI(body, image, video, wantImage, wantVideo)
	case len(probe.Contents) > 0:
		return t030CheckVertex(body, image, video, wantImage, wantVideo)
	default:
		return fmt.Errorf("the recorded request has neither `messages` nor `contents`: %s", body)
	}
}

// t030CheckMedia asserts that media is exactly [picture == wantImage, video ==
// wantVideo], in that order.
func t030CheckMedia(where string, media []t030Media, image, video string, wantImage, wantVideo []byte) error {
	if len(media) != 2 {
		return fmt.Errorf("%s carries %d media part(s), want exactly 2 (the picture %q then the video %q)", where, len(media), image, video)
	}
	if media[0].kind != "image" || !bytes.Equal(media[0].data, wantImage) {
		return fmt.Errorf("%s's first media part is a %s part that does not decode to the picture %q (want the picture first)", where, media[0].kind, image)
	}
	if media[1].kind != "video" || !bytes.Equal(media[1].data, wantVideo) {
		return fmt.Errorf("%s's second media part is a %s part that does not decode to the video %q (want the video after the picture)", where, media[1].kind, video)
	}
	return nil
}

// t030OpenAIMedia returns a message content's `image_url` / `video_url` data-URI
// parts in order (nil for a plain string content).
func t030OpenAIMedia(content json.RawMessage) []t030Media {
	var parts []struct {
		Type     string `json:"type"`
		ImageURL struct {
			URL string `json:"url"`
		} `json:"image_url"`
		VideoURL struct {
			URL string `json:"url"`
		} `json:"video_url"`
	}
	if json.Unmarshal(content, &parts) != nil {
		return nil
	}
	var out []t030Media
	for _, p := range parts {
		switch p.Type {
		case "image_url":
			m, _ := decodeDataURI(p.ImageURL.URL)
			out = append(out, t030Media{kind: "image", data: m.data})
		case "video_url":
			m, _ := decodeDataURI(p.VideoURL.URL)
			out = append(out, t030Media{kind: "video", data: m.data})
		}
	}
	return out
}

// t030CheckOpenAI: one `user` message directly after the last `tool` message of
// the round's contiguous tool block, holding the image_url then video_url parts;
// no other message in the request carries media.
func t030CheckOpenAI(body, image, video string, wantImage, wantVideo []byte) error {
	msgs, err := r083Messages(body)
	if err != nil {
		return err
	}
	lastTool := -1
	for i, m := range msgs {
		if m.Role == "tool" {
			lastTool = i
		}
	}
	if lastTool < 0 {
		return fmt.Errorf("the recorded request carries no tool results: %+v", msgs)
	}
	mediaIdx := lastTool + 1
	if mediaIdx >= len(msgs) {
		return fmt.Errorf("no media message follows the last tool result: %+v", msgs)
	}
	if msgs[mediaIdx].Role != "user" {
		return fmt.Errorf("the message after the last tool result is %q, want one user media message: %+v", msgs[mediaIdx].Role, msgs)
	}
	for i, m := range msgs {
		if i == mediaIdx {
			continue
		}
		if n := len(t030OpenAIMedia(m.Content)); n > 0 {
			return fmt.Errorf("message %d (%s) carries %d media part(s) outside the one media message after the results — the picture and the video must not be split or placed between the tool results: %+v", i, m.Role, n, msgs)
		}
	}
	return t030CheckMedia("the user message after the tool results", t030OpenAIMedia(msgs[mediaIdx].Content), image, video, wantImage, wantVideo)
}

// t030CheckVertex: one `user` contents entry directly after the batched
// `functionResponse` turn (which itself answers the preceding model
// `functionCall` turn and carries no media), holding an image/* inlineData part
// then a video/* inlineData part; no other entry carries inlineData.
// t030VertexReq is the slice of a Vertex request body T030 reads.
type t030VertexReq struct {
	Contents []struct {
		Role  string `json:"role"`
		Parts []struct {
			FunctionCall     json.RawMessage `json:"functionCall"`
			FunctionResponse json.RawMessage `json:"functionResponse"`
			InlineData       *struct {
				MIMEType string `json:"mimeType"`
				Data     string `json:"data"`
			} `json:"inlineData"`
		} `json:"parts"`
	} `json:"contents"`
}

func t030CheckVertex(body, image, video string, wantImage, wantVideo []byte) error {
	var req t030VertexReq
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		return fmt.Errorf("decode the recorded request: %w", err)
	}
	mediaIdx, err := t030VertexMediaTurn(req, body)
	if err != nil {
		return err
	}
	media, err := t030VertexMedia(req, mediaIdx, body)
	if err != nil {
		return err
	}
	return t030CheckMedia("the user media turn after the functionResponse turn", media, image, video, wantImage, wantVideo)
}

// t030VertexMediaTurn finds the last functionResponse turn, checks it batches the
// preceding call turn's results, and returns the index of the user media turn
// that must follow it.
func t030VertexMediaTurn(req t030VertexReq, body string) (int, error) {
	respTurn := -1
	for i, c := range req.Contents {
		for _, p := range c.Parts {
			if len(p.FunctionResponse) > 0 {
				respTurn = i
			}
		}
	}
	if respTurn < 0 {
		return 0, fmt.Errorf("the recorded request carries no functionResponse turn: %s", body)
	}
	if respTurn == 0 {
		return 0, fmt.Errorf("the functionResponse turn has no preceding functionCall turn: %s", body)
	}
	calls, responses := 0, 0
	for _, p := range req.Contents[respTurn-1].Parts {
		if len(p.FunctionCall) > 0 {
			calls++
		}
	}
	for _, p := range req.Contents[respTurn].Parts {
		if len(p.FunctionResponse) > 0 {
			responses++
		}
	}
	if calls == 0 || calls != responses {
		return 0, fmt.Errorf("the round's tool results are not batched in one turn after the call turn (%d call(s), %d response(s) in the last response turn): %s", calls, responses, body)
	}
	mediaIdx := respTurn + 1
	if mediaIdx >= len(req.Contents) {
		return 0, fmt.Errorf("no media turn follows the batched functionResponse turn: %s", body)
	}
	if req.Contents[mediaIdx].Role != "user" {
		return 0, fmt.Errorf("the entry after the functionResponse turn has role %q, want one user media turn: %s", req.Contents[mediaIdx].Role, body)
	}
	return mediaIdx, nil
}

// t030VertexMedia collects the inlineData parts of the media turn, refusing any
// inlineData part elsewhere in the request (split or misplaced media).
func t030VertexMedia(req t030VertexReq, mediaIdx int, body string) ([]t030Media, error) {
	var media []t030Media
	for i, c := range req.Contents {
		for _, p := range c.Parts {
			if p.InlineData == nil {
				continue
			}
			if i != mediaIdx {
				return nil, fmt.Errorf("contents entry %d (%s) carries an inlineData part outside the one media turn after the results — the picture and the video must not be split or placed among the results: %s", i, c.Role, body)
			}
			data, err := base64.StdEncoding.DecodeString(p.InlineData.Data)
			if err != nil {
				return nil, fmt.Errorf("decode an inlineData part: %w", err)
			}
			media = append(media, t030Media{kind: t030Kind(p.InlineData.MIMEType), data: data})
		}
	}
	return media, nil
}

// t030Kind maps a MIME type to the media kind T030 compares ("image"/"video").
func t030Kind(mime string) string {
	switch {
	case strings.HasPrefix(mime, "image/"):
		return "image"
	case strings.HasPrefix(mime, "video/"):
		return "video"
	}
	return mime
}
