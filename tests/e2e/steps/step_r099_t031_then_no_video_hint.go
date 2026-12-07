package steps

import (
	"context"
	"fmt"
	"regexp"

	"github.com/cucumber/godog"
)

// T031 — Then: tellme says nothing about the video setting
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Then(`^tellme says nothing about the video setting$`, t031ThenSaysNothingAboutVideoSetting)
	})
}

// t031VideoToken matches the config key's spelling `VIDEO` as a case-sensitive
// whole word. Lower-case `video` and the tool name `read_video` are not matched
// (the `[Tool Reason]` / `[Tool Action]` chrome may legitimately name the call).
var t031VideoToken = regexp.MustCompile(`\bVIDEO\b`)

// t031ThenSaysNothingAboutVideoSetting (Must-check Stderr, round 099 / ADR 0069
// D8): the captured standard error contains no case-sensitive whole-word
// occurrence of `VIDEO` — tellme adds no hint naming the config key. Nothing
// else about stderr is asserted; the frozen phrase and the exit code are
// checked by their own rows.
func t031ThenSaysNothingAboutVideoSetting(ctx context.Context) error {
	sc := scenarioFrom(ctx)
	if loc := t031VideoToken.FindStringIndex(sc.stderr); loc != nil {
		return fmt.Errorf("stderr names the config key %q at offset %d; stderr=%q", "VIDEO", loc[0], sc.stderr)
	}
	return nil
}
