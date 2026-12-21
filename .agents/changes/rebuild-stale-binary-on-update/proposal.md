# rebuild-stale-binary-on-update

Tracker: none
Targets: repo-sync

## The ask

> ¿Quieres que la siguiente PR haga que `libretto update` recompile cuando el binario está por detrás de `HEAD`?
> — "si"

## The reading

A bug in `libretto update`'s checkout route (`cmd/libretto/main.go` `updateCheckout`).
Observed on 2026-12-21: with `main` already pulled to v0.50.1 and `bin/libretto` built at
v0.46.1-67-g6f32786, `libretto update` printed "already up to date", relinked, and did not
rebuild — `libretto version` still said v0.46.1. Expected: it rebuilds, because Go source
moved between the binary's commit and HEAD. Cause: the rebuild decision diffs `before`
(HEAD before the pull) against HEAD, so it sees only what this pull brought, never what the
running binary lacks.

## Outcomes

- `libretto update` in a checkout rebuilds when Go sources or module files changed between
  the commit the running binary was built from and HEAD after the pull — whether or not the
  pull brought anything. The observed case (pull is a no-op, binary at v0.46.1, HEAD at
  v0.50.1) rebuilds and prints the existing `rebuilt` lines.
- A binary already built from HEAD, or one whose commit differs from HEAD only in
  markdown, is not rebuilt — the prior decision that a prose-only change pays no compile
  still holds.
- A binary built from a dirty tree, or from a commit this repository does not have, is
  rebuilt: what it contains cannot be read off git.
- A binary that records no commit (built outside a git tree, or with `-buildvcs=false`)
  keeps today's rule: rebuild when the pull brought Go changes.

## Scope boundaries

In: the rebuild decision of `update`'s checkout route; reading the running binary's own
build info; the `cli` spec's one-line description of that route (`rebuild when Go moved`).

Out:
- the release route (`updateFromRelease`) — it compares tags already.
- rebuilding on any other command, or warning at startup that the binary is stale.
- the `make link` / PATH setup.

## Constraints

- Go 1.26.5, stdlib only (`runtime/debug` build settings `vcs.revision`, `vcs.modified`).
- `NeedsRebuild` stays a pure function over paths.
- No real `~/.claude` in tests; git tests use temp repositories, as `internal/repo` does.

## Prior decisions

- `.go`, `go.mod` and `go.sum` invalidate the binary; nothing else does (repo-sync).
- The rebuild replaces the running binary, through a temp file and a rename (cli, repo-sync).
- 2026-12-21, Pau: "si" to having `libretto update` rebuild when the binary is behind HEAD.

## Task breakdown

- decide the rebuild from the binary's own commit, falling back to the pull's range
- wire that decision into `update`'s checkout route — the composed flow keeps no test of its
  own, as repo-sync already records under *Still owed*; the decision it calls carries the proof

## Verification criteria

- **When the running binary records a clean commit that the repository has, the rebuild
  decision shall be true exactly when Go sources or module files changed between that
  commit and HEAD.**
  Proof: internal/repo/git_test.go TestStaleWhenGoMovedSinceTheBinaryCommit
- **When the running binary was built from HEAD, the rebuild decision shall be false even
  if the pull brought Go changes it already contains.**
  Proof: internal/repo/git_test.go TestNotStaleWhenBuiltFromHead
- **If the binary was built from a dirty tree, or from a commit the repository does not
  have, then the rebuild decision shall be true.**
  Proof: internal/repo/git_test.go TestStaleWhenTheBinaryCommitCannotBeRead
- **Where the binary records no commit, the rebuild decision shall be true exactly when
  Go sources or module files changed between the pre-pull HEAD and HEAD.**
  Proof: internal/repo/git_test.go TestStaleFallsBackToThePullRange
