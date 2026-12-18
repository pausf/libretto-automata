# add-create-pull-request

Tracker: none
Targets: payload
Durable decisions: the eleven in Prior decisions below, and the three in spec-cli.md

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

Widened at the same session: Pau, on the two foreign skills that write requests
(`branch-pr`, gentle-ai's, and `gitlab-mr-description`, which writes brief descriptions and
fires on its own after a GitLab push): «hagamos las nuestras». So the request rules leave
`forge.md` for a Libretto skill of their own, `create-pull-request`, which phase 8 uses and a
command runs on any branch.

## Decision log

### Session 2026-12-18
- Q: ¿Qué cuenta como evidencia para el mínimo de 4? → A: Cualquier tipo, cada una con su criterio (Recomendado)
- Q: ¿Qué hago con la sección de autoría? → A: Solo si la plantilla del repo la pide
- Q: ¿Que el guard bloquee una PR/MR con menos de 4 evidencias? → A: Sí, que bloquee (Recomendado)
- Q: (on branch-pr and gitlab-mr-description) → A: «hagamos las nuestras»
- Q: ¿Meto la skill propia de PR/MR en el cambio de evidencias, o va aparte? → A: Un solo cambio (Recomendado)
- Q: ¿No puedes llamarlo create pull request o algo así? → A: (Pau's own suggestion) skill `create-pull-request`, command `/libretto-pr`
- Q: «Lo de las evidencias no puede ser un guardarraíl»: ¿que el hook no bloquee? → A: Sí, que bloquee
- Q: (the cold read's eight findings on the first draft) → A: folded in by the session's readings, relayed before this rewrite
- Q: Parada antes del código de create-pull-request (six findings of the second cold read, with the session's readings) → A: Corregir y construir (Recomendado)

## Outcomes

- A Libretto skill, `create-pull-request`, opens or updates the pull request (GitHub) or merge
  request (GitLab) for the current branch. Phase 8 invokes it on the push's yes path, and
  `/libretto-pr` runs it on any branch, including one Libretto did not build.
- Every description it writes opens with `## Evidence` — at least four top-level list items
  of any kind, the videos the video table requires among them, each naming what it proves —
  then Why, What changes, What the invocation answered (attacca only), How it was verified,
  Complexity, Deploy steps (only when something is done by hand), Rollback.
- A repository's own request template supplies the sections where it has one; Evidence
  still comes first with its floor, and a model or harness is named only where the template
  asks.
- An existing request is updated in place, never duplicated, and read back from the forge.
  The description is written before the push, so the guard on push reads the new one.
- `libretto guard` refuses a new-format description with fewer than four evidences
  (spec-cli.md); requests opened under `## Demo` keep the old one-video rule.

## Scope boundaries

In: `skills/create-pull-request/SKILL.md` (new); `commands/libretto-pr.md` (new);
`skills/record-work/forge.md` — its "No request without a proof video" and "Which forge"
sections move into the new skill, and the yes path invokes it; `skills/record-work/SKILL.md`
where it names forge.md's contents; `skills/present-work/SKILL.md` — four evidences;
`AGENTS.md` lines 77, 128 and 137 (`## Demo` → `## Evidence`); `cmd/libretto/guard.go`,
`guard_test.go`, the `guard install` help in `main.go` (spec-cli.md); `check-payload` — the
forge.md request rows (394, 397–399, 408–411, 421, 455) retargeted at `create-pull-request`, new rows for the
new criteria.

Out, named:

- disabling `branch-pr` or `gitlab-mr-description` on this machine — not Libretto's files;
  the user's call, raised in the report.
- emoji in headings — plain headings; the guard tolerates a leading emoji.
- checking that each evidence names what it proves — a reading; no reviewer sees the
  description (it is written after review-work), so this risk is accepted, not mitigated.
- rewriting descriptions of requests already open.
- a REVIEW.md of this repository's own.
- merging — never; the merge stays the person's.

## Constraints

- `AGENTS.md`/`record-work`: no AI attribution in commits — unchanged.
- Forge derivation stays a substring test on `origin` (`github.com` → `gh`, `gitlab` →
  `glab`), a missing CLI stops with its install line, no token through the conversation —
  moved as is from forge.md.
- Template choice: the first existing of the paths below, in order; in a directory of several,
  the one named `default.md`, else the alphabetically first. Template paths: GitHub `.github/pull_request_template.md`, `.github/PULL_REQUEST_TEMPLATE/*.md`,
  `pull_request_template.md` under `docs` (the skill words it so, since a skill names no `docs/` path), `pull_request_template.md`; GitLab
  `.gitlab/merge_request_templates/*.md`.
- A skill names no `scripts/` or `docs/` path; the command delegates and restates nothing.

## Prior decisions

- **Evidence: at least four, of any kind, each naming what it proves** — Pau, 2026-12-18:
  «Cualquier tipo, cada una con su criterio». The video table still decides which videos are
  required (functional when behaviour is visible, terminal always); they count among the four.
- **Authorship only where the repository's template asks** — Pau, 2026-12-18: «Solo si la
  plantilla del repo la pide».
- **Our own skill for requests** — Pau, 2026-12-18: «hagamos las nuestras»; one change with
  the evidence rules — «Un solo cambio».
- **Evidence opens the description, template or not**; a template's own evidence section
  is used and moved to the top.
- **`## Evidence` is the new heading; `## Demo` keeps its old one-video rule**, so a request
  opened before this keeps passing; writing the new heading is what opts into the floor.
- **An evidence is a top-level list item**, so a gif and its mp4 are one video, not two.
- **The reference template is a shape, not a text to copy** — Pau, 2026-12-18.
- **This change replaces**, in the payload spec: the criterion "forge.md shall require a
  `## Demo` section at the top of the description, one line per video" (around line 2237),
  the outcome describing the Demo section (around 310–317) and the decision around 760.
- **This change retargets from forge.md to create-pull-request**, unchanged in substance:
  the payload criteria around lines 2230 (proof video first), 2233 (the two kinds in
  priority order), 2258 (guard install as the enforcement), 2260 (proof host deletes what it
  hosted), 2279 (`Record:`/`Gates:`) and 2342 (mutation in the terminal video); the outcomes
  around 258 and 303; and the decision around 779, which becomes "create-pull-request owns
  the request and its description".
- **A template's evidence section is renamed `## Evidence`** and moved to the top, so the
  guard reads it; the template's other headings stand as written.
- **Template and Libretto sections merge**: where the template has a section, its heading and
  prompt stand; Libretto's sections it lacks are added in the order above.
- **Outside a Libretto change, create-pull-request records the gates video itself** with
  the project's `Record:` command, and stops naming what is missing when a functional video
  is required and it cannot record one.

## Task breakdown

- phase 8, push answered yes → `create-pull-request` opens the request with the full description
- a branch Libretto did not build → `/libretto-pr` opens or updates its request
- a request already open → its description is updated in place
- a description with three evidences → the guard refuses (spec-cli.md)

## Verification criteria

- **create-pull-request shall derive the forge from `origin` — `github.com` → `gh`, `gitlab` →
  `glab` — and stop with the install line when that CLI is missing or unauthenticated.**
  Proof: scripts/check-payload
- **create-pull-request shall require the description to open with `## Evidence` holding at least
  four top-level list items, the videos the video table requires among them, each naming
  what it proves.**
  Proof: scripts/check-payload
- **create-pull-request shall order the remaining sections Why, What changes, What the invocation
  answered (under `/libretto-attacca` only), How it was verified, Complexity, Deploy steps,
  Rollback, and write Deploy steps only when something is done by hand.**
  Proof: scripts/check-payload
- **create-pull-request shall require How it was verified to list the commands run with their real
  result, and what was not checked.**
  Proof: scripts/check-payload
- **create-pull-request shall require Complexity as one line, `Level: low|medium|high · <reason>`,
  from the repository's REVIEW.md when it defines the levels.**
  Proof: scripts/check-payload
- **create-pull-request shall require Rollback to be "Revert this request." alone, or the ordered
  steps that undo state outside the code, read from the diff, saying what data is lost.**
  Proof: scripts/check-payload
- **Where the repository has a request template, create-pull-request shall keep the template's
  headings, add Libretto's sections the template lacks, put `## Evidence` first under that
  name, and keep the four-evidence floor.**
  Proof: scripts/check-payload
- **create-pull-request shall update an existing request's description before pushing to its
  branch.**
  Proof: scripts/check-payload
- **Where the run is outside a Libretto change, create-pull-request shall record the gates
  video with the project's `Record:` command, and stop naming the missing video when a
  required functional video cannot be recorded.**
  Proof: scripts/check-payload
- **create-pull-request shall not name another skill as writing or shaping the description.**
  Proof: scripts/check-payload
- **create-pull-request shall name a model or harness only where the repository's template asks.**
  Proof: scripts/check-payload
- **When the branch already has an open request, create-pull-request shall update its description
  rather than open another, and read the request back from the forge.**
  Proof: scripts/check-payload
- **forge.md shall invoke create-pull-request on the yes path rather than carry the request rules.**
  Proof: scripts/check-payload
- **`/libretto-pr` shall invoke create-pull-request.**
  Proof: scripts/check-payload
- **If the branch has commits its upstream lacks, or no upstream, then `/libretto-pr` shall ask
  before pushing.**
  Proof: scripts/check-payload
- **present-work shall name at least four evidences, each with what it shows.**
  Proof: scripts/check-payload

## Approach

### Summary

Cut forge.md's two request sections into `skills/create-pull-request/SKILL.md`, add the
description's sections with one rule each, the template and authorship rules and the
update-in-place rule; forge.md keeps what is phase 8's (attacca's exception, return to base,
worktree cleanup, the bump) and invokes the skill. A thin command runs it alone. The guard
learns the floor under the new heading.

### Technical context

Payload prose plus Go. New: `skills/create-pull-request/SKILL.md`, `commands/libretto-pr.md`.
Edited: `skills/record-work/forge.md`, `skills/record-work/SKILL.md`,
`skills/present-work/SKILL.md`, `AGENTS.md`, `cmd/libretto/guard.go`, `guard_test.go`,
`main.go`, `scripts/check-payload`; payload and cli specs at landing. Gates: the six;
`make mutate` on guard.go, floor 80.

### The approach

- `create-pull-request`: frontmatter trigger "opening or updating a PR/MR; writing a request
  description". Body, in order: which forge (moved); is there a request already (`gh pr view`
  / `glab mr view`); the template (the paths above); the description — Evidence with the
  video table and `proof record`/`proof host` (moved), then each section's one rule; open or
  update; read back; the label rides create when the bump is decided (moved). A run outside a
  Libretto change names what each evidence proves from the branch's own commits.
- `/libretto-pr`: delegates; if the branch is not pushed, asks before pushing.
- The "Which forge" paragraph inviting `gitlab-mr-description` "or an equivalent" to shape
  the description is deleted, not moved.
- forge.md: the two sections become one line — invoke `create-pull-request` — at the point the
  request is opened; everything else stays.
- Guard: spec-cli.md.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| keep the rules in forge.md | only reachable from phase 8; Pau wants requests written our way on any branch |
| use `branch-pr` / `gitlab-mr-description` | gentle-ai's is excluded by CLAUDE.md; the other writes brief descriptions |
| keep `## Demo` as the name | Demo reads as videos only; the evidence is wider |
| count every link in the section | a gif and its mp4 would count twice |

### Risks

| Risk | Mitigation |
|---|---|
| `gitlab-mr-description` rewrites the description after a push | named in the report; disabling it is the user's |
| agents pad to four with trivia | accepted — no reviewer reads the description |
| a request opened under `## Demo` and edited to `## Evidence` with one video blocks | the refusal names the floor and the two `proof` commands |

### Validation and rollback

check-payload rows red then green; guard tests red then green; `make mutate` on guard.go;
one trial: `/libretto-pr` semantics read against a scratch branch is not run (it would
open a real request). Rollback: one revert.

### Complexity deliberately kept

The `## Demo` legacy rule in the guard — without it every request opened before this blocks
its next push.

## Checklist

- [x] `create-pull-request` and `/libretto-pr`, forge.md and record-work invoking it, present-work's four evidences, the Demo→Evidence lines in AGENTS.md, and the check-payload rows · Closes: the sixteen criteria above
  Evidence: 33 new check-payload rows and 10 retargeted ones red first (43 FAIL), then check-payload exit 0; gofmt, vet, go test, spec-drift --self-test exit 0; spec-drift --anchors exit 1 only on the nine spec-cli.md citations box 2 writes · Mutation: not run — prose only
- [x] the guard's floor under `## Evidence`, the legacy `## Demo` rule, the refusal text, for create, edit and push, with tests and mutation · waits on box 1 · Closes: the criteria in spec-cli.md
  Evidence: the nine spec-cli tests red first (no `## Evidence` recognised, refusal lacked the floor), then green; TestGuardBlocksRequestWithoutDemo made stricter, none relaxed; six gates exit 0, spec-drift --anchors now 0 · Mutation: 100.00% (11/11, floor 80), no survivor
