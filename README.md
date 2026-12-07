# tellme

A disciplined re-creation of **tell-me-go** driven by a strict **Behavior-Driven Development (BDD)** workflow.

---

## 🎯 Project Vision & Intention

`tell-me-go` is a high-performance, multi-provider reasoning agent CLI designed for terminal developer workflows. The original `tell-me-go` was built in a rapid, vibe-coding style; **tellme** is a disciplined re-specification of the same capabilities, built with an engineering-grade, test-first **BDD methodology** — and it is now a **stable, working CLI** in its own right.

It was built incrementally, one round at a time, through structured plan packages, explicit requirements verification, and continuous executable tests — rather than by rushing implementation. That discipline still governs **every** change, but the work has settled: the core capability is **delivered and stable**, and new rounds are driven by operator value or a [live issue](https://github.com/gosharplite/tellme/issues) rather than by a fixed roadmap:

- **PM Responsibility**: Clear requirements in business language (`spec.md`), acceptance journeys in Gherkin (`features/acceptance/*.feature`), and acceptance criteria verification.
- **RD Responsibility**: Decision-driven technical research (`research.md`), system architecture, single-source-of-truth contracts (`specs/truth/**`), executable interface Gherkin and DSL definitions (`specs/truth/features/**`), and strict Red-Green-Refactor implementation via TDD/BDD.
- **CLI-Streamlined Workflow**: Adapted specifically for a terminal CLI (omitting web UI mockups, focusing on terminal commands, flags, arguments, exit codes, stdin/stdout streams, and local state persistence).

---

## 🧭 Design Intent & Direction (operator-declared)

> **The authoritative home of the direction is [ADR 0061](docs/decisions/0061-operator-declared-direction.md)** —
> a superseding ADR records any direction change (never a README edit). This section is a **summary** that points at it.

`tellme` is not a feature-for-feature port of `tell-me-go`; it is a deliberate **re-specification** of the same capability, carried out with an engineering-grade BDD/SDD/TDD process. Three operator-declared directions define the target shape of `tellme` (see [ADR 0061](docs/decisions/0061-operator-declared-direction.md)):

1. **No security layer.** `tell-me-go` shipped `SafePath` authorization, consent prompts, command whitelists, and forbidden-character rules. In real usage the operator **always bypassed them** — the rules never held in practice, yet they caused the AI to *repeatedly fail* tool calls for no protection gained. A guardrail that is always disengaged is pure overhead, so `tellme` removes it entirely: tools read, write, and execute whatever they are given. The resulting risk (destructive commands, out-of-tree writes) is an **explicitly accepted operator decision**, not an oversight.
2. **No Windows.** Dropping Windows removes the entire cross-platform tax — path translation, `cmd`/PowerShell shell wrappers, Windows built-in probing, and separator handling. `tellme` targets **bash on POSIX** only.
3. **Bash-first execution.** `execute_command` (run through `bash -c`) is a **first-class primitive**, not a gated escape hatch. Because bash already provides piping and redirection, a separate `pipe_commands` tool is unnecessary and is not offered.

**Consequence — a deliberately small tool surface.** With no security layer and no Windows, a dedicated agent tool only earns its place if it beats bash on a real axis:

- **Context boundedness** — bash `cat`/`grep` are unbounded and can blow the model's context window; a bounded, own-contract tool protects it.
- **Determinism / testable contract** — in BDD a tool's output is *executable truth*; a fixed result shape is testable where a shell one-liner's is not.
- **Reliability** — exact-content writes and exact-block replacements are easy for a schema'd tool and error-prone in shell (`sed`/quoting).

The surface is therefore kept intentionally minimal: `execute_command` as the universal primitive, plus only the tools that clearly clear that bar — the reader family (`list_files`/`read_files`/`get_tree`), the bounded in-file content search `search_files` (round 071; ADR 0043), the write pair (`write_file`, `replace_text`), and the read-only `list_skills` (round 033); a provider that declares the `vision` capability is additionally offered `read_image` (round 062; ADR 0032), and one that declares `video` — independently — is offered `read_video` (round 099; ADR 0069). Tools that merely duplicate a trivial shell command are omitted rather than carried for parity.

*This direction is recorded in [ADR 0061](docs/decisions/0061-operator-declared-direction.md), which is its authoritative home (it is consistent with the project's earlier settled decisions — round 008 Clarify Q3 and round 021 D4 record "no security/consent layer" as a settled exclusion; rounds 012/015 declare POSIX-only). A direction change is recorded by a superseding ADR, not by editing this summary.*

---

## 🧩 Agent-Skills Compatibility (agentskills.io)

`tellme` consumes the **`SKILL.md` format** popularized by [agentskills.io](https://agentskills.io/home), but it is **agentskills.io-*shaped*, not conforming**: it adheres to the file format and the *progressive-disclosure* model, not to the ecosystem's client conventions or its governance.

- **Honoured.** A skill is a `SKILL.md` with `---` YAML frontmatter declaring `name` + `description`, plus a Markdown body. The three disclosure tiers map cleanly: the `list_skills` tool surfaces the **catalog** (name · description · location, path-sorted); the model opens the full `SKILL.md` with `read_files` on activation; and any bundled `scripts/`/`references/`/`assets/` are read on demand. Block-scalar `description`s (`>` / `|`) are supported ([ADR 0047](docs/decisions/0047-skill-frontmatter-block-scalars.md)).
- **Not honoured.** Discovery is **one root only** — `$TELL_ME_HOME/docs/skills/` (recursive); the cross-client `.agents/skills/`, `~/.agents/skills/`, and `.claude/skills/` locations are **not** scanned. Only `name`/`description` are parsed — `license`, `compatibility`, `metadata`, and `allowed-tools` are ignored; `name` rules (parent-directory match, character set) are not validated; and a duplicate `name` drops **silently** (first wins) rather than warning. There is **no `allowed-tools` pre-approval or host permission system** — tellme ships no security/consent layer ([ADR 0061](docs/decisions/0061-operator-declared-direction.md)).

**Consequence.** An agentskills.io-authored skill loads and runs once its directory sits under `$TELL_ME_HOME/docs/skills/`, and its extra frontmatter is tolerated — but any "tool boundary" / "preflight gate" / "host permission" language is **advisory for the model, not an enforced boundary**.

---

## 📚 Essential References

The development of `tellme` is anchored against two primary reference repositories:

### 1. `tell-me-go` (Capability & Architecture Reference)
- **Local Path**: `~/tmp/github/gosharplite/tell-me-go`
- **Upstream**: [github.com/gosharplite/tell-me-go](https://github.com/gosharplite/tell-me-go)
- **Role**: The functional benchmark and architecture reference.
  - Multi-provider reasoning support (Google Gemini, OpenAI, DeepSeek, Anthropic Claude, Moonshot Kimi, Z.ai GLM).
  - Provider-agnostic `Thought` reasoning model.
  - Built-in agentic tools: FileSystem, Git, AST Go analysis, system commands, MCP client, and enterprise integrations.
  - Context window control: token budgeting, automatic turn summarization, and turn pinning.
  - Session durability and persistence (`history.jsonl`, O(1) archive navigation, SQLite task/state storage).
  - Security and safety guardrails: `SafePath` authorization, run-away loop detection, and cost auditing. *(The `SafePath`/consent rules are deliberately **not** re-created in `tellme` — see [Design Intent & Direction](#-design-intent--direction-operator-declared).)*
  - Environment management: Niffler group/persona templates and provider hot-swapping.

### 2. `aixbdd-en` (BDD Execution, Skills & Domain Model Reference)
- **Local Path**: `~/tmp/github/gosharplite/aixbdd-en`
- **Upstream**: [github.com/gosharplite/aixbdd-en](https://github.com/gosharplite/aixbdd-en)
- **Provenance**: The **English translation of `aixbdd-tmg`** (itself a derivative of [AIxBDD](https://github.com/Waterball-Software-Academy/aixbdd)). `tellme` tracks `aixbdd-en` as its skill/model source: its default *project language* is **English**, and its **fixed DSL contract tokens** are the English ones (`DSL Sentence`, `Gherkin Params`, `Data Table Params`, `Default Params`, …) that `specs/truth/**` uses.
- **Role**: The operational engine and domain model for the BDD workflow.
  - **Canonical Domain Model** (`domain-model/aixbdd.modelith.md`): Defines core entities (`PlanPackage`, `Spec`, `AcceptanceFeature`, `TruthArtifact`, `TruthDelta`, `DSL`, `Task`), truth single-ownership, and step-to-DSL matching invariants.
  - **16 Specialized Skills** (`skills/axb-*`): Directs each phase from specification (`axb-specify`), acceptance journeys (`axb-spec-by-example`), technical research (`axb-technical-research`), system analysis (`axb-system-analysis`), executable DSL refinement (`axb-dsl-refine`), task generation (`axb-tasks`), to TDD implementation (`axb-implement`, `axb-bdd`).
  - **Dedicated Roles**: `roles/pm.yaml` and `roles/rd.yaml` enforce clean boundaries between PM requirement definition and RD engineering implementation — these live in the **upstream `aixbdd-tmg`** tree (not translated into `aixbdd-en`).
  - **CLI-Streamlined Workflow**: Standards for CLI BDD (skipping `/axb-ui-plan`, marking `/axb-api-plan` as NOOP, conditional `/axb-data-plan`, and treating interface Gherkin/DSL as executable CLI contract).

---

## 🛤️ Workflow Roadmap

Each iteration proceeds through the standard AIxBDD lifecycle — the skills in order, exactly as listed in [`aixbdd-en`](https://github.com/gosharplite/aixbdd-en) — creating the next `specs/plans/NNN-<slug>/` package:

1. `/axb-specify` (PM) — create a numbered plan package with `spec.md` + requirements checklist
2. `/axb-clarify-over-specs` (PM) — (optional) interactive requirement clarification, written back into the spec
3. `/axb-spec-by-example` (PM) — render the acceptance criteria into `features/acceptance/*.feature` (business language)
4. `/axb-ui-plan` (PM) — **only when the round has a governed UX surface**: terminal-mode frames (`ui/screens/*.txt`) for the interactive TUI; skipped for a plain line-oriented round
5. `/axb-technical-research` (RD) — technical research & update `specs/truth/techstack.md`
6. `/axb-system-analysis` (RD) — map the CLI interfaces into `plan.md`; orchestrates `/axb-api-plan` (RD) and `/axb-data-plan` (RD) via dependency waves
7. `/axb-dsl-refine` (RD) — split acceptance rules into executable interface Gherkin + DSL (`specs/truth/features/**`)
8. `/axb-tasks` (RD) — generate the BDD task list `tasks.md`
9. `/axb-implement` (RD) — One-Shot TDD execution, red → green → refactor via `/axb-bdd` (RD)

Supporting skills:
- `/axb-clarify` (PM/RD) — user interviews
- `/axb-truth-delta` (RD) — truth change tracking
- `/axb-gherkin-and-dsl` (PM/RD) — Gherkin/DSL standards + the topology audit script

> `tellme` does not use `/axb-constitution` — it has no `.agents/constitution/` governance surface; its durable decisions are recorded as ADRs under [`docs/decisions/`](docs/decisions/README.md).

### Developing CLI Applications

`tellme` is a line-oriented CLI that also ships an interactive TUI prompt (`-i`), so the workflow is streamlined:

1. **`/axb-ui-plan`** — terminal mode (rendered frames, never HTML) only when the round has a governed UX surface; skipped for a plain line-oriented round. On the RD side, `/axb-system-analysis` reviews the TUI surface but does not redo or re-plan it.
2. **Lean `/axb-system-analysis`** — `/axb-api-plan` is marked **NOOP** in `truth-delta.md` (a standalone CLI has no OpenAPI endpoints); `/axb-data-plan` is **conditional** — invoked only if the round manages persistent/local state (history, SQLite, JSON), otherwise NOOP.
3. **CLI contract via `/axb-dsl-refine`** — the `cli` interface is a first-class truth-tree interface; the executable Gherkin under `specs/truth/features/cli/**` and its `dsl.md` serve as the formal CLI contract and acceptance test runner.
