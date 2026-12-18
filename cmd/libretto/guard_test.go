package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runGuard feeds one Bash command to the hook as Claude Code would, from cwd.
func runGuard(t *testing.T, cwd, command string) (int, string) {
	t.Helper()
	in, _ := json.Marshal(map[string]any{
		"hook_event_name": "PreToolUse",
		"tool_name":       "Bash",
		"cwd":             cwd,
		"tool_input":      map[string]string{"command": command},
	})
	var ew bytes.Buffer
	code := guardHook(bytes.NewReader(in), &ew)
	return code, ew.String()
}

const demoBody = "## Demo\n\n![gates.gif](https://github.com/o/r/blob/libretto-proof/b/gates.gif?raw=true)\nshows the gates\n\n## What\n- a thing"

func TestGuardBlocksRequestWithoutDemo(t *testing.T) {
	dir := t.TempDir()
	writeLand(t, dir, "body.md", "## Summary\nno video here, gates.mp4 mentioned in prose\n")
	for _, cmd := range []string{
		`gh pr create --title x --body "## Summary"`,
		`gh pr create --body="nothing" --title x`,
		`gh pr create -b 'just text' -t x`,
		`gh pr create --body-file body.md`,
		`gh pr create -F body.md --base main`,
		`gh pr create --fill`,
		`cd sub && GH_TOKEN=x gh pr create --title x --body "## Demo\n(no link)"`,
		`glab mr create --title x --description "## Summary"`,
		`glab mr create -d "## Demo
see gates.mp4 later" --title x`,
		`glab mr create --fill --yes`,
		"gh pr create --title x --body-file - <<'EOF'\n## Summary\nno demo\nEOF",
		// a Demo heading whose video sits under the next section does not count
		`gh pr create --body "## Demo
## Notes
[a](x.mp4)"`,
	} {
		code, msg := runGuard(t, dir, cmd)
		if code != 2 {
			t.Errorf("allowed %q", cmd)
			continue
		}
		for _, want := range []string{"libretto proof record", "libretto proof host", "## Evidence", "four-item floor", "## Demo"} {
			if !strings.Contains(msg, want) {
				t.Errorf("%q: message lacks %q:\n%s", cmd, want, msg)
			}
		}
	}
}

func TestGuardAllowsRequestWithDemo(t *testing.T) {
	dir := t.TempDir()
	writeLand(t, dir, "body.md", demoBody)
	for _, cmd := range []string{
		`gh pr create --title x --body "` + demoBody + `"`,
		`gh pr create --body-file body.md --title x`,
		`gh pr create -d -F body.md`,
		"gh pr create --title x --body-file - <<'EOF'\n" + demoBody + "\nEOF\necho done",
		"gh pr create --title x --body \"$(cat <<'EOF'\n" + demoBody + "\nEOF\n)\"",
		`glab mr create --title x -d "## Demo
[gates.mp4](/uploads/abc/gates.mp4)"`,
		`glab mr create --description "## demo
https://example.com/v/run.webm"`,
	} {
		if code, msg := runGuard(t, dir, cmd); code != 0 {
			t.Errorf("blocked %q:\n%s", cmd, msg)
		}
	}
}

func TestGuardBlocksEditDroppingDemo(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]int{
		`gh pr edit 12 --body "## Summary only"`:              2,
		`gh pr edit --body-file missing.md`:                   2,
		`glab mr update 3 --description "text"`:               2,
		`gh pr edit 12 --add-label release:patch`:             0,
		`glab mr update 3 --label x`:                          0,
		`gh pr edit 12 --body "` + demoBody + `"`:             0,
		"glab mr update -d \"## Demo\n![g](/uploads/a.gif)\"": 0,
	}
	for cmd, want := range cases {
		if code, msg := runGuard(t, dir, cmd); code != want {
			t.Errorf("%q: exit %d, want %d\n%s", cmd, code, want, msg)
		}
	}
}

// pushRepo is a repository on a branch whose origin points at the given forge, with fake
// gh and glab on PATH answering from FAKE_VIEW / FAKE_VIEW_FAIL.
func pushRepo(t *testing.T, origin string) string {
	t.Helper()
	bin := proofEnv(t)
	view := `[ -n "$FAKE_VIEW_FAIL" ] && { echo 'no pull requests found' >&2; exit 1; }
printf '%s' "$FAKE_VIEW"
`
	fakeTool(t, bin, "gh", view)
	fakeTool(t, bin, "glab", view)
	dir := landInit(t)
	gitLand(t, dir, "remote", "add", "origin", origin)
	return dir
}

func TestGuardChecksOpenRequestOnPush(t *testing.T) {
	ghBodyJSON := func(state, body string) string {
		b, _ := json.Marshal(map[string]string{"state": state, "body": body})
		return string(b)
	}
	glabJSON := func(state, body string) string {
		b, _ := json.Marshal(map[string]string{"state": state, "description": body})
		return string(b)
	}
	cases := []struct {
		name, origin, view string
		fail               bool
		want               int
	}{
		{"github open without demo", "git@github.com:o/r.git", ghBodyJSON("OPEN", "## Summary"), false, 2},
		{"github open with demo", "git@github.com:o/r.git", ghBodyJSON("OPEN", demoBody), false, 0},
		{"github merged", "git@github.com:o/r.git", ghBodyJSON("MERGED", "## Summary"), false, 0},
		{"github no request", "git@github.com:o/r.git", "", true, 0},
		{"gitlab open without demo", "git@gitlab.com:g/r.git", glabJSON("opened", "text"), false, 2},
		{"gitlab open with demo", "git@gitlab.com:g/r.git", glabJSON("opened", demoBody), false, 0},
		{"unknown forge", "git@example.org:x/y.git", ghBodyJSON("OPEN", "x"), false, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := pushRepo(t, c.origin)
			t.Setenv("FAKE_VIEW", c.view)
			if c.fail {
				t.Setenv("FAKE_VIEW_FAIL", "1")
			}
			code, msg := runGuard(t, dir, "git push -u origin HEAD")
			if code != c.want {
				t.Fatalf("exit %d, want %d\n%s", code, c.want, msg)
			}
			if c.want == 2 && !strings.Contains(msg, "libretto proof host") {
				t.Errorf("message does not say what to do:\n%s", msg)
			}
		})
	}
}

func TestGuardRefusesRemovingUncommittedChange(t *testing.T) {
	dir := landInit(t)
	writeLand(t, dir, "README.md", "x\n")
	gitLand(t, dir, "add", ".")
	gitLand(t, dir, "commit", "-q", "-m", "init")
	writeLand(t, dir, ".agents/changes/add-thing/proposal.md", "# add-thing\n")
	writeLand(t, dir, "src/a.go", "package a\n")

	blocked := []string{
		"rm -rf .agents/changes/add-thing",
		"rm -r -- .agents/changes/add-thing/",
		"rm .agents/changes/add-thing/proposal.md",
		"rm -rf .agents/changes",
		"rm -rf .agents",
		"git rm -r --cached .agents/changes/add-thing",
		"echo ok && rm -rf " + filepath.Join(dir, ".agents/changes/add-thing"),
	}
	for _, cmd := range blocked {
		code, msg := runGuard(t, dir, cmd)
		if code != 2 {
			t.Errorf("allowed %q", cmd)
			continue
		}
		if !strings.Contains(msg, "git add .agents/changes/add-thing && git commit") {
			t.Errorf("%q: message does not name the commit:\n%s", cmd, msg)
		}
	}
	// From a subdirectory, the path is read against the cwd the hook names.
	if code, _ := runGuard(t, filepath.Join(dir, "src"), "rm -rf ../.agents/changes/add-thing"); code != 2 {
		t.Error("allowed the removal from a subdirectory")
	}
	for _, cmd := range []string{"rm src/a.go", "rm -rf src", "ls .agents/changes/add-thing"} {
		if code, msg := runGuard(t, dir, cmd); code != 0 {
			t.Errorf("blocked %q:\n%s", cmd, msg)
		}
	}

	gitLand(t, dir, "add", ".agents")
	gitLand(t, dir, "commit", "-q", "-m", "capture")
	for _, cmd := range blocked[:6] {
		if code, msg := runGuard(t, dir, cmd); code != 0 {
			t.Errorf("blocked %q once the change is in HEAD:\n%s", cmd, msg)
		}
	}
}

func TestGuardIgnoresEverythingElse(t *testing.T) {
	dir := t.TempDir()
	for name, in := range map[string]string{
		"not json":       "{nope",
		"empty":          "",
		"another tool":   `{"tool_name":"Edit","tool_input":{"file_path":"x"},"cwd":"/"}`,
		"no command":     `{"tool_name":"Bash","tool_input":{},"cwd":"/"}`,
		"unrelated":      `{"tool_name":"Bash","tool_input":{"command":"go test ./... && gh pr list"},"cwd":"` + dir + `"}`,
		"rm outside git": `{"tool_name":"Bash","tool_input":{"command":"rm -rf .agents"},"cwd":"` + dir + `"}`,
		"mentions only":  `{"tool_name":"Bash","tool_input":{"command":"echo 'gh pr create --body x'"},"cwd":"` + dir + `"}`,
	} {
		var ew bytes.Buffer
		if code := guardHook(strings.NewReader(in), &ew); code != 0 || ew.Len() != 0 {
			t.Errorf("%s: exit %d, stderr %q", name, code, ew.String())
		}
	}
}

func TestGuardNeedsNoPayload(t *testing.T) {
	t.Setenv(EnvRoot, filepath.Join(t.TempDir(), "never-installed"))
	t.Chdir(t.TempDir())
	in, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": "gh pr create --title x"}})
	r, w, _ := os.Pipe()
	w.Write(in)
	w.Close()
	orig := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = orig }()

	_, stderr, err := capture(t, func() error { return run([]string{"guard"}) })
	var code exitCode
	if !errors.As(err, &code) || code != 2 {
		t.Fatalf("run(guard) = %v, want exit 2", err)
	}
	if strings.Contains(stderr, "no payload") || !strings.Contains(stderr, "libretto proof host") {
		t.Errorf("stderr = %q", stderr)
	}
}

const foreignSettings = `{
  "model": "opus",
  "hooks": {
    "SessionStart": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "engram hook && echo \"<ok>\" > /dev/null"
          }
        ]
      }
    ],
    "PreToolUse": [
      {
        "matcher": "Edit",
        "hooks": [
          {
            "type": "command",
            "command": "fmt-hook"
          }
        ]
      }
    ]
  },
  "permissions": {
    "allow": [
      "Bash(go test:*)"
    ]
  }
}
`

func TestGuardInstallMergesAndUninstallReverts(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CLAUDE_HOME", home)
	path := filepath.Join(home, "settings.json")
	writeLand(t, home, "settings.json", foreignSettings)

	if _, _, err := capture(t, func() error { return run([]string{"guard", "install"}) }); err != nil {
		t.Fatalf("install: %v", err)
	}
	after := readFile(t, path)
	var v struct {
		Hooks struct {
			PreToolUse []struct {
				Matcher string
				Hooks   []struct{ Type, Command string }
			}
		}
	}
	if err := json.Unmarshal([]byte(after), &v); err != nil {
		t.Fatalf("not JSON after install: %v\n%s", err, after)
	}
	pre := v.Hooks.PreToolUse
	if len(pre) != 2 || pre[0].Matcher != "Edit" || pre[1].Matcher != "Bash" ||
		pre[1].Hooks[0].Command != "libretto guard" || pre[1].Hooks[0].Type != "command" {
		t.Errorf("PreToolUse = %+v", pre)
	}
	// Every foreign line survives verbatim and in order: the file was not re-encoded.
	at := 0
	for _, line := range strings.Split(foreignSettings, "\n") {
		i := strings.Index(after[at:], line)
		if i < 0 {
			t.Fatalf("foreign line %q missing or out of order:\n%s", line, after)
		}
		at += i + len(line)
	}

	if _, _, err := capture(t, func() error { return run([]string{"guard", "install"}) }); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if again := readFile(t, path); again != after {
		t.Errorf("a second install changed the file:\n%s", again)
	}

	if _, _, err := capture(t, func() error { return run([]string{"guard", "uninstall"}) }); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if got := readFile(t, path); got != foreignSettings {
		t.Errorf("uninstall did not give the file back:\n%s", got)
	}

	// --project writes <cwd>/.claude/settings.json and creates it.
	proj := t.TempDir()
	t.Chdir(proj)
	if _, _, err := capture(t, func() error { return run([]string{"--project", "guard", "install"}) }); err != nil {
		t.Fatalf("project install: %v", err)
	}
	if !strings.Contains(readFile(t, filepath.Join(proj, ".claude", "settings.json")), `"command": "libretto guard"`) {
		t.Error("the project settings.json does not carry the hook")
	}
}

func TestGuardInstallRefusesInvalidSettings(t *testing.T) {
	for name, content := range map[string]string{
		"not json":    "{\"model\": ",
		"an array":    "[1, 2]",
		"bad hooks":   `{"hooks": []}`,
		"bad pretool": `{"hooks": {"PreToolUse": {}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("CLAUDE_HOME", home)
			writeLand(t, home, "settings.json", content)
			_, _, err := capture(t, func() error { return run([]string{"guard", "install"}) })
			if err == nil {
				t.Fatal("accepted")
			}
			if got := readFile(t, filepath.Join(home, "settings.json")); got != content {
				t.Errorf("the file changed: %q", got)
			}
		})
	}
}

// evidenceBody is an `## Evidence` section of n top-level items, the first carrying a video.
func evidenceBody(n int) string {
	var b strings.Builder
	b.WriteString("## Evidence\n\n")
	for i := 0; i < n; i++ {
		if i == 0 {
			b.WriteString("- ![gates.gif](https://github.com/o/r/blob/libretto-proof/b/gates.gif?raw=true) the gates\n")
			continue
		}
		b.WriteString("- criterion " + string(rune('A'+i)) + " shown\n")
	}
	b.WriteString("\n## What\n- a thing\n- another\n- a third\n- a fourth\n")
	return b.String()
}

func wantFloorMessage(t *testing.T, cmd, msg string, extra ...string) {
	t.Helper()
	for _, want := range append([]string{"four-item floor", "## Evidence"}, extra...) {
		if !strings.Contains(msg, want) {
			t.Errorf("%q: message lacks %q:\n%s", cmd, want, msg)
		}
	}
}

func TestGuardBlocksRequestWithFewerThanFourEvidences(t *testing.T) {
	dir := t.TempDir()
	writeLand(t, dir, "body.md", evidenceBody(3))
	for _, cmd := range []string{
		`gh pr create --title x --body "` + evidenceBody(3) + `"`,
		`gh pr create --title x --body "` + evidenceBody(1) + `"`,
		`gh pr create --body-file body.md`,
		`glab mr create --title x -d "` + evidenceBody(3) + `"`,
	} {
		code, msg := runGuard(t, dir, cmd)
		if code != 2 {
			t.Errorf("allowed %q", cmd)
			continue
		}
		wantFloorMessage(t, cmd, msg, "libretto proof record", "libretto proof host")
	}
}

func TestGuardAllowsRequestWithFourEvidences(t *testing.T) {
	dir := t.TempDir()
	writeLand(t, dir, "body.md", evidenceBody(4))
	for _, cmd := range []string{
		`gh pr create --title x --body "` + evidenceBody(4) + `"`,
		`gh pr create --title x --body "` + evidenceBody(7) + `"`,
		`gh pr create --body-file body.md`,
		`glab mr create --title x -d "` + evidenceBody(4) + `"`,
		// numbered items and `*` bullets count the same, and the video may be a loose line
		"gh pr create --body \"## evidence\nhttps://example.com/v/run.webm\n1. one\n2. two\n* three\n10. four\"",
	} {
		if code, msg := runGuard(t, dir, cmd); code != 0 {
			t.Errorf("blocked %q:\n%s", cmd, msg)
		}
	}
}

func TestGuardBlocksEvidenceWithoutVideo(t *testing.T) {
	dir := t.TempDir()
	for _, body := range []string{
		"## Evidence\n- one\n- two\n- three\n- four\n",
		// a video under the next section is not in the Evidence section
		"## Evidence\n- one\n- two\n- three\n- four\n## Notes\n[a](https://x.io/a.mp4)\n",
		"## Evidence\n- one gates.mp4 in prose\n- two\n- three\n- four\n",
	} {
		cmd := `gh pr create --title x --body "` + body + `"`
		code, msg := runGuard(t, dir, cmd)
		if code != 2 {
			t.Errorf("allowed %q", cmd)
			continue
		}
		wantFloorMessage(t, cmd, msg)
	}
}

func TestGuardAppliesTheFloorOnEdit(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]int{
		`gh pr edit 12 --body "` + evidenceBody(3) + `"`:           2,
		`glab mr update 3 --description "` + evidenceBody(2) + `"`: 2,
		`gh pr edit 12 --body "` + evidenceBody(4) + `"`:           0,
		`glab mr update 3 -d "` + evidenceBody(5) + `"`:            0,
	}
	for cmd, want := range cases {
		code, msg := runGuard(t, dir, cmd)
		if code != want {
			t.Errorf("%q: exit %d, want %d\n%s", cmd, code, want, msg)
			continue
		}
		if want == 2 {
			wantFloorMessage(t, cmd, msg)
		}
	}
}

func TestGuardAppliesTheFloorOnPush(t *testing.T) {
	ghJSON := func(body string) string {
		b, _ := json.Marshal(map[string]string{"state": "OPEN", "body": body})
		return string(b)
	}
	glabJSON := func(body string) string {
		b, _ := json.Marshal(map[string]string{"state": "opened", "description": body})
		return string(b)
	}
	cases := []struct {
		name, origin, view string
		want               int
	}{
		{"github three", "git@github.com:o/r.git", ghJSON(evidenceBody(3)), 2},
		{"github four", "git@github.com:o/r.git", ghJSON(evidenceBody(4)), 0},
		{"gitlab three", "git@gitlab.com:g/r.git", glabJSON(evidenceBody(3)), 2},
		{"gitlab four", "git@gitlab.com:g/r.git", glabJSON(evidenceBody(4)), 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := pushRepo(t, c.origin)
			t.Setenv("FAKE_VIEW", c.view)
			code, msg := runGuard(t, dir, "git push")
			if code != c.want {
				t.Fatalf("exit %d, want %d\n%s", code, c.want, msg)
			}
			if c.want == 2 {
				wantFloorMessage(t, "git push", msg)
			}
		})
	}
}

func TestGuardLetsEvidenceDecideOverDemo(t *testing.T) {
	dir := t.TempDir()
	for _, body := range []string{
		demoBody + "\n" + evidenceBody(3),
		evidenceBody(3) + "\n" + demoBody,
		// four items and a Demo video: the Evidence section still needs its own
		demoBody + "\n## Evidence\n- one\n- two\n- three\n- four\n",
	} {
		cmd := `gh pr create --title x --body "` + body + `"`
		if code, _ := runGuard(t, dir, cmd); code != 2 {
			t.Errorf("allowed %q", cmd)
		}
	}
	if code, msg := runGuard(t, dir, `gh pr create --title x --body "`+demoBody+"\n"+evidenceBody(4)+`"`); code != 0 {
		t.Errorf("blocked four evidences beside a Demo:\n%s", msg)
	}
}

func TestGuardKeepsTheDemoRule(t *testing.T) {
	dir := t.TempDir()
	for _, cmd := range []string{
		`gh pr create --title x --body "` + demoBody + `"`,
		`gh pr edit 12 --body "## Demo
[gates.mp4](/uploads/abc/gates.mp4)"`,
		`gh pr create --body "## 🎬 Demo
https://example.com/v/run.webm"`,
	} {
		if code, msg := runGuard(t, dir, cmd); code != 0 {
			t.Errorf("blocked %q:\n%s", cmd, msg)
		}
	}
}

func TestGuardReadsTheEvidenceHeading(t *testing.T) {
	dir := t.TempDir()
	items := "\n- ![g](https://x.io/g.gif)\n- two\n- three\n- four\n"
	cases := map[string]int{
		"## 📸 Evidence" + items:     0,
		"## ✅✅ Evidence:" + items:   0,
		"## EVIDENCE" + items:       0,
		"### Evidence" + items:      2,
		"## Evidenceless" + items:   2,
		"## Proof Evidence" + items: 2,
		"##Evidence" + items:        2,
	}
	for body, want := range cases {
		cmd := `gh pr create --title x --body "` + body + `"`
		if code, msg := runGuard(t, dir, cmd); code != want {
			t.Errorf("%q: exit %d, want %d\n%s", body, code, want, msg)
		}
	}
	// `### Evidence` is a subsection: it does not end the section above it.
	nested := "## Evidence\n- ![g](https://x.io/g.gif)\n- two\n### Evidence\n- three\n- four\n"
	if code, msg := runGuard(t, dir, `gh pr create --body "`+nested+`"`); code != 0 {
		t.Errorf("a level-3 heading ended the section:\n%s", msg)
	}
}

func TestGuardCountsOnlyTopLevelItems(t *testing.T) {
	dir := t.TempDir()
	for body, want := range map[string]int{
		"## Evidence\n- ![g](https://x.io/g.gif)\n  - nested\n  - nested\n    1. deeper\n- two\n":         2,
		"## Evidence\n- ![g](https://x.io/g.gif)\nloose line\n-not an item\n1.no space\n- two\n- three\n": 2,
		"## Evidence\n- ![g](https://x.io/g.gif)\n\t- tabbed\n - one space\n- two\n- three\n":             2,
		"## Evidence\n- ![g](https://x.io/g.gif)\n  continued\n- two\n- three\n- four\n  - nested\n":      0,
	} {
		cmd := `gh pr create --title x --body "` + body + `"`
		if code, msg := runGuard(t, dir, cmd); code != want {
			t.Errorf("%q: exit %d, want %d\n%s", body, code, want, msg)
		}
	}
}

func TestGuardReadsAFenceAsPartOfTheSection(t *testing.T) {
	fenced := "## Evidence\n- ![g](https://x.io/g.gif)\n- go vet output:\n  ```\n# github.com/o/r\n  ```\n- three\n- four\n"
	if !hasProof(fenced) {
		t.Error("a fenced # line ended the Evidence section")
	}
	short := "## Evidence\n- ![g](https://x.io/g.gif)\n- two\n- three\n```\n- fenced, not an item\n```\n"
	if hasProof(short) {
		t.Error("a fenced list line counted as an evidence")
	}
}
