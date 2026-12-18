# route-worktrees-through-orca

Tracker: none
Targets: payload
Durable decisions: the six in Prior decisions below

## The ask, verbatim

> hagamos compaible libretto con orca

(2026-12-18. Narrowed in conversation to the worktrees only: "¿Sigo con los worktrees por el
flujo de Libretto?" — "si". Reviewers as Orca workers were left out on purpose.)

## Reading

Not a bug — new behaviour. When a Libretto session runs in a repository Orca manages, the
worktrees Libretto creates should be Orca worktrees, so they show in Orca with their
terminals instead of as directories Orca cannot see. Outside Orca nothing changes.

Two places create worktrees:

- `skills/using-git-worktrees/` — already prefers "your platform's native worktree tool"
  (Step 1a) and falls back to `git worktree add`. Orca is that native tool, unnamed. It is
  vendored from superpowers and `THIRD-PARTY.md` forbids editing it, so the override goes
  in `skills/build-and-check/`, the Libretto skill that delegates to it.
- `skills/review-project/` Step 4a — left out by decision (see the log).

The signal is `orca worktree current --json` answering `"ok": true`, not an `ORCA_*`
variable: a session can run in an Orca-managed repository without any (measured 2026-12-18:
no `ORCA_*` in env, Orca running; outside a workspace the call answers
`"ok": false` with `selector_not_found`).

## Decision log

### Session 2026-12-18
- Q: ¿Meto también review-project en Orca, o solo build-and-check? → A: Solo build-and-check (Recomendado)
- Q: (stop before code, after the cold read) ¿Cómo sigo? → A: Corregir y construir (Recomendado) — a child worktree even inside one, consent still asked, a failed create stops without falling back to git, the manual check on the closing line

## Outcomes

- In a repository Orca manages, a worktree `build-and-check` decides to take is created
  with `orca worktree create`, appears in Orca's sidebar as a child of the current
  workspace, and starts from the change's branch, so the committed change folder is in it.
- Anywhere else — Orca not installed, not running, or the repository not in an Orca
  workspace — `using-git-worktrees` runs exactly as today.
- On Linux no command can start the GNOME Orca screen reader: bare `orca` is never run there.

## Scope boundaries

In: one section of `skills/build-and-check/SKILL.md` that names Orca as the native tool for
`using-git-worktrees` Step 1a, with the detection and the create command; the
`check-payload` wiring rows that pin it.

Out, named:

- `review-project` — its worktrees live minutes and its spec keeps everything in one
  `mktemp -d` (decision log, 2026-12-18).
- reviewers or lenses as Orca workers — narrowed out in conversation; a separate change if
  a different model should review.
- removing the Orca worktree afterwards — `build-and-check` does not remove its git
  worktrees today either; Orca's own cleanup rules cover it.
- `--agent` on the create: the current session works there, nothing new is launched.
- any edit to `skills/using-git-worktrees/`.

## Constraints

- `THIRD-PARTY.md`: vendored copies are never edited; the override lives in the delegating
  Libretto skill.
- `AGENTS.md` Never: a skill references nothing under `scripts/` or `docs/`.
- The machine may have no Orca and no `orca-cli` skill, so the skill carries the executable
  resolution itself rather than pointing at `orca-cli`.
- Orca's executable resolution (from Orca's own `orca-cli` guide): `$ORCA_CLI_COMMAND` when
  set; otherwise `orca-ide` on Linux; otherwise `orca`.
- `orca worktree create` without `--parent-worktree`/`--no-parent` can be refused as an
  implicit create; `--base-branch` defaults to the repo's base ref, not the current branch.

## Prior decisions

- Worktrees only, reviewers out — Pau, 2026-12-18, in conversation ("si").
- `review-project` keeps `git worktree` in `mktemp -d` — Pau, 2026-12-18: "Solo
  build-and-check (Recomendado)".
- A failed `create` stops instead of falling back — Pau, 2026-12-18, at the stop: the
  fallback would make the invisible worktree this change exists to remove, silently.
- Inside Orca, Step 0's "already in a linked worktree" exit is overridden; its consent
  question is not — Pau, 2026-12-18, at the stop.
- Detection is `orca worktree current --json` answering `"ok": true`, never an `ORCA_*`
  variable: measured 2026-12-18, a session in Orca's reach carried none.
- ponytail: no cleanup of the Orca worktree; ceiling — worktrees pile up in Orca if its
  cleanup rules are off; upgrade path is an `orca worktree rm --worktree id:<id>` step at
  the end of the task.

## Task breakdown

- the agent decides on a worktree inside an Orca-managed repository → it gets an Orca one
- the agent decides on a worktree anywhere else → nothing changes
- the agent is on Linux with no Orca-supplied command → it never runs bare `orca`

## Verification criteria

- **While `orca worktree current --json` answers `"ok": true`, build-and-check shall name
  `orca worktree create` as the native tool for `using-git-worktrees` Step 1a.**
  Proof: scripts/check-payload
- **When build-and-check creates an Orca worktree, it shall pass `--parent-worktree active`
  and `--base-branch` set to the current branch.**
  Proof: scripts/check-payload
- **If `orca worktree current` fails or answers `"ok": false`, then build-and-check shall
  leave `using-git-worktrees` to its own fallback.**
  Proof: scripts/check-payload
- **If `orca worktree create` fails after `current` answered `"ok": true`, then
  build-and-check shall stop and report the error rather than fall back to `git worktree add`.**
  Proof: scripts/check-payload
- **While the session is already in a linked worktree inside Orca, build-and-check shall
  still create the Orca child worktree, overriding `using-git-worktrees` Step 0's
  already-isolated exit but not its consent question.**
  Proof: scripts/check-payload
- **build-and-check shall resolve the executable as `$ORCA_CLI_COMMAND`, else `orca-ide` on
  Linux, else `orca`.**
  Proof: scripts/check-payload

## Approach

### Summary

One new subsection under `build-and-check`'s "Isolate only when isolation is cheap": once
the agent has decided a worktree is worth it, it checks whether the repository is in an
Orca workspace and, if so, hands `using-git-worktrees` Step 1a its native tool — the exact
`orca worktree create` line. Prose only; six `check_wiring` rows pin it.

### Technical context

Payload prose, no Go. Blast radius: `skills/build-and-check/SKILL.md` (one subsection),
`scripts/check-payload` (six rows), `.agents/specs/payload/spec.md` at landing. Gates: the
six in `AGENTS.md`; `make mutate` does not apply (prose).

### The approach

The subsection says, in order:

1. Resolve the executable: `$ORCA_CLI_COMMAND` when set, else `orca-ide` on Linux, else
   `orca`. Never bare `orca` on Linux — it is the GNOME screen reader there.
2. Run `<orca> worktree current --json`. `"ok": true` means the repository is in an Orca
   workspace. Anything else — command missing, non-zero exit, `"ok": false` — means it is
   not, and `using-git-worktrees` runs unchanged, its own fallback included.
   When it is, Step 0's "already in a linked worktree, do not create another" does not
   apply — an Orca child is what isolation means here — but its consent question still does.
3. When it is, that is Step 1a's native tool:
   `<orca> worktree create --name <task> --parent-worktree active --base-branch "$(git branch --show-current)" --json`,
   then work in the `path` the result returns. `--base-branch` is the current branch because
   the change folder is committed there (step 0) and the repo's default base lacks it.
   Orca creates a branch for the worktree from `--name`; it rejoins the change branch the
   way every per-task branch does ("Commit as you go"). If `create` fails, stop and report
   its error — no fallback to `git worktree add`.
4. No `--agent`, no `--activate`: this session does the work and Orca's window is not
   pulled to the front.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| detect with `ORCA_TERMINAL_HANDLE` | measured absent in a session Orca could see; would silently fall back |
| edit `using-git-worktrees` Step 1a to name Orca | vendored; `THIRD-PARTY.md` forbids it |
| ship a shell helper that detects and creates | a script to maintain for three commands the agent runs anyway |
| point at the `orca-cli` skill for resolution | not installed on a machine with only Libretto |

### Risks

| Risk | Mitigation |
|---|---|
| Orca's CLI flags move | the subsection names only `worktree current` / `worktree create` flags present in Orca's `--help` on 2026-12-18; a refusal falls into step 2's "anything else" |
| `create` returns the path under a field name other than `path` | the subsection says to read the worktree's path from the JSON result rather than guess; verified once by hand at build time |
| a wiring row passes while the prose is wrong | accepted: rows pin sentences, not behaviour — the same limit every payload wiring row states |

### Validation and rollback

`scripts/check-payload` with six new rows; each forced red once by checking a pattern the
file does not yet contain before writing the prose. One manual run of
`orca worktree create --help` / `current --json` to confirm the flags. Rollback: one revert.

### Complexity deliberately kept

The Linux branch of the executable resolution. It looks like noise on a Mac; without it the
detection step starts a screen reader talking on a Linux desktop.

## Checklist

- [x] the Orca subsection in `build-and-check` and its six `check_wiring` rows, each row forced red before the prose exists, plus the `create --help` / `current --json` flags and the result's path field checked by hand and named on the closing line · Closes: build-and-check shall name `orca worktree create` as the native tool · it shall pass `--parent-worktree active` and `--base-branch` set to the current branch · it shall leave `using-git-worktrees` to its own fallback when `current` is not ok · it shall stop when `create` fails · it shall override Step 0's already-isolated exit but not its consent · it shall resolve the executable as `$ORCA_CLI_COMMAND`, else `orca-ide` on Linux, else `orca`
  Evidence: six rows red before the prose (check-payload exit 1, all six FAIL), green after (exit 0); gofmt, vet, go test, spec-drift --self-test, --anchors all exit 0; flags `--name`, `--parent-worktree active`, `--base-branch`, `--activate`, `--json` and `worktree current --json` confirmed in `orca worktree create --help` / `current --help` 2026-12-18; the create result's path field not exercised — a real create would add a worktree to Pau's Orca, so the prose says to read the path from the result and names no field · Mutation: not run — prose and check-payload rows, no Go
