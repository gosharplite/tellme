package steps

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069 D6; tasks.md T029): the refusal's `found <kind>` tail Then.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Then(`^the refusal named what it found as "([^"]*)"$`, t029ThenRefusalNamedFound)
	})
}

// t029FoundKinds is the closed set of kinds ADR 0069 D6 lets the refusal name.
var t029FoundKinds = []string{
	"a Matroska video",
	"an AVI video",
	"a picture",
	"an MP4-family file with no video track",
	"a WebM file with no video track",
	"unknown content",
}

// t029FoundTailRe captures the `<kind>` of the refusal's closing
// `(expected MP4 or WebM; found <kind>).` (ADR 0069 D6).
var t029FoundTailRe = regexp.MustCompile(`\(expected MP4 or WebM; found ([^)]*)\)\.\s*$`)

// t029ThenRefusalNamedFound asserts, on the FOLLOW-UP request's read_video result
// (the same structurally bound result as `the tool result reported the content
// is not a supported video`), that the refusal's `found <kind>` tail equals
// {found} exactly — so naming any other kind of the closed set fails.
func t029ThenRefusalNamedFound(ctx context.Context, found string) error {
	known := false
	for _, k := range t029FoundKinds {
		if k == found {
			known = true
			break
		}
	}
	if !known {
		return fmt.Errorf("%q is not one of the closed set of found kinds %q (ADR 0069 D6)", found, t029FoundKinds)
	}
	sc := scenarioFrom(ctx)
	body := videoFollowUpBody(sc)
	if body == "" {
		return fmt.Errorf("no follow-up request carrying a read_video result was recorded")
	}
	res, ok := readVideoToolResult(body)
	if !ok {
		return fmt.Errorf("no read_video tool result in the follow-up request")
	}
	m := t029FoundTailRe.FindStringSubmatch(strings.TrimSpace(res))
	if m == nil {
		return fmt.Errorf("the read_video tool result has no `(expected MP4 or WebM; found <kind>).` tail: %q", res)
	}
	if m[1] != found {
		return fmt.Errorf("the refusal named what it found as %q, want %q: %q", m[1], found, res)
	}
	return nil
}
