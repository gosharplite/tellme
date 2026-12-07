package steps

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"

	"github.com/gosharplite/tellme/tests/e2e/fakeprovider"
)

// Round 062 (ADR 0032) E2E steps: the image journey's Given/Then sentences.
func init() {
	registrars = append(registrars, func(ctx *godog.ScenarioContext) {
		ctx.Given(`^the workspace holds an image file "([^"]*)" that is a (\w+) picture$`, givenWorkspaceImage)
		ctx.Given(`^the workspace holds an image file "([^"]*)" larger than the image size limit$`, givenWorkspaceOversizeImage)
		ctx.Given(`^the workspace holds a file "([^"]*)" whose content is not a supported picture$`, givenWorkspaceNotAPicture)
		ctx.Given(`^a configured provider "([^"]*)" that can take images and whose endpoint asks tellme to read "([^"]*)" and then answers with "([^"]*)"$`, givenVisionProviderReadsImage)
		ctx.Given(`^a configured provider "([^"]*)" that can take images whose endpoint reports the offered tools and then answers with "([^"]*)"$`, givenVisionProviderReportsTools)
		ctx.Given(`^a configured provider "([^"]*)" that cannot take images whose endpoint reports the offered tools and then answers with "([^"]*)"$`, givenBlindProviderReportsTools)

		ctx.Then(`^the request carried the image file "([^"]*)"$`, thenRequestCarriedImage)
		ctx.Then(`^the image was attached as a "([^"]*)" picture$`, thenImageAttachedAs)
		ctx.Then(`^the request carried no image$`, thenRequestCarriedNoImage)
		ctx.Then(`^the request offered the read-image tool$`, thenOfferedReadImage)
		ctx.Then(`^the request offered no read-image tool$`, thenOfferedNoReadImage)
		ctx.Then(`^the tool result reported the image is too large$`, thenToolResultImageTooLarge)
		ctx.Then(`^the tool result reported the content is not a supported picture$`, thenToolResultNotAPicture)
	})
}

// imageBytes returns a minimal valid picture of the named kind (a real magic-byte
// header so the content sniffer resolves it).
func imageBytes(kind string) ([]byte, bool) {
	switch strings.ToUpper(kind) {
	case "PNG":
		return []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, 'I', 'H', 'D', 'R'}, true
	case "JPEG":
		return []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F'}, true
	case "GIF":
		return []byte("GIF89a\x01\x00\x01\x00"), true
	case "WEBP":
		return append([]byte("RIFF\x00\x00\x00\x00WEBP"), 0x00), true
	}
	return nil, false
}

// givenWorkspaceImage writes a small valid picture of the named kind into the
// run's working directory.
func givenWorkspaceImage(ctx context.Context, name, kind string) error {
	sc := scenarioFrom(ctx)
	data, ok := imageBytes(kind)
	if !ok {
		return fmt.Errorf("unsupported picture kind %q", kind)
	}
	return sc.writeWorkFile(name, string(data))
}

// givenWorkspaceOversizeImage writes a sparse picture larger than the 32 MiB
// inline ceiling into the run's working directory.
func givenWorkspaceOversizeImage(ctx context.Context, name string) error {
	sc := scenarioFrom(ctx)
	p := filepath.Join(sc.workDir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Write([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}); err != nil {
		return err
	}
	const over = 32<<20 + 1
	if _, err := f.Seek(int64(over-1), 0); err != nil {
		return err
	}
	_, err = f.Write([]byte{0})
	return err
}

// givenWorkspaceNotAPicture writes a file whose bytes are not a supported
// picture, whatever its name suggests.
func givenWorkspaceNotAPicture(ctx context.Context, name string) error {
	sc := scenarioFrom(ctx)
	return sc.writeWorkFile(name, "this is plainly not a picture")
}

// givenVisionProviderReadsImage arranges a vision-enabled provider whose fake
// scripts one `read_image` call (for {path}), then answers {answer}.
func givenVisionProviderReadsImage(ctx context.Context, provider, path, answer string) error {
	sc := scenarioFrom(ctx)
	f := sc.newFake()
	args, err := json.Marshal(map[string]any{
		"filepath": path,
		"reason":   "look at the picture",
	})
	if err != nil {
		return err
	}
	f.Script(
		fakeprovider.Reply{ToolName: "read_image", Arguments: string(args)},
		fakeprovider.Reply{Answer: unescapeText(answer)},
	)
	sc.scriptedAnswer = unescapeText(answer)
	sc.scriptedAnswerSet = true
	sc.scriptedTool = "read_image"
	sc.registerFake(provider, f)
	if err := sc.writeDefaultConfig(provider, map[string]string{provider: f.URL()}); err != nil {
		return err
	}
	return sc.setSelectedProviderVision(true)
}

// givenVisionProviderReportsTools arranges a vision-enabled provider whose fake
// reports the offered tool set then answers {answer}.
func givenVisionProviderReportsTools(ctx context.Context, provider, answer string) error {
	sc := scenarioFrom(ctx)
	f := sc.newFake()
	f.Answer(unescapeText(answer))
	sc.scriptedAnswer = unescapeText(answer)
	sc.scriptedAnswerSet = true
	sc.registerFake(provider, f)
	if err := sc.writeDefaultConfig(provider, map[string]string{provider: f.URL()}); err != nil {
		return err
	}
	return sc.setSelectedProviderVision(true)
}

// givenBlindProviderReportsTools arranges a provider WITHOUT vision whose fake
// reports the offered tool set then answers {answer}.
func givenBlindProviderReportsTools(ctx context.Context, provider, answer string) error {
	sc := scenarioFrom(ctx)
	f := sc.newFake()
	f.Answer(unescapeText(answer))
	sc.scriptedAnswer = unescapeText(answer)
	sc.scriptedAnswerSet = true
	sc.registerFake(provider, f)
	if err := sc.writeDefaultConfig(provider, map[string]string{provider: f.URL()}); err != nil {
		return err
	}
	return sc.setSelectedProviderVision(false)
}

// lastBody returns the most recent recorded request body across the scenario's
// fakes (the single fake every round-062 feature uses).
func lastBody(sc *scenarioContext) string {
	f := sc.onlyFake()
	if f == nil {
		return ""
	}
	return f.BodyAt(-1)
}

// recordedImage is one image block the fake provider recorded — decoded from
// EITHER wire shape (round 063 widens the round-062 helpers family-aware).
type recordedImage struct {
	mime string
	data []byte
}

// recordedImages extracts every image from a recorded request body on either
// family: the OpenAI-compatible inline `image_url` data URI, or the
// Vertex/Gemini `inlineData` blob whose `mimeType` starts with `image/` (round
// 099: a `video/*` `inlineData` part is not an image block). An image is either
// carried or it is not — no other shape exists.
func recordedImages(body string) []recordedImage {
	var out []recordedImage
	// OpenAI-compatible: messages[].content[] with an image_url data URI.
	var oai struct {
		Messages []struct {
			Content json.RawMessage `json:"content"`
		} `json:"messages"`
	}
	if json.Unmarshal([]byte(body), &oai) == nil {
		for _, m := range oai.Messages {
			var parts []struct {
				Type     string `json:"type"`
				ImageURL struct {
					URL string `json:"url"`
				} `json:"image_url"`
			}
			if json.Unmarshal(m.Content, &parts) != nil {
				continue
			}
			for _, p := range parts {
				if p.Type != "image_url" || p.ImageURL.URL == "" {
					continue
				}
				if img, ok := decodeDataURI(p.ImageURL.URL); ok {
					out = append(out, img)
				}
			}
		}
	}
	// Vertex/Gemini: contents[].parts[] with an inlineData blob.
	var vertex struct {
		Contents []struct {
			Parts []struct {
				InlineData *struct {
					MIMEType string `json:"mimeType"`
					Data     string `json:"data"`
				} `json:"inlineData"`
			} `json:"parts"`
		} `json:"contents"`
	}
	if json.Unmarshal([]byte(body), &vertex) == nil {
		for _, c := range vertex.Contents {
			for _, p := range c.Parts {
				if p.InlineData == nil || !strings.HasPrefix(p.InlineData.MIMEType, "image/") {
					continue
				}
				data, err := base64.StdEncoding.DecodeString(p.InlineData.Data)
				if err != nil {
					continue
				}
				out = append(out, recordedImage{mime: p.InlineData.MIMEType, data: data})
			}
		}
	}
	return out
}

// decodeDataURI decodes an inline `data:<mime>;base64,<data>` URI.
func decodeDataURI(uri string) (recordedImage, bool) {
	const marker = ";base64,"
	if !strings.HasPrefix(uri, "data:") {
		return recordedImage{}, false
	}
	i := strings.Index(uri, marker)
	if i < 0 {
		return recordedImage{}, false
	}
	mime := strings.TrimPrefix(uri[:i], "data:")
	data, err := base64.StdEncoding.DecodeString(uri[i+len(marker):])
	if err != nil {
		return recordedImage{}, false
	}
	return recordedImage{mime: mime, data: data}, true
}

// readImageToolResult returns the raw content of the folded-back `read_image`
// result on EITHER wire — the OpenAI-compatible `tool`-role message (matched by
// tool_call_id; PR #129 fold F-062-5a) or the Vertex `functionResponse` named
// read_image (round 063) — so the refusal Thens read the RIGHT authority.
func readImageToolResult(body string) (string, bool) {
	var req struct {
		Messages []struct {
			Role       string          `json:"role"`
			Content    json.RawMessage `json:"content"`
			ToolCallID string          `json:"tool_call_id"`
			ToolCalls  []struct {
				ID       string `json:"id"`
				Function struct {
					Name string `json:"name"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"messages"`
	}
	if json.Unmarshal([]byte(body), &req) == nil {
		callID := ""
		for _, m := range req.Messages {
			for _, tc := range m.ToolCalls {
				if tc.Function.Name == "read_image" {
					callID = tc.ID
				}
			}
		}
		if callID != "" {
			for _, m := range req.Messages {
				if m.Role == "tool" && m.ToolCallID == callID {
					var s string
					if err := json.Unmarshal(m.Content, &s); err == nil {
						return s, true
					}
					return string(m.Content), true
				}
			}
		}
	}
	// Vertex: a user turn's functionResponse named read_image.
	var vertex struct {
		Contents []struct {
			Parts []struct {
				FunctionResponse *struct {
					Name     string `json:"name"`
					Response struct {
						Content string `json:"content"`
					} `json:"response"`
				} `json:"functionResponse"`
			} `json:"parts"`
		} `json:"contents"`
	}
	if json.Unmarshal([]byte(body), &vertex) == nil {
		for _, c := range vertex.Contents {
			for _, p := range c.Parts {
				if p.FunctionResponse != nil && p.FunctionResponse.Name == "read_image" {
					return p.FunctionResponse.Response.Content, true
				}
			}
		}
	}
	return "", false
}

// thenRequestCarriedImage asserts the recorded request carries the named file's
// image bytes exactly (either wire shape; round 063 widens it family-aware).
func thenRequestCarriedImage(ctx context.Context, name string) error {
	sc := scenarioFrom(ctx)
	want, err := os.ReadFile(filepath.Join(sc.workDir, filepath.FromSlash(name)))
	if err != nil {
		return err
	}
	imgs := recordedImages(lastBody(sc))
	for _, img := range imgs {
		if string(img.data) == string(want) {
			return nil
		}
	}
	return fmt.Errorf("the request did not carry the image file %q (%d image block(s) recorded)", name, len(imgs))
}

// thenImageAttachedAs asserts the request's image block declares the MIME type.
func thenImageAttachedAs(ctx context.Context, mime string) error {
	sc := scenarioFrom(ctx)
	for _, img := range recordedImages(lastBody(sc)) {
		if img.mime == mime {
			return nil
		}
	}
	return fmt.Errorf("no image block declares the media type %q", mime)
}

// thenRequestCarriedNoImage asserts NO image block reached the request.
func thenRequestCarriedNoImage(ctx context.Context) error {
	sc := scenarioFrom(ctx)
	if imgs := recordedImages(lastBody(sc)); len(imgs) > 0 {
		return fmt.Errorf("the request carried %d image block(s)", len(imgs))
	}
	return nil
}

// thenOfferedReadImage asserts the offered tool set contains `read_image`.
func thenOfferedReadImage(ctx context.Context) error {
	sc := scenarioFrom(ctx)
	f := sc.onlyFake()
	if f == nil {
		return fmt.Errorf("no fake provider")
	}
	for _, n := range f.ToolNamesAt(-1) {
		if n == "read_image" {
			return nil
		}
	}
	return fmt.Errorf("read_image not offered; offered = %v", f.ToolNamesAt(-1))
}

// thenOfferedNoReadImage asserts the offered tool set contains no `read_image`.
func thenOfferedNoReadImage(ctx context.Context) error {
	sc := scenarioFrom(ctx)
	f := sc.onlyFake()
	if f == nil {
		return fmt.Errorf("no fake provider")
	}
	for _, n := range f.ToolNamesAt(-1) {
		if n == "read_image" {
			return fmt.Errorf("read_image was offered to a provider that cannot take images")
		}
	}
	return nil
}

// thenToolResultImageTooLarge asserts the read_image TOOL RESULT reports the
// image is too large (bound to that call's result, not any message — fold
// F-062-5a).
func thenToolResultImageTooLarge(ctx context.Context) error {
	sc := scenarioFrom(ctx)
	res, ok := readImageToolResult(lastBody(sc))
	if !ok {
		return fmt.Errorf("no read_image tool result in the recorded request")
	}
	if strings.Contains(res, "too large") {
		return nil
	}
	return fmt.Errorf("the read_image tool result did not report the image is too large: %q", res)
}

// thenToolResultNotAPicture asserts the read_image TOOL RESULT reports the
// content is not a supported picture (bound to that call's result — fold
// F-062-5a).
func thenToolResultNotAPicture(ctx context.Context) error {
	sc := scenarioFrom(ctx)
	res, ok := readImageToolResult(lastBody(sc))
	if !ok {
		return fmt.Errorf("no read_image tool result in the recorded request")
	}
	if strings.Contains(res, "not a supported picture") {
		return nil
	}
	return fmt.Errorf("the read_image tool result did not report a not-a-picture refusal: %q", res)
}
