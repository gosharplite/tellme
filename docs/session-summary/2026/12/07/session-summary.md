# Session Summary — 2026-12-07

> **Back-link**: [`STATUS.md`](../../../../../STATUS.md) — the live state. This file is the day's log, read by
> `SESSION-BOOTSTRAP.md` Step 5.

**Project**: tellme · **Repo**: `github.com/gosharplite/tellme` · **Workspace**: `~/tmp/github/gosharplite/tellme`
· **Session mode**: Claude Code (VS Code), operator-directed · **Branches**: `dev` (round base `d24223f`) →
`099-read-video-tool` → PR #213 → `dev` `b475c85` → `main` (`round-099`) · **Status at end of day**: round **099
DELIVERED / FROZEN**; `dev` clean; no round open.

---

## Session 91 — bootstrap → issue #212 → round 099 (`read_video`)

### At a glance

| Item | Outcome |
| --- | --- |
| Bootstrap | Steps 1–5 run; aixbdd skills (28) read; no `TELL_ME_HOME` in the shell (no peer agents); `dev` at `d24223f`; no summaries for 12-03…12-07 before today (latest 2026-10-27) |
| Round | **099 `099-read-video-tool`** — agent video input, closes **#212** (lifts the `read_video` half of ADR 0032 RF-062-4) |
| PR | [#213](https://github.com/gosharplite/tellme/pull/213) — 20 commits, human-merged into `dev` as **merge commit** `b475c85` |
| Governance | **ADR 0069** (new); ADR 0032 / 0066 index rows point to it; no ADR body edited |
| Gates | `make check-full` green on **Go 1.26.11**; topology audit PASSED; advisories clean; `go.mod` unchanged |
| Toolchain | `vulncheck` redded mid-round on **GO-2026-6859** (no repo change) → user-scoped Go bumped **1.26.10 → 1.26.11** (operator-approved); the stale `gofmt` wrapper (1.26.9) fixed; floor recorded ≥ 1.26.11 (RF-069-5) |
| Issue tracker | #212 closed (completed, by hand); #194–#197 and #203 left (no drifted reference) |

### The pipeline

| Step | Result |
| --- | --- |
| `/axb-specify` | `spec.md` (3 stories), `checklists/requirements.md`, `truth-delta.md` initialized; `/axb-clarify` round 1 — **Q1 → 1** (estimate unchanged), **Q2 → 1** (WebM vs Matroska by `DocType`), **Q3 → 1** (provider rejection unchanged) |
| `/axb-spec-by-example` | acceptance journey `reading-a-local-video-with-the-agent.feature` |
| `/axb-ui-plan` | skipped (no TUI surface) |
| `/axb-technical-research` | `research.md` D1–D13; live Vertex/Gemini spec check (discovery revision `20261201`); ADR 0069; techstack 1 ADD / 6 MODIFY / 1 NOOP |
| `/axb-system-analysis` | `plan.md`; api/data NOOP by analysis decision |
| `/axb-dsl-refine` | `reading-a-local-video.feature` 9 Rules / 26 scenarios; `chat/dsl.md` +14 Given / +10 Then; 5 rows MODIFY (incl. the stale `search_files` omission in the tool-usage union row) |
| `/axb-tasks` | `tasks.md` T001–T057 with a Setup phase and a 28-claim Claim→Witness ledger |
| `/axb-clarify-over-specs` | after the plan review: spec reconciled (MP4 by track, not brand), R-2 / R-3 written back, EC-008…EC-010 |
| `/axb-implement` | T001–T057 all done — Setup (Go floor, **real ffmpeg 7.0.2 header fixtures**), Foundational, Phase 3 via **26 parallel subagents** + a PASS review gate, Green + Refactor, **14 `[WITNESS]` pins** each with a reproduced falsifier, domain model + README, full gate |

### What shipped

- `config.Provider.Video` (`VIDEO`, default false, independent of `VISION`) → `ToolSetSpec.Video` → `read_video` appended after `read_image` (`cmd/tellme/deps.go`); the prompt path passes it (`internal/cli/turn.go`); `--tool-usage` unions with `deps.CapabilityMaximal()`.
- `internal/infrastructure/tools/video.go` + `video_sniff.go`: size checked first against the selected family's ceiling (`MediaCeilingForFamily`, renamed from `ImageCeilingForFamily`); MP4 by a bounded ISO-BMFF walk requiring a `vide` track handler (offset 16, `mdia`'s direct `hdlr` only); WebM by EBML `DocType webm` + a `TrackType 1` entry before the first `Cluster`; sizes compared as `uint64`, sub-slice only; closed-set refusal labels. A shared `readMediaFile` prelude serves `read_image` and `read_video`.
- `internal/infrastructure/llm/openai/client.go`: `video/*` → `video_url`; Gemini adapter unchanged (comment only).

### Decisions locked

| # | Decision | Source |
| --- | --- | --- |
| D1–D4 | `VIDEO` key · sibling tool · both families · MP4 + WebM with the existing ceilings | operator, on #212 |
| Q1–Q3 | estimate unchanged · WebM vs Matroska by `DocType` · provider rejection unchanged | `/axb-clarify` round 1 |
| R-1 | MP4 recognised by its video track, not its brand | `research.md` D4 |
| R-2 | audio-only WebM refused (video track required) | operator, PR review item 2 |
| R-3 | the size refusal names the family's MiB (32 / 14) | operator, PR review item 3 |
| RF-069-5 | Go toolchain floor ≥ 1.26.11 | operator-approved host bump |
| — | the "provider rejects the video" Example asserts the video was carried (red-first) | operator-agreed review fold |

### Reviews on PR #213 (all folded)

| Review | Outcome |
| --- | --- |
| `6214911422` (plan + truth) | 12 items + nits folded in `279ad5e` (spec reconciled, Gemini coverage, exact Then predicates, walker safety rules, real fixtures, headroom, process artifacts) |
| `7470253072` / `7470307015` (follow-ups) | fixture wording + Gemini call-order binding (`030723c`); then "nothing open" |
| `6215346811` (implementation) | 3 should-fix + smaller points folded in `067995c` (real top-level box order in the slices, a two-track audio-first fixture, the rejection Example red-first, four reviewer mutants now red, ledger statuses) |
| `7472059848` (fold check) | "fold holds; ready to merge" |

**Self-caught**: two witnesses were vacuous on their first run and their own falsifiers exposed it — the ceiling pin read its expected figure from the table under test, and the 4 KiB-cap row had no Segment after the header. The full gate also caught 27 unkeyed sniff-table rows (`verify-params` arm (d)) and two over-complex test helpers (`cyclop`).

### Commits (this round, `099-read-video-tool` → merged)

| Commit | Summary |
| --- | --- |
| `beb471a` · `bab3091` · `5bb1e4f` · `75e36c9` · `42d9a1d` · `8f9d704` | the six planning phases (specify → tasks) |
| `67fe58e` | Go ≥ 1.26.11 floor recorded (RF-069-5) |
| `279ad5e` · `030723c` | plan-review folds |
| `4fd7869` | Setup + Foundational (T001–T007) |
| `7f53214` | Phase 3 test alignment (T008–T036) |
| `dbb5e7c` · `326dddc` · `2205f6d` | Green / Refactor (T037–T040) |
| `345a825` · `0a5ecda` · `7a25ed1` | witness pins (T041–T054) |
| `f4a7b19` · `7ccc08f` | domain model + README; full gate (T055–T057) |
| `067995c` | implementation-review fold |
| `b475c85` | PR #213 merge into `dev` |

### Issue-tracker reconciliation (closeout Step 8)

- **Closed**: [#212](https://github.com/gosharplite/tellme/issues/212) — completed, by hand, with a linking comment (`issuecomment-7472098458`).
- **Left (accurate)**: #194, #195, #196, #197, #203 — none references a surface this round changed (grep for `ImageCeilingForFamily`, `messageContent`, `inlineDataParts`, `read_image`, `ToolSetSpec`, `RF-062-4`: no hits).

### Open items (non-blocking)

- ~~Live spot-check~~ — **done, passed** (2026-12-07, after the closeout; see *Live check* below).
- **Intermittent E2E timing failure (pre-existing)**: one `check-full` run failed `prompting-with-suggestions.feature:91` ("The operator accepts the current suggestion into the editor") — the suggestion rendered but the scripted Tab landed before it was live. No TUI/suggestion code changed this round; it passed 5/5 alone and in the next full runs. If it recurs, home it on a live issue.
- Deferrals of this round live in **ADR 0069 §Forward** (RF-069-1…6) — disclosures, not tasking.

### Next steps

1. Open the next round off `dev` via `/axb-specify` — a theme from **operator value or a live issue** (#194–#197, #203).
2. Re-read `SESSION-BOOTSTRAP.md` next session (active branch `dev`).

### PM follow-ups

- None required — spec, acceptance, and truth were reconciled within the round.

---

## Live check after the closeout (2026-12-07, ~13:01 UTC+8)

The non-gating **live spot-check** of ADR 0069 *Verification* was run and **passed** ([PR #213 comment `7472344406`](https://github.com/gosharplite/tellme/pull/213#issuecomment-7472344406)):

| Run | Result |
| --- | --- |
| Setup | `tellme` from `dev` `4387841` (post-merge); one `TYPE: "openai"` provider with `VISION: true` + `VIDEO: true` → a self-hosted **llama.cpp `b13024`** `llama-server` (Qwen4-35B-A3B GGUF + vision projector, `ffmpeg` in the image; `/props` → `video: true`) |
| MP4 | llama.cpp's `tools/mtmd/test-3.mp4` (661,813 B, 10 s, H.264) → `read_video` reported `video/mp4`; the next request's **measured** prompt grew **+3,141 tokens** (2,296 → 5,437; a direct API call with the clip costs 3,080) — decoded server-side; exit 0 |
| WebM | the same clip as VP9 + Opus (483,116 B) → `video/webm`; the same **+3,141 tokens**; exit 0 |

**Observations (no defect; not tasking):** the pre-flight estimate over-reports video as designed (ADR 0069 D7 / Q1) — `~222,692` estimated vs `5,437` measured for the MP4, and in the WebM run (where the model chose to cut frames with `ffmpeg` and `read_image` them) the estimate passed the 1,048,576 context while `21,423` were measured; display-only — a live issue if operators find it misleading. A positional prompt with an open stdin waits for stdin (the existing piped-input path) — scripted live runs pass `</dev/null`.

**Round 099 has no outstanding item.**
