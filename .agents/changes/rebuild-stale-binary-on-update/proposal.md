# rebuild-stale-binary-on-update

Tracker: none
Targets: repo-sync
Durable decisions: the one in Prior decisions below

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

## Decision log

### Session 2026-12-21
- Q: ¿Quieres que la siguiente PR haga que `libretto update` recompile cuando el binario está por detrás de `HEAD`? → A: si
- Q: ¿Cómo sabe `libretto update` de qué commit sale el binario? → A: vcs.revision (Recomendado) — rejected: parsing the version string (a bare tag carries no sha; breaks if describe's format moves); always rebuilding (a compile on every update, against the prose-pays-nothing decision)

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
build info; the `cli` spec's one-line description of that route (`rebuild when Go moved`);
and, in `.agents/specs/repo-sync/spec.md`, the outcome "A pull that carried Go changes
triggers a rebuild" (line 17) and the *Still owed* line "a pull carrying Go sources rebuilds"
(line 275), both rewritten at landing to "Go changes the running binary lacks trigger a
rebuild" — a pull bringing Go the binary already has no longer rebuilds.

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
- 2026-12-21, Pau: the binary's commit is read from Go's build info (`vcs.revision`,
  `vcs.modified`), never parsed out of the version string. Ceiling: a binary built with
  `-buildvcs=false` or outside a git tree records nothing and keeps the pull-range rule.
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
- **When given build info carrying `vcs.revision` and `vcs.modified`, `Revision` shall
  return that commit and whether the tree was modified, and an empty commit when the
  settings are absent.**
  Proof: internal/repo/git_test.go TestRevisionReadsTheBuildSettings

## Approach

### Summary

`update` stops diffing from the pre-pull HEAD and diffs from the commit the running binary
was built from, which Go records in the binary's build info. Two small functions in
`internal/repo` — `Revision` reads the commit, `Stale` makes the decision — and one call site
in `updateCheckout` changes.

### Technical context

Go 1.26.5, stdlib `runtime/debug`. Tests in `internal/repo/git_test.go` with its temp-repo
helpers (`gitRepo`, `write`, `commit`, `run`). Blast radius: `internal/repo/git.go`,
`internal/repo/git_test.go`, `cmd/libretto/main.go` (`updateCheckout`, ~5 lines), and at
landing `.agents/specs/repo-sync/spec.md` (the two lines named in *Scope boundaries*, plus the
criteria) and the `cli` spec's route line. `cmd/libretto/version.go` is not touched. Gates: the six,
plus `make mutate` (Go logic).

### The approach

In `internal/repo/git.go`:

- `func Revision(info *debug.BuildInfo) (rev string, modified bool)`: reads the
  `vcs.revision` and `vcs.modified` settings; nil info or no setting gives `"", false`.
  It takes the info rather than reading it, as `resolveVersion` does, so both branches test.
- `func Stale(g Git, rev string, modified bool, before string) (bool, error)`:
  - `modified` → true;
  - `rev != ""` → `g.ChangedSince(rev)`; an error (the commit is not in this repository, or
    git failed) → true, nil: a rebuild is always safe; otherwise `NeedsRebuild(paths)`;
  - `rev == ""` → `g.ChangedSince(before)`, as today, and its error is returned, as
    `updateCheckout` returns it today.

It is a function over `Git`, not a seventh method on it: the interface's "six questions and
nothing more" stands, and `ChangedSince` already answers what `Stale` asks.

In `updateCheckout`, `changed, err := git.ChangedSince(before)` plus
`repo.NeedsRebuild(changed)` become one `repo.Stale(git, rev, modified, before)`, with
`info, _ := debug.ReadBuildInfo()` read inline in `updateCheckout`, then
`rev, modified := repo.Revision(info)` — `buildVersion` and `version.go` stay as they are.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| parse the sha out of the `git describe` version string | a bare tag carries no sha; breaks if the format moves (Pau, 2026-12-21) |
| always rebuild in a checkout | a compile on every update, against the decision that prose pays nothing (Pau, 2026-12-21) |
| a seventh `Git` method | the interface is pinned at six; `ChangedSince` already answers it |

### Risks

| Risk | Caught by |
|---|---|
| `go test` binaries record no vcs settings, so a test of the wiring would take the fallback | the decision is tested through `Stale` with explicit arguments, never through the test binary's own build info |
| a binary built dirty always rebuilds on update | accepted: a dirty build is a developer's, and one compile is the cost |
| `Revision` mis-reads the setting names and everything silently takes the fallback | `TestRevisionReadsTheBuildSettings` feeds a BuildInfo with the real keys |

### Validation and rollback

New tests: the five in *Verification criteria*. `TestStaleWhenGoMovedSinceTheBinaryCommit`
must be seen red against a `Stale` that diffs from `before` (today's rule) — the observed bug —
before it is believed. `make mutate` on the changed Go lines, floor 80. Rollback: one revert.

### Complexity deliberately kept

None.

## Checklist

- [x] update rebuilds from the binary's own commit: Revision and Stale with their tests, wired into updateCheckout · Closes: all five criteria
  Evidence: the four Stale/Revision tests red against today's rule, green after; six gates rc 0; temp clone: empty pull printed `already up to date` then `rebuilt`, vcs.revision moved to HEAD · Mutation: 100.00% (5/5, floor 80), no survivor
