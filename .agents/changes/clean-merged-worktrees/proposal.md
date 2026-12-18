# clean-merged-worktrees

Tracker: none

## The ask

> ¿Quieres que la siguiente PR de Libretto haga que `worktree-cleanup` también borre los worktrees de ramas ya fusionadas?
> — "si"

## The reading

A bug in `skills/record-work/worktree-cleanup`. Observed on 2026-12-18: after PR #93 merged,
`worktree-cleanup main origin/feat/add-create-pull-request` exited 0 and left the clean
worktree `libretto-automata-evidence` in place. Expected: it is removed, since its work is in
the base. Cause: the "has commits beyond the base" condition, meant to spare a fresh empty
branch, also spares a branch whose commits the base already holds.
