# Spec Quality Checklist: agent video input — `read_video` (round 099)

**Created Date**: 2026-12-07

**Feature Directory**: `specs/plans/099-read-video-tool`

**Spec Path**: `specs/plans/099-read-video-tool/spec.md`

## How to Use

- Check each item against the current `spec.md` content.
- If an item fails, add the concrete gap and fix direction in "Issues & Fix Log".
- If `NEEDS CLARIFICATION` remains, explicitly state whether it blocks downstream planning.

## Content Completeness

- [x] All required sections are complete
- [x] The feature topic, scope, and main flows are clearly expressed
- [x] No implementation technologies, frameworks, or code details are written as requirements
- [x] Edge cases cover the main high-risk scenarios
- [x] Key entities and success criteria are filled in, or explicitly explained as not applicable

## User Stories & Requirement Attribution

- [x] User stories are ordered by business value and delivery order
- [x] Every user story can be independently verified
- [x] Every user story includes acceptance scenarios
- [x] FR / NFR attributable to a single story hang directly under that story
- [x] Global requirements keep only cross-story or un-attributable entries
- [x] Formal requirements are not duplicated between the story area and the global requirements area

## Gaps & Clarify Strategy

- [x] Only high-impact gaps escalate to `/axb-clarify`
- [x] This round's clarify question count is kept to 1 to 3 questions
- [x] Low-risk undecided details are disclosed via `NEEDS CLARIFICATION` or assumptions
- [x] Remaining `NEEDS CLARIFICATION` items are marked whether they block downstream planning

## Verifiability & Success Criteria

- [x] Acceptance scenarios suffice to verify the main success paths
- [x] Success criteria are measurable, verifiable, and technology-neutral
- [x] All normative items (FR / NFR / SC / EC) are annotated with a Verification Intent
- [x] Assumptions express only premises and boundaries, without smuggling in new requirements
- [x] Requirements, edge cases, key entities, and success criteria are consistent with each other

## Issues & Fix Log

- **Wire shapes named in requirements (accepted)**: FR-004 / FR-009 name `video_url` and `inlineData`. For tellme the provider wire *is* the externally observable contract (the E2E harness captures the request at a fake provider), so the shape is a requirement, not an implementation detail — the round-062/063 precedent.
- **Clarify budget**: round 1 asked 3 questions (token estimate, WebM vs Matroska, provider-rejection hint); all answered with option 1. The issue's fourth question (the Gemini inline bound for video) is a live-spec **fact**, routed to `/axb-technical-research` under Bootstrap Agent Rule 12 rather than asked.
- **Gap found while writing (EC-003)**: HEIF/HEIC, AVIF, and M4A share the ISO-BMFF `ftyp` header with MP4, so the issue's sketch (`ftyp` at offset 4 → `video/mp4`) would mislabel them. The behaviour (refuse non-video brands) follows from D4; the mechanism (allow-list vs deny-list) is left to research.
- **`/axb-clarify-over-specs` pass (2026-12-07, PR #213 review `6214911422`)**: the review found that two ticks were true only on paper — "No implementation technologies … written as requirements" (NFR-001 named a test double, FR-012 a function, SC-006 make targets, Key Entities two type names) and "Every user story can be independently verified" (Story 2 said it had no value without Story 1, while Story 1 needed Story 2's key). Both are now true: the requirements were reworded technology-neutrally (the wire part names stay — see the first entry) and FR-006 moved under Story 1. The brand-based MP4 wording in FR-002 / FR-003 / EC-003 / Key Entities, overturned by research Decision 4, was replaced (R-1); the operator's two decisions were written back (R-2 audio-only WebM refused — FR-002, FR-003, EC-008, SC-002; R-3 the refusal names the family's MiB — FR-005, US3 scenario 2); EC-009 (legacy QuickTime without a leading `ftyp`) and EC-010 (size refusal wins over kind) were added; EC-005's intent now matches its unit-pin witness; EC-007's intent names the Example that carries it.

## Ready Judgment

- [x] Ready to proceed to downstream planning
- [ ] High-impact requirement gaps still need filling first

**Note**: No `NEEDS CLARIFICATION` marker remains (2026-12-07). FR-010's Gemini video bound was settled by the live-spec check (with the request-level headroom recorded as a residual), and EC-003's mechanism by research Decision 4 (a video track, not a brand). The spec, research, ADR 0069, and truth now agree.
