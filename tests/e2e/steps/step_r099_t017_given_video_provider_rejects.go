package steps

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/cucumber/godog"

	"github.com/gosharplite/tellme/tests/e2e/fakeprovider"
)

// T017 (round 099; ADR 0069) — Given: a configured provider "{provider}" that
// can take videos and whose endpoint asks tellme to read the video "{path}" and
// then rejects the request that carries it.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^a configured provider "([^"]*)" that can take videos and whose endpoint asks tellme to read the video "([^"]*)" and then rejects the request that carries it$`, t017GivenVideoProviderRejects)
	})
}

// t017RejectionBody is the PINNED rejection body of the chat/dsl.md row: it must
// not itself carry the `VIDEO` token the `tellme says nothing about the video
// setting` Then forbids on stderr.
const t017RejectionBody = `{"error":{"message":"the request could not be processed"}}`

// t017GivenVideoProviderRejects writes the default config selecting {provider}
// with `VIDEO: true` (no VISION key). The fake answers request 1 with one
// `read_video` call for {path}, then answers the follow-up request (the one
// carrying the video) with HTTP 400 and the pinned body (fakeprovider
// Reply.ErrorBody) — the class a server without a video decoder returns.
func t017GivenVideoProviderRejects(ctx context.Context, provider, path string) error {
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
		fakeprovider.Reply{ErrorStatus: http.StatusBadRequest, ErrorBody: t017RejectionBody},
	)
	sc.scriptedTool = "read_video"
	sc.registerFake(provider, f)
	if err := sc.writeDefaultConfig(provider, map[string]string{provider: f.URL()}); err != nil {
		return err
	}
	return sc.setSelectedProviderVideo(true)
}
