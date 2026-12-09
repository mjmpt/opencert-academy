---
id: linux-l-4.4
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-4.4]
lang: en
title: "Version control with Git for administration"
summary: "Initialise repositories, commit configuration changes, branch safely, and resolve simple conflicts using Git workflows."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/git.1.html
    title: "git manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Git", "version control"]
  - url: https://man7.org/linux/man-pages/man1/bash.1.html
    title: "bash manual page (man7.org)"
    checked: 2026-12-09
    expect: ["Bash", "shell"]
  - url: https://man7.org/linux/man-pages/man1/find.1.html
    title: "find manual page (man7.org)"
    checked: 2026-12-09
    expect: ["search for files", "expression"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Server configuration fixes currently live in personal shell history and ticket attachments, so nobody can tell who changed a firewall rule or roll back a bad edit. The team adopts Git for configuration scripts and documentation, starting with the backup check script from the scripting lesson. The ticket requires an initialised repository, a first commit with a clear message, a branch for the cron change, a merge after review, and a short conflict resolution exercise. The notes must also cover .gitignore for secrets and generated files, and the difference between committing and pushing to a remote.

## What you need to know

### Core ideas for this ticket


**Repositories and commits**: A Git repository records snapshots called commits of tracked files with author, time, and message metadata. git init creates the .git directory, git add stages chosen changes, and git commit records the staged snapshot permanently in history. Commit staged files with a message explaining why.

**Working tree states**: Files move between modified, staged, and committed states, visible in git status, while untracked files are not yet recorded. Most beginner confusion comes from editing a file and committing without staging the new version. Check git status before committing.

**Branches and merges**: A branch is a movable pointer to a commit chain, allowing work to diverge and merge back after review. Merging combines histories and can produce a conflict when both sides edit the same lines, which a human resolves before completing the merge. Branch for changes and merge after review.

| Action | Command | State after |
|---|---|---|
| Stage | git add file | Staged for commit |
| Commit | git commit -m message | Recorded locally |
| Publish | git push origin main | Remote updated |
| Undo published | git revert commit | New undo commit |

### How the pieces fit together

**Remotes and pushing**: A remote such as origin stores a shared copy, git push publishes local commits, and git pull fetches and merges remote commits. Committing is local until pushed, a distinction tickets must state when remote evidence is required. Push to publish commits remotely.

**Ignoring files**: .gitignore lists paths such as secrets, logs, and generated archives that must never enter history, because deleted secrets remain in old commits. Rotation is required for any secret accidentally committed, since removing the latest version is insufficient. Ignore secrets before the first commit.

**History and rollback**: git log shows commit history, git diff shows changes between states, and git restore or revert undo work at different levels of disruption. Revert creates a new commit undoing an old one, which suits shared history, while reset rewrites local history. Prefer revert for published commits.

Start from the management plane the exam expects you to name correctly. Kernel objects, user space tools, configuration files, and running services are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check the daemon state for a service symptom, check the mount table for a path symptom, and check the socket address for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated files directly when a command is provided to manage them.

### Reading output and choosing safely

When you verify, look for three agreements: the configuration file says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many Linux settings are read once at start time, so a correct file with a stale daemon looks broken until the service is reloaded, while a running setting that was never saved looks fixed until reboot. Naming which of those three agreements failed tells you whether to edit, reload, or restart, instead of repeating the same command and hoping the output changes.

A useful habit on a production host is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly idempotent when used with explicit targets, so a repeated read is cheap insurance. Where a command can modify data, state the target path or unit name in full rather than relying on the shell working directory, because cron jobs, service units, and rescue shells often start somewhere unexpected. Prefer absolute paths in scripts and service definitions, quote variables that may contain spaces, and check the exit code of the previous command before chaining the next one with &&. Those small habits prevent the classic accident where a relative path writes to the wrong directory or a failed download is fed into an installer.

## How it works in practice

Initialise the repository, ignore logs and environment secrets, stage the script with its ignore file, commit with a purpose message, branch for the cron work, and merge back to main.

```bash
git init
printf '%s\n' '*.log' '.env' > .gitignore
git add backup-check.sh .gitignore
git commit -m "Add backup freshness check"
git switch -c cron-logging
git switch main
git merge cron-logging
```

git init creates the repository metadata in .git, and the .gitignore prevents log files and the .env secrets file from ever entering history, which matters because Git retains old versions even after deletion. git add stages exactly the script and ignore file, git status would prove nothing else is staged by accident, and the commit message records intent for future reviewers. Switching to a new branch named cron-logging isolates the scheduling change until it is reviewed, and merging back to main integrates it with a history that shows both the branch point and the merge. A conflict would appear when both branches edit the same lines of the script; resolving it means editing the conflict markers, staging the resolved file, and completing the merge commit. Pushing publishes the branch or main to the remote, while the local commits alone do not protect against laptop loss. Rollback in shared history uses revert, creating a new inverse commit that reviewers can audit. Exam questions test the add before commit ordering, branch and merge vocabulary, ignore files for secrets, and the commit versus push distinction. Scenario options that edit files and commit without staging, or that put secrets in the repository and later delete them, are the designed wrong answers.

## Common pitfalls

- **Committing without staging.** Edits are not recorded until git add stages them.
- **Committing secrets then deleting them.** Old commits still contain the secret and rotation is required.
- **Working directly on main for risky changes.** Branch, review, then merge.
- **Confusing commit with push.** Local commits are not published until pushed.
- **Vague commit messages.** Explain why the change was made for future reviewers.

## Exam focus

- Name the tool that owns this layer and the exact field that proves success, rather than a neighbouring command that merely looks related.
- For version control with git for administration, distinguish the running state from the saved configuration and state which restart or reload is required.
- Reject options that change permissions, restart services, or edit files when the evidence points to a different layer such as name resolution, storage capacity, or socket state.
- Choose the least invasive reversible action first, then verify with a fresh read only check and record the before and after values.

## Summary

- Repositories and commits: Commit staged files with a message explaining why.
- Working tree states: Check git status before committing.
- Branches and merges: Branch for changes and merge after review.
- Remotes and pushing: Push to publish commits remotely.
- Ignoring files: Ignore secrets before the first commit.
- Together these ideas explain the ticket workflow: observe, change one layer, verify persistence, and document the evidence.
