# Research — agent video input: `read_video`, offered when a provider declares `VIDEO: true` (round 099)

**Plan Package**: `specs/plans/099-read-video-tool`
**Anchor issue**: [#212](https://github.com/gosharplite/tellme/issues/212) (lifts the `read_video` half of ADR 0032 **RF-062-4**)
**Truth owner**: `/axb-technical-research` — updates `specs/truth/techstack.md`
**Governance**: **ADR 0069** (new; written in this phase)

## Mandatory AIxBDD questions (Rule 1 / Rule 2 — answered by existing truth)

tellme is **not** an initial project: `specs/truth/techstack.md` already records the system's single end (a
line-oriented **CLI** with an opt-in TUI prompt), its BDD runner (**godog** over `specs/truth/features/cli/**`,
driving the **built binary** against hermetic fake providers), and its test strategy (**E2E** for the
contract, unit pins for unobservable claims, ADR 0012 hermetic). The operator stated no change this round, so
none of the three is re-asked.

## Problem (grounded, `dev` @ `d24223f`)

Every piece the capability needs exists for images and is **media-generic** except three seams:

1. **No tool and no key** — `read_image` (`internal/infrastructure/tools/image.go`) is the only media
   producer; `config.Provider` carries only `VISION`; `deps.ToolSetSpec{Sink, Vision, ProviderType}`.
2. **The OpenAI-compatible adapter labels every media part as an image** —
   `openai/client.go` `messageContent` emits `{"type":"image_url",…}` for **each** `MediaPart`, whatever its
   MIME; a `video/*` part would be sent mislabelled.
3. **The `--tool-usage` union** (`internal/cli/reporting.go` `renderToolUsage`) unions the base registry with
   the `Vision: true` registry only — a `VIDEO`-gated tool would be invisible.

Already generic and reused unchanged: `tools.MediaPart{MIMEType, Data}` + `tools.MediaTool`/`ExecuteMedia`
(ADR 0040); the loop's round-scoped media message, which appends each call's media **in call order** after all
the round's `tool` results (`internal/agent/agentloop.go`, ADR 0055) — so FR-011 needs no loop change; the
Gemini adapter's `inlineDataParts` (one `inlineData{mimeType,data}` per part); `llm.EstimateTokens`'s
per-part `estimateMediaTerm` (Q1 keeps it).

## Live-spec check (Bootstrap Agent Rule 12 — resolves spec FR-010's `NEEDS CLARIFICATION`)

Egress tested (HTTP 200/301), then fetched 2026-12-07:

| Source | Finding |
| --- | --- |
| Vertex discovery doc `aiplatform v1`, revision **20261201** | `GoogleCloudAiplatformV1Blob` = `{mimeType (required, "IANA standard MIME type"), data (required, bytes), displayName}` — described as *"used to represent images, audio, and video"*. `Part` carries an optional `videoMetadata {fps (default 1.0, range (0, 24]), startOffset, endOffset, contentLayers}` — **optional**; tellme sends none. |
| Vertex *video understanding* page (`docs.cloud.google.com/…/multimodal/video-understanding`) | Model table lists `video/mp4` **and** `video/webm` (also flv, quicktime, mpeg, mpg, wmv, 3gpp). Limits: *"each inline attachment (`inline_data`) can't exceed 256 MB on standard Gemini 3 and later models … the total compressed HTTP or gRPC request payload can't exceed 500 MiB"*; non-migrated Gemini 2.5 endpoints *"enforce legacy file size … limits"* (figures not stated). Default sampling 1 fps; 70 tokens/frame at default resolution on Gemini 3.x/4.x. |
| Gemini Developer API *video understanding* page (`aistudio.google.com/docs/video-understanding`) | *"suitable for shorter videos under 20MB total request size"*; *"Always use the Files API when the total request size … is larger than 20 MB"* (a later table says "< 100MB" — the page is internally inconsistent; the 20 MB prose is the binding conservative reading). |

**Conclusion (corrected 2026-12-07, PR #213 review item 12):** the **14 MiB** Gemini/Vertex ceiling bounds the
**video part**, and the part fits every documented bound: 14 MiB = 14,680,064 B → **19,573,420 B** in base64,
under the Developer API's 20 MB request bound (by **426,580 B**), under Vertex's 256 MB part / 500 MiB request on
migrated endpoints, and under the legacy ≈ 20 MB inline request bound it was originally derived from. It does
**not** bound the **request**: the persona, the tool declarations, the history, and any other media of the round
come on top — and the media message stays in the turn for its later rounds — so a request carrying a near-ceiling
video can still exceed the Developer API's 20 MB. That is the aggregate-bound gap ADR 0032 RF-062-3 / RF-062-8
already records; videos make it easier to reach (ADR 0069 §Forward **RF-069-6**). So: the live part bound is
**not lower** than 14 MiB, FR-010 stands, and D4's single ceiling table is kept. (A higher Vertex ceiling is
possible on migrated endpoints but would split the table by endpoint generation — ADR 0069 RF-069-1.) The
webm/mp4 acceptance is a **documented** fact; live acceptance of an actual tellme request is the non-gating
closeout spot-check (NFR-003).

## Decisions (this phase)

## Decision 1: Scope — a sibling media tool, not a generalised one

- **Decision**: Add `read_video` as a **new file** `internal/infrastructure/tools/video.go`, a sibling of
  `image.go`, implementing `tools.MediaTool` (`ExecuteMedia`) with `read_image`'s exact contract shape:
  required `filepath` + `reason`, the shared `resourceSchema` (30 s reader default, nil-error timeout result),
  the round-024 resource contract, `ERROR:`-prefixed recoverable refusals. `read_image` is untouched.
- **Rationale**: D2 (operator) — a new tool, `read_image` unchanged. A sibling keeps each tool's sniff and
  refusal text single-owned and its truth rows separate; the only shared piece is the ceiling table (D4).
- **Alternatives considered**:
  - A generic `read_media` replacing both — rejected by the operator in D2 (moves `read_image`'s truth, tests,
    and every skill that names it).
  - `read_image` also accepting video — rejected in D2 (changes a settled contract and its refusal text).

## Decision 2: The capability seam — `VIDEO` key + a `ToolSetSpec.Video` field

- **Decision**: `config.Provider` gains `Video bool \`yaml:"VIDEO"\`` beside `Vision`, documented with the
  same "declared, never inferred" wording. `deps.ToolSetSpec` gains a `Video bool` field. `assembleAgentTools`
  appends `read_image` when `spec.Vision`, **then** `read_video` when `spec.Video` — two independent
  conditions; the offered order is base set → `read_image` → `read_video`. The prompt path sets
  `Video: provider.Video` wherever it sets `Vision: provider.Vision`.
- **Rationale**: D1 (operator); ADR 0039 — a new capability is a **field**, never a positional argument (a
  positional signature such as `(sink, vision, video bool, providerType string)` would also trip ADR 0068's
  `verify-params` arm (a): four parameters with an adjacent run of two identical types). Independence follows from D1's
  rejected alternative ("video implies vision").
- **Alternatives considered**:
  - A `MEDIA: [image, video]` list — rejected by the operator in D1 (migrates every config's `VISION`).
  - Deriving `Video` inside the assembler from the label — violates "declared, never inferred" (I-4).

## Decision 3: One ceiling table, renamed for what it now owns

- **Decision**: Rename `ImageCeilingForFamily` → **`MediaCeilingForFamily`** and the constants
  `openAIImageCeiling`/`geminiImageCeiling` → `openAIMediaCeiling`/`geminiMediaCeiling` (same values: 32 MiB /
  14 MiB); rename `cmd/tellme`'s `resolveImageCeiling` → **`resolveMediaCeiling`**. Both tools' constructors
  take the resolved value; `NewReadVideoTool(maxBytes)` keeps `NewReadImageTool`'s non-positive fallback to
  the OpenAI-compatible ceiling. The refusal is
  `ERROR: the video is too large to send inline (it exceeds the N MiB limit).` — the image wording with
  "video". The bound is **inclusive** (a file of exactly N MiB is accepted), matching `read_image`.
- **Rationale**: D4 (operator) — one ceiling table, one owner. A name that says "image" while two tools read
  it is a small lie the next reader pays for; the rename is mechanical, same-package plus one
  composition-root call site and its pins.
- **Alternatives considered**:
  - Keep the `Image…` names with a doc comment — cheaper, but the identifier contradicts its second caller.
  - A separate video ceiling table — rejected by the operator in D4.

## Decision 4: MP4 sniff — an ISO-BMFF box walk that requires a video track (resolves spec EC-003; R-1)

- **Decision**: A file is `video/mp4` iff (1) its **first** box is `ftyp` (box type at bytes 4–7, a box size of
  at least 8), and (2) a bounded walk finds `moov → trak → mdia → hdlr` with **handler type `vide`** in at least
  one track. Any brand passes (QuickTime `qt  ` included — D4), because the brand is not what decides.
  **The walk's rules** (PR #213 review item 6 — the parser must not be tested only against fixtures written
  beside it):
  - **Box header.** A big-endian `uint32` size then a 4-byte type. `size == 1`: a `uint64` `largesize` follows
    (header 16 bytes). `size == 0`: the box extends to the end of its **parent** (the file, at top level).
    Every size is compared **as `uint64`** against the bytes remaining in the parent **before** any conversion
    to `int`; a size smaller than its own header, or larger than what remains, is a structural error.
  - **No allocation from a declared size.** The whole file is already in memory (it is attached on success),
    so the walk only **sub-slices** it; it never makes a buffer sized from a field it read.
  - **Scope.** Top level: skip every box by size, descending only into `moov` (front- or end-placed — `moov`
    after `mdat` is common, and the walk sees the whole file). Inside `moov` descend only into `trak`, inside
    `trak` only into `mdia`, inside `mdia` read the **direct** `hdlr` child only (QuickTime's `minf` holds a
    second, data-reference `hdlr` that must not be read). The depth is fixed at these four levels — no general
    recursion.
  - **`hdlr` is a FullBox**: header (8 or 16) + version/flags (4) + `pre_defined` (ISO) / component type
    (QuickTime) (4), so **`handler_type` sits at offset 16 from the start of an 8-byte-header box**. A `hdlr`
    too short to hold it is a structural error. Reading at offset 8 or 12 passes self-made fixtures and fails on
    every real file — hence the real-header fixtures in Decision 11.
  - **Early return.** The walk returns `video/mp4` at the **first** `vide` handler; it does not validate the
    rest of the file.
  - **Outcomes and labels** (Decision 6): a well-formed tree with no `vide` handler → `an MP4-family file with no
    video track` (HEIF/HEIC — no `moov`; an AVIF sequence — handler `pict`; M4A — `soun` only; an audio-only
    `isom` file); a structural error anywhere before a `vide` handler is found (a truncated box, an overrun, a
    malformed `ftyp`) → `unknown content`. A legacy QuickTime file whose first box is not `ftyp`
    (`wide`/`mdat`/`moov`) → `unknown content` (spec EC-009).
  - **Shape (ADR 0068).** The walker takes a small cursor struct (`buf`, `off`, `end`), not
    `(buf []byte, off, end, depth int)` — four parameters with an adjacent run of three `int`s would red
    `verify-params` arm (b).
- **Rationale**: Spec EC-003 — HEIF/HEIC and AVIF stills and M4A/M4B audio share the `ftyp` header with MP4.
  Brands cannot settle it: an audio-only file written by `ffmpeg -f mp4` carries the major brand `isom` and no
  video track, and an M4A's compatible brands include `isom`/`mp42`. The track handler is the only signal that
  answers "is there a video in it".
- **Alternatives considered**:
  - A **major-brand allow-list** (`isom`, `iso2`…, `mp41`, `mp42`, `avc1`, `M4V `, `qt  `, …) — accepts an
    audio-only `isom` file as `video/mp4`; fails EC-003 for the `song.mp4` acceptance row.
  - A **brand deny-list** (`heic`, `heix`, `mif1`, `msf1`, `avif`, `avis`, `M4A `, `M4B `, …) — same audio-only
    hole, and every new image/audio brand is a silent accept.
  - Header-only (`ftyp` → `video/mp4`), the issue's sketch — mislabels all three classes.
  - Accepting legacy QuickTime without a leading `ftyp` — widens the walk to a second entry layout for files
    no current encoder writes; refused instead (EC-009).

## Decision 5: WebM sniff — the EBML `DocType` **and** a video track (Q2; R-2)

- **Decision**: A file is `video/webm` iff (1) it starts with the EBML magic `1A 45 DF A3`, (2) the **EBML
  header element's** `DocType` child (ID `42 82`) equals `webm`, and (3) the following `Segment` (ID
  `18 53 80 67`) holds a `Tracks` element (`16 54 AE 6B`) with at least one `TrackEntry` (`AE`) whose
  `TrackType` (`83`) is **1 (video)**. **The read's rules** (PR #213 review items 2 and 6):
  - **Variable-length integers.** An element ID is 1–4 bytes, a size 1–8 bytes, the length given by the first
    byte's leading zeros; a first byte of `0x00` (a length over 8) is a structural error. Every size is compared
    **as `uint64`** against the bytes remaining in the parent before any conversion to `int`; no buffer is
    allocated from a declared size (sub-slice only).
  - **The header** is read only inside its own declared size, capped at 4 KiB; an unknown-size header is a
    structural error. Unknown header children are **skipped by size** — `Void` (`EC`) and `CRC-32` (`BF`) are
    legal anywhere. `DocType` is compared after **trimming trailing `0x00`** bytes (EBML strings may be
    NUL-padded).
  - **The Segment** may have an **unknown size** (all value bits set — what live recorders such as browser
    `MediaRecorder` write); it then extends to the end of the file. Its children are skipped by size until
    `Tracks` is found; the walk **stops at the first `Cluster`** (`1F 43 B6 75`) — `Tracks` must precede the
    media. Inside `Tracks`, each `TrackEntry` is read for its `TrackType`; the walk returns `video/webm` at the
    **first** video track. Any other unknown-size element is a structural error.
  - **Outcomes and labels** (Decision 6): `DocType` `matroska` → `a Matroska video`; `DocType` `webm` with no
    video track, or no `Tracks` before the first `Cluster` → `a WebM file with no video track`; a missing
    `DocType` or any structural error → `unknown content`.
- **Rationale**: `/axb-clarify` Q2 → 1 (operator) for the document type; the operator's PR-review decision R-2
  for the track — without it an Opus-only `.webm` passes as video while the MP4 rule refuses `song.mp4` for
  exactly that reason. `Tracks` sits near the start of every WebM (before the first `Cluster`), so the read
  stays small.
- **Alternatives considered**:
  - `DocType` only (the round's first design) — accepts audio-only WebM; superseded by R-2.
  - Accept any EBML file as `video/webm` — declined in Q2 (an MKV would be sent mislabelled).
  - Also accept Matroska as `video/x-matroska` — declined in Q2 (widens D4).
  - Scanning past `Cluster`s for a late `Tracks` — not legal WebM layout; refused instead.

## Decision 6: The refusal names the detected kind (spec FR-003)

- **Decision**: The size is checked **first** (spec EC-010: a file both too large and not a video gets the size
  refusal, `ERROR: the video is too large to send inline (it exceeds the N MiB limit).` — Decision 3). Then the
  kind: ISO-BMFF (Decision 4) → EBML (Decision 5) → `RIFF` + `AVI ` → the existing `read_image` picture sniff →
  unknown. An unsupported file yields
  `ERROR: the content is not a supported video (expected MP4 or WebM; found <kind>).` with `<kind>` from a
  **closed** set the sniff can actually tell apart: `a Matroska video` · `an AVI video` · `a picture`
  (JPEG/PNG/GIF/WebP) · `an MP4-family file with no video track` · `a WebM file with no video track` (R-2) ·
  `unknown content` (anything else — an empty or unreadable file, an EBML header without `DocType`, any
  structural error). The fixed prefix `the content is not a supported video` is the stable phrase the Thens key on.
- **Rationale**: Spec FR-003 asks the refusal to name the detected or unknown kind; a closed label set keeps it
  deterministic and testable, and reuses the image sniff instead of growing a second one. `read_image`'s own
  refusal (fixed text naming the *expected* kinds) is unchanged.
- **Alternatives considered**:
  - The `read_image` style — a fixed text naming only the expected kinds — does not meet FR-003's "naming the
    detected kind" for video, where the common mistakes (MKV, an audio file) are worth telling apart.
  - Naming every detectable container (MOV vs MP4 brands, OGG, FLV, …) — an open-ended list for no acceptance
    benefit.

## Decision 7: OpenAI-compatible wire — a `video_url` branch on the MIME type

- **Decision**: `messageContent` renders a part whose MIME starts with `video/` as
  `{"type":"video_url","video_url":{"url":"data:<mime>;base64,<data>"}}`; every other part keeps the
  `image_url` block. The data URI helper (`dataURI`) is shared. Text-only messages still return the plain
  string; image-only arrays are byte-identical (NFR-002).
- **Rationale**: FR-004. `video_url` with an inline `data:` URL is what the issue's live evidence used
  (llama.cpp `b13024` → HTTP 200, 3,080 prompt tokens) and the shape llama.cpp's server parses
  (`server-common.cpp`; vLLM's OpenAI-compatible server uses the same part type). The OpenAI API itself defines
  no video part — the capability is declared by the operator per provider (I-4), never assumed.
- **Alternatives considered**:
  - `input_video` — also accepted by llama.cpp, but `video_url` mirrors `image_url` and is the more widely
    implemented name among OpenAI-compatible servers.
  - Sending video as `image_url` — what today's code would do; servers that branch on the part type reject or
    mis-decode it.

## Decision 8: Gemini/Vertex wire — no change; the live spec confirms the shape

- **Decision**: No code change in `gemini/client.go`: a video part flows through `inlineDataParts` as
  `{"inlineData":{"mimeType":"video/mp4"|"video/webm","data":…}}`. No `videoMetadata` is sent (it is optional;
  the 1 fps default applies). A unit pin is added proving a `video/*` part serializes with its own `mimeType`
  (FR-009), so the "already generic" claim is witnessed rather than assumed. The comment above
  `inlineDataParts` that names "the shared `read_image` sniff" is updated to name both sniffs.
- **Rationale**: The Vertex `Blob` schema is MIME-generic and documented for video; `video/mp4` and
  `video/webm` are listed for every current model; the 14 MiB **part** fits every documented bound, while the
  whole request may not (live-spec conclusion above; RF-069-6).
- **Alternatives considered**:
  - Sending `videoMetadata.fps` — exposes a knob no requirement asks for; deferred (ADR 0069 §Forward).
  - Raising the Gemini ceiling toward 256 MB — would need an endpoint-generation split in the one table, and
    the legacy endpoints' figures are undocumented; deferred.

## Decision 9: Payload estimate unchanged; placement unchanged

- **Decision**: No change to `llm.EstimateTokens` / `estimateMediaTerm` (Q1 → 1) — a unit pin asserts a video
  part contributes exactly the same base64-expansion term an equally sized image part does (FR-012). No change
  to the loop's media fold: a unit pin asserts a round that reads an image then a video produces **one**
  trailing `user` message with both parts **in call order** (FR-011).
- **Rationale**: Q1 (operator); ADR 0055 is already media-type-agnostic. The pins turn "unchanged" into a
  witnessed claim.
- **Alternatives considered**:
  - A duration-based term or an "unknown" marker — declined in Q1.

## Decision 10: The `--tool-usage` union gains the video registry (RF-062-12's trigger)

- **Decision**: `renderToolUsage` unions the base registry with `ToolSetSpec{Vision: true, Video: true}` (one
  capability-maximal registry rather than one registry per capability), so `read_video` is listed with zero
  uses until recorded (FR-008). The E2E side's hand-kept `recordableToolNames()` duplicate is updated in the
  same change. ADR 0032 **RF-062-12** predicted exactly this cost ("a third capability would need the test
  side edited too"); its trigger has now fired once. This round **pays it by hand** (one line) and restates the
  item in ADR 0069 §Forward rather than building the shared enumerator — the enumerator is a refactor with no
  acceptance carrier of its own.
- **Rationale**: FR-008; the union authority stays "the same registries the prompt path builds".
- **Alternatives considered**:
  - Union three registries (base, vision-only, video-only) — same result, more calls; the maximal registry is
    the union by construction because the two gates only append.
  - Close RF-062-12 now with a shared enumerator — a structural refactor outside #212's scope.

## Decision 11: Verification — hermetic pins, the E2E carrier, synthetic and real-header fixtures

- **Decision**: The E2E contract carries the acceptance journey through the existing fake OpenAI-compatible
  and fake Gemini providers (they record the request; the Thens decode the `video_url`/`inlineData` part and
  compare to the fixture bytes). The E2E fixtures are **generated in the test helpers** as minimal synthetic
  files (the structures in the `chat/dsl.md` round-099 Given rows). The sniff's unit pins add **real encoder
  headers** (PR #213 review item 6): header-only slices — a few KB each, `mdat` / `Cluster` payload dropped —
  of files produced by **ffmpeg 7.0.2** (the static build on the dev host: libx264, libvpx-vp9, AAC, Opus):
  a faststart MP4 (`moov` before `mdat`), a default MP4 (`moov` after `mdat`, sliced to `ftyp` + `moov`), a
  QuickTime `.mov` (`-f mov`, brand `qt  `; a stand-in for a phone capture, disclosed as such), a fragmented-MP4
  init segment (`-movflags frag_keyframe+empty_moov`), an audio-only MP4 and an M4A, a VP9 WebM and an
  Opus-only WebM (EBML header + `Segment` up to the first `Cluster`). They **will be committed by Setup task
  T002** under `internal/infrastructure/tools/testdata/video/` (not yet on the branch), with the generator script beside them (`gen.sh`, recording the
  ffmpeg version and exact commands); **no gate runs ffmpeg** — the slices are static test inputs. Unit pins
  cover the sniff matrix (synthetic + real), the ceiling boundary both ways on both families, the `video_url`
  branch (reverting it to `image_url` reds), the Gemini `mimeType` pin, the image-only/text-only golden bodies,
  the estimate pin, the placement pin, the offered-set matrix (four `VISION`×`VIDEO` combinations against the
  production assembler), the reader resource contract (30 s default, nil-error timeout result), and the
  non-persistence of video in the history line. A **fuzz** target over both walkers, seeded with every
  fixture, guards against panics on arbitrary bytes.
- **Rationale**: NFR-001/NFR-003, SC-005; the round-062/063 verification shape. The walkers parse untrusted
  bytes, so a fuzz target is the cheapest guard against an out-of-range slice (a panic would take the turn
  down rather than refuse); real headers are the only guard against a parser and its fixtures sharing the same
  misreading (the `hdlr` offset).
- **Alternatives considered**:
  - Synthetic fixtures only (the round's first design) — the review showed a wrong `hdlr` offset passes them.
  - Committing whole sample videos (e.g. llama.cpp's `test-3.mp4`, 661,813 B) — bloats the repo and licenses a
    third-party asset; a header-only slice of a self-generated file carries the same structure.
  - A live endpoint in a gate — forbidden (ADR 0012); the live spot-check is a non-gating closeout step.

## Decision 12: Governance and model — ADR 0069; the domain model moves in the same PR

- **Decision**: **ADR 0069** records D1–D4, Q1–Q3, R-2, R-3, and Decisions 1–13, and **closes the `read_video` half of
  ADR 0032 RF-062-4** (`read_document` remains there). No existing ADR body is edited; ADR 0032's index row
  gains a pointer to 0069. `docs/domain-model/tellme.modelith.yaml` gains the `video` `ToolGate` value and a
  `Provider.video` attribute, the `Tool` definition names `read_video`, and a scenario *Reading a local video*
  is added — in the same PR (ADR 0041), re-rendered with `make modelith-render`.
- **Rationale**: The ADR is the durable home of the decisions and of this round's residuals (quality model:
  `residual-homed-on-a-durable-surface`); the product model describes the offered-tool surface, which changes.
- **Alternatives considered**:
  - Amending ADR 0032 in place — forbidden (ADR bodies stay verbatim; supersession is by a new ADR).

## Decision 13: No new dependency

- **Decision**: stdlib only (`encoding/binary` for the box sizes, `bytes`, `os` — the tool attaches raw bytes;
  base64 encoding stays in the two wire adapters);
  `go.mod`/`go.sum` unchanged.
- **Rationale**: The two walkers are small and bounded; an MP4/EBML library would be a large dependency for
  four box types and a handful of EBML elements.
- **Alternatives considered**:
  - `github.com/abema/go-mp4` / an EBML library — full parsers, far beyond the need; new supply-chain surface
    under `vulncheck`.

## Truth impact (owner summary → `truth-delta.md`)

`specs/truth/techstack.md`: **ADD** a *Video filesystem tool (`read_video`)* row; **MODIFY** the *Image
filesystem tool* row (its "video … not offered" sentence and the ceiling-table name), the *Provider entry
schema* row (`VIDEO`), the *Agent tool schemas* row (the second capability-gated tool), and the two *Image
content on the provider wire* rows (the OpenAI-compatible `video_url` branch; the Gemini/Vertex row's note that
video parts ride the same `inlineData` shape). **Added mid-round (2026-12-07):** **MODIFY** the *Dependency vulnerability scan* row's toolchain floor ≥ 1.26.10 → ≥ 1.26.11 — not a #212 decision but ADR 0066 RF-066-1 firing (`GO-2026-6859`), recorded as ADR 0069 RF-069-5. Interface feature truth is `/axb-dsl-refine`'s.

## Residual risks (non-blocking — homed in ADR 0069 §Forward)

- **OpenAI-compatible servers vary.** `video_url` is a de facto extension, not part of the OpenAI API; a
  server that declares nothing about video, or names the part differently, will reject the request — surfaced
  as today's provider error (Q3). Capability is the operator's declaration (I-4).
- **The 32 MiB OpenAI-compatible ceiling is untested for video** against real servers' request-body limits
  (llama.cpp's HTTP layer, reverse proxies); the issue's probe was 0.66 MB. An oversize-for-the-server request
  fails loudly at the provider, never silently.
- **No aggregate bound** across several media in one round (ADR 0032 RF-062-3/RF-062-8, unchanged) — videos
  make the gap easier to reach.
- **The payload estimate over-reports video** (≈ 70× on the issue's probe) — accepted in Q1; the measured line
  is correct.
- **History replay drops the video** (as for images, RF-062-6).
