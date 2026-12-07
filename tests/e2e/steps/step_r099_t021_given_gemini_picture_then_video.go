package steps

import (
	"context"
	"encoding/json"

	"github.com/cucumber/godog"

	"github.com/gosharplite/tellme/tests/e2e/fakeprovider"
)

// Round 099 (ADR 0069 D9) T021: a Vertex-shaped provider declaring both VISION
// and VIDEO whose ONE model response carries TWO function calls in call order —
// read_image for the picture, then read_video for the video — and then answers.
// The recorded follow-up Vertex request is the authority for the batched
// functionResponse turn and the single media turn after it.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^a configured Gemini provider "([^"]*)" that can take images and videos and whose endpoint asks tellme, in one step, to read the image "([^"]*)" and then the video "([^"]*)" and then answers with "([^"]*)"$`, t021GivenGeminiPictureThenVideo)
	})
}

// t021MediaArgs builds a single-file media tool's argument object (one
// `filepath` + the required `reason`), shared by read_image and read_video.
func t021MediaArgs(path, reason string) string {
	b, _ := json.Marshal(map[string]any{"filepath": path, "reason": reason})
	return string(b)
}

// t021GivenGeminiPictureThenVideo arranges the gemini config + service-account
// key with VISION: true and VIDEO: true, and scripts one Vertex reply carrying
// read_image({image}) then read_video({video}), followed by the answer.
func t021GivenGeminiPictureThenVideo(ctx context.Context, provider, image, video, answer string) error {
	sc := scenarioFrom(ctx)
	sc.scriptedTool = "read_image" // the first call, as in T016 (T036 nit)
	return arrangeGeminiSpec(sc, provider, answer, geminiCaps{Vision: true, Video: true}, fakeprovider.Reply{Tools: []fakeprovider.ToolRequest{
		{Name: "read_image", Arguments: t021MediaArgs(image, "look at the picture for the round-099 check")},
		{Name: "read_video", Arguments: t021MediaArgs(video, "watch the video for the round-099 check")},
	}})
}
