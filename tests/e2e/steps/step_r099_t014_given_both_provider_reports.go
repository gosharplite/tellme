package steps

import (
	"context"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069) T014: a provider declaring both VISION and VIDEO whose
// fake records the offered tool set and answers with no tool call.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^a configured provider "([^"]*)" that can take images and videos whose endpoint reports the offered tools and then answers with "([^"]*)"$`, t014GivenBothProviderReportsTools)
	})
}

// t014GivenBothProviderReportsTools writes a resolvable default config selecting
// {provider} whose entry declares both VISION: true and VIDEO: true; the fake
// records the request (the authority for the offered set) and answers {answer}.
func t014GivenBothProviderReportsTools(ctx context.Context, provider, answer string) error {
	sc := scenarioFrom(ctx)
	f := sc.newFake()
	f.Answer(unescapeText(answer))
	sc.scriptedAnswer = unescapeText(answer)
	sc.scriptedAnswerSet = true
	sc.registerFake(provider, f)
	if err := sc.writeDefaultConfig(provider, map[string]string{provider: f.URL()}); err != nil {
		return err
	}
	if err := sc.setSelectedProviderVision(true); err != nil {
		return err
	}
	return sc.setSelectedProviderVideo(true)
}
