# Playbook: typescript-pnpm

Test: pnpm test
Lint: pnpm lint
Typecheck: pnpm exec tsc --noEmit
Gates: pnpm lint && pnpm exec tsc --noEmit && pnpm test
Mutation: pnpm exec stryker run --mutate <touched files, comma-separated>
Floor: 60
Record: libretto proof record --out <file>.mp4 -- bash -c '<Gates>'

Mutation is StrykerJS (`@stryker-mutator/core`): `--mutate` takes files or `file:start-end`
line ranges, so the touched lines alone can be named. The floor lives in the project's
Stryker config as `thresholds.break`, which makes the run exit 1 below it — set it to
this Floor. A web app's functional video is a browser recording (CDP
`Page.startScreencast`), not this terminal one.

Angle brackets are filled by the agent: `<file>` the video's path, `<Gates>` the `Gates:`
value, and the mutation placeholders with what the change touched.
