package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The workflow and the Makefile are read as text rather than parsed.
//
// A YAML dependency added to assert on a config file is a dependency added to check a
// checker, and this repository puts a new dependency behind an ask. What these tests
// need is "does this command appear", which is a substring question.

func repoFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", rel))
	if err != nil {
		t.Fatalf("reading %s: %v", rel, err)
	}
	return string(data)
}

// gates are the six AGENTS.md names, as the substrings that identify each one in a
// script. Kept here so both the workflow test and the Makefile test compare against
// one list rather than two that agree today.
var gates = []string{
	"gofmt -l .",
	"go vet ./...",
	"go test ./... -count=1",
	"scripts/check-payload",
	"spec-drift --self-test",
	"spec-drift --anchors",
}

func TestWorkflowRunsEveryGateAgentsNames(t *testing.T) {
	workflow := repoFile(t, ".github/workflows/gates.yml")

	for _, gate := range gates {
		if !strings.Contains(workflow, gate) {
			t.Errorf("the workflow does not run %q — AGENTS.md names six gates and CI must run all of them", gate)
		}
	}
}

// A workflow that can write is a workflow that can be made to write. Nothing here
// pushes, comments or commits, so nothing here needs more than read.
func TestWorkflowIsReadOnly(t *testing.T) {
	workflow := repoFile(t, ".github/workflows/gates.yml")

	if !strings.Contains(workflow, "contents: read") {
		t.Error("the workflow does not declare read-only contents permission")
	}
	for _, forbidden := range []string{"contents: write", "pull-requests: write", "packages: write"} {
		if strings.Contains(workflow, forbidden) {
			t.Errorf("the workflow asks for %q — nothing in it writes", forbidden)
		}
	}
}

// The one that fails open, and therefore the one that gets a real check rather than a
// substring.
//
// `gofmt -l` prints the unformatted files and exits **zero**. A step written as
// `run: gofmt -l .` is green on a repository nobody has formatted — the gate is
// present, named in the summary, and asserting nothing. So the step has to test the
// output, and this test proves the command it uses actually fails on bad input rather
// than trusting that it reads correctly.
func TestGofmtStepFailsOnUnformattedOutput(t *testing.T) {
	workflow := repoFile(t, ".github/workflows/gates.yml")

	// The step must do something with gofmt's output. A bare invocation is the bug.
	var step string
	for _, line := range strings.Split(workflow, "\n") {
		if strings.Contains(line, "gofmt -l .") {
			step = strings.TrimSpace(line)
		}
	}
	if step == "" {
		t.Fatal("no gofmt step in the workflow")
	}
	if strings.HasSuffix(step, "gofmt -l .") {
		t.Fatalf("the gofmt step is %q — gofmt -l exits zero with a list of unformatted files, so this passes on an unformatted repository", step)
	}

	// And the shell the step uses must genuinely fail on a listing. Proving the
	// command rather than the YAML: the same construction is run here against a file
	// that is deliberately misformatted.
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.go")
	if err := os.WriteFile(bad, []byte("package p\nfunc  F( ) {\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", "-c", `test -z "$(gofmt -l .)"`)
	cmd.Dir = dir
	if err := cmd.Run(); err == nil {
		t.Error("the guard construction passed on an unformatted file — it would pass in CI too")
	}

	if err := exec.Command("gofmt", "-w", bad).Run(); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command("bash", "-c", `test -z "$(gofmt -l .)"`)
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		t.Errorf("the guard construction failed on a formatted file: %v", err)
	}
}

// Two lists that agree today is exactly the arrangement that stops agreeing without
// anybody noticing. `make gates` and the workflow run the same six commands, and this
// is what keeps that true after somebody adds a seventh to one of them.
func TestMakeGatesMatchesTheWorkflow(t *testing.T) {
	makefile := repoFile(t, "Makefile")

	// The recipe is the tab-indented run of lines under `gates:`. Splitting on blank
	// lines looked simpler and was wrong — a comment above the target owns the block.
	var recipe strings.Builder
	inTarget := false
	for _, line := range strings.Split(makefile, "\n") {
		switch {
		case strings.HasPrefix(line, "gates:"):
			inTarget = true
		case inTarget && strings.HasPrefix(line, "\t"):
			recipe.WriteString(line + "\n")
		case inTarget:
			inTarget = false
		}
	}
	target := recipe.String()
	if target == "" {
		t.Fatal("no `gates` target in the Makefile, or it has no recipe")
	}

	for _, gate := range gates {
		if !strings.Contains(target, gate) {
			t.Errorf("`make gates` does not run %q — the workflow does, and the two must be one list", gate)
		}
	}

	if !strings.Contains(makefile, ".PHONY") || !strings.Contains(makefilePhony(makefile), "gates") {
		t.Error("`gates` is missing from .PHONY — a file of that name would silently disable the target")
	}
}

func makefilePhony(makefile string) string {
	for _, line := range strings.Split(makefile, "\n") {
		if strings.HasPrefix(line, ".PHONY:") {
			return line
		}
	}
	return ""
}

// A release is the one moment where "the gates were green earlier" is not good enough, so the
// target invokes them rather than trusting a previous run.
func TestReleaseTargetRunsTheGatesFirst(t *testing.T) {
	body := releaseRecipe(t)

	if !strings.Contains(body, "$(MAKE) --no-print-directory gates") {
		t.Errorf("the release target does not run the gates:\n%s", body)
	}
	// Before the release is created, not after. Publishing first and checking second would put
	// out a Release page a failing gate then disowns.
	if strings.Index(body, "gates") > strings.Index(body, "gh release create") {
		t.Error("the gates run after the release is created")
	}
}

// **Gone with the design: nothing is attached to a release.** The payload ships inside the Go
// module, so there is no tarball to build, no checksum to publish and no per-platform binary —
// `go install` brings all of it down and GOSUMDB verifies it. Two tests went with those: one
// pinning the tarball's contents, one holding the Makefile's asset names against the names Go
// fetched.

// `gh release create` creates the tag itself when it is not on the remote, at the default
// branch's HEAD. Without --verify-tag, running the target before pushing the tag produces a
// second tag with your name on it pointing somewhere you did not choose — and yours is the one
// that loses.
func TestReleaseVerifiesTheTagRatherThanCreatingIt(t *testing.T) {
	body := releaseRecipe(t)

	if !strings.Contains(body, "--verify-tag") {
		t.Errorf("gh release create is not passed --verify-tag:\n%s", body)
	}
}

// releaseRecipe is the `release` target's body, from the Makefile.
func releaseRecipe(t *testing.T) string {
	t.Helper()
	makefile := repoFile(t, "Makefile")

	_, after, ok := strings.Cut(makefile, "\nrelease:\n")
	if !ok {
		t.Fatal("the Makefile has no release target")
	}
	// A recipe ends at the first line that is neither indented nor blank.
	var body []string
	for _, line := range strings.Split(after, "\n") {
		if line != "" && !strings.HasPrefix(line, "\t") && !strings.HasPrefix(line, " ") {
			break
		}
		body = append(body, line)
	}
	return strings.Join(body, "\n")
}

// The promise this replaces was prose: "on every push and every pull request", written
// in the spec and asserted by nothing. It was reversed without a gate going red, and
// the cost was three runs sitting on one apt step for over an hour each while the
// pull_request run of the same commit went green in 1m17s.
//
// What the repository actually needs is coverage without duplication: every commit
// reaches the gates exactly once. `pull_request` already fires on each push to a branch
// with an open request, so `push` narrows to main rather than doubling every branch.
func TestWorkflowCoversEveryCommitExactlyOnce(t *testing.T) {
	workflow := repoFile(t, ".github/workflows/gates.yml")

	if !strings.Contains(workflow, "pull_request:") {
		t.Error("the workflow does not run on pull_request — a branch would reach the gates only after merge")
	}
	if !strings.Contains(workflow, "branches: [main]") {
		t.Error("push is not narrowed to main — every commit on a branch with an open request runs the six gates twice")
	}
	if !strings.Contains(workflow, "cancel-in-progress: true") {
		t.Error("no cancel-in-progress — pushing again queues a second run behind one whose result nobody wants")
	}
	if !strings.Contains(workflow, "timeout-minutes:") {
		t.Error("no timeout — GitHub's default is six hours, and a hung step spends all of it unobserved")
	}
}

// `apt-get install ripgrep` is what the workflows used to run, and the runner's default
// mirror — azure.archive.ubuntu.com — stopped answering. apt retries an unreachable
// mirror rather than failing, so the step hung: over an hour before a timeout existed,
// and a 3-minute red with a log full of `Ign:` once one did. Observed on run
// 32233763307, which is what turned the mirror from a suspect into the cause.
//
// The upstream musl binary needs no mirror and no package index. Asserted because a
// future edit reaching for apt is the natural thing to do and reintroduces the hang.
func TestWorkflowsInstallRipgrepWithoutApt(t *testing.T) {
	for _, name := range []string{".github/workflows/gates.yml", ".github/workflows/release.yml"} {
		workflow := repoFile(t, name)
		// The comment above the step names `apt-get` to say why it is not used. A
		// substring test that reads comments reports the explanation as the offence.
		commands := uncommented(workflow)

		if strings.Contains(commands, "apt-get") {
			t.Errorf("%s installs through apt — the runner's default mirror hangs rather than failing", name)
		}
		if !strings.Contains(commands, "releases/download/${RG_VERSION}") {
			t.Errorf("%s does not fetch the pinned ripgrep release binary", name)
		}
		if strings.Contains(commands, "releases/latest") {
			t.Errorf("%s tracks the latest ripgrep release — an unpinned third party choosing what runs in CI", name)
		}
	}
}

// uncommented drops YAML comment lines, so a test asserting on what a workflow RUNS is
// not answered by what it EXPLAINS.
func uncommented(workflow string) string {
	var kept []string
	for _, line := range strings.Split(workflow, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// makeRecipe is the tab-indented run of lines under `<target>:`.
func makeRecipe(makefile, target string) string {
	var recipe strings.Builder
	in := false
	for _, line := range strings.Split(makefile, "\n") {
		switch {
		case strings.HasPrefix(line, target+":"):
			in = true
		case in && strings.HasPrefix(line, "\t"):
			recipe.WriteString(line + "\n")
		case in:
			in = false
		}
	}
	return recipe.String()
}

// mutateRepo is a main branch with two packages, and a branch that changes one file of
// each, a test file and a README — what scripts/mutate has to sort into gremlins calls.
func mutateRepo(t *testing.T) (dir, base string) {
	t.Helper()
	dir = landInit(t)
	gitLand(t, dir, "checkout", "-q", "-b", "main")
	writeLand(t, dir, "pkg/a/a.go", "package a\n")
	writeLand(t, dir, "pkg/a/b.go", "package a\n")
	writeLand(t, dir, "pkg/a/a_test.go", "package a\n")
	writeLand(t, dir, "pkg/c/c.go", "package c\n")
	gitLand(t, dir, "add", "-A")
	gitLand(t, dir, "commit", "-q", "-m", "base")
	base = strings.TrimSpace(gitLand(t, dir, "rev-parse", "HEAD"))
	gitLand(t, dir, "checkout", "-q", "-b", "feat")
	writeLand(t, dir, "pkg/a/a.go", "package a\n\nvar X = 1\n")
	writeLand(t, dir, "pkg/a/a_test.go", "package a\n\nvar Y = 1\n")
	writeLand(t, dir, "pkg/c/c.go", "package c\n\nvar Z = 1\n")
	writeLand(t, dir, "README.md", "x\n")
	gitLand(t, dir, "add", "-A")
	gitLand(t, dir, "commit", "-q", "-m", "change")
	return dir, base
}

// runMutate runs scripts/mutate in dir against a fake gremlins that logs one line per
// call and exits 10 — gremlins' below-the-floor code — for a path named in failFor.
func runMutate(t *testing.T, dir, failFor string, files ...string) (calls []string, out string, err error) {
	t.Helper()
	script, _ := filepath.Abs(filepath.Join("..", "..", "scripts", "mutate"))
	log := filepath.Join(t.TempDir(), "calls")
	fake := filepath.Join(t.TempDir(), "gremlins")
	body := "#!/bin/bash\necho \"$*\" >> '" + log + "'\necho \"${FAKE_SAYS:-}\"\n" +
		"for a in \"$@\"; do [ \"$a\" = '" + failFor + "' ] && exit 10; done\nexit 0\n"
	if err := os.WriteFile(fake, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", append([]string{script}, files...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GREMLINS="+fake, "GIT_CONFIG_GLOBAL=/dev/null")
	b, err := cmd.CombinedOutput()
	logged, _ := os.ReadFile(log)
	for _, l := range strings.Split(strings.TrimSpace(string(logged)), "\n") {
		if l != "" {
			calls = append(calls, l)
		}
	}
	return calls, string(b), err
}

func TestMakeMutateTargetsChangedPackages(t *testing.T) {
	dir, base := mutateRepo(t)
	calls, out, err := runMutate(t, dir, "")
	if err != nil {
		t.Fatalf("mutate failed: %v\n%s", err, out)
	}
	if len(calls) != 2 {
		t.Fatalf("want one gremlins call per changed package, got %d:\n%s", len(calls), strings.Join(calls, "\n"))
	}
	a, c := calls[0], calls[1]
	for _, call := range calls {
		for _, want := range []string{"unleash", "--diff " + base, "--threshold-efficacy 80", "-E / "} {
			if !strings.Contains(call, want) {
				t.Errorf("call lacks %q: %s", want, call)
			}
		}
		if strings.Contains(call, "_test.go") {
			t.Errorf("a test file reached gremlins: %s", call)
		}
	}
	if !strings.HasSuffix(a, " ./pkg/a") || !strings.Contains(a, `-E ^b\.go$`) || strings.Contains(a, `a\.go`) {
		t.Errorf("pkg/a must be mutated with b.go excluded and a.go kept: %s", a)
	}
	if !strings.HasSuffix(c, " ./pkg/c") || strings.Contains(c, "-E ^") {
		t.Errorf("pkg/c has no other file to exclude: %s", c)
	}

	calls, out, err = runMutate(t, dir, "", "pkg/a/b.go")
	if err != nil || len(calls) != 1 {
		t.Fatalf("given a file: err %v, calls %q\n%s", err, calls, out)
	}
	if strings.Contains(calls[0], "--diff") || !strings.Contains(calls[0], `-E ^a\.go$`) || !strings.HasSuffix(calls[0], " ./pkg/a") {
		t.Errorf("a named file is mutated whole, its siblings excluded: %s", calls[0])
	}

	gitLand(t, dir, "checkout", "-q", "main")
	calls, out, err = runMutate(t, dir, "")
	if err != nil || len(calls) != 0 || !strings.Contains(out, "nothing to mutate") {
		t.Errorf("no Go change: err %v, calls %q, out %q", err, calls, out)
	}
}

func TestMakeMutateFailsBelowTheFloor(t *testing.T) {
	dir, _ := mutateRepo(t)
	calls, out, err := runMutate(t, dir, "./pkg/a")
	if err == nil {
		t.Fatalf("a package under the floor passed:\n%s", out)
	}
	if len(calls) != 2 {
		t.Errorf("the packages after the failing one did not run: %q", calls)
	}
	if !strings.Contains(out, "pkg/a") {
		t.Errorf("the failing package is not named:\n%s", out)
	}
}

func TestMakeMutateStaysOutOfTest(t *testing.T) {
	makefile := repoFile(t, "Makefile")
	if !strings.Contains(makeRecipe(makefile, "mutate"), "scripts/mutate") {
		t.Error("`make mutate` does not run scripts/mutate")
	}
	if !strings.Contains(makefilePhony(makefile), "mutate") {
		t.Error("`mutate` is missing from .PHONY")
	}
	for _, target := range []string{"test", "gates", "test-short"} {
		if r := makeRecipe(makefile, target); strings.Contains(r, "mutate") || strings.Contains(r, "gremlins") {
			t.Errorf("`make %s` runs mutation:\n%s", target, r)
		}
	}
}

// gremlins v0.9.2 exits 0 on a diff with no mutant ("Test efficacy: 0.00% (0/0)",
// observed 2026-12-17). A gremlins that fails 0/0 on the floor is simulated here: the
// script passes that package and still fails a package that was really under it.
func TestMakeMutatePassesAPackageWithNoMutant(t *testing.T) {
	dir, _ := mutateRepo(t)
	t.Setenv("FAKE_SAYS", "No mutant was tested.")
	calls, out, err := runMutate(t, dir, "./pkg/a")
	if err != nil || len(calls) != 2 || strings.Contains(out, "under the floor") {
		t.Errorf("a package with nothing to mutate failed: err %v, calls %q\n%s", err, calls, out)
	}
	t.Setenv("FAKE_SAYS", "Test efficacy: 50.00% (1/2)")
	if _, out, err := runMutate(t, dir, "./pkg/a"); err == nil {
		t.Errorf("a package under the floor passed:\n%s", out)
	}
}
