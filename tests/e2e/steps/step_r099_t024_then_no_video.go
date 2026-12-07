package steps

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069; tasks.md T024): `the request carried no video`.
//
// chat/dsl.md `## Then (round 099)`: NO recorded request carries a video part on
// either wire — no OpenAI-compatible `video_url` part, and no Vertex `inlineData`
// whose `mimeType` starts with `video/`. Every recorded request of every fake
// provider is scanned, not only the last one: a refused or unread video must
// never reach any request.

func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Then(`^the request carried no video$`, t024ThenRequestCarriedNoVideo)
	})
}

// t024ThenRequestCarriedNoVideo asserts no recorded request body carries a video
// part on either wire. It requires at least one recorded request so the check is
// never vacuous.
func t024ThenRequestCarriedNoVideo(ctx context.Context) error {
	sc := scenarioFrom(ctx)
	if len(sc.fakes) == 0 {
		return fmt.Errorf("no fake provider")
	}
	total := 0
	for fi, f := range sc.fakes {
		for i := 0; i < f.RequestCount(); i++ {
			total++
			body := f.BodyAt(i)
			if n := t024VideoURLParts(body); n > 0 {
				return fmt.Errorf("fake provider %d request %d carried %d video_url part(s)", fi, i, n)
			}
			if vids := recordedVideos(body); len(vids) > 0 {
				return fmt.Errorf("fake provider %d request %d carried %d video part(s) (first mime %q)", fi, i, len(vids), vids[0].mime)
			}
		}
	}
	if total == 0 {
		return fmt.Errorf("no request was recorded")
	}
	return nil
}

// t024VideoURLParts counts the OpenAI-compatible content parts typed `video_url`
// in body, whatever their URL holds: the row forbids any `video_url` part, so a
// part whose data URI would not decode still counts.
func t024VideoURLParts(body string) int {
	var req struct {
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if json.Unmarshal([]byte(body), &req) != nil {
		return 0
	}
	n := 0
	for _, m := range req.Messages {
		var parts []struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(m.Content, &parts) != nil {
			continue
		}
		for _, p := range parts {
			if p.Type == "video_url" {
				n++
			}
		}
	}
	return n
}
