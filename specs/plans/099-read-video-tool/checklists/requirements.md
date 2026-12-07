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

## Ready Judgment

- [x] Ready to proceed to downstream planning
- [ ] High-impact requirement gaps still need filling first

**Note**: Two `NEEDS CLARIFICATION` markers remain — FR-010 (the Gemini/Vertex inline bound for video, a live-spec fact) and EC-003 (the brand-check mechanism). **Neither blocks** `/axb-spec-by-example`: both are resolved in `/axb-technical-research`, and the acceptance behaviour they qualify is already settled.
