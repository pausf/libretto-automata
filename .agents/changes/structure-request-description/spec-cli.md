# structure-request-description — cli

Targets: cli

## Outcomes

- `libretto guard` refuses `gh pr create` / `glab mr create`, an edit that sets the
  description, and a push to a branch whose open request's description, when the Evidence
  section holds fewer than four top-level list items or no video link. Its refusal names the
  floor, the heading and the two `proof` commands.

## Scope boundaries

In: `cmd/libretto/guard.go` detection, its refusal text, `guard_test.go`, the `guard install`
help line in `main.go`. Out: anything else the guard does (change-folder removal), any
reading of what an item says.

## Constraints

- An item is a line opening, at column 0, with `- `, `* ` or `<n>. `; lines indented under
  it belong to it. The section runs from its heading to the next level-1 or level-2 heading.
- Heading: `## Evidence` or `## Demo`, case-insensitive, optionally after an emoji or symbol.

## Prior decisions

- **The guard blocks below four** — Pau, 2026-12-18: «Sí, que bloquee».
- **`## Demo` is accepted alongside `## Evidence`**, so requests opened before this pass.

## Verification criteria

- **When a request is created whose Evidence section holds fewer than four top-level list
  items, `libretto guard` shall exit 2 and name the four-item floor.**
  Proof: cmd/libretto/guard_test.go TestGuardBlocksRequestWithFewerThanFourEvidences
- **When the Evidence section holds four or more top-level list items and at least one video
  link, `libretto guard` shall exit 0.**
  Proof: cmd/libretto/guard_test.go TestGuardAllowsRequestWithFourEvidences
- **If the section holds four items and no video link, then `libretto guard` shall exit 2.**
  Proof: cmd/libretto/guard_test.go TestGuardBlocksEvidenceWithoutVideo
- **Where the heading is `## Demo`, or carries a leading emoji, `libretto guard` shall read it
  as the Evidence section.**
  Proof: cmd/libretto/guard_test.go TestGuardReadsDemoAndEmojiHeadings
- **Lines indented under an item, and loose link lines, shall not count as items.**
  Proof: cmd/libretto/guard_test.go TestGuardCountsOnlyTopLevelItems
