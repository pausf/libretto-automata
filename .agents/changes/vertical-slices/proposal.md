# vertical-slices

Tracker: none
Targets: payload
Durable decisions: the ones under Prior decisions below, in payload and cli

## The ask, verbatim

> haz esto

(Pau, 2026-12-17, over a table from a talk on testing with agents. The row: «Trocear por
funcionalidad completa (controller + servicio + repo + test), no por capas — 🟡 Lo hacemos
de hecho, pero ninguna regla lo exige». Relayed by the coordinating session as: in
write-tasks / write-plan, a rule that work is split into end-to-end slices — one use case
through every layer plus its test, deployable, maybe behind a flag — never layer by layer
("all controllers, then all services"); the cold spec-reviewer and work-reviewer flag a
checklist ordered by layer; a deterministic check if one is reasonable, otherwise why not.)

## Reading

`write-tasks` already says it — *Cut each box so it stands alone*, with the by-layer and
end-to-end rows — and closes with a ceiling: «nothing here can check a checklist». So the
rule exists and nobody enforces it. Three gaps: the slice is not said to be *deployable*
(behind a flag when users must not see it yet); neither cold reader is told to look; and
the mechanical half of a horizontal cut — a box that is a layer, a box that is only tests —
is checkable and unchecked. Not a bug: new enforcement of an existing rule.

## Decision log

### Session 2026-12-17
- Q: is a deterministic check reasonable? → A: for the mechanical half only. Whether a box
  merges alone is judgment; but a box titled by a layer ("the model", "all the services")
  or by tests alone ("add the tests") is a pattern, and a pattern is a check. `libretto
  slices <change>` names those boxes and exits 1; the rest stays with the readers (assumed)
- Q: a Go subcommand or a spec-drift mode? → A: a Go subcommand, beside `lessons --check`:
  it reuses `loop`'s checklist reader, so the two never disagree about which lines are boxes
  (assumed — rejected: spec-drift is already 900 lines of bash, and a second checklist
  parser in bash is a second definition of "box")
- Q: what is a box's title? → A: the box's text up to the first ` · `, lowercased, the
  checkbox and a leading article dropped (assumed)
- Q: which titles are layers? → A: a title that is only a layer noun, singular or plural,
  optionally prefixed by `all`/`every`/`each` and followed by `layer` — model, entity,
  schema, migration, table, repository, repo, store, dao, service, handler, controller,
  resolver, route, endpoint, api, view, component, page, ui, dto; or a title beginning
  `all`/`every` + one of those nouns (assumed)
- Q: which titles are tests alone? → A: a title that is `tests`, `the tests`, or begins
  with `add`/`write`/`cover with` followed by `tests`/`unit tests`/`e2e tests`/`the tests`
  (assumed)
- Q: where does the flow run it? → A: `write-tasks` after cutting, `spec-reviewer` in its
  mechanical half, both "where `libretto` is on PATH" (assumed)
- Q: does the work-reviewer look too? → A: yes, at the commits: a box closed by code that
  nothing calls yet is a finding against the slice rule (assumed)
- Q: write-plan? → A: its Task breakdown pillar is a list the checklist is cut against; one
  sentence there that the breakdown is by use case, not by layer (assumed)

## Outcomes

1. `write-tasks` says a box is one use case through every layer it needs, with its test,
   and deployable on its own — behind a flag when users must not see it yet; never "all the
   controllers, then all the services". Where `libretto` is on PATH it runs
   `libretto slices <change>` after cutting the boxes.
2. `write-plan`'s task breakdown is cut by use case, never by layer.
3. The `spec-reviewer` runs `libretto slices <change>` in its mechanical half, where the
   binary is on PATH, and reports a box cut by layer or by tests alone as a gap in the
   checklist.
4. The `work-reviewer` reports a closed box whose code nothing calls yet, or whose proof
   arrived in another box, as a finding against the slice rule.
5. `libretto slices <change>` reads the change's checklist — the boxes `loop` reads — and
   names every box whose title is a layer or tests alone, exiting 1 when there is one; it
   exits 0 with a count otherwise, and refuses a change with no box. Read-only.

## Scope boundaries

**In:** `skills/write-tasks/SKILL.md`, `skills/write-plan/SKILL.md`, `agents/spec-reviewer.md`,
`agents/work-reviewer.md`, `scripts/check-payload`, `cmd/libretto/slices.go` and its test,
the usage and dispatch, `AGENTS.md`'s command list.

**Out, named:**
- judging whether a box merges alone — reading, not a pattern; it stays with the readers
- feature flags as a mechanism — the payload says "behind a flag", the project owns how
- a layer vocabulary per project — one fixed list; a project whose layers are called
  something else is not caught, and that is the ceiling
- running `slices` inside `loop` or as a gate

## Constraints

- stdlib only; the checklist boundaries are `loop`'s `checklistScope`, never a second reader.
- `slices` needs no payload: it reads the project.

## Prior decisions

- **The slice rule is enforced in two halves** (assumed, 2026-12-17): the mechanical half —
  a box titled by a layer or by tests alone — by `libretto slices`; the judgment half —
  does it merge alone — by the two cold readers. A box can pass `slices` and still be a
  layer in disguise; the ceiling is named, not hidden.

## Task breakdown

- `libretto slices`: the title rule, the scan, dispatch and usage
- payload: write-tasks, write-plan, spec-reviewer, work-reviewer, check-payload rows
- AGENTS.md

## Verification criteria

Each row pins a sentence in a skill; the command's own criteria are in `spec-cli.md`.

- **write-tasks shall require each box to be deployable on its own, behind a flag when users
  must not see it yet, and shall name `libretto slices`.**
  Proof: scripts/check-payload
- **write-plan shall cut the task breakdown by use case, never by layer.**
  Proof: scripts/check-payload
- **The spec-reviewer shall run `libretto slices` and report a horizontal box as a gap.**
  Proof: scripts/check-payload
- **The work-reviewer shall report a closed box whose code nothing calls yet as a finding.**
  Proof: scripts/check-payload

## Approach

### Summary

One read-only Go subcommand over `loop`'s checklist reader, and five sentences of prose
with a wiring row each. `write-tasks`' existing section *Cut each box so it stands alone*
gets the deployable/flag sentence and loses its ceiling line "nothing here can check a
checklist", which becomes "the mechanical half is checked by `libretto slices`".

### Technical context

`cmd/libretto/loop.go`: `checklistPath`, `checklistScope`, `planLine`. Dispatch in
`main.go`/`root.go`, usage in `usage.go`. Blast radius: the files under *In*.

### The approach

`slices.go`: `boxTitle(text)` — up to the first ` · `, lowercased, backticks and a leading
article dropped. `horizontalCut(title)` — tests alone first, then a layer title or an
`all|every …` sweep. `slices(w, projectDir, args)` walks `checklistPath`'s file; for
`proposal.md` through `checklistScope`, for an old-layout `tasks.md`/`plan.md` every line
outside fences.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| a `spec-drift --slices` mode | a second checklist parser in bash, beside Go's |
| checking that each box carries `Closes:` | landing boxes legitimately close nothing; it would flag every change |
| a gate | it needs a change name and the gates take none |

### Risks

| Risk | Caught by |
|---|---|
| a real slice whose title starts with a layer word is flagged | the layer rule matches the whole title, not its first word: `TestSlicesPassesEndToEndBoxes` |

### Validation and rollback

Tests seen red before `slices.go` exists. Rollback: one revert.

## Checklist

- [ ] `libretto slices <change>`, its dispatch and usage · Closes: TestSlicesFlagsAHorizontalCut, TestSlicesPassesEndToEndBoxes, TestSlicesReadsOnlyTheChecklist
- [ ] payload prose and its check-payload rows; AGENTS.md's command list · waits on box 1 · Closes: the four scripts/check-payload criteria above
- [ ] land the deltas onto payload and cli · waits on boxes 1–2
