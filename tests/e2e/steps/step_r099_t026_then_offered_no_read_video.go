package steps

import (
	"context"
	"fmt"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069 D1) T026: `the request offered no read-video tool`.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Then(`^the request offered no read-video tool$`, t026ThenOfferedNoReadVideo)
	})
}

// t026ThenOfferedNoReadVideo asserts (Must-check, Authoritative State) that the
// fake provider's recorded request tool array — either wire shape: OpenAI-style
// `tools[].function.name` or Gemini/Vertex `tools[].functionDeclarations[].name`
// (both read by ToolNamesAt) — contains no declaration named `read_video`.
// Every recorded request is checked, and at least one must exist so the
// assertion cannot pass vacuously. Should Not Happen: `VISION: true` alone must
// not offer it.
func t026ThenOfferedNoReadVideo(ctx context.Context) error {
	sc := scenarioFrom(ctx)
	f := sc.onlyFake()
	if f == nil {
		return fmt.Errorf("no fake provider")
	}
	n := f.RequestCount()
	if n == 0 {
		return fmt.Errorf("the fake provider recorded no request")
	}
	for i := 0; i < n; i++ {
		for _, name := range f.ToolNamesAt(i) {
			if name == "read_video" {
				return fmt.Errorf("read_video was offered (request %d) to a provider that cannot take videos; offered = %v", i, f.ToolNamesAt(i))
			}
		}
	}
	return nil
}
