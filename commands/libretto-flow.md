---
description: Run the Libretto flow — read a task, spec it, plan it, build it, record it
---

Entry point for the flow in `docs/FLOW.md`.

Input: `$ARGUMENTS` — a Jira issue key, an issue URL, a board URL, or empty.

Invoke each skill with the `Skill` tool. Do not read their `SKILL.md` files directly
and do not inline their logic here.

**`Skill(skill="…")` and `AskUserQuestion` below are Claude Code's spellings, and this
payload installs into three hosts.** Every one of them means a capability, not a product:
load that skill with the host's own skill tool, and put a question to the user with the
host's own native prompt — or in conversation where there is none. **The stop is the rule,
never the widget**, and `record-work` states that once for the whole flow. Said here once
rather than beside each of the twelve mentions below: a routing table annotated twelve
times stops being scannable, which is the only reason it is a table.

## Standing rules

`Skill(skill="evidence")` applies at every phase, not at one of them. Nothing is
reported that was not observed, failing tests are fixed or reported and never edited
into silence, and commands whose result decides the next step run in the foreground
with their output read.

`ponytail` ships with this flow and applies throughout — how much gets built is its
question, and phase 2 is where it earns the most.

### A phase is invoked even when it has nothing to do

**Never pre-empt a phase's own judgment.** `write-spec` decides whether a spec is
needed; `build-and-check` decides how much to check and where the work lands. Those
decisions belong to those skills, and an orchestrator that makes them itself and
proceeds has not saved a step — it has moved a decision somewhere nobody can see it.

So invoke every phase the work reaches, **including the ones whose answer is "nothing
here"**, and report the declining in one line: *phase 2: no spec — a two-line
documentation edit, nothing to disagree about.*

The cost is one line. What it buys is the difference between a skip and an omission,
which from outside are identical. That is not hypothetical: a session made exactly the
right call about a small change, never invoked phases 2 or 6 to make it, and the user
asked why the flow had not run. It had, in substance. Nothing said so.

Invoking is not gating. A phase that declines does not add a wait — see the trivial
lane below.

### The flow stops in two places

**One of them, and only one, is inside the work:** before code, once the change document
is whole and a reader with none of the conversation has read it. Everything else runs
through.

| After | Stops | Because |
|---|---|---|
| 1 · find-work | no | the reading is stated; the place to disagree with it is the contract |
| 2–3 · write-spec | no | the contract is agreed at the stop below, with what building it costs |
| 5 · write-plan | no | the approach is agreed at the stop below, with the boxes it produced |
| 5→6 · write-tasks | no | the order is agreed at the stop below |
| before 6 · review-spec | **yes** | the whole change document — contract, approach, checklist — with the fresh reader's findings; cheapest to change here |
| 6 · build-and-check | no | |
| 6→7 · review-work | no | it fixes what it finds rather than asking |
| 7 · present-work | no | the report and the commits land together |
| 8 · record-work | **yes, last** | push and open the request — the user's, never assumed |

Two exceptions in phase 1, neither of them ceremony: **work already in flight** is a
choice about the user's priorities, and a **missing or unconfigured tracker** leaves
nothing downstream to do. Both are the input failing to arrive, not a phase transition.

A stop is where the user changes something. A stop where the only available answer is
"yes, carry on" is a round trip charged for a rubber stamp, and a flow that charges
those gets routed around.

**Both are asked with `AskUserQuestion`, never as a sentence at the end of a report** —
and so is phase 1's choice between work in flight and something new. The recommended option
first, saying what will actually run; the real alternatives; room to answer differently. The
reason lives once, in `skills/record-work/`.

`/libretto-attacca` is the same flow with both answered in advance, and it owns that
classification — including what stays a stop under it, because a gate is not one.

## 1 · Find the work

```
Skill(skill="find-work")
```

Three sources, in order: **a change already in flight**, then a tracker key or URL, then
what the user said. Home first — starting something new while a change sits half-finished
is how the half-finished thing gets abandoned.

A request in conversation is a legitimate input, not a fallback. It is how most work
arrives.

If it stops — a tracker was named and its CLI is missing, unconfigured or unauthorised —
stop here. Nothing downstream works without knowing what the work is.

Report what was found and **carry on into phase 2 in the same turn**. Stating the reading
is what makes a wrong one visible; waiting for a yes is what makes it expensive, and the
spec is where a wrong reading gets caught.

Two things it stops for, and both are the input failing to arrive: something already in
flight, where continuing it or not is the user's call, and a tracker whose CLI is missing.

`/libretto-status` runs the same source 1 and stops there, for when the question is only
"what is open?"

## 2–3 · Spec it

```
Skill(skill="write-spec")
```

Decides whether the task needs a spec at all, whether it amends one capability or
several, reads the code before writing, asks what it cannot settle, and writes the
contract into the change document, `proposal.md` — fanning out one writer per extra
capability only when context requires it.

**It may report that no spec is needed.** That is a legitimate outcome for a
one-line change — go straight to phase 6, then 8.

**Do not wait here.** The contract is agreed once, at the stop before code, beside the
approach and the checklist it produced and a fresh reader's findings.

### The trivial lane

**A "no spec needed" collapses the stop before code, not only the spec.** That route is
phase 6, then 7 and 8 **in the same turn**, and exactly one question at the end: push
and open the request. There is no plan either — a change with no contract has nothing to
break into ordered tasks.

Everything still gets said. Phase 7 reports what was done, its evidence and what was
left out; phase 8 commits per task.

So the gear is: **one stop on the contract lane, none on the trivial lane, and phase 8's
question in both.**

## 5 · Plan it

```
Skill(skill="write-plan")
```

Asks its one question — the approach, chosen by the user from two or three with named
tradeoffs — then the session writes the **how** into the change document as
`## Approach`: technical context, the approach and the alternatives it beat, risks,
validation, rollback. No boxes — that section holds no state.

**Do not wait here.** The approach is agreed at the stop before code, where the user sees
it *and* the boxes it produced *and* whatever the fresh reader found missing — one
decision, made with everything on the table.

## 5→6 · Cut the tasks

```
Skill(skill="write-tasks")
```

The session cuts the checklist inline, as `## Checklist`, the change document's last
section. One writer: the session marks boxes, sub-agents report.

**Not a numbered phase, on purpose** — the same answer the 6→7 review already gives.
Renumbering everything that says eight buys nothing.

**Do not wait here either.** The order is agreed at the stop that follows.

## Before 6 · Read it cold, then stop

```
Skill(skill="review-spec")
```

**Only when a spec was written** — the trivial lane has no contract to review, and
running it there is ceremony on a one-line change.

Every other review in this flow reads code, and all of them run after the code exists.
This one launches one fresh `spec-reviewer` over the whole change document: ambiguity
that forks the work, criteria no run could fail, `Governs:` boundaries that describe
nothing, a criterion another capability contradicts — and, box by box, what the document
fails to answer for building it. It reports; the session that wrote the document decides.

**It runs before the stop, not after.** The stop is where the document is agreed, and
agreeing to a criterion nothing can fail is the failure this review exists to prevent —
so the findings have to be on the table while the agreement is still being made.

Then **wait**. The one stop before code — what is being agreed is the contract, the
approach, the order, and what waits on what. `review-spec` asks it.

## 6 · Build it

```
Skill(skill="build-and-check")
```

Implements one task at a time with proportionate checks. Decides branch versus
worktree. Commits work-in-progress before verifying, because a gate proves something
only about the tree it ran against.

Two failed gates on one task stops the task. Two stopped tasks in a row stops the
session and updates `docs/STATE.md`.

## 6→7 · Review it

```
Skill(skill="review-work")
```

Hands the finished work to a fresh `work-reviewer` subagent that saw none of this
session — it reads the contract and the diff, re-runs the proofs itself, and returns
findings. **Then the seam fixes every one of them, without asking**, and re-runs the
proofs each fix touched.

The reviewer itself never writes. Read-only is what makes the second pair of eyes worth
having, and the repair happens on the other side of the seam.

A finding that fails to fix twice, or that needs a decision that is not ours, goes to
phase 7 as found-and-not-fixed. It is reported there, never turned back into a question.

A change with no spec gets a one-line decline and no wait: no contract, nothing to
review against. The same invoked-even-when-empty rule as every phase.

## 7 · Present

```
Skill(skill="present-work")
```

Shows what was done in the spec's terms, names the evidence, and states **what was
deliberately left out with the condition that would bring it back** — and carries the
reviewer's verdict, attributed, next to the builder's own account — what it found, and
what was done about each one.

Then **carry straight into phase 8**, same turn. The report is not a gate; it is the
context the last question gets asked in.

## 8 · Record it

```
Skill(skill="record-work")
```

One commit per task, the spec updated in the same commit as the code that taught it,
conventional messages, no AI attribution.

Pushing is asked once at the very end, with `AskUserQuestion` — never as a sentence at
the bottom of a report. Never assumed.

**When the answer is yes and the request is open, the tree returns to the base branch and
brings it up to date** — `--ff-only`, the feature branch left alone. A session starts
wherever the last one left the working directory, and a stale base is what phase 1 reads
next time.

## 4 · Asking — before the plan, not after it

When something is genuinely not yours to decide — a product tradeoff, two live
precedents in the codebase, anything where guessing quietly breaks working behaviour —
ask with `AskUserQuestion`: the option you recommend, the real alternatives, and room to
answer differently. One question, then stop and wait.

**Phases 2 and 5 are the exceptions, each with its own shape.** Phase 2 interviews:
one question at a time, as many as a wrong guess would cost, before the spec is
written — the contract gets built by two people rather than handed over finished, and
the bias when in doubt is to ask. No hard cap, but judgment both ways around a soft
five: never a form-length interrogation of things the code already answers,
nor of what `.agents/principles.md` settles. Zero is
legitimate and is said in one line; a quota manufactures questions the code already
answers. Phase 5 asks exactly one: the approach, chosen from two or three with named
tradeoffs. Every answer lands verbatim under the change document's `## Decision log`.
The stop before code asks whether the whole document is right and opens no second
tranche, and no stop is added: the questions ride the phases that already have them.

**Ask it before the plan is agreed.** Phases 1, 2 and 5 are where a question is cheap,
because nothing has been built on the answer yet. That is not a coincidence — the one stop
before code sits there for the same reason.

**After the plan, a question becomes a finding.** Anything discovered in phase 6 or in
the review seam that cannot be settled from the code goes into the phase 7 report as an
open decision, with what was assumed in the meantime and what would change if the
assumption is wrong. The user meets it at phase 8, in one place, with everything else.

The alternative is the flow interrupting mid-build to ask something the user cannot
answer without the context the build just produced — which is how a two-stop flow
becomes a nine-stop one, one reasonable exception at a time.

The answer goes into the spec, under prior decisions, next to what it settled. An answer
that lives only in the conversation gets asked again next session.

Do not ask what the code can tell you.
