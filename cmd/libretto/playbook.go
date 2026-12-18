package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// `libretto playbook` — the project's commands, merged. A playbook is a per-language file in
// the payload, skills/build-and-check/playbooks/<name>.md, opening with seven `Key: value`
// lines; a project picks one with a column-0 `Playbook: <name>` line in its AGENTS.md and
// overrides any key with a column-0 line of the same key. Read-only: it prints, the agent runs.

var playbookKeys = []string{"Test", "Lint", "Typecheck", "Gates", "Mutation", "Floor", "Record"}

var (
	playbookKeyLine  = regexp.MustCompile(`^(Test|Lint|Typecheck|Gates|Mutation|Floor|Record):\s*(.+)$`)
	playbookNameLine = regexp.MustCompile(`^Playbook:\s*([a-z0-9][a-z0-9-]*)\s*$`)
)

// unfenced yields the lines of text outside ``` fences, the fence lines dropped.
func unfenced(text string) []string {
	var out []string
	fenced := false
	for _, l := range strings.Split(text, "\n") {
		if fenceLine.MatchString(l) {
			fenced = !fenced
			continue
		}
		if !fenced {
			out = append(out, l)
		}
	}
	return out
}

// parseKeys reads the seven keys at column 0, outside fences; the first of each wins.
func parseKeys(text string) map[string]string {
	keys := map[string]string{}
	for _, l := range unfenced(text) {
		if m := playbookKeyLine.FindStringSubmatch(l); m != nil {
			if _, seen := keys[m[1]]; !seen {
				keys[m[1]] = strings.TrimSpace(m[2])
			}
		}
	}
	return keys
}

func playbookName(agents string) string {
	for _, l := range unfenced(agents) {
		if m := playbookNameLine.FindStringSubmatch(l); m != nil {
			return m[1]
		}
	}
	return ""
}

func playbookCmd(w io.Writer, root string, git gitRunner, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("unknown argument %q — `%s playbook` takes none", args[0], invokedAs())
	}
	top, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return fmt.Errorf("not a git repository, or git is unavailable: %w", err)
	}
	b, err := os.ReadFile(filepath.Join(strings.TrimSpace(top), "AGENTS.md"))
	agents := string(b)
	name := playbookName(agents)
	if err != nil || name == "" {
		fmt.Fprintln(w, "no Playbook: line in AGENTS.md — the commands are whatever AGENTS.md says; `libretto init` suggests one")
		return nil
	}
	dir := filepath.Join(root, "skills", "build-and-check", "playbooks")
	pb, err := os.ReadFile(filepath.Join(dir, name+".md"))
	if err != nil {
		var have []string
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".md") {
				have = append(have, strings.TrimSuffix(e.Name(), ".md"))
			}
		}
		sort.Strings(have)
		return fmt.Errorf("AGENTS.md names playbook %q, which the payload does not ship — it has: %s", name, strings.Join(have, ", "))
	}
	base, over := parseKeys(string(pb)), parseKeys(agents)
	fmt.Fprintf(w, "playbook: %s (skills/build-and-check/playbooks/%s.md)\n", name, name)
	for _, k := range playbookKeys {
		if v, ok := over[k]; ok {
			fmt.Fprintf(w, "%-10s %s   (AGENTS.md)\n", k, v)
		} else {
			fmt.Fprintf(w, "%-10s %s\n", k, base[k])
		}
	}
	return nil
}

// playbookMarkers detects a project's language for `init`'s suggestion, first match wins.
var playbookMarkers = []struct{ file, playbook string }{
	{"go.mod", "go"},
	{"pnpm-lock.yaml", "typescript-pnpm"},
	{"Cargo.toml", "rust"},
	{"pyproject.toml", "python"},
	{"requirements.txt", "python"},
	{"setup.py", "python"},
}

func detectPlaybook(root string) string {
	for _, m := range playbookMarkers {
		if _, err := os.Stat(filepath.Join(root, m.file)); err == nil {
			return m.playbook
		}
	}
	return ""
}
