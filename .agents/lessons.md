# Lessons

Append-only. Entries are spent by `libretto-retro` and gain a `Resolved:` line there;
they are never edited otherwise.

## 2026-08-13 · improve-metrics-report · phase 8

> no pasa las pipeline https://github.com/pausf/libretto-automata/pull/44 algo ha
> pasado , cuidado y apuntalo para libretto retro

Nothing was broken: `gates` passed twice and the red check was `require-release-label`
— the designed refusal that exists because attacca must never label a release. The
correction is about presentation: the attacca run reported the flow complete and the PR
open without saying, loudly and in its own line, **"the label check will now be red on
the PR, that red is the bump question reaching you, here is the one command"**. A
designed refusal that the report does not predict reads as a broken pipeline, costs the
user an alarm and a round trip, and the mode's whole visibility budget is that report.
Resolved: 2026-08-13 · project knowledge — convention recorded in .agents/specs/ci/spec.md
(prior decisions); the payload-side fix stays queued as ask-release-label-at-attacca-end

## 2026-08-13 · ship-frugal-model-defaults · phase 1

> /libretto-status: un proposal cuya rama ya lo despachó no va en la sección de cola, va
> en vuelo o en ninguna. Un reporte que induce a rehacer trabajo terminado es peor que uno
> que calla.

Said after `/libretto-status` listed `ship-frugal-model-defaults` under **the queue**
while its work was finished and open as PR #48. The scan is literal and reads the working
tree: the `Queued:` line comes out in the pickup commit, which lives on the feature
branch, so from `main` the proposal still carries it. Correct by the letter of the
definition and wrong in every way that matters — the next command typed was
`/libretto-attacca ship-frugal-model-defaults`, which would have branched from `main`,
found the proposal still queued there, and rewritten ~1500 lines against a spec that
already contained them. Two requests, one change, a guaranteed conflict on two capability
specs.

**The `Queued:` line is necessary and not sufficient.** A report that induces rework is
worse than silence, because silence costs a question and this costs the work twice.

## 2026-08-14 · close-flow-open-questions · 6→7
Said: code with no outcome behind it — the delta must name every file it moves
Did: rewrote commands/libretto-flow.md without an outcome naming it; the delta now names all three homes of the rule

## 2026-08-14 · close-flow-open-questions · 6→7
Said: a 6→7 entry is a finding wherever it sits, never a correction
Did: counted an orphan 6→7 entry into the corrections-outside-any-change line; exclusion now outranks the orphan count

## 2026-08-14 · add-system-diagram-to-readme · 6→7
Said: the outcome promised eight phases in order; the diagram named five nodes and the guard cannot count phases
Did: the flow diagram now carries all eight numbers (2-4 share a node, as the flow itself rides asking on the spec) and phase 8 precedes the push stop

## 2026-08-14 · add-system-diagram-to-readme · 6→7
Said: the constraint reads ASCII-safe and the middle dot U+00B7 is not ASCII
Did: label separators switched to plain periods; the contract held as written rather than reworded around the code

## 2026-08-14 · add-system-diagram-to-readme · 6→7
Said: nothing in the artifacts records that the renders were looked at
Did: the looking happened (mermaid-cli, both diagrams, tilde verified at 3x) and the phase 7 report now names it as evidence

## 2026-08-14 · add-multi-tool-skill-targets · 6→7
Said: the env count lives in cli/spec.md, help and README, and all three move or drift
Did: only cli/spec.md carries a count ("Five"); the delta now names the one real home and carries the two replacement rows for landing

## 2026-08-14 · add-multi-tool-skill-targets · 6→7
Said: every occurrence of Claude outside the allowlist fails the gate
Did: the check filtered whole lines, so an addressee sharing a line with "Claude Code" escaped; allowlisted tokens are now deleted per-hit before the re-search, forced red on a mixed line

## 2026-08-14 · add-multi-tool-skill-targets · 7→8
Said: en project solo se puede instalar en claude no tiene sentido; el menú se haría muy largo, hay que comprimirlo
Did: shipped a flat destination list where only claude had a project side — reworked to orthogonal tool × scope axes (one row per tool, s flips the scope) before anything released; the free-text answer "que el usuario pueda elegir" had been read as "global-only phase 1" when it meant the full choice

## 2026-08-14 · add-opencode-command-target · 6→7
Said: docs/STATE.md still says commands for opencode remain queued, and this change is what shipped them
Did: not fixed — the sentence sits under *decisions not to relitigate*, which AGENTS.md marks ask-first, so the edit is the user's call; the exact replacement wording is in the phase 7 report

## 2026-08-14 · add-opencode-command-target · 6→7
Said: the README edit rewrote two prose paragraphs the delta and plan named nowhere, in a file the delta was careful to say it does not own
Did: spec-cli task 3 and plan task 6 now name the paragraphs and why the correction is required rather than optional; the prose itself was accurate and stays

## 2026-08-14 · add-opencode-command-target · 6→7
Said: the change folder carries promises that are also in the capability specs now
Did: pending, not missed — phase 8 applies the delta and deletes the folder in the commit that lands it

## 2026-08-14 · add-opencode-command-target · 6→7
Said: a queue capture (adapt-payload-wording-to-three-hosts) rides this feature branch into its PR
Did: named in the phase 7 report and the request description; the capture is the honest home for the half of the ask this change does not do

## 2026-08-14 · adapt-payload-wording-to-three-hosts · 6→7
Said: the named ceiling understates the hole — any occurrence of the marker satisfies the gate, including one in prose unrelated to any mandate
Did: fixed the criterion's ceiling to describe the real behaviour, reproduced with a probe file ("talk about a host's own dog here" passes with ok); the regex is left alone deliberately, because judging relevance is the paragraph parser the delta named out of scope

## 2026-08-14 · adapt-payload-wording-to-three-hosts · 6→7
Said: the delta was applied onto the capability spec but the change folder was not deleted in the same commit, which AGENTS.md requires
Did: fixed properly this time — the folder deletion was amended into the same commit rather than added as a second one. The previous change deferred the same finding to a follow-up commit; the tension is that review-work needs a committed diff to review, and amending an unpushed commit resolves it without rewriting shared history

## 2026-08-14 · add-transformed-agent-targets · 6→7
Said: the widened Owned is not scoped to targets that generate anything, and `prune --claude --yes` offered to delete a hand-written file that merely carried a marker line
Did: fixed — Owned is symlink-only again, OwnedEither is the widened question, and the kind is carried on the Entry so only a generated kind asks it. Watched red by reverting the split: both the unit refusal and the end-to-end prune test fail

## 2026-08-14 · add-transformed-agent-targets · 6→7
Said: a marker naming the repo root or any directory inside it was accepted, and prune --yes deleted both
Did: fixed — strictly inside the root, and a path that exists and is a directory is refused. A missing source still stays ours, or prune could never remove an orphan. Watched red

## 2026-08-14 · add-transformed-agent-targets · 6→7
Said: "moving the repository orphans every generated file and prune is the remedy for both" is false — the file becomes foreign, so prune skips it and can never remove it
Did: fixed the sentence. The remedy is uninstall from the old checkout before moving, or a manual delete after. True of the symlink arm too, and the sentence was new in this change

## 2026-08-14 · add-transformed-agent-targets · 6→7
Said: create on a generated kind loses the "appeared since the scan" refusal, because os.Rename replaces silently where os.Symlink returns file exists
Did: fixed — create uses os.Link (ErrExist when the destination exists), repoint keeps rename because replacing is its intent. The first test written for this passed either way because create's own Lstat caught the case; replaced with one that asserts the write primitive itself, then watched red

## 2026-08-14 · add-transformed-agent-targets · 6→7
Said: the change folder was not deleted, so the same contract text lives in two places
Did: `git rm -r -q -f` silently did nothing because the files were untracked in this session, and -q hid the error. Removed with rm -rf and amended into the one commit. Never trust a quiet git rm on paths that may be untracked

## 2026-08-14 · add-transformed-agent-targets · 6→7
Said: the targets criterion still read "skills and commands for opencode" while the test it cites now asserts three kinds — a criterion contradicting its own proof; and apply.go still claimed it never removes a real file
Did: both fixed. The second is the more interesting one: the comment was true when written and the change is what falsified it

## 2026-08-14 · add-transformed-agent-targets · 6→7
Said: the marker is emitted as an unquoted YAML scalar, so a checkout path containing " #" would be read as a comment and OpenCode throws rather than skipping
Did: the marker is now always emitted double-quoted, and the reader accepts quoted or bare. Six awkward paths covered by test — spaces, #, colon, quote, backslash

## 2026-08-17 · make-test-badge-live · 6→7
Said: the word-check half scans the raw README, and badgeImage's `[^)\s]+` cannot cross a newline — so a literal status badge whose markdown wraps between `![Build](` and its URL slips past entirely, while the six honest badges keep the count non-zero and the guard green. The delta's own Constraints demanded flat() normalisation and only the endpoint half did it
Did: the scan now runs over flat(readme), with `\s*` after the paren for what flat leaves behind. Proved with the reviewer's own probe — a wrapped `build-passing` badge appended to the README, exit 1 naming `build`, exit 0 once removed. **Second time this file has shipped a guard that silently could not fire**: the capability already records `"checksum database"` never matching because the README wrapped between those two words. A new substring guard in this file starts from flat(), not from the raw document

## 2026-08-17 · consolidate-license-files · 6→7
Said: THIRD-PARTY.md gained a four-line explanatory paragraph that no outcome asked for — the In list named only the link lines
Did: added it to outcome 2 rather than deleting it. The prose is the half of this fix that is presentation rather than layout: the ask misread the root listing as offering alternatives, so a move with no explanation invites the same misreading. Scope arriving without an outcome behind it is still unnamed scope even when it is right

## 2026-08-17 · consolidate-license-files · 6→7
Said: outcome 3's Governs: widening exists only as an uncommitted working-tree change, so --anchors green for the new payload citation was measured against a dirty tree
Did: not a defect — box 2 was open and phase 8 in progress. Re-ran every gate after the landing commit rather than carrying the dirty-tree measurement into the report. Worth keeping because "green" measured mid-phase-8 is a real way to report a gate that was never run on what shipped

## 2026-08-17 · consolidate-license-files · 6→7
Said: "LICENSE does not move" and "the vendored table is not touched" were confirmed by inspection with nothing to catch a regression — is the root LICENSE worth one line in the same test?
Did: yes, added. The existing loop says which files must leave the root and is satisfied by a root with no licence at all, which is the wrong tidy — GitHub reads root LICENSE for the displayed licence and the API field. Proved it can fire by exporting the branch with git archive and moving LICENSE aside, so the repo was never touched. The vendored table stays unguarded: check-payload already fails loudly on a parse returning nothing or everything

## 2026-08-17 · add-contributing-guide · 6→7
Said: criterion 1's "work does not come from a tracker" clause was tested by nothing — deleting the whole section from a copy left the guard at zero failures
Did: one assertion per clause, anchored on the heading rather than a sentence so improving the prose does not break the guard. This is the recorded "a criterion can cite a gate that tests half of it" class, and the delta declared no ceiling for it — a four-clause criterion citing one test needs four assertions or a stated ceiling, never the citation alone

## 2026-08-17 · add-contributing-guide · 6→7
Said: "the six gates as a runnable block" was held by one of the six — five gate lines removed from a copy and the guard stayed green
Did: all six asserted individually. The value of that section is that a contributor can paste and run it, so five commands vanishing undetected destroys the outcome while leaving the criterion green. A block asserted by one of its lines is a block nothing holds

## 2026-08-17 · add-contributing-guide · 6→7
Said: `## What to expect on review` is content no outcome names — scope arrived without asking
Did: made it an outcome rather than deleting it. Second time in this batch the same finding landed, after THIRD-PARTY.md's paragraph — writing prose that is clearly wanted still needs an outcome behind it, or the contract does not cover what shipped

## 2026-08-17 · add-contributing-guide · 6→7
Said: unverified question — the guide attached `--force` to the gates, while AGENTS.md uses it about never overwriting what the tool did not create
Did: reworded. Gates have no `--force`; the sentence conflated two rules and would have taught a contributor something untrue about the gates. Raised as a question rather than a finding, and it was the most wrong line in the file

## 2026-08-17 · split-readme-into-sections · 6→7
Said: the `"costs a line"` anchor could not fail on the docs side — the same diff that moved the argument into FLOW.md introduced the identical phrase into DESIGN.md, and the assertion reads both files concatenated, so deleting the guarded paragraph left the guard green
Did: re-anchored on "more expensive than this one". **Then made the same mistake again in the fix**: the replacement anchor for the vendoring move, "not thin, it is broken", was already in FLOW.md at base, so it passed on a pre-existing sentence in the wrong file. An anchor must be counted against the BASE of every destination document, not just against the branch — and counted the way flat() counts, because rg is line-scoped and these phrases wrap. Third and fourth instances of the guard-that-reads-green-while-unable-to-fire class in this one file

## 2026-08-17 · split-readme-into-sections · 6→7
Said: outcome 1 claims five relocated arguments and only four anchors exist — the vendoring move had nothing holding it, so it is the one relocation that could be silently reverted
Did: fifth anchor added. The count in the outcome and the count in the test are two places holding one number, which is the drift AGENTS.md opens by naming — and here the spec was the copy that was right

## 2026-08-17 · split-readme-into-sections · 6→7
Said: the plan's box-1 evidence describes five anchors failing on both ends, and four anchors existed — the plan is what the next reader trusts
Did: corrected. Writing evidence from what the run intended rather than from what it observed is the failure `evidence` exists to prevent, committed in the artifact that exists to prevent it

## 2026-08-17 · split-readme-into-sections · 6→7
Said: unverified question — three behaviour statements left the README beyond the phrases the table names: the unresolvable-provider fallback, "never a variable that holds a secret", and the merges/tags half of attacca's refusal
Did: all three restored compactly. The capability's own prior decision settles it — what a command *does* is a reference fact and stays, why it is that way is an argument and goes. The second one is a security promise, which is on the never-scoped-out list. And anchoring on "never merges, tags or releases" had made a behaviour fact unmentionable in the README: an anchor chosen from the *fact* rather than the *reasoning* drags the fact out with the argument

## 2026-08-17 · split-readme-into-sections · 6→7
Said: the CONTRIBUTING assertion scans the whole README while the outcome names Learn more — a link arriving in the footer would satisfy the guard without satisfying the outcome
Did: scoped to the Learn more section. The footer already mentions the licence and third-party files, so it is exactly where a stray link would plausibly land

## 2026-08-17 · add-payload-index · 6→7
Said: outcome 1 unmet for 4 of 36 rows with the gate green — caveman, caveman-commit, ponytail and ponytail-debt write `description: >` as a folded YAML scalar, so the page carried a literal `>` and no text. The delta's constraint claimed "a description: is a single frontmatter line here, which is how every payload item is already written", and that was false at HEAD
Did: the parse now reads the two block forms that exist here, `>` and `|` with or without a chomping indicator, and nothing else — not a YAML parser, because payload records that a dependency added to check a document is a dependency added to check a checker. **The lesson is not the parser.** The delta named this as a ceiling and deferred the fix to "the day an item needs a folded description", and that day was already four items in the past. A ceiling is a statement about the future; before writing one, check whether the present already violates it

## 2026-08-17 · add-payload-index · 6→7
Said: with four rows having no text after the name, `sort` decides their order on punctuation alone — byte order puts `caveman-commit` first, glibc's punctuation-ignoring collation puts `caveman` first, and CI runs on ubuntu-latest. So the gate could report drift on a page nobody edited
Did: pinned `LC_ALL=C` inside the pipeline, so the caller's locale cannot move it and the page a contributor generates is the page CI compares. Verified byte-identical under C, en_US.UTF-8 and en_GB.UTF-8. **The reviewer could not observe GNU sort on this machine and said so rather than concluding** — an unverified question reported as one is worth more than a confident guess, and pinning the collation settles it without needing the observation

## 2026-08-17 · add-payload-index · 6→7
Said: the page claims "what libretto install links into a target, and nothing else" — false for OpenCode, whose agents are installed by writing a derived file rather than linking, and Codex takes skills only
Did: reworded after verifying `func (o Opencode) Transforms(k Kind) bool { return k == Agents }`. A generated page's boilerplate is prose nobody reviews on regeneration, so a false claim in it survives every future run of the generator — the one part of a generated file that needs reviewing like hand-written text

## 2026-08-17 · add-payload-index · 6→7
Said: the new comment hardcodes "22 skills, 7 agents and 7 commands" — a typed count sitting next to a generator whose stated reason for existing is that a typed count drifted
Did: removed the count. Writing the failure and then committing it two lines below the explanation

## 2026-08-17 · add-payload-index · CI
Said: gates failed on CI with `CONTRIBUTING.md links to .agents/changes/, which does not exist` — red on the branch, green on this machine
Did: de-linked the path; it is named in prose now. **The mechanism is the lesson.** Git does not track empty directories, so once the last change folder landed, `.agents/changes/` was absent from a fresh checkout. It passed locally because `main` still had six queued proposals on disk, and it passed on the two branches before it because each still had folders left — so the guard was green three times for a reason that had nothing to do with correctness. Link resolution reads the working tree, so a link to a directory that exists only while work is unfinished passes while work is unfinished. Reproduced with `git archive`, which drops empty directories exactly as a checkout does — that is the way to see what CI sees without waiting for CI

## 2026-08-18 · retire-finished-changes · 6→7
Said: write-plan is modified but not in the delta's In: list, and it is the one added mandate here with no criterion and no check_wiring row — the other two each got one
Did: added it to scope, gave it a criterion and a row matching `never the list`, and forced that row red before believing it. The unwired mandate was the one added late, as a fix to something the cutter found; the two planned ones were wired without being asked

## 2026-08-18 · retire-finished-changes · 6→7
Said: Targets: payload omits cli while the delta lands on .agents/specs/cli/spec.md, and no gate catches it — targets_of feeds only the non-blocking drift warning
Did: Targets: payload cli. Left unfixed, a later staged edit under cmd/libretto/** would not have been credited to this delta

## 2026-08-18 · retire-finished-changes · 6→7
Said: Task breakdown still says four decisions, contradicted by Scope boundaries and by the landing commit, which retires six
Did: corrected it. Same shape as the "ten over eleven directories" failure AGENTS.md already records — a number stated in two places, fixed in one

## 2026-08-18 · add-specs-wiki · 6→7
Said: TestWikiWritesIndexAndSections asserts the index-row links but not the per-section [full spec] link, so half of criterion 2 could regress with the proof still green
Did: added the two per-section link assertions, re-ran the test, green. The known half-a-clause pattern, caught by a fresh reviewer

## 2026-08-18 · add-wiki-html-output · 6→7
Said: the filter JS matches capability names with sec.id.includes(q) — id not lowercased against a lowercased query, so a mixed-case capability never matches by name; the render-and-look used only lowercase names and could not catch it
Did: sec.id.toLowerCase(), wiki tests re-run green. A reviewer reading the untested-by-decision zone is exactly why it gets declared

## 2026-08-18 · add-wiki-open · 6→7
Said: commit 1edd2db swept in .agents/specs/README.md, 692 lines of generated output no pillar mentions — likely the artifact of a stray plain run picked up by git add -A
Did: removed it. The declared state stands: this repo's wiki is born at the first landing with a capable binary. git add -A after generating output near the tree is the actual lesson

## 2026-08-18 · modernize-wiki-design · 6→7
Said: criterion 3 demanded a prefers-color-scheme dark block while the code and every other pillar ship dark on bare :root — the literal clause would land unfailable-yet-failing
Did: swapped the labels in the delta before landing. A criterion can contradict its own spec one sentence over; the reviewer reads the sentence, not the intent

## 2026-08-18 · modernize-wiki-design · 6→7
Said: label[:15] truncates bytes, so a multibyte rune straddling the cut emits invalid UTF-8 into the SVG
Did: rune-slice truncation, chart test green

## 2026-08-18 · modernize-wiki-design · 6→7
Said: the token test compares counts, not names — a rename in one block passes while a var() resolves in one theme only
Did: hardened to name-set comparison, green

## 2026-08-18 · wiki-pages-redesign · 6→7
Said: TestWikiHTMLIsHomeAndPages asserts home/cards/back but not the Governs/intro/criteria its own clause promises — covered only by a different criterion's proof
Did: added the three article assertions so the citation covers its whole clause, green. The half-a-clause pattern, third catch this branch

## 2026-08-19 · wiki-home-board · 6→7
Said: criterion 3 reads as two independent integer percentages while the code and the recorded decision use amber-as-remainder — and the 75/25 fixture cannot tell the readings apart
Did: criterion rewritten to carry the remainder rule; a 2-of-3 subcase (66/34) added so the proof distinguishes it. A decision and its criterion can disagree inside one delta

## 2026-08-19 · wiki-spec-page-board · 6→7
Said: monthBuckets slices dates[0][:7] unguarded while its own loop guards short lines — unreachable through the real seam, open through any looser future one
Did: guarded the anchor like the loop, one line. The reviewer question that costs a line gets the line

## 2026-08-19 · wiki-command-palette · 6→7
Said: the look opened the page from a throwaway worktree that was removed seconds later — the user clicked into ERR_FILE_NOT_FOUND
Did: reopened from the surviving scratchpad copy; from now on the look copies OUT of the worktree first and opens the copy

## 2026-08-19 · wiki-command-palette · 6→7
Said: click on the one search input opened the palette, so a mouse user could never type into the card filter — the recorded two-gestures decision collapsed into one
Did: the click moved to its own visible palette button beside the filter, which is what the plan step 4 described; palette and filter tests re-run green

## 2026-08-19 · wiki-command-palette · 6→7
Said: the keep-green constraint did not hold literally — one existing assertion was narrowed to its criterion scope because the index now legitimately carries every decision
Did: nothing further; the deviation was disclosed in the box evidence when it happened and the narrowed assertion still tests the original promise. Recorded so the count is honest

## 2026-08-19 · wiki-command-palette · 6→7
Said: the fresh reviewer left the shared checkout on main; the seam fix then edited a file that did not exist there
Did: nothing was lost — everything was committed; checked the branch back out and redid the edit. Reviewer prompts now must say: do not switch branches in the shared checkout

## 2026-08-19 · wiki-flow-board · 6→7
Said: two clauses had no test behind them — the queue block absent on a ledger-only project, and a ledger empty of valid entries yielding no article
Did: both assertions added where their criteria live, green. Coverage gaps the builder cannot see are why the seam exists

## 2026-08-19 · make-specs-and-plans-collaborative · 6→7

The three-stops criterion cited scripts/check-payload while the script carried no check
touching any stop: the citation resolved, the gate went green, and the clause was tested
by nothing — after a plan that promised one row per criterion. Fixed in this pass: the
string search the payload spec's own ceiling names, one row per stop-owning skill.

## 2026-08-19 · make-specs-and-plans-collaborative · 6→7

Criterion 6's tools clause ("Read, Grep, Glob, Skill and nothing else") had no check
behind its citation — the gate validates agent name:/description: and never reads
tools:. Fixed in this pass: a wiring row pins plan-writer's frontmatter tool list.

## 2026-08-19 · make-specs-and-plans-collaborative · 6→7

The payload spec's drifted stop-table row was carried only by a sentence in the delta's
scope boundaries, so whether landing fixed it depended on the landing author reading
that sentence. Fixed in this pass: task 9 now instructs the landing commit explicitly —
merge the three-stops criterion, rewrite the drifted row.

## 2026-10-21 · adopt-organic-driven-development · 6→7

The cli delta promised old-layout loops behave "exactly as today" while the payload delta and
decision 16 excluded fenced boxes in every reader; the fence fix to countBoxes followed the payload
and left spec-cli.md contradicting the code. Fixed in this pass: Outcome 3 and the Constraint name
the exception, L6 cites TestCountBoxesSkipsFences, and metrics' hunk-based old-layout churn is a
named ceiling.

## 2026-10-21 · adopt-organic-driven-development · 6→7

record-work's contract changed (landing reads either layout, spec-drift --retired over proposal.md)
and its metadata.version stayed at 1.4 while the other eight changed skills were bumped. Fixed in
this pass: 1.5.

## 2026-10-21 · adopt-organic-driven-development · 6→7

present-work was rewritten for the one stop and bumped, but the payload delta's Scope · In did not
name it. Fixed in this pass: the In list names present-work and why.

## 2026-10-21 · adopt-organic-driven-development · 6→7

The README's flow diagram had only its text guard as proof; the render-and-look step was recorded
as skipped because mmdc was absent. Fixed in this pass: rendered through mermaid.ink (public
repository, no install) and looked at — two decisions, the last the push, linear.

## 2026-10-21 · add-init-command · 6→7

init checked presence with os.Stat, which follows symlinks: a dangling .agents/lessons.md link read
as missing and the write landed at its target, outside .agents/. Fixed in this pass: Lstat plus an
O_EXCL write, and a criterion with TestInitNeverWritesThroughASymlink, observed red first.

## 2026-10-21 · add-init-command · 6→7

The payload delta required write-spec version 1.3, written before adopt-organic-driven-development
moved the base to 2.0; the bump went 2.0 → 2.1. Fixed in this pass: the delta, plan claim and tasks
now say 2.0 → 2.1.

## 2026-10-21 · add-init-command · 6→7

Line citations went stale across a rebase (spec-drift:80-82, payload/spec.md:155). Fixed in this
pass: the delta and init.go's comment cite SPEC_ROOTS/CHANGE_ROOTS and the non-goal by name.

## 2026-10-21 · add-init-command · 6→7

The README gained an init row that the cli delta's scope never named. Fixed in this pass: Scope ·
In names the README row and that no readme promise moves.

## 2026-10-22 · add-loop-budget-and-run-log · 6→7

metrics printed nothing at all for a run log that exists but holds no records: the three states
the outcome named (no log, a named change with no rounds, malformed lines) left "present and
empty" uncovered. Fixed in this pass: an empty log reads as no runs, case added to
TestNoRunLogIsAStateNotAnError and observed red first.

## 2026-10-22 · add-loop-budget-and-run-log · 6→7

parseSession treated any valid JSON as the host's report, so `null` or `{}` printed nothing where
the session's text should reach the terminal. Fixed in this pass: with no result field the text is
the raw output while the reported fields are still read — the first fix dropped them and broke the
reported-zero criterion, which caught it.

## 2026-10-23 · name-the-wiki-after-the-repository · 6→7

wikiProjectName was inserted between wikiGitBranches' doc comment and the seam it
documents, leaving the seam undocumented. Fixed in this pass: the comment is back on its seam.

## 2026-10-23 · gate-recurring-defect-classes · 6→7

The rg -q row's pipe pattern began with [^|], so a pipe in column 0 — a non-|| pipe into
rg -q — could never match. Fixed in this pass: (^|[^|]), checked against a column-0 case.

## 2026-10-23 · fix-four-flow-trial-bugs · 6→7
The payload criterion promised two things, and its Proof: gated only the dollar-digit half.
Nothing checked that find-work's scan runs through bash. Fixed: a check_wiring row for
`bash <<'SCAN'`, forced red by renaming the wrapper.

## 2026-10-23 · trim-skill-reading-cost · 6→7
A paragraph explaining why the attacca exception sits below the native-prompt paragraph was dropped in the move to forge.md, not moved. Fixed: restated for its new place.

## 2026-10-23 · trim-skill-reading-cost · 6→7
Record-work's landing item 1 was reworded beyond the "three things" fix, with no logged decision. Fixed: logged as deliberate, since the trial run's landing commit held no code.

## 2026-10-23 · trim-skill-reading-cost · 6→7
tracker.md gained the host-neutral fallback phrase and renamed its Output heading, against "verbatim". Fixed: logged as deliberate deviations forced by the host-neutral scan.

## 2026-10-23 · trim-skill-reading-cost · 6→7
fan-out.md's "same shape as step 4" pointed at a step only SKILL.md has. Fixed: it now names SKILL.md.

## 2026-10-23 · trim-skill-reading-cost · 6→7
The Approach and box 2 said status and next "name queue.md", but the decision log, and the code, changed no command. Fixed: the Approach and the box wording now match the code.

## 2026-12-17 · add-proof-video · 6→7
Box 4 was ticked with the dogfood videos and their ffprobe output outside the tree and named nowhere a reviewer could read. Fixed: the report names their paths and the ffprobe lines.

## 2026-12-17 · add-proof-video · 6→7
The tape types `source '<tmp>/setup.sh'`, which breaks on a TMPDIR holding a quote. Fixed: proof record refuses such a temp directory, naming TMPDIR.

## 2026-12-17 · - · record-work
Said: (relayed by the coordinating session) an agent deleted an uncommitted change folder and only `libretto land` noticed at the very end — «no change folder named X in HEAD»
Did: the change folder was removed before any commit carried it, so nothing in git held the work and the landing check could only report it after the fact
Resolved: 2026-12-17 · hard rule — `libretto guard` refuses `rm`/`git rm` of a change folder HEAD has never seen, telling the agent which commit to make
Check: cmd/libretto/guard_test.go TestGuardRefusesRemovingUncommittedChange

## 2026-12-17 · mutation-testing · build-and-check
Said: «Mutation testing: comprobar que los tests son de verdad y no "trampas al solitario" — No lo tenemos. Es el hueco grande» (relayed by the coordinating session)
Did: a green suite was taken as proof; nothing asked whether a test would fail if the code were wrong, and lessons.go and own.go carried 6 and 7 surviving mutants on main
Resolved: 2026-12-17 · hard rule — build-and-check runs the project's mutation command on touched logic with a floor; here `make mutate` fails a package under 80%
Check: cmd/libretto/gates_test.go TestMakeMutateFailsBelowTheFloor

## 2026-12-17 · mutation-testing · 6→7
Outcome 1 names the box's closing line as where a survivor is justified; build-and-check said "in the evidence". Fixed: build-and-check names the closing line of the box that ran it, with a check-payload row.

## 2026-12-17 · mutation-testing · 6→7
Outcome 3 has the work-reviewer re-run the mutation command; the agent file let it read the builder's evidence instead. Fixed: the work-reviewer runs it itself and reads justifications on the box, with a check-payload row.

## 2026-12-17 · mutation-testing · 6→7
TestMakeMutatePassesAPackageWithNoMutant could not fail: its fake always exited 0, so the 0/0 case was a comment. Fixed: the script passes a package gremlins reports as "No mutant was tested." even on exit 10, and the test drives that with a fake, seen red on the old script.

## 2026-12-17 · mutation-testing · 6→7
scripts/mutate filtered files through rg inside a command substitution; with rg missing it printed nothing to mutate and passed. Fixed: the filter is plain bash; checked with PATH=/usr/bin:/bin.

## 2026-12-17 · mutation-testing · 6→7
"Touches logic" was code the mutation tool can mutate in the contract and any row that asks for a check in the skill. Fixed: the skill now says code the project's mutation tool can mutate, and a script it cannot read is proven by its tests.

## 2026-12-17 · vertical-slices · 6→7
A criterion's clause "behind a flag" in write-tasks had no check-payload row; the row checked only the first clause. Fixed: a row for the clause.

## 2026-12-17 · vertical-slices · 6→7
A criterion's clause "or a box of tests alone" in spec-reviewer had no check-payload row; the row checked only the first clause. Fixed: a row for the clause.

## 2026-12-17 · vertical-slices · 6→7
A criterion's clause "or whose proof arrived in another box" in work-reviewer had no check-payload row; the row checked only the first clause. Fixed: a row for the clause.

## 2026-12-17 · review-classification · 6→7
Class: should-fix · always · sticks
Outcome 2's phase 7 half had no code: present-work's repair list had no accepted case. Fixed: present-work names it in its repair list and its closing line.

## 2026-12-17 · review-classification · 6→7
Class: should-fix · always · sticks
The stop table's "the seam fixes what it finds" also lives in docs/FLOW.md and review-project's spec, outside the landing. Fixed: FLOW.md's row narrowed now; review-project's sentence at landing.

## 2026-12-17 · review-classification · 6→7
Class: nit · sometimes · sticks
review-work's fallback for a finding without the three words had no decision behind it. Fixed: the decision log records it.

## 2026-12-17 · playbooks · 6→7
Class: should-fix · always · sticks
spec-cli promised exit 1 outside a git repository with no test behind it. Fixed: TestPlaybookRefusesOutsideARepoAndArguments, and a criterion.

## 2026-12-17 · playbooks · 6→7
Class: nit · always · sticks
playbookCmd refused an argument no outcome named. Fixed: the outcome and the criterion name it.

## 2026-12-17 · playbooks · 6→7
Class: nit · always · sticks
spec-cli's outcomes were numbered 1, 2, 4, 3. Fixed: renumbered.

## 2026-12-17 · playbooks · 6→7
Class: nit · rare · sticks
"First of each key wins" had no test; gremlins made no mutant for it. Fixed: TestPlaybookFirstKeyWins.

## 2026-12-17 · playbooks · trial run
Said: the go playbook's Mutation line ran `git merge-base HEAD main` and failed in a project
whose base is `master`.
Did: `<base>` placeholder in the go and rust playbooks, named in their notes.

## 2026-12-17 · refuse-inline-proof · 6→7
Class: nit · always · sticks
The approach described the predicate as a pipe into rg -q after the code moved to a here-string. Fixed: the approach names the here-string and why.

## 2026-12-17 · refuse-inline-proof · 6→7
Class: nit · rare · sticks
The self-test matched only the INLINE PROOF prefix and only under --ears, not the file it promises to name. Fixed: it matches the exact file under both flags.

## 2026-12-17 · landing-recipe · 6→7
Class: should-fix · rare · sticks
FLOW.md's no-restatement criterion was pinned for libretto wiki only, not libretto land. Fixed: a check_absent row on the old land sentence.

## 2026-12-17 · landing-recipe · 6→7
Class: nit · always · sticks
Recipe step 1 said "the four parts above" and listed three. Fixed: it names the code left too.

## 2026-12-17 · landing-recipe · 6→7
Class: nit · rare · sticks
The local-only report's branch and commit list were unpinned. Fixed: one row each.

## 2026-12-18 · route-worktrees-through-orca · 6→7
Class: nit · always · sticks
The cleanup section was inserted above return-to-base's closing paragraph, which then read as the cleanup's reason. Fixed: the section moved below it.

## 2026-12-18 · route-worktrees-through-orca · 6→7
Class: nit · always · sticks
Box 2's commit reworded box 1's visibility sentence without any box naming it. Fixed: box 1's closing line records the reword and why.

## 2026-12-18 · ship-skill-scripts-as-tools · 6→7
Class: should-fix · always · sticks
The worktree-cleanup self-test forced the git path, so the `branch-gone` criterion cited a proof that never reached it. Fixed with a fake Orca in the self-test; forced red by deleting the line.
Check: skills/record-work/worktree-cleanup --self-test

## 2026-12-18 · ship-skill-scripts-as-tools · 6→7
Class: should-fix · always · sticks
The "prune ran" case passed with prune replaced by `true`: `git worktree remove` already drops the entry. Now proved on a worktree whose directory went missing; forced red.
Check: skills/record-work/worktree-cleanup --self-test

## 2026-12-18 · ship-skill-scripts-as-tools · 6→7
Class: should-fix · rare · sticks
worktree-cleanup exited 0 on an unknown base, with `rev-list` failing silently per candidate. Now the base is verified (exit 2) and a failed `rev-list` sets a non-zero exit; a self-test case covers it.
Check: skills/record-work/worktree-cleanup --self-test

## 2026-12-18 · ship-skill-scripts-as-tools · 6→7
Class: should-fix · always · sticks
The scan self-test compared output only and never built changes with no checklist. It now checks the exit code and has that case.
Check: skills/find-work/scan --self-test

## 2026-12-18 · ship-skill-scripts-as-tools · 6→7
Class: nit · always · sticks
scan used `sed` against the bash/git/awk/rg constraint. Replaced by a bash read loop.

## 2026-12-18 · add-create-pull-request · 6→7
Class: should-fix · sometimes · sticks
The guard ended an `## Evidence` section at a fenced `# ` line (command output), dropping the items after it. hasProof now skips fenced lines; tested on hasProof directly, because a fence inside a quoted `--body` reaches the guard mangled by shell parsing.
Check: cmd/libretto/guard_test.go TestGuardReadsAFenceAsPartOfTheSection

## 2026-12-18 · add-create-pull-request · 6→7
Class: should-fix · sometimes · self-heals
No step owned the push, so nothing held "description before push". create-pull-request now orders it: open request → update then push; none → push then open; description passed as a literal absolute file path, since the guard reads the path as typed (this session's own PR #92 was refused for a `$V/body.md`).

## 2026-12-29 · principles · 6→7
Class: should-fix · always · sticks
The rule for when a principle settles a question lived in a file the asking phases never read. Fixed: the file they do read opens with it.

## 2026-12-29 · principles · 6→7
Class: should-fix · always · sticks
Retro read principles.md on a condition only that file could tell it. Fixed: the condition is the ledger spent, or the user asking.

## 2026-12-29 · principles · 6→7
Class: should-fix · sometimes · sticks
An overruled principle had no closing line, and a repeat asked for a check. Fixed: it closes as a one-off that names the principle; the second time it is dropped.

## 2026-12-29 · principles · 6→7
Class: should-fix · sometimes · sticks
A principle's answer reached Prior decisions looking like the user's. Fixed: it is attributed to the principle there too.

## 2026-12-29 · principles · 6→7
Class: should-fix · sometimes · sticks
The blind test needed options that were rebuilt by whoever knew the answer. Fixed: they are written down when the question is set aside.

## 2026-12-29 · principles · 6→7
Class: nit · sometimes · sticks
The test edited the principles file without the yes, and could set the same questions aside again. Fixed: one proposal, and only decisions made since.

## 2026-12-29 · principles · 6→7
Class: nit · rare · sticks
Git pairs a deleted proposal with a similar new one and hides it. Fixed: --no-renames.

## 2026-12-29 · principles · 6→7
Class: nit · always · sticks
Three skills changed without a version bump. Fixed: bumped.

## 2026-12-30 · touches · 6→7
Class: should-fix · sometimes · sticks
The line said "folders where new files go", but its syntax is that of `Governs:`, where a bare folder matches nothing inside it. It now says `dir/**`.
Check: scripts/check-payload

## 2026-12-30 · touches · 6→7
Class: should-fix · sometimes · sticks
A new rule that edits the change document silenced spec-drift's warning about staged code, which took any edit outside the checklist for the contract moving. It now leaves out the `Touches:` line and the decision log too.
Check: skills/record-work/spec-drift --self-test

## 2026-12-30 · touches · 6→7
Class: should-fix · rare · sticks
A wiring row held half of its criterion: the specs and the tests could leave the sentence and it stayed green. The rows now hold each part.
Check: scripts/check-payload

## 2026-12-30 · touches · 6→7
Class: nit · always · sticks
The flow page still said the decision log is written at phases 2 and 5, and the new entry had no shape. Both said now.

## 2026-12-30 · touches · 6→7
Class: nit · rare · sticks
An old-layout change had no place for the line. It goes in its `plan.md`.
