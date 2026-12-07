# Functional Spec: agent video input — `read_video`, offered when a provider declares `VIDEO: true` (round 099)

**Plan Package**: `specs/plans/099-read-video-tool`

**Created Date**: 2026-12-07

**Status**: Draft — produced by `/axb-specify`. **Clarify CLOSED** for this skill: four decisions were taken by the operator before the issue was filed (D1–D4, recorded on [#212](https://github.com/gosharplite/tellme/issues/212) §2); `/axb-clarify` round 1 asked three more, one recommended option each — **Q1 → 1**, **Q2 → 1**, **Q3 → 1** (3 of the 5-question budget used). **`/axb-clarify-over-specs` pass (2026-12-07, PR [#213](https://github.com/gosharplite/tellme/pull/213) review `6214911422`):** the operator decided **R-2** and **R-3** (below) and the spec was reconciled with the later research (**R-1**); the three open markers were closed; no `/axb-clarify` round was needed (both new questions were answered on the PR). No `specs/truth/**` file is written by this skill.

**Branch base**: off `dev` `d24223f` (the session-90 closeout head).

**Anchor issue**: [#212](https://github.com/gosharplite/tellme/issues/212) — *"Agent video input: `read_video`, offered when a provider declares `VIDEO: true` (both families) — lifts ADR 0032 RF-062-4"*.

**Input**: User description: "Start a new aixbdd round, the goal is to close issue 212" (operator, 2026-12-07).

**Behaviour intent**: **ADD** — a new agent tool (`read_video`), a new provider capability key (`VIDEO`), and a new media content shape on the OpenAI-compatible wire (`video_url`); **MODIFY** — the offered-tool-set truth (a second capability-dependent tool), the `--tool-usage` recordable union, and the techstack sentence that says video is not offered. The Gemini/Vertex wire needs **no new shape** (its `inlineData` blob is already MIME-generic); its acceptance of video is a fact to verify live (Bootstrap Agent Rule 12). Text-only and image-only turns MUST stay byte-identical.

---

## Grounded in the current system *(measured 2026-12-07, `dev` @ `d24223f`)*

| Site | Current shape |
| --- | --- |
| `internal/config/config.go` | `Provider.Vision bool \`yaml:"VISION"\`` (round 062 / ADR 0032) — the only capability key; declared, never inferred. No `VIDEO` key. |
| `internal/app/deps/deps.go` `ToolSetSpec` | `{Sink, Vision bool, ProviderType string}` — a new capability is a **field**, never a positional argument (ADR 0039). |
| `cmd/tellme/deps.go` `assembleAgentTools` / `resolveImageCeiling` | Appends `read_image` when `spec.Vision`, with the family ceiling from `infratools.ImageCeilingForFamily(infrallm.Family(spec.ProviderType))`. |
| `internal/infrastructure/tools/image.go` | `read_image`: magic-byte sniff (JPEG/PNG/GIF/WebP), one ceiling table (`openAIImageCeiling` 32 MiB, `geminiImageCeiling` 14 MiB — the latter a conservative derivation from Vertex's ≈20 MB inline *request* bound), loud `ERROR:` refusals, media returned in-band via `tools.MediaTool` / `ExecuteMedia` (ADR 0040). |
| `internal/infrastructure/llm/openai/client.go` `messageContent` | A message with media becomes a content array; **every** media part is rendered as `{"type":"image_url","image_url":{"url":"data:…"}}` — no branch on the MIME type, so a video part would be mislabelled as an image today. |
| `internal/infrastructure/llm/gemini/client.go` `inlineDataParts` | One `{"inlineData":{"mimeType":…,"data":…}}` per media part — already MIME-generic. |
| `internal/domain/llm/token.go` `estimateMediaTerm` | A media part's pre-flight estimate is its base64 length over the bytes-per-token ratio. It feeds **only** the payload status line (`internal/cli/call_renderer.go`); no trim or refusal acts on it. |
| ADR 0055 (round 083) | A round's media ride **one** `user` message after **all** that round's `tool` results — media-type-agnostic. |
| `specs/truth/techstack.md` *Image filesystem tool* row | States "Video and document reads are **not** offered (video is unsupported by DeepSeek …)". |
| `docs/decisions/0032-agent-image-vision.md` §Forward | **RF-062-4** — `read_video` and `read_document` deferred. |

**The gap (grounded):** a model that reads video (issue §4: llama.cpp `b13024`, `modalities.video: true`, a 661,813 B / 10 s MP4 accepted with HTTP 200 and 3,080 prompt tokens) cannot be shown a video by tellme — there is no tool to read one, no config key to declare the capability, and the OpenAI-compatible adapter would label any media part as `image_url`.

---

## Settled design

| # | Decision | Source |
| --- | --- | --- |
| **D1** | A provider declares video with **`VIDEO: true`** — a second boolean beside `VISION`, default `false`, declared and never inferred. `VIDEO` does **not** imply `VISION` and vice versa. | operator, 2026-12-07 (issue §2) |
| **D2** | A **new tool `read_video(filepath, reason)`**, offered only when `VIDEO: true`. `read_image` is unchanged (contract, refusal text, truth). | operator (issue §2) |
| **D3** | **Both families**: OpenAI-compatible and Gemini/Vertex. | operator (issue §2) |
| **D4** | Formats **MP4** (ISO-BMFF, QuickTime-branded included) and **WebM**; the **existing family ceilings** reused (32 MiB OpenAI-compatible, 14 MiB Gemini/Vertex) — one ceiling table, one owner. | operator (issue §2) |
| **Q1** | The pre-flight **token estimate is unchanged**: a video counts by its base64 byte expansion, exactly as an image does. The over-estimate (≈220k estimated vs 3,080 measured for the issue's probe) is a disclosed property, not a defect — the estimate's contract is responsiveness, not accuracy (round-011 research Decision 5), and the measured line reports the true count the same turn. | `/axb-clarify` round 1, option 1 |
| **Q2** | WebM is told from Matroska by reading the EBML **`DocType`**: `webm` is accepted as `video/webm`; `matroska` (or any other / absent DocType) is a loud refusal naming the detected kind. | `/axb-clarify` round 1, option 1 |
| **Q3** | A provider that declares `VIDEO: true` but rejects a video surfaces **today's provider error unchanged** — no new hint line, no new chrome. A wrong declaration is the operator's, exactly as a wrong `VISION: true` is (round 062 edge case). | `/axb-clarify` round 1, option 1 |
| **R-1** | An MP4 is recognised by its **video track**, not its brand: a leading `ftyp` box **and** at least one track whose media handler is video. Any brand passes (QuickTime `qt  ` included); a still image or audio-only file in the same container family is refused. | `research.md` Decision 4 (brands cannot tell an audio-only `isom` file from a video) — reconciled here |
| **R-2** | A WebM must likewise **declare a video track** (a track whose type is video), not only the `webm` document type: an audio-only WebM is refused, the same rule as for MP4. | operator, 2026-12-07 (PR #213 review item 2) |
| **R-3** | The size refusal **names the selected family's limit in MiB** (32 on the OpenAI-compatible family, 14 on Gemini/Vertex), so a single global ceiling is observable as wrong. | operator, 2026-12-07 (PR #213 review item 3) |

**Non-negotiable invariants (carried from rounds 062/063/070/083):**

- **I-1** — **Text-only and image-only turns are byte-identical** to the pre-round request bodies on both families.
- **I-2** — **No security layer** (ADR 0061): `read_video` reads whatever path it is given; no path boundary, no consent gate.
- **I-3** — **The resource contract holds**: the universal required `reason` (round 056 / ADR 0025), the 30 s reader default, a nil-error timeout result (round 024).
- **I-4** — **Capability is declared, never guessed**: a provider without `VIDEO: true` is never offered `read_video`, so no turn can silently send a video to it.
- **I-5** — **The video is the file's own bytes**: no transcoding, frame extraction, trimming, or metadata stripping; the base64 payload equals the file byte-for-byte.

---

## User Scenarios & Testing *(required)*

### User Story 1 - the agent reads a local video with a video-capable OpenAI-compatible provider (Priority: P1)

As an operator running a self-hosted OpenAI-compatible model that reads video, I want the agent to be able to open a local MP4 or WebM and show it to the model, so that I can discuss a video with it the way I already discuss an image.

**Why this priority**: This is the operator value the issue exists for, and the OpenAI-compatible family is where the live evidence is (issue §4). It carries the `VIDEO` key it needs (FR-006), so it is deliverable on its own.

**Independent verification method**: With a fake OpenAI-compatible provider whose config entry carries `VIDEO: true`, script a turn whose model calls `read_video` on an MP4 fixture, then on a WebM fixture; capture the outgoing request and confirm one `video_url` part whose `data:` URI decodes to the file's bytes with the sniffed MIME type.

**Acceptance scenarios**:

1. **Given** the selected provider is OpenAI-compatible with `VIDEO: true`, **When** the model calls `read_video` on a local MP4, **Then** the round's media message carries exactly one `video_url` part whose URL is `data:video/mp4;base64,…` decoding to the file's bytes, and the turn completes.
2. **Given** the same provider, **When** the model calls `read_video` on a local WebM, **Then** the part's URL is `data:video/webm;base64,…`.
3. **Given** the same provider, **When** the model calls `read_video` on a PNG, a text file, an MKV, or an AVI, **Then** the tool result is a loud `ERROR:` naming the detected or unknown kind, nothing is attached, and the turn continues.
4. **Given** the same provider, **When** the model calls `read_video` on a video larger than 32 MiB, **Then** the tool result is a loud `ERROR:` naming the limit, emitted before any request carries the media.

**Functional Requirements (FR)**:

- **FR-001**: tellme MUST offer a `read_video` agent tool with a required `filepath` argument and the universal required `reason` argument, whose declaration is well-formed (`required ⊆ properties`, round 031) and carries the reader resource contract (30 s default, nil-error timeout result). [Verification Intent: observable → acceptance scenario 1]
- **FR-002**: `read_video` MUST resolve the kind from the file's **content**, never its name or a declared MIME: a file whose first box is `ftyp` **and** that holds at least one **video track** → `video/mp4`, whatever its brand (QuickTime-branded included; R-1); a file with the EBML signature (`1A 45 DF A3`) whose document type is `webm` **and** that declares at least one **video track** → `video/webm` (Q2, R-2). [Verification Intent: observable → acceptance scenarios 1, 2]
- **FR-003**: Any other content — an unrecognised kind, a Matroska or other document type, a missing document type, an MP4-family or WebM file with no video track (EC-003, EC-008), an image, text, or an empty file — MUST be a loud recoverable `ERROR:` tool result naming the detected or unknown kind; nothing is attached. [Verification Intent: observable → acceptance scenario 3]
- **FR-004**: On the OpenAI-compatible wire, a `video/*` media part MUST be serialized as `{"type":"video_url","video_url":{"url":"data:<mime>;base64,<bytes>"}}`; an `image/*` part MUST stay `image_url`. [Verification Intent: observable → acceptance scenarios 1, 2]
- **FR-005**: A video larger than the selected provider's family ceiling (32 MiB on the OpenAI-compatible family; inclusive at the limit) MUST be a loud recoverable `ERROR:` naming **that family's** limit in MiB (R-3), emitted before any request carries it — never truncated, partially sent, or sent anyway (D4). [Verification Intent: observable → acceptance scenario 4]
- **FR-006**: The provider config MUST accept a boolean `VIDEO` key, default `false`; tellme MUST NOT infer video capability from a model name, a family, `VISION`, or a served-API probe (D1). [Verification Intent: observable → User Story 2 acceptance scenarios 1, 2]

**Non-Functional Requirements (NFR)**:

- **NFR-001**: The video path MUST be pinned hermetically at the adapter: removing the `video_url` branch (falling back to `image_url`) MUST turn a unit pin red. [Verification Intent: unobservable → unit pin (a falsifiability witness over the captured request body, no network)]

---

### User Story 2 - the video capability is declared, independent, and honestly reported (Priority: P2)

As an operator, I want `read_video` to appear only for providers I have declared as video-capable — independently of `VISION` — so that a text-only or image-only model is never handed a video and the tool surface stays a truthful function of my config.

**Why this priority**: It is the safety net for Story 1 (I-4) and keeps the tool surface truthful. It is demonstrable on its own from the offered tool list and the `--tool-usage` report — no video needs to be read — so it is ordered after the story that delivers the reading.

**Independent verification method**: Assemble the production tool registry under each combination of `VISION` and `VIDEO` and assert the offered set; run `--tool-usage` and assert the union lists `read_video`.

**Acceptance scenarios**:

1. **Given** a provider with no `VIDEO` key (or `VIDEO: false`), **When** tellme assembles the offered tools, **Then** `read_video` is not offered.
2. **Given** a provider with `VIDEO: true` and no `VISION`, **When** tellme assembles the offered tools, **Then** `read_video` is offered and `read_image` is not.
3. **Given** a provider with both `VISION: true` and `VIDEO: true`, **When** tellme assembles the offered tools, **Then** both `read_image` and `read_video` are offered.
4. **Given** any configuration, **When** the operator runs `tellme --tool-usage`, **Then** the report's recordable union lists `read_video`.

**Functional Requirements (FR)**:

- **FR-007**: The offered tool set MUST include `read_video` **iff** the selected provider declares `VIDEO: true`, and `read_image` **iff** it declares `VISION: true` — the two gates independent. [Verification Intent: observable → acceptance scenarios 1, 2, 3]
- **FR-008**: The `--tool-usage` recordable union MUST include `read_video` regardless of the selected provider (the ADR 0032 F-062-1 precedent for `read_image`). [Verification Intent: observable → acceptance scenario 4]

---

### User Story 3 - the same video read works on the Gemini/Vertex family (Priority: P3)

As an operator using a Gemini/Vertex model that reads video, I want `read_video` to work there too, so that the capability does not depend on which family I selected (D3).

**Why this priority**: Required by D3, but the adapter shape already exists (`inlineDataParts` is MIME-generic); the round's risk here is a live-service fact, not new behaviour.

**Independent verification method**: With a fake Gemini provider carrying `VIDEO: true`, script a `read_video` call on an MP4 and capture the request: one `inlineData` part with `mimeType: video/mp4` whose data decodes to the file.

**Acceptance scenarios**:

1. **Given** the selected provider is Gemini/Vertex with `VIDEO: true`, **When** the model calls `read_video` on a local MP4, **Then** the round's media message carries exactly one `inlineData` part with `mimeType: video/mp4` decoding to the file's bytes.
2. **Given** the same provider, **When** the model calls `read_video` on a video larger than 14 MiB, **Then** the tool result is a loud `ERROR:` naming the 14 MiB limit, emitted before any request carries it.
3. **Given** a Gemini/Vertex provider with or without `VIDEO: true`, **When** tellme assembles the offered tools, **Then** `read_video` is offered exactly when `VIDEO: true` (FR-007 holds on this family too).

**Functional Requirements (FR)**:

- **FR-009**: On the Gemini/Vertex wire, a `video/*` media part MUST be serialized as an `inlineData` blob carrying its sniffed `mimeType` and the file's base64 bytes. [Verification Intent: observable → acceptance scenario 1]
- **FR-010**: The Gemini/Vertex family ceiling (14 MiB, inclusive) MUST apply to `read_video` exactly as to `read_image` — the same single ceiling table (D4). Resolved by the live-spec check (`research.md`, ADR 0069): the 14 MiB **part** fits every documented inline bound; the **whole request** may still exceed the Gemini Developer API's 20 MB request bound once the persona, tool declarations, history and other media are added (a 14 MiB part leaves 426,580 B) — a recorded residual (ADR 0069 §Forward; ADR 0032 RF-062-3/8), not a requirement. [Verification Intent: observable → acceptance scenario 2]

---

### Edge Cases

- **EC-001**: When a file is exactly at the family ceiling, it MUST be accepted; one byte over MUST be the loud refusal (both families). [Verification Intent: unobservable → unit pin (boundary both ways, per family)]
- **EC-002**: When a file is a Matroska (`DocType` `matroska`) or an EBML file whose `DocType` cannot be found in the header, `read_video` MUST refuse it loudly naming the kind (Q2). [Verification Intent: observable → User Story 1 acceptance scenario 3]
- **EC-003**: When a file starts with an `ftyp` box but holds no video track — a still image (HEIF/HEIC, AVIF) or audio-only content (M4A/M4B, or an audio-only file with a generic brand) — `read_video` MUST refuse it loudly, naming it as an MP4-family file with no video track, rather than label it `video/mp4` (R-1). [Verification Intent: observable → User Story 1 acceptance scenario 3; unobservable → unit pin over the sniff for the variants not in Gherkin]
- **EC-004**: When the file is empty, truncated before its magic bytes, or unreadable, `read_video` MUST return a loud recoverable error and attach nothing. [Verification Intent: unobservable → unit pin]
- **EC-005**: When a `read_video` call carries no renderable `reason`, it MUST be refused before it executes (the universal gate, round 056). [Verification Intent: unobservable → unit pin (the universal gate is tool-agnostic; `/axb-dsl-refine` added no reason-gate Example, so a pin proves `read_video` is not special-cased)]
- **EC-006**: When a stale history names `read_video` but the selected provider does not declare `VIDEO`, the loop's existing "tool not available" path MUST apply unchanged. [Verification Intent: unobservable → unit pin]
- **EC-007**: When a provider declares `VIDEO: true` but rejects the video (e.g. a llama.cpp server without ffmpeg), the failure MUST surface as today's provider error — frozen phrase and exit code unchanged, no added hint (Q3). [Verification Intent: observable → `reading-a-local-video.feature` (a rejecting-endpoint Example reusing the provider-failure Thens, plus one Then asserting no `VIDEO` hint)]
- **EC-008**: When a WebM file declares no video track (e.g. audio only), `read_video` MUST refuse it loudly rather than label it `video/webm` (R-2). [Verification Intent: observable → User Story 1 acceptance scenario 3]
- **EC-009**: When a QuickTime file does not start with an `ftyp` box (a legacy layout whose first box is `wide`, `mdat`, or `moov`), `read_video` MUST refuse it as unknown content — D4's "QuickTime included" covers only files with a leading `ftyp`. [Verification Intent: unobservable → unit pin]
- **EC-010**: When a file is both too large and not a supported video, the size refusal MUST win (the size is checked before the content is read). [Verification Intent: unobservable → unit pin]

## Requirements *(required)*

### Global Requirements

#### Functional Requirements

- **FR-011**: When one tool round reads both an image and a video, the round's single media message (ADR 0055) MUST carry both parts **in call order**, after all of that round's `tool` results, on either family. [Verification Intent: observable → the picture-then-video Examples in `reading-a-local-video.feature`, one per family]
- **FR-012**: A video part MUST count toward the pre-flight payload estimate by its base64 byte expansion, exactly as an image part does — no duration term, no "unknown" marker; the payload status line's wording is unchanged (Q1). [Verification Intent: unobservable → unit pin over the payload estimate with a video part]

#### Non-Functional Requirements

- **NFR-002**: Text-only and image-only turns MUST produce request bodies **byte-identical** to the pre-round shape on both families (I-1). [Verification Intent: unobservable → unit pin (golden request bodies, both adapters)]
- **NFR-003**: Every gate check for this round MUST be hermetic — fake providers and fixture files only; no network, no credential, no live endpoint (ADR 0012). A live spot-check against a real video-reading endpoint is a non-gating closeout step. [Verification Intent: unobservable → the repository's existing no-network gate + the E2E contract running offline]
- **NFR-004**: Video media MUST NOT be persisted with the turn — the history step stores the tool's text result only, as for images (round 062). [Verification Intent: unobservable → unit pin over the persisted history line]

### Key Entities *(required if the feature involves data)*

- **The video media part** — a media part whose MIME type is `video/mp4` or `video/webm`; the same in-flight shape images use, never persisted.
- **The provider video capability (`VIDEO`)** — the per-provider declaration that a video may be sent; independent of `VISION`.
- **The offered tool set** — now a function of **two** independent capabilities (`VISION` → `read_image`, `VIDEO` → `read_video`).
- **The video content sniff** — a leading `ftyp` box + a video track → `video/mp4`; the EBML signature + document type `webm` + a video track → `video/webm`; anything else is refused with the kind it found.
- **The family ceiling table** — the one table both media tools read (32 MiB / 14 MiB); the size refusal names the selected family's figure (R-3).
- **The tool capability gate (domain model)** — gains a `video` value beside `vision` and `none`.

## Success Criteria *(required)*

### Measurable Outcomes

- **SC-001**: With `VIDEO: true` on each family, a turn that calls `read_video` on an MP4 completes and its captured request carries the video (decoded bytes == file bytes; sniffed MIME) — 2 of 2 families. [Verification Intent: observable → User Story 1 scenario 1, User Story 3 scenario 1]
- **SC-002**: Each of the ten refusal fixtures (PNG, text, empty, MKV, EBML without a document type, AVI, HEIC, M4A, audio-only MP4, audio-only WebM) yields a loud `ERROR:` and zero attached media. [Verification Intent: observable → User Story 1 scenario 3; unobservable → unit pin for the fixtures not in Gherkin]
- **SC-003**: Every one of the four `VISION`×`VIDEO` combinations offers exactly the expected tools, asserted against the production assembler. [Verification Intent: observable → User Story 2 scenarios 1–3]
- **SC-004**: Text-only and image-only request bodies are byte-identical to the pre-round goldens on both families (0 differing bytes). [Verification Intent: unobservable → unit pin]
- **SC-005**: Each changed behaviour (the `video_url` branch, the `VIDEO` gate, the sniff, the ceiling) has a reproduced falsifiability witness — reverting it turns a named check red. [Verification Intent: unobservable → `[WITNESS]` pins scheduled by `/axb-tasks`]
- **SC-006**: The full local quality gate (static checks, the E2E contract, the race detector) is green; the Gherkin/DSL topology audit reports 0 errors / 0 warnings; the domain model shows no drift; no dependency is added. [Verification Intent: unobservable → the full local gate run + the advisory topology audit]

## Assumptions

- **A1**: This is a **plain line-oriented CLI** round with no new TUI surface — `/axb-ui-plan` is skipped; `/axb-api-plan` is **NOOP** (no HTTP endpoint surface); `/axb-data-plan` is expected **NOOP** (the in-memory `MediaPart` type is reused unchanged — a MIME value, not a new shape).
- **A2**: Expected truth impact: `specs/truth/techstack.md` (the *Image filesystem tool* row's "video is not offered" sentence → a video tool row; the config-key and wire rows), `specs/truth/features/cli/chat/offering-the-agent-tools.feature` + `chat/dsl.md` (MODIFY), and a new `specs/truth/features/cli/chat/reading-a-local-video.feature` (ADD).
- **A3**: A **new ADR, 0069**, records D1–D4 and Q1–Q3 and **closes the `read_video` half of ADR 0032 RF-062-4**; `read_document` remains in RF-062-4. No existing ADR body is edited.
- **A4**: The domain model is load-bearing (ADR 0041): `docs/domain-model/tellme.modelith.yaml` gains the `video` `ToolGate` value and the `Provider.video` attribute in the same PR.
- **A5**: Frames are sampled **server-side** (issue §4); tellme sends the file whole (I-5).
- **A6**: Gate checks do not need decodable video: the E2E fixtures are small synthetic files carrying the structures the sniff reads, and the sniff's unit pins also use a few KB of **real encoder headers** (header-only slices of files written by common encoders) so the parser is not only tested against fixtures written beside it.

## Out of scope

- Audio input; documents (`read_document` stays in ADR 0032 RF-062-4).
- Fetching video from a URL; any upload / Files-API leg (ADR 0032 RF-062-2's class).
- Client-side frame extraction, transcoding, or trimming (I-5).
- A CLI `--video <path>` attachment (ADR 0032 RF-062-5's class).
- A duration- or sampling-aware token estimate (Q1 declined it).
- A `VIDEO`-naming hint on provider rejection (Q3 declined it).
- Matroska (`video/x-matroska`) or any format beyond MP4/WebM (Q2, D4).
- Windows; a security/consent layer (settled exclusions, ADR 0061).
