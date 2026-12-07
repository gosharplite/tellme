package steps

import (
	"context"
	"encoding/json"

	"github.com/cucumber/godog"

	"github.com/gosharplite/tellme/tests/e2e/fakeprovider"
)

// Round 099 (ADR 0069) — T016: an OpenAI-compatible provider that declares both
// VISION and VIDEO, whose fake scripts ONE model response carrying TWO tool
// calls in this order — read_image for {image}, then read_video for {video} —
// and then answers {answer} (chat/dsl.md `## Given (round 099)`). The recorded
// follow-up request is the authority for the round's tool results and its media
// message; this step writes nothing back.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^a configured provider "([^"]*)" that can take images and videos and whose endpoint asks tellme, in one step, to read the image "([^"]*)" and then the video "([^"]*)" and then answers with "([^"]*)"$`, t016GivenPictureThenVideoStep)
	})
}

// t016MediaArgs builds a read_image / read_video argument object
// (`filepath` + the required `reason`).
func t016MediaArgs(path, reason string) string {
	b, _ := json.Marshal(map[string]any{"filepath": path, "reason": reason})
	return string(b)
}

func t016GivenPictureThenVideoStep(ctx context.Context, provider, image, video, answer string) error {
	sc := scenarioFrom(ctx)
	f := sc.newFake()
	f.Script(
		fakeprovider.Reply{Tools: []fakeprovider.ToolRequest{
			{Name: "read_image", Arguments: t016MediaArgs(image, "look at the picture")},
			{Name: "read_video", Arguments: t016MediaArgs(video, "watch the video")},
		}},
		fakeprovider.Reply{Answer: unescapeText(answer)},
	)
	sc.scriptedAnswer = unescapeText(answer)
	sc.scriptedAnswerSet = true
	sc.scriptedTool = "read_image"
	sc.registerFake(provider, f)
	if err := sc.writeDefaultConfig(provider, map[string]string{provider: f.URL()}); err != nil {
		return err
	}
	if err := sc.setSelectedProviderVision(true); err != nil {
		return err
	}
	return sc.setSelectedProviderVideo(true)
}
