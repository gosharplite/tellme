package steps

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069 D4; tasks.md T027): the family-aware video size refusal Then.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Then(`^the tool result reported the video is too large for the (\d+) MiB limit$`, t027ThenToolResultVideoTooLarge)
	})
}

// t027ThenToolResultVideoTooLarge asserts, on the FOLLOW-UP request (the one after
// the response that returned the read_video call), that the read_video result —
// bound structurally by tool_call_id (OpenAI) or by name + call order (Vertex),
// never by scanning message text — is a recoverable `ERROR:` result stating the
// video is too large and naming `{limit} MiB`; and that no video part rides along
// with it. A follow-up request existing at all shows the refusal was not a
// terminal request failure.
func t027ThenToolResultVideoTooLarge(ctx context.Context, limitArg string) error {
	sc := scenarioFrom(ctx)
	limit, err := strconv.Atoi(limitArg)
	if err != nil {
		return fmt.Errorf("limit %q is not an integer: %w", limitArg, err)
	}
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
	if !strings.Contains(res, "too large") {
		return fmt.Errorf("the read_video tool result did not report the video is too large: %q", res)
	}
	limitRe := regexp.MustCompile(`(^|[^0-9])` + strconv.Itoa(limit) + ` MiB\b`)
	if !limitRe.MatchString(res) {
		return fmt.Errorf("the read_video tool result did not name the %d MiB limit: %q", limit, res)
	}
	if vids := recordedVideos(body); len(vids) > 0 {
		return fmt.Errorf("the follow-up request carried %d video part(s) alongside the too-large refusal", len(vids))
	}
	return nil
}
