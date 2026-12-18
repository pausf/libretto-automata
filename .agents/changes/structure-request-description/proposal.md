# structure-request-description

Tracker: none
Targets: payload
Durable decisions: the five in Prior decisions below, and the two in spec-cli.md

## The ask, verbatim

> lo importante cuando se escribe la MR o PR son las evidencia , minimo 4

> mas o menos asi no te lo copies pero algo asi por si tiene sque acualizar tu skill

(2026-12-18. The second message came with a pasted reference — rules for a request
template's sections: Why (the problem, not the solution), What changes (2–5 bullets of
decisions and trade-offs, never the commit list), Evidence, How I verified it (the commands
run and their real result, and what was not checked), Complexity (one line: level and what
makes it so, from the repository's REVIEW.md when it defines levels), Deploy steps (only when
something is done by hand; numbered checkboxes, never ticked unless run), Rollback (revert
alone, or every step that undoes state outside the code, read from the diff's migrations),
Authorship (harness, model and who started the work). "Use the repository's own template's
sections where it shares them." Not to be copied verbatim.)

## Reading

Not a bug — a gap. `forge.md` requires only a `## Demo` section with videos; nothing says
how the rest of a request description is written, so the agent improvises it each time.
PR #91 went out with one piece of evidence. The change: forge.md defines the description's
sections, Evidence needs at least four items of any kind, each naming the criterion it
proves (Pau, 2026-12-18: «Cualquier tipo, cada una con su criterio»), and a repository's
own request template wins where it exists.

## Decision log

### Session 2026-12-18
- Q: ¿Qué cuenta como evidencia para el mínimo de 4? → A: Cualquier tipo, cada una con su criterio (Recomendado)
- Q: ¿Qué hago con la sección de autoría? → A: Solo si la plantilla del repo la pide
- Q: ¿Que el guard bloquee una PR/MR con menos de 4 evidencias? → A: Sí, que bloquee (Recomendado)

## Outcomes

- Every request Libretto opens carries a description in a fixed order: **Evidence** (first,
  at least four items, at least one a video, each naming the criterion it proves), **Why**,
  **What changes**, **How it was verified**, **Complexity**, then **Deploy steps** and
  **Rollback** — Deploy only when something is done by hand.
- Where the repository has its own request template, its sections are used and filled by
  these rules where they share a purpose; Evidence with four items is required either way.
- A model or harness is named only when the repository's template has a section asking for
  it.
- `libretto guard` refuses a request whose Evidence holds fewer than four items (spec-cli.md).

## Scope boundaries

In: `skills/record-work/forge.md` — the description's sections and rules, `## Demo`
renamed `## Evidence` with the four-item floor; `skills/present-work/SKILL.md` — the report
names at least four evidences; `cmd/libretto/guard.go` and its tests (spec-cli.md);
`check-payload` rows pinning the prose.

Out, named:

- emoji in headings — the reference uses them; plain headings read in every forge and
  terminal. The guard tolerates a leading emoji so a repository template with them passes.
- checking that each item names its criterion — a reading, not a count; the reviewer's job.
- rewriting the descriptions of requests already open.
- a REVIEW.md of this repository's own.

## Constraints

- `AGENTS.md` and `record-work`: no AI attribution in commits — unchanged; the description
  follows the template rule above.
- The forge's template paths: GitHub `.github/pull_request_template.md` (also
  `.github/PULL_REQUEST_TEMPLATE/*.md`, `docs/`, root); GitLab
  `.gitlab/merge_request_templates/*.md`.
- `proof record` / `proof host` stay the video tools; `proof host` prints one markdown line
  per file, which the agent folds into one list item per video.

## Prior decisions

- **Evidence: at least four, of any kind, each naming its criterion** — Pau, 2026-12-18:
  «Cualquier tipo, cada una con su criterio». Kinds: functional video, terminal video,
  screenshot, a test seen red then green, the fresh reviewer's verdict, a command's output.
  A prose-only change reaches four without inventing a video.
- **Authorship only where the repository's template asks** — Pau, 2026-12-18: «Solo si la
  plantilla del repo la pide». Otherwise the description names no model or harness.
- **The section is `## Evidence`; `## Demo` stays accepted** so requests opened before this
  keep passing the guard on push.
- **An evidence is a top-level list item**, so a gif and its mp4 on two loose lines are one
  video, not two.
- **The reference template is a shape, not a text to copy** — Pau, 2026-12-18: «no te lo
  copies pero algo así».

## Task breakdown

- an agent opens a request → the description has the sections, four evidences first
- a repository has its own template → its sections win, four evidences still required
- an agent tries to open one with three evidences → the guard refuses (spec-cli.md)

## Verification criteria

- **forge.md shall require the description to open with `## Evidence` holding at least four
  top-level list items, at least one a video, each naming the criterion it proves.**
  Proof: scripts/check-payload
- **forge.md shall order the remaining sections Why, What changes, How it was verified,
  Complexity, Deploy steps, Rollback, and say Deploy steps appears only when something is
  done by hand.**
  Proof: scripts/check-payload
- **forge.md shall require How it was verified to list the commands run with their real
  result and what was not checked.**
  Proof: scripts/check-payload
- **forge.md shall require Complexity as one line, `Level: low|medium|high · <reason>`,
  taking the levels from the repository's REVIEW.md when it defines them.**
  Proof: scripts/check-payload
- **forge.md shall require Rollback to be "Revert this request." alone, or the ordered steps
  that undo state outside the code, read from the diff, saying what data is lost.**
  Proof: scripts/check-payload
- **Where the repository has a request template, forge.md shall use its sections and still
  require the four evidences.**
  Proof: scripts/check-payload
- **forge.md shall name a model or harness only where the repository's template asks.**
  Proof: scripts/check-payload
- **present-work shall name at least four evidences, each with the criterion it shows.**
  Proof: scripts/check-payload

## Approach

### Summary

Rewrite forge.md's "No request without a proof video" into "The request description": the
section list with one rule each, Evidence first with the floor, the template rule, the
authorship rule; keep the two video kinds as Evidence's video items. Teach the guard to count.

### Technical context

Payload prose plus Go. Files: `skills/record-work/forge.md`, `skills/present-work/SKILL.md`,
`cmd/libretto/guard.go`, `cmd/libretto/guard_test.go`, `cmd/libretto/main.go` (the
`guard install` help line), `scripts/check-payload`, payload and cli specs at landing. Gates:
the six; `make mutate` on guard.go (floor 80).

### The approach

- forge.md: the existing video table stays — it now says which video items Evidence needs.
  A new list of the sections, one rule each, condensed from the reference into this flow's
  terms. `## Demo` → `## Evidence` everywhere in the payload (forge.md, AGENTS.md's recipe
  comment, present-work). The `/libretto-attacca` extras — what the invocation answered and
  every assumption — become their own section after What changes.
- Guard: see spec-cli.md.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| keep `## Demo` as the name | the reference and the user call it evidence; Demo reads as videos only |
| count every link in the section | a gif and its mp4 would count twice |
| copy the reference template verbatim | asked not to; emoji headings and an authorship line clash with this flow |
| enforce "each item names its criterion" in the guard | a reading; a regex for it would be gamed or noisy |

### Risks

| Risk | Mitigation |
|---|---|
| open requests with an old one-video Demo now block pushes | the guard names the floor and the fix in its refusal; accepted |
| agents pad to four with trivia | each item names a criterion; the work-reviewer reads the description |

### Validation and rollback

check-payload rows red then green; guard tests red then green; `make mutate` on guard.go.
Rollback: one revert.

### Complexity deliberately kept

The `## Demo` alias in the guard — without it every request opened before this blocks its
next push.

## Checklist

- [ ] forge.md's request description, present-work's four evidences, the Demo→Evidence rename in the payload, and the check-payload rows · Closes: the eight forge.md and present-work criteria above
- [ ] the guard counts four evidences under `## Evidence` or `## Demo`, with its tests and mutation · waits on box 1 · Closes: the criteria in spec-cli.md
