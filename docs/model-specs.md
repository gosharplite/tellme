# Model API Specs — How To Get Them Live

> **Status: descriptive reference, not truth.** On any conflict, [`specs/truth/**`](../specs/truth)
> wins (it describes *tellme's* observed wire behaviour). This file only records **where to fetch the
> upstream vendor specs** and **how to reproduce a call**, so a DeepSeek/Gemini issue can be checked
> against the current contract instead of a stale memory.
>
> **Last verified live: 2026-12-15** — the **DeepSeek** half re-verified on that date; the **Gemini** half
> last verified **2026-09-26** (not re-fetched on 2026-12-15). Status / content-type / bytes recorded below.
>
> **2026-12-15 — DeepSeek now serves markdown.** Every docs page has a `.md` sibling (append `.md` to the
> slug — §2.1), and the API-reference markdown carries the full **OpenAPI-shaped schema**
> (`operationId`, servers, auth, `#/components/schemas/...`, per-property `type` / `required` / `enum` /
> `minimum`), so a field-level diff no longer needs HTML grepping. There is still **no standalone OpenAPI
> document** (`…/openapi.yaml` / `…/openapi.json` → 404; no `llms.txt`). The earlier line *"DeepSeek
> publishes no machine-readable spec — only HTML docs"* described the HTML-only era and is retired.
>
> **A live probe was also run on 2026-12-15** (operator-approved, one trivial tool, ~25 small calls):
> the thinking-mode guide's hard rule — *`reasoning_content` must be echoed back when `tools` is sent,
> else 400* — **did not reproduce** (200 in every configuration tried). See **§2.4**, which also lists
> the smaller adapter-vs-schema deltas found in the same pass.

## 0. The one rule

When a DeepSeek or Gemini issue appears, do these **in order** — do not conclude from memory:

1. **Test egress** (is the sandbox online at all?). `curl -sS -o /dev/null -w '%{http_code}\n' <url>`
2. **Fetch the live spec** (§2 / §3 below) and compare the failing field/shape to the adapter.
3. **Reproduce the call** with a real credential (§5) — reading the spec is necessary, not sufficient;
   the defect is often in *tellme's* hand-rolled adapter, config expansion, or auth, not the API.

Access facts established on this host: general HTTPS egress works (no proxy needed); DeepSeek and
Google API hosts are reachable; credentials for both exist (§5). The repo's *tests* are deliberately
offline/hermetic — that does **not** forbid an operator/agent from checking a spec or pinging an API.

---

## 1. Quick reference

| Vendor | Live docs | Machine-readable spec | Live call | Wire tellme speaks |
| --- | --- | --- | --- | --- |
| **DeepSeek** | [api-docs.deepseek.com](https://api-docs.deepseek.com/) — HTML **+ a `.md` sibling per page** | ⚠️ **markdown schema** (append `.md`, §2.1 — OpenAPI-shaped; still no standalone `openapi.yaml`) | ✅ `DEEPSEEK_API_KEY` | OpenAI Chat Completions + DeepSeek deltas |
| **Gemini — public Gemini API** | [ai.google.dev/gemini-api/docs](https://ai.google.dev/gemini-api/docs) | ✅ **discovery doc** (§3.1) | ✅ (API key) | `generativelanguage.googleapis.com` |
| **Gemini — Vertex AI (what tellme uses)** | [cloud.google.com/vertex-ai/…](https://cloud.google.com/vertex-ai/generative-ai/docs/model-reference/inference) | ✅ **discovery doc** (§3.2) | ✅ service-account | `aiplatform.googleapis.com/…:generateContent` |

> **DeepSeek is still the exception on *form*:** it publishes **no standalone OpenAPI document** — but since
> 2026-12-15 every docs page has a **markdown sibling** (append `.md`) whose API-reference pages carry the
> complete schema in OpenAPI shape (§2.1) — that is the thing to diff an adapter against. Its API is
> self-described as *"compatible with OpenAI/Anthropic"*, so the authoritative *shape* spec is still
> **OpenAI's Chat Completions** spec **plus DeepSeek's deltas** (`thinking`, `reasoning_effort`,
> `reasoning_content`, `user_id`, the web tools).

---

## 2. DeepSeek

### 2.1 Docs — HTML **+ a markdown sibling per page** (still no standalone OpenAPI)

**Append `.md` to a docs path** and the site returns `text/markdown; charset=utf-8` (verified
2026-12-15). API-reference markdown is **OpenAPI-shaped and complete**: `operationId`, servers, auth
scheme, `#/components/schemas/...` references, then a `## Referenced schemas` section listing every
schema with its `type` / `required` / **Properties** / `enum` / `minimum`. Guides are prose markdown.

| Page | HTML path | Markdown | Verified (2026-12-15) |
| --- | --- | --- | --- |
| Create Chat Completion | `/api/create-chat-completion` | **`/api/create-chat-completion.md`** | HTML 200, 143,182 B · **MD 200, 51,718 B** |
| Thinking mode guide | `/guides/thinking_mode` | `/guides/thinking_mode.md` | MD 200, 12,958 B |
| Web tools guide | `/guides/web_tools` | `/guides/web_tools.md` | MD 200, 47,468 B |
| Vision guide | `/guides/vision` | `/guides/vision.md` | MD 200, 12,094 B |
| Responses API | `/api/create-response` | `/api/create-response.md` | MD 200, 41,608 B |
| Search / Fetch | `/api/search` · `/api/fetch` | same + `.md` | MD 200 (5,980 · 2,744 B) |
| Pricing / changelog | `/quick_start/pricing` · `/updates` | same + `.md` | MD 200 (15,612 · 23,754 B) |
| First call (root doc) | `/` (doc id `quick_start/your_first_api_call`) | `/quick_start/your_first_api_call.md` | MD 200, 3,876 B |

```bash
# the markdown spec: request properties + every referenced schema, in one greppable text file
curl -sL https://api-docs.deepseek.com/api/create-chat-completion.md -o /tmp/ds-ccc.md
grep -nE '^  - \*\*`|^### schema-' /tmp/ds-ccc.md      # the request properties + the schema headings
grep -n -iE 'reasoning_content|user_id|thinking|reasoning_effort|max_tokens' /tmp/ds-ccc.md
```

**The `.md` rules (all verified 2026-12-15):**

- Append `.md` to the **slug** with **no trailing slash**: `/api/create-chat-completion` 302s to
  `/api/create-chat-completion/`; `.md` → 200 while `/api/create-chat-completion/.md` → 404.
- The **root `/` has no `.md`** (`/index.md` → 404) — use the doc's own slug
  (`/quick_start/your_first_api_call.md`), or the zh-cn sibling (`/zh-cn/api/create-chat-completion.md`
  → 200; the markdown itself is per-locale).
- **Nothing advertises it**: the HTML has no markdown `rel="alternate"` (only hreflang), the sitemap's
  72 URLs are all HTML, and `Accept: text/markdown` does **not** negotiate — you get markdown only by
  appending `.md`.
- Markdown pages cross-link as `.md` (e.g. `…/quick_start/pricing.md`), so following links keeps you in
  markdown.
- A missing `.md` returns **404 *with* `text/markdown`** (13,541 B) — check the status code, not the
  content type. In particular `/api/deepseek-api.md` → 404 (the `/api/deepseek-api` landing page is
  HTML-only).

The HTML pages are **Docusaurus 3.1.0, server-rendered** — the text is in the raw HTML too, so the old
grep-only route still works for a quick mention count:

```bash
curl -sL https://api-docs.deepseek.com/api/create-chat-completion -o /tmp/ds.html
grep -o -iE 'reasoning_content|user_id|thinking|frequency_penalty|logprobs' /tmp/ds.html | sort | uniq -c
```

**Dead ends (verified 2026-12-15):** no standalone OpenAPI — `…/openapi.yaml`, `…/openapi.json`,
`…/api/openapi.json` and `…/swagger.json` all **404** (`text/html`, the site's 13,541 B "Page Not
Found"); `api.deepseek.com/openapi.json` → **401** (`application/json`). No `llms.txt` /
`llms-full.txt` (both 404). Do not treat any of these as a spec.

**Moved:** `…/guides/reasoning_model` → **404**; the guide is now `…/guides/thinking_mode`.

### 2.2 The OpenAI-compatible substrate

Because DeepSeek mirrors OpenAI's Chat Completions, the *authoritative* field/shape spec lives here:

```bash
curl -sL https://raw.githubusercontent.com/openai/openai-openapi/master/openapi.yaml \
  -o /tmp/openai-openapi.yaml   # 200, text/plain, ~2.0 MB
```

Read OpenAI for the *shape*; read the DeepSeek `.md` schema (§2.1) for the *deltas* — and for the fields
OpenAI does not have (`thinking`, `reasoning_effort`, `reasoning_content`, `user_id`,
`deepseek_web_search`, `deepseek_read_url`, `safety_check`).

### 2.3 tellme's DeepSeek wire

- Base URL: `https://api.deepseek.com` (tellme appends `/chat/completions`).
- Adapter: [`internal/infrastructure/llm/openai/client.go`](../internal/infrastructure/llm/openai/client.go)
  (the OpenAI-compatible family — labels `openai` / `deepseek` / `kimi`).
- Deltas tellme relies on: `finish_reason:"length"` output-cap guard (round 030),
  `usage.prompt_tokens_details.cached_tokens` / `completion_tokens_details.reasoning_tokens`
  (round 072), and (config-declared) the thinking toggle / `user_id`.
- The label→family map is single-owned in [`internal/infrastructure/llm/factory.go`](../internal/infrastructure/llm/factory.go).

**Checked against the live Chat Completions schema (2026-12-15)** — the fields the open issues and the
round-072 decoding care about:

| Field | Live shape (2026-12-15) | Note |
| --- | --- | --- |
| `thinking` | optional object, **nullable**, `type: enabled \| disabled` (required when present) | takes **precedence** over `reasoning_effort`; omitted → follows `reasoning_effort`; both omitted → thinking **enabled** |
| `reasoning_effort` | `none` · `low` · `high` · `max` (default `high`; `minimal`→`low`, `medium`/`xhigh`→`high`) | new beside `thinking` |
| `max_tokens` | optional, 1 … 393216; default 8K non-thinking · 64K thinking · 128K at `reasoning_effort: max` | **no `max_completion_tokens`** anywhere in the schema (→ issue **#195**) |
| `reasoning_content` | response message field, thinking mode only; also a beta *input* on the last assistant message for chat prefix completion | the surface issue **#194** wants to display |
| `usage.prompt_tokens_details.cached_tokens` | present; same value as `prompt_cache_hit_tokens` | round 072 stays correct |
| `usage.completion_tokens_details.reasoning_tokens` | present | round 072 stays correct; new sibling `safety_tokens` (only when `safety_check` is `high`) |
| `usage.server_tool_use` | optional, with the web tools (`tool_search`, …) | new |
| `user_id` | optional string | unchanged |
| `deepseek_web_search` · `deepseek_read_url` | server-side tools in `tools[]` | → issue **#203**; with web tools declared `tool_choice: required` is treated as `auto`, and `required` / named tool choices need thinking disabled (`400` otherwise) |

Also new on the docs since the 2026-09-26 check: a **Responses API** (`/api/create-response`), an
**Anthropic Messages API** guide, a Files API, standalone **Search** / **Fetch**, OCR, ASR, TTS, vision,
computer use, `safety_check`, `title`, `latest_reminder`, chat prefix completion (72 sitemap URLs).
Models (pricing page, 2026-12-15): **`deepseek-flash`** (served by DeepSeek-V4.1-Flash-1214; legacy
`deepseek-v4-flash` / `deepseek-v4-flash-vision-exp` still accepted but retired) and
**`deepseek-v4-pro`**. Changelog head: **2026-12-14**.

### 2.4 The `reasoning_content` echo rule — the guide says 400, the live API says 200 (probed 2026-12-15)

**What the guide says** (`guides/thinking_mode.md`, fetched 2026-12-15): in thinking mode the CoT is
returned as `reasoning_content` beside `content`, and whether it must be passed back depends on `tools`:

- *request **carries** `tools`* → *"the `reasoning_content` of all previous turns should be passed back
  to the API and will be concatenated into the context"*; *"the `reasoning_content` must be fully passed
  back to the API in all subsequent requests — even for turns where the model did not perform a tool
  call. If your code does not correctly pass back `reasoning_content`, the API will return a 400 error."*
- *request **does not** carry `tools`* → `reasoning_content` need not be passed back (and is ignored if sent).

**What the live API does** — a live probe (2026-12-15, `POST https://api.deepseek.com/chat/completions`,
one trivial `get_weather` tool, thinking on, operator-approved spend of ~25 small calls) reproduced
**no 400 in any configuration**:

| Scenario (assistant message echoed **without** `reasoning_content` unless stated) | Result |
| --- | --- |
| first call with `tools` — `deepseek-flash` / `deepseek-v4-pro` × thinking default · `thinking:{"type":"enabled"}` · `reasoning_effort:"max"` | 200, a `tool_call` returned, `reasoning_content` present (0–130 chars) |
| **follow-up with the tool result**, `tools` still sent — all six model × setting combinations | **200** (the guide's 400 did not fire) |
| follow-up **with** `reasoning_content` echoed (control) | 200 |
| follow-up with `reasoning_content: ""` or `null` | 200 |
| two-round tool chain, never echoing | 200 |
| a **completed** turn replayed in a NEW user turn (tools sent), no `reasoning_content` anywhere | 200 |
| follow-up with **no** `tools` at all | 200 |

**Conclusion (2026-12-15): plain Chat Completions does not enforce the documented rule.** The live
request schema agrees with the probe, not the guide: `ChatCompletionRequestAssistantMessage` lists
`reasoning_content` only as a *beta chat-prefix-completion* input (`prefix: true`, `api.deepseek.com/beta`),
and has no required-reasoning constraint. Treat the guide's 400 as a **documented contract that the live
API does not enforce today** — a latent risk, not an observed defect.

**What tellme does, and where it stands:**

- tellme **never reads or echoes `reasoning_content`** — the adapter decodes `choices[0].message.content`
  and `.tool_calls` only (`internal/infrastructure/llm/openai/client.go`), `llm.Message` has no reasoning
  field, and a `history.Step` has no place to keep one.
- tellme sends `tools` on **every** round (`internal/agent/agentloop.go`) and sets **neither** `thinking`
  **nor** `reasoning_effort` for the DeepSeek providers in `$TELL_ME_HOME/configs/*.yaml` → **thinking is
  on by default** (default effort `high`).
- **So no defect is observed today**: every probe configuration that matches what tellme sends returned
  200. What remains open is (a) the **contract risk** (if the rule is ever enforced, every
  tools-carrying follow-up would 400) and (b) the **quality** question (a follow-up round continues
  without the previous CoT — not measured here). The *display* half is issue **#194**.
- A cheap mitigation exists if the operator wants it: pin `thinking: {"type": "disabled"}` on the
  OpenAI-family wire (or send `reasoning_effort: "none"`), which makes the question moot for the
  tool loop. Not done — that is a behaviour decision, not a docs edit.

**Other deltas observed while diffing the adapter against the live schema (none a defect today):**

| Observation | Detail |
| --- | --- |
| `video_url` is **not** a DeepSeek content part | the request content-part union is `text` · `image_url` · `file`. Round 099's `video_url` is an *OpenAI-compatible-server* extension; it only bites if a `TYPE: deepseek` provider sets `VIDEO: true` (none does — `deepseek-flash` sets `VISION: true` only), and `read_image`'s `image_url` data URL **is** supported (JPEG/PNG/GIF/WebP) |
| `THINKING_LEVEL` → `reasoning_effort` is passed **verbatim** | the live enum is lowercase `none` · `low` · `high` · `max` (aliases: `minimal`→`low`, `medium`/`xhigh`→`high`; the guide also maps `ultra`→`max`). The Gemini entries in the config use `"HIGH"` — harmless there (a different adapter), but an out-of-enum value on a DeepSeek provider is untested |
| `frequency_penalty` / `presence_penalty` are **deprecated** (`deprecated: true`) | tellme does not send them ✓ |
| new response fields tellme ignores | `usage.completion_tokens_details.safety_tokens`, `usage.server_tool_use`, `server_tool_calls` on echoed assistant messages (web tools), `finish_reason` values `content_filter` / `insufficient_system_resource` / `aborted` |
| new request surfaces unused | `thinking`, `strict` tool mode, `file` content parts, `deepseek_web_search` / `deepseek_read_url`, `safety_check`, `title`, `latest_reminder`, and the separate **Responses** / **Anthropic Messages** APIs |

---

## 3. Gemini

Tellme drives the **Vertex AI** surface (`aiplatform.googleapis.com/.../publishers/google/models/...:generateContent`),
but the **public** Gemini API is the sibling and is the cleaner spec to read. Both publish a
**discovery document** — the real, machine-readable JSON schema (not rendered prose).

### 3.1 Public Gemini API discovery doc

```bash
# v1beta (~382 KB) and v1 (~236 KB) — both application/json
curl -sL 'https://generativelanguage.googleapis.com/$discovery/rest?version=v1beta' -o /tmp/gemini.v1beta.json
curl -sL 'https://generativelanguage.googleapis.com/$discovery/rest?version=v1'     -o /tmp/gemini.v1.json
```

```bash
# extract the request/response schemas (verified keys)
python3 - <<'PY'
import json; d=json.load(open('/tmp/gemini.v1beta.json'))
print('revision:', d['revision'])                       # e.g. 20260925
print('request :', list(d['schemas']['GenerateContentRequest']['properties']))
print('response:', list(d['schemas']['GenerateContentResponse']['properties']))
print('candidate:', list(d['schemas']['Candidate']['properties']))
PY
```

Verified: `GenerateContentRequest` → `systemInstruction, contents, toolConfig, generationConfig,
cachedContent, …`; `GenerateContentResponse` → `promptFeedback, candidates, usageMetadata,
modelVersion, responseId, …`; `models` methods include `generateContent`, `streamGenerateContent`,
`countTokens`, `embedContent`, …; a `UsageMetadata` schema is present.

### 3.2 Vertex AI discovery doc (the surface tellme uses)

```bash
curl -sL 'https://aiplatform.googleapis.com/$discovery/rest?version=v1' -o /tmp/vertex.v1.json   # 200, ~3.8 MB
# NOTE: version=v1beta on aiplatform returns 404 (verified) — use v1.
```

Discover other Google APIs via the index:

```bash
curl -sL 'https://www.googleapis.com/discovery/v1/apis?preferred=true' | \
  python3 -c "import sys,json;print([(i['name'],i['version']) for i in json.load(sys.stdin)['items'] if i['name'] in ('aiplatform','generativelanguage')])"
```

### 3.3 Docs pages (human-readable)

- `https://ai.google.dev/api/generate-content` (200) — public Gemini `generateContent` reference.
- `https://ai.google.dev/gemini-api/docs` (200).
- `https://cloud.google.com/vertex-ai/generative-ai/docs/model-reference/inference` (301 → 200) — Vertex inference reference.

### 3.4 tellme's Gemini wire

- Endpoint: `<configured URL>/<model>:generateContent` — e.g.
  `https://aiplatform.googleapis.com/v1/projects/<PROJECT>/locations/global/publishers/google/models/<model>:generateContent`.
- Adapter: [`internal/infrastructure/llm/gemini/client.go`](../internal/infrastructure/llm/gemini/client.go)
  (stdlib `net/http` only — **no Google SDK**).
- Auth: [`internal/infrastructure/llm/gemini/auth.go`](../internal/infrastructure/llm/gemini/auth.go) —
  service-account JSON → JWT-RS256 assertion → token at `token_uri`
  (default `https://oauth2.googleapis.com/token`), scope `…/auth/cloud-platform`, cached in memory.
- Fields tellme relies on: `contents`/`parts`, `role:"model"` `functionCall`, `role:"user"`
  `functionResponse`, `inlineData`/`mimeType`, `systemInstruction`, `generationConfig`, and
  `usageMetadata.cachedContentTokenCount` / `thoughtsTokenCount` (round 072), plus the replayed
  `thoughtSignature`.

---

## 4. Reconciling an adapter against the live spec

```bash
# 1. refresh the spec
curl -sL 'https://generativelanguage.googleapis.com/$discovery/rest?version=v1beta' -o /tmp/gemini.json
# 2. list what tellme emits / reads
grep -nE 'json:"|payload\[|map\[string\]any' internal/infrastructure/llm/gemini/client.go
# 3. compare each key against the discovery schema (e.g.)
python3 - <<'PY'
import json; d=json.load(open('/tmp/gemini.json'))
s=d['schemas']
for k in ['GenerateContentRequest','Content','Part','Blob','FunctionCall','FunctionResponse','UsageMetadata','GenerationConfig']:
    print(k, '->', list(s.get(k,{}).get('properties',{}))[:14])
PY
```

For DeepSeek, the shape check is the **`.md` schema** (§2.1) — request properties + every referenced
schema in one text file — plus `/tmp/openai-openapi.yaml` (§2.2) for the OpenAI substrate:

```bash
curl -sL https://api-docs.deepseek.com/api/create-chat-completion.md -o /tmp/ds-ccc.md
grep -nE '^  - \*\*`|^### schema-' /tmp/ds-ccc.md                # request properties + schema headings
grep -nE 'json:"' internal/infrastructure/llm/openai/client.go   # what tellme emits / reads
```

---

## 5. Credentials & reproducing a call

**Never print a secret.** Check *presence* only:

```bash
for v in DEEPSEEK_API_KEY GOOGLE_APPLICATION_CREDENTIALS GOOGLE_PROJECT_ID; do
  printenv "$v" >/dev/null && echo "$v = SET" || echo "$v = unset"
done
```

| Vendor | Credential source (resolved by `$TELL_ME_HOME/configs/*.yaml` `${VAR}` expansion) |
| --- | --- |
| DeepSeek | `${DEEPSEEK_API_KEY}` (inline bearer) |
| Gemini/Vertex | a **service-account JSON** path — e.g. `${NIFFLER_HOME}/secrets/key.json`; tellme mints the OAuth2 token itself |

```bash
# DeepSeek: minimal live ping (env var reference — the value is never echoed)
curl -sS https://api.deepseek.com/chat/completions \
  -H "Authorization: Bearer $DEEPSEEK_API_KEY" -H 'Content-Type: application/json' \
  -d '{"model":"deepseek-flash","messages":[{"role":"user","content":"ping"}],"max_tokens":8}' | head -c 400

# Gemini/Vertex: prefer the tellme binary (it mints the token from the SA key, no token on the CLI):
tellme -c "$TELL_ME_HOME/configs/butler.yaml" -r "ping"     # spends tokens — operator-gated
```

> **Live calls cost money and are operator-gated.** Prefer the **read-only** spec fetches (§2/§3) and
> the **hermetic** E2E fakes for regression; use a live ping only to confirm a suspected transport
> change. Tellme encodes only the single non-streaming **turn-loop subset** — a spec says what is
> *allowed*, not what tellme *uses*.

---

## 6. Checklist when an issue arises

- [ ] Egress OK? (`curl -o /dev/null -w '%{http_code}'`)
- [ ] Spec source refreshed (§2.1 DeepSeek **`.md` schema** / §3 Gemini discovery)?
- [ ] Field/shape diffed against the adapter (`grep json:"…"`)?
- [ ] If live: credential present (presence-only) and the call reproduced?
- [ ] Fix landed with an **executable witness** (per `axb-tasks` Claim→Witness; the ADR 0006 obligation)
      so the regression is caught without a live call next time?

---

## 7. Future direction — vendor API evolution (Gemini)

> Read as **directional, not a contract**: vendor roadmaps slip and shapes change. Re-fetch before acting.

**Gemini has its own native API — it is NOT the OpenAI spec.** tellme's `gemini` label drives the
**native Vertex `:generateContent`** shape (`{contents, parts, candidates}`), via
`internal/infrastructure/llm/gemini/`. Google *separately* offers an **OpenAI compatibility shim**
(point an OpenAI SDK's `base_url` at `https://generativelanguage.googleapis.com/v1beta/openai/`); the
docs *recommend calling the Gemini API directly*. So the OpenAI-compatible adapter in tellme serves
`deepseek`/`kimi`/`z.ai`/`openai` — **not** Gemini. (Relevant when issue #195's `max_tokens` field is
discussed: it is an **OpenAI-adapter** concern, unrelated to Gemini.)

**The actual Gemini trajectory: `generateContent` → the "Interactions API".** Verified live 2026-09-26:

| Fact | Source |
| --- | --- |
| Interactions API is **GA as of June 2026**, *"recommended for all new projects"*; `generateContent` is now *"considered legacy"* but *"remains fully supported"* | `ai.google.dev/gemini-api/docs/interactions-overview` |
| *"all new models, multimodal capabilities, tools, and agentic features will launch on the Interactions API"* | same |
| Shape: `outputs[]` → **`steps[]`** (typed, discriminated); `response_mime_type` → polymorphic `response_format`; legacy schema removal dated **June 8, 2026** (governed by an `Api-Revision` header) | `…/docs/interactions-breaking-changes-may-2026` |
| Server-side state: `previous_interaction_id`, `store=true` by default (`store=false` = stateless) | `…/docs/interactions-overview` |
| Thinking becomes **first-class**: a dedicated `thought` **step** (`signature` always present + optional `summary`). In `generateContent` there are **no dedicated thought blocks** — signatures are metadata attached to any part (e.g. inside `functionCall`); in Interactions, signatures live **only** in thought/tool steps and stateful mode manages them server-side | `…/docs/thinking` |
| New surfaces named: background/long-running (`background=true`), mid-flight steering, async tool calls, Batch, Webhooks, Flex/Priority inference, `serviceTier`, media resolution | overview + breaking-changes pages |

**What this means for tellme:**
- tellme is on the **supported legacy** track (`:generateContent`) for the **Vertex** surface — no forced migration, but **Vertex historically lags** the public API, so tellme's real clock is *"if/when Vertex adopts Interactions."*
- The gap **widens over time**: new capabilities land only on Interactions.
- **Reinforces Issues #194 / #196** (a single reasoning/CoT surface): the CoT is being **promoted to a first-class `thought` step** (`signature` + `summary`), and tellme's manual `thoughtSignature` echo is a `generateContent`-track concern that stateful Interactions would handle server-side.
- **Rule of thumb:** keep the **transport swappable** (it already is, behind `llm.Gateway`) so a future Interactions adapter is an **addition**, not a rewrite — and avoid deep new investment in generateContent-only assumptions.

---

*Sources verified 2026-09-26; the **DeepSeek** section re-verified **2026-12-15**. Vendor URLs and API
surfaces change; re-run §2/§3/§7 before trusting any date-stamped claim here. This document records
**how to fetch**, not the specs themselves.*
