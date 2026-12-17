# box-closing-line

Tracker: none
Targets: payload
Durable decisions: the one under Prior decisions below

## The ask, verbatim

> 4. The format of a checklist box's closing line (score, Evidence, mutation result) is
> never shown; add one concrete example where the box format is defined, and make
> check-payload/spec-drift validate it if the CLI already parses closing lines.

(Relayed 2026-12-17 from a trial run of `/libretto-attacca` on a throwaway Go project. Its
builder closed the box with `· Evidence: gates green, gremlins 100% (8/8, floor 80)` on the
box's own line; this repository's own changes write an indented line under the box. Both
read the same prose.)

## Reading

A gap in the payload's prose, not a bug. `build-and-check` says a survivor is "justified in
one line on the closing line of the box that ran it, beside the score", `work-reviewer`
reads "the closing line of the box", and `write-tasks` — which owns the box's shape, in
*The shape, whole* — shows only open boxes and says a closed one records "where the evidence
is". Nobody shows the line. **The CLI does not parse closing lines** (measured: no Go file
reads `Evidence`, a score or a survivor; `libretto metrics` reads ledger headers and box
marks), so the conditional half of the ask does not fire: no validator is added.

## Decision log

### Session 2026-12-17
- Q: on the box's line, or under it? → A: one indented line directly under the closed box —
  the layout this repository's landed changes use, and the box line stays a box `loop` and
  `converge` read unchanged (assumed)
- Q: its fields? → A: `Evidence:` — what ran and what it showed; then, for a box that
  touched logic, `Mutation:` — the score as `<pct>% (<killed>/<killed+survived>, floor
  <n>)` and each survivor's one-line justification, or `no survivor`; for one that did not,
  `Mutation: not run — <why>` (assumed)
- Q: validate it? → A: no. The ask makes validation conditional on the CLI parsing closing
  lines, and it does not; a check-payload row cannot read a project's change documents
  (measured)

## Outcomes

1. `write-tasks` shows one closed box with its closing line, where the box's shape is
   defined, and names the two fields.
2. `build-and-check`'s mutation paragraph points at that example for the format.

## Scope boundaries

**In:** `skills/write-tasks/SKILL.md`, `skills/build-and-check/SKILL.md`,
`scripts/check-payload`.

**Out, named:**
- a parser or validator for closing lines — nothing reads them; the ask's own condition
- the `work-reviewer`'s wording — it already reads "the closing line of the box"

## Constraints

- The example stays inside the existing fence of *The shape, whole*; no new section.

## Prior decisions

- **A closed box's evidence is one indented line under it: `Evidence:` and, for logic,
  `Mutation:` with the score, the floor and each survivor's justification** (2026-12-17,
  assumed). Unparsed on purpose: no tool reads it, and a format nobody reads gains nothing
  from a validator. If wrong: a parser in `libretto metrics`, and a check beside it.

## Task breakdown

- the example and its two fields in write-tasks, and the pointer from build-and-check

## Verification criteria

- The `write-tasks` skill **shall** show, inside the fence where it defines a box, one
  closed box followed by an indented closing line carrying `Evidence:` and `Mutation:` with
  a score written `<pct>% (<killed>/<killed+survived>, floor <n>)`.
  Proof: scripts/check-payload
- The `build-and-check` skill **shall** point at `write-tasks` for the closing line's format
  where it says a survivor is justified on that line.
  Proof: scripts/check-payload

## Approach

### Summary

Two lines inside write-tasks' fence, two sentences after it, a clause in build-and-check,
two `check_wiring` rows.

### Technical context

write-tasks' *The shape, whole* fence holds two open boxes. build-and-check's *How much to
check* holds the survivor sentence. Blast radius: the files under *In*.

### The approach

Insert a closed box and its indented closing line as the fence's first entry:

```
- [x] one field, stored, served and proved · Closes: the field round-trips
  Evidence: make gates green; TestFieldRoundTrips red, then green · Mutation: 91.67% (11/12, floor 80), field.go:40 log string, equivalent
```

Then name the fields in two sentences after the fence. build-and-check's sentence gains
"— its format is the example in `skills/write-tasks/`". Rows pin `Mutation: [0-9.]+% \(` in
write-tasks and the pointer in build-and-check.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| `Evidence:` on the box's own line, as the trial wrote it | a long box line, and `loop`/`converge` read that line; this repository already writes it underneath |
| a validator in `check-payload` | check-payload reads the payload, never a project's change documents, and nothing parses the line |

### Risks

| Risk | Caught by |
|---|---|
| the example's indented line reads as a box to `libretto loop` | it carries no `[ ]`; loop counts `- [ ]` lines only |

### Validation and rollback

Rows written and seen red before the prose. Rollback: one revert.

## Checklist

- [ ] the closed-box example and its fields in write-tasks, build-and-check pointing at it, rows seen red first · Closes: both criteria above
- [ ] land the delta onto payload · waits on box 1
