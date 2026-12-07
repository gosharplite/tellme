package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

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

// ExecuteMedia reads the named file and, when it is a supported video, returns it
// IN-BAND as a tools.MediaPart (ADR 0040) for the loop's round-scoped media
// message (ADR 0055). The size is checked FIRST, against the selected family's
// ceiling (inclusive) — so a file both too large and not a video gets the size
// refusal — then the kind is resolved from the file's CONTENT (ADR 0069 D5). Any
// refusal is a LOUD recoverable result (nil error, no media); the video never
// reaches the request.
func (t readVideo) ExecuteMedia(ctx context.Context, arguments string, _ domaintools.ByteBudget) (string, []domaintools.MediaPart, error) {
	if timedOut(ctx) {
		return timeoutMarker, nil, nil
	}
	var args struct {
		FilePath string `json:"filepath"`
	}
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return "", nil, fmt.Errorf("read_video: invalid arguments: %w", err)
	}
	if args.FilePath == "" {
		return "", nil, fmt.Errorf("read_video: filepath argument is required")
	}
	data, refusal, err := t.readBounded(args.FilePath)
	if err != nil || refusal != "" {
		return refusal, nil, err
	}
	mime, found := sniffVideo(data)
	if mime == "" {
		return fmt.Sprintf("ERROR: the content is not a supported video (expected MP4 or WebM; found %s).", found), nil, nil
	}
	if timedOut(ctx) {
		return timeoutMarker, nil, nil
	}
	media := []domaintools.MediaPart{{MIMEType: mime, Data: data}}
	return fmt.Sprintf("Successfully read video from %s (%s, %d bytes)", args.FilePath, mime, len(data)), media, nil
}

// readBounded opens path, refuses a directory or a file past the ceiling (by its
// size, before reading), and reads it whole — bounded one byte past the ceiling
// so a racing growth cannot exceed it silently.
func (t readVideo) readBounded(path string) (data []byte, refusal string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("read_video: failed to read file: %w", err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, "", fmt.Errorf("read_video: failed to read file: %w", err)
	}
	if info.IsDir() {
		return nil, "ERROR: the path is a directory; read_video expects a video file.", nil
	}
	if info.Size() > int64(t.maxBytes) {
		return nil, t.tooLargeResult(), nil
	}
	data, err = io.ReadAll(io.LimitReader(f, int64(t.maxBytes)+1))
	if err != nil {
		return nil, "", fmt.Errorf("read_video: failed to read file: %w", err)
	}
	if len(data) > t.maxBytes {
		return nil, t.tooLargeResult(), nil
	}
	return data, "", nil
}

// tooLargeResult is the LOUD oversize refusal, naming the selected family's limit
// in MiB (ADR 0069 D4/D6, R-3).
func (t readVideo) tooLargeResult() string {
	return fmt.Sprintf("ERROR: the video is too large to send inline (it exceeds the %d MiB limit).", t.maxBytes>>20)
}
