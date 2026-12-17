# review-classification

Tracker: none
Targets: payload
Durable decisions: the ones under Prior decisions below, in payload and review-project

## The ask, verbatim

> haz esto

(Pau, 2026-12-17, over a table from a talk on testing with agents. The row: «Verificar con
agentes distintos al que construyó, clasificando los fallos por gravedad, frecuencia y si se
arreglan solos — 🟡 Tenemos el revisor en frío, pero no clasifica». Relayed by the
coordinating session as: the work-reviewer, and the review-project lenses if they share the
format, classify every finding by severity (blocks / should fix / nit), frequency (always /
sometimes / rare edge) and whether it self-heals (a lost event a later one repairs, an
idempotent retry); review-work fixes in that order and may record a self-healing rare nit as
accepted with a one-line reason; keep the format machine-readable if the CLI parses it.)

## Reading

The cold reader exists and its findings are relayed unedited, but every finding arrives
with the same weight, so the seam fixes them in the order they came back and cannot say
which one could have waited. Three tokens per finding make the order and the one allowed
exception explicit. New behaviour of two existing agents and one skill; not a bug.

## Decision log

### Session 2026-12-17
- Q: the vocabulary? → A: severity `blocks` · `should-fix` · `nit`; frequency `always` ·
  `sometimes` · `rare`; healing `self-heals` · `sticks`. One token each, `·`-separated, at
  the head of the finding, so a line is read by splitting on ` · ` (assumed)
- Q: what does each severity mean for the work-reviewer? → A: `blocks` — a proof fails, an
  outcome has no code, a never-scoped-out item was trimmed, or data is lost; `should-fix` —
  a pillar or a rule broken without any of those; `nit` — real, cited, and nothing a user or
  a later change would trip on (assumed)
- Q: frequency? → A: `always` — every run reaches it; `sometimes` — realistic input or state
  reaches it; `rare` — it needs an input, a timing or a state nobody produces on purpose
  (assumed)
- Q: self-heals? → A: a later event repairs it with nobody acting — the next run rewrites
  the file, a retry is idempotent, a later event carries the lost one's state. Anything
  else `sticks` (assumed)
- Q: the fix order in review-work? → A: severity first, then frequency, then `sticks` before
  `self-heals`. Only `nit · rare · self-heals` may be accepted instead of fixed, with a
  one-line reason in its ledger entry — never a `blocks`, never a `should-fix` (assumed)
- Q: does the ledger carry the class? → A: yes: each 6→7 entry's first line after the header
  is `Class: <severity> · <frequency> · <healing>`, and an accepted one ends `Resolved:
  <date> · accepted — <reason>` (assumed)
- Q: do the lenses share the format? → A: four of five open each finding with `<severity> ·
  <file>:<line>`; the intent lens with `<file>:<line>`. All five move to `<severity> ·
  <frequency> · <healing> · <file>:<line>`; a lens skill's own scale maps critical and high
  to `blocks`, medium to `should-fix`, low to `nit`. review-project's "never reranked"
  stands: the lenses classify, the relay does not reorder (assumed)
- Q: does the CLI parse findings? → A: no: `libretto metrics` reads only ledger headers and
  the `6→7` phase. No parser changes; the `Class:` line is there for one when it is wanted
  (assumed)

## Outcomes

1. The `work-reviewer` opens every finding with `<severity> · <frequency> · <healing>`, from
   the fixed vocabulary and its definitions.
2. `review-work` fixes findings by severity, then frequency, then `sticks` before
   `self-heals`; it may accept a `nit · rare · self-heals` finding instead of fixing it, with
   a one-line reason; every 6→7 ledger entry carries a `Class:` line.
3. The five review-project lenses open every finding with the same three tokens before
   `<file>:<line>`, mapping their own scale onto the severity.

## Scope boundaries

**In:** `agents/work-reviewer.md`, `skills/review-work/SKILL.md`, `agents/review-lens-*.md`,
`scripts/check-payload`.

**Out, named:**
- a CLI parser for findings or `Class:` lines — nothing reads them today
- reordering the lenses' relay in review-project — "never reranked" stands
- the spec-reviewer — it reports gaps per box, not findings to fix

## Constraints

- Wiring rows only for the new sentences.

## Prior decisions

- **Findings carry severity, frequency and healing, and the seam fixes in that order**
  (Pau's ask, 2026-12-17). One exception: a `nit · rare · self-heals` finding may be
  accepted with a reason, recorded in the ledger. Nothing that blocks or should be fixed is
  ever accepted.

## Task breakdown

- the work-reviewer finding format and definitions
- review-work's order, the accepted exception, the `Class:` line
- the five lenses' finding header (`spec-review-project.md`)

## Verification criteria

Each row pins a sentence; the lenses' rows are in `spec-review-project.md`.

- **The work-reviewer shall open every finding with `<severity> · <frequency> · <healing>`
  from `blocks`/`should-fix`/`nit`, `always`/`sometimes`/`rare`, `self-heals`/`sticks`.**
  Proof: scripts/check-payload
- **The work-reviewer shall define `blocks` as a failing proof, an outcome with no code, a
  trimmed never-scoped-out item, or lost data.**
  Proof: scripts/check-payload
- **review-work shall fix findings by severity, then frequency, then `sticks` before
  `self-heals`.**
  Proof: scripts/check-payload
- **review-work shall accept only a `nit · rare · self-heals` finding instead of fixing it,
  with a one-line reason in its ledger entry.**
  Proof: scripts/check-payload
- **review-work shall write a `Class:` line in every 6→7 ledger entry.**
  Proof: scripts/check-payload

## Approach

### Summary

Prose in two payload files and five agent files, one wiring row per new sentence.

### Technical context

`agents/work-reviewer.md` §*What you return*; `skills/review-work/SKILL.md` §*Step 4*;
`agents/review-lens-{security,design,reliability,tests,intent}.md` §*What you return*.

### The approach

work-reviewer: the finding line becomes `<severity> · <frequency> · <healing> — <finding,
citing the pillar or proof>`, followed by the three definitions in one short table.
review-work Step 4: "Per finding, in the order they came back" becomes the sort, plus one
paragraph for the accepted exception and the `Class:` line in the ledger template. Lenses:
the fenced header gains the three tokens and one sentence maps the lens skill's scale.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| a numeric score per finding | three words a reader can disagree with beat a number nobody can |
| reordering the lenses' relay | review-project's "never reranked" is the point of five lenses |
| a parser in `libretto metrics` | nothing reads the classes yet; the `Class:` line keeps it possible |

### Risks

| Risk | Caught by |
|---|---|
| "accepted" becomes a way to skip work | only `nit · rare · self-heals`, reason in the ledger, the work-reviewer's next run |

### Validation and rollback

Rows seen red before the prose. Rollback: one revert.

## Checklist

- [ ] work-reviewer classifies every finding; review-work fixes in that order, accepts only a rare self-healing nit, and ledgers the class · Closes: the five scripts/check-payload criteria above
- [ ] the five lenses open every finding with the three tokens · Closes: every row of spec-review-project.md
- [ ] land the deltas onto payload and review-project · waits on boxes 1–2
