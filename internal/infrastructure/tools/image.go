package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	domaintools "github.com/gosharplite/tellme/internal/domain/tools"
)

// readImageToolName is the wire-valid canonical identifier (round 062; ADR 0032).
const readImageToolName = "read_image"

// Media inline ceilings (round 063; ADR 0033 D4) — the SINGLE owner of the
// family-aware inline media byte ceiling, shared by the media tools (renamed
// from the image ceilings in round 099 / ADR 0069 D4 — values unchanged). The OpenAI-compatible family keeps
// round-062's 32 MiB (the wire's inline limit); the Gemini/Vertex family uses
// 14 MiB, a CONSERVATIVE derivation from Vertex's documented ≈20 MB inline
// *request* bound: the tool measures RAW file bytes and base64 expands ≈4/3, so
// 14 MiB → ≈18.7 MiB ≈19.6 MB on the wire — under the bound, so a file the tool
// accepts cannot be rejected purely for size. (Round 099 checked it live: the
// 14 MiB PART fits every documented inline bound; the whole REQUEST is not
// bounded by it — ADR 0069 RF-069-6. One owner ⇒ cheap to move.)
const (
	openAIMediaCeiling = 32 << 20 // 32 MiB — the OpenAI-compatible inline limit (round 062)
	geminiMediaCeiling = 14 << 20 // 14 MiB — a conservative Gemini/Vertex inline ceiling (ADR 0033 D4)
)

// MediaCeilingForFamily returns the inline media byte ceiling for a provider
// family label ("openai" or "gemini"); any other value (including "") defaults to
// the OpenAI-compatible ceiling.
func MediaCeilingForFamily(family string) int {
	if family == "gemini" {
		return geminiMediaCeiling
	}
	return openAIMediaCeiling
}

// The loud refusals (recoverable tool results fed back to the model). The
// `ERROR:` prefix matches the sibling readers' nil-error recoverable class.
const notAPictureResult = "ERROR: the content is not a supported picture (expected JPEG, PNG, GIF, or WebP)."

// readImage is the `read_image` agent tool (round 062): it reads a local image
// and attaches it to the model-visible request. It is offered to the model ONLY
// when the selected provider declares `VISION: true` (the assemblage gate in
// cmd/tellme); the tool itself simply reads and attaches. Round 063 (ADR 0033
// D4) makes its inline ceiling the SELECTED provider's resolved family ceiling.
type readImage struct{ maxBytes int }

// NewReadImageTool builds the `read_image` agent tool with the resolved inline
// ceiling (round 063; ADR 0033 D4) — the selected provider's family ceiling,
// resolved at the composition root. A non-positive ceiling (the parameterless
// default set never offers this tool, so it passes 0) falls back to the
// OpenAI-compatible ceiling, so a future `vision: true` wiring mistake cannot
// make every image refuse as "exceeds the 0 MiB limit" (PR #130 review nit).
func NewReadImageTool(maxBytes int) domaintools.Tool {
	if maxBytes <= 0 {
		maxBytes = openAIMediaCeiling
	}
	return readImage{maxBytes: maxBytes}
}

// Name is the wire-valid canonical identifier.
func (readImage) Name() string { return readImageToolName }

// Description is the model-facing summary.
func (readImage) Description() string {
	return "Read a local image file (JPEG, PNG, GIF, or WebP) and show it to the model. The selected provider must be able to see images."
}

// Contract declares the tool's protective per-call timeout — the local-reader
// class (a local file read; round-062 research D1).
func (readImage) Contract() domaintools.ToolContract {
	return domaintools.ToolContract{DefaultTimeout: readerDefaultTimeout}
}

// Parameters is the JSON-schema for the tool's arguments: the mandatory
// `filepath` + the mandatory `reason`, plus the two resource params the shared
// builder declares, so `required ⊆ properties` holds (round 031).
func (readImage) Parameters() json.RawMessage {
	return resourceSchema(`"filepath":{"type":"string","description":"The path to the image file to read."}`, `"filepath","reason"`, readerDefaultTimeout)
}

// Execute is the plain Tool contract — read_image must satisfy it to be
// registered. It delegates to ExecuteMedia and discards the media; the agent loop
// consumes the media through the tools.MediaTool capability instead (round 070;
// ADR 0040).
func (t readImage) Execute(ctx context.Context, arguments string, budget domaintools.ByteBudget) (string, error) {
	text, _, err := t.ExecuteMedia(ctx, arguments, budget)
	return text, err
}

// ExecuteMedia reads the named file, resolves its kind from the file's CONTENT
// (magic bytes — never the extension), checks the tool's resolved inline ceiling,
// and returns the image IN-BAND as a tools.MediaPart (round 070; ADR 0040), so the
// loop folds it onto a `user` message (ADR 0032 D5/D6) with no ambient context
// channel. A file that is too large, or not a supported picture, returns a LOUD
// recoverable result (nil error, no media) naming the problem; the image never
// reaches the request.
func (t readImage) ExecuteMedia(ctx context.Context, arguments string, _ domaintools.ByteBudget) (string, []domaintools.MediaPart, error) {
	if timedOut(ctx) {
		return timeoutMarker, nil, nil
	}
	var args struct {
		FilePath string `json:"filepath"`
	}
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return "", nil, fmt.Errorf("read_image: invalid arguments: %w", err)
	}
	if args.FilePath == "" {
		return "", nil, fmt.Errorf("read_image: filepath argument is required")
	}
	f, err := os.Open(args.FilePath)
	if err != nil {
		return "", nil, fmt.Errorf("read_image: failed to read file: %w", err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return "", nil, fmt.Errorf("read_image: failed to read file: %w", err)
	}
	if info.IsDir() {
		return "ERROR: the path is a directory; read_image expects an image file.", nil, nil
	}
	if info.Size() > int64(t.maxBytes) {
		return t.tooLargeResult(), nil, nil
	}
	// Read the whole file (bounded one byte past the ceiling so a racing growth
	// cannot exceed it silently).
	data, err := io.ReadAll(io.LimitReader(f, int64(t.maxBytes)+1))
	if err != nil {
		return "", nil, fmt.Errorf("read_image: failed to read file: %w", err)
	}
	if len(data) > t.maxBytes {
		return t.tooLargeResult(), nil, nil
	}
	mime, ok := imageMIME(data)
	if !ok {
		return notAPictureResult, nil, nil
	}
	if timedOut(ctx) {
		return timeoutMarker, nil, nil
	}
	media := []domaintools.MediaPart{{MIMEType: mime, Data: data}}
	return fmt.Sprintf("Successfully read image from %s (%s, %d bytes)", args.FilePath, mime, len(data)), media, nil
}

// tooLargeResult is the LOUD oversize refusal, naming the resolved limit (the
// ceiling is family-aware — ADR 0033 D4).
func (t readImage) tooLargeResult() string {
	return fmt.Sprintf("ERROR: the image is too large to send inline (it exceeds the %d MiB limit).", t.maxBytes>>20)
}

// imageMIME resolves the media type from the file's CONTENT (magic bytes) for
// the four formats DeepSeek documents — JPEG, PNG, GIF, WebP — or reports false
// for anything else. The name and any declared MIME are deliberately ignored
// (ADR 0032 D5).
func imageMIME(data []byte) (string, bool) {
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg", true
	case bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}):
		return "image/png", true
	case bytes.HasPrefix(data, []byte("GIF87a")), bytes.HasPrefix(data, []byte("GIF89a")):
		return "image/gif", true
	case len(data) >= 12 && bytes.HasPrefix(data, []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return "image/webp", true
	}
	return "", false
}
