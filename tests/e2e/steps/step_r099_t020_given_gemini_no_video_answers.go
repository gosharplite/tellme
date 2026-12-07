package steps

import (
	"context"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069) T020: the Gemini-family "cannot take videos" Given. It
// arranges a Vertex-shaped fake that records the request and just answers
// {answer} (no function call), behind a gemini config whose selected entry
// carries neither a VIDEO nor a VISION key — the recorded Vertex request is then
// the authority for the offered set (no read_video).
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^a configured Gemini provider "([^"]*)" that cannot take videos whose endpoint answers with "([^"]*)"$`, t020GivenGeminiNoVideoProviderAnswers)
	})
}

// t020GivenGeminiNoVideoProviderAnswers writes the gemini config + service-account
// key (no VIDEO key: arrangeGeminiSpec removes it when caps.Video is false), then
// removes the VISION key that arrangeGeminiSpec writes as false, so the entry
// declares neither capability (both default to false), as the dsl.md row states.
func t020GivenGeminiNoVideoProviderAnswers(ctx context.Context, provider, answer string) error {
	sc := scenarioFrom(ctx)
	if err := arrangeGeminiSpec(sc, provider, answer, geminiCaps{}); err != nil {
		return err
	}
	return sc.mutateSelectedProvider("VISION", func(entry map[string]any) { delete(entry, "VISION") })
}
