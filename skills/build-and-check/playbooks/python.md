# Playbook: python

Test: pytest
Lint: ruff check . && ruff format --check .
Typecheck: mypy .
Gates: ruff check . && ruff format --check . && mypy . && pytest
Mutation: mutmut run "<module>*" && mutmut results
Floor: 80
Record: libretto proof record --out <file>.mp4 -- bash -c '<Gates>'

Mutation is mutmut 3: `mutmut run` takes mutant-name patterns, so `"<module>*"` scopes the
run to a touched module, and `mutmut results` lists the survivors. mutmut has no floor flag:
the score is killed over killed plus survived, counted from its results.

Angle brackets are filled by the agent: `<file>` the video's path, `<Gates>` the `Gates:`
value, and the mutation placeholders with what the change touched.
