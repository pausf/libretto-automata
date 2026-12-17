# review-classification — review-project

Targets: review-project

## Outcomes

1. Each of the five lenses opens every finding with `<severity> · <frequency> · <healing> ·
   <file>:<line>` — `blocks`/`should-fix`/`nit`, `always`/`sometimes`/`rare`,
   `self-heals`/`sticks`. Security and reliability map their skill's scale: critical and
   high are `blocks`, medium `should-fix`, low `nit`. Every lens carries the three
   spec-free definitions — `blocks`: the change should not merge with it; `should-fix`: a
   real defect that can wait for a follow-up; `nit`: real and marginal — and design, tests
   and intent judge on them alone.

## Scope boundaries

**In:** `agents/review-lens-*.md`.
**Out:** the relay — five reports, attributed, never reranked; the lens skills' own scales.

## Constraints

- The header stays one line split on ` · `.

## Prior decisions

- **Lenses classify; the relay does not reorder** (assumed, 2026-12-17). review-project's
  "never reranked against each other" stands — a classification inside a lens is not a
  ranking across lenses.

## Task breakdown

- the header and the mapping sentence in each lens

## Verification criteria

- **Each lens shall open every finding with `<severity> · <frequency> · <healing> ·
  <file>:<line>`.**
  Proof: scripts/check-payload
- **The security and reliability lenses shall map critical and high to `blocks`, medium to
  `should-fix`, low to `nit`.**
  Proof: scripts/check-payload
- **Each lens shall carry the definitions of `blocks`, `should-fix` and `nit` that need no
  change document.**
  Proof: scripts/check-payload
