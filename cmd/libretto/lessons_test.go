package main

import (
	"bytes"
	"strings"
	"testing"
)

func runLessons(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	var w bytes.Buffer
	err := lessons(&w, args, execGit(dir))
	return w.String(), err
}

const ledgerHead = "# Lessons\n\nAppend-only.\n\n"

func TestLessonsFlagsProseOnlyAsDebt(t *testing.T) {
	dir := landInit(t)
	writeLand(t, dir, "x_test.go", "func TestX(t *testing.T) {}\n")
	writeLand(t, dir, ".agents/lessons.md", ledgerHead+
		"## 2026-08-13 · old · build-and-check\nSaid: a\nDid: b\nResolved: 2026-08-14 · convention recorded in AGENTS.md\n\n"+
		"## 2026-12-18 · new · build-and-check\nSaid: c\nDid: d\nResolved: 2026-12-18 · convention\n  recorded in AGENTS.md\n\n"+
		"## 2026-12-18 · open · write-spec\nSaid: e\nDid: f\n\n"+
		"## 2026-12-18 · oneoff · write-spec\nSaid: g\nDid: h\nResolved: 2026-12-18 · one-off, not worth preventing\n\n"+
		"## 2026-12-18 · defect · write-spec\nSaid: i\nDid: j\nResolved: 2026-12-18 · flow defect — proposed against write-spec\n\n"+
		"## 2026-12-19 · checked · build-and-check\nSaid: k\nDid: l\nResolved: 2026-12-19 · hard rule\nCheck: x_test.go TestX\n")

	out, err := runLessons(t, dir)
	if err != nil {
		t.Fatalf("plain lessons failed on debt: %v", err)
	}
	if !strings.Contains(out, "lessons: 1 open · 1 one-off · 1 flow defect · 1 checked · 1 debt · 0 broken · 1 legacy prose") {
		t.Errorf("counts:\n%s", out)
	}
	if !strings.Contains(out, "DEBT    2026-12-18 · new · build-and-check") || strings.Contains(out, "· old ·") {
		t.Errorf("the debt is not the dated prose entry alone:\n%s", out)
	}
	if _, err := runLessons(t, dir, "--check"); err == nil {
		t.Error("--check passed with debt")
	}
}

func TestLessonsCheckMustResolve(t *testing.T) {
	for name, check := range map[string]string{
		"missing file": "nope_test.go TestX",
		"missing test": "x_test.go TestY",
	} {
		t.Run(name, func(t *testing.T) {
			dir := landInit(t)
			writeLand(t, dir, "x_test.go", "func TestX(t *testing.T) {}\n")
			writeLand(t, dir, ".agents/lessons.md", ledgerHead+
				"## 2026-12-19 · c · build-and-check\nSaid: k\nDid: l\nResolved: 2026-12-19 · hard rule\nCheck: "+check+"\n")
			out, err := runLessons(t, dir, "--check")
			if err == nil {
				t.Fatalf("--check passed:\n%s", out)
			}
			if !strings.Contains(out, "· 0 debt · 1 broken ·") || !strings.Contains(out, "BROKEN") || !strings.Contains(out, strings.Fields(check)[0]) {
				t.Errorf("the broken check is not named:\n%s", out)
			}
		})
	}
	dir := landInit(t)
	writeLand(t, dir, "x_test.go", "func TestX(t *testing.T) {}\n")
	writeLand(t, dir, ".agents/lessons.md", ledgerHead+
		"## 2026-12-19 · c · build-and-check\nSaid: k\nDid: l\nResolved: 2026-12-19 · hard rule\nCheck: x_test.go TestX\n")
	if out, err := runLessons(t, dir, "--check"); err != nil {
		t.Errorf("a resolving check failed: %v\n%s", err, out)
	}
}

func TestLessonsWithoutLedger(t *testing.T) {
	dir := landInit(t)
	out, err := runLessons(t, dir, "--check")
	if err != nil || !strings.Contains(out, "no .agents/lessons.md") {
		t.Errorf("out %q, err %v", out, err)
	}
}

func TestRepoLedgerHasNoDebt(t *testing.T) {
	out, err := runLessons(t, ".", "--check")
	if err != nil {
		t.Fatalf("this repository's ledger: %v\n%s", err, out)
	}
	if strings.Contains(out, " 0 checked") {
		t.Errorf("no entry of this ledger resolves to a check:\n%s", out)
	}
	ledger := readFile(t, "../../.agents/lessons.md")
	if !strings.Contains(ledger, "Check: cmd/libretto/guard_test.go TestGuardRefusesRemovingUncommittedChange") {
		t.Error("today's failure is not resolved by the guard's test")
	}
	if !strings.Contains(ledger, "Check: cmd/libretto/gates_test.go TestMakeMutateFailsBelowTheFloor") {
		t.Error("the mutation rule is not resolved by make mutate's floor test")
	}
}

// The edges mutation testing found unguarded: a resolution wrapped onto a second line, a
// Check: naming a file alone, and an entry dated on the cut-off day itself.
func TestLessonsReadsTheEdgesOfAnEntry(t *testing.T) {
	dir := landInit(t)
	writeLand(t, dir, "x_test.go", "func TestX(t *testing.T) {}\n")
	writeLand(t, dir, ".agents/lessons.md", ledgerHead+
		"## 2026-12-18 · wrapped · build-and-check\nSaid: a\nDid: b\nResolved: 2026-12-18 · a flow\n  defect, proposed against write-spec\n\n"+
		"## 2026-12-18 · fileonly · build-and-check\nSaid: c\nDid: d\nResolved: 2026-12-18 · hard rule\nCheck: x_test.go\n\n"+
		"## "+lessonsCheckSince+" · cutoff · build-and-check\nSaid: e\nDid: f\nResolved: "+lessonsCheckSince+" · convention\n")
	out, err := runLessons(t, dir)
	if err != nil {
		t.Fatalf("lessons: %v\n%s", err, out)
	}
	if !strings.Contains(out, "lessons: 0 open · 0 one-off · 1 flow defect · 1 checked · 1 debt · 0 broken · 0 legacy prose") {
		t.Errorf("counts:\n%s", out)
	}
	if !strings.Contains(out, "DEBT    "+lessonsCheckSince+" · cutoff") {
		t.Errorf("an entry dated on the cut-off day is not debt:\n%s", out)
	}
}
