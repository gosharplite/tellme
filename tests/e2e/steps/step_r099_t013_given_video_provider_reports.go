package steps

import (
	"context"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069; tasks.md T013): the `chat/dsl.md` Given row
// `a configured provider "{provider}" that can take videos whose endpoint reports
// the offered tools and then answers with "{answer}"`.

func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^a configured provider "([^"]*)" that can take videos whose endpoint reports the offered tools and then answers with "([^"]*)"$`, t013GivenVideoProviderReportsTools)
	})
}

// t013GivenVideoProviderReportsTools arranges an OpenAI-compatible provider whose
// selected entry declares `VIDEO: true` and carries NO `VISION` key; its fake
// records every request (offered tools and messages) and answers {answer} with
// no tool call. The recorded request is the authority for the offered set and
// the no-video path.
func t013GivenVideoProviderReportsTools(ctx context.Context, provider, answer string) error {
	sc := scenarioFrom(ctx)
	f := sc.newFake()
	f.Answer(unescapeText(answer))
	sc.scriptedAnswer = unescapeText(answer)
	sc.scriptedAnswerSet = true
	sc.registerFake(provider, f)
	if err := sc.writeDefaultConfig(provider, map[string]string{provider: f.URL()}); err != nil {
		return err
	}
	if err := sc.setSelectedProviderVideo(true); err != nil {
		return err
	}
	// The row pins "no VISION key": remove it even if a future default writes one.
	return sc.mutateSelectedProvider("VISION", func(entry map[string]any) { delete(entry, "VISION") })
}
