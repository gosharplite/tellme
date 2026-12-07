package steps

import (
	"context"
	"encoding/json"

	"github.com/cucumber/godog"

	"github.com/gosharplite/tellme/tests/e2e/fakeprovider"
)

// Round 099 (T018): the Gemini-family video journey's Given — a Vertex-shaped
// provider declaring `VIDEO: true` whose fake scripts one `read_video` function
// call for {path}, then answers {answer}. The recorded Vertex requests are the
// authority for the video bytes and the folded-back result.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^a configured Gemini provider "([^"]*)" that can take videos and whose endpoint asks tellme to read the video "([^"]*)" and then answers with "([^"]*)"$`, t018GivenGeminiVideoProviderReads)
	})
}

// t018GivenGeminiVideoProviderReads writes the gemini config + service-account
// key with `VIDEO: true` (no VISION), and scripts the Vertex fake: one
// `read_video` call for {path}, then the answer {answer}.
func t018GivenGeminiVideoProviderReads(ctx context.Context, provider, path, answer string) error {
	sc := scenarioFrom(ctx)
	args, err := json.Marshal(map[string]any{
		"filepath": path,
		"reason":   "watch the video",
	})
	if err != nil {
		return err
	}
	if err := arrangeGeminiSpec(sc, provider, answer, geminiCaps{Video: true},
		fakeprovider.Reply{ToolName: readVideoName, Arguments: string(args)},
	); err != nil {
		return err
	}
	sc.scriptedTool = readVideoName
	// The row declares VIDEO only; remove the explicit VISION: false the shared
	// writer leaves, so every video-only Given has the same entry shape (T036 nit).
	return sc.mutateSelectedProvider("VISION", func(entry map[string]any) { delete(entry, "VISION") })
}
