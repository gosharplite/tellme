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
  tool (`read_video`)* row; the *Image filesystem tool*, *Agent tool schemas*, *Provider entry schema*, and
  both *Image content on the provider wire* rows (MODIFY).
- **features/DSL** (`/axb-dsl-refine` — next):
  - `specs/truth/features/cli/chat/reading-a-local-video.feature` — **ADD** (the interface-level split of
    the acceptance journey: the MP4/WebM/content-sniffed reads, both families, the refusals, the size limits,
    the picture-plus-video round, the untouched no-video turn);
  - `specs/truth/features/cli/chat/offering-the-agent-tools.feature` — **MODIFY** (the offered set under the
    four `VISION`×`VIDEO` combinations);
  - `specs/truth/features/cli/chat/accounting-for-the-tool-use.feature` — **MODIFY** (the `--tool-usage`
    recordable union lists `read_video`);
  - `specs/truth/features/cli/chat/dsl.md` — **ADD/MODIFY** rows for the video Givens (a video file, a
    provider that can take videos / both / neither, a Gemini provider that can take videos, an endpoint
    that rejects video), Whens (the model asks to read a video; one step reading an image then a video), and
    Thens (the request carried / no video; attached as `<mime>`; too large; not a supported video; the
    picture-then-video order; offered / no read-video tool; the report lists the read-video tool); and the
    `the request offered exactly the agent tools` row's capability note;
  - the provider-failure journey (`reporting-a-failed-provider-request.feature`) — **inspected**; the
    wrongly-declared-`VIDEO` Example is expected to reuse its existing Thens (Q3: unchanged surface).
- **contracts** (`specs/truth/contracts/**`): none — **NOOP by analysis decision** (see Wave 1).
- **data** (`specs/truth/data/data-model.dbml`): none — **NOOP by analysis decision** (see Wave 1).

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
    │   └── video.go                    # NEW — read_video, the MP4 box walk, the EBML DocType read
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
   - Delegation: `Taken over by: /axb-dsl-refine for the observable record; /axb-data-plan is skipped by analysis decision — no persisted shape changes (recorded NOOP)`

There is no HTTP/API surface tellme **serves** (a CLI end — `specs/truth/contracts/**` does not exist), so
`/axb-api-plan` has no interface to take; it is **skipped by analysis decision** and recorded as a `NOOP`.

### UI review (the frontend / TUI rule)

Not applicable: the PM produced no `ui/**` (the round has no governed terminal UX surface), so there is
nothing to review for implementability.

### Analysis Process Arrangement

#### Wave 1

- Parallel analysis interfaces:
  - `persisted-state`
  - (the skipped planners — `/axb-api-plan`, `/axb-data-plan`)
- Analysis focus:
  - `Confirm no persisted shape changes: history_step keeps its {tool, arguments, result, signature} shape with the text result; tool_usage_record's tool column is an open string; no new file. This is what licenses the /axb-data-plan skip.`
  - `Record the two skipped truth-owner planners in truth-delta.md (skip-record mode), each with its analysis decision.`
- Arrangement rationale: `The skip decisions must be on the ledger before /axb-dsl-refine runs, so the DSL owner reasons over a complete truth-delta and does not re-open the data question; the persisted-state check is independent of the CLI/wire split.`
- Delegation order:
  - `/axb-truth-delta (skip-record mode) — NOOP for /axb-api-plan (no served API surface) and NOOP for /axb-data-plan (no persisted shape change; media is in-flight only)`

#### Wave 2

- Parallel analysis interfaces:
  - `cli`
  - `provider-wire`
- Analysis focus:
  - `cli: split the acceptance journey's operator-visible outcomes into interface Gherkin — the VIDEO key's four combinations, the --tool-usage union, the read_video tool results (success text, the size refusal, the not-a-supported-video refusal with its found-kind), the unchanged provider-failure surface.`
  - `provider-wire: the recorded-request Thens — a video part's type and MIME per family, the decoded bytes equal to the fixture, the offered tool declarations, the picture-then-video order on one media message after the tool results, and the no-video turn unchanged.`
  - `Both: reuse the existing round-062/063 image Givens/Thens shape (fake provider "that can take images" → "that can take videos"; "the request carried the image file" → "the video file"), keeping one authoritative DSL row per sentence (dsl-exact-one-match).`
- Arrangement rationale: `Both interfaces land in the same truth tree (specs/truth/features/cli/chat/**) and share one dsl.md, so they are one merged handoff (Rule 3) — splitting them would have /axb-dsl-refine edit the same dsl.md twice. They depend on Wave 1 only for a complete ledger.`
- Delegation order:
  - `Taken over by /axb-dsl-refine — ONE merged handoff listing both interfaces (cli, provider-wire), their focuses above, and the shared artifact boundary specs/truth/features/cli/chat/** (reading-a-local-video.feature ADD; offering-the-agent-tools.feature, accounting-for-the-tool-use.feature, dsl.md MODIFY)`

## Risk register (analysis-level)

| Risk | Where it is handled |
| --- | --- |
| The new DSL rows duplicate the image rows' wording and break `dsl-exact-one-match` | Wave 2 focus: distinct sentences ("video file" / "can take videos"), checked by the topology audit (advisory) and the godog step matcher |
| The offered-set row (`the request offered exactly the agent tools`) is bound to the base assembler by a doc-consistency test (round 090) | Unchanged base set; the capability note on that row is MODIFY-only — `/axb-dsl-refine` keeps the `Set` cell untouched |
| The E2E `recordableToolNames()` duplicate drifts from production | ADR 0069 RF-069-4 — updated by hand this round; `/axb-tasks` must schedule it beside the production union change |
| Synthetic fixtures too thin to prove the box walk | Research Decision 11: unit pins over the full sniff matrix plus a fuzz target; the E2E fixtures exercise only the acceptance rows |
