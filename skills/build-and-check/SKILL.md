---
name: build-and-check
description: "Trigger: a checklist exists and a task is ready to implement; writing code for a spec; deciding how much to test; choosing a branch or a worktree. Phase 6 of the flow. Writes the code and leaves proportionate proof behind."
license: MIT
metadata:
  author: pausf
  version: "1.7"
---

## What this does

Phase 6 of the Libretto flow: implement one box from the change's checklist and leave
behind the proof that it works.

**The checklist and the contract are in either layout.** A change document `proposal.md`
holds both — the contract's level-2 pillars, `## Approach`, and the boxes under
`## Checklist` — with any `spec-<capability>.md` beside it. A change begun in the old
layout keeps them in its spec delta, `plan.md` and `tasks.md`. The old names are read until
nothing in flight still uses them.

**Delegate the parts that are already solved:**

- `skills/test-driven-development/` — the red-green-refactor discipline, and watching
  the test fail before making it pass
- `skills/using-git-worktrees/` — creating isolation, detecting whether you are
  already in it, and the per-language project setup a fresh checkout needs
- `skills/systematic-debugging/` — when a test fails for a reason you did not expect,
  or the task is a bug: root cause first, no fix before it is found

All three ship with this repository; see `THIRD-PARTY.md`.

**One thing `test-driven-development` says that this flow overrides.** Its
`writing-good-tests.md` cites `superpowers:writing-skills` for the prose-versus-behaviour
distinction. **The payload does not ship it and neither does anything else on a machine
that installed only this**, so the citation resolves to nothing. Read the sentence it
supports and ignore the name: a test asserts behaviour an agent can fail, never prose a
human reads. The vendored copy is left byte-comparable with upstream on purpose —
`THIRD-PARTY.md` says where a divergence lives, and it is here.

**And one that `systematic-debugging` says.** Its phase 4 sends you to
`superpowers:verification-before-completion` before claiming the fix works. Not shipped
either: `evidence` is this flow's answer to it — re-run the failing check and read its
output before saying fixed. The same phase cites `superpowers:test-driven-development`:
load `test-driven-development`, which ships with this flow.

`skills/evidence/` governs everything here. Read it first.

What follows is only what those do not decide: where the work lands, how much to
test, and whether to isolate at all.

## Step 0 — Ensure the branch, before the first write

**Before editing a single file, look at the branch.** If it is the base branch,
create one now.

Often it already exists: phase 1 branches when it writes a proposal, because that file
has to be committed too. Then this step confirms and moves on. **Ensure, not create** —
a step that assumes it is first will make a second branch and split one change across
two.

```
git branch --show-current
git checkout -b <type>/<description> <base>
```

**And the change folder is committed before anything else touches it.** Phase 1 commits
`proposal.md`; if this phase finds `.agents/changes/<change>/` untracked, commit it now,
before the first edit to code. A folder HEAD has never seen is one `rm` away from gone with
nothing to recover it from — that happened, and only `libretto land` noticed, at the very
end. `libretto guard`, where installed, refuses that `rm`.

Not before the first commit — before the first **write**. The two look
interchangeable and are not: `git checkout -b` carries uncommitted work along, so
editing on the base branch and branching at commit time appears to work, and keeps
appearing to work until the base has moved or a file it changed is one of yours.
Then the branch cannot be created without a stash, a merge or a loss, and the choice
arrives at the worst moment — after the work, with the diff already in hand.

`record-work` checks the same invariant before committing. That is a backstop on a
cheap question, **not** the place the decision belongs: by phase 8 the work already
exists, and a check that can only say "too late" is not a check.

## The project's commands

Test, lint, typecheck, the gates in order, mutation with its floor, and how to record: a
project names them once, with a `Playbook: <name>` line in its `AGENTS.md`. The playbook is
`playbooks/<name>.md` beside this file — `go`, `typescript-pnpm`, `rust`, `python` — seven
`Key: value` lines; a column-0 line of the same key in `AGENTS.md` overrides it, and
`libretto playbook` prints the merged list where the binary is on PATH. Angle brackets in a
value are filled with what the change touched. A project with no `Playbook:` line keeps its
commands in `AGENTS.md`, read as before.

## Before a file outside `Touches:`

Before changing a file that the `Touches:` line at the top of `proposal.md` does not cover, add it to the line,
and say why in one entry of the `## Decision log`: `- Q: why <file>? → A: <reason>`. It is
never a reason to stop, and the line is never edited afterwards to hide what was done.
`skills/write-plan/` says what needs no entry. A change with no such line has none to widen.

## How much to check

Proportionate. The smallest thing that fails when the logic fails — not a suite per
function:

| The change | The check |
|---|---|
| a branch, a loop, a parser, money, security, a trust boundary | one runnable check, minimum |
| behaviour a user depends on | end-to-end, once |
| a fix for something that broke before | a regression test, always |
| a one-line change with no logic in it | none |

That last row is not laziness. A test for a change with no logic in it tests the
language, fails only when something unrelated moves, and gets deleted by whoever is
annoyed by it first.

**And a green suite is not yet a suite that would go red.** For a change that touches
logic — code the project's mutation tool can mutate; a script or a Makefile it cannot read
is proven by its tests alone — run the project's mutation command on the files the change
touches only, never the whole tree. The playbook's `Mutation:` and `Floor:` declare it —
or the project's `AGENTS.md`, beside the test command: the floor is a score, killed over
killed plus survived. Every
surviving mutant is either killed by a better test or justified in one line on the closing
line of the box that ran it, beside the score — an equivalent mutant, a log string;
its format is the example in `skills/write-tasks/`. A score
under the floor leaves the box open. Skip it
for docs, config, prose and the trivial lane; in a project that declares no mutation
command, say so in one line and propose adding one, with the floor its first run measures.

**And one check no table row covers: if judging the change means looking at it,
render it and look — before the review seam.** A palette, a layout, a panel row, an
image all qualify; a flag whose output is read, not looked at, does not. Use the
project's own render path — a preview command, a test's output, an existing script —
and put what was rendered and what was seen in the evidence. Where the change is
about colour, measure the contrast rather than eyeballing it. This is a rule inside
this phase, not a stop: the builder looks, and the report carries what was looked at.
The reviewer in the seam reads specs, diffs and test output — never pixels — so a
render nobody looked at here is a render nobody looks at anywhere. The palette that
satisfied its spec at 1.4:1 contrast is why this line exists.

**And record it, because the request will not go out without a video.**
`skills/create-pull-request/` requires a functional video of the change working and a terminal
video of its proofs and gates. Phase 6 makes them, while the app is still running. Use
the project's own recording recipe — its run skill, `CLAUDE.md` or `AGENTS.md` says how
to screen-record its app: CDP `Page.startScreencast` frames into ffmpeg for Electron or
a web page, `adb shell screenrecord` for Android, `libretto proof record` for a CLI or
TUI. Where the project has none, add one to the file its agents read, in the same
change — the next change needs it too. Record into a temporary directory, never inside
the repository: `libretto proof host` deletes what it uploads.

**Keep the user map true.** `.agents/user-map.md` lists every screen or command a user can
reach, how to get there and what is on it. A change a user can see updates its rows in the
same commit; a project without one gets it from `libretto init`, or by hand in the same
shape.

**Proportion is about how many, never about how honest.** A test that exists is never
weakened, skipped, deleted or wrapped in a false condition to get a green run. When
one fails: fix the cause, or stop and say why. Those are the only two moves.

This is `ponytail`'s rule — it ships with this flow — that non-trivial logic leaves
one runnable check behind and trivial one-liners leave none.

## Isolate only when isolation is cheap

A worktree is worth it when several tasks run at once and would collide.

It is not always cheap. Unversioned `.env` files, `node_modules`, vendored
dependencies, generated artifacts and local databases all have to exist again before
the new tree can build. `using-git-worktrees` handles the setup — the decision of
whether to pay for it is here.

The test: **can this project build from a clean checkout without a manual step?** If
yes, a worktree is nearly free. If no, the honest options are a branch in place, or
reproducing the setup deliberately and saying how long it took.

One task at a time on one machine does not need a worktree at all.

### Inside Orca, the worktree is Orca's

Orca's sidebar shows the worktrees Orca made; one made with `git worktree add` inside the
checkout did not show there, with the repository's non-Orca worktree visibility on
(observed 2026-12-18). So once the worktree is decided, ask Orca first:

1. Resolve its executable: `$ORCA_CLI_COMMAND` when set, else `orca-ide` on Linux, else `orca`.
   Never bare `orca` on Linux — there it is the GNOME screen reader, and it starts talking.
2. Run `<orca> worktree current --json`. `"ok": true` means the repository sits in an Orca
   workspace. A missing command, a non-zero exit, `"ok": false` —
   anything else, and `using-git-worktrees` runs as written, its own fallback included.
3. When it is `"ok": true`, the native tool for Step 1a is `<orca> worktree create`:

   ```
   <orca> worktree create --name <task> --parent-worktree active --base-branch "$(git branch --show-current)" --json
   ```

   Then work in the worktree path its JSON result returns — read it there, never guess it.
   `--base-branch` is the change branch because step 0 committed the change folder there;
   Orca's default base does not have it. The branch Orca makes from `--name` rejoins the
   change like any per-task branch — *Commit as you go*. No `--agent` (this session does
   the work) and no `--activate` (Orca's window is not pulled over the user's).

Step 0's "already in a linked worktree" exit does not apply here; its consent question does.
Inside Orca an isolated task is a child of the current workspace, so being in one is no
reason to skip it — but whether to isolate is still the user's.

If `create` fails, stop and report its error. Never fall back to `git worktree add`: Orca
was there, and the fallback would make the invisible worktree this section exists to avoid.
`using-git-worktrees` itself is vendored and stays untouched — `THIRD-PARTY.md` puts the
divergence here.

## Commit as you go

The branch already exists — step 0. What is left is how many, and when.

A branch per parent task, or per subtask when subtasks are genuinely independent.
Independent branches get chained — `chained-pr` if it is installed — never eight of
them racing at the trunk.

**Commit before verifying, not after.** A gate proves something about the tree it ran
against; if the tree was dirty, it proved nothing about what was recorded.
Work-in-progress commits are cheap and squash later. Verifying uncommitted work and
then committing it is a claim about code nobody tested.

After a rebase or a conflict resolution the tree is new, and everything that was
green before it is unproven again.

## Closing a task

A task is done when the criterion its box named is met, and the run that proves it was
watched. Then the box gets marked — by the session, per `skills/write-tasks/`.

Two failed gates on one task: stop the task. Not a third attempt. Report what
failed, what was tried, and what is still unknown.

## Output

Per task, one line: what it was, its evidence, and whether it is closed or stopped.

Anything deliberately left out is named here with the condition that would bring it
back, so it reaches the phase 7 report instead of the reader's surprise.
