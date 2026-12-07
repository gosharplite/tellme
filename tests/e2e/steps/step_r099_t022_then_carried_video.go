package steps

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069; tasks.md T022): `the request carried the video file "{name}"`
// — chat/dsl.md `## Then (round 099)`.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Then(`^the request carried the video file "([^"]*)"$`, t022ThenRequestCarriedVideo)
	})
}

// t022ThenRequestCarriedVideo asserts the follow-up request (the one holding the
// read_video result) carries a VIDEO part on either wire — an OpenAI-compatible
// `video_url` data-URI part or a Vertex `inlineData` part whose `mimeType` starts
// with `video/` — whose decoded bytes equal the workspace file's bytes exactly,
// and that those bytes were not carried as an `image_url` part.
func t022ThenRequestCarriedVideo(ctx context.Context, name string) error {
	sc := scenarioFrom(ctx)
	want, err := os.ReadFile(filepath.Join(sc.workDir, filepath.FromSlash(name)))
	if err != nil {
		return err
	}
	body := videoFollowUpBody(sc)
	if body == "" {
		return fmt.Errorf("no recorded request holds a read_video result, so none can carry the video file %q", name)
	}
	if t022ImageURLCarries(body, want) {
		return fmt.Errorf("the video file %q was carried as an image_url part, not a video part", name)
	}
	vids := recordedVideos(body)
	for _, v := range vids {
		if bytes.Equal(v.data, want) {
			return nil
		}
	}
	return fmt.Errorf("the request did not carry the video file %q byte-for-byte (%d video part(s) recorded)", name, len(vids))
}

// t022ImageURLCarries reports whether any OpenAI-compatible `image_url` data-URI
// part in body decodes to exactly want. recordedVideos deliberately skips every
// `image_url` part (it filters by wire part type), so this guard is what catches
// the row's "must not be carried as an `image_url` part".
func t022ImageURLCarries(body string, want []byte) bool {
	var req struct {
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if json.Unmarshal([]byte(body), &req) != nil {
		return false
	}
	for _, m := range req.Messages {
		var parts []struct {
			Type     string `json:"type"`
			ImageURL struct {
				URL string `json:"url"`
			} `json:"image_url"`
		}
		if json.Unmarshal(m.Content, &parts) != nil {
			continue
		}
		for _, p := range parts {
			if p.Type != "image_url" {
				continue
			}
			if img, ok := decodeDataURI(p.ImageURL.URL); ok && bytes.Equal(img.data, want) {
				return true
			}
		}
	}
	return false
}
