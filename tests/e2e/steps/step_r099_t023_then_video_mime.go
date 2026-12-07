package steps

import (
	"context"
	"fmt"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069 D5; tasks.md T023): `the video was attached as a "{mime}"
// video` — chat/dsl.md `## Then (round 099)`.
//
// Must-check / Authoritative State: the recorded follow-up request's video part
// declares the media type {mime} on either wire (the OpenAI-compatible
// `data:<mime>;base64,` prefix of a `video_url` part, or the Vertex
// `inlineData.mimeType` field) — resolved from the file's content, not its name.
// Should Not Happen: no video part may declare any other MIME type.

func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Then(`^the video was attached as a "([^"]*)" video$`, t023ThenVideoAttachedAs)
	})
}

// t023ThenVideoAttachedAs asserts the follow-up request carries at least one video
// part and that every video part declares exactly the MIME type mime.
func t023ThenVideoAttachedAs(ctx context.Context, mime string) error {
	sc := scenarioFrom(ctx)
	body := videoFollowUpBody(sc)
	if body == "" {
		return fmt.Errorf("no recorded request carries a read_video result, so no video was attached")
	}
	videos := recordedVideos(body)
	if len(videos) == 0 {
		return fmt.Errorf("the follow-up request carried no video part (media MIME types seen: %v)", t023MediaMIMEs(body))
	}
	for i, v := range videos {
		if v.mime != mime {
			return fmt.Errorf("video part %d declares the media type %q, want %q", i, v.mime, mime)
		}
	}
	return nil
}

// t023MediaMIMEs lists the MIME types of every media part in body, for diagnostics.
func t023MediaMIMEs(body string) []string {
	var out []string
	for _, m := range recordedMediaParts(body) {
		out = append(out, m.mime)
	}
	return out
}
