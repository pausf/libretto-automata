package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// `libretto lessons` — how much of the ledger became a check. A correction spent as prose
// is paid again the next time an agent skips the prose, so a lesson resolved as anything
// but a one-off or a payload flow defect names the check that now enforces it:
//
//	Check: cmd/libretto/guard_test.go TestGuardRefusesRemovingUncommittedChange
//
// Entries dated before lessonsCheckSince predate the rule: counted, never failed.

const lessonsCheckSince = "2026-12-17"

var lessonHeader = regexp.MustCompile(`^## (\d{4}-\d{2}-\d{2}) · ([^·]+) · (.+)$`)

type lesson struct {
	header   string
	date     string
	resolved string
	check    string
}

func parseLessons(src string) []lesson {
	var out []lesson
	var cur *lesson
	inResolved := false
	for _, line := range strings.Split(src, "\n") {
		if m := lessonHeader.FindStringSubmatch(line); m != nil {
			out = append(out, lesson{header: strings.TrimPrefix(line, "## "), date: m[1]})
			cur = &out[len(out)-1]
			inResolved = false
			continue
		}
		if cur == nil {
			continue
		}
		switch {
		case strings.HasPrefix(line, "Resolved:"):
			cur.resolved = strings.TrimSpace(strings.TrimPrefix(line, "Resolved:"))
			inResolved = true
		case strings.HasPrefix(line, "Check:"):
			cur.check = strings.TrimSpace(strings.TrimPrefix(line, "Check:"))
			inResolved = false
		case inResolved && strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#"):
			// A Resolved: line wrapped onto the next lines is still the reading.
			cur.resolved += " " + strings.TrimSpace(line)
		default:
			inResolved = false
		}
	}
	return out
}

// checkResolves reports why a Check: does not resolve, or "" when it does: the path
// exists under root and, when a second word names a test, the file contains it.
func checkResolves(root, check string) string {
	f := strings.Fields(check)
	if len(f) == 0 {
		return "names nothing"
	}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f[0])))
	if err != nil {
		return f[0] + " does not exist"
	}
	if len(f) > 1 && !strings.Contains(string(b), f[1]) {
		return f[0] + " has no " + f[1]
	}
	return ""
}

func lessons(w io.Writer, args []string, git gitRunner) error {
	strict := false
	for _, a := range args {
		if a != "--check" {
			return fmt.Errorf("unknown argument %q — `%s lessons [--check]`", a, invokedAs())
		}
		strict = true
	}
	top, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return fmt.Errorf("not a git repository, or git is unavailable: %w", err)
	}
	root := strings.TrimSpace(top)
	b, err := os.ReadFile(filepath.Join(root, ".agents", "lessons.md"))
	if os.IsNotExist(err) {
		fmt.Fprintln(w, "no .agents/lessons.md — nothing to check")
		return nil
	}
	if err != nil {
		return err
	}

	var open, oneOff, defect, checked, legacy, debt, broken int
	var problems []string
	for _, l := range parseLessons(string(b)) {
		reading := strings.ToLower(l.resolved)
		switch {
		case l.check != "":
			if why := checkResolves(root, l.check); why != "" {
				broken++
				problems = append(problems, fmt.Sprintf("BROKEN  %s — Check: %s", l.header, why))
			} else {
				checked++
			}
		case l.resolved == "":
			open++
		case strings.Contains(reading, "one-off"):
			oneOff++
		case strings.Contains(reading, "flow defect"):
			defect++
		case l.date < lessonsCheckSince:
			legacy++
		default:
			debt++
			problems = append(problems, fmt.Sprintf("DEBT    %s — resolved as prose; land a test, lint rule, hook or CLI refusal and add `Check: <path> [<test>]`", l.header))
		}
	}
	fmt.Fprintf(w, "lessons: %d open · %d one-off · %d flow defect · %d checked · %d debt · %d broken · %d legacy prose\n",
		open, oneOff, defect, checked, debt, broken, legacy)
	for _, p := range problems {
		fmt.Fprintln(w, p)
	}
	if strict && len(problems) > 0 {
		return fmt.Errorf("%d lesson(s) without a working check", len(problems))
	}
	return nil
}
