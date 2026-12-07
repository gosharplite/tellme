package steps

import (
	"context"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069) T015: a provider that can take neither images nor
// videos, whose fake reports the offered tool set then answers {answer}.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^a configured provider "([^"]*)" that can take neither images nor videos whose endpoint reports the offered tools and then answers with "([^"]*)"$`, t015GivenNeitherProviderReportsTools)
	})
}

// t015GivenNeitherProviderReportsTools writes a resolvable default config whose
// selected provider entry carries NO `VISION` and NO `VIDEO` key (both default
// to false, per the chat/dsl.md round-099 row); the fake records the offered
// tool set (the recorded request is the authority) and answers {answer}.
func t015GivenNeitherProviderReportsTools(ctx context.Context, provider, answer string) error {
	sc := scenarioFrom(ctx)
	f := sc.newFake()
	f.Answer(unescapeText(answer))
	sc.scriptedAnswer = unescapeText(answer)
	sc.scriptedAnswerSet = true
	sc.registerFake(provider, f)
	if err := sc.writeDefaultConfig(provider, map[string]string{provider: f.URL()}); err != nil {
		return err
	}
	// Remove both keys rather than writing `VISION: false` (what
	// setSelectedProviderVision(false) does): the row requires their absence.
	if err := sc.mutateSelectedProvider("VISION", func(entry map[string]any) { delete(entry, "VISION") }); err != nil {
		return err
	}
	return sc.setSelectedProviderVideo(false)
}
