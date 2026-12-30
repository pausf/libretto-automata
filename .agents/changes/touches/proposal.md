# touches

Tracker: none
Targets: payload
Touches: skills/record-work/spec-drift skills/write-plan/SKILL.md skills/write-spec/SKILL.md skills/build-and-check/SKILL.md docs/FLOW.md scripts/check-payload
Durable decisions: the four in Prior decisions below

## The ask, verbatim

> A change's plan already has to say its blast radius in prose. Make it one line that a tool can read, so that whoever watches the work can tell when it leaves its plan.

## Reading

Phase 5 writes `Touches: <globs>` at the top of the change document, and phase 6 widens it, with a reason, before going outside it. The reader is outside this payload: nothing here reads the line or gates on it.

## Decision log

### Session 2026-12-30
- Q: where does the line live? → A: at the top of `proposal.md`, beside `Targets:`, column 0, outside any fence, one line (the ask)
- Q: which syntax? → A: a spec's `Governs:`: space-separated globs, a leading `!` excludes (the ask)
- Q: a gate in `spec-drift` or in the Go code? → A: none until somebody needs it (the ask)
- Q: what does a change with no line do in phase 6? → A: nothing: there is no line to widen (assumed); if wrong: phase 6 writes the line for changes already in flight
- Q: why skills/record-work/spec-drift? → A: widening the line edits the change document, and its default check read that as the contract moving and went quiet
- Q: does the trivial lane write it? → A: no: it skips phase 5 (assumed); if wrong: one sentence in write-spec's lane

## Outcomes

- A change that has been planned says in one line which files it expects to change.
- Somebody watching the work can compare what changed against that line.
- When the work goes further than planned, the line grows and the decision log says why.

## Scope boundaries

In: `write-plan`, `write-spec`, `build-and-check`, `docs/FLOW.md`, `check-payload`. Out: the reader of the line, a check in `spec-drift` or in the Go code, a stop or a gate, a line in the trivial lane, changes already landed.

## Constraints

- `skills/write-spec/SKILL.md` stays within its 580 lines, which `check-payload` holds.
- Widening the line never stops the work: the flow still stops once before code.

## Prior decisions

- **The line has the syntax of `Governs:`**, 2026-12-30. One glob syntax for a reader and for a writer.
- **The reader is outside the payload, and a gate for the line is left out until somebody needs it**, 2026-12-30. Nothing has gone wrong with it yet.
- **Leaving the line widens it and never stops the work**, 2026-12-30. It records where the work went; a permission would be a second stop.
- **What every change touches needs no entry**: its own folder and the specs, tests, lock files and what is generated. Listed, they are noise that hides the files that matter.

## Task breakdown

- Writing the line when the approach is written.
- Widening it while building.

## Verification criteria

But for the one of `spec-drift`, every row is wiring: it pins a sentence in a skill or a page, never that a session obeys it.

- **When phase 5 writes the approach, write-plan shall write `Touches: <globs>` at the top of `proposal.md` beside `Targets:`, at column 0, outside any fence, on one line.**
  Proof: scripts/check-payload
- **The `Touches:` line shall have the syntax of a spec's `Governs:`, a leading `!` excluding.**
  Proof: scripts/check-payload
- **write-plan shall write the line as narrow as is known, files, or `dir/**` for a folder where new files go, and never `**` alone.**
  Proof: scripts/check-payload
- **The change's own folder, the specs, tests, lock files and generated files shall need no entry.**
  Proof: scripts/check-payload
- **write-spec shall name the line among the top lines of the document and among what phase 5 adds.**
  Proof: scripts/check-payload
- **Before changing a file the line does not cover, build-and-check shall add it to the line and give the reason in one entry of the `## Decision log`.**
  Proof: scripts/check-payload
- **If a file is outside the line, then build-and-check shall carry on without stopping.**
  Proof: scripts/check-payload
- **build-and-check shall never edit the line afterwards to hide what was done.**
  Proof: scripts/check-payload
- **When only the `Touches:` line, the decision log or the checklist of a change document moved, `spec-drift` shall still report the staged code whose spec did not move.**
  Proof: skills/record-work/spec-drift a widened Touches: is not the spec moving
- **The flow page shall name the line in the row of the top lines and in the phase 5 row.**
  Proof: scripts/check-payload

## Approach

### Summary

A few sentences in three skills and three rows of the flow page, each pinned in `check-payload`, and one existing check that no longer goes quiet when the line grows.

### Technical context

Markdown and bash; no Go. Six files, the ones on the `Touches:` line above. `write-spec` has four lines of budget left and gets none added.

### The approach

`write-plan` states the line and its rules right after the blast radius. `write-spec` only names it. `build-and-check` states when it grows, and points at `write-plan` for what it holds.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| A `spec-drift` mode that fails on a file outside the line | nothing has needed it, and it would make a record into a gate |
| Reading the blast radius out of the prose of `## Approach` | a tool cannot read it |

### Risks

| Risk | What catches it |
|---|---|
| A line so wide that nothing ever leaves it | the rule against `**` alone; beyond that, only a reader |
| A session that does not widen it | the outside reader, which is what the line is for |

### Validation and rollback

Each new `check_wiring` row seen red before its sentence exists, then the cheap gates. One revert.

### Complexity deliberately kept

None.

## Checklist

- [x] phase 5 writes the line and it is named where the top lines are · Closes: write-plan writes it; its syntax; its narrowness; what needs no entry; write-spec names it; the flow page names it
  Evidence: scripts/check-payload green; its nine rows for this box red before the text · Mutation: not run — no logic touched
- [x] phase 6 widens it, with its reason · waits on box 1 · Closes: add and log; never stop; never edit to hide; spec-drift still reports
  Evidence: scripts/check-payload green; its rows for this box red before the text; the self-test case red before the fix · Mutation: not run — no Go touched
