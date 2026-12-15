# Session Summary — 2026-12-15

> **Back-link**: [`STATUS.md`](../../../../../STATUS.md) — the live state. This file is the day's log, read by
> `SESSION-BOOTSTRAP.md` Step 5.

**Project**: tellme · **Repo**: `github.com/gosharplite/tellme` · **Workspace**: `~/tmp/github/gosharplite/tellme`
· **Session mode**: `butler` · **Branch**: `dev` (clean, `== origin/dev` at open) · **Status at end of day**:
**no round**; a **docs-only** refresh of the DeepSeek live-spec reference; `dev` propagated to `main`
(**no-ff**, **untagged** — docs-only, not a round; ADR 0026 tags rounds only). Last delivered round: **099**.

---

## Session 92 — bootstrap → "do the DeepSeek docs have markdown?" → docs-only refresh

### At a glance

| Item | Outcome |
| --- | --- |
| Bootstrap | Steps 1–5 run; 28 skills listed; peers `architect` / `coder` / `griller` (self `butler`); `dev` clean (`f761f56`); round 099 delivered/frozen; no summaries for 12-11…12-15 (latest 12-07 read) |
| Round | **none** — next round opens off `dev` via `/axb-specify` (operator value or a live issue; Bootstrap Agent Rule 11) |
| Question | the operator asked whether `api-docs.deepseek.com` had improved and now supports markdown |
| Answer (verified live) | **yes** — every docs page has a **`.md` sibling**; the API-reference markdown is a complete **OpenAPI-shaped schema**. Still **no** standalone `openapi.yaml` / `llms.txt`, and nothing advertises the `.md` |
| Artifact | [`docs/model-specs.md`](../../../../../docs/model-specs.md) — §2.1 rewritten (URL matrix + `.md` rules), §1/§2.2/§4/§6 updated, the "no machine-readable spec" claim retired, and a **live-schema table** added for the fields the open issues care about |
| Bootstrap | `SESSION-BOOTSTRAP.md` §6 + **Agent Rule 12** now name the `.md` schema (was "HTML docs") |
| Gates (docs) | no gate reads `docs/model-specs.md` (grep over `Makefile` / `scripts` / `*.go` → nothing); every recipe in the file was **run** as written; no product / `specs/truth/**` / `docs/domain-model/**` change; diff secret-scan clean |
| Delivery | `9f6c35a` on `dev` (docs-only, direct-to-`dev` per the 2026-09-26 session-82 precedent) + this closeout commit; propagated `dev → main` (**no-ff**, **untagged**) |

### What was verified live (2026-12-15, read-only fetches — no API call, no credential)

| Fact | Result |
| --- | --- |
| `…/api/create-chat-completion.md` | **200, `text/markdown; charset=utf-8`, 51,718 B** (HTML sibling 143,182 B) |
| `.md` on other pages | 200 `text/markdown` — `guides/thinking_mode` (12,958) · `guides/web_tools` (47,468) · `guides/vision` (12,094) · `guides/responses_api` (34,863) · `guides/anthropic_api` (35,733) · `updates` (23,754) · `news/news261214` (2,808) · `quick_start/pricing` (15,612) · `api/create-response` (41,608) · `api/search` · `api/fetch` · `zh-cn/api/create-chat-completion` |
| The `.md` rules | append `.md` to the **slug, no trailing slash** (`…/api/create-chat-completion/.md` → 404) · the root `/` has **no** `.md` (`/index.md` → 404; use `/quick_start/your_first_api_call.md`) · **nothing advertises it** (HTML has no markdown `rel="alternate"`; the 72-URL sitemap is HTML-only; `Accept: text/markdown` does **not** negotiate) · markdown cross-links as `.md` · a missing `.md` returns **404 with `text/markdown`** (13,541 B) |
| Dead ends (re-verified) | `…/openapi.yaml` · `…/openapi.json` · `…/api/openapi.json` · `…/swagger.json` → **404** `text/html`; `api.deepseek.com/openapi.json` → **401** `application/json`; `llms.txt` / `llms-full.txt` → 404 |
| Moved | `…/guides/reasoning_model` → **404**; the guide is now `…/guides/thinking_mode` |
| Structure | Docusaurus 3.1.0; the API-reference markdown is OpenAPI-shaped: `operationId`, servers, auth, `#/components/schemas/...`, then a `## Referenced schemas` section with per-property `type` / `required` / `enum` / `minimum` |

### Schema facts recorded (relevant to the live issues)

- `thinking` (optional, **nullable**, `type: enabled | disabled`, takes **precedence** over `reasoning_effort`) ·
  `reasoning_effort` (`none` · `low` · `high` · `max`, default `high`; `minimal`→`low`, `medium`/`xhigh`→`high`).
- `max_tokens` 1 … 393216 (default 8K non-thinking · 64K thinking · 128K at `reasoning_effort: max`);
  **no `max_completion_tokens`** in the schema → issue **#195**.
- `reasoning_content` on the response message (thinking mode only; also a beta *input* for chat prefix
  completion) → issue **#194**.
- `usage` — `prompt_tokens_details.cached_tokens` and `completion_tokens_details.reasoning_tokens` **unchanged**
  (round-072 decoding stays correct); new siblings `completion_tokens_details.safety_tokens`,
  `usage.server_tool_use`. `user_id` unchanged.
- `deepseek_web_search` / `deepseek_read_url` server-side tools → issue **#203** (with web tools declared,
  `tool_choice: required` is treated as `auto`; `required` / named tool choices need thinking disabled → `400`).
- Docs growth since 2026-09-26: Responses API, Anthropic Messages API guide, Files API, standalone Search /
  Fetch, OCR, ASR, TTS, vision, computer use, `safety_check`, `title`, `latest_reminder`, chat prefix
  completion. Models: **`deepseek-flash`** (served by DeepSeek-V4.1-Flash-1214) and **`deepseek-v4-pro`**;
  changelog head **2026-12-14**.

### Decisions locked

| # | Decision |
| --- | --- |
| **D1** | Refresh [`docs/model-specs.md`](../../../../../docs/model-specs.md) **in place** (it is the descriptive home of the fetch procedure) — no new doc, no ADR (docs-only, descriptive, subordinate to `specs/truth/**`). |
| **D2** | The **Gemini** half was **not** re-fetched: the header says so explicitly (DeepSeek 2026-12-15 · Gemini 2026-09-26). |
| **D3** | Land **directly on `dev`** (docs-only; 2026-09-26 session-82 precedent), then propagate `dev → main` (**no-ff**, **untagged** — ADR 0026 tags rounds only). |
| **D4** | The markdown schema is recorded as the **adapter-diff source for DeepSeek**; the OpenAI Chat Completions spec stays the *substrate* shape reference. |

### Commits

| Commit | Note |
| --- | --- |
| `9f6c35a` | `docs(model-specs): DeepSeek docs now serve markdown — .md schema, .md rules, live Chat Completions deltas` |
| *(this closeout, on `dev`)* | `docs(closeout): 2026-12-15 — DeepSeek .md spec refresh; STATUS + session-92 summary` |

### Open items (non-blocking)

- **None new.** The 5 live issues are untouched (#194–#197, #203) — the refresh records facts they will need,
  it does not change them. No open-items index on `STATUS.md` (Rule 17).

### Next steps

1. Open the next round off `dev` via `/axb-specify` — a theme from **operator value or a live issue**
   (#194–#197, #203).
2. Re-read `SESSION-BOOTSTRAP.md` next session (active branch `dev`).

### PM follow-ups

- None (docs-only; no spec, acceptance, or truth change).

---

## Session 92 (cont.) — "is tellme still calling the right DeepSeek API?" → a live probe + §2.4

The operator asked whether tellme still uses the correct DeepSeek API. An adapter-vs-live-schema diff
(`internal/infrastructure/llm/openai/client.go` + `factory.go` against the 2026-12-15 `.md` schema)
found the transport/payload shapes **correct**, and **one documented contract the adapter does not
implement**: the thinking-mode guide's rule that `reasoning_content` must be echoed back on every
request that carries `tools` ("else the API returns a 400 error"). Operator said **go** to a live probe.

### The probe (operator-approved; key presence-only, never printed)

`POST https://api.deepseek.com/chat/completions`, one trivial `get_weather` tool, ~25 small calls
(4 throwaway python probes in `/tmp`, never in the repo):

| Scenario (assistant message echoed without `reasoning_content` unless stated) | Result |
| --- | --- |
| first call with `tools` — `deepseek-flash` / `deepseek-v4-pro` × thinking default · `thinking:{"type":"enabled"}` · `reasoning_effort:"max"` | 200, `tool_call` returned, `reasoning_content` present (0–130 chars) |
| follow-up with the tool result, `tools` still sent — all six model × setting combinations | **200 — no 400** |
| follow-up **with** `reasoning_content` echoed (control) | 200 |
| `reasoning_content: ""` and `reasoning_content: null` | 200 |
| two-round tool chain, never echoing | 200 |
| completed turn replayed in a NEW user turn (tools sent), no `reasoning_content` anywhere | 200 |
| follow-up with no `tools` at all | 200 |

**Verdict**: the guide's 400 **did not fire**; the live `ChatCompletionRequestAssistantMessage` schema
agrees with the probe (it lists `reasoning_content` only as a *beta chat-prefix-completion* input).
So **no defect today** — the finding is a latent contract risk (tellme sends `tools` on every round and
sets neither `thinking` nor `reasoning_effort`, so thinking is on by default) plus a quality question
(a follow-up continues without the previous CoT — not measured). The display half is issue **#194**.
Fix design (echo `reasoning_content` vs pin `thinking: disabled`) — **operator deferred ("ask me later")**.

### Other deltas recorded (none a defect)

`video_url` is not a DeepSeek content part (`text | image_url | file`; only bites if a `deepseek` provider
sets `VIDEO: true` — none does) · `THINKING_LEVEL` → `reasoning_effort` passed verbatim (live enum is
lowercase) · `frequency_penalty` / `presence_penalty` are deprecated (tellme doesn't send them) · several
new fields/surfaces ignored (`safety_tokens`, `server_tool_use`, `server_tool_calls`, `strict`, `file`
parts, web tools, Responses / Anthropic Messages APIs).

### Artifact & commit

[`docs/model-specs.md`](../../../../../docs/model-specs.md) gains **§2.4** (the guide-vs-probe record, the
"what tellme does" position, and the deltas table) + a header pointer. Docs-only; no product /
`specs/truth/**` / `docs/domain-model/**` change; no gate reads the file.

