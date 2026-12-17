# landing-recipe

Tracker: none
Targets: payload
Durable decisions: the two under Prior decisions below

## The ask, verbatim

> 2. record-work's landing order (wiki → stage → land → commit) is spread across several
> paragraphs; make it one numbered recipe that's the single source, and have other
> mentions point to it.
> 3. attacca assumes a push; document the local-only variant (land locally, stop before
> push, report what to push), consistent with "never push without the user".

(Relayed 2026-12-17 from a trial run of `/libretto-attacca` on a throwaway project with no
remote. Two frictions, grouped here because both are phase 8's local half: the local-only
end *is* the recipe run to its last step and no further, so writing it against prose that
is about to move would write it twice.)

## Reading

Not a bug in a gate — prose that cost the trial run a reconstruction. The landing's order
lives in four paragraphs of `record-work` (`libretto wiki` "before the landing commit",
the lessons "before the landing", `libretto land` "after everything … is staged", and
`spec-drift --anchors` in the consolidation paragraph) and once more in `docs/FLOW.md`;
nothing states the sequence whole. Separately, `/libretto-attacca` says it ends "at a pushed
branch with a request open on it", and its table answers the push yes with no case for a
repository without a remote or a user who said not to push; `record-work`'s "no remote
means no question" covers the attended flow only.

## Decision log

### Session 2026-12-17
- Q: where does the recipe live? → A: `record-work`'s *Landing a change consolidates it*,
  as `### The landing, in order` — phase 8 owns the landing; FLOW.md points at it (assumed)
- Q: the order? → A: apply the contract, retire the decisions and delete the folder;
  spend this change's lessons; `spec-drift --anchors`; `libretto wiki`; stage every part;
  `libretto land <change>`; commit. Lessons before `--anchors` because a lesson spent as a
  check can add a test a `Proof:` cites; wiki after `--anchors` because it renders the
  specs the anchors just checked (assumed)
- Q: what triggers the local-only end? → A: the repository has no remote, or the invocation
  says not to push in any words (`local`, `no push`, `sin push`). The push is then answered
  no, not asked (assumed)
- Q: what does the local-only report carry? → A: the branch, `git log --oneline
  <base>..HEAD`, the one command that would push and open the request, and everything the
  request's description would have carried — what the invocation answered and every
  assumption — because no request exists to carry it (assumed)
- Q: is the bump asked local-only? → A: no. It is asked after the request is open, and none
  is (assumed)

## Outcomes

1. `record-work` holds the landing as one numbered list, in order, and the paragraphs that
   explain its steps carry no ordering of their own.
2. `docs/FLOW.md` points at that list instead of restating any of it.
3. `/libretto-attacca` answers the push *no* when there is no remote or the invocation says
   so, and phase 8 then lands locally, stops before any push and reports what to push.

## Scope boundaries

**In:** `skills/record-work/SKILL.md`, `commands/libretto-attacca.md`, `docs/FLOW.md`,
`scripts/check-payload`.

**Out, named:**
- `libretto land` itself — what it checks is the `cli` capability's contract, unchanged
- `forge.md` — read only when a remote exists and the push is yes; nothing there moves
- the README's one-line summary of attacca — a summary, not the rule

## Constraints

- No step changes meaning: the same commands, the same absent-binary rules, now in order.
- The local-only end never pushes, never opens a request and never asks the bump.

## Prior decisions

- **The landing is one numbered recipe in `record-work`, and every other mention points at
  it** (2026-12-17, assumed). An order spread over paragraphs is reconstructed by each
  reader, differently; FLOW.md restating it was the second copy. If wrong: the recipe
  moves, the pointers follow.
- **Under `/libretto-attacca`, no remote or a stated no-push answers the push no**: land
  locally, stop before any push, report what would be pushed and everything a request
  would have carried (2026-12-17, assumed). "Never push without the user" holds because
  the invocation's own words are the answer. If wrong: the run stops before the landing
  instead.

## Task breakdown

- the numbered recipe in `record-work` and the pointers to it
- the local-only end of `/libretto-attacca`

## Verification criteria

- The `record-work` skill **shall** hold the landing under `### The landing, in order` as
  seven numbered steps — apply, retire and delete; spend the lessons; `spec-drift
  --anchors`; `libretto wiki`; stage; `libretto land`; commit — in that order.
  Proof: scripts/check-payload
- **Where** `docs/FLOW.md` describes the landing, it **shall** point at `The landing, in
  order` and **shall not** restate when `libretto wiki` or `libretto land` runs.
  Proof: scripts/check-payload
- **When** `/libretto-attacca` runs in a repository with no remote, or its invocation says
  not to push, the command **shall** answer the push no and phase 8 **shall** land locally
  through the recipe and stop before any push, opening no request and asking no bump.
  Proof: scripts/check-payload
- **When** phase 8 stops local-only under `/libretto-attacca`, the `record-work` skill
  **shall** report the branch, the commits not on the base, the command that would push it
  and open the request, and what the request's description would have carried.
  Proof: scripts/check-payload

## Approach

### Summary

Prose in three files and `check_wiring` rows pinning the heading, each numbered step's
place, the FLOW.md pointer and the local-only sentences.

### Technical context

`record-work/SKILL.md`'s *Landing a change consolidates it* already lists the four parts of
the commit (1–4) and then explains `--anchors`, `libretto wiki`, the lessons and `libretto
land` in that paragraph order, which is not the run order. `check-payload` pins `spend this
change.s own lessons`; the payload spec's wiki and land criteria cite the file only.
FLOW.md 519–521 restates wiki and land. The attacca command's table row for phase 8 and
FLOW.md's *How an unattended run behaves* name the pushed end.

### The approach

Add `### The landing, in order` after the four-part list: seven numbered steps, each one
line naming its command and its absent-binary rule by reference to the paragraph below it.
The existing paragraphs stay as the *why* of each step and lose their ordering phrases
("before the landing commit", "after everything … is staged"), each saying which step it
explains. FLOW.md's two sentences become one pointer. The attacca table row for phase 8
gains the local-only case and points at `record-work`; `record-work`'s push section gains
one paragraph — the local-only end and its report — beside "no remote means no question".
FLOW.md's unattended paragraph names the local-only end in one clause.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| the recipe in FLOW.md | not installed; a skill cannot point at it |
| the local-only report in the attacca command | the command describes no phase; phase 8 owns what it reports |
| ask the push when there is no remote | there is nothing to push to; asking is the rubber stamp the flow removed |

### Risks

| Risk | Caught by |
|---|---|
| an existing `check_wiring` row loses its sentence | `scripts/check-payload` in the gates |
| the numbered steps drift out of order later | one row per step pins its number |

### Validation and rollback

Rows written and seen red before the prose. Rollback: one revert.

## Checklist

- [ ] the numbered landing recipe in record-work, its paragraphs and FLOW.md pointing at it, rows seen red first · Closes: the first two criteria above
- [ ] attacca's local-only end and record-work's report for it, rows seen red first · Closes: the last two criteria above
- [ ] land the delta onto payload · waits on boxes 1–2
