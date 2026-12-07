# System Analysis Plan — round 099 `099-read-video-tool`

**Owner**: `/axb-system-analysis` (RD) · **Input**: `spec.md` · `features/acceptance/reading-a-local-video-with-the-agent.feature` · `research.md` (Decisions 1–13) · `truth-delta.md` · `specs/truth/**` · ADR 0069

## Project Structure

### Document Structure (this feature)

```text
specs/plans/099-read-video-tool/
├── spec.md                      # /axb-specify
├── checklists/
│   └── requirements.md          # /axb-specify
├── truth-delta.md               # initialized and maintained by /axb-truth-delta
├── features/
│   └── acceptance/
│       └── reading-a-local-video-with-the-agent.feature   # /axb-spec-by-example
├── research.md                  # /axb-technical-research
├── plan.md                      # /axb-system-analysis (this file)
└── tasks.md                     # /axb-tasks
```

No `ui/` directory: `/axb-ui-plan` was skipped — the round adds no governed terminal UX surface (the `-i` TUI
prompt is untouched; the new behaviour is a tool the **model** calls, observed on the provider request and in
tool results).

**Truth this feature maintains**:

- **techstack** (`/axb-technical-research` — done): `specs/truth/techstack.md` — the new *Video filesystem
  tool (`read_video`)* row; the *Image filesystem tool*, *Agent tool schemas*, *Provider entry schema*, both
  *Image content on the provider wire* rows, and the *Dependency vulnerability scan* row (the Go ≥ 1.26.11
  floor, ADR 0069 RF-069-5) (MODIFY).
- **features/DSL** (`/axb-dsl-refine` — done; folded after the PR #213 review):
  - `specs/truth/features/cli/chat/reading-a-local-video.feature` — **ADD** (9 Rules / 26 scenarios: the
    MP4/WebM/content-sniffed reads and the `VIDEO` gate on both families, the refusals with their found-kind,
    the per-family size limits naming the MiB, the picture-then-video step on both families, the untouched
    no-video turn, the wrongly declared provider);
  - `specs/truth/features/cli/chat/offering-the-agent-tools.feature` — **MODIFY** (+1 Example: a `VIDEO`
    provider is offered `read_video`);
  - `specs/truth/features/cli/chat/accounting-for-the-tool-use.feature` — **MODIFY** (+1 Example: the review
    shows `read_video` never used — via the existing `the review shows the tool "{tool}" was never used` row);
  - `specs/truth/features/cli/chat/dsl.md` — **ADD** `## Given (round 099)` (14 rows) and `## Then (round 099)`
    (10 rows); **MODIFY** the three round-062 image Then rows (count only `image/*` `inlineData`), the
    `the review shows every tool with no uses` row (the union), and the `the request offered exactly the agent
    tools` row (a prose sentence);
  - `reading-a-local-image.feature`, `reporting-a-failed-provider-request.feature`, the root `dsl.md` —
    **NOOP** (inspected; reused verbatim).
- **contracts** (`specs/truth/contracts/**`): none — **NOOP by analysis decision** (see the Wave).
- **data** (`specs/truth/data/data-model.dbml`): none — **NOOP by analysis decision** (see the Wave).

### Source Structure (repository root)

```text
internal/
├── config/
│   └── config.go                       # Provider.Video (`VIDEO`)
├── app/deps/
│   └── deps.go                         # ToolSetSpec.Video
├── domain/llm/
│   └── token.go                        # unchanged — pinned (FR-012)
├── agent/
│   └── agentloop.go                    # unchanged — pinned (FR-011 placement)
├── cli/
│   └── reporting.go + the prompt path  # --tool-usage union; Video: provider.Video
└── infrastructure/
    ├── tools/
    │   ├── image.go                    # ceiling table renamed MediaCeilingForFamily
    │   ├── video.go                    # NEW — read_video, the MP4 box walk, the WebM DocType + track read
    │   └── testdata/video/             # NEW — header-only slices of real ffmpeg outputs + gen.sh (not run by gates)
    └── llm/
        ├── openai/client.go            # messageContent: the video_url branch
        └── gemini/client.go            # unchanged code — a mimeType pin; comment names both sniffs

cmd/tellme/
└── deps.go                             # assembleAgentTools: the VIDEO gate; resolveMediaCeiling

tests/e2e/steps/                        # fake-provider video Givens/Thens; synthetic fixture builders;
                                        # tool_usage.go recordableToolNames() gains read_video (ADR 0069 RF-069-4)

docs/domain-model/
└── tellme.modelith.yaml (+ .md)        # ToolGate `video`; Provider.video; Tool names read_video; a scenario
```

**Structure Decision**: one new production file (`internal/infrastructure/tools/video.go`) beside its sibling
`image.go`; every other change is a field, a branch, or a rename inside an existing file. No new package, no
new import edge (`video.go` imports only `domain/tools` and the stdlib, exactly as `image.go`), so
`verify-architecture`'s baseline stays header-only. Dependency direction is unchanged:
`domain` ← `app` ← `infrastructure` ← `agent` ← `ui` ← `cli`, with `cmd/**` and `tests/**` exempt.

## Analysis Process Planning

### System Interface Inventory

This requirement's inventory finds `3` system interfaces.

1. `cli` — the operator-facing command line
   - Endpoint type: `other — a plain line-oriented CLI (the executable contract under specs/truth/features/cli/**)`
   - Main interfaces: `the provider config key VIDEO (read at startup); the --tool-usage report on stdout; the agent tool results the model receives (read_video's text result and its ERROR: refusals); the unchanged provider-failure phrase and exit code (Q3)`
   - Requirement basis: `FR-006 "The provider config MUST accept a boolean VIDEO key, default false"; FR-008 "The --tool-usage recordable union MUST include read_video"; FR-003 / FR-005 (loud recoverable ERROR: tool results); EC-007 (provider error unchanged)`
   - Delegation: `Taken over by: /axb-dsl-refine (the CLI contract owner — a plain line-oriented CLI has no analysis planner)`

2. `provider-wire` — the outbound request tellme sends to an LLM provider
   - Endpoint type: `third-party — the OpenAI-compatible chat-completions wire and the Gemini/Vertex generateContent wire`
   - Main interfaces: `the offered tool declarations (read_video present iff VIDEO); the round-scoped media message carrying a video part — video_url on the OpenAI-compatible family, inlineData with a video mimeType on Gemini/Vertex; the byte-identity of text-only and image-only requests`
   - Requirement basis: `FR-004 "a video/* media part MUST be serialized as {"type":"video_url",…}"; FR-009 "an inlineData blob carrying its sniffed mimeType"; FR-007 (offered set iff VIDEO); FR-011 (one media message, call order); NFR-002 (byte-identical)`
   - Delegation: `Taken over by: /axb-dsl-refine (its observable contract is the fake providers' recorded request, asserted by CLI Thens; its technology decisions are already owned by /axb-technical-research — techstack rows + the live-spec check)`

3. `persisted-state` — files tellme writes under `$TELL_ME_HOME` and `~/.tellme/`
   - Endpoint type: `other — local files (history.jsonl, turns.log, tokens.log, tools-count.jsonl, the prompt log, the MCP tool cache)`
   - Main interfaces: `history_step (the step stores read_video's TEXT result — never the media); tool_usage_record (tool = "read_video", an open string)`
   - Requirement basis: `NFR-004 "Video media MUST NOT be persisted with the turn — the history step stores the tool's text result only"; FR-008 (records accumulate for read_video)`
   - Delegation: `Taken over by: /axb-dsl-refine (the observable record — read_video listed by the tool-usage review; the non-persistence of video is an unobservable claim routed to a [WITNESS] pin)`

There is no HTTP/API surface tellme **serves** (a CLI end — `specs/truth/contracts/**` does not exist), so
`/axb-api-plan` has no interface to take, and no persisted shape changes (the `persisted-state` interface keeps
every shape), so `/axb-data-plan` has none either; both are **skipped by analysis decision** and recorded as
`NOOP`s (the Wave's first delegation).

### UI review (the frontend / TUI rule)

Not applicable: the PM produced no `ui/**` (the round has no governed terminal UX surface), so there is
nothing to review for implementability.

### Analysis Process Arrangement

#### Wave 1

- Parallel analysis interfaces:
  - `cli`
  - `provider-wire`
  - `persisted-state`
- Analysis focus:
  - `cli: split the acceptance journey's operator-visible outcomes into interface Gherkin — the VIDEO key on both families, the --tool-usage review, the read_video tool results (success, the size refusal naming the family's MiB, the not-a-supported-video refusal with its found-kind), the unchanged provider-failure surface.`
  - `provider-wire: the recorded-request Thens — a video part's type and MIME per family, the decoded bytes equal to the fixture, the offered tool declarations, the picture-then-video order on one media turn after the tool results (both wire shapes), the no-video turn unchanged; and the image Thens must stop counting video inlineData parts.`
  - `persisted-state: confirm no persisted shape changes (history_step keeps {tool, arguments, result, signature} with the text result; tool_usage_record.tool is an open string; no new file) — what licenses the /axb-data-plan skip; read_video's appearance in the review is the observable record.`
- Arrangement rationale: `One wave: the three interfaces do not wait on each other's conclusions, and all land in one truth tree (specs/truth/features/cli/chat/**) with one shared dsl.md — so they are one merged handoff (Rule 3). The skip records launch first so /axb-dsl-refine reasons over a complete ledger and does not re-open the data question.`
- Delegation order:
  - `/axb-truth-delta (skip-record mode) — NOOP for /axb-api-plan (no served API surface) and NOOP for /axb-data-plan (no persisted shape change; media is in-flight only)`
  - `Taken over by /axb-dsl-refine — ONE merged handoff listing cli, provider-wire, and persisted-state, their focuses above, and the shared artifact boundary specs/truth/features/cli/chat/** (reading-a-local-video.feature ADD; offering-the-agent-tools.feature, accounting-for-the-tool-use.feature, dsl.md MODIFY)`

## Risk register (analysis-level)

| Risk | Where it is handled |
| --- | --- |
| The new DSL rows duplicate the image rows' wording and break `dsl-exact-one-match` | Wave 1 focus: distinct sentences ("video file" / "can take videos"), checked by the topology audit (advisory) and the godog step matcher |
| The offered-set row (`the request offered exactly the agent tools`) is bound to the base assembler by a doc-consistency test (round 090) | Unchanged base set; the capability note on that row is MODIFY-only — `/axb-dsl-refine` keeps the `Set` cell untouched |
| The E2E `recordableToolNames()` duplicate drifts from production | ADR 0069 RF-069-4 — updated by hand this round; `/axb-tasks` schedules it beside the production union change, and the new accounting Example witnesses `read_video` in the report directly |
| Synthetic fixtures share the parser's misreadings (e.g. the `hdlr` offset) | Research Decision 11: header-only slices of real ffmpeg outputs in the unit pins, plus a fuzz target seeded with every fixture; the E2E fixtures exercise only the acceptance rows |
