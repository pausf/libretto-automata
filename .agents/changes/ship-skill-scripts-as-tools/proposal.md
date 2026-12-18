# ship-skill-scripts-as-tools

Tracker: none
Targets: payload
Durable decisions: the three in Prior decisions below

## The ask, verbatim

> haz las 3

(2026-12-18. The first of three recommendations drawn from Anthropic's talk "Don't Build
Agents, Build Skills Instead": "Claude kept writing the same script over and over… so we
asked it to save it inside the skill as a tool for its future self". The recommendation as
given: «pasar a scripts el bash que hoy va escrito en la prosa».)

## Reading

Not a bug. Two pieces of logic are written as prose and shell inside Libretto's own skills,
and an agent re-types them every session: `find-work`'s change scan (an `awk` heredoc, with
a `${1}`/`$(0)` spelling forced by Claude Code substituting `$1` in skill bodies) and
`forge.md`'s worktree cleanup (five conditions and two removal paths, landed in v0.47.0).
Measured 2026-12-18: no other multi-line logic in a non-vendored skill. Vendored skills stay
untouched (`THIRD-PARTY.md`). The Orca detection is two commands and stays prose.

## Decision log

### Session 2026-12-18
- Q: (stop before code, after the cold read) ¿Cómo sigo con el cambio 1? → A: Corregir y construir (Recomendado) — closed as today's awk, three more fixtures, rewrite the rows that break, prune and the gone-branch report inside the script

## Outcomes

- `find-work` runs `<skill-base>/scan` and reads its lines; no awk is typed in a session.
- `record-work` ships `worktree-cleanup` beside `spec-drift`, and `forge.md` (a sibling
  file of the same skill) runs `<skill-base>/worktree-cleanup`.
- Each script carries a `--self-test` that builds its own fixtures in a temporary
  directory, and `check-payload` runs both, so a broken script fails a gate.

## Scope boundaries

In: two executables, their self-tests, the prose that now calls them, two `check-payload`
rows that run the self-tests and two that pin the calls. The existing rows that pin the
moved text — find-work's `for f in proposal\.md tasks\.md plan\.md` and `^bash <<'SCAN'$`,
forge.md's `worktree rm --worktree path:<path>` sentence — are retargeted at the scripts;
the payload spec's "the scan runs through bash" decision and its cleanup passage are
rewritten at landing.

Out, named:

- the Orca detection in `build-and-check` — two commands; a script buys nothing.
- vendored skills' snippets — never edited.
- a generic "run every skill tool's self-test" loop — two explicit rows until a third tool.
- the Orca removal path inside `worktree-cleanup` is not exercised by its self-test, which
  has no Orca; the self-test forces the git path. Ceiling named in the criteria.

## Constraints

- A tool a skill needs ships inside the skill's directory (`check-payload`: "skills never
  point at an executable that is not installed"); referenced relative to `<skill-base>`.
- bash only, plus `git`, `awk`, `rg` — the shell tooling `AGENTS.md` lists.
- `scan` keeps the box definition exactly: `^\s*[-*]\s+\[( |x|X)\]`, fenced boxes ignored,
  in `proposal.md` only under `## Checklist`, falling back to `tasks.md` then `plan.md`.
- `worktree-cleanup` keeps forge.md's five conditions, never `--force`, keeps branches,
  resolves Orca as `build-and-check` does.

## Prior decisions

- Scripts, not prose, for logic an agent re-types — Pau, 2026-12-18 ("haz las 3").
- A script reads `$1` normally: the `${1}`/`$(0)` spelling existed only because Claude Code
  substitutes dollar-digits in a skill body, which a file it executes never is.
- Self-tests run in `check-payload`, not as a seventh gate: "six" is written in ten places.

## Task breakdown

- an agent looks for work in flight → it runs `scan` and gets the same answer the awk gave
- a push is confirmed → `worktree-cleanup` removes what the push made safe

## Verification criteria

- **find-work shall invoke `<skill-base>/scan` rather than carry the scan inline.**
  Proof: scripts/check-payload
- **When run at a project root, `scan` shall print `open <file>:<n>` for each change whose
  checklist holds `<n>` open boxes, and `closed <file>:<n>` for each change whose checklist
  holds `<n>` closed boxes — a change with both prints both, as the awk it replaces did —
  counting only boxes outside fences and, in `proposal.md`, only under `## Checklist`.**
  Proof: skills/find-work/scan --self-test
- **If `.agents/changes` is absent or holds no checklist, then `scan` shall print nothing
  and exit 0.**
  Proof: skills/find-work/scan --self-test
- **forge.md shall invoke `<skill-base>/worktree-cleanup <base> <remote>/<pushed-branch>`
  rather than carry the cleanup inline.**
  Proof: scripts/check-payload
- **When run, `worktree-cleanup` shall remove each linked worktree, other than the current
  one, whose branch is not the base, has commits beyond it, all inside the given remote
  ref, and whose tree is clean — keep its branch, run one `git worktree prune`, and print
  `removed <path>`; a worktree on the base, one with no commits beyond it, one not inside
  the ref, and the current one are each left untouched.**
  Proof: skills/record-work/worktree-cleanup --self-test
- **If a branch is gone after an Orca removal, then `worktree-cleanup` shall print
  `branch-gone <branch>`, and it shall exit 0 unless a command fails.**
  Proof: skills/record-work/worktree-cleanup --self-test
- **If a candidate's tree is dirty, then `worktree-cleanup` shall leave it and print
  `left <path>`.** Ceiling named: the self-test forces the git path; the Orca path
  (`worktree show` then `worktree rm`) runs only against a live Orca.
  Proof: skills/record-work/worktree-cleanup --self-test
- **check-payload shall run both self-tests and fail when either fails.**
  Proof: scripts/check-payload

## Approach

### Summary

Move each piece of logic verbatim into an executable beside the skill that uses it, give it
a `--self-test` modelled on `spec-drift`'s, replace the prose with one invocation line, and
let `check-payload` run the self-tests.

### Technical context

Payload, bash. Files: `skills/find-work/scan` (new), `skills/find-work/SKILL.md`,
`skills/record-work/worktree-cleanup` (new), `skills/record-work/forge.md`,
`scripts/check-payload`, the payload spec at landing. Gates: the six; mutation does not
read bash.

### The approach

- `scan`: `shopt -s nullglob`, the existing awk with `$1`/`$0` spelled plainly, two passes
  (`' '` then `xX`), each line prefixed `open`/`closed`. Self-test: a `mktemp -d` project
  with five changes — Checklist with an open box, all boxes closed, a box only inside a
  fence, a queued capture with no Checklist, a legacy `tasks.md` — asserting the exact
  output; plus an empty project.
- `worktree-cleanup <base> <remote-ref>`: the loop proven by hand on 2026-12-18, wrapped in
  `set -euo pipefail`, printing `removed <path>` / `left <path>`; Orca resolved per
  build-and-check and asked per path. Self-test: a bare remote, a repo, a safe worktree, a
  dirty one, an unpushed one, one on the base branch, one with no commits beyond the base,
  and the script run from inside a candidate (the current one), with
  `ORCA_CLI_COMMAND=false` to force the git path; asserts which went, which stayed, that
  branches survive, and that `prune` ran. Prune and the `branch-gone` report live in the
  script; forge.md reads its lines.
- Prose: find-work's fenced heredoc and its two paragraphs on `${1}` and zsh become one
  invocation and one sentence on what the lines mean; forge.md's list stays as the
  definition, the "List them… for each…" paragraph becomes the invocation.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| leave the prose, add a test that extracts the heredoc | tests text the agent may retype differently; the retyping is the cost |
| a Go subcommand (`libretto scan`) | the skill must work where the binary is absent |
| one generic self-test loop in check-payload | two tools; a loop is apparatus ahead of need |

### Risks

| Risk | Mitigation |
|---|---|
| the scan's output changes shape and find-work misreads it | the self-test asserts exact lines; find-work's prose names the `open`/`closed` prefixes |
| `worktree-cleanup` removes a worktree it should not | the self-test's unpushed and dirty worktrees must survive; never `--force` |

### Validation and rollback

Each self-test forced red once (break one expectation) before believed. Rollback: one revert.

### Complexity deliberately kept

None beyond the five conditions, which are the safety.

## Checklist

- [x] `scan` with its self-test, find-work calling it, and the two check-payload rows for it · Closes: find-work shall invoke `scan` · `scan` shall print open/closed lines · `scan` shall print nothing on an empty project · check-payload shall run both self-tests (scan half)
  Evidence: `scan --self-test` passes (3 cases: no changes dir, empty dir, six changes with fences, other sections, both old layouts); a copy with the fence rule removed fails the third case; run on this repo it prints `open …/ship-skill-scripts-as-tools/proposal.md:2`; check-payload exit 0 with the three new rows and the two retargeted ones; its dollar-digit row caught a `$1` in the new prose, reworded · Mutation: not run — bash, which gremlins does not read
- [x] `worktree-cleanup` with its self-test, forge.md calling it, and the two check-payload rows for it · Closes: forge.md shall invoke `worktree-cleanup` · it shall remove the safe worktrees and keep branches · it shall leave a dirty one · check-payload shall run both self-tests (cleanup half)
  Evidence: `worktree-cleanup --self-test` passes 8 cases (safe removed, dirty left and reported, unpushed, no commits beyond base, current, main and base worktrees kept, branches kept, prune ran); copies without the commits-beyond-base check and without the current check each fail their case; check-payload caught four pipes into `rg -q` under pipefail, replaced by here-strings; six gates exit 0 · Mutation: not run — bash, which gremlins does not read
