# Tasks: agent video input — `read_video`, offered when a provider declares `VIDEO: true` (round 099)

**Plan Package**: `specs/plans/099-read-video-tool`
**Core Inputs**: `spec.md`, `plan.md`, `research.md`, `truth-delta.md`, `specs/truth/techstack.md`, `specs/truth/data/**` (NOOP), `specs/truth/features/**`; no `specs/truth/contracts/**` (none exists — NOOP) and no `ui/**` (UI plan skipped)
**Anchor**: [#212](https://github.com/gosharplite/tellme/issues/212) · **ADR 0069** · revised 2026-12-07 for the [PR #213](https://github.com/gosharplite/tellme/pull/213) review (`6214911422`)

## Task Binding Contract

- Every **development task** corresponds to an `ADD` / `MODIFY` / `DELETE` row in `truth-delta.md`; the `NOOP` rows (`/axb-api-plan`, `/axb-data-plan`, the techstack's other rows, the inspected-unchanged features) contribute **no** task.
- Every decided `research.md` Decision (1–13) and every changed `specs/truth/techstack.md` row is referenced by a task's `Read` or delivered by a task (Pre-Delivery sweep §1).
- Every atomic effect claim distilled from the spec's FR / NFR / SC / EC and its invariants I-1…I-5 is bound to a `[BDD-GREEN]` or a `[WITNESS]` task; none is `accepted-unwitnessed` (ledger §2).
- Ordering constraints are declared with `Dependencies: T###`.
- Setup / Foundational tasks derived from research Decisions need no truth-delta row.
- Phase 3 aligns the test layer with the latest truth **before** any product behaviour is written.
- Truth references use `specs/truth/**` paths; plan references are relative to this package.
- **Hermetic only** (ADR 0012): no task dials a real host or uses a real credential; no gate runs ffmpeg. The live spot-check against a real video-reading endpoint is a **non-gating closeout step**, not a task.
- **Template extension (recorded, not hidden):** the template has no slot for the same-PR domain-model update ADR 0041 requires, nor for the round's closing full-gate run; both sit in **Phase 5**, after every feature and witness phase, and carry no product behaviour.

## Phase 1: Setup

**Goal**: the technical environment this round newly depends on — a patched Go toolchain for the `vulncheck` gate, and ffmpeg-generated **real** encoder headers for the sniff's unit pins (research Decision 11). No DSL semantics, no product behaviour.

- [X] T001 Confirm the Go toolchain floor (≥ 1.26.11)
  - Read:
    - `specs/truth/techstack.md` -> *Dependency vulnerability scan* row (the ≥ 1.26.11 floor; ADR 0069 RF-069-5)
  - The user-scoped SDK was bumped 2026-12-07 (`~/sdk/go1.26.11`; `~/.local/bin/go` and `~/.local/bin/gofmt` wrappers). Verify `go version` reports ≥ 1.26.11 and `gofmt` resolves to the same SDK; `go.mod`'s `go` directive stays `1.26`.
  - Smoke-test: `make vulncheck` → "No vulnerabilities found." Stop and report if it reds (a newer advisory is a new RF-066-1 event, not this task's to fix silently).

- [X] T002 Generate the real-header video fixtures
  - Read:
    - `research.md` -> Decisions 4, 5, 11
    - `specs/truth/techstack.md` -> *Video filesystem tool (`read_video`)* row (the fixture sentence)
  - Write `internal/infrastructure/tools/testdata/video/gen.sh` (records `ffmpeg -version`, every command, and the slicing) and run it once with the dev host's ffmpeg 7.0.2 (`~/bin/ffmpeg`) on a 1-second synthetic source (`-f lavfi testsrc` / `sine`): a faststart MP4 (`-movflags +faststart`, libx264), a default MP4 (`moov` after `mdat`), a QuickTime `.mov` (`-f mov`, brand `qt  `), an fMP4 init segment (`-movflags frag_keyframe+empty_moov`), an audio-only MP4 (AAC, `-f mp4`), an M4A (`-f ipod`), a VP9 WebM, and an Opus-only WebM. Commit **header-only slices**: MP4 family = the `ftyp` box + the `moov` box (the `mdat` payload dropped; for the `moov`-at-end file, `ftyp` and `moov` concatenated); WebM = the EBML header + the `Segment` up to its first `Cluster`. Each slice ≤ 16 KiB; a `README.md` beside them names provenance (self-generated, no third-party asset; the `.mov` is a stand-in for a phone capture).
  - Smoke-test: `ffprobe` on the **un-sliced** outputs shows the expected streams (video present / absent); the slices exist and are below the size cap. No gate invokes `gen.sh`.

## Phase 2: Foundational

**Goal**: the compile-level seams, the renamed ceiling owner, a `read_video` touchpoint skeleton, and the E2E harness helpers Phase 3 builds on — with **no** observable behaviour change.

- [X] T003 Add the capability fields: `config.Provider.Video` (`yaml:"VIDEO"`) and `deps.ToolSetSpec.Video`
  - Read:
    - `research.md` -> Decision 2
    - `specs/truth/techstack.md` -> *Provider entry schema* row (the round-099 `VIDEO` sentence)
    - `internal/config/config.go` (the `Vision` field and its doc comment) · `internal/app/deps/deps.go` (`ToolSetSpec`)
  - Only do: add `Video bool \`yaml:"VIDEO"\`` beside `Vision` with the "declared, never inferred; independent of `VISION`" doc comment; add `Video bool` to `ToolSetSpec` with a doc comment naming `read_video` (ADR 0069 D1). Default false — every existing config parses unchanged.
  - Do not: read the field anywhere (no assembler gate, no prompt-path wiring, no union change); add a positional parameter anywhere (ADR 0039 / ADR 0068 arm (a)).

- [X] T004 Rename the ceiling table to its media owner (behaviour-neutral)
  - Read:
    - `research.md` -> Decision 3
    - `specs/truth/techstack.md` -> *Image filesystem tool (`read_image`)* row (the `MediaCeilingForFamily` sentence)
    - `internal/infrastructure/tools/image.go` · `internal/infrastructure/tools/image_test.go` · `cmd/tellme/deps.go` · `cmd/tellme/deps_test.go` · `internal/app/deps/deps.go` · `internal/infrastructure/llm/gemini/client.go`
  - Only do: `ImageCeilingForFamily` → `MediaCeilingForFamily`, `openAIImageCeiling`/`geminiImageCeiling` → `openAIMediaCeiling`/`geminiMediaCeiling` (values unchanged: 32 MiB / 14 MiB), `resolveImageCeiling` → `resolveMediaCeiling`; rename the pins `TestImageCeilingForFamily` → `TestMediaCeilingForFamily`, `TestCompositionResolvesTheFamilyAwareImageCeiling` → `…MediaCeiling`, `TestResolveImageCeilingPinsTheFamilyAwareConsumption` → `TestResolveMediaCeiling…`; update every doc comment that names the old identifiers or calls the table an image table (`internal/app/deps/deps.go` `ProviderType`, `cmd/tellme/deps.go`, the `gemini/client.go` comment above `inlineDataParts` naming "the shared `read_image` sniff"). `go test ./...` green before and after with identical counts.
  - Do not: change a value, a refusal text, or any `read_image` behaviour; touch the `MediaTool` comment's "sole producer" sentence in `internal/domain/tools/tools.go` (it becomes false only when `read_video` exists — Phase 4A updates it).

- [X] T005 Add the `read_video` touchpoint skeleton
  - Dependencies: T004
  - Read:
    - `research.md` -> Decisions 1, 4 (the cursor-struct shape note)
    - `internal/infrastructure/tools/image.go` (the sibling's constructor, `Name`, `Contract`, schema via `resourceSchema`, `MediaTool`/`ExecuteMedia`)
  - Only do: create `internal/infrastructure/tools/video.go` with `NewReadVideoTool(maxBytes int) domaintools.Tool` (non-positive `maxBytes` falls back to `openAIMediaCeiling`), `Name()` = `read_video`, `Contract()` = `ToolContract{DefaultTimeout: readerDefaultTimeout}`, a schema built through `resourceSchema` requiring `filepath` and `reason`, and an `ExecuteMedia` that returns the recoverable result `ERROR: read_video is not implemented yet.` with no media. Imports: `domain/tools` + stdlib only (no new import edge).
  - Do not: sniff, check the ceiling, read the file, attach media, or register the tool in any assembler (the offered set must not change in this phase).

- [X] T006 [P] Add the E2E config writers for `VIDEO`
  - Read:
    - `specs/truth/features/cli/chat/dsl.md` -> `## Given (round 099)` (the `config` defaults of the provider rows)
    - `tests/e2e/steps/scenario_context.go` (`setSelectedProviderVision`) · `tests/e2e/steps/step_r065_multi.go` (`arrangeGemini(sc, provider, answer string, vision bool, replies ...)`)
  - Only do: add `setSelectedProviderVideo(bool)` beside the `VISION` mutator (same shared default-config writer, one key line); give the Gemini writer a way to declare `VIDEO` without widening `arrangeGemini`'s positional list (an options struct or a sibling `arrangeGeminiSpec` — a second adjacent `bool` would red `verify-params` arm (a)); keep every existing caller's behaviour identical.
  - Do not: register any step; change any existing step's behaviour.

- [X] T007 [P] Add the E2E video fixture builders and recorded-media decoders
  - Read:
    - `research.md` -> Decisions 4, 5, 11
    - `specs/truth/features/cli/chat/dsl.md` -> `## Given (round 099)` (the `Content` defaults) and `## Then (round 099)` (the `Channel` / `Authoritative State` cells, incl. the follow-up-request and `tool_call_id` / function-name binding)
    - `tests/e2e/steps/step_r062_image.go` (`imageBytes`, `recordedImages`, `decodeDataURI`, `readImageToolResult`)
  - Only do: create `tests/e2e/steps/video_fixtures.go` — synthetic builders for MP4 (`ftyp` + `moov/trak/mdia/hdlr` with `handler_type` `vide` at **offset 16**), WebM (EBML header `DocType webm` + `Segment` → `Tracks` → `TrackEntry` `TrackType` 1), and the refusal structures (EBML `DocType matroska`; `RIFF`…`AVI `; `ftyp heic` + `meta`, no `moov`; `ftyp` + `moov` with a `soun` handler only; EBML `webm` with only a `TrackType` 2 entry; a PNG signature; ASCII text) plus a sparse-extend helper; create `tests/e2e/steps/video_recorded.go` — `recordedVideos(body)` (`video_url` parts and `inlineData` parts whose `mimeType` starts with `video/`, both wires) and `readVideoToolResult(body)` (the `read_video` result in the **follow-up** request, bound by `tool_call_id` on the OpenAI-compatible wire and by the `functionResponse` name **plus its position in call order** on the Vertex wire — the name alone is ambiguous if a step makes two `read_video` calls).
  - Do not: register any step; edit `step_r062_image.go` (its `recordedImages` filter is a Phase 3 ALIGN).

## Phase 3: Test Alignment & Implementation

**Goal**: Align the automated tests of the DSL used by this round's Feature with the latest truth; including the sentences changed in truth-delta, and the sentences used by this round's Feature that have no stepdef yet. Write no product behavior.

**DSL Reference**:
- Each sentence belongs to exactly one authoritative `dsl.md`: the same-module `specs/truth/features/cli/chat/dsl.md`, or the interface root `specs/truth/features/cli/dsl.md`. Do not scan other modules.
- This round's **new and modified** sentences all live in `specs/truth/features/cli/chat/dsl.md` (`## Given (round 099)`, `## Then (round 099)`, the three round-062 image Then rows, and the `the review shows every tool with no uses` row). The reused rows — the interface-root rows (`the operator has a runnable tellme installation`, `the runtime home is "{home}"`, `the operator starts tellme with the prompt "{prompt}"`, `tellme exits successfully`, `tellme refuses to proceed`, `tellme explains on stderr that "{reason}"`) and the module rows `tellme prints the provider's answer "{answer}"`, `tellme exits with the provider error code`, `the workspace holds an image file "{name}" that is a {kind} picture`, `a configured provider "{provider}" that can take images whose endpoint reports the offered tools and then answers with "{answer}"`, `the request offered (no) read-image tool`, `the tool usage already records that …`, `the operator reviews how the tools have been used`, `the review shows the tool "{tool}" was never used` — already have step definitions with unchanged semantics: **not listed**.
- **Explicitly not listed:** the `the request offered exactly the agent tools` row is a truth-delta MODIFY of **prose only** (one added sentence; its `Set` cell and its step's semantics are unchanged; the round-090 doc-consistency test binds the `Set` cell). Rule 3 lists no unchanged-semantics sentence; T033 confirms the no-op.
- How to read: match the task title's sentence to that row, taking the row's `StepDef Implementation Semantics` column as the test code semantics (`STANDARDS.md` §4). Every Then opens with `Must-check` (§5.2) — a marker, not a channel. This module's rows use `How` / `State landing` / `Write-back` for Given and `Authoritative State` / `Stderr` / `Should Not Happen` for Then.
- `truth-delta.md` only tells whether this sentence is ADD / MODIFY / DELETE. Semantics follow that `dsl.md` row; do not invent from feature wording or old stepdefs.

**Markers**:
- `[BDD-ALIGN]`: `MODIFY`. Change the existing tests per that `dsl.md` row so they express the latest implementation semantics.
- `[BDD-RED]`: `ADD`, or sentences used by this round's Feature with no stepdef yet. Write the stepdef per that `dsl.md` row; when done the sentence runs, failing only on assertions or product behaviour — never undefined.
- (No `[BDD-REMOVE]` — `truth-delta.md` has no `DELETE`.) All markers touch only the test layer.

**Shared Must Read**:
- `specs/truth/features/cli/chat/dsl.md` -> `## Given (round 099)` · `## Then (round 099)` · the round-099 note · the three round-062 image Then rows · the `the review shows every tool with no uses` row
- `truth-delta.md` -> the `/axb-dsl-refine` ADD / MODIFY rows
- `tests/e2e/steps/register.go` (`registrars` / `init()` self-registration) · `tests/e2e/steps/step_r062_image.go` · `tests/e2e/steps/step_r063_image.go` · the T006 / T007 helpers

**Boundary**:
- One DSL sentence per task. New sentences each get their **own** file `tests/e2e/steps/step_r099_tNNN_<slug>.go` registering one step via `init()` (Zero Shared Edits).
- **Shared files (sequential, not parallel):** T032–T034 all edit `tests/e2e/steps/step_r062_image.go` — run them **in order, T032 → T033 → T034**, in one subagent; T035 alone edits `tests/e2e/steps/tool_usage.go`.
- Change only that sentence's stepdef / assertion / directly dependent helpers. Write no product code.
- Review launches a subagent; all of this round's Test Scopes (Phases 4A / 4B) must have no undefined or ambiguous steps, failing only on assertions or product behaviour. Fix and review again until clean. Phase 4 stays locked until it passes.

**Parallel Hint**:
- T008–T031 and T035 each get one independent subagent; the T032 → T033 → T034 chain is one more (sequential inside, same file). T036 starts its review subagent only after all return.

- [X] T008 [P] [BDD-RED] `the workspace holds a video file "{name}" in the {format} format`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t008_given_video_file.go` (new) · `tests/e2e/steps/video_fixtures.go`
- [X] T009 [P] [BDD-RED] `the workspace holds a video file "{name}" larger than every video size limit`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t009_given_video_over_every_limit.go` (new)
- [X] T010 [P] [BDD-RED] `the workspace holds a video file "{name}" larger than the Gemini video size limit but within the other limit`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t010_given_video_over_gemini_limit.go` (new)
- [X] T011 [P] [BDD-RED] `the workspace holds a file "{name}" whose content is "{content}"`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t011_given_unsupported_content.go` (new) — the regex requires the quotes, so it cannot match the round-062 `… whose content is not a supported picture`; all seven `{content}` values
- [X] T012 [P] [BDD-RED] `a configured provider "{provider}" that can take videos and whose endpoint asks tellme to read the video "{path}" and then answers with "{answer}"`
  - Dependencies: T006 · Read: `tests/e2e/steps/step_r099_t012_given_video_provider_reads.go` (new) — `Reply{ToolName: "read_video", Arguments: {filepath, reason}}` then the answer; `VIDEO: true`, no `VISION`
- [X] T013 [P] [BDD-RED] `a configured provider "{provider}" that can take videos whose endpoint reports the offered tools and then answers with "{answer}"`
  - Dependencies: T006 · Read: `tests/e2e/steps/step_r099_t013_given_video_provider_reports.go` (new)
- [X] T014 [P] [BDD-RED] `a configured provider "{provider}" that can take images and videos whose endpoint reports the offered tools and then answers with "{answer}"`
  - Dependencies: T006 · Read: `tests/e2e/steps/step_r099_t014_given_both_provider_reports.go` (new)
- [X] T015 [P] [BDD-RED] `a configured provider "{provider}" that can take neither images nor videos whose endpoint reports the offered tools and then answers with "{answer}"`
  - Dependencies: T006 · Read: `tests/e2e/steps/step_r099_t015_given_neither_provider_reports.go` (new)
- [X] T016 [P] [BDD-RED] `a configured provider "{provider}" that can take images and videos and whose endpoint asks tellme, in one step, to read the image "{image}" and then the video "{video}" and then answers with "{answer}"`
  - Dependencies: T006 · Read: `tests/e2e/steps/step_r099_t016_given_picture_then_video_step.go` (new) — one `Reply{Tools: [read_image, read_video]}` in that order
- [X] T017 [P] [BDD-RED] `a configured provider "{provider}" that can take videos and whose endpoint asks tellme to read the video "{path}" and then rejects the request that carries it`
  - Dependencies: T006 · Read: `tests/e2e/steps/step_r099_t017_given_video_provider_rejects.go` (new) — second reply `Reply{ErrorStatus: 400}` with the **pinned** body from the row
- [X] T018 [P] [BDD-RED] `a configured Gemini provider "{provider}" that can take videos and whose endpoint asks tellme to read the video "{path}" and then answers with "{answer}"`
  - Dependencies: T006 · Read: `tests/e2e/steps/step_r099_t018_given_gemini_video_reads.go` (new) · `tests/e2e/steps/step_r063_image.go`
- [X] T019 [P] [BDD-RED] `a configured Gemini provider "{provider}" that can take videos whose endpoint answers with "{answer}"`
  - Dependencies: T006 · Read: `tests/e2e/steps/step_r099_t019_given_gemini_video_answers.go` (new)
- [X] T020 [P] [BDD-RED] `a configured Gemini provider "{provider}" that cannot take videos whose endpoint answers with "{answer}"`
  - Dependencies: T006 · Read: `tests/e2e/steps/step_r099_t020_given_gemini_no_video_answers.go` (new)
- [X] T021 [P] [BDD-RED] `a configured Gemini provider "{provider}" that can take images and videos and whose endpoint asks tellme, in one step, to read the image "{image}" and then the video "{video}" and then answers with "{answer}"`
  - Dependencies: T006 · Read: `tests/e2e/steps/step_r099_t021_given_gemini_picture_then_video.go` (new) · `tests/e2e/steps/step_r065_multi.go` (the Vertex multi-call reply)
- [X] T022 [P] [BDD-RED] `the request carried the video file "{name}"`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t022_then_carried_video.go` (new) · `tests/e2e/steps/video_recorded.go`
- [X] T023 [P] [BDD-RED] `the video was attached as a "{mime}" video`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t023_then_video_mime.go` (new)
- [X] T024 [P] [BDD-RED] `the request carried no video`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t024_then_no_video.go` (new) — scan **every** recorded request body
- [X] T025 [P] [BDD-RED] `the request offered the read-video tool`
  - Read: `tests/e2e/steps/step_r099_t025_then_offered_read_video.go` (new) · `tests/e2e/steps/step_r062_image.go` (`thenOfferedReadImage` — the either-wire tool-array read and `required ⊆ properties`)
- [X] T026 [P] [BDD-RED] `the request offered no read-video tool`
  - Read: `tests/e2e/steps/step_r099_t026_then_offered_no_read_video.go` (new)
- [X] T027 [P] [BDD-RED] `the tool result reported the video is too large for the {limit} MiB limit`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t027_then_video_too_large.go` (new) — the `ERROR:` prefix, "too large", and `{limit}` MiB, read from the bound follow-up result
- [X] T028 [P] [BDD-RED] `the tool result reported the content is not a supported video`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t028_then_not_a_video.go` (new)
- [X] T029 [P] [BDD-RED] `the refusal named what it found as "{found}"`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t029_then_found_kind.go` (new) — the exact `found <kind>` tail (ADR 0069 D6)
- [X] T030 [P] [BDD-RED] `the step showed the picture "{image}" and then the video "{video}" together after the results`
  - Dependencies: T007 · Read: `tests/e2e/steps/step_r099_t030_then_picture_then_video.go` (new) · `tests/e2e/steps/step_r083_media_round.go` — both wire shapes per the row
- [X] T031 [P] [BDD-RED] `tellme says nothing about the video setting`
  - Read: `tests/e2e/steps/step_r099_t031_then_no_video_hint.go` (new) — captured `Stderr` has no case-sensitive whole-word `VIDEO`; nothing else asserted
- [X] T032 [BDD-ALIGN] `the request carried the image file "{name}"` (shared file — first of T032→T034)
  - Read: `tests/e2e/steps/step_r062_image.go` (`recordedImages`: on the Vertex wire keep only `inlineData` parts whose `mimeType` starts with `image/`)
- [X] T033 [BDD-ALIGN] `the image was attached as a "{mime}" picture` (shared file — after T032)
  - Dependencies: T032 · Read: `tests/e2e/steps/step_r062_image.go` — confirm it reads through the filtered `recordedImages`; also confirm (no edit) that `the request offered exactly the agent tools` still passes unchanged
- [X] T034 [BDD-ALIGN] `the request carried no image` (shared file — after T033)
  - Dependencies: T033 · Read: `tests/e2e/steps/step_r062_image.go`
- [X] T035 [P] [BDD-ALIGN] `the review shows every tool with no uses`
  - Dependencies: T005 · Read: `tests/e2e/steps/tool_usage.go` (`recordableToolNames`) — append `infratools.NewReadVideoTool(0)` exactly as the capability-maximal registry appends it (ADR 0069 D10; RF-069-4 — the hand-kept duplicate)
- [X] T036 subagent review (phase quality gate)
  - Dependencies: T008–T035
  - Run `go test -count=1 ./tests/e2e/ -godog.paths=<repo>/specs/truth/features/cli/chat/reading-a-local-video.feature,<…>/offering-the-agent-tools.feature,<…>/accounting-for-the-tool-use.feature,<…>/reading-a-local-image.feature` (the suite's selection flag, `tests/e2e/suite_test.go`): **zero undefined / ambiguous steps**; every failure attributable to an assertion or the not-yet-implemented product; `reading-a-local-image.feature` stays **green** (the image-row filter must not change an image result). Re-run the topology audit (0 errors / 0 warnings).

## Phase 4A: ADD Feature File - cli/chat/reading-a-local-video.feature

**Goal**: make the new interface truth green — the `read_video` sniff, ceiling, and in-band media; the `VIDEO` gate in the assembler and the prompt path; the OpenAI-compatible `video_url` branch; the Gemini path proven unchanged.

**Shared Must Read**:
- `specs/truth/features/cli/chat/reading-a-local-video.feature` -> `Feature: Reading a local video with the agent`
- `specs/truth/features/cli/chat/dsl.md` -> `## Given (round 099)`, `## Then (round 099)`, the round-099 note
- `truth-delta.md` -> `/axb-technical-research` ADD (*Video filesystem tool*) + MODIFY rows; `/axb-dsl-refine` ADD rows
- `research.md` -> Decisions 1–9 (Decisions 4–6 hold the walkers' safety rules — read them in full)
- `specs/truth/techstack.md` -> *Video filesystem tool (`read_video`)* · *Agent tool schemas* · *Image content on the provider wire (OpenAI-compatible)* · *Image content on the provider wire (Gemini/Vertex)* rows

**Boundary**:
- Product touchpoints only: `internal/infrastructure/tools/video.go`, `cmd/tellme/deps.go` (`assembleAgentTools`: append `read_video` iff `spec.Video`, after `read_image`), the prompt path that builds the `ToolSetSpec` (`Video: provider.Video` wherever `Vision: provider.Vision` is set), `internal/infrastructure/llm/openai/client.go` (`messageContent`: `video/*` → `video_url`), and the `internal/domain/tools/tools.go` `MediaTool` comment ("`read_image` is the sole producer" → both producers).
- No change to `internal/agent/agentloop.go`, `internal/domain/llm/token.go`, or `internal/infrastructure/llm/gemini/client.go` code (research Decisions 8–9) — if Green seems to need one, stop and report upstream.
- The walkers take a cursor struct, not `(buf []byte, off, end, depth int)` (`verify-params` arm (b)); the refusal texts are exactly research Decisions 3 (size) and 6 (kind); the `found` labels are the closed set.

**Test Scope**:
- `specs/truth/features/cli/chat/reading-a-local-video.feature`

- [X] T037 [BDD-GREEN] Make the Test Scope all green
  - Dependencies: T036
- [X] T038 [BDD-REFACTOR] Under the green light, extract the shared "stat → ceiling refusal → read" prelude of `read_image` and `read_video` into one unexported helper in `internal/infrastructure/tools` (each tool keeps its own sniff and refusal texts), and give the MP4 box walk and the EBML read one shared bounds-checked cursor
  - Dependencies: T037

## Phase 4B: MODIFY Feature Files - cli/chat/offering-the-agent-tools.feature + cli/chat/accounting-for-the-tool-use.feature

**Goal**: the offered-set feature pins `read_video` under `VIDEO: true`; the tool-usage review lists `read_video` (its new Example and the modified union row).

**Shared Must Read**:
- `specs/truth/features/cli/chat/offering-the-agent-tools.feature` -> `Feature: Offering the agent tools`
- `specs/truth/features/cli/chat/accounting-for-the-tool-use.feature` -> `Feature: Accounting for how the tools are used`
- `specs/truth/features/cli/chat/dsl.md` -> the `the request offered exactly the agent tools` row (its round-099 sentence; the `Set` cell unchanged) · the `the review shows every tool with no uses` row
- `truth-delta.md` -> `/axb-dsl-refine` MODIFY rows
- `research.md` -> Decision 10

**Boundary**:
- Product touchpoint: `internal/cli/reporting.go` `renderToolUsage` — union the base registry with `ToolSetSpec{Vision: true, Video: true}`.
- The round-090 doc-consistency test binding the `Set` cell to the base assembler must stay green untouched.

**Test Scope**:
- `specs/truth/features/cli/chat/offering-the-agent-tools.feature`
- `specs/truth/features/cli/chat/accounting-for-the-tool-use.feature`

- [X] T039 [BDD-GREEN] Make the Test Scope all green
  - Dependencies: T037
- [X] T040 [BDD-REFACTOR] Under the green light, give the capability-maximal `ToolSetSpec` one named constructor used by `renderToolUsage` and the `cmd/tellme` tests; table-drive the capability test over the four `VISION`×`VIDEO` combinations; and make `TestAgentToolSchemasAreWellFormed` and `TestAgentToolDeclarationsSurviveTheGeminiProjection` iterate the **capability-maximal** registry (today they see only the base set, so neither `read_image` nor `read_video` is schema-checked there)
  - Dependencies: T039

## Phase 4W: Witness Pins - unobservable claims of round 099

**Goal**: bind every normative claim no Gherkin step can observe to a discriminating unit pin, and prove each pin can fail.

**Shared Must Read**:
- `specs/truth/techstack.md` -> *Video filesystem tool (`read_video`)* · both *Image content on the provider wire* rows
- `spec.md` -> FR-001, FR-010, FR-011, FR-012, NFR-001, NFR-002, NFR-004, EC-001, EC-003, EC-004, EC-005, EC-006, EC-008, EC-009, EC-010, SC-003, SC-004, invariants I-2, I-5
- `truth-delta.md` -> `/axb-technical-research` ADD + MODIFY rows
- `research.md` -> Decisions 3–9, 11

**Boundary**:
- Unit / fuzz tests only, hermetic (no network, no `time.Sleep`). Each task's DoD: the pin is green; applying its **Falsifier** turns it red **with a failure message that names the claim**; reverting turns it green again. Record the red output in the task's completion note.
- No product change beyond what a red pin proves missing (a pin red on delivered code is a product defect — fix the product, not the pin).

- [X] T041 [WITNESS] A video media part counts toward the pre-flight estimate exactly as an equally sized image part
  - Dependencies: T037 · Read: `spec.md` -> FR-012 · `research.md` -> Decision 9
  - Test Scope: `internal/domain/llm/token_test.go`
  - Falsifier: make `EstimateTokens` skip media whose MIME starts with `video/` → red.
  - Target: `internal/domain/llm/token.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `token_test.go:101: FR-012: a video part estimates 4 tokens, an equally sized image part 2008 — they must be equal`
- [X] T042 [WITNESS] Text-only and image-only request bodies are byte-identical to the pre-round goldens on both families
  - Dependencies: T037 · Read: `spec.md` -> NFR-002, SC-004 · `specs/truth/techstack.md` -> both wire rows
  - Test Scope: `internal/infrastructure/llm/openai/client_test.go` · `internal/infrastructure/llm/gemini/client_image_test.go` (extend `TestRequestBody_MediaFreeIsByteIdentical`; image-only goldens captured from the **pre-round** tree, `dev` `d24223f`)
  - Falsifier: render **every** media part as `video_url` → the OpenAI image-only golden reds; add a `videoMetadata` key to every Gemini media part → the Gemini image-only golden reds.
  - Target: `openai/client.go` `messageContent` · `gemini/client.go` `inlineDataParts`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `openai client_image_test.go:148: NFR-002: the image-only request body drifted from the pre-round golden (every media part rendered as video_url)`
    - red: `gemini client_image_test.go:455: NFR-002: the image-only Gemini body drifted from the pre-round golden (videoMetadata added)`
- [X] T043 [WITNESS] A `video/*` part is serialized as a `video_url` part on the OpenAI-compatible wire
  - Dependencies: T037 · Read: `spec.md` -> NFR-001, FR-004 · `research.md` -> Decision 7
  - Test Scope: `internal/infrastructure/llm/openai/client_test.go`
  - Falsifier: revert the branch so a `video/mp4` part renders as `image_url` → red.
  - Target: `internal/infrastructure/llm/openai/client.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `client_image_test.go:169: NFR-001: the video part type = image_url, want video_url (a video must never ride an image_url block)`
- [X] T044 [WITNESS] A `video/*` part is serialized as an `inlineData` blob carrying its own `mimeType` on the Gemini/Vertex wire
  - Dependencies: T037 · Read: `spec.md` -> FR-009 · `research.md` -> Decision 8
  - Test Scope: `internal/infrastructure/llm/gemini/client_image_test.go`
  - Falsifier: hard-code `mimeType` to `image/png` in `inlineDataParts` → red.
  - Target: `internal/infrastructure/llm/gemini/client.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `client_image_test.go:473: FR-009: the video/mp4 part did not serialize as {"inlineData":{"data":"GkXfowE=","mimeType":"video/mp4"}}`
- [X] T045 [WITNESS] One tool round that reads an image then a video yields exactly one trailing `user` media message, after all the round's `tool` results, parts in call order
  - Dependencies: T037 · Read: `spec.md` -> FR-011 · `research.md` -> Decision 9
  - Test Scope: `internal/agent/agentloop_media_test.go` (two fake `MediaTool`s)
  - Falsifier: prepend each call's media (`roundMedia = append(media, roundMedia...)`) → the order assertion reds.
  - Target: `internal/agent/agentloop.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `agentloop_media_test.go:198: FR-011: media parts out of call order: "video/mp4" then "image/png", want image/png then video/mp4`
- [X] T046 [WITNESS] A persisted turn that read a video stores only the tool's text result — no video bytes in `history.jsonl`
  - Dependencies: T037 · Read: `spec.md` -> NFR-004 · `specs/truth/data/data-model.dbml` -> `history_step`
  - Test Scope: `internal/agent/agentloop_media_test.go`
  - Falsifier: write the base64 of the call's media into `history.Step.Result` → red.
  - Target: `internal/agent/agentloop.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `agentloop_media_test.go:222: NFR-004: the persisted steps carry the video bytes: [..."result":"Successfully read videoVIDEO-BYTES-MARKER-099"...]`
- [X] T047 [WITNESS] Each family's ceiling is inclusive, and the size refusal wins over the kind
  - Dependencies: T037 · Read: `spec.md` -> EC-001, EC-010, FR-005, FR-010 · ADR 0069 D4, D6
  - Test Scope: `internal/infrastructure/tools/video_test.go` (sparse fixtures) — exactly N MiB accepted, N MiB + 1 refused naming N, for N = 32 and 14; a 40 MiB Matroska file gets the **size** refusal
  - Falsifier: `>` → `>=` (the at-limit case reds); swap the two ceilings (the per-family cases red); sniff before the size check (the Matroska case reds).
  - Target: `internal/infrastructure/tools/video.go` · `MediaCeilingForFamily`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `(>= at the ceiling) video_test.go:186: EC-001 openai: a file of exactly 32 MiB must be accepted whole, got "ERROR: the video is too large ... 32 MiB limit)."`
    - red: `(ceilings swapped) video_test.go:190: R-3 openai: the ceiling is 14680064 bytes, want exactly 32 MiB — the first run of this falsifier did NOT red: the pin derived N from the table; fixed to assert the literal figures`
    - red: `(kind before size) video_test.go:196: EC-010: a 40 MiB Matroska file must get the SIZE refusal, got "... found unknown content)."`
- [X] T048 [WITNESS] The sniff matrix — synthetic and **real-encoder** headers
  - Dependencies: T002, T037 · Read: `spec.md` -> EC-003, EC-004, EC-008, EC-009, FR-002, FR-003 · `research.md` -> Decisions 4–6, 11
  - Test Scope: `internal/infrastructure/tools/video_test.go` — **real** (T002 slices): faststart MP4, `moov`-at-end MP4, `-f mov` (`qt  `), fMP4 init → `video/mp4`; audio-only MP4, M4A → `an MP4-family file with no video track`; VP9 WebM → `video/webm`; Opus-only WebM → `a WebM file with no video track`. **Synthetic** rows: `largesize` box; size-0 last box; HEIC (`ftyp heic` + `meta`); AVIF sequence (`pict`); Matroska; EBML without `DocType`; `DocType` with trailing NULs; `Void`/`CRC-32` header children; unknown-size `Segment`; `Cluster` before `Tracks`; a `0x00` vint lead byte; `RIFF…AVI `; PNG → `a picture`; empty; truncated before magic; a box overrunning its parent; a `hdlr` too short for `handler_type`; legacy QuickTime with `wide`/`mdat` first → `unknown content`; an unreadable file (permission denied) → a loud recoverable error, nothing attached.
  - Falsifier: read `handler_type` at offset 12 → every **real** MP4 row reds (synthetic rows may not); handler check → "first box `ftyp` ⇒ `video/mp4`" → HEIC / AVIF / M4A / audio-only rows red; drop the WebM track check → the Opus-only row reds.
  - Target: `internal/infrastructure/tools/video.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `(handler_type read at box offset 12) video_test.go:147: sniff "real faststart mp4": got (mime "", found "an MP4-family file with no video track") — all four real MP4 rows red`
    - red: `(ftyp-only) video_test.go:147: sniff "real audio-only isom mp4": got (mime "video/mp4") — also m4a, heic, avif`
    - red: `(WebM track check dropped) video_test.go:147: sniff "real opus-only webm": got (mime "video/webm") — also cluster-before-tracks`
  - PR #213 implementation-review fold (2026-12-07): the slicer now keeps every top-level box in its original order (`mdat` header kept, payload dropped), so `mp4_moov_at_end` really is `ftyp free mdat moov`; new rows — real `audio_first.mp4` (`soun` trak before `vide`), synthetic `mdat` before `moov`, synthetic sound-then-video traks, an EBML header past the 4 KiB cap followed by a valid video Segment, a subtitle-only WebM (TrackType 17). The reviewer's mutants now red: give-up-at-first-non-`moov` → `real moov-at-end mp4`; first-`trak`-only → `real audio-first two-track mp4`; header cap removed → `ebml header past the 4 KiB cap` (the cap row first passed vacuously — no Segment followed — and was fixed); `TrackType != 2` → `subtitle-only webm`. Plus `TestReadVideoKindComesFromContentNotName` (WebM under `.mp4`, MP4 under `.webm`) and `TestReadVideoDanglingPathIsALoudError` (EC-004 unreadable class, runs even as root).

- [X] T049 [WITNESS] Both walkers never panic, loop, or over-allocate on arbitrary bytes
  - Dependencies: T048 · Read: `research.md` -> Decisions 4, 5, 11
  - Test Scope: `internal/infrastructure/tools/video_fuzz_test.go` — `FuzzSniffVideo` seeded with every T048 fixture (real and synthetic); seeds run under plain `go test` (no `-fuzz` flag in any gate)
  - Falsifier: remove the "size smaller than its header" guard → a seeded zero-size box loops or slices out of range; convert a `largesize` to `int` before comparing it as `uint64` → a seeded huge size panics.
  - Target: `internal/infrastructure/tools/video.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `(size<header guard removed) FuzzSniffVideo: a seeded box panicked (stack at video_fuzz_test.go:25)`
    - red: `(the remaining-bound comparison done in int: if size < header || int(size) > int(remaining)) FuzzSniffVideo: the seeded near-2^64 largesize wraps negative, passes the check, and the next read panics (stack at video_fuzz_test.go:25)`
    - restated after the PR #213 review: the reviewer's variant — BOTH comparisons in int (`isz < int(header) || isz > int(remaining)`) — does NOT red on 64-bit, because a wrapped negative is caught by `< header`; the falsifier is the single int comparison above, or the overflow form `c.off+int(size) > c.end` (also red, re-verified 2026-12-07).
- [X] T050 [WITNESS] `read_video` honours the reader resource contract: a 30 s default and a nil-error result at its deadline
  - Dependencies: T037 · Read: `spec.md` -> FR-001 · `specs/truth/techstack.md` -> *Video filesystem tool* row
  - Test Scope: `internal/infrastructure/tools/video_test.go` (`Contract().DefaultTimeout` is 30 s; the schema advertises it; at an expired deadline `ExecuteMedia` returns the nil-error `timeoutMarker` result). *(Corrected after the PR #213 review: an agent-loop "classified `timeout`" pin was named here but never written — that classification is the loop's existing, tool-agnostic round-026 rule (`call-outcome-classified-structurally`), which a nil-error result at the deadline satisfies; it is not re-pinned per tool.)*
  - Falsifier: return `ToolContract{}` (the zero default) → red; return `ctx.Err()` as the error on expiry → the outcome is classified `error` and the pin reds.
  - Target: `internal/infrastructure/tools/video.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `(zero contract) video_test.go:215: FR-001: read_video default timeout = 0s, want the 30 s reader default`
    - red: `(ctx.Err() returned) video_test.go:224: FR-001/I-3: ... got "", [], context deadline exceeded`
- [X] T051 [WITNESS] `read_video` reads whatever path it is given (no path boundary) and attaches the file's own bytes
  - Dependencies: T037 · Read: `spec.md` -> invariants I-2, I-5
  - Test Scope: `internal/infrastructure/tools/video_test.go` — an absolute path in a `t.TempDir()` outside the working directory is read; the returned media's `Data` equals the file's bytes exactly (no re-encoding, trimming, or header rewrite)
  - Falsifier: refuse paths outside the working directory → the I-2 case reds; return only the sniffed header slice instead of the whole file → the I-5 case reds.
  - Target: `internal/infrastructure/tools/video.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `(out-of-tree refused) video_test.go:240: I-2: an absolute path outside the working directory must be read, got "ERROR: the path is outside the working directory."`
    - red: `(header slice attached) video_test.go:243: I-5: the attached bytes must be the file's own bytes (99) as video/mp4, got 16 bytes`
- [X] T052 [WITNESS] A `read_video` call without a renderable `reason` is refused before it executes
  - Dependencies: T037 · Read: `spec.md` -> EC-005
  - Test Scope: `internal/agent/agentloop_reason_gate_test.go` (add a `read_video` row)
  - Falsifier: exempt `read_video` from the reason gate → the tool's `ExecuteMedia` is observed to run and the pin reds.
  - Target: `internal/agent/agentloop.go` (gate unchanged — the pin proves `read_video` is not special-cased)
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `agentloop_reason_gate_test.go:167: EC-005: a reason-less read_video call must NOT execute; executions=1`
- [X] T053 [WITNESS] A stale `read_video` call when the provider no longer declares `VIDEO` takes the existing unknown-tool fold-back
  - Dependencies: T037 · Read: `spec.md` -> EC-006
  - Test Scope: `cmd/tellme/deps_test.go` + `internal/agent/agentloop_test.go` (a `ToolSetSpec{Video: false}` registry receiving a `read_video` call)
  - Falsifier: append `read_video` regardless of `spec.Video` → red.
  - Target: `cmd/tellme/deps.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `deps_test.go:316: EC-006: a registry built without VIDEO ({... Vision:false Video:false ...}) must not offer read_video — all three no-VIDEO specs red`
- [X] T054 [WITNESS] The production assembler's offered order is base set → `read_image` (iff `VISION`) → `read_video` (iff `VIDEO`), for all four combinations
  - Dependencies: T040 · Read: `spec.md` -> SC-003, FR-007 · `research.md` -> Decision 2
  - Test Scope: `cmd/tellme/deps_test.go` (the capability table)
  - Falsifier: swap the two appends → the order rows red; gate `read_video` on `spec.Vision` → the video-only and picture-only rows red.
  - Target: `cmd/tellme/deps.go`
  - Witness record (2026-12-07): falsifier applied → red; reverted → green.
    - red: `(appends swapped) deps_test.go:272: both / deepseek: offered tail = [read_video read_image], want [read_image read_video]`
    - red: `(read_video gated on Vision) deps_test.go:272: vision only / deepseek: offered tail = [read_image read_video], want [read_image]`

## Phase 5: Records and gates (template extension — see the Binding Contract)

**Goal**: land the same-PR records the round owes (ADR 0041) and pass the full local gate.

- [X] T055 Update the product domain model and re-render
  - Dependencies: T040
  - Read: `research.md` -> Decision 12 · `docs/domain-model/tellme.modelith.yaml` · `docs/domain-model/README.md`
  - Only do: add the `video` value to the `ToolGate` enum; add `Provider.video` (boolean, "declared, never inferred; independent of `vision`"); name `read_video` in the `Tool` definition and its `gate` attribute; extend the `tool-offered-only-when-capable` invariant to `read_video`; add a scenario *Reading a local video* (steps mirroring *Reading a local image*). Run `make modelith-render`; `modelith lint` 0 errors / 0 warnings; `make modelith-check` no drift.
  - Do not: hand-edit the `.md`; touch the quality or environment models.
- [X] T056 Update the README's offered-tool summary
  - Dependencies: T039
  - Read: `README.md` -> *Design Intent & Direction* (the "a provider that declares the `vision` capability is additionally offered `read_image`" sentence)
  - Only do: add that a provider declaring `video` is additionally offered `read_video` (round 099; ADR 0069). Nothing else in the README.
- [X] T057 Run the full gate and the advisory checks
  - Dependencies: T001, T038, T040, T041–T056
  - Read: `specs/truth/techstack.md` -> *Dependency vulnerability scan* row
  - Run: `make check-full` (= `make verify` [twelve members incl. `verify-no-network`, `verify-architecture` header-only, `verify-params` 0 sites, `verify-adr-index`, `modelith-check`, `vulncheck` on Go ≥ 1.26.11] + the full E2E contract + `make test-race`), the topology audit (0 errors / 0 warnings), and the advisory `make modelith-drift` and `make dead-code` (no new findings). Confirm `go.mod` / `go.sum` unchanged. **Before the PR leaves draft** (follow-up review `7470307015`): confirm T002's slices + `gen.sh` are committed under `internal/infrastructure/tools/testdata/video/` (ADR 0069 and the techstack row state them in the present tense) and T055's domain-model change is in this PR.
  - Gate record (2026-12-07, Go 1.26.11): `make check-full` exit 0 (3m51s) — `verify: OK` (twelve members; `vulncheck` "No vulnerabilities found."), the full E2E contract green, `test-race` "no data races detected". Topology audit PASSED (54 features · 21 root + 492 module rows · 2657 steps). Advisory `modelith-drift`: 28 terms anchored; advisory `dead-code` (vanilla): no findings. `go.mod`/`go.sum` unchanged vs `dev`. Pre-ready: T002's 13 fixture files committed; T055 in this PR.
  - Two gate catches fixed on the way (test layer only, behaviour-preserving): `verify-params` arm (d) flagged the 27 unkeyed `sniffCase` rows in `video_test.go` (adjacent `mime`/`found` strings — a real swap hazard) → keyed fields, allow-list still empty; `lint`/cyclop flagged `readVideoCallResults` (18) and `t030CheckVertex` (22) → split into per-wire / per-step helpers.

## Pre-Delivery Inventory & Coverage Cross-Reference

### 1. Pre-Delivery Orphan Coverage Sweep (Orphaned Artifact Inventory)

**`truth-delta.md` non-NOOP rows → tasks**

| Owner · row | Action | Covered by |
| --- | --- | --- |
| techstack · *Video filesystem tool* | ADD | T002 (real fixtures) · T005 (skeleton) · T037 (Green) · T047–T051 (witnesses) |
| techstack · *Image filesystem tool* (ceiling-table rename sentence) | MODIFY | T004 |
| techstack · *Agent tool schemas* (second gate, order, union) | MODIFY | T003 · T037 · T039 · T040 · T054 |
| techstack · *Provider entry schema* (`VIDEO`) | MODIFY | T003 · T006 · T037 |
| techstack · *Image content on the provider wire (OpenAI-compatible)* | MODIFY | T037 · T042 · T043 |
| techstack · *Image content on the provider wire (Gemini/Vertex)* | MODIFY | T004 (comment) · T037 · T042 · T044 |
| techstack · *Dependency vulnerability scan* (floor ≥ 1.26.11) | MODIFY | T001 (Setup) · T057 |
| dsl-refine · `reading-a-local-video.feature` | ADD | T008–T031 · T037 · T038 |
| dsl-refine · `offering-the-agent-tools.feature` | MODIFY | T013 / T025 (its new Example's steps) · T039 |
| dsl-refine · `accounting-for-the-tool-use.feature` | MODIFY | T039 (its new Example reuses existing steps) |
| dsl-refine · `chat/dsl.md` Given (round 099), 14 rows | ADD | T008–T021 |
| dsl-refine · `chat/dsl.md` Then (round 099), 10 rows | ADD | T022–T031 |
| dsl-refine · the three round-062 image Then rows | MODIFY | T032–T034 |
| dsl-refine · `the review shows every tool with no uses` row | MODIFY | T035 · T039 |
| dsl-refine · `the request offered exactly the agent tools` row (prose only) | MODIFY | no test-layer change (Phase 3 *Explicitly not listed*); T033 confirms it stays green; Phase 4B Shared Must Read |

NOOP rows contribute no task.

**`research.md` Decisions → tasks**: D1 → T005 · T037 · D2 → T003 · T037 · T054 · D3 → T004 · T047 · D4 → T002 · T007 · T037 · T048 · T049 · D5 → T002 · T007 · T037 · T048 · T049 · D6 → T029 · T037 · T047 · T048 · D7 → T037 · T043 · D8 → T044 (no code change) · D9 → T041 · T045 · D10 → T035 · T039 · T040 · D11 → T002 · T007 · T047–T051 · D12 → T055 (ADR 0069 already delivered) · D13 → T057 (`go.mod`/`go.sum` unchanged).

**`specs/truth/techstack.md` changed rows → tasks**: all seven covered above.

**Orphaned artifact count: 0.**

### 2. Claim→Witness Ledger (Claim→Witness Inventory Cross-Reference)

| Claim ID | Source Spec / Truth Anchor | Claimed Effect (Atomic Effect Claim) | Witness Type | Bound Task / Decision Record | Discriminating Falsifier | Status |
|---|---|---|---|---|---|---|
| CLM-001 | FR-001 | `read_video` is declared with required `filepath` + `reason`, `required ⊆ properties` | `[BDD-GREEN]` + `[WITNESS]` | T037 (`the request offered the read-video tool`) · T040 (schema tests over the capability-maximal set) | drop `reason` from `required` | green (T037–T040 Test Scope) |
| CLM-002 | FR-001, I-3 | the reader resource contract: a 30 s default and a nil-error timeout result | `[WITNESS]` | T050 | zero `ToolContract`; return `ctx.Err()` | green (T037–T040) + witnessed (T050) |
| CLM-003 | FR-002, R-1 | MP4 with a `vide` track → `video/mp4`, any brand, `moov` before or after `mdat` | `[BDD-GREEN]` + `[WITNESS]` | T037 · T048 (real headers) | `handler_type` at offset 12; `ftyp`-only check | green (T037–T040) + witnessed (T048) |
| CLM-004 | FR-002, Q2, R-2 | WebM with `DocType webm` **and** a video track → `video/webm` | `[BDD-GREEN]` + `[WITNESS]` | T037 · T048 | drop the track check | green (T037–T040) + witnessed (T048) |
| CLM-005 | FR-003, EC-002, EC-003, EC-008 | every non-video input is a recoverable `ERROR:` naming the found kind; nothing attached | `[BDD-GREEN]` + `[WITNESS]` | T037 (outline + Gemini refusal) · T048 | accept any EBML as WebM | green (T037–T040) + witnessed (T048) |
| CLM-006 | EC-004 | an empty, truncated, or unreadable file is a loud recoverable error | `[WITNESS]` | T048 (empty, truncated, permission-denied rows) | treat a read error as success with no media | green (T037–T040) + witnessed (T048) |
| CLM-007 | EC-009 | legacy QuickTime without a leading `ftyp` → `unknown content` | `[WITNESS]` | T048 | accept a first `moov`/`mdat`/`wide` box | green (T037–T040) + witnessed (T048) |
| CLM-008 | FR-004, NFR-001 | `video/*` → `video_url` on the OpenAI-compatible wire | `[BDD-GREEN]` + `[WITNESS]` | T037 · T043 | revert to `image_url` | green (T037–T040) + witnessed (T043) |
| CLM-009 | FR-005, FR-010, EC-001, R-3 | the selected family's ceiling (32 / 14 MiB), inclusive, refuses before the wire and names its figure | `[BDD-GREEN]` + `[WITNESS]` | T037 (both families, MiB asserted) · T047 | `>` → `>=`; swap ceilings | green (T037–T040) + witnessed (T047) |
| CLM-010 | EC-010 | the size refusal wins over the kind refusal | `[WITNESS]` | T047 | sniff before the size check | green (T037–T040) + witnessed (T047) |
| CLM-011 | FR-006 | `VIDEO` defaults false; absent ⇒ not offered (both families) | `[BDD-GREEN]` | T037 (`neither` + Gemini not-declared Examples) | default the field to true | green (T037–T040 Test Scope) |
| CLM-012 | FR-007, SC-003 | `VIDEO` and `VISION` gate their tools independently; order base → image → video | `[BDD-GREEN]` + `[WITNESS]` | T037 · T039 · T054 | gate `read_video` on `Vision`; swap appends | green (T037–T040) + witnessed (T054) |
| CLM-013 | FR-008 | `--tool-usage` lists `read_video` | `[BDD-GREEN]` | T039 (the new accounting Example + the union row) | drop `Video: true` from the union spec | green (T037–T040 Test Scope) |
| CLM-014 | FR-009 | `video/*` → `inlineData` with its own `mimeType` on Gemini/Vertex | `[BDD-GREEN]` + `[WITNESS]` | T037 (MP4 + WebM) · T044 | hard-code `image/png` | green (T037–T040) + witnessed (T044) |
| CLM-015 | FR-011 | one media message, call order, after all `tool` results — both families | `[BDD-GREEN]` + `[WITNESS]` | T037 (both families) · T045 | prepend instead of append | green (T037–T040) + witnessed (T045) |
| CLM-016 | FR-012 | a video counts as an equally sized image in the estimate | `[WITNESS]` | T041 | skip `video/*` in `EstimateTokens` | green (T037–T040) + witnessed (T041) |
| CLM-017 | NFR-002, SC-004, I-1 | text-only / image-only bodies byte-identical on both families | `[WITNESS]` | T042 | all media → `video_url`; add `videoMetadata` | green (T037–T040) + witnessed (T042) |
| CLM-018 | NFR-003 | every gate check is hermetic | `[WITNESS]` | T057 (`verify-no-network` + the E2E network guard — existing zero-tolerance gates) | a step that dials a real host → `network_guard_test` reds | witnessed — T057 gate record |
| CLM-019 | NFR-004 | video bytes are never persisted | `[WITNESS]` | T046 | base64 into `Step.Result` | green (T037–T040) + witnessed (T046) |
| CLM-020 | EC-005 | a reason-less `read_video` call never executes | `[WITNESS]` | T052 | exempt `read_video` from the gate | green (T037–T040) + witnessed (T052) |
| CLM-021 | EC-006 | a stale `read_video` call without `VIDEO` takes the unknown-tool fold-back | `[WITNESS]` | T053 | append `read_video` unconditionally | green (T037–T040) + witnessed (T053) |
| CLM-022 | EC-007, Q3 | a rejected video request fails as any provider failure; no `VIDEO` hint | `[BDD-GREEN]` | T037 (the rejecting-endpoint Example, pinned 400 body) | add a hint naming `VIDEO` | green (T037–T040 Test Scope) |
| CLM-023 | I-2 | no path boundary — a path outside the working directory is read | `[WITNESS]` | T051 | refuse out-of-tree paths | green (T037–T040) + witnessed (T051) |
| CLM-024 | I-5 | the attached bytes are the file's own bytes | `[BDD-GREEN]` + `[WITNESS]` | T037 (decoded bytes == file bytes) · T051 | attach only the header slice | green (T037–T040) + witnessed (T051) |
| CLM-025 | techstack *Video filesystem tool* row — the walkers' safety rules | never panic, loop, or allocate from a declared size | `[WITNESS]` | T049 | drop the size-vs-header guard; convert `largesize` to `int` first | green (T037–T040) + witnessed (T049) |
| CLM-026 | SC-001, SC-002 | both families carry the video; all ten refusal fixtures attach nothing | `[BDD-GREEN]` + `[WITNESS]` | T037 · T048 | as CLM-003/004/005/014 | green (T037–T040) + witnessed (T048) |
| CLM-027 | SC-005 | each changed behaviour has a reproduced falsifier | `[WITNESS]` | T041–T054 (DoD: red-then-green recorded) | — (the Status column) | witnessed — the T041–T054 records |
| CLM-028 | SC-006 | the full gate green; audit clean; no model drift; no dependency added | `[WITNESS]` | T055 · T057 | — (the gates are the witnesses) | witnessed — T055 + T057 gate record |

**Unwitnessed and unapproved claim count: 0.** No `accepted-unwitnessed` record is needed. *(Statuses filled 2026-12-07 after the PR #213 implementation review, which noted they still read `pending`. CLM-022 became red-first in the same fold: the rejection Example now asserts `the request carried the video file "clip.mp4"`, and a mutant that drops video parts reds it.)*
