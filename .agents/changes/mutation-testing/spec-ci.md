# mutation-testing — ci

Targets: ci

## Outcomes

1. `make mutate` runs `scripts/mutate`: gremlins over the non-test Go files changed since
   the merge-base with `main`, only their changed lines, one call per package, each held to
   the floor `MUTATE_FLOOR` (default 80, gremlins' test efficacy). `make mutate FILES="a.go
   b.go"` mutates those whole files instead.
2. `make test` and `make gates` do not run mutation.

## Scope boundaries

**In:** `Makefile`, `scripts/mutate`, `cmd/libretto/gates_test.go`.
**Out:** the gates workflow; CI never runs mutation.

## Constraints

- gremlins is reached as `go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.9.2`,
  overridable by `GREMLINS`; no `go.mod` change.
- bash 3.2.

## Prior decisions

- **Mutation stays out of the six gates and out of CI** (assumed, 2026-12-17): it is scoped
  to a branch's diff, needs the merge-base, and takes minutes per package.

## Task breakdown

- `scripts/mutate`, the `mutate` target, three tests against a fake gremlins

## Verification criteria

- **When Go files changed since the merge-base with `main`, `make mutate` shall call
  gremlins once per changed package with `--diff <merge-base>`, `--threshold-efficacy`
  set to the floor, and an `-E` excluding every other non-test file of that package; it
  shall never target a `_test.go` file; given files, it shall mutate those files without
  `--diff`; with no Go change it shall say so and exit 0.**
  Proof: cmd/libretto/gates_test.go TestMakeMutateTargetsChangedPackages
- **If gremlins fails for any package, then `make mutate` shall still run the remaining
  packages and exit non-zero.**
  Proof: cmd/libretto/gates_test.go TestMakeMutateFailsBelowTheFloor
- **The `test` and `gates` targets shall not run mutation.**
  Proof: cmd/libretto/gates_test.go TestMakeMutateStaysOutOfTest
