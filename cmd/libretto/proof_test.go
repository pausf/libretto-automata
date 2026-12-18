package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeTool writes an executable shell script named name into dir.
func fakeTool(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// fakeVhs stands in for vhs: it keeps a copy of the tape, writes every Output file, and
// writes FAKE_STATUS to the status file the tape names in its `# status:` comment —
// the part a real vhs does by running the shell that sources the setup script.
const fakeVhs = `cp "$1" "$FAKE_DIR/tape"
status=$(awk '/^# status: /{print substr($0, 11)}' "$1")
awk '/^Output "/{print substr($0, 9, length($0)-9)}' "$1" | while read -r o; do echo video > "$o"; done
[ -n "$FAKE_STATUS" ] && echo "$FAKE_STATUS" > "$status"
exit 0
`

// proofEnv puts a fresh bin directory first on PATH and returns it with FAKE_DIR set
// to it, so every fake logs where the test can read.
func proofEnv(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_DIR", bin)
	return bin
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestProofRecordRunsVhsOnATapeTypingTheCommand(t *testing.T) {
	bin := proofEnv(t)
	fakeTool(t, bin, "vhs", fakeVhs)
	t.Setenv("FAKE_STATUS", "0")
	dir := t.TempDir()

	out, _, err := capture(t, func() error {
		return proof(os.Stdout, os.Stderr, []string{"record", "--out", "demo.mp4", "--", "go", "test", "./...", "-run", "it's here"}, dir)
	})
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	tape := readFile(t, filepath.Join(bin, "tape"))
	mp4, gif := filepath.Join(dir, "demo.mp4"), filepath.Join(dir, "demo.gif")
	for _, want := range []string{`Output "` + mp4 + `"`, `Output "` + gif + `"`, "Type `go test ./... -run 'it'\\''s here'`"} {
		if !strings.Contains(tape, want) {
			t.Errorf("tape lacks %q:\n%s", want, tape)
		}
	}
	if !exists(mp4) || !exists(gif) {
		t.Errorf("videos not written: %s %s", mp4, gif)
	}
	if !strings.Contains(out, mp4) || !strings.Contains(out, gif) {
		t.Errorf("stdout does not name both videos: %q", out)
	}
}

func TestProofRecordFailsWhenTheRecordedCommandFails(t *testing.T) {
	bin := proofEnv(t)
	fakeTool(t, bin, "vhs", fakeVhs)
	t.Setenv("FAKE_STATUS", "3")
	dir := t.TempDir()

	_, _, err := capture(t, func() error {
		return proof(os.Stdout, os.Stderr, []string{"record", "--out", "demo.mp4", "--", "false"}, dir)
	})
	if err == nil || !strings.Contains(err.Error(), "exited 3") {
		t.Fatalf("err = %v, want one naming exit 3", err)
	}
	if !exists(filepath.Join(dir, "demo.mp4")) || !exists(filepath.Join(dir, "demo.gif")) {
		t.Error("a red run's videos were not left in place")
	}
}

func TestProofRecordWithoutVhsNamesTheInstall(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, _, err := capture(t, func() error {
		return proof(os.Stdout, os.Stderr, []string{"record", "--out", "demo.mp4", "--", "true"}, t.TempDir())
	})
	if err == nil || !strings.Contains(err.Error(), "brew install vhs") {
		t.Fatalf("err = %v, want the install line", err)
	}
}

func TestProofRecordRefusesBadArguments(t *testing.T) {
	for name, args := range map[string][]string{
		"no out":       {"record", "--", "true"},
		"not mp4":      {"record", "--out", "demo.gif", "--", "true"},
		"no command":   {"record", "--out", "demo.mp4", "--"},
		"no separator": {"record", "--out", "demo.mp4"},
		"backtick":     {"record", "--out", "demo.mp4", "--", "echo", "`id`"},
	} {
		t.Run(name, func(t *testing.T) {
			bin := proofEnv(t)
			fakeTool(t, bin, "vhs", fakeVhs)
			_, _, err := capture(t, func() error { return proof(os.Stdout, os.Stderr, args, t.TempDir()) })
			if err == nil {
				t.Fatal("accepted")
			}
			if exists(filepath.Join(bin, "tape")) {
				t.Error("vhs ran")
			}
		})
	}
}

// fakeGh answers the git-data calls proof host makes, logs each argv to gh.log and
// appends every --input body to bodies.
const fakeGh = `echo "$*" >> "$FAKE_DIR/gh.log"
prev=
for a in "$@"; do [ "$prev" = --input ] && { cat "$a" >> "$FAKE_DIR/bodies"; echo >> "$FAKE_DIR/bodies"; }; prev=$a; done
case "$*" in
  "repo view"*) echo owner/repo ;;
  *git/ref/heads/libretto-proof*) [ -n "$FAKE_HAS_BRANCH" ] || { echo 'HTTP 404: Not Found' >&2; exit 1; }; echo parentsha ;;
  *git/commits/parentsha*) echo basetree ;;
  *git/blobs*) echo blobsha ;;
  *git/trees*) echo treesha ;;
  *git/commits*) echo commitsha ;;
  *git/refs*) echo '{}' ;;
  *) echo "unexpected: $*" >&2; exit 9 ;;
esac
`

func hostRepo(t *testing.T, origin string) string {
	t.Helper()
	dir := landInit(t)
	gitLand(t, dir, "checkout", "-q", "-b", "feat/x")
	writeLand(t, dir, "a.txt", "a\n")
	gitLand(t, dir, "add", "a.txt")
	gitLand(t, dir, "commit", "-q", "-m", "a")
	gitLand(t, dir, "remote", "add", "origin", origin)
	for _, f := range []string{"demo.gif", "demo.mp4"} {
		writeLand(t, dir, f, "video "+f)
	}
	return dir
}

func runHost(t *testing.T, dir string, files ...string) (string, error) {
	t.Helper()
	out, _, err := capture(t, func() error {
		return proof(os.Stdout, os.Stderr, append([]string{"host"}, files...), dir)
	})
	return out, err
}

func TestProofHostGitHubCreatesTheOrphanBranch(t *testing.T) {
	bin := proofEnv(t)
	fakeTool(t, bin, "gh", fakeGh)
	dir := hostRepo(t, "git@github.com:owner/repo.git")

	if _, err := runHost(t, dir, "demo.gif"); err != nil {
		t.Fatalf("host: %v", err)
	}
	log := readFile(t, filepath.Join(bin, "gh.log"))
	for _, line := range strings.Split(strings.TrimSpace(log), "\n") {
		if !strings.HasPrefix(line, "api ") && !strings.HasPrefix(line, "repo view") {
			t.Errorf("a gh call outside gh api: %q", line)
		}
	}
	bodies := readFile(t, filepath.Join(bin, "bodies"))
	for _, want := range []string{`"path":"feat/x/demo.gif"`, `"parents":[]`, `"ref":"refs/heads/libretto-proof"`} {
		if !strings.Contains(bodies, want) {
			t.Errorf("bodies lack %s:\n%s", want, bodies)
		}
	}
	if strings.Contains(bodies, "base_tree") {
		t.Errorf("an orphan commit carried a base tree:\n%s", bodies)
	}
	if !strings.Contains(log, "--method POST repos/owner/repo/git/refs") {
		t.Errorf("the branch was not created:\n%s", log)
	}
}

func TestProofHostGitHubAdvancesAnExistingBranch(t *testing.T) {
	bin := proofEnv(t)
	fakeTool(t, bin, "gh", fakeGh)
	t.Setenv("FAKE_HAS_BRANCH", "1")
	dir := hostRepo(t, "https://github.com/owner/repo.git")

	if _, err := runHost(t, dir, "demo.mp4"); err != nil {
		t.Fatalf("host: %v", err)
	}
	bodies := readFile(t, filepath.Join(bin, "bodies"))
	for _, want := range []string{`"base_tree":"basetree"`, `"parents":["parentsha"]`} {
		if !strings.Contains(bodies, want) {
			t.Errorf("bodies lack %s:\n%s", want, bodies)
		}
	}
	if log := readFile(t, filepath.Join(bin, "gh.log")); !strings.Contains(log, "--method PATCH repos/owner/repo/git/refs/heads/libretto-proof") {
		t.Errorf("the branch was not advanced:\n%s", log)
	}
}

func TestProofHostGitHubPrintsEmbeds(t *testing.T) {
	bin := proofEnv(t)
	fakeTool(t, bin, "gh", fakeGh)
	dir := hostRepo(t, "git@github.com:owner/repo.git")

	out, err := runHost(t, dir, "demo.gif", "demo.mp4")
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	base := "https://github.com/owner/repo/blob/libretto-proof/feat/x/"
	for _, want := range []string{"![demo.gif](" + base + "demo.gif?raw=true)", "[demo.mp4](" + base + "demo.mp4?raw=true)"} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout lacks %s:\n%s", want, out)
		}
	}
	if strings.Contains(out, "![demo.mp4]") {
		t.Errorf("an mp4 was embedded as an image:\n%s", out)
	}
}

func TestProofHostGitLabUploadsAndPrintsMarkdown(t *testing.T) {
	bin := proofEnv(t)
	fakeTool(t, bin, "glab", `echo "$*" >> "$FAKE_DIR/glab.log"
prev=
for a in "$@"; do [ "$prev" = --input ] && cat "$a" >> "$FAKE_DIR/bodies"; prev=$a; done
echo '{"markdown":"[demo.mp4](/uploads/abc/demo.mp4)"}'
`)
	dir := hostRepo(t, "git@gitlab.com:group/repo.git")

	out, err := runHost(t, dir, "demo.mp4")
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	log := readFile(t, filepath.Join(bin, "glab.log"))
	if !strings.Contains(log, "api projects/:id/uploads") || !strings.Contains(log, "multipart/form-data; boundary=") {
		t.Errorf("not a multipart upload:\n%s", log)
	}
	if body := readFile(t, filepath.Join(bin, "bodies")); !strings.Contains(body, `filename="demo.mp4"`) || !strings.Contains(body, "video demo.mp4") {
		t.Errorf("the body does not carry the file:\n%s", body)
	}
	if strings.TrimSpace(out) != "[demo.mp4](/uploads/abc/demo.mp4)" {
		t.Errorf("stdout = %q, want the forge's markdown", out)
	}
}

func TestProofHostLeavesTheTreeAlone(t *testing.T) {
	bin := proofEnv(t)
	fakeTool(t, bin, "gh", fakeGh)
	dir := hostRepo(t, "git@github.com:owner/repo.git")
	writeLand(t, dir, "a.txt", "changed\n")
	gitLand(t, dir, "add", "a.txt")
	state := func() string {
		return gitLand(t, dir, "status", "--porcelain") + gitLand(t, dir, "rev-parse", "HEAD") +
			gitLand(t, dir, "branch", "--show-current") + gitLand(t, dir, "branch", "--list")
	}
	// Recorded outside the repository, as forge.md requires: the hosted file is deleted.
	video := filepath.Join(t.TempDir(), "demo.gif")
	writeLand(t, filepath.Dir(video), "demo.gif", "video")
	before := state()
	if _, err := runHost(t, dir, video); err != nil {
		t.Fatalf("host: %v", err)
	}
	if after := state(); after != before {
		t.Errorf("the repository moved:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestProofHostRefusesUnknownForgeOrMissingFile(t *testing.T) {
	cases := map[string]struct {
		origin string
		file   string
		detach bool
	}{
		"unknown forge": {origin: "git@example.org:x/y.git", file: "demo.gif"},
		"missing file":  {origin: "git@github.com:owner/repo.git", file: "nope.gif"},
		"detached HEAD": {origin: "git@github.com:owner/repo.git", file: "demo.gif", detach: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			bin := proofEnv(t)
			fakeTool(t, bin, "gh", fakeGh)
			fakeTool(t, bin, "glab", `echo "$*" >> "$FAKE_DIR/glab.log"`)
			dir := hostRepo(t, c.origin)
			if c.detach {
				gitLand(t, dir, "checkout", "-q", "--detach")
			}
			if _, err := runHost(t, dir, c.file); err == nil {
				t.Fatal("accepted")
			}
			if exists(filepath.Join(bin, "gh.log")) || exists(filepath.Join(bin, "glab.log")) {
				t.Error("a forge was called")
			}
		})
	}
}

func TestProofNeedsNoPayload(t *testing.T) {
	if needsPayload([]string{"proof"}) {
		t.Fatal("proof reads the project, not the payload tree")
	}
}

func TestProofHostDeletesWhatItHosted(t *testing.T) {
	for _, forgeCase := range []struct{ origin, tool, body string }{
		{"git@github.com:owner/repo.git", "gh", fakeGh},
		{"git@gitlab.com:group/repo.git", "glab", `echo '{"markdown":"[f](/uploads/abc/f)"}'`},
	} {
		t.Run(forgeCase.tool, func(t *testing.T) {
			bin := proofEnv(t)
			fakeTool(t, bin, forgeCase.tool, forgeCase.body)
			dir := hostRepo(t, forgeCase.origin)
			out := t.TempDir()
			writeLand(t, out, "a.gif", "a")
			writeLand(t, out, "a.mp4", "a")
			if _, err := runHost(t, dir, filepath.Join(out, "a.gif"), filepath.Join(out, "a.mp4")); err != nil {
				t.Fatalf("host: %v", err)
			}
			for _, f := range []string{"a.gif", "a.mp4"} {
				if exists(filepath.Join(out, f)) {
					t.Errorf("%s was hosted and not deleted", f)
				}
			}

			writeLand(t, out, "b.gif", "b")
			if _, err := runHost(t, dir, "--keep", filepath.Join(out, "b.gif")); err != nil {
				t.Fatalf("host --keep: %v", err)
			}
			if !exists(filepath.Join(out, "b.gif")) {
				t.Error("--keep deleted the file")
			}
		})
	}
}

func TestProofHostKeepsEverythingOnFailure(t *testing.T) {
	cases := []struct{ name, origin, tool, body string }{
		// GitHub: the second blob upload fails.
		{"github", "git@github.com:owner/repo.git", "gh", `case "$*" in
  "repo view"*) echo owner/repo ;;
  *git/ref/heads/*) exit 1 ;;
  *git/blobs*) n=$(cat "$FAKE_DIR/n" 2>/dev/null || echo 0); n=$((n+1)); echo $n > "$FAKE_DIR/n"
    [ $n -ge 2 ] && { echo 'HTTP 422' >&2; exit 1; }; echo blobsha ;;
  *) echo sha ;;
esac`},
		// GitLab: the second upload fails after the first printed its markdown.
		{"gitlab", "git@gitlab.com:group/repo.git", "glab", `n=$(cat "$FAKE_DIR/n" 2>/dev/null || echo 0); n=$((n+1)); echo $n > "$FAKE_DIR/n"
[ $n -ge 2 ] && { echo 'HTTP 413' >&2; exit 1; }
echo '{"markdown":"[f](/uploads/abc/f)"}'`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bin := proofEnv(t)
			fakeTool(t, bin, c.tool, c.body)
			dir := hostRepo(t, c.origin)
			out := t.TempDir()
			writeLand(t, out, "first.gif", "a")
			writeLand(t, out, "second.mp4", "b")
			_, err := runHost(t, dir, filepath.Join(out, "first.gif"), filepath.Join(out, "second.mp4"))
			if err == nil {
				t.Fatal("a failed upload reported success")
			}
			if !strings.Contains(err.Error(), "second.mp4") {
				t.Errorf("the error does not name the file: %v", err)
			}
			for _, f := range []string{"first.gif", "second.mp4"} {
				if !exists(filepath.Join(out, f)) {
					t.Errorf("%s was deleted although hosting failed", f)
				}
			}
		})
	}
}
