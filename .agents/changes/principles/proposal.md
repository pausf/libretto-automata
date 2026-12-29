# principles

Tracker: none
Targets: payload
Durable decisions: the five in Prior decisions below

## The ask, verbatim

> En atril y libretto sería buena idea meter esto en algunas de la skills qué ya tenemos ?

It came with three pictures of three skills: the principles behind a person's own decisions, goals with a number, and evidence before deciding. Asked whether to prepare the request with the principles in `retro`, the rule of measuring first and the blind test:

> Si haz lo de libreto la PR

## Reading

Three ideas go into skills that exist, none as a new skill. `retro` draws a few principles from what the user has already decided, each with its evidence; the phases that ask questions read them first; a change that promises an improvement says how much there is today; and the principles can be put to a blind test.

## Decision log

### Session 2026-12-29
- Q: three new skills, or the ones there are? → A: the ones there are: «algunas de la skills qué ya tenemos»
- Q: where do principles live? → A: `.agents/principles.md`, per project, beside the ledger (assumed); if wrong: one path in three skills
- Q: who writes them? → A: `retro` proposes, and nothing is written without the user's yes (assumed); if wrong: retro writes and the user reads the diff
- Q: from what? → A: from decisions already made — the ledger, the decision logs in git, the specs' prior decisions — never from an interview (the first picture, and his yes)
- Q: does a principle answer in the user's place? → A: it answers the question it settles, and the entry names it, so it is seen at the stop (assumed); if wrong: it only changes which option is recommended
- Q: a number for every module? → A: no; only a change that promises more, less or better gives one (told to him, and his yes)
- Q: when does the blind test run? → A: only when asked: it spends the user's plan (told to him, and his yes)
- Q: which decisions count as evidence? → A: only answers the user gave: never `(assumed)`, never one a principle answered; one decision counts once wherever it is written (the cold reader's finding, assumed)
- Q: how is the test blind, if the questions were read to draw the principles? → A: the five latest decisions are set aside before drawing and are never evidence (the cold reader's finding, assumed)
- Q: an improvement no command can measure? → A: it says what somebody would see, and gives no number (the cold reader's finding, assumed)

## Outcomes

- A project that has been through the flow for a while has a short page of principles, each one backed by decisions the user really made.
- The interview and the fork stop asking what a principle settles, and the user sees at the stop which answers came from one.
- A change that says «faster» says from how much to how much, and the command that measures it.
- The user can find out whether the principles predict them, before trusting a run that nobody watches.

## Scope boundaries

In: `retro` and a sibling file, `write-spec`, `write-plan`, `review-spec`'s stop, `/libretto-flow`, `/libretto-attacca`, `/libretto-retro`, `check-payload`. Out: a new skill, a CLI verb, principles across projects, principles written without the user, a number per module, a trial build before the contract, and the queued ideas next to this one: `add-luthier` (how a lesson becomes a check) and `add-tempo-lane` (a lane for performance work).

## Constraints

- `skills/write-spec/SKILL.md` stays within its 580 lines, which `check-payload` holds.
- A rule that must always hold is a check, not a principle: `retro` already says so and this must not weaken it.
- A repository can be public: a principle's evidence quotes only what the repository already holds.

## Prior decisions

- **Principles are drawn from decisions already made, never from an interview**, 2026-12-29. Asked in the abstract, people answer with good intentions; what they turned down says what they want.
- **They live per project, at `.agents/principles.md`, and hold seven at most** (assumed), 2026-12-29. A longer list is a rulebook that is skimmed. If wrong: one number in one file.
- **A principle answers a question and is named where it did** (assumed), 2026-12-29. Silent, it would be a decision nobody reviews.
- **A promise to improve carries a baseline; nothing else does**, 2026-12-29. A number asked of every module is a number made up.
- **The blind test runs only when asked, on five decisions set aside before the principles were drawn**, 2026-12-29. Tested on their own evidence they would always pass.
- **`retro` writes one file more, `.agents/principles.md`, on the user's yes.** It amends "`retro` appends `Resolved:` and `Check:` lines and changes nothing else", which goes on holding for the ledger.

## Task breakdown

- Drawing principles, and testing them.
- Reading them where the flow asks.
- The baseline.

## Verification criteria

Every row is wiring: it pins a sentence in a skill, never that a session obeys it.

- **When two or more decisions the user made share a reason, retro shall propose it as a principle with them as its evidence.**
  Proof: scripts/check-payload
- **retro shall write `.agents/principles.md` only after the user's yes.**
  Proof: scripts/check-payload
- **retro shall draw no principle from an `(assumed)` answer or from one a principle gave.**
  Proof: scripts/check-payload
- **While the ledger has no open entry, retro shall still draw or test principles.**
  Proof: scripts/check-payload
- **retro shall keep seven principles at most.**
  Proof: scripts/check-payload
- **If a rule must always hold, then retro shall spend it as a check, never as a principle.**
  Proof: scripts/check-payload
- **`.agents/principles.md` shall open by saying when a principle settles a question, for the phases that read only that file.**
  Proof: scripts/check-payload
- **When an answer a principle gave reaches *Prior decisions*, write-spec shall attribute it to the principle.**
  Proof: scripts/check-payload
- **When a ledger entry overrules an answer that named a principle, retro shall propose amending or dropping that principle.**
  Proof: scripts/check-payload
- **Before drawing, retro shall set aside the user's five latest decisions, which are never evidence.**
  Proof: scripts/check-payload
- **When the user asks to test the principles, retro shall put the questions set aside to one fresh agent that is given no answer and opens no file, and shall report hits, misses and questions no principle speaks to, apart.**
  Proof: scripts/check-payload
- **If a principle settles a question, then write-spec and write-plan shall log its answer with the principle's name instead of asking.**
  Proof: scripts/check-payload
- **The stop before code shall name every answer a principle gave.**
  Proof: scripts/check-payload
- **Under `/libretto-attacca`, an assumption a principle settles shall name it and stay `(assumed)`.**
  Proof: scripts/check-payload
- **Where an outcome promises an improvement, write-spec shall require today's number, the target and the command that measures both, or, when nothing can measure it, what somebody would see.**
  Proof: scripts/check-payload

## Approach

### Summary

`skills/retro/principles.md` holds how a principle is drawn, its shape, and the blind test; `retro` points at it in one section. The phases that ask gain two or three lines each. `check-payload` pins the decisive sentence of each.

### Technical context

Markdown and bash. Edits: `skills/retro/SKILL.md`, `skills/retro/principles.md` (new), `skills/write-spec/SKILL.md`, `skills/write-plan/SKILL.md`, `skills/review-spec/SKILL.md`, `commands/libretto-attacca.md`, `commands/libretto-flow.md`, `commands/libretto-retro.md`, `scripts/check-payload`, `docs/FLOW.md`, `docs/PAYLOAD.md` (generated). No Go.

### The approach

A principle is a heading, one sentence that chooses between two reasonable options, where it stops applying, and two or more `From:` lines, each with the date, the change and the user's words. The reader applies it only to a fork both of whose sides it speaks of. The answer it gives is logged as `→ A: … (principle: <heading>)`; under attacca `(assumed, principle: <heading>)`. Overruling it is a correction, so `evidence` already captures it, with the principle named in `Did:`. The test's agent gets the principles and the questions pasted into its prompt. write-spec has four lines left: the reading rule replaces the line «Do not ask what the code can tell you», and the baseline takes three.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| Three new skills, as in the pictures | two of the three already have a home, and a skill nobody routes to is not read |
| Principles in `AGENTS.md` | every session would pay for them, also the ones that ask nothing |
| A CLI verb that checks the file | nothing has gone wrong in it yet |
| The blind test after every retro | it spends the user's plan without being asked |

### Risks

| Risk | What catches it |
|---|---|
| A principle that is one project's mania | it stays in that project; `retro` never carries one to the payload |
| It answers what it should have asked | the entry names it, the stop shows it, and overruling it amends it |
| write-spec grows past its budget | `check-payload` fails |

### Validation and rollback

Each new `check_wiring` row is seen red before its sentence exists. The six gates. The blind test is tried by hand once, on Atril's own decisions, only with the user's go-ahead. One revert.

### Complexity deliberately kept

None.

## Checklist

- [x] retro draws principles, keeps them few and tests them blind · Closes: the nine criteria that name retro
  Evidence: scripts/check-payload green; its new rows for this box red before the text · Mutation: not run — no logic touched
- [x] the phases that ask read them, and attacca names them · waits on box 1 · Closes: a principle settles a question; the stop names it; an assumption names it
  Evidence: scripts/check-payload green; its new rows for this box red before the text · Mutation: not run — no logic touched
- [x] a promised improvement carries its baseline · Closes: today's number, the target and the command
  Evidence: scripts/check-payload green; its new rows for this box red before the text · Mutation: not run — no logic touched
