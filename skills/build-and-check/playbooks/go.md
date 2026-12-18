# Playbook: go

Test: go test ./... -count=1
Lint: test -z "$(gofmt -l .)" && go vet ./...
Typecheck: go build ./...
Gates: test -z "$(gofmt -l .)" && go vet ./... && go build ./... && go test ./... -count=1
Mutation: env GOTOOLCHAIN=auto go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.9.2 unleash --test-selection --diff "$(git merge-base HEAD <base>)" --threshold-efficacy 80 ./<package>
Floor: 80
Record: libretto proof record --out <file>.mp4 -- bash -c '<Gates>'

`gofmt -l` exits zero with a list of files, so Lint tests its output, not its status.
Mutation is gremlins on the lines the branch changed, one package per run; it exits 10
under the floor, and `--threshold-efficacy` carries the floor. `go run …@version` pins the
tool without touching `go.mod`; gremlins v0.9.2 builds with Go ≥ 1.27, which
`GOTOOLCHAIN=auto` fetches for the tool alone.

Angle brackets are filled by the agent: `<base>` the branch the work forks from (`main`,
`master`, whatever it is here), `<file>` the video's path, `<Gates>` the `Gates:`
value, and the mutation placeholders with what the change touched.
