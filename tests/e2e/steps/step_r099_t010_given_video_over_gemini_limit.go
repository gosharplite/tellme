package steps

import (
	"context"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069 D4; tasks.md T010): the Gemini-only oversize video Given.
// The fixture is a valid synthetic MP4 sparsely extended to 14 MiB + 1 byte —
// past the Gemini/Vertex ceiling (14 MiB) and within the OpenAI-compatible
// ceiling (32 MiB) — so the Example proves the limit is the selected family's.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^the workspace holds a video file "([^"]*)" larger than the Gemini video size limit but within the other limit$`, t010GivenVideoOverGeminiLimit)
	})
}

// t010GeminiOverSize is 14 MiB + 1 byte, per the dsl.md row's `Size` cell —
// over the Gemini/Vertex ceiling, within the OpenAI-compatible 32 MiB one.
const t010GeminiOverSize int64 = 14<<20 + 1

func t010GivenVideoOverGeminiLimit(ctx context.Context, name string) error {
	return scenarioFrom(ctx).writeSparseVideo(name, t010GeminiOverSize)
}
