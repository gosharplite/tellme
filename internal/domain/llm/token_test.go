package llm

import (
	"testing"

	"github.com/gosharplite/tellme/internal/domain/tools"
)

// TestEstimateTokensDeterministic pins the deterministic, offline estimator
// (round-009 research Decision 1): the same conversation always yields the same
// number; more content yields more.
func TestEstimateTokensDeterministic(t *testing.T) {
	msgs := []Message{{Role: "user", Content: "hello"}, {Role: "assistant", Content: "world!"}}
	first := EstimateTokens(msgs)
	for i := 0; i < 5; i++ {
		if got := EstimateTokens(msgs); got != first {
			t.Fatalf("EstimateTokens not deterministic: %d vs %d", got, first)
		}
	}
	if got := EstimateTokens(nil); got != 0 {
		t.Errorf("EstimateTokens(nil) = %d, want 0", got)
	}
	if first <= 0 {
		t.Errorf("EstimateTokens(msgs) = %d, want > 0", first)
	}
	more := EstimateTokens([]Message{{Role: "user", Content: "a substantially longer message body"}})
	less := EstimateTokens([]Message{{Role: "user", Content: "hi"}})
	if more <= less {
		t.Errorf("longer content must estimate more: %d vs %d", more, less)
	}
}

// TestEstimatePayloadCountsWireInputs pins the wire-faithful estimate (round-011
// research Decisions 4 & 5): it counts the persona, the tool declarations, and
// the conversation messages; it is deterministic; it grows with the wired
// payload; and it exceeds the conversation-messages-only estimate.
func TestEstimatePayloadCountsWireInputs(t *testing.T) {
	msgs := []Message{{Role: "user", Content: "hello"}}
	tools := []ToolDef{{Name: "list_files", Description: "list a directory", Parameters: []byte(`{"type":"object"}`)}}

	base := EstimatePayload("", nil, msgs)
	if base != EstimateTokens(msgs) {
		t.Errorf("empty persona + no tools must equal the message estimate: %d vs %d", base, EstimateTokens(msgs))
	}
	withPersona := EstimatePayload("be terse", nil, msgs)
	if withPersona <= base {
		t.Errorf("a persona must raise the estimate: %d vs %d", withPersona, base)
	}
	withTools := EstimatePayload("", tools, msgs)
	if withTools <= base {
		t.Errorf("tool declarations must raise the estimate: %d vs %d", withTools, base)
	}
	full := EstimatePayload("be terse", tools, msgs)
	if full <= withPersona || full <= withTools {
		t.Errorf("persona+tools must exceed each alone: %d", full)
	}
	if full <= EstimateTokens(msgs) {
		t.Errorf("the wire estimate must exceed the conversation messages alone: %d vs %d", full, EstimateTokens(msgs))
	}
	for i := 0; i < 5; i++ {
		if got := EstimatePayload("be terse", tools, msgs); got != full {
			t.Fatalf("EstimatePayload not deterministic: %d vs %d", got, full)
		}
	}
	if longer := EstimatePayload("a much longer persona instruction body here", tools, msgs); longer <= full {
		t.Errorf("a longer persona must estimate more: %d vs %d", longer, full)
	}
	if got := EstimatePayload("", nil, nil); got != 0 {
		t.Errorf("EstimatePayload empty = %d, want 0", got)
	}
}

// TestEstimateTokensCountsMedia pins round 062 (PR #129 fold F-062-2): the
// estimate RESPONDS to an attached media part — an image-bearing message
// estimates strictly more than the same message with no media, and strictly more
// as the image grows.
func TestEstimateTokensCountsMedia(t *testing.T) {
	base := []Message{{Role: "user", Content: "what is this?"}}
	small := []Message{{Role: "user", Content: "what is this?", Media: []tools.MediaPart{{MIMEType: "image/png", Data: make([]byte, 3000)}}}}
	large := []Message{{Role: "user", Content: "what is this?", Media: []tools.MediaPart{{MIMEType: "image/png", Data: make([]byte, 300000)}}}}

	b, s, l := EstimateTokens(base), EstimateTokens(small), EstimateTokens(large)
	if s <= b {
		t.Errorf("a media part must estimate more: %d vs %d", s, b)
	}
	if l <= s {
		t.Errorf("a larger image must estimate more: %d vs %d", l, s)
	}
}

// TestEstimateTokensCountsVideoLikeAnImage is the round-099 witness for spec
// FR-012 (clarify Q1; ADR 0069 D7): a VIDEO media part counts toward the
// pre-flight estimate by its base64 byte expansion EXACTLY as an equally sized
// image part — no duration term, no "unknown" marker, never skipped.
func TestEstimateTokensCountsVideoLikeAnImage(t *testing.T) {
	data := make([]byte, 6000)
	image := EstimateTokens([]Message{{Role: "user", Media: []tools.MediaPart{{MIMEType: "image/png", Data: data}}}})
	video := EstimateTokens([]Message{{Role: "user", Media: []tools.MediaPart{{MIMEType: "video/mp4", Data: data}}}})
	empty := EstimateTokens([]Message{{Role: "user"}})
	if video != image {
		t.Errorf("FR-012: a video part estimates %d tokens, an equally sized image part %d — they must be equal", video, image)
	}
	if video <= empty {
		t.Errorf("FR-012: a video part must count toward the estimate (got %d, the media-free message %d)", video, empty)
	}
}
