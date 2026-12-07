package steps

import (
	"context"

	"github.com/cucumber/godog"
)

// Round 099 (ADR 0069; tasks.md T008): `the workspace holds a video file
// "{name}" in the {format} format` — a minimal synthetic MP4 / WebM structure
// (the bytes `read_video`'s content sniff reads, not decodable video) written
// under {name} in the run's working directory, whatever the name suggests.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^the workspace holds a video file "([^"]*)" in the (\w+) format$`, t008GivenWorkspaceVideo)
	})
}

// t008GivenWorkspaceVideo writes the {format} structure (`MP4` = `ftyp` +
// `moov → trak → mdia → hdlr(vide)`; `WebM` = EBML `DocType webm` + a `Segment`
// whose `Tracks` holds one `TrackType` 1 entry) as the file {name}. An unknown
// {format} fails the step loudly rather than writing a guess.
func t008GivenWorkspaceVideo(ctx context.Context, name, format string) error {
	sc := scenarioFrom(ctx)
	data, err := videoBytes(format)
	if err != nil {
		return err
	}
	return sc.writeWorkFile(name, string(data))
}
