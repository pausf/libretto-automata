# mutation-testing

Tracker: none
Targets: payload
Durable decisions: the ones under Prior decisions below, in payload and ci

## The ask, verbatim

> habla de test mutation?

> haz todo

(Pau, 2026-12-17, after a talk on testing with agents. Relayed by the coordinating session
as: «Mutation testing: comprobar que los tests son de verdad y no "trampas al solitario" —
❌ No lo tenemos. Es el hueco grande». The brief: a payload rule that makes mutation testing
a gate for changes that touch logic — the project's mutation tool, run only on the files the
change touches, every surviving mutant killed or justified in one line, a score floor per
project declared in the project's AGENTS.md beside the test command, the work-reviewer
checking survivors were handled, a skip for docs, config and the trivial lane — and the same
for Libretto's own Go code: a `make mutate` target over what the branch changed, with a
floor, kept out of the normal test target.)

## Reading

A green suite proves the code ran under test, not that a test would fail if the code were
wrong. Mutation testing changes the code on purpose — a `<` into `<=`, a `++` into `--` — and
asks whether any test notices. A mutant that survives is a line no test really checks. New
gate, not a bug report. The payload states the rule; this repository adopts it with
gremlins and records its measured baseline.

## Decision log

### Session 2026-12-17
- Q: which Go mutation tool? → A: gremlins (go-gremlins/gremlins) v0.9.2 — released
  2026-12-17, pushed the same day, `--diff <ref>` mutates only changed lines,
  `--threshold-efficacy` exits 10 below a floor, `--test-selection` runs only the tests that
  execute the mutated line. Rejected: zimmski/go-mutesting (last release 2021, last push
  2024-07); avito-tech/go-mutesting (last release 2025-12, no diff mode, no threshold exit)
  (assumed — checked on GitHub and the gremlins docs, 2026-12-17)
- Q: is gremlins a new dependency behind AGENTS.md's ask-first? → A: no: it is run with
  `go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.9.2`, which builds it into the Go
  cache and never touches `go.mod`; the binary ships nothing new. gremlins v0.9.2 needs Go
  ≥ 1.27, which `GOTOOLCHAIN=auto` fetches for the tool's build only — the module's tests
  still run on the repository's Go (assumed)
- Q: what is the score and the floor? → A: gremlins' *test efficacy*, killed / (killed +
  lived). Measured on `main` (a6151ef): `cmd/libretto/lessons.go` 80.00% (24/30),
  `internal/link` 82.80% (77/93). Floor: 80%, the lower of the two, so `main` passes as it
  stands and a change can only hold or raise it (assumed)
- Q: where does a project declare its mutation command? → A: in its own AGENTS.md, beside
  the test command, with its floor — the payload does not name a tool, because which tool is
  a property of the language (assumed)
- Q: does mutation join the six gates? → A: no. It runs per change on the touched files
  only; `make test` and `make gates` stay as they are. Its result is evidence in phase 6 and
  a row in the terminal video (assumed — the count "six" is written in ten places)
### Session 2026-12-17 · acting on the cold read
- Q: what is "a change that touches logic"? → A: one that changes code the project's mutation tool can mutate — here non-test Go. A bash script, a Makefile, a workflow is proven by its tests, not mutated (assumed)
- Q: where does a survivor's one-line justification live? → A: on the closing line of the checklist box that ran the mutation, beside the score — the change document is what the work-reviewer is handed (assumed)
- Q: how does the work-reviewer learn the survivors? → A: it re-runs the project's mutation command on the touched files, as it re-runs every proof, and reads the justifications on the box (assumed)
- Q: the ledger entry? → A: `## 2026-12-17 · mutation-testing · build-and-check`, `Said:` Pau's words, `Did:` no mutation gate existed, `Resolved:` hard rule, `Check: cmd/libretto/gates_test.go TestMakeMutateFailsBelowTheFloor`; `TestRepoLedgerHasNoDebt` asserts that `Check:` line, so a missing entry goes red (assumed)
- Q: `make mutate` is promised twice, in payload and in ci? → A: ci alone (`spec-ci.md`); `scripts/mutate` moves from payload's `Governs:` to ci's at landing (`!scripts/mutate` on payload), because ci contracts its behaviour (from the cold read)
- Q: the ledger criterion's proof is in a file cli governs? → A: it is this repository's state, not a promise of payload: no criterion here; the assertion rides `TestRepoLedgerHasNoDebt` and spec-drift's warning on lessons_test.go is answered by this line (assumed)
- Q: a named `_test.go`? → A: dropped, like a changed one — gremlins never mutates tests (assumed)
- Q: a package with no mutant on the changed lines? → A: it passes — 0/0 is no evidence of weak tests. Settled on real gremlins in box 2; the script reads its summary if gremlins itself fails it (assumed)
- Q: `GOTOOLCHAIN=local` cannot build gremlins v0.9.2 on Go 1.26? → A: the default command sets `GOTOOLCHAIN=auto` for the tool's build; tests still run on the PATH `go` (assumed)
- Q: does this repository's terminal-video recipe change? → A: yes: `make mutate` is chained after the six in AGENTS.md's recipe — instant when no Go changed (assumed)
- Q: which core code gets its survivors killed in this change? → A: `cmd/libretto/lessons.go`
  (the ledger's debt check) and `internal/link/own.go` (the ownership promise); the rest of
  `internal/link` keeps its baseline as a measurement (assumed)

## Outcomes

1. `build-and-check` makes mutation testing a gate for a change that touches logic — code
   the project's mutation tool can mutate: the
   project's mutation command, declared in its AGENTS.md beside the test command with a
   floor, runs only on the files the change touches; every surviving mutant is killed by a
   better test or justified in one line on the closing line of the box that ran it; a score
   under the floor leaves the box open. It says
   when to skip: docs, config, prose, the trivial lane, and a project that declares no
   command — said in one line, with a proposal to add one.
2. `forge.md`'s terminal video carries the mutation run where the project declares one.
3. The `work-reviewer` checks the survivors were handled: for a change that touches logic
   in a project that declares a mutation command, it re-runs that command on the touched
   files; a survivor neither killed nor justified on its box, or a score under the floor, is
   a finding.
4. This repository adopts it: `make mutate` (contracted in `spec-ci.md`), declared in
   AGENTS.md with its floor and chained into the terminal-video recipe; every survivor
   measured on `main` in `lessons.go` and `own.go` is killed or justified on box 3's line;
   the ledger records the rule with a `Check:`.

## Scope boundaries

**In:** `skills/build-and-check/SKILL.md`, `skills/record-work/forge.md`,
`agents/work-reviewer.md`, `scripts/check-payload`, `scripts/mutate`, `Makefile`,
`cmd/libretto/gates_test.go`, `cmd/libretto/lessons_test.go`, `internal/link/own_test.go`,
`AGENTS.md`, `.agents/lessons.md`, the `Governs:` lines of payload and ci.

**Out, named:**
- mutation in CI — it needs the merge-base and minutes per package; the floor is local
- a seventh gate in `make gates` or the workflow
- killing every survivor in `internal/link` beyond `own.go` — measured, not chased
- a mutation tool per language in the payload — the playbooks change owns that
- `libretto init` writing an AGENTS.md line — init scaffolds `.agents/` only

## Constraints

- No `go.mod` change. gremlins is pinned by version in the `go run` path.
- `scripts/mutate` runs on macOS's bash 3.2: no `mapfile`, no associative arrays.
- Tests never run real gremlins: `GREMLINS` points at a fake that records its arguments.

## Prior decisions

- **Mutation testing is a per-change gate on touched files, not a seventh repository gate**
  (assumed, 2026-12-17). A whole-package run of `cmd/libretto` is ~40 s per mutant; scoped to
  a diff it is minutes.
- **The project names its mutation command and floor in its AGENTS.md**; the payload names
  no tool (assumed, 2026-12-17).
- **This repository uses gremlins v0.9.2 through `go run`, test efficacy, floor 80%**
  (measured 2026-12-17 on a6151ef: lessons.go 80.00%, internal/link 82.80%).

## Task breakdown

- payload: build-and-check, forge.md, work-reviewer, check-payload rows
- `scripts/mutate` and `make mutate`, tested with a fake gremlins (`spec-ci.md`)
- kill the survivors in lessons.go and own.go
- AGENTS.md, the ledger entry

## Verification criteria

Each payload row pins a sentence in a skill, never that a session obeys it.

- **build-and-check shall require the project's mutation command, run on the touched files
  only, for a change that touches logic.**
  Proof: scripts/check-payload
- **build-and-check shall require every surviving mutant to be killed by a better test or
  justified in one line on the closing line of the box that ran it, and a score at or above
  the project's floor.**
  Proof: scripts/check-payload
- **build-and-check shall name when mutation is skipped: docs, config, prose, the trivial
  lane, and a project that declares no mutation command.**
  Proof: scripts/check-payload
- **forge.md shall put the mutation run in the terminal video where the project declares
  one.**
  Proof: scripts/check-payload
- **The work-reviewer shall re-run the mutation command on the touched files itself, and
  report as a finding a survivor neither killed nor justified on its box, or a score under
  the floor.**
  Proof: scripts/check-payload

## Approach

### Summary

Prose in three payload files with one `check_wiring` row each; a bash script behind a make
target that turns "what this branch changed" into one gremlins call per package; tests that
pin the script against a fake gremlins; and new tests that kill the survivors measured on
`main`.

### Technical context

Go 1.26.5, stdlib tests. gremlins v0.9.2 (`unleash [path]`, `--diff <ref>`,
`--threshold-efficacy <pct>` → exit 10, `-E <regexp>` per excluded file, `--test-selection`).
Blast radius: the files under *In*.

### The approach

`scripts/mutate [file…]`: `base=$(git merge-base HEAD ${MUTATE_BASE:-main})`. With no
arguments, the files are `git diff --name-only $base -- '*.go'` minus `_test.go`, and
`--diff $base` goes to gremlins; with arguments, those files whole. Files are grouped by
directory; for each directory the other non-test `.go` files in it get an `-E` each, so
gremlins mutates only the named ones. One call per directory:
`$GREMLINS unleash --test-selection --threshold-efficacy $MUTATE_FLOOR [--diff $base] -E … ./<dir>`.
Every directory runs; the script exits 1 if any call failed. No files: prints
`mutate: no Go code changed since <base> — nothing to mutate`, exits 0.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| go-mutesting (avito-tech) | no diff mode and no threshold exit: both would be ours to write |
| `go install` gremlins into the user's GOPATH | writes outside the repo; `go run …@v` is pinned and self-contained |
| gremlins `--diff` alone over `./...` | runs coverage for every package, minutes even when one changed |
| mutation as a seventh gate | whole-package runs take hours on `cmd/libretto` |

### Risks

| Risk | Caught by |
|---|---|
| the script mutates test files or the wrong package | `TestMakeMutateTargetsChangedPackages` |
| a failure in one package is lost behind a later green | `TestMakeMutateFailsBelowTheFloor` |
| `make test` starts running mutation | `TestMakeMutateStaysOutOfTest` |

### Validation and rollback

Seen red before the script exists. Rollback: one revert.

## Checklist

- [x] payload prose and its check-payload rows · Closes: the five scripts/check-payload criteria above
- [x] `scripts/mutate` and `make mutate` · Closes: TestMakeMutateTargetsChangedPackages, TestMakeMutateFailsBelowTheFloor, TestMakeMutatePassesAPackageWithNoMutant, TestMakeMutateStaysOutOfTest
- [x] kill the survivors in `lessons.go` and `own.go`, re-run `make mutate FILES=…`; closes when every survivor measured on `main` is killed or justified on this box's last line · waits on box 2
  lessons.go 80.00% (24/30) → 100.00% (30/30); own.go 80.00% (32/40) → 97.50% (39/40). Justified: own.go:119:30 `64*1024`→`64/1024` is equivalent — a zero-capacity first buffer grows to the same 1 MiB bound
- [x] AGENTS.md declares `make mutate` and the floor and chains it into the terminal recipe; the ledger entry · waits on box 2 · Closes: TestRepoLedgerHasNoDebt
- [ ] land the deltas onto payload and ci; `scripts/mutate` moves to ci's `Governs:` · waits on boxes 1–4
