package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// `libretto proof` — the videos record-work's forge.md requires before a request goes out.
// `record` turns a terminal run into mp4 + gif through vhs; `host` uploads files to the
// forge and prints the markdown that embeds them, never touching the working tree.

const proofBranch = "libretto-proof"

func proof(w, ew io.Writer, args []string, dir string) error {
	if len(args) > 0 {
		switch args[0] {
		case "record":
			return proofRecord(w, ew, args[1:], dir)
		case "host":
			return proofHost(w, args[1:], dir)
		}
	}
	return fmt.Errorf("`%[1]s proof record --out <file>.mp4 -- <cmd…>` or `%[1]s proof host [--keep] <file…>`", invokedAs())
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_./:=@%+,-]+$`)

// shellJoin quotes each argument that needs it, so the line vhs types is the command
// the caller ran rather than a re-split of it.
func shellJoin(args []string) string {
	q := make([]string, len(args))
	for i, a := range args {
		if shellSafe.MatchString(a) {
			q[i] = a
		} else {
			q[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(q, " ")
}

// proofTape is the vhs script. The setup line is hidden: it sources a script that makes
// the prompt a bare `$` — what Wait matches once the command returns — and a
// PROMPT_COMMAND that prints `exit <n>` and writes <n> to the status file, because vhs
// exits 0 whatever the recorded command did.
func proofTape(mp4, gif, setup, status, line string) string {
	return fmt.Sprintf("# status: %s\n"+
		"Output %q\nOutput %q\n"+
		"Set Shell \"bash\"\nSet FontSize 16\nSet Width 1280\nSet Height 720\nSet TypingSpeed 30ms\n"+
		"Hide\nType `source '%s'`\nEnter\nShow\n"+
		"Type `%s`\nEnter\n"+
		// ponytail: a fixed 15m ceiling; a flag the day a recorded run needs longer.
		"Wait@15m /^\\$$/\nSleep 2s\n", status, mp4, gif, setup, line)
}

func proofRecord(w, ew io.Writer, args []string, dir string) error {
	var out string
	var cmd []string
	sep := false
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--":
			cmd, sep = args[i+1:], true
			i = len(args)
		case args[i] == "--out" && i+1 < len(args):
			out = args[i+1]
			i++
		default:
			return fmt.Errorf("unknown argument %q — `%s proof record --out <file>.mp4 -- <cmd…>`", args[i], invokedAs())
		}
	}
	switch {
	case out == "" || !strings.HasSuffix(out, ".mp4"):
		return fmt.Errorf("--out <file>.mp4 is required; the gif is written beside it")
	case !sep || len(cmd) == 0:
		return fmt.Errorf("the command to record goes after `--`")
	}
	line := shellJoin(cmd)
	if strings.Contains(line, "`") {
		return fmt.Errorf("a command containing a backtick cannot be typed by the tape; wrap it in a script")
	}
	vhs, err := exec.LookPath("vhs")
	if err != nil {
		return fmt.Errorf("vhs is not installed — brew install vhs")
	}

	if !filepath.IsAbs(out) {
		out = filepath.Join(dir, out)
	}
	gif := strings.TrimSuffix(out, ".mp4") + ".gif"
	tmp, err := os.MkdirTemp("", "libretto-proof-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if strings.ContainsAny(tmp, "'\"`") {
		return fmt.Errorf("the temp directory %s holds a quote the tape cannot carry — set TMPDIR elsewhere", tmp)
	}
	setup, status, tape := filepath.Join(tmp, "setup.sh"), filepath.Join(tmp, "status"), filepath.Join(tmp, "proof.tape")
	script := fmt.Sprintf("PS1='$ '\nPROMPT_COMMAND='s=$?; echo \"$s\" > \"%s\"; [ -n \"$P\" ] && printf \"exit %%s\\n\" \"$s\"; P=1'\nclear\n", status)
	if err := os.WriteFile(setup, []byte(script), 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(tape, []byte(proofTape(out, gif, setup, status, line)), 0o600); err != nil {
		return err
	}

	c := exec.Command(vhs, tape)
	c.Dir, c.Stdout, c.Stderr = dir, ew, ew
	if err := c.Run(); err != nil {
		return fmt.Errorf("vhs failed: %w", err)
	}
	b, err := os.ReadFile(status)
	if err != nil {
		return fmt.Errorf("the recording ended before the command did — no exit status was seen")
	}
	if code := strings.TrimSpace(string(b)); code != "0" {
		return fmt.Errorf("the recorded command exited %s — the videos show it failing: %s %s", code, out, gif)
	}
	fmt.Fprintf(w, "%s\n%s\n", out, gif)
	return nil
}

// proofHost uploads the files and, once every one is hosted and its markdown printed,
// deletes them: a proof video lives on the forge, and copies left behind pile up. --keep
// opts out; any failure deletes nothing.
func proofHost(w io.Writer, args []string, dir string) error {
	keep := false
	var files []string
	for _, a := range args {
		if a == "--keep" {
			keep = true
			continue
		}
		files = append(files, a)
	}
	if len(files) == 0 {
		return fmt.Errorf("name the files to host — `%s proof host <file…>`", invokedAs())
	}
	for i, f := range files {
		if !filepath.IsAbs(f) {
			files[i] = filepath.Join(dir, f)
		}
		if fi, err := os.Stat(files[i]); err != nil || fi.IsDir() {
			return fmt.Errorf("%s: not a file", f)
		}
	}
	git := execGit(dir)
	origin, err := git("remote", "get-url", "origin")
	if err != nil {
		return fmt.Errorf("no origin remote to host on")
	}
	branch, _ := git("branch", "--show-current")
	branch = strings.TrimSpace(branch)
	if branch == "" {
		return fmt.Errorf("HEAD is detached — the files are filed under the current branch's name")
	}
	switch {
	case strings.Contains(origin, "github.com"):
		err = hostGitHub(w, files, dir, branch)
	case strings.Contains(origin, "gitlab"):
		err = hostGitLab(w, files, dir)
	default:
		return fmt.Errorf("origin %s is neither GitHub nor GitLab", strings.TrimSpace(origin))
	}
	if err != nil {
		return fmt.Errorf("%w — nothing was deleted", err)
	}
	if keep {
		return nil
	}
	for _, f := range files {
		if err := os.Remove(f); err != nil {
			return fmt.Errorf("hosted, but could not delete %s: %w", f, err)
		}
	}
	return nil
}

// forge runs a forge CLI in dir, with body (when not nil) passed through --input from a
// temp file: an mp4 in argv overflows ARG_MAX.
func forge(dir string, body []byte, name string, args ...string) (string, error) {
	if body != nil {
		f, err := os.CreateTemp("", "libretto-proof-body-")
		if err != nil {
			return "", err
		}
		defer os.Remove(f.Name())
		if _, err := f.Write(body); err != nil {
			f.Close()
			return "", err
		}
		f.Close()
		args = append(args, "--input", f.Name())
	}
	c := exec.Command(name, args...)
	c.Dir = dir
	var stderr bytes.Buffer
	c.Stderr = &stderr
	out, err := c.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

func ghJSON(dir string, v any, args ...string) (string, error) {
	body, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return forge(dir, body, "gh", append([]string{"api", "--method"}, args...)...)
}

// hostGitHub commits the files onto the orphan branch libretto-proof through the
// git-data API alone, so nothing local moves: blobs, one tree, one commit, the ref.
func hostGitHub(w io.Writer, files []string, dir, branch string) error {
	repo, err := forge(dir, nil, "gh", "repo", "view", "--json", "nameWithOwner", "-q", ".nameWithOwner")
	if err != nil {
		return err
	}
	parent, refErr := forge(dir, nil, "gh", "api", "repos/"+repo+"/git/ref/heads/"+proofBranch, "-q", ".object.sha")
	tree := map[string]any{}
	parents := []string{}
	if refErr == nil {
		base, err := forge(dir, nil, "gh", "api", "repos/"+repo+"/git/commits/"+parent, "-q", ".tree.sha")
		if err != nil {
			return err
		}
		tree["base_tree"] = base
		parents = append(parents, parent)
	}
	var entries []map[string]string
	var paths []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		sha, err := ghJSON(dir, map[string]string{"content": base64.StdEncoding.EncodeToString(b), "encoding": "base64"},
			"POST", "repos/"+repo+"/git/blobs", "-q", ".sha")
		if err != nil {
			return fmt.Errorf("uploading %s: %w", filepath.Base(f), err)
		}
		p := branch + "/" + filepath.Base(f)
		paths = append(paths, p)
		entries = append(entries, map[string]string{"path": p, "mode": "100644", "type": "blob", "sha": sha})
	}
	tree["tree"] = entries
	treeSHA, err := ghJSON(dir, tree, "POST", "repos/"+repo+"/git/trees", "-q", ".sha")
	if err != nil {
		return err
	}
	commit, err := ghJSON(dir, map[string]any{"message": "proof: " + branch, "tree": treeSHA, "parents": parents},
		"POST", "repos/"+repo+"/git/commits", "-q", ".sha")
	if err != nil {
		return err
	}
	if refErr == nil {
		_, err = ghJSON(dir, map[string]any{"sha": commit}, "PATCH", "repos/"+repo+"/git/refs/heads/"+proofBranch)
	} else {
		_, err = ghJSON(dir, map[string]string{"ref": "refs/heads/" + proofBranch, "sha": commit}, "POST", "repos/"+repo+"/git/refs")
	}
	if err != nil {
		return err
	}
	for _, p := range paths {
		segs := strings.Split(p, "/")
		for i, s := range segs {
			segs[i] = url.PathEscape(s)
		}
		link := "https://github.com/" + repo + "/blob/" + proofBranch + "/" + strings.Join(segs, "/") + "?raw=true"
		name := filepath.Base(p)
		if strings.HasSuffix(strings.ToLower(name), ".gif") {
			fmt.Fprintf(w, "![%s](%s)\n", name, link)
		} else {
			fmt.Fprintf(w, "[%s](%s)\n", name, link)
		}
	}
	return nil
}

// hostGitLab uses the project uploads endpoint, which renders an mp4 inline in a
// description. glab api has no multipart flag, so the body is built here and sent raw.
func hostGitLab(w io.Writer, files []string, dir string) error {
	for _, f := range files {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		part, err := mw.CreateFormFile("file", filepath.Base(f))
		if err != nil {
			return err
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		part.Write(b)
		mw.Close()
		out, err := forge(dir, body.Bytes(), "glab", "api", "projects/:id/uploads", "--method", "POST",
			"-H", "Content-Type: "+mw.FormDataContentType())
		if err != nil {
			return fmt.Errorf("uploading %s: %w", filepath.Base(f), err)
		}
		var res struct {
			Markdown string `json:"markdown"`
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil || res.Markdown == "" {
			return errors.New("glab returned no markdown for " + filepath.Base(f) + ": " + out)
		}
		fmt.Fprintln(w, res.Markdown)
	}
	return nil
}
