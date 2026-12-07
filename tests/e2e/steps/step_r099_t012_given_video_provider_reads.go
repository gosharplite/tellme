package steps

import (
	"context"
	"encoding/json"

	"github.com/cucumber/godog"

	"github.com/gosharplite/tellme/tests/e2e/fakeprovider"
)

// Round 099 (ADR 0069; tasks.md T012): an OpenAI-compatible provider that can
// take videos (`VIDEO: true`, no `VISION` key) whose fake scripts one
// `read_video` call (with a reason) for {path}, then answers {answer}.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^a configured provider "([^"]*)" that can take videos and whose endpoint asks tellme to read the video "([^"]*)" and then answers with "([^"]*)"$`, t012GivenVideoProviderReadsVideo)
	})
}

// t012GivenVideoProviderReadsVideo writes a resolvable default config whose
// selected entry declares `VIDEO: true` (and no VISION key); the fake records
// every request body and scripts one `read_video` tool call for {path}, then
// answers {answer}.
func t012GivenVideoProviderReadsVideo(ctx context.Context, provider, path, answer string) error {
	sc := scenarioFrom(ctx)
	f := sc.newFake()
	args, err := json.Marshal(map[string]any{
		"filepath": path,
		"reason":   "watch the video",
	})
	if err != nil {
		return err
	}
	f.Script(
		fakeprovider.Reply{ToolName: "read_video", Arguments: string(args)},
		fakeprovider.Reply{Answer: unescapeText(answer)},
	)
	sc.scriptedAnswer = unescapeText(answer)
	sc.scriptedAnswerSet = true
	sc.scriptedTool = "read_video"
	sc.registerFake(provider, f)
	if err := sc.writeDefaultConfig(provider, map[string]string{provider: f.URL()}); err != nil {
		return err
	}
	return sc.setSelectedProviderVideo(true)
}
