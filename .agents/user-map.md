# User map

Every screen or command a user can reach, how to get there, and what is on it — the app
from the user's side. The flow reads it before specifying a change a user can see and
updates it in the same commit as that change.

| Where | How to get there | What is on it |
|---|---|---|
| the panel | `libretto` in a terminal | the logo, the destination strip (claude · codex · opencode, global or project), the menu: install, update, status, doctor, prune, uninstall, models; the last command's report |
| models screen | the panel's `models` row | every agent with its model and effort; pick agents, then a model or an effort |
| `libretto status` · `doctor` | the shell, `--json` for a machine | each item's state per destination; what needs attention and what the payload expects |
| `libretto install` · `prune` · `uninstall` · `update` | the shell, `--project` or `--global` | the plan applied or shown; `--yes` where it removes |
| `libretto loop <change>` | the shell, from a project | one fresh session per open box, until the checklist closes |
| `libretto metrics` · `queue` · `lessons` | the shell, from a project | what each change cost; the queued ideas; how much of the lessons ledger became a check |
| `libretto land <change>` | the shell, before the landing commit | which part of the staged landing is missing |
| `libretto init` | the shell, at a repository | the `.agents/` layout created or found |
| `libretto wiki [--html]` | the shell, from a project | the specs as a README index or one HTML viewer |
| `libretto proof record` · `proof host` | the shell, before a request | a terminal run as mp4 + gif; the files uploaded to the forge and deleted locally, markdown printed |
| `libretto guard` | Claude Code, before every Bash call, once `libretto guard install` ran | nothing when allowed; a refusal naming the fix when a request lacks a Demo video or an uncommitted change folder would be removed |
| the slash commands | `/libretto-flow`, `/libretto-attacca`, `/libretto-status`, `/libretto-queue`, `/libretto-next`, `/libretto-retro`, `/libretto-review`, `/libretto-converge` in Claude Code | the flow's phases, driven by the installed skills |
