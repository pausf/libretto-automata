# Principles — what the user has already decided, said once

Read when `retro` draws or tests principles. They live in `.agents/principles.md`, one file
per project, and the phases that ask questions read it before asking.

A principle is not a rule. A rule must always hold, and it is spent as a check. A principle
chooses between two options that are both reasonable, the way this user has chosen before.

## Where they come from

From decisions already made, never from an interview: asked in the abstract, people answer
with good intentions, and what they turned down says what they want. Read, in this order:

1. the `Said:` lines of `.agents/lessons.md`, spent entries too
2. the *Prior decisions* of the capability specs, those attributed to the user and to no principle
3. the decision logs of landed changes, out of git, a few at a time and never the whole
   history: `git log --diff-filter=D --no-renames --name-only --format=%h -- '.agents/changes/*/proposal.md'`,
   then `git show <commit>^:<path>`

**Never an `(assumed)` answer, nor one a principle gave.** The user did not make either, and a
principle that feeds itself only grows surer. One decision counts once, wherever it is written.

**Before drawing, the user's five latest decisions are set aside.** They go under
`## Set aside`: the question and its options, in alphabetical order so the order tells nothing,
with the date and the change, and never the answer. Take only decisions whose other option is
written down somewhere; an option made up later, by somebody who knows the answer, gives it away.
They are never evidence for any principle: they are the blind test below, and a test read in
advance is not one. Fewer than ten decisions in all, and there is too little to draw from: say
so and stop.

## Draw them

**When two or more decisions the user made share a reason, propose it as a principle** with
those decisions as its evidence. The reason has to be in the user's words or plainly behind
them; a reason you supplied is your principle, not theirs.

**Seven at most.** A longer list is a rulebook, and a rulebook is skimmed. An eighth earns its
place by replacing one.

Show them all and ask once. **`.agents/principles.md` is written only after the user's yes**,
with whatever they changed:

```
# Principles

A principle settles a question only when it speaks of both its options and its `Not when:`
does not apply. Two that pull apart settle nothing: ask.

## Say it where it happens
Between a new screen and a sign on the one already open, the sign.
Not when: the thing needs a decision the open screen cannot hold.
From: 2026-11-02 · order-notices · "I do not want to go somewhere else to find out"
From: 2026-11-20 · refund-state · "put it on the row"

## Set aside
- 2026-12-03 · export-orders · Q: how is it exported? Options: one file per month · one with everything
```

The two lines under the title go in as they are: the phases that ask read this file and not
the one you are reading. The heading is a principle's name, and an answer cites it. The sentence chooses between two things. A
principle whose opposite nobody would defend ("simple is better") chooses nothing: drop it.

**Quote only what the repository already holds.** A repository can be public, and the
conversation was not.

## Use them

When one settles a question, the question is not asked, the answer is logged with the
principle's name, and the stop before code shows it. The name goes with the answer into *Prior
decisions* too: without it, a principle's answer would read there as the user's own.

## Test them — only when asked

It spends the user's plan, so it runs when they ask for it and never at the end of a retro.

Launch one fresh agent. It gets the principles and the questions set aside, with their
options as written there, pasted into its prompt; it is given no answer and opens no file, because the answers
are in this repository. For each it returns an option and the principle behind it, or *silent*.

Compare with what the user chose, and report hits, misses and silent, apart. A silent one is a
principle nobody has drawn yet. A miss is worth more than a hit: show it beside the user's
words, and propose what the principle should have said. With fewer than five set aside, say how
many there were.

A question used once is spent: from then on it is evidence like any other. In the same proposal,
ask to replace those tested with decisions made since. With none newer, the section says
`Tested <date>, nothing since` and there is no test until there is.
