# enforce-checks — payload

Targets: payload

## Outcomes

1. `retro` turns every lesson that recurs or states a hard rule into a check — a test, a
   lint rule, a hook or a CLI refusal — and the ledger entry gains a `Check:` line naming
   it. A prose-only resolution is debt, and `libretto lessons --check` reports it.
2. `record-work` asks, before the landing, whether the change's own ledger entries need a
   check, and runs `libretto lessons --check` where the binary is on PATH.
3. `forge.md` says the Demo rule is enforced by `libretto guard` where the hook is
   installed, gives `libretto guard install`, and says `proof host` deletes the files it
   hosted, so videos are recorded into a temp directory, never inside the repository.
4. `build-and-check` commits the change folder before anything else touches it, records
   proof videos outside the repository, and updates `.agents/user-map.md` in the same
   commit as a change a user can see.
5. `write-spec` reads `.agents/user-map.md` for a change a user can see.

## Scope boundaries

**In:** `skills/retro/SKILL.md`, `skills/record-work/SKILL.md`, `skills/record-work/forge.md`,
`skills/build-and-check/SKILL.md`, `skills/write-spec/SKILL.md`, `scripts/check-payload`.
**Out:** any new skill, agent or command; `evidence`'s capture rule (unchanged — capture
stays one append, the conversion happens when the lesson is spent).

## Constraints

- A skill names only installed tools: `libretto` is referenced as a binary "where it is on
  PATH", never `scripts/` or `docs/`.
- Each new sentence gets one `check_wiring` row; no row for anything else.

## Prior decisions

- **A correction that recurs or states a hard rule is spent as a check, not as prose**
  (Pau, 2026-12-17, after Lauren's «every correction becomes an automatic check»). The
  one-off class survives: not every mistake is worth a test. A recorded convention with no
  check is debt, counted by `libretto lessons`, dated from 2026-12-17.
- **The user map is prose kept by the flow, with no check** (assumed, 2026-12-17): which
  change is user-visible is a reading, not a path match.

## Task breakdown

- retro: classification, the `Check:` line, the report
- record-work: one paragraph before the landing
- forge.md: the guard and the cleanup
- build-and-check: change folder first, videos outside the repo, user map
- write-spec: read the user map
- check-payload rows

## Verification criteria

Every row is wiring: it pins a sentence in a skill, never that a session obeys it.

- **retro shall require a check — test, lint rule, hook or CLI refusal — for a lesson that
  recurs or states a hard rule, and a `Check:` line naming it.**
  Proof: scripts/check-payload
- **retro shall name `libretto lessons --check` as the debt report.**
  Proof: scripts/check-payload
- **record-work shall ask whether the change's ledger entries need a check before the
  landing.**
  Proof: scripts/check-payload
- **forge.md shall name `libretto guard install` as the enforcement of the Demo rule.**
  Proof: scripts/check-payload
- **forge.md shall say that `proof host` deletes the files it hosted and that videos are
  recorded outside the repository.**
  Proof: scripts/check-payload
- **build-and-check shall commit the change folder before anything else touches it.**
  Proof: scripts/check-payload
- **build-and-check shall update `.agents/user-map.md` in the same commit as a change a
  user can see.**
  Proof: scripts/check-payload
- **write-spec shall read `.agents/user-map.md` for a change a user can see.**
  Proof: scripts/check-payload
