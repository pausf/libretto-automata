---
description: Open or update the pull request or merge request for the current branch, with its evidence
---

Runs on the current branch, whoever built it.

```
Skill(skill="create-pull-request")
```

That is Claude Code's spelling. On another host, load the `create-pull-request` skill with
the host's own skill tool — the skill is the rule, not the tool name.

The skill owns everything — the forge, the open request, the template, the description,
the videos, the read-back. This command routes and never implements; a second statement
of any of those rules here would be the copy nobody edits.

**The one thing it adds is the push.** If the branch has
commits its upstream lacks, or no upstream at all, ask before pushing — one question, with
`AskUserQuestion` where it exists — and wait. A no ends it; nothing is pushed unasked.
