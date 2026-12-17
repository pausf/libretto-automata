# vertical-slices

Tracker: none
Targets: payload
Durable decisions: the ones under Prior decisions below, in payload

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

`write-tasks` already carries most of it — *Cut each box so it stands alone*, with the
by-layer and end-to-end rows — and ends on a ceiling: a box cut horizontally «surfaces at
phase 6 or in the 6→7 review, never in a gate». So the rule exists, but nothing names the
readers who are supposed to catch it, the slice is never said to be *deployable* (behind a
flag when users must not see it yet), and `write-spec`'s task breakdown pillar — what the boxes are
cut against — says nothing about layers. New enforcement of an existing rule, by the two
cold readers. No deterministic check: see the decision log.

## Decision log

### Session 2026-12-17
- Q: is a deterministic check reasonable? → A: no. A box's title naming a layer ("the
  model", "all the services") is a pattern, and was prototyped as `libretto slices`; it was
  dropped before landing. payload's Prior decision *Nothing checks a plan's content, and
  nothing can* already answers this exact question — "the replacement, the day that bites,
  is a reviewer finding and not a longer regex" — and AGENTS.md asks a defect seen in a real
  run before a new check, which nobody has seen. A layer vocabulary is per project
  ("resolver", "use case", "slice" itself), so the regex would be the drift that decision
  names. The two cold readers are the replacement it names, and this change installs them
  (from the cold read, which cited both)
- Q: which decision does the delta amend? → A: *The vertical-slicing rule lands in
  `write-plan` alone* is stale: the cut moved to `write-tasks` with the checklist on
  2026-08-17 (`scripts/check-payload` line 331 records it). It is restated as `write-tasks`
  owning the cut and `write-spec` cutting the breakdown by use case; *Nothing checks a plan's
  content* stands, with the two readers as the reviewer finding it names. No promise is
  reversed (assumed)
- Q: what does a reader do with a horizontal box? → A: the spec-reviewer reports it as a
  gap in the checklist, before the stop; the work-reviewer reports a box closed by code
  nothing calls yet, or whose proof came in another box, as a finding against the slice
  rule; review-work fixes it like any finding — by merging the boxes' work into one
  slice (assumed)
- Q: the trial run? → A: one trial run after all four changes on this branch land, covering
  them together (assumed — four runs of the same throwaway project cost four times and find
  the same friction)

## Outcomes

1. `write-tasks` says a box is one use case through every layer it needs, with its test,
   and deployable on its own — behind a flag when users must not see it yet; never "all the
   controllers, then all the services". Its ceiling names the two readers that catch a
   horizontal cut.
2. `write-spec`'s task breakdown is cut by use case, never by layer.
3. The `spec-reviewer` reports a box cut by layer, or a box that is tests alone, as a gap in
   the checklist.
4. The `work-reviewer` reports a closed box whose code nothing calls yet, or whose proof
   arrived in another box, as a finding against the slice rule.

## Scope boundaries

**In:** `skills/write-tasks/SKILL.md`, `skills/write-spec/SKILL.md`, `agents/spec-reviewer.md`,
`agents/work-reviewer.md`, `scripts/check-payload`.

**Out, named:**
- a deterministic check — why: Decision log
- feature flags as a mechanism — the payload says "behind a flag", the project owns how

## Constraints

- One `check_wiring` row per new sentence, no other row.

## Prior decisions

- **The slice rule is enforced by the two cold readers** (assumed, 2026-12-17): the
  spec-reviewer before the stop, the work-reviewer at the seam. No check reads a box's title.

## Task breakdown

- write-tasks, write-spec, spec-reviewer, work-reviewer, and their wiring rows

## Verification criteria

Each row pins a sentence, never that a session obeys it.

- **write-tasks shall require each box to be deployable on its own, behind a flag when users
  must not see it yet.**
  Proof: scripts/check-payload
- **write-tasks shall name the spec-reviewer and the work-reviewer as the readers that catch
  a horizontal cut.**
  Proof: scripts/check-payload
- **write-spec shall cut the task breakdown by use case, never by layer.**
  Proof: scripts/check-payload
- **The spec-reviewer shall report a box cut by layer, or a box of tests alone, as a gap.**
  Proof: scripts/check-payload
- **The work-reviewer shall report as a finding a closed box whose code nothing calls yet,
  or whose proof arrived in another box.**
  Proof: scripts/check-payload

## Approach

### Summary

Four sentences of prose, one wiring row each, in the files that cut and read checklists.

### Technical context

`skills/write-tasks/SKILL.md` §*Cut each box so it stands alone*; `write-spec`'s task
breakdown paragraph; `agents/spec-reviewer.md` §*The checklist, box by box*;
`agents/work-reviewer.md` §*What you check*.

### The approach

Add, never rewrite: the deployable/flag sentence after "Closing a box leaves the tree green
and mergeable on its own"; the ceiling paragraph names the two readers; spec-reviewer's
gap list gains "a box cut by layer or of tests alone"; work-reviewer gains a fifth question.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| `libretto slices`, a title regex over the checklist | the recorded decision against content checks; per-project layer names; no defect seen |
| a `Closes:` required on every box | landing boxes close nothing; it would flag every change |

### Risks

| Risk | Caught by |
|---|---|
| the readers miss a horizontal cut | nothing mechanical — the named ceiling |

### Validation and rollback

check-payload rows seen red before the prose. Rollback: one revert.

## Checklist

- [x] write-tasks, write-spec, spec-reviewer, work-reviewer prose and their check-payload rows · Closes: the five scripts/check-payload criteria above
- [ ] land the delta onto payload · waits on box 1
