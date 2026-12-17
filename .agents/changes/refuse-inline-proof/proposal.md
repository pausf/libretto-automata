# refuse-inline-proof

Tracker: none
Targets: payload
Durable decisions: the one under Prior decisions below

## The ask, verbatim

> `spec-drift --ears` accepts an inline `Proof:` on a criterion, but `--anchors` ignores
> it. Make both agree (pick the right behaviour from the payload spec; test first, seen
> red).

(Relayed 2026-12-17 from a trial run of `/libretto-attacca` on a throwaway Go project. Its
change document wrote `- When …, Total shall … Proof: calc_test.go TestTotalAppliesDiscount`
on one line; `--anchors` went green having resolved none of the three citations.)

## Reading

A bug in a gate: a false green. `criteria_of` folds the inline `Proof:` into the criterion
text, finds `shall`, and `--ears` passes it. `proofs_of` reads only lines that *start*
with `Proof:`, so `--anchors` never resolves the citation — an invented test name on that
line passes both. The payload spec already says where a citation lives: "a criterion is a
column-0 bullet under the criteria heading … Its `Proof:` survives the continuation lines
beneath it" — its own line, under the bullet. So the agreeing behaviour is refusal, not
reading.

## Decision log

### Session 2026-12-17
- Q: read the inline citation, or refuse it? → A: refuse it. Reading it means `proofs_of`
  accepts `Proof:` mid-line, and every spec here mentions `` `Proof:` `` in prose; the
  payload spec places the citation on its own line (assumed)
- Q: hard in capability specs too, or only in change deltas like EARS? → A: both. The EARS
  softness exists for 545 criteria that predate the syntax; no capability spec here holds
  an inline citation today (measured), and one that did would be the same false green
  (assumed)
- Q: what counts as inline? → A: `Proof:` at the start of the folded text or after
  whitespace, followed by a token — a backticked `` `Proof:` `` is prose naming the
  anchor, not a citation (assumed)

## Outcomes

1. `spec-drift --ears`, and so `--anchors`, fails a verification criterion that carries a
   citation inline, naming the file, in change documents and capability specs alike.
2. A criterion that mentions `` `Proof:` `` in backticks is not affected.
3. `write-spec` says the citation goes on its own line under the bullet.

## Scope boundaries

**In:** `skills/record-work/spec-drift`, `skills/write-spec/SKILL.md`,
`scripts/check-payload`.

**Out, named:**
- reading inline citations into `--anchors` — lost in the decision log
- `--trace`'s unproven list, which already reports such a criterion as unproven and stays a
  map that never fails

## Constraints

- bash, `rg`, `awk` — the script's existing dependencies, nothing new.
- `--anchors` output on a tree with no inline citation does not move by a byte. **Unproven
  by any self-test** — the existing byte-identical cases call the modified `ears()` on both
  sides. Checked once, by diffing `--anchors` on this tree before and after, recorded on the
  box's closing line.

## Prior decisions

- **A `Proof:` citation lives on its own line under its criterion; one written inline is
  refused, not read** (2026-12-17, assumed). Reading it would make `proofs_of` match
  `Proof:` mid-line, where every spec mentions the anchor in prose. If wrong: `proofs_of`
  grows an inline branch that skips backticked mentions, and this check goes.

## Task breakdown

- spec-drift refuses an inline citation in `--ears` and `--anchors`
- write-spec states where a citation goes

## Verification criteria

- **If** a verification criterion's text, in a change document or a capability spec,
  carries `Proof:` at its start or after whitespace followed by a token, **then**
  `spec-drift --ears` **shall** exit 1 and print an `INLINE PROOF` line naming the file.
  Proof: skills/record-work/spec-drift --self-test
- **When** `spec-drift --ears` fails on an inline citation, `spec-drift --anchors` **shall**
  exit 1 on the same tree.
  Proof: skills/record-work/spec-drift --self-test
- **Where** every `Proof:` in a criterion's text is immediately preceded by a backtick — the
  anchor named as `` `Proof:` `` — `spec-drift` **shall not** read it as an inline citation.
  A `Proof:` after whitespace inside a longer backtick span is read as inline.
  Proof: skills/record-work/spec-drift --self-test
- **If** a capability spec — not a change document — holds a criterion with an inline
  citation, **then** `spec-drift --ears` **shall** exit 1 on it too, unlike a missing `shall`
  there, which only warns.
  Proof: skills/record-work/spec-drift --self-test
- The `write-spec` skill **shall** state that a `Proof:` citation goes on its own line under
  its criterion, pinned by a `check_wiring` row on `on its own line under`.
  Proof: scripts/check-payload
- The `write-spec` skill **shall** state that `--anchors` fails a citation written inline,
  pinned by a `check_wiring` row on `fails one written inline`. **Ceiling named:** both rows
  prove the sentences are present, not that a writer follows them; the gate is what holds.
  Proof: scripts/check-payload

## Approach

### Summary

One predicate in `spec-drift`, called from `ears()` before the EARS test, its own counter
and closing line; self-test cases through the real predicate and one temporary repository
run under both flags. One sentence in `write-spec`, one `check_wiring` row.

### Technical context

`criteria_of` already yields each criterion's folded text, inline citation included;
`ears()` loops over it for both scopes. `--anchors` is `anchors_and_ears`, which calls
`ears()`, so failing there fails both flags with no new wiring. Blast radius: the files
under *In*.

### The approach

`is_inline_proof <text>` — `rg -q '(^|\s)Proof:\s+\S' <<< "$1"` — a here-string, never a pipe into `rg -q`, which `pipefail` reads as no match on SIGPIPE —, through `rg`,
the engine the script already requires (a backtick before `Proof:` is not whitespace, so
`` `Proof:` `` does not match). In `ears()`, per criterion, in **both** scopes and before
the scope branch: an inline citation prints `  INLINE PROOF  <file> — <text>` and counts
into `inline`; the EARS check then runs as before. Closing lines: the "every criterion in a
change delta is falsifiable" line prints only when `bad` and `inline` are both 0; when
`inline > 0` it prints `spec-drift: <n> criterion(a) cite a Proof: inline — put each on its
own line under the bullet` and returns 1, after the `NOT EARS` closing line when both
fire.
Self-test: `want` cases through `is_inline_proof` (inline mid-text, at the start, the
backticked anchor, and a `Proof:` after whitespace inside a longer backtick span), and two
temporary repositories — one with the inline citation in a change document, one in a
capability spec — each run under `--ears` and `--anchors` and expected to exit 1 with an
`INLINE PROOF` line naming the file.

### The alternatives it beat

| Considered | Why it lost |
|---|---|
| `proofs_of` also reads inline citations | `Proof:` appears mid-line in prose across every spec; a reader for it is a parser for backticks, and the spec already fixes the citation's place |
| refuse only in change deltas (the payload spec's "hard on deltas, a warning on capability specs" stays true of the `shall` marker; the landing amends that paragraph to say an inline citation fails in both) | a capability spec with an inline citation is the same false green, and none exists to migrate |
| a new `--inline` mode | a seventh gate by another name; the defect is about whether a criterion is real, which is `--ears`' question |

### Risks

| Risk | Caught by |
|---|---|
| a prose criterion mentioning Proof: unbackticked fails | the measurement: none in this repository; the message says what to do |
| the clean-tree byte-identical self-test cases move | they compare `--anchors` to the sections it calls, so a new line printed only on failure leaves them equal |

### Validation and rollback

Self-test cases written and seen red before the predicate exists. Rollback: one revert.

## Checklist

- [x] spec-drift refuses an inline citation under `--ears` and `--anchors`, in both scopes, the backticked anchor spared, seen red first · Closes: the four `spec-drift --self-test` criteria above
  Evidence: spec-drift --self-test 10 new cases red (is_inline_proof undefined, both scopes exit 0), then all checks passed; --anchors on this tree byte-identical before and after · Mutation: not run — bash, gremlins reads Go only
- [x] write-spec says where a citation goes and that it fails inline, with its two check-payload rows · Closes: the two `scripts/check-payload` criteria above
  Evidence: scripts/check-payload — both rows red (no such sentence), then green; write-spec at 580/580 lines, version 2.5 · Mutation: not run — prose
- [ ] land the delta onto payload, amending its "hard on deltas, a warning on capability specs" paragraph for inline citations · waits on boxes 1–2
