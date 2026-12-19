# clean-merged-worktrees

Tracker: none
Targets: payload
Durable decisions: the one in Prior decisions below

## The ask

> ¿Quieres que la siguiente PR de Libretto haga que `worktree-cleanup` también borre los worktrees de ramas ya fusionadas?
> — "si"

## The reading

A bug in `skills/record-work/worktree-cleanup`. Observed on 2026-12-18: after PR #93 merged,
`worktree-cleanup main origin/feat/add-create-pull-request` exited 0 and left the clean
worktree `libretto-automata-evidence` in place. Expected: it is removed, since its work is in
the base. Cause: the "has commits beyond the base" condition, meant to spare a fresh empty
branch, also spares a branch whose commits the base already holds.

## Decision log

### Session 2026-12-18
- Q: ¿Quieres que la siguiente PR de Libretto haga que `worktree-cleanup` también borre los worktrees de ramas ya fusionadas? → A: si
- Q: ¿Cómo distingue worktree-cleanup una rama ya fusionada de una recién creada y vacía? → A: Rama subida (Recomendado) — rejected: Primer padre, fails on fast-forward merges and is harder to read

## Outcomes

- After a push, `worktree-cleanup` also removes a clean linked worktree whose branch the base
  already holds — it was pushed to the same remote and every commit on it is in the base —
  through Orca or git exactly as for the other candidates, branch kept, printing
  `removed <path>`.
- A branch with no commits beyond the base that was never pushed — a fresh worktree about to
  start work — is still left alone.

## Scope boundaries

In: one more kind of candidate in `worktree-cleanup`, its self-test cases, the script header,
the forge.md sentence describing what is removed, and the payload spec text that names the
conditions.

Out:
- squash or rebase merges — the branch tip never enters the base, so it stays as today. This
  repository merges with `--merge`; a project that squashes keeps cleaning by hand.
- deleting the merged branch, local or remote — branches are kept, as now.
- fetching or pulling the base inside the script — it reads the base as it stands locally.
- running the cleanup anywhere but forge.md's post-push step.

## Constraints

- bash, git, awk, rg only; `set -uo pipefail`; no pipe into `rg -q` (check-payload refuses).
- No bare dollar-digit in skill prose.
- The self-test builds its own fixtures with a bare remote, as today.

## Prior decisions

- "Made safe" is derived from git, never tracked in a file (payload spec, 2026-12-18) — the
  merged case is derived the same way.
- Branches are kept; a dirty tree is left and never forced; Orca is asked one path at a time.
- 2026-12-19, Pau: a merged branch is recognised as one pushed to the given remote under its
  own name, never by first-parent ancestry (which misses fast-forward merges). Ceiling: a
  forge that deletes the remote branch on merge hides it, and the worktree stays as today.
- 2026-12-18, Pau: "si" to having `worktree-cleanup` also remove worktrees of branches already
  merged.

## Task breakdown

- remove a merged, pushed, clean worktree, proved by a self-test fixture that is red today
- keep the never-pushed empty worktree, and a merged one with uncommitted work, proved likewise
- reword the conditions where forge.md and the payload spec state them

## Verification criteria

- **When the base already holds every commit of a candidate's branch, and that branch was
  pushed to the given remote under its own name, `worktree-cleanup` shall remove its clean
  worktree and print `removed <path>`.**
  Proof: skills/record-work/worktree-cleanup --self-test
- **If a candidate's branch has no commits beyond the base and was never pushed, then
  `worktree-cleanup` shall leave its worktree.**
  Proof: skills/record-work/worktree-cleanup --self-test
- **If a merged candidate's tree is dirty, then `worktree-cleanup` shall leave it and print
  `left <path>`.**
  Proof: skills/record-work/worktree-cleanup --self-test
- **forge.md shall state the third condition as either alternative: the branch has work of
  its own, all inside the pushed remote branch; or the base already holds all of it and
  `<remote>/<branch>` holds its tip.** A new `check_wiring` row pins the sentence
  `or the base already holds all of it and` in forge.md, red until forge.md says it.
  Proof: scripts/check-payload

### Amended at landing

These replace, in `.agents/specs/payload/spec.md`, the two criteria and the prior decision that
name "has commits beyond it" as the only way in. Box 1 owns the rewording.

- **When the push and the request are both confirmed, forge.md shall remove every linked
  worktree, other than the current one, whose branch is not the base, whose tree is clean,
  and whose branch either has commits beyond the base, all inside the pushed remote branch,
  or has none beyond it and is held by `<remote>/<branch>`.** Replaces the criterion at the
  same place that names only the first alternative.
  Proof: scripts/check-payload
- **When run, `worktree-cleanup` shall remove each such worktree — the same conditions —
  keep its branch, run one `git worktree prune`, and print `removed <path>`; every other
  worktree is left untouched.** Replaces the "When run, `worktree-cleanup` shall remove…"
  criterion.
  Proof: skills/record-work/worktree-cleanup --self-test
Not a criterion: the prior decision "Made safe by the push is derived from git" gains the second
alternative in its list of conditions.

## Approach

### Summary

One more branch in `cleanup()`'s loop: where the candidate has no commits beyond the base,
instead of skipping it, look up `<remote>/<branch>` — the remote taken from the ref argument —
and treat the worktree as a candidate when that ref exists and holds the branch tip. Everything
after (dirty check, Orca or git removal, prune) is unchanged.

### Technical context

bash in `skills/record-work/worktree-cleanup`; its `--self-test` builds a bare remote and
worktrees in a temp dir, and `scripts/check-payload` runs it. Blast radius: that script,
`skills/record-work/forge.md` (one sentence), `scripts/check-payload` (one row),
`.agents/specs/payload/spec.md` (the two criteria and the prior decision under *Amended at
landing*, plus the new criteria) at landing. Gates: the six; no Go, so no mutation run.

### The approach

At line 40, `[ "$ahead" -gt 0 ] || continue` becomes: when `ahead` is 0, set
`up="${ref%%/*}/$branch"`; continue unless `git rev-parse --verify --quiet "$up"` succeeds
and `git merge-base --is-ancestor "$branch" "$up"` holds. When `ahead` is above 0, the
existing `--is-ancestor "$branch" "$ref"` check runs as now. An `ahead` of 0 already means
the base holds every commit, so no separate base check is needed.

Self-test, inside the existing fixture block, after `git push -q -u origin feat/x` and
before `git worktree add -q ../on-base main` (so main is not yet checked out anywhere and
`git branch -f` works): `wt merged task-merged main`, one commit, `git push -q origin
task-merged`; `wt mdirty task-mdirty task-merged`, no commit, `git push -q origin
task-mdirty`, then an untracked file in it; then `git branch -f main task-merged`. Both new
branches start from main, never from `feat/x`, so the merges of task-safe, task-dirty,
task-self and task-orca stay outside main: those branches keep their commits beyond it and
every existing expect keeps its meaning. `empty` (at the old main, never pushed) is the
fresh case and stays. Two new expects: merged removed and reported; mdirty left and
reported.

Wording: the third and fourth bullets (work of its own; all of it pushed) merge into one
condition with two alternatives, so "all five" becomes "all four", in the script header, in forge.md's list (the bullet "its branch has work of
its own…" gains "or the base already holds all of it and `<remote>/<branch>` holds its tip:
the request was merged") and in the spec. Never a sixth bullet: the alternatives are not
both true of any candidate.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| first-parent ancestry: tip in the base but not on its first-parent line | misses fast-forward merges; harder to read (Pau's choice, 2026-12-19) |
| remove any clean worktree whose branch has no commits beyond the base | removes a fresh worktree a session just created to start work in |

### Risks

| Risk | Caught by |
|---|---|
| a pushed branch with no commits of its own (pushed fresh) is removed | accepted: its tree is clean and its branch kept, so nothing is lost |
| the local base is stale, so a merged branch is not seen | accepted: it stays as today until a later run |
| the new case passes because some other path removes it | the merged expect is run red against the unchanged script first |

### Validation and rollback

`worktree-cleanup --self-test`: the `merged` expect must fail on today's script (line 40
skips it) before the change; the `empty` expect must stay green after. Rollback: one revert.

### Complexity deliberately kept

None.

## Checklist

- [x] merged worktrees removed, fresh and dirty ones left, proved by the self-test and stated in forge.md · Closes: all four criteria and both amended ones; the spec rewording under Amended at landing
  Evidence: worktree-cleanup --self-test red on the two new cases and check-payload red on the new row before the fix, all green after; six gates rc 0 · Mutation: not run — bash script and prose, no Go
