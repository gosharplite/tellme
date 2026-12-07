# ADR 0069 — Agent video input: `read_video`, offered when a provider declares `VIDEO: true`

- **Status:** Accepted
- **Date:** 2026-12-07
- **Deciders:** tellme owner (operator directive, 2026-12-07: *"Start a new aixbdd round, the goal is to close issue 212"*; the four product decisions D1–D4 taken by the operator before filing [#212](https://github.com/gosharplite/tellme/issues/212); Q1–Q3 in the round's `/axb-clarify`; R-2 and R-3 on the [PR #213](https://github.com/gosharplite/tellme/pull/213) review)
- **Related:** **ADR 0032** (agent image vision — this ADR **closes the `read_video` half of its §Forward RF-062-4**; `read_document` stays there) · **ADR 0033** (Gemini `inlineData`, the family-aware ceiling D4 reused here) · **ADR 0039** (`ToolSetSpec` — a capability is a field) · **ADR 0040** (in-band media, `tools.MediaTool`) · **ADR 0055** (round-scoped media placement) · **ADR 0061** (operator-declared direction — no security layer; small tool surface, D5) · **ADR 0012** (hermetic tests) · **ADR 0041** (the domain model moves in the same PR) · round-099 package `specs/plans/099-read-video-tool/` (`spec.md`, `research.md` Decisions 1–13)

## Context

ADR 0032 (round 062) gave tellme its first non-text capability, `read_image`, and deferred video as
**RF-062-4** — *"video is unsupported by DeepSeek"*. That reason was provider-shaped. Open-weight multimodal
models now read video, and self-hosted OpenAI-compatible servers accept it: on 2026-12-07 a llama.cpp
`b13024` `llama-server` (vision projector loaded, ffmpeg in the image) reported
`modalities: {vision: true, video: true}` and answered a chat request carrying a 661,813 B / 10 s MP4 as an
inline `video_url` part with HTTP 200 and 3,080 prompt tokens ([#212](https://github.com/gosharplite/tellme/issues/212) §4).

tellme could not use that: there was no tool to read a video, no config key to declare the capability, and
the OpenAI-compatible adapter rendered **every** media part as `image_url`. Bash cannot attach media to the
model's request, so a tool is the only route — the same small-surface argument (ADR 0061 D5) that admitted
`read_image`.

## Decision

- **D1 — Capability key.** A provider declares video with **`VIDEO: true`** (boolean, default `false`),
  beside `VISION`. Declared, never inferred; **independent** of `VISION` — neither implies the other.
  `deps.ToolSetSpec` gains a `Video` field (ADR 0039).
- **D2 — The tool.** A new **`read_video(filepath, reason)`**, offered **iff** `VIDEO: true`, a sibling of
  `read_image` with the same contract shape (required `reason`, 30 s reader default, nil-error timeout result,
  in-band media via `ExecuteMedia`, `ERROR:` refusals, no path boundary). `read_image` is unchanged. Offered
  order: base set → `read_image` (iff `VISION`) → `read_video` (iff `VIDEO`).
- **D3 — Both families.** OpenAI-compatible: a `video/*` part is serialized as
  `{"type":"video_url","video_url":{"url":"data:<mime>;base64,…"}}`; image parts keep `image_url`; text-only
  and image-only bodies are byte-identical. Gemini/Vertex: **no adapter change** — the part rides the existing
  `inlineData` blob with its own `mimeType`; no `videoMetadata` is sent.
- **D4 — Formats and size.** **MP4** and **WebM** only. One **media ceiling table** shared by both tools
  (`MediaCeilingForFamily`, renamed from `ImageCeilingForFamily`; 32 MiB OpenAI-compatible, 14 MiB
  Gemini/Vertex; inclusive); past it, a loud refusal before any request carries the file.
- **D5 — Content sniff (research Decisions 4–5; PR #213 review).** MP4 = a leading `ftyp` box **and** a bounded
  ISO-BMFF walk finding `moov → trak → mdia → hdlr` with handler `vide` — the **track handler**, not the brand,
  decides, because HEIF/HEIC, AVIF, and M4A share the `ftyp` header and an audio-only `isom` file carries a
  "video" brand. WebM = the EBML magic, the EBML header's `DocType` = `webm` (Q2), **and** a `Tracks` element
  before the first `Cluster` holding a `TrackEntry` with `TrackType` 1 (video) — so an audio-only WebM is
  refused like an audio-only MP4 (**R-2**, operator, 2026-12-07). Matroska is refused. Both walkers compare
  every declared size as `uint64` against the bytes remaining before converting it, only sub-slice the file
  (never allocate from a declared size), read `hdlr`'s `handler_type` at offset 16 (a FullBox), skip unknown
  and `Void`/`CRC-32` EBML elements by size, refuse a `0x00` vint lead byte, accept an unknown-size WebM
  `Segment`, NUL-trim `DocType`, and return at the first video track. A legacy QuickTime file without a leading
  `ftyp` is refused as unknown content.
- **D6 — The refusal names what it found (research Decision 6).** The size is checked first (a file both too
  large and not a video gets the size refusal). Then
  `ERROR: the content is not a supported video (expected MP4 or WebM; found <kind>).` with `<kind>` from a
  closed set: `a Matroska video` · `an AVI video` · `a picture` · `an MP4-family file with no video track` ·
  `a WebM file with no video track` · `unknown content` (incl. any structural error). The size refusal names
  the selected family's limit in MiB — `ERROR: the video is too large to send inline (it exceeds the N MiB
  limit).` — so a single global ceiling is observable as wrong (**R-3**, operator, 2026-12-07).
- **D7 — The payload estimate is unchanged (Q1 → 1).** A video counts by its base64 byte expansion, exactly
  as an image. The estimate's contract is responsiveness, not accuracy; it over-reports video (≈ 220k
  estimated vs 3,080 measured on the probe above) and the measured line corrects it the same turn.
- **D8 — A wrong declaration fails as any provider failure (Q3 → 1).** A provider that declares
  `VIDEO: true` but cannot decode video (e.g. llama.cpp without ffmpeg) surfaces today's provider error and
  exit code; no hint line is added.
- **D9 — Placement unchanged.** ADR 0055's round-scoped media message carries images and videos alike, in
  call order, after all the round's `tool` results. Video is not persisted in history (the step stores the
  tool's text), as for images.
- **D10 — `--tool-usage`.** The recordable union is the base registry ∪ the capability-maximal registry
  (`Vision` and `Video` both true), so `read_video` is listed with zero uses.

## Live-spec evidence (Bootstrap Agent Rule 12, fetched 2026-12-07)

- Vertex discovery doc `aiplatform v1` revision `20261201`: `Blob{mimeType, data}` is documented for
  *"images, audio, and video"*; `Part.videoMetadata` is optional.
- Vertex video-understanding page: `video/mp4` and `video/webm` listed for current models; inline part
  ≤ 256 MB and request ≤ 500 MiB on migrated (Gemini 3+) endpoints; non-migrated Gemini 2.5 endpoints keep
  undocumented legacy limits.
- Gemini Developer API video page: inline requests *"under 20MB total request size"*.
- The 14 MiB ceiling bounds the **part**: 14,680,064 B → 19,573,420 B in base64, which fits every bound found
  (426,580 B under the Developer API's 20 MB request bound) — kept. It does **not** bound the request: the
  persona, tool declarations, history and other media come on top (RF-069-6).

## Alternatives considered

- **A `MEDIA: [image, video]` list** instead of a second boolean — migrates every config's `VISION` (D1, operator).
- **"Video implies vision"** — one key switching two tools (D1, operator).
- **`read_image` accepting video, or a general `read_media`** — changes a settled contract / moves its truth (D2, operator).
- **OpenAI-compatible only** — a Gemini `VIDEO: true` would need a loud refusal (D3, operator).
- **A brand allow-list or deny-list for MP4** — both accept an audio-only `isom` file (research Decision 4).
- **Accepting any EBML file as WebM, or adding Matroska** — declined in Q2.
- **Reading only the WebM `DocType`** (this ADR's first draft) — accepts an audio-only WebM; superseded by R-2.
- **A duration-based estimate, or "unknown"** — declined in Q1.
- **A `VIDEO` hint on provider rejection** — declined in Q3.
- **An MP4/EBML parsing library** — a large dependency for four box types and one element (research Decision 13).

## Consequences

- The offered tool set is now a function of **two** independent capabilities.
- The OpenAI-compatible adapter branches on the MIME type for the first time; the `video_url` part type is a
  de facto server extension, not part of the OpenAI API — the operator's declaration is what licenses sending it.
- The domain model gains the `video` `ToolGate` value and `Provider.video` (same PR, ADR 0041).
- `go.mod`/`go.sum` unchanged; stdlib only.

## Verification

Hermetic only (ADR 0012): the E2E journey `reading-a-local-video.feature` through the fake OpenAI-compatible
and Gemini providers with synthetic fixtures generated in the test helpers; header-only slices of real
ffmpeg 7.0.2 outputs (faststart and `moov`-at-end MP4, `-f mov`, an fMP4 init segment, audio-only MP4/M4A,
VP9 and Opus-only WebM) committed with their generator script, so the sniff is not tested only against
fixtures written beside it; unit pins for the sniff matrix,
the ceiling boundary both ways per family, the `video_url` branch (a falsifiability witness — reverting it to
`image_url` reds), the Gemini `mimeType`, the text-only/image-only golden bodies, the estimate, the placement,
the four `VISION`×`VIDEO` offered sets, and the non-persistence of video; a fuzz target over both walkers. A
live spot-check against a real video-reading endpoint is a non-gating closeout step.

## Forward

- **RF-069-1** — the **Gemini/Vertex ceiling could rise** toward Vertex's 256 MB inline part on migrated
  endpoints; doing so splits the one table by endpoint generation, and the legacy endpoints' limits are
  undocumented. *Trigger:* an operator needs a video between 14 MiB and the provider's real bound on Vertex.
- **RF-069-2** — **`videoMetadata`** (`fps`, `startOffset`/`endOffset`) is not sent; the provider default
  (1 fps, whole clip) applies. *Trigger:* an operator needs clipping or a different sampling rate.
- **RF-069-3** — the **32 MiB OpenAI-compatible ceiling is unproven for video** against real servers'
  request-body limits (the probe was 0.66 MB); an over-limit request fails loudly at the provider.
  *Trigger:* a reported provider rejection of an in-ceiling video for size.
- **RF-069-4** — ADR 0032 **RF-062-12** (the E2E `recordableToolNames()` is a hand-kept duplicate of the
  production union) **fired once** this round — `read_video` was added to both sides by hand. Restated here;
  the shared enumerator is still not built. *Trigger:* a fourth capability-gated tool.
- **RF-069-5** — **this round also fired ADR 0066's RF-066-1** (the round-097 RF-067-5 class). On 2026-12-07
  `make verify` redded at `vulncheck` on a newly published stdlib advisory, **`GO-2026-6859`**
  (`net/http` — an HTTP/1 server crash from a `MaxBytesReader` header race; reached via
  `http.Client.Do` and, per the scanner, `fmt.Fprintf`), fixed only in **`go1.26.11`** — with **no repo
  change** (`dev` redded identically). Cleared per **ADR 0066 D3**: module half — nothing to do (no
  module advisory); toolchain half — the user-scoped SDK is now `~/sdk/go1.26.11` (operator-approved,
  2026-12-07). The recorded floor on the gate's `specs/truth/techstack.md` row is reconciled
  **≥ 1.26.10 → ≥ 1.26.11**. Two further stdlib advisories (`GO-2026-6866`, `GO-2026-6860`) are in
  imported packages but **not reached** by tellme's code, so the gate passes. **The underlying limit
  stands** (ADR 0066 §Forward): the floor is recorded, not machine-checked, so the next stdlib
  advisory will red the gate again with no repo change.
- **RF-069-6** — **the request can exceed a provider's request bound although each part fits.** A 14 MiB video
  part leaves 426,580 B under the Gemini Developer API's 20 MB **request** bound; the persona, the tool
  declarations, the history, and the round's other media come on top, and the media message stays in the turn
  for its later rounds. This is ADR 0032 RF-062-3 / RF-062-8 (no aggregate bound), made easier to reach by
  video. An over-bound request fails loudly at the provider, never silently. *Trigger:* a reported provider
  rejection of a request whose largest part was within its ceiling.
- **Unchanged and still open in ADR 0032:** `read_document` (RF-062-4's remainder), the Files-API leg
  (RF-062-2), an aggregate inline bound (RF-062-3/RF-062-8 — videos make it easier to reach), a CLI media flag
  (RF-062-5), media replay across sessions (RF-062-6).
