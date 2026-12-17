# enforce-checks

Tracker: none
Targets: cli
Durable decisions: the ones under Prior decisions below, in cli and payload

## The ask, verbatim

> todo lo que ha puesto, qué es lo que nos falta en nuestro código, que lo haga como dice esta Laurent Tan.

> Vale, pues sí, desarrolla todo, tanto en libreto como en atril. Implementa esto de los WAS, de las correcciones.

> Diría que cuando se suba el vídeo a la MR y todo, que se borre

(Pau, 2026-12-17, after a talk by Lauren, SpaceX AI. Relayed by the coordinating session
as five gaps: 1 «prohibit, don't instruct» — ship Claude Code hooks; 2 «every correction
becomes an automatic check»; 3 today's failure first — an agent deleted an uncommitted
change folder and only `libretto land` noticed at the very end, «no change folder named X
in HEAD»; 4 «a map of the app from the user's view»; 5 «clean garden» and «don't automate
a garbage loop», only if something small and concrete falls out. The third quote was
relayed as: once `libretto proof host` has uploaded every file, it deletes the local files
it hosted; `--keep` opts out; a failed upload deletes nothing and names the file.)

## Reading

Rules the payload states in prose — no request without a `## Demo` video, commit the
change folder before you touch it — become refusals the agent cannot talk past: a
`libretto guard` PreToolUse hook for Claude Code, installed into `settings.json` on
request. The lessons ledger stops ending in prose: a lesson resolved as anything but a
one-off names the check that now enforces it, and `libretto lessons --check` reports the
ones that do not as debt. Projects get a user map, scaffolded by `init` and kept by the
flow. `proof host` cleans up after itself. Not a bug report against built behaviour — new
enforcement. Atril's copy of the payload is synced by Atril's own change.

## Decision log

### Session 2026-12-17
- Q: does the hook install as part of `libretto install`, or as its own command? → A: its own command, `libretto guard install` / `guard uninstall` — `install` stays a symlinker and never writes `settings.json` behind the user's back (assumed — if wrong, `install` calls the same merge for the claude target)
- Q: the repo's STATE.md lists `settings.json` as out of scope by decision — reverse it? → A: yes, narrowly: one hook group the tool can identify and remove, merged, never a rewrite of anything else. Pau asked for hooks installed by the CLI (relayed, 2026-12-17) (assumed — if Pau did not mean that, the two `guard install|uninstall` commands go and the guard stays a documented snippet)
- Q: when the guard cannot tell — malformed hook input, no forge CLI, forge call fails — block or allow? → A: allow. A broken guard that blocks every Bash call stops all work; the rule still stands in forge.md (assumed)
- Q: how does `git push` learn whether a request is open? → A: `gh pr view --json state,body` / `glab mr view --output json` on the current branch, forge from `git remote get-url origin` (assumed)
- Q: which removals does the change-folder guard refuse? → A: `rm` and `git rm` whose path is `.agents/changes/<c>`, its `proposal.md`, or an ancestor of it (`.agents/changes`, `.agents`), while `<c>` has no tree in HEAD (assumed — `mv` and variable paths are not seen; ceiling named below)
- Q: which ledger entries are debt? → A: entries dated 2026-12-17 or later, resolved as anything but one-off, with no `Check:` line. Older entries are counted as legacy and never fail — the same grandfathering EARS got (assumed)
- Q: does a check flag a user-visible change whose user map was not touched? → A: no — "user-visible" is not decidable from paths without per-project configuration, and a guess would be noise; the skills carry it as prose (assumed)
- Q: clean garden / garbage loop? → A: nothing small and concrete fell out; listed as not done (assumed)
- Q: the fork — a Go subcommand on the existing binary, a shell script shipped in the payload, or a Claude Code plugin with `hooks/hooks.json`? → A: a Go subcommand, `libretto guard`; the binary is already what the payload asks for by name, and Go tests can drive it with fake forges (assumed — rejected: a script needs `jq` and a shell lexer in bash; a plugin is the queued `package-payload-as-claude-plugin` change and would couple this to it)
- Q: after hosting, delete the local videos? → A: «cuando se suba el vídeo a la MR y todo, que se borre» — delete every hosted file once all uploads succeeded; `--keep` opts out; any failure deletes nothing and names the file (Pau, relayed)

### Session 2026-12-17 · acting on the cold read
- Q: `proof host` deleting its files breaks `TestProofHostLeavesTheTreeAlone`, which hosts an untracked file inside the repo — which gives? → A: the test hosts a file recorded outside the repository, as the payload now requires; its assertion (status, HEAD, branches unchanged) stays whole (assumed)
- Q: `init`'s "three artifacts are the whole contract" — amend? → A: four: the user map joins them; the "nothing else" decision and the two init tests move to four (assumed)
- Q: which description flags belong to which program? → A: gh: `--body`/`-b`/`--body-file`/`-F`; glab: `--description`/`-d`. Never `-d` for gh, where it is `--draft` (from the cold read)
- Q: retro says "append `Resolved:` lines, change nothing else" — and `Check:`? → A: retro appends `Resolved:` and `Check:` lines, nothing else (assumed)
- Q: a flow defect's check lives in the payload repository — debt in the project ledger? → A: no: a `Resolved:` reading `flow defect` is exempt, like `one-off`; its check is the payload repository's (assumed)
- Q: lessons with no ledger, root, payload, exit code? → A: no ledger → one line, exit 0; reads `<repo root>/.agents/lessons.md`; needs no payload; plain `lessons` exits 0 whatever it finds, `--check` exits 1 on debt or an unresolved `Check:` (assumed)

## Outcomes

1. `libretto guard`, given Claude Code's PreToolUse JSON on stdin, exits 2 with a message
   naming `libretto proof record` and `libretto proof host` when a Bash command would:
   open a request (`gh pr create`, `glab mr create`) whose description has no `## Demo`
   section linking a `.gif`/`.mp4`/`.mov`/`.webm`; replace a request's description
   (`gh pr edit --body…`, `glab mr update --description…`) with one that has none; or
   `git push` the current branch while its open request's description has none.
2. `libretto guard` exits 2 when a Bash `rm` or `git rm` would remove an uncommitted change
   folder, telling the agent to commit it first. Anything else exits 0, silently.
3. `libretto guard install` merges one PreToolUse group (matcher `Bash`, command
   `libretto guard`) into the destination's `settings.json` — `~/.claude` or, with
   `--project`, `<cwd>/.claude` — keeping every other key, hook and their order; a second
   run changes nothing. `libretto guard uninstall` removes that group and nothing else.
4. `libretto lessons` counts the ledger's entries — open, one-off, checked, debt, legacy —
   and names each debt; `--check` exits 1 when there is debt or a `Check:` that does not
   resolve.
5. `libretto init` also creates `.agents/user-map.md` — a heading, one paragraph saying
   what it is for and who keeps it, and an empty table `| Where | How to get there | What
   is on it |` — so its artifacts are four, and "nothing else" holds over the four.
6. `libretto proof host` deletes the files it hosted once every one is hosted and the
   markdown printed; `--keep` keeps them; a failure deletes nothing and names the file.
7. The payload says it: retro lands a check per lesson; forge.md names the guard and the
   cleanup; build-and-check records videos outside the repo and keeps the user map;
   write-spec reads the map — see `spec-payload.md`.
8. This repository's own ledger records today's failure, resolved by a `Check:` naming the
   guard's test, and carries its own user map.

## Scope boundaries

**In:** `cmd/libretto/guard.go`, `lessons.go`, `init.go`, `proof.go` and their tests;
usage; the cli and payload specs; `AGENTS.md` and `docs/STATE.md` where they name commands
or the `settings.json` decision; the payload prose in `spec-payload.md`;
`.agents/lessons.md` and `.agents/user-map.md` here.

**Out, named:**
- installing the hook from `libretto install` or the panel
- hooks for Codex or OpenCode — Claude Code only
- a check that a user-visible change touched the user map (why: Decision log)
- `mv` of a change folder, paths held in shell variables, `cd x && rm …` relative to `x`
- `git push` naming a branch other than the current one
- a seventh gate: `lessons --check` is not added to the six
- clean garden, garbage loop — nothing concrete; not done
- Atril's bundled payload copy (`mr-cockpit/resources/libretto`) — Atril's change
- writing Pau's real `~/.claude/settings.json`: the hand-off gives the command

## Constraints

- Go stdlib only; no new dependency.
- The guard runs before every Bash call: no payload lookup, no release notice, no
  network except the one forge read on `git push`.
- Tests never touch the network or a real forge: fake `gh`/`glab` on `PATH`, real `git` in
  `t.TempDir()`, `CLAUDE_HOME` in a temp dir.
- Claude Code's contract (code.claude.com/docs/en/hooks, read 2026-12-17): stdin carries
  `tool_name`, `tool_input.command`, `cwd`; exit 2 blocks and stderr reaches the agent;
  exit 0 is no decision.

## Prior decisions

- **The guard is opt-in, installed by its own command** (assumed, 2026-12-17 — Decision log).
- **`settings.json` is written, narrowly** (Pau's ask, relayed 2026-12-17; reverses the
  STATE.md out-of-scope line for one owned hook group). The merge keeps key order and
  every foreign entry; it identifies its own group by a command ending `libretto guard`;
  it refuses a file that is not a JSON object and leaves it untouched.
- **The guard fails open** (assumed). Ceiling: a determined agent can still `bash -c`
  through a variable or call the forge API directly; the guard stops the ordinary path,
  and forge.md still states the rule.
- **Demo detection**: a level-2 heading `## Demo`, then — before the next level-1 or
  level-2 heading — a link `](…)` or a bare `http(s)://` URL ending in
  `.gif`/`.mp4`/`.mov`/`.webm`, optionally with a query.
- **Lesson debt is dated** (assumed): only entries on or after 2026-12-17 can be debt.
- **`proof host` deletes what it hosted** (Pau, relayed 2026-12-17): all or nothing, after
  the last markdown line is printed; `--keep` opts out.

## Task breakdown

- guard: hook input, a small shell lexer (quotes, separators, heredocs), the forge rules
- guard: the change-folder rule
- guard install/uninstall: ordered JSON merge
- lessons report and `--check`
- init scaffolds the user map
- proof host cleanup and `--keep`
- payload prose and its wiring rows (spec-payload.md)
- this repo's ledger entry, user map, AGENTS.md/STATE.md

## Verification criteria

- **When `gh pr create` or `glab mr create` carries a description with no `## Demo` video
  link — in any flag order, through gh's `--body`, `--body=`, `-b`, `--body-file`, `-F`
  or glab's `--description`, `-d`, or none at all — `libretto guard` shall exit 2 and its stderr
  shall name `libretto proof record` and `libretto proof host`.**
  Proof: cmd/libretto/guard_test.go TestGuardBlocksRequestWithoutDemo
- **When the description carries a `## Demo` section linking a video — inline, from a
  body file, or from a heredoc on `--body-file -` — `libretto guard` shall exit 0.**
  Proof: cmd/libretto/guard_test.go TestGuardAllowsRequestWithDemo
- **When `gh pr edit` or `glab mr update` sets a description without a Demo video,
  `libretto guard` shall exit 2; when it sets none, it shall exit 0.**
  Proof: cmd/libretto/guard_test.go TestGuardBlocksEditDroppingDemo
- **When `git push` runs on a branch whose open request's description has no Demo video,
  `libretto guard` shall exit 2; with a Demo, with no open request, or with the forge CLI
  failing, it shall exit 0.**
  Proof: cmd/libretto/guard_test.go TestGuardChecksOpenRequestOnPush
- **If `rm` or `git rm` would remove `.agents/changes/<c>`, its `proposal.md` or an
  ancestor while `<c>` has no tree in HEAD, then `libretto guard` shall exit 2 naming the
  commit to make; once `<c>` is in HEAD it shall exit 0.**
  Proof: cmd/libretto/guard_test.go TestGuardRefusesRemovingUncommittedChange
- **If the hook input is malformed, names another tool, or carries an unrelated command,
  then `libretto guard` shall exit 0 and print nothing.**
  Proof: cmd/libretto/guard_test.go TestGuardIgnoresEverythingElse
- **`libretto guard` shall answer without locating the payload.**
  Proof: cmd/libretto/guard_test.go TestGuardNeedsNoPayload
- **When `libretto guard install` runs, it shall add one Bash PreToolUse group running
  `libretto guard` to the destination's `settings.json`, keeping every other key, hook
  and their order; a second run shall change no byte; `guard uninstall` shall remove that
  group alone.**
  Proof: cmd/libretto/guard_test.go TestGuardInstallMergesAndUninstallReverts
- **If `settings.json` is not a JSON object, then `libretto guard install` shall fail and
  leave the file unchanged.**
  Proof: cmd/libretto/guard_test.go TestGuardInstallRefusesInvalidSettings
- **When a ledger entry dated 2026-12-17 or later is resolved as anything but one-off or
  flow defect and carries no `Check:` line, `libretto lessons` shall name it as debt and `--check` shall
  exit 1; older ones shall count as legacy and never fail.**
  Proof: cmd/libretto/lessons_test.go TestLessonsFlagsProseOnlyAsDebt
- **If a `Check:` line names a file that does not exist, or a test name that file does
  not contain, then `libretto lessons --check` shall exit 1 naming it.**
  Proof: cmd/libretto/lessons_test.go TestLessonsCheckMustResolve
- **This repository's ledger shall carry today's failure resolved with a `Check:`, and
  `libretto lessons --check` shall pass on it.**
  Proof: cmd/libretto/lessons_test.go TestRepoLedgerHasNoDebt
- **If `.agents/lessons.md` does not exist, then `libretto lessons --check` shall say so
  and exit 0.**
  Proof: cmd/libretto/lessons_test.go TestLessonsWithoutLedger
- **When `libretto init` runs, it shall create `.agents/user-map.md` unless one exists.**
  Proof: cmd/libretto/init_test.go TestInitScaffoldsUserMap
- **When `libretto proof host` has hosted every file, it shall delete each local file it
  hosted; with `--keep` it shall delete none.**
  Proof: cmd/libretto/proof_test.go TestProofHostDeletesWhatItHosted
- **If any upload fails, then `libretto proof host` shall delete no file and its error
  shall name the file that failed.**
  Proof: cmd/libretto/proof_test.go TestProofHostKeepsEverythingOnFailure

## Approach

### Summary

Three small Go files on the existing binary — `guard.go` (the hook and its install),
`lessons.go` (the ledger report) — plus edits to `init.go` and `proof.go`, and prose in
five skills. The guard is a pure function from hook JSON to an exit code and a message,
with two side reads: the forge CLI on `git push`, and `git cat-file` on a removal.

### Technical context

Go 1.26, stdlib only. `cmd/libretto` is one `main` package; tests use real `git` in
`t.TempDir()` (`landInit`, `gitLand`, `writeLand` in `land_test.go`) and fake tools on
`PATH` (`proofEnv`, `fakeTool` in `proof_test.go`). Gates: the six in `AGENTS.md`.
Blast radius: `cmd/libretto/{guard,lessons,init,proof,main,root}.go` and tests, five
skills, `scripts/check-payload`, two specs, `AGENTS.md`, `docs/STATE.md`,
`.agents/lessons.md`, `.agents/user-map.md`.

### The approach

**Dispatch.** `guard` (without `install`/`uninstall`) is answered in `run` next to
`version`/`help`, before `payloadRoot`, and exits through `os.Exit(2)` when it blocks —
`main` maps every other error to 1. `guard install|uninstall` go through the normal path
with the target resolved from the scope flags; anything but the Claude target is refused.

**Lexer.** One pass over the command string producing segments of words: single quotes
literal; double quotes with `\` escapes, `$(...)` kept raw; backslash escapes; `;`, `&`,
`|`, newline end a segment; `<<`/`<<-` with a (possibly quoted) delimiter collects the
following lines up to the delimiter as that segment's stdin. Leading `VAR=x` words and
`env`/`command` are dropped; the program is compared by base name.

**Rules**, per segment:
- `gh pr create` / `glab mr create`: body from `--body`/`-b`/`--body=`, `--body-file`/
  `-F`/`--body-file=` (file read relative to `cwd`; `-` means the segment's heredoc),
  `--description`/`-d`/`--description=`. No body → no Demo → block.
- `gh pr edit` / `glab mr update`: the same flags; absent → allow.
- `git push`: `git remote get-url origin` in `cwd` picks gh or glab; `gh pr view --json
  state,body` (state `OPEN`) or `glab mr view --output json` (state `opened`,
  `description`). Any error → allow.
- `rm` / `git rm`: each non-flag argument, made absolute against `cwd`, relative to
  `git rev-parse --show-toplevel`; for every `.agents/changes/<c>` directory on disk that
  the path equals, contains, or whose `proposal.md` it is, `git cat-file -e HEAD:<dir>`
  failing blocks with `git add <dir> && git commit`.

**Install.** Read `settings.json` (missing → `{}`), decode the top level as an ordered
list of key/raw pairs with `json.Decoder.Token`, the same for `hooks`; the `PreToolUse`
array is a `[]json.RawMessage`. Ours is the group whose hooks carry a command matching
`(^|/)libretto(-automata)? guard$`. Install appends `{"matcher":"Bash","hooks":[{"type":
"command","command":"libretto guard"}]}` when absent; uninstall drops it (and an emptied
`PreToolUse`/`hooks`). Reassembled, then `json.Indent` with two spaces, written through a
temp file and rename. Nothing changed → nothing written.

**Lessons.** Split on `## ` headers matching the evidence contract; per entry read
`Resolved:` and `Check: <path> [<Test>]`. Status: open / one-off (Resolved contains
`one-off`) / checked / debt (resolved, no Check, date ≥ 2026-12-17) / legacy. `Check:`
resolves when the path exists under the repo root and, if a second word is given, the file
contains it.

**proof host.** Strip `--keep`; after the forge function returns nil, `os.Remove` each
file. Per-file upload errors are wrapped with the file name; on any error nothing is
removed.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| a bash hook script in the payload | needs `jq` and a shell lexer in bash, and its tests would be bash too |
| a Claude Code plugin's `hooks/hooks.json` | that is the queued `package-payload-as-claude-plugin`; coupling would block this on it |
| `permissionDecision: "deny"` JSON on stdout | exit 2 with stderr is routed the same way and is simpler to test |
| re-marshalling `settings.json` through `map[string]any` | reorders every key of a file other tools also write |
| `lessons --check` as a seventh gate | the count "six" is written in ten places; it runs inside retro and record-work instead |
| a check that the user map moved with user-visible code | no mechanical definition of user-visible |

### Risks

| Risk | Caught by |
|---|---|
| the lexer misreads a command and blocks ordinary work | fail-open on anything unrecognised; `TestGuardIgnoresEverythingElse` |
| the merge loses a foreign hook | `TestGuardInstallMergesAndUninstallReverts` compares the foreign entries byte for byte |
| `guard` slows every Bash call | no payload lookup; network only on `git push` |
| the hook command is not on PATH for Claude Code | `guard install` warns when `libretto` does not resolve on PATH |
| `proof host` deletes a file whose upload failed | `TestProofHostKeepsEverythingOnFailure` |

### Validation and rollback

New tests listed under Verification criteria; each guard block test also asserts the
allowed twin, so a guard that blocks everything fails. `TestGuardChecksOpenRequestOnPush`
must be seen red with the fake forge returning a Demo-less body. Rollback: one revert;
`libretto guard uninstall` removes the hook group.

### Complexity deliberately kept

The order-preserving JSON merge (~50 lines) instead of a map round trip: `settings.json`
belongs to the user and to other tools, and reordering it is a diff they did not ask for.
The heredoc handling in the lexer: `gh pr create --body-file - <<EOF` is how agents write
long descriptions.

## Checklist

- [x] `libretto guard` hook: lexer, request/edit/push rules, change-folder rule, dispatch before the payload · Closes: TestGuardBlocksRequestWithoutDemo, TestGuardAllowsRequestWithDemo, TestGuardBlocksEditDroppingDemo, TestGuardChecksOpenRequestOnPush, TestGuardRefusesRemovingUncommittedChange, TestGuardIgnoresEverythingElse, TestGuardNeedsNoPayload
- [x] `libretto guard install|uninstall`, ordered merge into settings.json · waits on box 1 · Closes: TestGuardInstallMergesAndUninstallReverts, TestGuardInstallRefusesInvalidSettings
- [ ] `libretto lessons [--check]`, this repo's ledger entry for today's failure · waits on box 1 · Closes: TestLessonsFlagsProseOnlyAsDebt, TestLessonsCheckMustResolve, TestRepoLedgerHasNoDebt
- [ ] `libretto init` scaffolds `.agents/user-map.md`; this repo's own user map · Closes: TestInitScaffoldsUserMap
- [ ] `proof host` deletes what it hosted, `--keep` · Closes: TestProofHostDeletesWhatItHosted, TestProofHostKeepsEverythingOnFailure
- [ ] payload prose and check-payload rows (spec-payload.md) · waits on boxes 1–5 · Closes: every row of spec-payload.md
- [ ] usage, AGENTS.md, STATE.md; land the deltas onto cli and payload · waits on boxes 1–6
