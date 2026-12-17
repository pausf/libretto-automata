# playbooks

Tracker: none
Targets: payload
Durable decisions: the ones under Prior decisions below, in payload and cli

## The ask, verbatim

> haz esto

(Pau, 2026-12-17, over a table from a talk on testing with agents. The row: «Un "playbook"
por lenguaje que define el comando de test, de mutation y de lint — 🟡 Libretto lo deja en el
AGENTS.md de cada repo, sin un perfil reutilizable». Relayed by the coordinating session as:
reusable per-language profiles — Go, TypeScript/node-pnpm, Rust, Python first — defining the
test, lint, typecheck, mutation and proof-record commands and the gate order; a project's
AGENTS.md picks one with a single line (`Playbook: typescript-pnpm`) and overrides only what
differs; `libretto init` offers or detects one; build-and-check, review-work and record-work
read commands from the selected playbook instead of each AGENTS.md repeating them; Libretto
itself uses the Go playbook (make test / make mutate); a CLI check that the named playbook
exists.)

## Reading

Every project restates the same Go or pnpm commands in its AGENTS.md, and the skills say
"the project's test command" without saying where to look. A playbook is the shared default
per language, shipped beside `build-and-check`; the project names it in one line and keeps
only its differences. New capability, not a bug.

## Decision log

### Session 2026-12-17
- Q: the format? → A: a markdown file per playbook, `skills/build-and-check/playbooks/<name>.md`,
  opening with seven `Key: value` lines at column 0 — `Test`, `Lint`, `Typecheck`, `Gates`
  (the ordered chain: the gate order), `Mutation`, `Floor`, `Record` — then prose notes. Keys
  are machine-read; the notes are for the agent (assumed)
- Q: where do they ship? → A: inside `build-and-check`, because a tool a skill needs ships
  inside the skill and the payload links whole skill directories (assumed)
- Q: how does a project pick and override? → A: one column-0 line `Playbook: <name>` in its
  AGENTS.md, outside fences; any of the seven keys at column 0 outside fences in the same
  file overrides the playbook's value. Nothing else in AGENTS.md is read (assumed)
- Q: which tools per language? → A: Go: go test, gofmt + vet, go build, gremlins v0.9.2,
  floor 80. typescript-pnpm: pnpm test / lint, tsc --noEmit, StrykerJS `--mutate` with
  `thresholds.break`, floor 60. Rust: cargo test, fmt --check + clippy, cargo check,
  cargo-mutants `--in-diff`, floor 100 (it has no score floor; any miss exits 2). Python:
  pytest, ruff, mypy, mutmut 3 with a module pattern, floor 80 (counted by hand) (assumed —
  read from each tool's docs, 2026-12-17; none was run here)
- Q: what does the CLI do? → A: `libretto playbook` reads the project's AGENTS.md, resolves
  the named playbook in the payload, and prints the seven merged values, marking which came
  from AGENTS.md; a named playbook the payload does not have exits 1 naming the ones it has;
  no AGENTS.md or no `Playbook:` line exits 0 saying so (assumed)
- Q: does `libretto init` write AGENTS.md? → A: no — its contract is four artifacts and
  nothing else. It detects the language — `go.mod` → go, `pnpm-lock.yaml` → typescript-pnpm,
  `Cargo.toml` → rust, `pyproject.toml`/`requirements.txt`/`setup.py` → python — and prints
  the line to add, when AGENTS.md has no `Playbook:` line yet (assumed)
- Q: does Libretto use one? → A: yes: `Playbook: go`, overriding Test (`make test`), Gates
  (`make gates`), Mutation (`make mutate`) and Record (assumed)
- Q: the trial run? → A: one, after the four changes on this branch land (assumed)

### Session 2026-12-17 · acting on the cold read
- Q: what is a `Record:` value? → A: the whole recording command, with `<file>` for the
  output and `<Gates>` standing for the `Gates:` value; where the change touches logic the
  agent chains the filled `Mutation:` after it, as forge.md asks. Libretto's override uses
  `/tmp/libretto`, the build under review, as its recipe already says (from the cold read)
- Q: how do the touched files reach `Mutation:`? → A: angle-bracket placeholders —
  `<package>`, `<touched files, comma-separated>`, `<module>` — are filled by the agent with
  what the change touched; a value with no placeholder (Rust's `--in-diff`) scopes itself
  (from the cold read)
- Q: Rust's floor 100 against "justified in one line"? → A: a justified Rust survivor is
  marked `#[mutants::skip]` with its one-line reason, which takes it out of the count, so 100
  holds. `Floor:` is everywhere the tool's own score — killed over killed plus survived —
  and a justified survivor counts against it unless the tool can exclude it (from the cold
  read)
- Q: which capability owns `playbook_test.go`, and the AGENTS.md criterion? → A: cli, as
  `cmd/libretto/**`; the shipped-playbooks and this-repository criteria move to
  `spec-cli.md`, because the CLI's parser is what they exercise (from the cold read)
- Q: outside a git repository? → A: `libretto playbook` fails, like `lessons`: the AGENTS.md
  it reads is the repository root's (from the cold read)
- Q: are the three check-payload rows "apparatus" needing a seen defect? → A: no: they are
  the payload spec's standing convention for a new skill sentence (one row per sentence),
  not a new kind of check (assumed)

## Outcomes

1. Four playbooks ship in `skills/build-and-check/playbooks/` — `go`, `typescript-pnpm`,
   `rust`, `python` — each with the seven keys and a note on its mutation tool and floor.
2. `build-and-check` reads the project's commands from its playbook, AGENTS.md overriding;
   the mutation paragraph reads `Mutation:` and `Floor:` from there. `review-work` hands the
   reviewer the merged commands; `forge.md`'s terminal video records the `Gates:` chain with
   `Record:`. A project with no `Playbook:` line keeps its commands in AGENTS.md, as today.
3. `libretto playbook` prints the merged commands and fails when the named playbook does not
   exist (see `spec-cli.md`).
4. `libretto init` prints the `Playbook:` line for the language it detects.
5. Libretto's AGENTS.md names `Playbook: go` with its overrides.

## Scope boundaries

**In:** `skills/build-and-check/` (SKILL.md, playbooks/), `skills/review-work/SKILL.md`,
`skills/record-work/forge.md`, `scripts/check-payload`, `cmd/libretto/playbook.go`,
`init.go`, their tests, dispatch, usage, `AGENTS.md`.

**Out, named:**
- running a playbook's commands — the CLI prints, the agent runs
- writing AGENTS.md from `init`
- more languages — four, as asked; a fifth is a file
- per-key validation of a project's override values

## Constraints

- stdlib only. `libretto playbook` reads the payload, so it needs it; `init` does not.
- A skill names `libretto playbook` only "where it is on PATH"; the playbook file is the
  authority.

## Prior decisions

- **A playbook is seven `Key: value` lines in a file inside `build-and-check`, picked by one
  `Playbook:` line and overridden key by key in AGENTS.md** (assumed, 2026-12-17).

## Task breakdown

- the four playbooks and the skills that read them
- `libretto playbook`, the merge and the refusal
- `init`'s suggestion
- Libretto's own AGENTS.md

## Verification criteria

Wiring rows pin sentences; the command's, the shipped playbooks' and this repository's
criteria are in `spec-cli.md`.

- **build-and-check shall read the project's commands from the playbook its AGENTS.md
  names, with AGENTS.md overriding key by key** — the row pins "`Playbook: <name>` line in
  its `AGENTS.md`".
  Proof: scripts/check-payload
- **review-work shall hand the reviewer the merged commands** — the row pins "the
  project's commands".
  Proof: scripts/check-payload
- **forge.md shall record the terminal video with the playbook's `Record:` and `Gates:`**
  — the row pins "`Record:` line".
  Proof: scripts/check-payload

## Approach

### Summary

Four data files and a paragraph in three skills; one read-only Go command that merges a
playbook with AGENTS.md; a detection table in `init` that prints one line.

### Technical context

`payloadRoot()` in `root.go` finds the payload; `needsPayload` gates it. `initCmd` prints
its artifacts. Blast radius: the files under *In*.

### The approach

`playbook.go`: `parseKeys(text) map[string]string` — column-0 `Key: value` lines outside
fences for the seven keys, first wins; `playbookName(agents)` — the column-0 `Playbook:` line
outside fences. `playbookCmd(w, root, projectRoot)` reads `<projectRoot>/AGENTS.md`, reads
`<root>/skills/build-and-check/playbooks/<name>.md`, merges, prints `Key  value` with
`(AGENTS.md)` beside an override. The project root is `git rev-parse --show-toplevel`.
`init.go`: `detectPlaybook(root)` by marker file; printed after the artifacts when AGENTS.md
has no `Playbook:` line.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| YAML or TOML playbooks | a dependency for seven keys, and markdown carries the notes |
| playbooks under `docs/` | not installed; a skill cannot reach them |
| `init` writing AGENTS.md | breaks init's four-artifact contract and writes a file the user owns |

### Risks

| Risk | Caught by |
|---|---|
| an AGENTS.md line at column 0 reads as an override by accident (`Test: …` in prose) | only the seven keys, only at column 0, only outside fences |
| init names a playbook the payload lacks | `TestInitSuggestsAPlaybook` checks each detected name has a file |

### Validation and rollback

Tests seen red before `playbook.go`. Rollback: one revert.

## Checklist

- [x] the Go playbook, `libretto playbook` merging and refusing, Libretto's AGENTS.md naming it · Closes: TestPlaybookMergesAgentsOverrides, TestPlaybookRefusesAMissingOne, TestPlaybookWithoutALine, TestRepoPlaybookResolves
- [x] the typescript-pnpm, rust and python playbooks, and `init` suggesting one by language · waits on box 1 · Closes: TestShippedPlaybooksDefineEveryKey, TestInitSuggestsAPlaybook
  make mutate on the branch's changed Go lines (playbook.go, init.go): 100.00% (13/13), no survivor
- [x] build-and-check, review-work and forge.md read the playbook, with their check-payload rows · waits on box 1 · Closes: the three scripts/check-payload criteria above
- [ ] land the deltas onto payload and cli · waits on boxes 1–3
