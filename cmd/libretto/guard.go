package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pausf/libretto-automata/internal/target"
)

// `libretto guard` — a Claude Code PreToolUse hook. It reads the hook's JSON on stdin and
// exits 2 with a message on stderr when a Bash command would break a rule the payload
// otherwise only states: a request without its `## Evidence`, or the removal of a change
// folder HEAD has never seen. Anything it cannot read, it lets through: a guard that
// blocks every call stops all work, and the rule still stands in the skill.

type hookInput struct {
	ToolName  string `json:"tool_name"`
	Cwd       string `json:"cwd"`
	ToolInput struct {
		Command string `json:"command"`
	} `json:"tool_input"`
}

// guardHook returns the exit code the hook process ends with: 0 allows, 2 blocks.
func guardHook(stdin io.Reader, stderr io.Writer) int {
	var in hookInput
	if err := json.NewDecoder(stdin).Decode(&in); err != nil || in.ToolName != "Bash" || in.ToolInput.Command == "" {
		return 0
	}
	cwd := in.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	for _, seg := range shellSegments(in.ToolInput.Command) {
		if msg := guardSegment(seg, cwd); msg != "" {
			fmt.Fprintln(stderr, "libretto guard: "+msg)
			return 2
		}
	}
	return 0
}

// segment is one simple command: its words and the text of any heredoc fed to it.
type segment struct {
	words []string
	stdin string
}

// shellSegments splits a command line into simple commands. It is a reader, not a shell:
// quotes, backslashes, the separators ; & | and newline, and heredocs — enough to see the
// words an agent typed. $(…) inside double quotes stays raw text.
func shellSegments(s string) []segment {
	var segs []segment
	var cur segment
	var word strings.Builder
	inWord := false
	var heredocs []string // delimiters waiting for the next newline
	flush := func() {
		if inWord {
			cur.words = append(cur.words, word.String())
			word.Reset()
			inWord = false
		}
	}
	end := func() {
		flush()
		if len(cur.words) > 0 {
			segs = append(segs, cur)
		}
		cur = segment{}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\'':
			j := strings.IndexByte(s[i+1:], '\'')
			if j < 0 {
				j = len(s) - i - 1
			}
			word.WriteString(s[i+1 : i+1+j])
			inWord = true
			i += j + 1
		case c == '"':
			inWord = true
			for i++; i < len(s) && s[i] != '"'; i++ {
				if s[i] == '\\' && i+1 < len(s) && strings.IndexByte("\"\\$`", s[i+1]) >= 0 {
					i++
				}
				word.WriteByte(s[i])
			}
		case c == '\\' && i+1 < len(s):
			i++
			if s[i] != '\n' {
				word.WriteByte(s[i])
				inWord = true
			}
		case c == '<' && strings.HasPrefix(s[i:], "<<") && !strings.HasPrefix(s[i:], "<<<"):
			flush()
			i += 2
			if i < len(s) && s[i] == '-' {
				i++
			}
			for i < len(s) && s[i] == ' ' {
				i++
			}
			j := i
			for j < len(s) && strings.IndexByte(" \t\n;&|", s[j]) < 0 {
				j++
			}
			heredocs = append(heredocs, strings.Trim(s[i:j], `'"`))
			i = j - 1
		case c == '\n' && len(heredocs) > 0:
			// The heredoc bodies start on the next line, in order.
			rest := s[i+1:]
			var body strings.Builder
			for _, d := range heredocs {
				for rest != "" {
					line, after, _ := strings.Cut(rest, "\n")
					rest = after
					if strings.TrimLeft(line, "\t") == d {
						break
					}
					body.WriteString(line + "\n")
				}
			}
			cur.stdin = body.String()
			heredocs = nil
			end()
			i = len(s) - len(rest) - 1
		case c == ';' || c == '&' || c == '|' || c == '\n' || c == '(' || c == ')':
			end()
		case c == ' ' || c == '\t':
			flush()
		default:
			word.WriteByte(c)
			inWord = true
		}
	}
	end()
	return segs
}

// program strips leading assignments, `env` and `command`, and returns the base name and
// the arguments after it.
func program(words []string) (string, []string) {
	for len(words) > 0 {
		w := words[0]
		if w == "env" || w == "command" || (strings.Contains(w, "=") && !strings.HasPrefix(w, "-")) {
			words = words[1:]
			continue
		}
		return filepath.Base(w), words[1:]
	}
	return "", nil
}

func guardSegment(seg segment, cwd string) string {
	name, args := program(seg.words)
	sub := func(a, b string) bool { return len(args) >= 2 && args[0] == a && args[1] == b }
	switch {
	case name == "gh" && sub("pr", "create"):
		return requestRule("gh pr create", ghBody(args[2:], seg, cwd), true)
	case name == "glab" && sub("mr", "create"):
		return requestRule("glab mr create", glabBody(args[2:]), true)
	case name == "gh" && sub("pr", "edit"):
		return requestRule("gh pr edit", ghBody(args[2:], seg, cwd), false)
	case name == "glab" && sub("mr", "update"):
		return requestRule("glab mr update", glabBody(args[2:]), false)
	case name == "git" && len(args) > 0 && args[0] == "push":
		return pushRule(cwd)
	case name == "rm":
		return removalRule(args, cwd)
	case name == "git" && len(args) > 0 && args[0] == "rm":
		return removalRule(args[1:], cwd)
	}
	return ""
}

// flagValue finds the value of any of the given flags, in `--f v`, `--f=v` or `-f v` form.
func flagValue(args []string, names ...string) (string, bool) {
	for i, a := range args {
		for _, n := range names {
			if a == n && i+1 < len(args) {
				return args[i+1], true
			}
			if strings.HasPrefix(a, n+"=") {
				return a[len(n)+1:], true
			}
		}
	}
	return "", false
}

// ghBody is the description a gh command sets: --body, or the file --body-file names,
// `-` being the heredoc. ok is false when the command sets none.
func ghBody(args []string, seg segment, cwd string) (body *string) {
	if v, ok := flagValue(args, "--body", "-b"); ok {
		return &v
	}
	if f, ok := flagValue(args, "--body-file", "-F"); ok {
		if f == "-" {
			return &seg.stdin
		}
		if !filepath.IsAbs(f) {
			f = filepath.Join(cwd, f)
		}
		b, err := os.ReadFile(f)
		if err != nil {
			// An unreadable file is a description nobody can see a Demo in.
			s := ""
			return &s
		}
		s := string(b)
		return &s
	}
	return nil
}

func glabBody(args []string) *string {
	if v, ok := flagValue(args, "--description", "-d"); ok {
		return &v
	}
	return nil
}

// requestRule blocks a description without its proof. A create with no description at all
// is blocked too; an edit that leaves the description alone is not.
func requestRule(cmd string, body *string, creating bool) string {
	if body == nil && !creating {
		return ""
	}
	if body != nil && hasProof(*body) {
		return ""
	}
	return fmt.Sprintf("blocked `%s` — %s\n%s", cmd, proofMissing, proofHowTo)
}

const proofMissing = "the description has no `## Evidence` section holding at least four top-level list items (the four-item floor) and a video link (.gif, .mp4, .mov or .webm). A request opened before the floor passes with a `## Demo` section linking a video."

const proofHowTo = `No request goes out without a proof video. Record and host it first, outside the repository:
  libretto proof record --out "$TMPDIR/functional.mp4" -- <the feature's own commands>
  libretto proof record --out "$TMPDIR/gates.mp4" -- bash -c '<the gates, chained with &&>'
  libretto proof host "$TMPDIR/functional.gif" "$TMPDIR/functional.mp4" "$TMPDIR/gates.gif" "$TMPDIR/gates.mp4"
Put the printed lines under an "## Evidence" heading at the top of the description, one list item per evidence naming the criterion it shows — four at least — then run the command again.`

var (
	// `##`, an optional run of non-letters such as an emoji, then the word.
	proofHeading = regexp.MustCompile(`(?i)^\s*##\s+(?:[^\pL\s]+\s+)?(evidence|demo)\b`)
	otherHeading = regexp.MustCompile(`^\s*#{1,2}\s`)
	topItem      = regexp.MustCompile(`^(?:[-*]|\d+\.) `)
	fence        = regexp.MustCompile("^\\s*```")
	videoLink    = regexp.MustCompile(`(?i)(\]\(|https?://)[^\s)]*\.(gif|mp4|mov|webm)(\?[^\s)]*)?(\)|\s|$)`)
)

const evidenceFloor = 4

// hasProof reports whether a description carries its proof. An `## Evidence` section needs
// four top-level items and a video link; only without one does a `## Demo` section's
// single video still pass, so a request opened before the floor is not stranded.
func hasProof(body string) bool {
	section := ""
	evidence, evidenceVideo, demoVideo := false, false, false
	items, fenced := 0, false
	for _, line := range strings.Split(body, "\n") {
		// A fenced line is never a heading, an item or a rendered link: command output is evidence too.
		if fence.MatchString(line) {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		if m := proofHeading.FindStringSubmatch(line); m != nil {
			section = strings.ToLower(m[1])
			evidence = evidence || section == "evidence"
			continue
		}
		if otherHeading.MatchString(line) {
			section = ""
			continue
		}
		video := videoLink.MatchString(line)
		switch section {
		case "evidence":
			if topItem.MatchString(line) {
				items++
			}
			evidenceVideo = evidenceVideo || video
		case "demo":
			demoVideo = demoVideo || video
		}
	}
	if evidence {
		return items >= evidenceFloor && evidenceVideo
	}
	return demoVideo
}

// pushRule reads the open request of the current branch, if any. Every failure allows:
// no remote, no forge CLI, no request.
func pushRule(cwd string) string {
	out := func(name string, args ...string) (string, bool) {
		c := exec.Command(name, args...)
		c.Dir = cwd
		b, err := c.Output()
		return string(b), err == nil
	}
	origin, ok := out("git", "remote", "get-url", "origin")
	if !ok {
		return ""
	}
	var state, body, cmd string
	switch {
	case strings.Contains(origin, "github.com"):
		raw, ok := out("gh", "pr", "view", "--json", "state,body")
		var v struct{ State, Body string }
		if !ok || json.Unmarshal([]byte(raw), &v) != nil {
			return ""
		}
		state, body, cmd = v.State, v.Body, "gh pr edit --body-file <file>"
		if state != "OPEN" {
			return ""
		}
	case strings.Contains(origin, "gitlab"):
		raw, ok := out("glab", "mr", "view", "--output", "json")
		var v struct {
			State       string `json:"state"`
			Description string `json:"description"`
		}
		if !ok || json.Unmarshal([]byte(raw), &v) != nil {
			return ""
		}
		state, body, cmd = v.State, v.Description, "glab mr update --description <text>"
		if state != "opened" {
			return ""
		}
	default:
		return ""
	}
	if hasProof(body) {
		return ""
	}
	return fmt.Sprintf("blocked `git push` — a push updates this branch's open request, and %s\n%s\nThen set it with `%s` and push again.", proofMissing, proofHowTo, cmd)
}

// removalRule refuses to remove a change folder, or its proposal.md, that HEAD has never
// seen: the work would be gone with nothing in git to recover it from, and `libretto land`
// would only find out at the end.
func removalRule(args []string, cwd string) string {
	top, err := exec.Command("git", "-C", cwd, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return ""
	}
	root, _ := filepath.EvalSymlinks(strings.TrimSpace(string(top)))
	changes := filepath.Join(root, ".agents", "changes")
	dirs, _ := os.ReadDir(changes)
	operands := false
	for _, a := range args {
		if a == "--" {
			operands = true
			continue
		}
		if !operands && strings.HasPrefix(a, "-") {
			continue
		}
		p := a
		if !filepath.IsAbs(p) {
			p = filepath.Join(cwd, p)
		}
		p = resolveExisting(filepath.Clean(p))
		for _, d := range dirs {
			if !d.IsDir() {
				continue
			}
			dir := filepath.Join(changes, d.Name())
			if !(within(dir, p) || p == filepath.Join(dir, "proposal.md")) {
				continue
			}
			rel := ".agents/changes/" + d.Name()
			if exec.Command("git", "-C", root, "cat-file", "-e", "HEAD:"+rel).Run() == nil {
				continue
			}
			return fmt.Sprintf("blocked — %s is not in HEAD, so removing it loses the change with nothing in git to recover it from.\n"+
				"Commit it first, then remove it in a commit of its own (or in the landing):\n"+
				"  git add %s && git commit -m \"docs(%s): capture the change\"", rel, rel, d.Name())
		}
	}
	return ""
}

// within reports whether dir is p or lies under it — removing p removes dir.
func within(dir, p string) bool {
	r, err := filepath.Rel(p, dir)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

// resolveExisting resolves symlinks in the longest existing prefix of p, so /tmp and
// /private/tmp compare equal on macOS.
func resolveExisting(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	parent := filepath.Dir(p)
	if parent == p {
		return p
	}
	return filepath.Join(resolveExisting(parent), filepath.Base(p))
}

// The hook group `guard install` adds. Ours is recognised by its command, so a user who
// edits the matcher or adds a timeout still has a group uninstall can find.
const guardCommand = "libretto guard"

var ownGuard = regexp.MustCompile(`(^|/)libretto(-automata)? guard$`)

func guardGroup() json.RawMessage {
	return json.RawMessage(`{"matcher":"Bash","hooks":[{"type":"command","command":"` + guardCommand + `"}]}`)
}

// guardSettings installs or removes the hook group in <root>/settings.json, keeping every
// other key in its place. The file belongs to the user and to other tools, so it is
// decoded as ordered pairs and never through a map, which would reorder all of it.
func guardSettings(w io.Writer, root string, install bool) error {
	path := filepath.Join(root, "settings.json")
	orig, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	src := orig
	if len(strings.TrimSpace(string(src))) == 0 {
		src = []byte("{}")
	}
	top, err := orderedObject(src)
	if err != nil {
		return fmt.Errorf("%s: %v — left untouched", path, err)
	}
	hooksRaw, _ := top.get("hooks")
	if hooksRaw == nil {
		hooksRaw = json.RawMessage("{}")
	}
	hooks, err := orderedObject(hooksRaw)
	if err != nil {
		return fmt.Errorf("%s: hooks: %v — left untouched", path, err)
	}
	var groups []json.RawMessage
	if raw, ok := hooks.get("PreToolUse"); ok {
		if err := json.Unmarshal(raw, &groups); err != nil {
			return fmt.Errorf("%s: hooks.PreToolUse: %v — left untouched", path, err)
		}
	}
	var kept []json.RawMessage
	found := false
	for _, g := range groups {
		if isGuardGroup(g) {
			found = true
			if !install {
				continue
			}
		}
		kept = append(kept, g)
	}
	switch {
	case install && found:
		fmt.Fprintf(w, "already installed  %s\n", path)
		return nil
	case !install && !found:
		fmt.Fprintf(w, "not installed  %s\n", path)
		return nil
	case install:
		kept = append(kept, guardGroup())
	}
	if len(kept) > 0 {
		// Joined by hand: json.Marshal would HTML-escape the user's `&&` and `>`.
		hooks.set("PreToolUse", json.RawMessage("["+string(bytes.Join(rawBytes(kept), []byte(",")))+"]"))
	} else {
		hooks.del("PreToolUse")
	}
	if len(hooks) > 0 {
		top.set("hooks", hooks.raw())
	} else {
		top.del("hooks")
	}
	var out bytes.Buffer
	if err := json.Indent(&out, top.raw(), "", "  "); err != nil {
		return err
	}
	out.WriteString("\n")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(root, ".settings.json.")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(out.Bytes()); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	tmp.Close()
	if fi, err := os.Stat(path); err == nil {
		os.Chmod(tmp.Name(), fi.Mode().Perm())
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if install {
		fmt.Fprintf(w, "installed  %s\n", path)
		if _, err := exec.LookPath("libretto"); err != nil {
			fmt.Fprintln(w, "warning: `libretto` is not on PATH, so Claude Code cannot run the hook — `make link` or `go install` it")
		}
	} else {
		fmt.Fprintf(w, "removed  %s\n", path)
	}
	return nil
}

func isGuardGroup(g json.RawMessage) bool {
	var v struct {
		Hooks []struct {
			Command string `json:"command"`
		} `json:"hooks"`
	}
	if json.Unmarshal(g, &v) != nil {
		return false
	}
	for _, h := range v.Hooks {
		if ownGuard.MatchString(strings.TrimSpace(h.Command)) {
			return true
		}
	}
	return false
}

// pairs is a JSON object as its key/value pairs, in the order they were written.
type pairs []struct {
	key string
	val json.RawMessage
}

func orderedObject(src []byte) (pairs, error) {
	dec := json.NewDecoder(bytes.NewReader(src))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, fmt.Errorf("not a JSON object")
	}
	var out pairs
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		out = append(out, struct {
			key string
			val json.RawMessage
		}{t.(string), v})
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err == nil {
		return nil, fmt.Errorf("trailing data after the object")
	}
	return out, nil
}

func (p pairs) get(k string) (json.RawMessage, bool) {
	for _, e := range p {
		if e.key == k {
			return e.val, true
		}
	}
	return nil, false
}

func (p *pairs) set(k string, v json.RawMessage) {
	for i := range *p {
		if (*p)[i].key == k {
			(*p)[i].val = v
			return
		}
	}
	*p = append(*p, struct {
		key string
		val json.RawMessage
	}{k, v})
}

func (p *pairs) del(k string) {
	for i := range *p {
		if (*p)[i].key == k {
			*p = append((*p)[:i], (*p)[i+1:]...)
			return
		}
	}
}

func (p pairs) raw() json.RawMessage {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, e := range p {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(e.key)
		b.Write(k)
		b.WriteByte(':')
		b.Write(e.val)
	}
	b.WriteByte('}')
	return b.Bytes()
}

func rawBytes(ms []json.RawMessage) [][]byte {
	out := make([][]byte, len(ms))
	for i, m := range ms {
		out[i] = m
	}
	return out
}

// exitCode is an error that carries the process's exit status and nothing to print: the
// hook has already said what it had to on stderr.
type exitCode int

func (e exitCode) Error() string { return fmt.Sprintf("exit %d", int(e)) }

// guardCmd is answered before the payload is located: the hook runs before every Bash call
// on machines that installed the binary and nothing else.
func guardCmd(stdin io.Reader, w, ew io.Writer, args []string, tool target.Tool, scope target.Scope) error {
	if len(args) == 0 {
		if code := guardHook(stdin, ew); code != 0 {
			return exitCode(code)
		}
		return nil
	}
	if (args[0] != "install" && args[0] != "uninstall") || len(args) > 1 {
		return fmt.Errorf("`%[1]s guard` reads a Claude Code hook on stdin; `%[1]s guard install|uninstall [--project]` edits settings.json", invokedAs())
	}
	if tool != target.ClaudeTool {
		return fmt.Errorf("the guard is a Claude Code hook; %s has no settings.json for it", tool)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	tg := target.Resolve(tool, scope, cwd)
	if tg.Root() == "" {
		return fmt.Errorf("no Claude Code directory to write settings.json into")
	}
	return guardSettings(w, tg.Root(), args[0] == "install")
}
