# vertical-slices — cli

Targets: cli

## Outcomes

1. `libretto slices <change>` reads the change's checklist — the file and the boxes `loop`
   reads — and names every box whose title is a layer or tests alone, exiting 1 when there
   is one; it prints the box count and exits 0 otherwise. A change with no checklist box is
   refused. Read-only; it needs no payload.

## Scope boundaries

**In:** `cmd/libretto/slices.go`, `slices_test.go`, dispatch, usage.
**Out:** running inside `loop`; any write.

## Constraints

- stdlib only; `checklistPath` and `checklistScope` from `loop.go`, never a second reader.

## Prior decisions

- **A box's title is its text up to the first ` · `**, lowercased, backticks and a leading
  article dropped. A title is a layer when it is only a layer noun — model, entity, schema,
  migration, table, repository, repo, store, dao, service, handler, controller, resolver,
  route, endpoint, api, view, component, page, ui, dto, singular or plural — optionally
  after `all`/`every`/`each` and before `layer`; or when it begins `all`/`every` and a
  layer noun. It is tests alone when it is `tests`/`the tests`, or begins `add`/`write`
  and then tests (assumed, 2026-12-17).

## Task breakdown

- the title rule, the scan, dispatch and usage

## Verification criteria

- **When a box's title is a layer — `the model`, `services`, `all the controllers`, `the
  repository layer` — or tests alone — `the tests`, `add unit tests` — `libretto slices
  <change>` shall name that box and exit 1.**
  Proof: cmd/libretto/slices_test.go TestSlicesFlagsAHorizontalCut
- **When every box is a slice — `one field, stored, served and proved`, `the model, its
  handler and its test for refunds` — `libretto slices` shall print the box count and exit 0.**
  Proof: cmd/libretto/slices_test.go TestSlicesPassesEndToEndBoxes
- **`libretto slices` shall read only the boxes under `## Checklist`, outside fences, and
  shall refuse a change with no box.**
  Proof: cmd/libretto/slices_test.go TestSlicesReadsOnlyTheChecklist
