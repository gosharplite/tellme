package tools

import (
	"context"
	"encoding/json"

	domaintools "github.com/gosharplite/tellme/internal/domain/tools"
)

const readVideoToolName = "read_video"

// readVideo is the `read_video` agent tool (round 099; ADR 0069): it reads a
// local MP4 or WebM and attaches it to the model-visible request. It is offered
// to the model ONLY when the selected provider declares `VIDEO: true` (the
// assemblage gate in cmd/tellme). Its inline ceiling is the SELECTED provider's
// family ceiling (the shared media table, MediaCeilingForFamily).
type readVideo struct{ maxBytes int }

// NewReadVideoTool builds the `read_video` agent tool with the resolved inline
// ceiling (ADR 0069 D4). A non-positive ceiling (the parameterless default set
// never offers this tool, so it passes 0) falls back to the OpenAI-compatible
// ceiling, exactly as NewReadImageTool does.
func NewReadVideoTool(maxBytes int) domaintools.Tool {
	if maxBytes <= 0 {
		maxBytes = openAIMediaCeiling
	}
	return readVideo{maxBytes: maxBytes}
}

// Name is the wire-valid canonical identifier.
func (readVideo) Name() string { return readVideoToolName }

// Description is the model-facing summary.
func (readVideo) Description() string {
	return "Read a local video file (MP4 or WebM) and show it to the model. The selected provider must be able to take videos."
}

// Contract declares the tool's protective per-call timeout — the local-reader
// class, as for read_image.
func (readVideo) Contract() domaintools.ToolContract {
	return domaintools.ToolContract{DefaultTimeout: readerDefaultTimeout}
}

// Parameters is the JSON-schema for the tool's arguments: the mandatory
// `filepath` + the mandatory `reason`, plus the shared resource params, so
// `required ⊆ properties` holds (round 031).
func (readVideo) Parameters() json.RawMessage {
	return resourceSchema(`"filepath":{"type":"string","description":"The path to the video file to read."}`, `"filepath","reason"`, readerDefaultTimeout)
}

// Execute is the plain Tool contract; it delegates to ExecuteMedia and discards
// the media (the loop consumes media through tools.MediaTool — ADR 0040).
func (t readVideo) Execute(ctx context.Context, arguments string, budget domaintools.ByteBudget) (string, error) {
	text, _, err := t.ExecuteMedia(ctx, arguments, budget)
	return text, err
}

// ExecuteMedia is a touchpoint skeleton (round 099 tasks.md T005): it returns a
// recoverable "not implemented" result and no media. The sniff, the ceiling, and
// the attachment land in Feature Green (T037).
func (readVideo) ExecuteMedia(context.Context, string, domaintools.ByteBudget) (string, []domaintools.MediaPart, error) {
	return "ERROR: read_video is not implemented yet.", nil, nil
}
