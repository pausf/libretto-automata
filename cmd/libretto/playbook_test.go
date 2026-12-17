package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fakeGoPlaybook = "# Playbook: go\n\n" +
	"Test: go test ./...\nLint: go vet ./...\nTypecheck: go build ./...\n" +
	"Gates: go vet ./... && go test ./...\nMutation: gremlins unleash\nFloor: 80\n" +
	"Record: libretto proof record --out x.mp4 -- bash -c 'gates'\n\nNotes.\n"

// playbookFixture is a payload holding the given playbooks and a project whose AGENTS.md is
// agents ("" for none).
func playbookFixture(t *testing.T, agents string, playbooks map[string]string) (root, project string) {
	t.Helper()
	root, project = t.TempDir(), t.TempDir()
	for name, body := range playbooks {
		writeLand(t, root, "skills/build-and-check/playbooks/"+name+".md", body)
	}
	if agents != "" {
		writeLand(t, project, "AGENTS.md", agents)
	}
	return root, project
}

func runPlaybook(t *testing.T, root, project string) (string, error) {
	t.Helper()
	var w bytes.Buffer
	err := playbookCmd(&w, root, initGit(project, nil), nil)
	return w.String(), err
}

func TestPlaybookMergesAgentsOverrides(t *testing.T) {
	root, project := playbookFixture(t, "# AGENTS.md\n\nPlaybook: go\n\nTest: make test\nMutation: make mutate\n"+
		"  Lint: indented, not an override\n```\nGates: fenced, not an override\n```\n",
		map[string]string{"go": fakeGoPlaybook})
	out, err := runPlaybook(t, root, project)
	if err != nil {
		t.Fatalf("playbook: %v\n%s", err, out)
	}
	for _, want := range []string{
		"Test       make test   (AGENTS.md)",
		"Lint       go vet ./...\n",
		"Typecheck  go build ./...\n",
		"Gates      go vet ./... && go test ./...\n",
		"Mutation   make mutate   (AGENTS.md)",
		"Floor      80\n",
		"Record     libretto proof record",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "playbook: go") {
		t.Errorf("the playbook is not named:\n%s", out)
	}
}

func TestPlaybookRefusesAMissingOne(t *testing.T) {
	root, project := playbookFixture(t, "Playbook: cobol\n",
		map[string]string{"go": fakeGoPlaybook, "rust": fakeGoPlaybook})
	out, err := runPlaybook(t, root, project)
	if err == nil {
		t.Fatalf("a missing playbook passed:\n%s", out)
	}
	if !strings.Contains(err.Error(), "cobol") || !strings.Contains(err.Error(), "go, rust") {
		t.Errorf("the refusal does not name the missing one and the shipped ones: %v", err)
	}
}

func TestPlaybookWithoutALine(t *testing.T) {
	for name, agents := range map[string]string{"no AGENTS.md": "", "no line": "# AGENTS.md\n\n```\nPlaybook: go\n```\n"} {
		root, project := playbookFixture(t, agents, map[string]string{"go": fakeGoPlaybook})
		out, err := runPlaybook(t, root, project)
		if err != nil || !strings.Contains(out, "no Playbook:") {
			t.Errorf("%s: err %v, out %q", name, err, out)
		}
	}
}

func TestShippedPlaybooksDefineEveryKey(t *testing.T) {
	dir := filepath.Join("..", "..", "skills", "build-and-check", "playbooks")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".md")
		got[name] = true
		keys := parseKeys(readFile(t, filepath.Join(dir, e.Name())))
		for _, k := range playbookKeys {
			if keys[k] == "" {
				t.Errorf("playbook %s has no %s:", name, k)
			}
		}
	}
	for _, want := range []string{"go", "typescript-pnpm", "rust", "python"} {
		if !got[want] {
			t.Errorf("no %s playbook ships", want)
		}
	}
}

func TestRepoPlaybookResolves(t *testing.T) {
	out, err := runPlaybook(t, filepath.Join("..", ".."), filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("this repository's playbook: %v\n%s", err, out)
	}
	for _, want := range []string{"playbook: go", "make test   (AGENTS.md)", "make mutate   (AGENTS.md)", "make gates   (AGENTS.md)"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func TestPlaybookRefusesOutsideARepoAndArguments(t *testing.T) {
	noGit := func(...string) (string, error) { return "", os.ErrNotExist }
	if err := playbookCmd(&bytes.Buffer{}, t.TempDir(), noGit, nil); err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("outside a repository: %v", err)
	}
	root, project := playbookFixture(t, "Playbook: go\n", map[string]string{"go": fakeGoPlaybook})
	if err := playbookCmd(&bytes.Buffer{}, root, initGit(project, nil), []string{"go"}); err == nil || !strings.Contains(err.Error(), "takes none") {
		t.Errorf("an argument: %v", err)
	}
}

func TestPlaybookFirstKeyWins(t *testing.T) {
	keys := parseKeys("Test: first\nTest: second\n")
	if keys["Test"] != "first" {
		t.Errorf("want the first Test:, got %q", keys["Test"])
	}
}
