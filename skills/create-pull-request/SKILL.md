---
name: create-pull-request
description: "Trigger: opening or updating a pull request or merge request; writing a request description; phase 8's push answered yes; /libretto-pr on any branch. Derives the forge, finds an open request before making one, opens the description with at least four evidences, and reads the request back."
license: MIT
metadata:
  author: pausf
  version: "1.0"
---

## What this does

Open the pull request (GitHub) or merge request (GitLab) for the current branch, or update
the one already open, with a description a reviewer can judge without re-running anything.
Phase 8 invokes it on the push's yes path; `/libretto-pr` runs it on any branch, including
one this flow did not build.

Read `skills/evidence/` first. A request reported as open is a request read back from the
forge, never the output of the command that made it.

**This skill writes the description itself.** No other skill shapes it, before or after:
a description rewritten by a tool that never read the evidence rules is a description
that lost them.

## Which forge, and whether there is one

Derive it. Do not assume, and do not ask what the repository can answer:

```
git remote get-url origin
```

| The URL contains | The tool |
|---|---|
| `github.com` | `gh pr create` |
| `gitlab` | `glab mr create` |

A missing or unauthenticated CLI **stops**, with the install line and nothing else —
the shape `skills/find-work/` already uses for `jira`:

```
brew install gh          # then: gh auth login
brew install glab        # then: glab auth login
```

`gh auth login` and `glab auth login` are interactive. The user runs them
themselves — and **no token ever comes through the conversation.** A credential
pasted to an agent is in the transcript and the logs from that moment on, and
rotating it is the only remedy.

Do not offer a workaround. A hand-built API call with a token found in the
environment is how a stop becomes an exposure, and having the other forge's CLI
installed is not a fallback: `glab` cannot open a request on GitHub.

**Ceiling named:** this is a substring test on one URL. It does not survive a
self-hosted forge on a neutral domain, or Gitea and Forgejo. When that day comes the
answer is an explicit setting read from the repository, not a longer list of guesses.

## Is there a request already

Ask the forge before making anything:

```
gh pr view --json number,url        # GitHub; an error means none is open
glab mr view                        # GitLab
```

**When the branch already has an open request, update its description and
never open a second.** Two requests for one branch split the review and leave one of them stale.

**An existing request's description is updated before pushing to its branch**, so whatever
reads the request on the push — a reviewer, a guard — reads the new description, not the
one the new commits made untrue.

## No request without a proof video

**A request is neither opened nor updated without a video showing the change works.**
Before `gh pr create` / `glab mr create`, and before a push to a branch that already has
an open request, the videos exist on disk and have been watched. A green report is a
claim; a video is the thing the reviewer can see happen without re-running anything.

Two kinds, the functional video first:

| Kind | When | What it shows |
|---|---|---|
| **functional video** | whenever the change has behaviour a user can see — a UI, a CLI's output, an API answer | the real app doing what the spec's criteria say, recorded with the project's own recipe (`skills/build-and-check/`) |
| **terminal video** | always, including a change with no runnable surface | the change's `Proof:` commands and the project's gates going green — and, where the project declares a mutation command and the change touches logic, its run on the touched files with the score — chained in one `bash -c '… && …'` so the first red ends it on screen |

A CLI change gets both: the functional video runs the feature's own commands, the terminal
one the gates. Where the project names a playbook, the terminal video is its `Record:` line
with `<Gates>` filled from `Gates:` — the order the gates run in — and, for logic, the
filled `Mutation:` chained after. A change that is only prose — a skill, a doc — gets the terminal one alone.

`libretto proof record --out <name>.mp4 -- <cmd…>` records a terminal run as mp4 + gif,
and exits non-zero when the recorded command did; `libretto proof host <file…>` uploads
the files without touching the working tree and prints one markdown line per file. Where
the binary is absent, record with any tool and attach the files by hand — the rule is the
video, not the tool.

**`proof host` deletes the files it hosted** once every upload succeeded — the copy that
matters is on the forge — so record into a temporary directory (`$TMPDIR`), never inside
the repository; `--keep` keeps them, and a failed upload deletes nothing and names the file.

**Run outside a Libretto change** — `/libretto-pr` on a branch no phase 6 recorded —
nothing has made the videos yet, so you make them. First,
record the gates video yourself with the project's `Record:` command. When the change
needs a functional video and you cannot record one — no recipe, the app would not
start — stop, naming the missing video and why.

**Where the guard is installed, this rule is enforced, not only stated.** `libretto guard
install` adds a Claude Code PreToolUse hook that refuses `gh pr create` / `glab mr create`
without a `## Evidence` section of at least four evidences, an edit that drops it, and a
push to a branch whose open request lacks it. It is the user's to install; a refusal from
it is this rule arriving, never a reason to route around it.

**No video, no request.** Say which video is missing and why and stop on the branch. Under
`/libretto-attacca` this is the same stop as a failing gate: the push consent never
covered a request without proof.

## The template, when the repository has one

Look for it, and take the first that exists, in this order:

- GitHub: `.github/pull_request_template.md`, then `.github/PULL_REQUEST_TEMPLATE/*.md`,
  then `pull_request_template.md` under the repository's `docs` directory, then
  `pull_request_template.md` at the root
- GitLab: `.gitlab/merge_request_templates/*.md`

In a directory holding several, the one named `default.md`, else the alphabetically first.

**Where there is one, keep the template's headings** and the prompts under them, and add the
sections below that it lacks, in their order. Its own evidence section, whatever it is
called, is renamed `## Evidence` and moved to the top — and the four-evidence floor holds
there exactly as without a template.

**Name a model or harness only where the template asks.** A description says what the
change does and how it was proved; who typed it is the template's question to ask, not
this skill's.

## The description

**The description opens with `## Evidence`**: at least four top-level list items, of any
kind — a video, a test run, a command's output, a screenshot, a measured number —
each naming what it proves. The videos the table above requires are among the four. One list
item is one evidence: a gif and its mp4 under one item are one video, not two. Inside a
Libretto change each names the criterion it proves; outside one, name what it proves from
the branch's own commits.

Then, in this order: `## Why`, `## What changes`, `## What the invocation answered` (under `/libretto-attacca` only), `## How it was verified`, `## Complexity`, `## Deploy steps`, `## Rollback`.

| Section | The rule |
|---|---|
| **Why** | the problem, never the solution |
| **What changes** | two to five bullets of decisions and trade-offs — never the commit list, which the forge already shows |
| **What the invocation answered** | the stops `/libretto-attacca` answered at the prompt, every question the run assumed past, and the bump a person chose — `forge.md` in `skills/record-work/` says why |
| **How it was verified** | the commands run, each with its real result, and what was not checked |
| **Complexity** | one line, `Level: low\|medium\|high · <reason>`, with the levels from the repository's `REVIEW.md` when it defines the levels |
| **Deploy steps** | only when something is done by hand: numbered checkboxes, never ticked unless run |
| **Rollback** | "Revert this request." alone, or the ordered steps that undo state outside the code — read from the diff's migrations and config — saying what data is lost |

Plain headings. The phase 7 report already holds most of this; the description is that
report written for somebody who was not there.

## Open it, or update it — and push in this order

**A request already open: update, then push.** The guard on the push reads the open
request, so the description goes first:

```
gh pr edit <n> --body-file <file>            # or: glab mr update <n> --description "<description>"
git push
```

**No request yet: push, then open.** The forge cannot open a request on a branch it does not
have:

```
git push -u <remote> <branch>
gh pr create --title "<title>" --body-file <file>
glab mr create --title "<title>" --description "<description>"
```

Write the description to a file first and give its absolute path, written out: a guard
reads the path as typed, so a shell variable in it, or a file the same command creates,
is a description it cannot see.

**When the bump is decided before the request exists, the label rides `gh pr create`** —
`gh pr create --label release:<bump>`, never a second `gh pr edit` after it. The user named
the bump, or authorised one in advance: then there is nothing left to ask, and a request
opened unlabelled fails the label check's `opened` run and mails the user a red check for a
question already answered. That happened three times in one day. The other side is
untouched: under `/libretto-attacca` with no bump decided, the request is opened unlabelled
on purpose and its red check *is* the bump question — `forge.md` asks it at the end.

## Then read the request back

Confirm the push landed — **the remote tip matches the local tip** — and read the request
back off the forge rather than trusting the command that made it:

```
gh pr view <n> --json url,body,labels
glab mr view <n>
```

The description on the forge opens with `## Evidence` and carries the four. A command that
printed no error is not a change the forge accepted.
