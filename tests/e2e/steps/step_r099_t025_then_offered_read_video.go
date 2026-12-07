package steps

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cucumber/godog"
)

// T025 [BDD-RED] — Then: the request offered the read-video tool
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Then(`^the request offered the read-video tool$`, t025ThenOfferedReadVideo)
	})
}

// t025ToolDecl is one offered tool declaration, decoded from either wire shape.
type t025ToolDecl struct {
	Name       string          `json:"name"`
	Parameters json.RawMessage `json:"parameters"`
}

// t025OfferedDecls returns every tool declaration of a recorded request body on
// either family: the OpenAI-compatible `tools[].function` or the Vertex/Gemini
// `tools[].functionDeclarations[]` (both carry `name` + `parameters`).
func t025OfferedDecls(body string) ([]t025ToolDecl, error) {
	var req struct {
		Tools []struct {
			Function             t025ToolDecl   `json:"function"`
			FunctionDeclarations []t025ToolDecl `json:"functionDeclarations"`
		} `json:"tools"`
	}
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		return nil, err
	}
	var out []t025ToolDecl
	for _, t := range req.Tools {
		if t.Function.Name != "" {
			out = append(out, t.Function)
		}
		out = append(out, t.FunctionDeclarations...)
	}
	return out, nil
}

// t025ThenOfferedReadVideo (Must-check, Authoritative State): the recorded
// request's tool array (either wire shape) contains a declaration named
// `read_video` whose schema is well-formed (`required ⊆ properties`) and
// requires `filepath` and `reason` (round 099, ADR 0069 D1/D2).
func t025ThenOfferedReadVideo(ctx context.Context) error {
	sc := scenarioFrom(ctx)
	f := sc.onlyFake()
	if f == nil {
		return fmt.Errorf("no fake provider")
	}
	decls, err := t025OfferedDecls(f.BodyAt(-1))
	if err != nil {
		return fmt.Errorf("could not decode the recorded request tools: %w", err)
	}
	for _, d := range decls {
		if d.Name != "read_video" {
			continue
		}
		var params struct {
			Properties map[string]json.RawMessage `json:"properties"`
			Required   []string                   `json:"required"`
		}
		if err := json.Unmarshal(d.Parameters, &params); err != nil {
			return fmt.Errorf("the offered read_video declaration has unparseable parameters: %w", err)
		}
		for _, r := range params.Required {
			if _, ok := params.Properties[r]; !ok {
				return fmt.Errorf("the offered read_video schema is malformed: required %q has no matching property; parameters=%s", r, string(d.Parameters))
			}
		}
		for _, want := range []string{"filepath", "reason"} {
			if !containsString(params.Required, want) {
				return fmt.Errorf("the offered read_video schema does not require %q; required=%v", want, params.Required)
			}
		}
		return nil
	}
	return fmt.Errorf("read_video not offered; offered = %v", f.ToolNamesAt(-1))
}
