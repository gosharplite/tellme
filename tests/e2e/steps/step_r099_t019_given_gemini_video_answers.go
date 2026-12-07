package steps

import (
	"context"

	"github.com/cucumber/godog"
)

// Round 099 (T019) Given: a Gemini-family (Vertex-shaped) provider that declares
// VIDEO: true (and no VISION key) and whose fake records the request and answers
// with no function call. The recorded Vertex request is the authority for the
// offered set (tools[].functionDeclarations[]).
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^a configured Gemini provider "([^"]*)" that can take videos whose endpoint answers with "([^"]*)"$`, t019GivenGeminiVideoAnswers)
	})
}

// t019GivenGeminiVideoAnswers writes the gemini config + service-account key,
// declares VIDEO: true with no VISION key, and scripts only the final answer.
// arrangeGeminiSpec writes VISION explicitly (false included), so the key is
// removed afterwards: the dsl.md row pins "no VISION key".
func t019GivenGeminiVideoAnswers(ctx context.Context, provider, answer string) error {
	sc := scenarioFrom(ctx)
	if err := arrangeGeminiSpec(sc, provider, answer, geminiCaps{Video: true}); err != nil {
		return err
	}
	return sc.mutateSelectedProvider("VISION", func(entry map[string]any) { delete(entry, "VISION") })
}
