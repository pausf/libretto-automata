# playbooks — cli

Targets: cli

## Outcomes

1. `libretto playbook` reads `AGENTS.md` at the repository root, finds its column-0
   `Playbook: <name>` line outside fences, reads `skills/build-and-check/playbooks/<name>.md`
   from the payload, and prints the seven keys — `Test`, `Lint`, `Typecheck`, `Gates`,
   `Mutation`, `Floor`, `Record` — with any column-0 line of the same key in AGENTS.md
   overriding the playbook and marked `(AGENTS.md)`. Read-only.
2. A named playbook the payload does not have: exit 1, naming the ones it has. No AGENTS.md,
   or no `Playbook:` line: exit 0, saying so. Outside a git repository, or given an
   argument: exit 1.
3. Four playbooks ship — go, typescript-pnpm, rust, python — each with the seven keys, and
   this repository names `Playbook: go`.
4. `libretto init`, after its artifacts, prints `Playbook: <name>` to add to AGENTS.md for
   the language it detects by marker file, when AGENTS.md has no `Playbook:` line; it writes
   nothing more.

## Scope boundaries

**In:** `cmd/libretto/playbook.go`, `playbook_test.go`, `init.go`, `init_test.go`, dispatch,
usage.
**Out:** running the commands; writing AGENTS.md.

## Constraints

- stdlib only; `init` still needs no payload.

## Prior decisions

- **`init` suggests, never writes, the playbook** (assumed, 2026-12-17): its contract is four
  artifacts and nothing else. Detection: `go.mod` → go, `pnpm-lock.yaml` → typescript-pnpm,
  `Cargo.toml` → rust, `pyproject.toml`/`requirements.txt`/`setup.py` → python, first match
  in that order.

## Task breakdown

- `libretto playbook`; `init`'s suggestion

## Verification criteria

- **When AGENTS.md names a playbook the payload has, `libretto playbook` shall print all
  seven keys, each AGENTS.md override in place of the playbook's value and marked
  `(AGENTS.md)`; a key inside a fence or indented shall not override.**
  Proof: cmd/libretto/playbook_test.go TestPlaybookMergesAgentsOverrides
- **If AGENTS.md names a playbook the payload does not have, then `libretto playbook` shall
  exit 1 naming the playbooks it has.**
  Proof: cmd/libretto/playbook_test.go TestPlaybookRefusesAMissingOne
- **If there is no AGENTS.md or no `Playbook:` line, then `libretto playbook` shall say so
  and exit 0.**
  Proof: cmd/libretto/playbook_test.go TestPlaybookWithoutALine
- **If `libretto playbook` runs outside a git repository or is given an argument, then it
  shall exit 1 saying which.**
  Proof: cmd/libretto/playbook_test.go TestPlaybookRefusesOutsideARepoAndArguments
- **When a key appears twice at column 0, the first shall win.**
  Proof: cmd/libretto/playbook_test.go TestPlaybookFirstKeyWins
- **Each shipped playbook shall define all seven keys at column 0, and go,
  typescript-pnpm, rust and python shall ship.**
  Proof: cmd/libretto/playbook_test.go TestShippedPlaybooksDefineEveryKey
- **This repository's AGENTS.md shall name `Playbook: go`, overriding Test, Gates and
  Mutation with its make targets.**
  Proof: cmd/libretto/playbook_test.go TestRepoPlaybookResolves
- **When `init` finds a language marker and AGENTS.md names no playbook, it shall print the
  `Playbook:` line for that language, naming a playbook the payload ships; with a `Playbook:`
  line present it shall print none.**
  Proof: cmd/libretto/init_test.go TestInitSuggestsAPlaybook
