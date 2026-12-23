---
id: lfcs-l-024
exam: lfcs
objective_ids:
- lfcs-essential-commands-1
lang: en
title: Use Git safely to inspect and preserve system changes
summary: Review repository state, stage selected paths, and recover a tracked file without discarding unrelated
  work.
origin: ai-draft
sources:
- url: https://git-scm.com/docs/git-status
  title: git-status documentation
  checked: '2026-12-13'
  expect:
  - The <xy> is a two-letter status code
  - Version 1 porcelain format
- url: "https://git-scm.com/docs/git-restore"
  title: git-restore documentation
  checked: '2026-12-13'
  expect:
  - "Restore specified paths in the working tree with some contents from a restore source."
  - "If a path is tracked but does not exist in the restore source, it will be removed to match the source."
- url: https://git-scm.com/docs/git-status#_porcelain_format_version_1
  title: "Git porcelain status format"
  checked: '2026-12-23'
  expect:
  - "guaranteed not to change"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief Stage one approved service change
A Linux administrator is maintaining a small repository of service configuration and helper scripts. A change request updates one systemd unit, while a separate uncommitted edit adjusts a deployment note. Before committing, the administrator must identify what changed, stage only the approved unit, and recover a mistake without erasing the other edit.
:::

## Working tree, index and repository history

### Repository state has three useful areas

Git tracks a committed snapshot in `HEAD`, a proposed next snapshot in the index, and the files in the working tree. `git status` compares these areas and reports untracked files. A path can be staged while later edits remain unstaged. This distinction matters on a server because a broad staging command can include local notes, generated output, or credentials that were never part of the change request.

Run status before and after staging. In short output, the two status columns describe the index and working tree for tracked paths. `??` marks an untracked path. Porcelain output is intended for stable script parsing; the default long output is designed for people and can change. For routine administration, human-readable status is easier to inspect. Use porcelain when a script must consume the result.

### Review the actual patch

Use `git diff` to inspect unstaged changes, and `git diff --cached` to inspect staged changes. `git diff -- path` narrows the review to a named file. A clean status does not establish that a change is correct. Read the patch and compare it with the ticket. For configuration, check paths, ownership expectations, syntax, and whether secrets or machine-specific values were introduced.

Use `git add path` to stage a deliberate file. `git add -p` can stage selected hunks when one file contains both approved and unrelated edits. Review the cached diff after staging. A commit records the current index, not every modified working-tree byte, so inspecting the staged snapshot is essential. A repository should not be treated as a backup of live system state unless its operating and restore procedures make that claim true.

### Recovery choices differ

`git restore path` restores a tracked working-tree path from the index by default. If the file has unstaged edits, this discards those edits for that path. `git restore --staged path` removes a path from the index while leaving the working-tree file in place. `git restore --source=HEAD --staged --worktree path` replaces both staged and working-tree content with the committed version. These commands have different effects, so inspect status and diffs before using them.

An untracked file is not a tracked version that `git restore` can recover from the index. Preserve it elsewhere or add it intentionally. Before removing generated files or resetting a repository, check whether any local data is unique. Git is powerful at restoring repository content, but it does not reconstruct uncommitted work after that work has been discarded.

Use history commands to understand the committed baseline. `git log --oneline -- path` narrows history to commits that touched a path, while `git show COMMIT:path` displays that path as recorded in a commit. These are inspection tools, not replacements for checking the current index. A file can have an older committed version, a staged proposal, and a newer working edit at the same time. State which one you are comparing before drawing a conclusion.

For host configuration, also separate repository changes from deployed state. A clean working tree means there are no reported local changes in the repository. It does not prove that the running service loaded the committed file or that a manual edit was not made under `/etc`. Compare the expected deployment location and the repository copy under the organization's approved process. Use version control to review proposed text, then use service-specific validation and runtime checks to confirm behavior.

### Compare common inspection and recovery commands

| Command | What it answers or changes | Operational caution |
|---|---|---|
| `git status --short` | Which paths differ across index and working tree | Read both status columns |
| `git diff` | What is modified but not staged | Does not show the staged snapshot |
| `git diff --cached` | What the next commit would contain | Review before committing |
| `git restore --staged FILE` | Removes a path from the index | Keeps working-tree edits |
| `git restore FILE` | Replaces working copy from the index | Can discard unstaged edits |

## Review the service change before committing

Start in the repository root and capture the current state:

```sh
git status --short
git diff -- systemd/report.service
git diff -- deployment-notes.md
```

Suppose the unit patch matches the approved ticket, but the notes file contains a separate local correction. Stage only the unit and inspect the staged result:

```sh
git add systemd/report.service
git diff --cached -- systemd/report.service
git status --short
```

The notes remain outside the index. If the unit was staged by mistake but its working-tree edit should remain, unstage it:

```sh
git restore --staged systemd/report.service
```

If the working-tree unit edit itself is wrong and should match the index, inspect it first, then restore that one path. This operation discards its unstaged changes. If a desired version was staged before later edits, restoring the working tree from the index recovers that staged version while leaving the index intact. Confirm with `git diff` and `git status` afterward.

For a service configuration repository, avoid a blind `git add -A` on a server with logs, backup files, or secret-bearing environment files in the tree. Check ignore rules, but do not assume an ignore rule is a security control. Review the filename list and patch before creating a commit. If the repository is shared, confirm the branch and remote before pushing. The objective here is basic Git operation and change control, not a replacement for the operating system's configuration-management policy.

When the patch is unexpectedly empty, check whether the file is ignored, already staged, or outside the repository. When status reports a rename, review both the prior and new path. When it reports an unmerged path, do not try to commit around the conflict: inspect the competing versions and resolve the file deliberately. After resolving it, stage the resolved path and review the staged result so the index records the resolution.

The Git status manual distinguishes the two status columns for ordinary paths. In the simulated snapshot, `M  systemd/report.service` marks an index change and ` M deployment-notes.md` marks an unstaged working tree change. Use `git status --porcelain=v1` for automation that needs stable formatting. Then use a path-scoped cached diff to review the intended commit contents.

```oca-lab
{
  "id": "lfcs-024-config-repo",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Read staged versus unstaged status",
  "prompt": "Read-only terminal simulation with an ordinary modified file in each status column.",
  "promptText": "[learner@config-repo ~]$",
  "hostTitle": "learner@config-repo:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation with an ordinary modified file in each status column.",
  "tasks": [
    {
      "id": "porcelain-status",
      "prompt": "Print stable version 1 porcelain status.",
      "hint": "Use git status --porcelain=v1.",
      "accept": [
        "^git\\s+status\\s+\\-\\-porcelain=v1$"
      ]
    }
  ],
  "commands": {
    "git status --porcelain=v1": " M deployment-notes.md\nM  systemd/report.service"
  }
}
```

## Git commands that discard changes

- **Confusing staged and unstaged changes.** Compare `git diff` with `git diff --cached`.
- **Staging every path without review.** Add only the paths or hunks required by the ticket.
- **Using `git restore` without checking its source.** By default, it restores from the index, which may contain a different version than `HEAD`.
- **Expecting restore to recover untracked data.** Preserve or intentionally add untracked files before cleanup.
- **Assuming a successful commit validates service behavior.** Validate configuration and service health separately.
- **Treating a repository as the only backup.** Keep an approved backup and recovery process for system data.

:::exam-lens Select a working tree or index operation
- Read short status output and distinguish index state from working-tree state.
- Inspect unstaged and staged patches with the appropriate diff command.
- Stage a selected file and verify the resulting index.
- Choose whether to unstage or restore a path based on which copy must be retained.
:::

## Verify the staged patch

- Git separates committed content, the index, and working-tree files.
- `git status` and the two forms of `git diff` answer different questions.
- Stage only the intended change, then review the cached patch.
- `git restore` can discard edits, so identify its source and target first.
- Untracked files need separate preservation or intentional tracking.
