# Tasks: agent video input — `read_video`, offered when a provider declares `VIDEO: true` (round 099)

**Plan Package**: `specs/plans/099-read-video-tool`
**Core Inputs**: `spec.md`, `plan.md`, `research.md`, `truth-delta.md`, `specs/truth/techstack.md`, `specs/truth/data/**` (NOOP), `specs/truth/features/**`; no `specs/truth/contracts/**` (none exists — NOOP) and no `ui/**` (UI plan skipped)
**Anchor**: [#212](https://github.com/gosharplite/tellme/issues/212) · **ADR 0069**

## Task Binding Contract

- Every **development task** corresponds to an `ADD` / `MODIFY` / `DELETE` row in `truth-delta.md`; the four `NOOP` rows (`/axb-technical-research` other rows, `/axb-api-plan`, `/axb-data-plan`, the inspected-unchanged features) contribute **no** task.
- Every decided `research.md` Decision (1–13) and every changed `specs/truth/techstack.md` row is referenced by a task's `Read` or delivered by a task (Pre-Delivery sweep §1).
- Every unobservable atomic effect claim from the spec's FR / NFR / SC / EC is bound to a `[WITNESS]` task (Phase 4W) or a `[BDD-GREEN]`; none is `accepted-unwitnessed` (ledger §2).
- Ordering constraints are declared with `Dependencies: T###`.
- Phase 2 tasks derived from research Decisions (the ceiling rename, the skeleton) need no truth-delta row.
- **No Phase 1 `Setup`**: this round adds no new technology — stdlib only, `go.mod`/`go.sum` unchanged (research Decision 13; techstack NOOP row).
- Phase 3 aligns the test layer with the latest truth **before** any product behaviour is written.
- Truth references use `specs/truth/**` paths; plan references are relative to this package.
- **Hermetic only** (ADR 0012): no task dials a real host or uses a real credential. The live spot-check against a real video-reading endpoint is a **non-gating closeout step**, not a task.

## Phase 2: Foundational

**Goal**: establish the compile-level seams, the renamed ceiling owner, a `read_video` touchpoint skeleton, and the E2E harness helpers that Phase 3's step definitions and Phase 4's Green build on — with **no** observable behaviour change (the full E2E contract stays as it is on the branch head).

- [ ] T001 Add the capability fields: `config.Provider.Video` (`yaml:"VIDEO"`) and `deps.ToolSetSpec.Video`
  - Read:
    - `research.md` -> Decision 2
    - `specs/truth/techstack.md` -> *Provider entry schema* row (the round-099 `VIDEO` sentence)
    - `internal/config/config.go` (the `Vision` field and its doc comment) · `internal/app/deps/deps.go` (`ToolSetSpec`)
  - Only do: add `Video bool \`yaml:"VIDEO"\`` beside `Vision` with the "declared, never inferred; independent of `VISION`" doc comment; add `Video bool` to `ToolSetSpec` with a doc comment naming `read_video` (ADR 0069 D1). Default false — every existing config parses unchanged.
  - Do not: read the field anywhere (no assembler gate, no prompt-path wiring, no union change); add a positional parameter anywhere (ADR 0039 / ADR 0068 arm (a)).

- [ ] T002 Rename the ceiling table to its media owner (behaviour-neutral)
  - Read:
    - `research.md` -> Decision 3
    - `specs/truth/techstack.md` -> *Image filesystem tool (`read_image`)* row (the `MediaCeilingForFamily` sentence)
    - `internal/infrastructure/tools/image.go` · `cmd/tellme/deps.go` (`resolveImageCeiling`) · `cmd/tellme/deps_test.go` · `internal/infrastructure/tools/image_test.go`
  - Only do: `ImageCeilingForFamily` → `MediaCeilingForFamily`, `openAIImageCeiling`/`geminiImageCeiling` → `openAIMediaCeiling`/`geminiMediaCeiling` (values unchanged: 32 MiB / 14 MiB), `resolveImageCeiling` → `resolveMediaCeiling`; update every caller, pin, and doc comment (incl. the `gemini/client.go` comment above `inlineDataParts` naming "the shared `read_image` sniff" → both sniffs). `go test ./...` green before and after with identical counts.
  - Do not: change a value, a refusal text, or any `read_image` behaviour.

- [ ] T003 Add the `read_video` touchpoint skeleton
  - Dependencies: T002
  - Read:
    - `research.md` -> Decision 1
    - `internal/infrastructure/tools/image.go` (the sibling's constructor, `Name`, schema via `resourceSchema`, `MediaTool`/`ExecuteMedia` shape)
  - Only do: create `internal/infrastructure/tools/video.go` with `NewReadVideoTool(maxBytes int) domaintools.Tool` (non-positive `maxBytes` falls back to `openAIMediaCeiling`), `Name()` = `read_video`, a schema built through `resourceSchema` requiring `filepath` and `reason`, and an `ExecuteMedia` that returns the recoverable result `ERROR: read_video is not implemented yet.` with no media. Imports: `domain/tools` + stdlib only (no new import edge — `verify-architecture` header-only).
  - Do not: sniff, check the ceiling, read the file, attach media, or register the tool in any assembler (the offered set must not change in this phase).

- [ ] T004 [P] Add the E2E config mutators for `VIDEO`
  - Read:
    - `specs/truth/features/cli/chat/dsl.md` -> `## Given (round 099)` (the `config` defaults of the provider rows)
    - `tests/e2e/steps/scenario_context.go` (`setSelectedProviderVision`) · `tests/e2e/steps/step_r065_multi.go` (the gemini config writer with optional `VISION`)
  - Only do: add `setSelectedProviderVideo(bool)` beside the `VISION` mutator (same shared default-config writer, one key line); extend the gemini config writer to accept an optional `VIDEO` declaration. New helpers only.
  - Do not: register any step; change any existing step's behaviour.

- [ ] T005 [P] Add the E2E video fixture builders and recorded-video decoders
  - Read:
    - `research.md` -> Decisions 4, 5, 11
    - `specs/truth/features/cli/chat/dsl.md` -> `## Given (round 099)` (the `Content` defaults of the fixture rows) and `## Then (round 099)` (the `Channel` / `Authoritative State` cells)
    - `tests/e2e/steps/step_r062_image.go` (`imageBytes`, `recordedImages`, `decodeDataURI`, `readImageToolResult` — the shapes to mirror)
  - Only do: create `tests/e2e/steps/video_fixtures.go` with synthetic byte builders — MP4 (`ftyp` + `moov/trak/mdia/hdlr` handler `vide`), WebM (EBML header, `DocType` `webm`), and the refusal structures (EBML `DocType` `matroska`; `RIFF`…`AVI `; `ftyp` brand `heic` + `meta`, no `moov`; `ftyp` + `moov/trak/mdia/hdlr` handler `soun`; a PNG signature; ASCII text) — plus a sparse-extend helper (MP4 header then a sparse tail to N bytes); create `tests/e2e/steps/video_recorded.go` with `recordedVideos(body)` (parses `video_url` parts and `inlineData` parts whose `mimeType` starts with `video/`, on both wire shapes) and `readVideoToolResult(body)` (the folded-back `read_video` result on either wire).
  - Do not: register any step; build fixtures inside `internal/**` (the unit pins in Phase 4W construct their own bytes in `_test.go` files).

## Phase 3: Test Alignment & Implementation

**Goal**: Align the automated tests of the DSL used by this round's Feature with the latest truth; including the sentences changed in truth-delta, and the sentences used by this round's Feature that have no stepdef yet. Write no product behavior.

**DSL Reference**:
- Each sentence belongs to exactly one authoritative `dsl.md`: the same-module `specs/truth/features/cli/chat/dsl.md`, or the interface root `specs/truth/features/cli/dsl.md`. Do not scan other modules.
- This round's **new and modified** sentences all live in `specs/truth/features/cli/chat/dsl.md` (`## Given (round 099)`, `## Then (round 099)`, and the modified `the review shows every tool with no uses` row). The interface-root rows the Feature reuses (`the operator has a runnable tellme installation`, `the runtime home is "{home}"`, `the operator starts tellme with the prompt "{prompt}"`, `tellme exits successfully`, `tellme refuses to proceed`, `tellme explains on stderr that "{reason}"`) and the reused module rows (`tellme prints the provider's answer "{answer}"`, `tellme exits with the provider error code`, the round-062 image rows) already have step definitions with unchanged semantics — **not listed**.
- How to read: match the task title's sentence to that row in the file, taking the row's `StepDef Implementation Semantics` column as the test code semantics (`STANDARDS.md` §4).
  - Every Then row opens with `Must-check` (`STANDARDS.md` §5.2) — a marker, not a channel.
  - This module's rows use the `How` / `State landing` / `Write-back` labels for Given and the `Authoritative State` / `Stderr` / `Should Not Happen` channels for Then (the module's established vocabulary; the recorded request is the authority because the CLI's provider request is what the fake observes).
- `truth-delta.md` only tells whether this sentence is ADD / MODIFY / DELETE. Semantics follow that `dsl.md` row; do not invent from feature wording or old stepdefs.

**Markers**:
- `[BDD-ALIGN]`: `MODIFY`. The existing stepdef is still there but its semantics are old truth. Change the tests per that `dsl.md` row so they express the latest implementation semantics.
- `[BDD-RED]`: `ADD`, or sentences used by this round's Feature with no stepdef yet. Write the stepdef per that `dsl.md` row. When done, this sentence can be run, with failures only from assertions or product behavior — never undefined steps.
- (No `[BDD-REMOVE]` this round — `truth-delta.md` has no `DELETE`.)
- All markers touch only the test layer, writing no product code.

**Shared Must Read**:
- `specs/truth/features/cli/chat/dsl.md`
  -> `## Given (round 099)` · `## Then (round 099)` · the round-099 note · the `the review shows every tool with no uses` row
- `truth-delta.md` -> the `/axb-dsl-refine` ADD / MODIFY rows
- `tests/e2e/steps/register.go` (the `registrars` / `init()` self-registration) · `tests/e2e/steps/step_r062_image.go` (the image steps these mirror) · the T004/T005 helpers

**Boundary**:
- One DSL sentence per task, each in its **own** file `tests/e2e/steps/step_r099_tNNN_<slug>.go` registering one step via `init()` (Zero Shared Edits) — except T027, which edits the shared `tests/e2e/steps/tool_usage.go` (no other task touches it).
- Change only that sentence's stepdef / assertion / directly dependent helpers.
- Write no product code.
- Review launches a subagent; all of this round's Test Scopes (Phases 4A / 4B) must no longer have undefined steps, failures only from assertions or product behavior. Fix issues and review again until there are none. Phase 4 stays locked until it passes.

**Parallel Hint**:
- T006–T027 each get one independent subagent (scheduled per `parallel-hint-subagent-and-same-file-scheduling-criteria.md`); T028 starts its review subagent only after all return.

- [ ] T006 [P] [BDD-RED] `the workspace holds a video file "{name}" in the {format} format`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t006_given_video_file.go` (new) · `tests/e2e/steps/video_fixtures.go`
- [ ] T007 [P] [BDD-RED] `the workspace holds a video file "{name}" larger than every video size limit`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t007_given_video_over_every_limit.go` (new)
- [ ] T008 [P] [BDD-RED] `the workspace holds a video file "{name}" larger than the Gemini video size limit but within the other limit`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t008_given_video_over_gemini_limit.go` (new)
- [ ] T009 [P] [BDD-RED] `the workspace holds a file "{name}" whose content is "{content}"`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t009_given_unsupported_content.go` (new) — the regex must require the quotes, so it cannot match the round-062 `… whose content is not a supported picture`
- [ ] T010 [P] [BDD-RED] `a configured provider "{provider}" that can take videos and whose endpoint asks tellme to read the video "{path}" and then answers with "{answer}"`
  - Dependencies: T004
  - Read: `tests/e2e/steps/step_r099_t010_given_video_provider_reads.go` (new) — script `Reply{ToolName: "read_video", Arguments: {filepath, reason}}` then the answer; `VIDEO: true`, no `VISION`
- [ ] T011 [P] [BDD-RED] `a configured provider "{provider}" that can take videos whose endpoint reports the offered tools and then answers with "{answer}"`
  - Dependencies: T004
  - Read: `tests/e2e/steps/step_r099_t011_given_video_provider_reports.go` (new)
- [ ] T012 [P] [BDD-RED] `a configured provider "{provider}" that can take images and videos whose endpoint reports the offered tools and then answers with "{answer}"`
  - Dependencies: T004
  - Read: `tests/e2e/steps/step_r099_t012_given_both_provider_reports.go` (new)
- [ ] T013 [P] [BDD-RED] `a configured provider "{provider}" that can take neither images nor videos whose endpoint reports the offered tools and then answers with "{answer}"`
  - Dependencies: T004
  - Read: `tests/e2e/steps/step_r099_t013_given_neither_provider_reports.go` (new)
- [ ] T014 [P] [BDD-RED] `a configured provider "{provider}" that can take images and videos and whose endpoint asks tellme, in one step, to read the image "{image}" and then the video "{video}" and then answers with "{answer}"`
  - Dependencies: T004
  - Read: `tests/e2e/steps/step_r099_t014_given_picture_then_video_step.go` (new) — one `Reply{Tools: [read_image, read_video]}` in that order
- [ ] T015 [P] [BDD-RED] `a configured provider "{provider}" that can take videos and whose endpoint asks tellme to read the video "{path}" and then rejects the request that carries it`
  - Dependencies: T004
  - Read: `tests/e2e/steps/step_r099_t015_given_video_provider_rejects.go` (new) — second scripted reply `Reply{ErrorStatus: 400}` (round 080 field)
- [ ] T016 [P] [BDD-RED] `a configured Gemini provider "{provider}" that can take videos and whose endpoint asks tellme to read the video "{path}" and then answers with "{answer}"`
  - Dependencies: T004
  - Read: `tests/e2e/steps/step_r099_t016_given_gemini_video_reads.go` (new) · `tests/e2e/steps/step_r063_image.go` (the Vertex-shaped fake + service-account wiring)
- [ ] T017 [P] [BDD-RED] `the request carried the video file "{name}"`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t017_then_carried_video.go` (new) · `tests/e2e/steps/video_recorded.go`
- [ ] T018 [P] [BDD-RED] `the video was attached as a "{mime}" video`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t018_then_video_mime.go` (new)
- [ ] T019 [P] [BDD-RED] `the request carried no video`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t019_then_no_video.go` (new) — scan **every** recorded request body, not only the last
- [ ] T020 [P] [BDD-RED] `the request offered the read-video tool`
  - Read: `tests/e2e/steps/step_r099_t020_then_offered_read_video.go` (new) · `tests/e2e/steps/step_r062_image.go` (`thenOfferedReadImage` — the either-wire tool-array read and the `required ⊆ properties` check)
- [ ] T021 [P] [BDD-RED] `the request offered no read-video tool`
  - Read: `tests/e2e/steps/step_r099_t021_then_offered_no_read_video.go` (new)
- [ ] T022 [P] [BDD-RED] `the tool result reported the video is too large`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t022_then_video_too_large.go` (new) — assert the `ERROR:` prefix, "too large", and the selected family's MiB figure; no wording beyond the row
- [ ] T023 [P] [BDD-RED] `the tool result reported the content is not a supported video`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t023_then_not_a_video.go` (new)
- [ ] T024 [P] [BDD-RED] `the refusal named what it found as "{found}"`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t024_then_found_kind.go` (new) — the `found <kind>` tail from the closed set (ADR 0069 D6)
- [ ] T025 [P] [BDD-RED] `the step showed the picture "{image}" and then the video "{video}" together after the results`
  - Dependencies: T005
  - Read: `tests/e2e/steps/step_r099_t025_then_picture_then_video.go` (new) · `tests/e2e/steps/step_r083_media_round.go` (the contiguity / one-media-message reads)
- [ ] T026 [P] [BDD-RED] `tellme says nothing about the video setting`
  - Read: `tests/e2e/steps/step_r099_t026_then_no_video_hint.go` (new) — the captured `Stderr` contains no `VIDEO`
- [ ] T027 [P] [BDD-ALIGN] `the review shows every tool with no uses`
  - Dependencies: T003
  - Read: `tests/e2e/steps/tool_usage.go` (`recordableToolNames`) — append `infratools.NewReadVideoTool(0)` exactly as the capability-maximal registry appends it (ADR 0069 D10; RF-069-4 — the hand-kept duplicate, updated by hand)
- [ ] T028 subagent review (phase quality gate)
  - Dependencies: T006–T027
  - Run `go test -count=1 ./tests/e2e/ -godog.paths=<repo>/specs/truth/features/cli/chat/reading-a-local-video.feature,<…>/offering-the-agent-tools.feature,<…>/accounting-for-the-tool-use.feature` (the suite's comma-separated selection flag, `tests/e2e/suite_test.go`): **zero undefined / ambiguous steps**; every failure attributable to an assertion or to the not-yet-implemented product (T003's skeleton, the unwired gate). Also re-run the topology audit (0 errors / 0 warnings).

## Phase 4A: ADD Feature File - cli/chat/reading-a-local-video.feature

**Goal**: make the new interface truth green — the `read_video` sniff, ceiling, and in-band media; the `VIDEO` gate in the assembler and the prompt path; the OpenAI-compatible `video_url` branch; the Gemini path proven unchanged.

**Shared Must Read**:
- `specs/truth/features/cli/chat/reading-a-local-video.feature` -> `Feature: Reading a local video with the agent`
- `specs/truth/features/cli/chat/dsl.md` -> `## Given (round 099)`, `## Then (round 099)`, the round-099 note
- `truth-delta.md` -> `/axb-technical-research` ADD (*Video filesystem tool*) + MODIFY rows; `/axb-dsl-refine` ADD rows
- `research.md` -> Decisions 1–9
- `specs/truth/techstack.md` -> *Video filesystem tool (`read_video`)* · *Agent tool schemas* · *Image content on the provider wire (OpenAI-compatible)* · *Image content on the provider wire (Gemini/Vertex)* rows

**Boundary**:
- Product touchpoints only: `internal/infrastructure/tools/video.go` (+ `video_test.go`), `cmd/tellme/deps.go` (`assembleAgentTools`: append `read_video` iff `spec.Video`, after `read_image`), the prompt path that builds the `ToolSetSpec` (`Video: provider.Video` wherever `Vision: provider.Vision` is set), `internal/infrastructure/llm/openai/client.go` (`messageContent`: `video/*` → `video_url`).
- No change to `internal/agent/agentloop.go`, `internal/domain/llm/token.go`, or `internal/infrastructure/llm/gemini/client.go` code (research Decisions 8–9) — if Green seems to need one, stop and report upstream.
- The refusal texts are exactly ADR 0069 D4/D6's; the `found` labels are the closed set.

**Test Scope**:
- `specs/truth/features/cli/chat/reading-a-local-video.feature`

- [ ] T029 [BDD-GREEN] Make the Test Scope all green
  - Dependencies: T028
- [ ] T030 [BDD-REFACTOR] Under the green light, extract the shared "stat → ceiling refusal → read" prelude of `read_image` and `read_video` into one unexported helper in `internal/infrastructure/tools` (the two tools keep their own sniff and refusal texts), and give the MP4 box walk and the EBML header read one shared bounds-checked reader
  - Dependencies: T029

## Phase 4B: MODIFY Feature Files - cli/chat/offering-the-agent-tools.feature + cli/chat/accounting-for-the-tool-use.feature

**Goal**: the offered-set feature pins `read_video` under `VIDEO: true`; the tool-usage review lists the recordable union incl. `read_video` (the DSL row MODIFY; the feature file itself is unchanged).

**Shared Must Read**:
- `specs/truth/features/cli/chat/offering-the-agent-tools.feature` -> `Feature: Offering the agent tools`
- `specs/truth/features/cli/chat/accounting-for-the-tool-use.feature` -> `Feature: Accounting for how the tools are used`
- `specs/truth/features/cli/chat/dsl.md` -> the `the request offered exactly the agent tools` row (its round-099 sentence; the `Set` cell unchanged) · the `the review shows every tool with no uses` row
- `truth-delta.md` -> `/axb-dsl-refine` MODIFY rows
- `research.md` -> Decision 10

**Boundary**:
- Product touchpoint: `internal/cli/reporting.go` `renderToolUsage` — union the base registry with `ToolSetSpec{Vision: true, Video: true}`.
- The round-090 doc-consistency test binding the `Set` cell to the base assembler must stay green untouched (the base set does not change).

**Test Scope**:
- `specs/truth/features/cli/chat/offering-the-agent-tools.feature`
- `specs/truth/features/cli/chat/accounting-for-the-tool-use.feature`

- [ ] T031 [BDD-GREEN] Make the Test Scope all green
  - Dependencies: T029
- [ ] T032 [BDD-REFACTOR] Under the green light, give the capability-maximal `ToolSetSpec` one named constructor used by both `renderToolUsage` and the `cmd/tellme` capability-matrix test, and table-drive that test over the four `VISION`×`VIDEO` combinations (replacing the per-capability ad-hoc cases)
  - Dependencies: T031

## Phase 4W: Witness Pins - unobservable claims of round 099

**Goal**: bind every normative claim that no Gherkin step can observe to a discriminating unit pin, and prove each pin can fail.

**Shared Must Read**:
- `specs/truth/techstack.md` -> *Video filesystem tool (`read_video`)* · both *Image content on the provider wire* rows
- `spec.md` -> FR-010, FR-011, FR-012, NFR-001, NFR-002, NFR-004, EC-001, EC-002, EC-003, EC-004, EC-005, EC-006, SC-003, SC-004
- `truth-delta.md` -> `/axb-technical-research` ADD + MODIFY rows
- `research.md` -> Decisions 4–9, 11

**Boundary**:
- Unit / fuzz tests only, hermetic (no network, no `time.Sleep`). Each task's DoD: the pin is green; applying its **Falsifier** turns it red **with a failure message that names the claim**; reverting the falsifier turns it green again. Record the red output in the task's completion note.
- No product change beyond what a red pin proves missing (if a pin reds on the delivered code, that is a defect: fix it in the product, not the pin).

- [ ] T033 [WITNESS] A video media part counts toward the pre-flight estimate exactly as an equally sized image part
  - Dependencies: T029
  - Read: `spec.md` -> FR-012 · `research.md` -> Decision 9
  - Test Scope: `internal/domain/llm/token_test.go`
  - Falsifier: make `EstimateTokens` skip media whose MIME starts with `video/` → the pin reds.
  - Target: `internal/domain/llm/token.go`
- [ ] T034 [WITNESS] Text-only and image-only request bodies are byte-identical to the pre-round goldens on both families
  - Dependencies: T029
  - Read: `spec.md` -> NFR-002, SC-004 · `specs/truth/techstack.md` -> both wire rows
  - Test Scope: `internal/infrastructure/llm/openai/client_test.go` · `internal/infrastructure/llm/gemini/client_test.go` (goldens captured from the **pre-round** tree at `dev` `d24223f`)
  - Falsifier: render **every** media part as `video_url` (OpenAI-compatible) → the image-only golden reds; add a `videoMetadata` key to every Gemini media part → the Gemini image-only golden reds.
  - Target: `openai/client.go` `messageContent` · `gemini/client.go` `inlineDataParts`
- [ ] T035 [WITNESS] A `video/*` part is serialized as a `video_url` part on the OpenAI-compatible wire
  - Dependencies: T029
  - Read: `spec.md` -> NFR-001, FR-004 · `research.md` -> Decision 7
  - Test Scope: `internal/infrastructure/llm/openai/client_test.go` (fake `http.RoundTripper`)
  - Falsifier: revert the branch so a `video/mp4` part renders as `image_url` → the pin reds.
  - Target: `internal/infrastructure/llm/openai/client.go`
- [ ] T036 [WITNESS] A `video/*` part is serialized as an `inlineData` blob carrying its own `mimeType` on the Gemini/Vertex wire
  - Dependencies: T029
  - Read: `spec.md` -> FR-009 · `research.md` -> Decision 8
  - Test Scope: `internal/infrastructure/llm/gemini/client_test.go`
  - Falsifier: hard-code `mimeType` to `image/png` in `inlineDataParts` → the pin reds.
  - Target: `internal/infrastructure/llm/gemini/client.go`
- [ ] T037 [WITNESS] One tool round that reads an image then a video yields exactly one trailing `user` media message, after all the round's `tool` results, with the parts in call order
  - Dependencies: T029
  - Read: `spec.md` -> FR-011 · `research.md` -> Decision 9
  - Test Scope: `internal/agent/agentloop_test.go` (two fake `MediaTool`s)
  - Falsifier: prepend each call's media instead of appending (`roundMedia = append(media, roundMedia...)`) → the order assertion reds.
  - Target: `internal/agent/agentloop.go`
- [ ] T038 [WITNESS] A persisted turn that read a video stores only the tool's text result — no video bytes in `history.jsonl`
  - Dependencies: T029
  - Read: `spec.md` -> NFR-004 · `specs/truth/data/data-model.dbml` -> `history_step`
  - Test Scope: `internal/agent/agentloop_test.go` (or the history append pin beside it)
  - Falsifier: write the base64 of the call's media into `history.Step.Result` → the pin (no base64 of the fixture in the persisted line) reds.
  - Target: `internal/agent/agentloop.go`
- [ ] T039 [WITNESS] Each family's ceiling is inclusive: exactly N MiB is accepted, N MiB + 1 byte is refused (N = 32 OpenAI-compatible, 14 Gemini/Vertex)
  - Dependencies: T029
  - Read: `spec.md` -> EC-001, FR-005, FR-010 · ADR 0069 D4
  - Test Scope: `internal/infrastructure/tools/video_test.go` (sparse fixtures)
  - Falsifier: change the comparison from `>` to `>=` → the at-limit case reds; swap the two ceiling values → the per-family cases red.
  - Target: `internal/infrastructure/tools/video.go` · `MediaCeilingForFamily`
- [ ] T040 [WITNESS] The sniff matrix: MP4 needs a `vide` track handler (any brand, `moov` before or after `mdat`, 32-bit / `largesize` / to-EOF box sizes); WebM needs `DocType` `webm`; everything else is refused with the right `found` label
  - Dependencies: T029
  - Read: `spec.md` -> EC-002, EC-003, EC-004, FR-002, FR-003 · `research.md` -> Decisions 4–6
  - Test Scope: `internal/infrastructure/tools/video_test.go` — table rows: MP4 `isom`; MP4 `qt  `; `moov` at end; `largesize` box; size-0 last box; HEIC (`ftyp heic` + `meta`) → no video track; AVIF sequence (`pict` handler) → no video track; M4A (`soun` only) → no video track; audio-only `isom` → no video track; WebM; Matroska; EBML without `DocType` → unknown; EBML header of unknown size → unknown; `RIFF…AVI ` → AVI; PNG → a picture; empty → unknown; truncated before magic → unknown; a box whose size overruns its parent → unknown
  - Falsifier: replace the handler check with "first box is `ftyp` ⇒ `video/mp4`" → the HEIC / AVIF / M4A / audio-only rows red; accept any EBML as WebM → the Matroska row reds.
  - Target: `internal/infrastructure/tools/video.go`
- [ ] T041 [WITNESS] The MP4 box walk and the EBML header read never panic on arbitrary bytes
  - Dependencies: T029
  - Read: `research.md` -> Decision 11
  - Test Scope: `internal/infrastructure/tools/video_fuzz_test.go` — `FuzzSniffVideo` with a seed corpus incl. the malformed rows of T040 (seeds run under plain `go test`; no `-fuzz` flag in any gate)
  - Falsifier: remove the "size smaller than its header" guard → a seeded zero-size box loops or slices out of range and the seed run fails.
  - Target: `internal/infrastructure/tools/video.go`
- [ ] T042 [WITNESS] A `read_video` call without a renderable `reason` is refused before it executes
  - Dependencies: T029
  - Read: `spec.md` -> EC-005
  - Test Scope: `internal/agent/agentloop_test.go` (the round-056 reason-gate pin, extended with a `read_video` row)
  - Falsifier: exempt `read_video` from the reason gate → the pin reds (the tool's `ExecuteMedia` is observed to run).
  - Target: `internal/agent/agentloop.go` (gate unchanged — the pin proves `read_video` is not special-cased)
- [ ] T043 [WITNESS] A stale history call to `read_video` when the provider no longer declares `VIDEO` takes the existing unknown-tool fold-back
  - Dependencies: T029
  - Read: `spec.md` -> EC-006
  - Test Scope: `cmd/tellme/deps_test.go` + `internal/agent/agentloop_test.go` (a registry built with `ToolSetSpec{Video: false}` receiving a `read_video` call)
  - Falsifier: append `read_video` regardless of `spec.Video` → the registry no longer lacks it and the pin reds.
  - Target: `cmd/tellme/deps.go`
- [ ] T044 [WITNESS] The production assembler's offered order is base set → `read_image` (iff `VISION`) → `read_video` (iff `VIDEO`), for all four combinations
  - Dependencies: T032
  - Read: `spec.md` -> SC-003, FR-007 · `research.md` -> Decision 2
  - Test Scope: `cmd/tellme/deps_test.go` (the T032 table)
  - Falsifier: swap the two appends → the order rows red; gate `read_video` on `spec.Vision` → the video-only and picture-only rows red.
  - Target: `cmd/tellme/deps.go`

## Phase 5: Records and gates

**Goal**: land the same-PR records the round owes (ADR 0041) and pass the full local gate.

- [ ] T045 Update the product domain model and re-render
  - Dependencies: T032
  - Read: `research.md` -> Decision 12 · `docs/domain-model/tellme.modelith.yaml` · `docs/domain-model/README.md`
  - Only do: add the `video` value to the `ToolGate` enum; add `Provider.video` (boolean, "declared, never inferred; independent of `vision`"); name `read_video` in the `Tool` definition and its `gate` attribute; extend the `tool-offered-only-when-capable` invariant to `read_video`; add a scenario *Reading a local video* (steps mirroring *Reading a local image*). Run `make modelith-render`; `modelith lint` 0 errors / 0 warnings; `make modelith-check` no drift.
  - Do not: hand-edit the `.md`; touch the quality or environment models.
- [ ] T046 Run the full gate and the advisory checks
  - Dependencies: T030, T032, T033–T045
  - Read: `specs/truth/techstack.md` -> *Dependency vulnerability scan* row (the ≥ 1.26.11 floor; confirm `go version` ≥ 1.26.11 first)
  - Run: `make check-full` (= `make verify` [twelve members incl. `verify-no-network`, `verify-architecture` header-only, `verify-params` 0 sites, `verify-adr-index`, `modelith-check`] + the full E2E contract + `make test-race`), the topology audit (0 errors / 0 warnings), and the advisory `make modelith-drift` and `make dead-code` (no new findings). Confirm `go.mod` / `go.sum` unchanged.

## Pre-Delivery Inventory & Coverage Cross-Reference

### 1. Pre-Delivery Orphan Coverage Sweep (Orphaned Artifact Inventory)

**`truth-delta.md` non-NOOP rows → tasks**

| Owner · row | Action | Covered by |
| --- | --- | --- |
| techstack · *Video filesystem tool* | ADD | T003 (skeleton) · T029 (Green) · T039–T041 (witnesses) |
| techstack · *Image filesystem tool* (ceiling-table rename sentence) | MODIFY | T002 |
| techstack · *Agent tool schemas* (second gate, order, union) | MODIFY | T001 · T029 · T031 · T044 |
| techstack · *Provider entry schema* (`VIDEO`) | MODIFY | T001 · T004 · T029 |
| techstack · *Image content on the provider wire (OpenAI-compatible)* | MODIFY | T029 · T034 · T035 |
| techstack · *Image content on the provider wire (Gemini/Vertex)* | MODIFY | T002 (comment) · T029 · T034 · T036 |
| techstack · *Dependency vulnerability scan* (floor ≥ 1.26.11; ADR 0069 RF-069-5) | MODIFY | T046 (`make check-full` → `vulncheck` green on the provisioned Go ≥ 1.26.11) — the host bump itself was done 2026-12-07, before implementation |
| dsl-refine · `reading-a-local-video.feature` | ADD | T006–T026 · T029 · T030 |
| dsl-refine · `offering-the-agent-tools.feature` | MODIFY | T011/T020 (its new Example's steps) · T031 |
| dsl-refine · `chat/dsl.md` Given (round 099) | ADD | T006–T016 |
| dsl-refine · `chat/dsl.md` Then (round 099) | ADD | T017–T026 |
| dsl-refine · `the review shows every tool with no uses` row | MODIFY | T027 · T031 |
| dsl-refine · `the request offered exactly the agent tools` row (prose sentence; `Set` cell unchanged) | MODIFY | Phase 4B Shared Must Read · T031 (the round-090 doc-consistency test stays green) |

NOOP rows (`/axb-api-plan`, `/axb-data-plan`, the techstack other rows, the inspected-unchanged features) contribute no task.

**`research.md` Decisions → tasks**: D1 → T003 · T029 · D2 → T001 · T029 · T044 · D3 → T002 · D4 → T005 · T029 · T040 · D5 → T005 · T029 · T040 · D6 → T024 · T029 · T040 · D7 → T029 · T035 · D8 → T036 (no code change) · D9 → T033 · T037 · D10 → T027 · T031 · T032 · D11 → T005 · T039–T041 · D12 → T045 (ADR 0069 already delivered in `/axb-technical-research`) · D13 → T046 (`go.mod`/`go.sum` unchanged).

**`specs/truth/techstack.md` changed rows → tasks**: all seven covered above.

**Orphaned artifact count: 0.**

### 2. Claim→Witness Ledger (Claim→Witness Inventory Cross-Reference)

| Claim ID | Source Spec / Truth Anchor | Claimed Effect (Atomic Effect Claim) | Witness Type | Bound Task / Decision Record | Discriminating Falsifier | Status |
|---|---|---|---|---|---|---|
| CLM-001 | FR-001 | `read_video` is declared with required `filepath` + `reason`, `required ⊆ properties` | `[BDD-GREEN]` | T029 (`the request offered the read-video tool`) | drop `reason` from `required` → the Then reds | pending |
| CLM-002 | FR-002 | MP4 (with a `vide` track) → `video/mp4`; WebM (`DocType webm`) → `video/webm`, by content | `[BDD-GREEN]` + `[WITNESS]` | T029 · T040 | handler check → `ftyp`-only | pending |
| CLM-003 | FR-003, EC-002, EC-003, EC-004 | every non-video input is a recoverable `ERROR:` naming the found kind; nothing attached | `[BDD-GREEN]` + `[WITNESS]` | T029 (outline) · T040 | accept any EBML as WebM | pending |
| CLM-004 | FR-004, NFR-001 | `video/*` → `video_url` on the OpenAI-compatible wire | `[BDD-GREEN]` + `[WITNESS]` | T029 · T035 | revert to `image_url` | pending |
| CLM-005 | FR-005, FR-010, EC-001 | the selected family's ceiling (32 / 14 MiB), inclusive, refuses before the wire | `[BDD-GREEN]` + `[WITNESS]` | T029 (both families) · T039 | `>` → `>=`; swap ceilings | pending |
| CLM-006 | FR-006 | `VIDEO` defaults false; absent ⇒ not offered | `[BDD-GREEN]` | T029 (`neither` Example) | default the field to true | pending |
| CLM-007 | FR-007, SC-003 | `VIDEO` and `VISION` gate their tools independently; order base → image → video | `[BDD-GREEN]` + `[WITNESS]` | T029 · T031 · T044 | gate `read_video` on `Vision`; swap appends | pending |
| CLM-008 | FR-008 | `--tool-usage` lists `read_video` | `[BDD-GREEN]` | T031 | drop `Video: true` from the union spec | pending |
| CLM-009 | FR-009 | `video/*` → `inlineData` with its own `mimeType` on Gemini/Vertex | `[BDD-GREEN]` + `[WITNESS]` | T029 · T036 | hard-code `image/png` | pending |
| CLM-010 | FR-011 | one media message, call order, after all `tool` results | `[BDD-GREEN]` + `[WITNESS]` | T029 · T037 | prepend instead of append | pending |
| CLM-011 | FR-012 | a video counts as an equally sized image in the estimate | `[WITNESS]` | T033 | skip `video/*` in `EstimateTokens` | pending |
| CLM-012 | NFR-002, SC-004 | text-only / image-only bodies byte-identical on both families | `[WITNESS]` | T034 | all media → `video_url`; add `videoMetadata` | pending |
| CLM-013 | NFR-003 | every gate check is hermetic | `[WITNESS]` | T046 (`verify-no-network`, the E2E network guard — existing zero-tolerance gates) | a step that dials a real host → `network_guard_test` reds | pending |
| CLM-014 | NFR-004 | video bytes are never persisted | `[WITNESS]` | T038 | base64 into `Step.Result` | pending |
| CLM-015 | EC-005 | a reason-less `read_video` call never executes | `[WITNESS]` | T042 | exempt `read_video` from the gate | pending |
| CLM-016 | EC-006 | a stale `read_video` call without `VIDEO` takes the unknown-tool fold-back | `[WITNESS]` | T043 | append `read_video` unconditionally | pending |
| CLM-017 | EC-007, Q3 | a rejected video request fails as any provider failure; no `VIDEO` hint | `[BDD-GREEN]` | T029 (the rejecting-endpoint Example) | add a hint line naming `VIDEO` → `tellme says nothing about the video setting` reds | pending |
| CLM-018 | SC-001, SC-002 | both families carry the video; all refusal fixtures attach nothing | `[BDD-GREEN]` + `[WITNESS]` | T029 · T040 | as CLM-002/003/009 | pending |
| CLM-019 | SC-005 | each changed behaviour has a reproduced falsifier | `[WITNESS]` | T033–T044 (DoD: red-then-green recorded) | — (meta: the ledger's own Status column) | pending |
| CLM-020 | SC-006 | `make check-full` green; audit clean; no model drift; `go.mod` unchanged | `[WITNESS]` | T045 · T046 | — (the gates are the witnesses) | pending |
| CLM-021 | techstack *Video filesystem tool* row — "a fuzz target guards both walkers" | the walkers never panic on arbitrary bytes | `[WITNESS]` | T041 | remove the size-vs-header guard | pending |

**Unwitnessed and unapproved claim count: 0.** No `accepted-unwitnessed` record is needed.
