# Playbook: rust

Test: cargo test
Lint: cargo fmt --check && cargo clippy --all-targets -- -D warnings
Typecheck: cargo check --all-targets
Gates: cargo fmt --check && cargo clippy --all-targets -- -D warnings && cargo test
Mutation: git diff "$(git merge-base HEAD <base>)" > "$TMPDIR/mutants.diff" && cargo mutants --in-diff "$TMPDIR/mutants.diff"
Floor: 100
Record: libretto proof record --out <file>.mp4 -- bash -c '<Gates>'

Mutation is cargo-mutants: `--in-diff` tests only the mutants that overlap the diff. It has
no score floor — it exits 2 when any mutant was missed — so the floor is 100: every survivor
is killed by a test, or justified in one line and marked `#[mutants::skip]`, which takes
it out of the count.

Angle brackets are filled by the agent: `<base>` the branch the work forks from (`main`,
`master`, whatever it is here), `<file>` the video's path, `<Gates>` the `Gates:`
value, and the mutation placeholders with what the change touched.
