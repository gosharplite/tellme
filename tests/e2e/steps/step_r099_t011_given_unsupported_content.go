package steps

import (
	"context"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069; tasks.md T011) E2E step: the workspace file whose content
// is one of the seven named structures that are not a supported video.
//
// The regex requires the quoted {content}, so it cannot match the round-062
// sentence `… whose content is not a supported picture` (unquoted tail).
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^the workspace holds a file "([^"]*)" whose content is "([^"]*)"$`, t011GivenWorkspaceUnsupportedContent)
	})
}

// t011GivenWorkspaceUnsupportedContent writes a file named {name} into the run's
// working directory with the minimal synthetic {content} structure (a PNG
// signature; ASCII text; EBML `matroska`; `RIFF`…`AVI `; `ftyp heic` + `meta`
// with no `moov`; `ftyp` + `moov` with a `soun` handler only; EBML `webm` with
// only an audio TrackEntry), whatever the name suggests. An unknown {content}
// value fails the step rather than silently writing something else.
func t011GivenWorkspaceUnsupportedContent(ctx context.Context, name, content string) error {
	sc := scenarioFrom(ctx)
	data, err := unsupportedVideoBytes(content)
	if err != nil {
		return err
	}
	return sc.writeWorkFile(name, string(data))
}
