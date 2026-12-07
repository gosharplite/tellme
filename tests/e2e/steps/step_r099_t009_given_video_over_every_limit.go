package steps

import (
	"context"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069 D4; tasks.md T009): the oversize-video Given — an MP4 past
// every family's media ceiling (32 MiB OpenAI-compatible, hence 14 MiB Gemini too).

// t009OverEveryLimit is 32 MiB + 1 byte: one past the OpenAI-compatible ceiling,
// the larger of the two family ceilings.
const t009OverEveryLimit int64 = 32<<20 + 1

func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^the workspace holds a video file "([^"]*)" larger than every video size limit$`, t009GivenVideoOverEveryLimit)
	})
}

// t009GivenVideoOverEveryLimit writes a file named name in the run's working
// directory that starts with a valid MP4 structure and is sparsely extended to
// 32 MiB + 1 byte (the ceiling is checked on the file size before the bytes are read).
func t009GivenVideoOverEveryLimit(ctx context.Context, name string) error {
	return scenarioFrom(ctx).writeSparseVideo(name, t009OverEveryLimit)
}
