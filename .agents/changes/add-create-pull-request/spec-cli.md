# add-create-pull-request — cli

Targets: cli

## Outcomes

- `libretto guard` refuses a request description — on `gh pr create` / `glab mr create`, on
  `gh pr edit` / `glab mr update` setting it, and on `git push` to a branch whose open request
  carries it — whose `## Evidence` section holds fewer than four top-level list items or no
  video link. A description under `## Demo` keeps the old rule: one video link passes.

## Scope boundaries

In: `cmd/libretto/guard.go` detection and refusal text, `guard_test.go`, the `guard install`
help in `main.go`. Out: the guard's change-folder rule; any reading of what an item says.

## Constraints

- An item is a line opening at column 0 with `- `, `* ` or `<n>. `; indented lines belong to
  it. The section runs from its heading to the next level-1 or level-2 heading.
- A video link may sit on any line of the section.
- Heading: `##`, then optionally any run of characters that are neither letters nor spaces
  followed by spaces, then `Evidence` or `Demo` as a whole word, any case. Passes:
  `## Evidence`, `## 📸 Evidence`, `## Demo`. Fails: `### Evidence`, `## Evidenceless`.

## Prior decisions

- **The guard blocks below four under `## Evidence`** — Pau, 2026-12-18: «Sí, que bloquee».
- **`## Demo` keeps the one-video rule**, so a request opened before this passes.
- **This change amends** the cli spec's guard criteria (around lines 2799–2811): their
  `## Demo` behaviour stands, scoped to that heading; the refusal now names `## Evidence`.

## Verification criteria

- **When a request is created with an `## Evidence` section of fewer than four top-level
  list items, `libretto guard` shall exit 2 and name the four-item floor, `## Evidence`,
  `libretto proof record` and `libretto proof host`.**
  Proof: cmd/libretto/guard_test.go TestGuardBlocksRequestWithFewerThanFourEvidences
- **When a request is created with an `## Evidence` section of four or more top-level list
  items and a video link, `libretto guard` shall exit 0.**
  Proof: cmd/libretto/guard_test.go TestGuardAllowsRequestWithFourEvidences
- **If the `## Evidence` section holds four items and no video link, then `libretto guard`
  shall exit 2.**
  Proof: cmd/libretto/guard_test.go TestGuardBlocksEvidenceWithoutVideo
- **When an edit sets, or a push meets an open request carrying, an `## Evidence` section of
  fewer than four items, `libretto guard` shall exit 2.**
  Proof: cmd/libretto/guard_test.go TestGuardAppliesTheFloorOnEditAndPush
- **Where the heading is `## Demo`, `libretto guard` shall exit 0 on one video link.**
  Proof: cmd/libretto/guard_test.go TestGuardKeepsTheDemoRule
- **`libretto guard` shall read `## 📸 Evidence` as the section and not `### Evidence` or
  `## Evidenceless`.**
  Proof: cmd/libretto/guard_test.go TestGuardReadsTheEvidenceHeading
- **Lines indented under an item, and loose lines, shall not count as items.**
  Proof: cmd/libretto/guard_test.go TestGuardCountsOnlyTopLevelItems
