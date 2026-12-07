# Truth Delta: 099

**Plan Package**: `specs/plans/099-read-video-tool`
**Truth Root**: `specs/truth`

<!--
  Every section needs at least one row; no row may be left as its placeholder at delivery.
  A `NOOP` row's `Reason` must say which situation applies: "inspected, nothing needed" (the owner
  read its scope and found it sufficient) or "not applicable, by analysis decision" (no planner or
  owner applied this round, e.g. a plain CLI has no API surface, so axb-system-analysis skipped
  axb-api-plan and records that here on the owner's behalf).
-->

## /axb-technical-research

| Action | Truth Spec | Change Summary | Reason |
| --- | --- | --- | --- |
| ADD | `specs/truth/techstack.md` — a new ***Video filesystem tool (`read_video`)*** row, immediately after the *Image filesystem tool* row | Records the tool as shipped current state: stdlib-only sibling of `read_image` (`internal/infrastructure/tools/video.go`, in-band media via `ExecuteMedia`); MP4 by a leading `ftyp` + a bounded ISO-BMFF walk requiring a `vide` track handler; WebM by the EBML header `DocType` = `webm`; the refusal text with its closed `found <kind>` set; the shared media ceiling (32 MiB / 14 MiB, inclusive) and its refusal; offered only under `VIDEO: true`; the resource contract; no path boundary; a fuzz target over both walkers. Policy: **ADR 0069**. | FR-001…FR-005, FR-010, EC-001…EC-004 (research Decisions 1, 3–6, 11, 13): a new tool's technology is techstack truth (the round-062 *Image filesystem tool* precedent). |
| MODIFY | `specs/truth/techstack.md` — the ***Image filesystem tool (`read_image`)*** row | The sentence "Video and document reads are **not** offered (video is unsupported by DeepSeek …)" becomes "Document reads are not offered …; video was likewise not offered until round 099 (ADR 0069), which adds the sibling `read_video`"; notes the ceiling table is now the shared **media** table (`MediaCeilingForFamily`, renamed from `ImageCeilingForFamily` — same values). `read_image`'s own behaviour is unchanged. | The old sentence becomes false this round; D4's single ceiling owner (research Decision 3). |
| MODIFY | `specs/truth/techstack.md` — the ***Agent tool schemas*** row | Adds the second, independent capability gate: `read_video` assembled iff `VIDEO: true` (`ToolSetSpec.Video`, ADR 0039); offered order base → `read_image` → `read_video`; the `--tool-usage` union = base ∪ the capability-maximal registry. | FR-007, FR-008 (research Decisions 2, 10). |
| MODIFY | `specs/truth/techstack.md` — the ***Provider entry schema*** row | Adds the `VIDEO` key (boolean, default false), declared not inferred, independent of `VISION`, honoured by both families; the existing "no second key exists" is scoped to images. | FR-006, D1. |
| MODIFY | `specs/truth/techstack.md` — the ***Image content on the provider wire (OpenAI-compatible)*** row | Adds the `video_url` data-URI part for `video/*` media (a de facto server extension, licensed by the `VIDEO` declaration); image parts keep `image_url`; text/image bodies byte-identical; images and videos share the round-scoped message in call order. | FR-004, FR-011, NFR-002 (research Decisions 7, 9). |
| MODIFY | `specs/truth/techstack.md` — the ***Image content on the provider wire (Gemini/Vertex)*** row | Records **no adapter change**: video parts ride the same `inlineData` blob with their sniffed `mimeType`; no `videoMetadata` sent; the 14 MiB ceiling kept, with the live-spec evidence (Vertex discovery revision `20261201`; Vertex 256 MB part / 500 MiB request on migrated endpoints; Developer API 20 MB request). | FR-009, FR-010 — resolves the spec's `NEEDS CLARIFICATION` on the Gemini video bound (research live-spec check, Decision 8). |
| NOOP | `specs/truth/techstack.md` — all other rows (Language · dependencies · MCP SDK · E2E harness · domain-model toolchain · quality gates · task runner) | Inspected, nothing needed: no new dependency (`go.mod`/`go.sum` unchanged), no new gate or dev tool, no harness change — the existing godog E2E and fake providers carry the journey. | NFR-003, SC-006 (research Decision 13). |

## /axb-api-plan

| Action | Truth Spec | Change Summary | Reason |
| --- | --- | --- | --- |
| NOOP | `specs/truth/contracts/**` | No change; the tree does not exist. | Not applicable, by analysis decision: tellme is a plain line-oriented CLI and serves no HTTP/API surface, so `/axb-api-plan` is skipped by `/axb-system-analysis` (`plan.md` interface inventory). The outbound provider wire is a third-party interface whose observable contract `/axb-dsl-refine` owns and whose technology `/axb-technical-research` owns. |

## /axb-data-plan

| Action | Truth Spec | Change Summary | Reason |
| --- | --- | --- | --- |
| NOOP | `specs/truth/data/data-model.dbml` | No change. | Not applicable, by analysis decision: no persisted shape changes this round — `history_step` keeps its shape and stores `read_video`'s **text** result (the media is in-flight only, NFR-004), and `tool_usage_record.tool` is an open string that simply gains a new value. `/axb-data-plan` is skipped by `/axb-system-analysis` (`plan.md` Wave 1). |

## /axb-dsl-refine

| Action | Truth Spec | Change Summary | Reason |
| --- | --- | --- | --- |
| _(pending — owner has not run)_ | `_(pending)_` | _(pending)_ | _(pending)_ |
