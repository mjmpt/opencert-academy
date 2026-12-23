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
  - url: https://git-scm.com/docs/gitignore
    title: "Git ignore rules for untracked paths"
    checked: 2026-12-23
    expect:
      - "Files already tracked by Git are not affected"
  - url: https://git-scm.com/docs/git-check-ignore
    title: "Git ignore rule inspection"
    checked: 2026-12-23
    expect:
      - "debug gitignore"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Put backup script changes into traceable history
Server configuration fixes currently live in personal shell history and ticket attachments, so nobody can tell who changed a firewall rule or roll back a bad edit. The team adopts Git for configuration scripts and documentation, starting with the backup check script from the scripting lesson. The ticket requires an initialised repository, a first commit with a clear message, a branch for the cron change, a merge after review, and a short conflict resolution exercise. The notes must also cover .gitignore for secrets and generated files, and the difference between committing and pushing to a remote.
:::

## Working tree, index, commits and branches

### Git objects and state

**Repositories and commits**: A Git repository records snapshots called commits of tracked files with author, time, and message metadata. git init creates the .git directory, git add stages chosen changes, and git commit records the staged snapshot permanently in history. Commit staged files with a message explaining why.

**Working tree states**: Files move between modified, staged, and committed states, visible in git status, while untracked files are not yet recorded. Most beginner confusion comes from editing a file and committing without staging the new version. Check git status before committing.

**Branches and merges**: A branch is a movable pointer to a commit chain, allowing work to diverge and merge back after review. Merging combines histories and can produce a conflict when both sides edit the same lines, which a human resolves before completing the merge. Branch for changes and merge after review.

| Action | Command | State after |
|---|---|---|
| Stage | git add file | Staged for commit |
| Commit | git commit -m message | Recorded locally |
| Publish | git push origin main | Remote updated |
| Undo published | git revert commit | New undo commit |

### Reviews, merges and rollback

**Remotes and pushing**: A remote such as origin stores a shared copy, git push publishes local commits, and git pull fetches and merges remote commits. Committing is local until pushed, a distinction tickets must state when remote evidence is required. Push to publish commits remotely.

**Ignoring files**: .gitignore lists paths such as secrets, logs, and generated archives that must never enter history, because deleted secrets remain in old commits. Rotation is required for any secret accidentally committed, since removing the latest version is insufficient. Ignore secrets before the first commit.

**History and rollback**: git log shows commit history, git diff shows changes between states, and git restore or revert undo work at different levels of disruption. Revert creates a new commit undoing an old one, which suits shared history, while reset rewrites local history. Prefer revert for published commits.

## Initialize and review the scheduling change

Initialise the repository, ignore logs and environment secrets, stage the script with its ignore file, commit with a purpose message, branch for the cron work, and merge back to main.

```bash
git init -b main
printf '%s\n' '*.log' '.env' > .gitignore
git add backup-check.sh .gitignore
git commit -m "Add backup freshness check"
git switch -c cron-logging
# Make the approved scheduler edit, then review and commit it.
git add backup-check.sh
git diff --cached -- backup-check.sh
git commit -m "Update backup check logging"
git switch main
git merge --ff-only cron-logging
```

git init creates the repository metadata in .git, and the .gitignore keeps matching untracked log files and the local .env file out of ordinary staging, which matters because Git retains old versions even after deletion. git add stages exactly the script and ignore file, git status would prove nothing else is staged by accident, and the commit message records intent for future reviewers. Switching to a new branch named cron-logging isolates the scheduling change until it is reviewed, and the fast-forward moves main to the reviewed branch tip when the history permits it. A conflict would appear when both branches edit the same lines of the script; resolving it means editing the conflict markers, staging the resolved file, and completing the merge commit. Pushing publishes the branch or main to the remote, while the local commits alone do not protect against laptop loss. Rollback in shared history uses revert, creating a new inverse commit that reviewers can audit. Exam questions test the add before commit ordering, branch and merge vocabulary, ignore files for secrets, and the commit versus push distinction. Scenario options that edit files and commit without staging, or that put secrets in the repository and later delete them, are the designed wrong answers.

### Verify the ignore rule and the review diff

The Git documentation limits ignore patterns to untracked files. A tracked file can keep changing even if you add an ignore pattern for its name. In a disposable training repository, use the commands below to see which pattern applies to an ordinary untracked `.env` name and which files are already tracked. An ignore pattern cannot remediate credentials that appeared in an earlier commit. Refer actual credential exposure to the approved rotation and incident process.

```console
$ git check-ignore -v .env
$ git ls-files -- .env
$ git diff --cached -- backup-check.sh
```

The first command reports the source, line and pattern for an ignored untracked filename. The second prints a matching tracked path if one exists. If the first gives no output, confirm whether the pattern is missing or the path is already tracked. Compare the staged patch against the change ticket separately. A clean-looking working tree does not establish that the earlier commits on the branch contain only approved files.

After changing a review branch, run the script's normal fixture checks and commit the reviewed diff with the explanation of what changed. A fast-forward merge applies when the branch moves directly from the current target history without competing target commits. With `--ff-only`, Git stops if a merge commit would be required. That failure lets the team rebase or merge through its established workflow after inspecting the new changes rather than silently publishing an unreviewed integration choice.

After merging, compare the target revision with the reviewed branch and the deployed script. Git commits describe repository contents. They do not prove a workstation or server picked up those contents. If a rollback is required in shared history, use the approved revert to add an inverse commit, then redeploy through the normal workflow. Record which revision passed the scheduler and archive freshness fixture.

```oca-lab
{
  "id": "linuxplus-4-4-review-branch",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Find which ignore rule applies to .env",
  "prompt": "Read-only terminal simulation of an untracked .env path in a training repository.",
  "promptText": "[learner@review-branch ~]$",
  "hostTitle": "learner@review-branch:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation of an untracked .env path in a training repository.",
  "commands": {
    "git check-ignore -v .env": ".gitignore:2:.env\t.env"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Show the ignore file, line and pattern that matches .env.",
      "hint": "Use git check-ignore -v .env.",
      "accept": [
        "^git\\s+check\\-ignore\\s+\\-v\\s+\\.env$"
      ]
    }
  ]
}
```

## Already tracked secrets and unsafe history changes

- **Committing without staging.** Edits are not recorded until git add stages them.
- **Committing secrets then deleting them.** Old commits still contain the secret and rotation is required.
- **Working directly on main for risky changes.** Branch, review, then merge.
- **Confusing commit with push.** Local commits are not published until pushed.
- **Vague commit messages.** Explain why the change was made for future reviewers.

:::exam-lens Check staged changes and choose a revert
Identify what is in the index before committing. An ignore pattern protects untracked paths, and an inverse commit can roll back a shared change while retaining its history.
:::

## Verify the branch before merging

- Repositories and commits: Commit staged files with a message explaining why.
- Working tree states: Check git status before committing.
- Branches and merges: Branch for changes and merge after review.
- Remotes and pushing: Push to publish commits remotely.
- Ignoring files: Ignore secrets before the first commit.
