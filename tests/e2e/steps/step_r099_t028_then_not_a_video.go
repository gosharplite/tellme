package steps

import (
	"context"
	"fmt"
	"strings"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069 D5/D6; tasks.md T028): the not-a-supported-video refusal Then.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Then(`^the tool result reported the content is not a supported video$`, t028ThenToolResultNotAVideo)
	})
}

// t028NotAVideoPhrase is the stable prefix of the refusal the Then keys on
// (ADR 0069 D6: `ERROR: the content is not a supported video (expected MP4 or
// WebM; found <kind>).`).
const t028NotAVideoPhrase = "the content is not a supported video"

// t028ThenToolResultNotAVideo asserts, on the FOLLOW-UP request (the one after
// the response that returned the read_video call), that the read_video result —
// bound structurally by tool_call_id (OpenAI) or by name + call order (Vertex),
// never by scanning message text — is a recoverable `ERROR:` result stating the
// content is not a supported video and naming the expected kinds (MP4 and WebM);
// and that no video part rides along with it. A follow-up request existing at
// all shows the refusal was not a terminal request failure.
func t028ThenToolResultNotAVideo(ctx context.Context) error {
	sc := scenarioFrom(ctx)
	body := videoFollowUpBody(sc)
	if body == "" {
		return fmt.Errorf("no follow-up request carrying a read_video result was recorded (the refusal must not be a terminal request failure)")
	}
	res, ok := readVideoToolResult(body)
	if !ok {
		return fmt.Errorf("no read_video tool result in the follow-up request")
	}
	if !strings.HasPrefix(strings.TrimSpace(res), "ERROR:") {
		return fmt.Errorf("the read_video tool result is not a recoverable ERROR: result: %q", res)
	}
	if !strings.Contains(res, t028NotAVideoPhrase) {
		return fmt.Errorf("the read_video tool result did not report %q: %q", t028NotAVideoPhrase, res)
	}
	if !strings.Contains(res, "MP4") || !strings.Contains(res, "WebM") {
		return fmt.Errorf("the read_video tool result did not name the expected kinds (MP4 and WebM): %q", res)
	}
	if vids := recordedVideos(body); len(vids) > 0 {
		return fmt.Errorf("the follow-up request carried %d video part(s) alongside the not-a-video refusal", len(vids))
	}
	return nil
}
