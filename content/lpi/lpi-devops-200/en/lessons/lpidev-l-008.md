---
id: lpidev-l-008
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.3
lang: en
title: Repairing commits and protecting shared history
summary: Diagnose an incorrect commit and choose a safe repair based on whether its history is private or shared.
origin: ai-draft
sources:
- url: https://git-scm.com/docs/git-reset
  title: git-reset reference
  checked: '2026-12-13'
  expect:
  - git reset --hard
- url: https://git-scm.com/docs/git-revert
  title: git-revert reference
  checked: '2026-12-13'
  expect:
  - Revert some existing commits
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A logistics company discovers that a commit on its shared deployment branch included an obsolete firewall rule. The commit has already been fetched by the operations team, and a deployment is waiting for a corrected change. The repository maintainer must reverse the behavior without making colleagues’ history diverge.
:::

## What you need to know

### Git has several layers of local change

A working tree contains the checked-out files. The index, also called the staging area, records the content selected for the next commit. `HEAD` identifies the current commit, usually through the current branch. These layers let a developer prepare part of a change, inspect it, and then record a snapshot.

`git status` summarizes differences among the working tree, index, and current commit. An unstaged modification differs in the working tree. A staged change is already in the index. An untracked file is not yet part of Git history. Before a repair, identify which layer contains the unwanted content. A command that resets the index or working tree can discard useful edits if the operator has not checked them.

A commit is immutable in normal use. To change the branch’s apparent history, Git moves references or creates replacement commits. The old commit may remain recoverable for a time through other references or the reflog, but that is not a durable recovery strategy. The safest repair begins with a fresh status, a known branch, and a record of the commit being changed.

### Amend and reset apply to local work

`git commit --amend` creates a replacement for the current tip commit. It is useful for correcting a message or adding a small omitted file before publication. The amended commit has a new identifier. Do not amend a commit others have already based work on unless the team explicitly coordinates a history rewrite.

`git reset` moves the current branch reference to another commit and can also update the index and working tree depending on its mode. A soft reset moves the branch while leaving the index and files as they are. A mixed reset, the default mode, updates the index but leaves working tree files. A hard reset updates both and can discard tracked changes. Because the consequences differ, inspect the documentation and status before choosing a mode. Never use a hard reset as a generic cleanup command.

A common local correction is to unstage a file while keeping the edit. Another is to move a private branch back while preserving file changes for reconstruction. The correct operation depends on whether the operator wants to keep staged content, keep only working-tree edits, or discard the changes. If the desired result is uncertain, make a patch or another safe copy inside the permitted work area before changing references.

### Revert preserves shared ancestry

`git revert` creates a new commit that applies the inverse of an earlier commit. The original remains in history, followed by a corrective commit. This is generally suitable for changes already published to a shared branch because collaborators can fetch the new commit without replacing their existing commit identities.

Revert is not always a simple reversal. Later commits may depend on the reverted behavior, or the original change may have altered files that have since changed. Git can report conflicts, requiring a reviewed resolution. Reverting a merge commit also requires choosing a mainline parent because the merge has more than one parent. This affects how future merges treat the reverted history, so review the command reference and team procedure before doing it.

### Choose repair by publication and intent

| Situation | Typical operation | Why | Main caution |
|---|---|---|---|
| Wrong message in private tip | Amend | Replaces the local tip cleanly | Commit identity changes |
| Private branch needs earlier base | Reset or rebase | Repositions local work | Select whether index and files should move |
| Published change must be undone | Revert | Adds a forward corrective commit | Newer changes can cause conflicts |
| Unwanted staged file, edit should remain | Restore index for that path | Removes it from the next snapshot | Verify the path before changing index |

The word “undo” is ambiguous. It may mean restore a file, unstage content, remove a local commit, or reverse a published effect. Clarify the intended state before selecting a command. The repository graph and deployment state both matter: a change can be public in Git but not yet deployed, or deployed from a commit that remains in history.

## How it works in practice

The maintainer confirms the branch and clean status, then identifies the bad commit with a concise graph view. Since teammates already fetched it, the maintainer prepares a revert rather than resetting the shared branch. The corrective commit is reviewed and tested like any other change.

```sh
git status --short --branch
git log --oneline --decorate -8
git show --stat 4d92abc
git show 4d92abc -- deploy/firewall.conf
git revert 4d92abc
git diff --check
git diff --cached
git commit --no-edit
```

In the usual workflow, `git revert` creates the new commit itself after preparing the inverse change. Teams may instead run the revert with `--no-commit` to inspect and stage the result before committing. Do not blindly run both patterns: check whether a revert commit already exists before issuing another commit. The displayed short identifier is illustrative; use the actual commit identifier from the repository.

The maintainer reviews the resulting diff and checks that the obsolete rule is removed without deleting a newer required rule. A test validates the generated firewall configuration. The pull request description links the incident and the original change. After integration, the deployment team can identify both the original decision and its correction in history.

### Repair private work carefully

For an unshared commit that should be split into smaller commits, an operator might move the branch back one commit while retaining the working tree, then stage selected files. First check whether the changes are staged and whether any unrelated edits exist. A mixed reset commonly leaves files edited but unstaged. A soft reset leaves the staged snapshot ready for a new commit. A hard reset discards tracked modifications and should only be used when those exact changes are intentionally disposable.

If a file was staged accidentally, unstage just that path while retaining its contents. Inspect the staged diff and working-tree diff independently. This is important because Git can hold different versions of a file in the index and working tree. Review each before committing so the new snapshot contains only the intended change.


### Worked diagnostic: the staged patch is not the working-tree patch

A developer plans to amend a commit but notices that `git status --short` shows both a staged modification and a second unstaged edit to the same file. The staged diff contains the intended bug fix. The working-tree diff contains an unrelated configuration change. Amending now would include only the index snapshot, but a later commit could accidentally pick up the unrelated edit. A hard reset would risk discarding useful tracked work without clarifying which version belongs in the repair.

Inspect `git diff --cached -- file` and `git diff -- file` separately, then compare them with the relevant commit. Confirm the current branch and whether the commit has been pushed. If the intended fix is private, stage only its paths and amend only after reviewing the staged snapshot. Keep the unrelated edit in place and record why it remains unstaged. If the original commit is shared, prefer a new corrective commit or reviewed revert rather than changing the published history. Do not use a blanket reset to make the status look clean.

After the repair, inspect both diffs and status again, run focused tests, and make sure the commit contains the intended change alone. A clean working tree is useful, but a correctly understood working tree is the real safety check.
:::predict Evidence: the staged diff contains the repair, while an unrelated edit to the same file remains unstaged. What should be reviewed before amending?
Review the index and working-tree diffs separately and confirm whether the commit is shared. Amend only the intended staged snapshot if it is private; otherwise use the team's forward correction process.
:::

:::warning Common pitfalls
- **Hard-resetting before checking status.** This can destroy valuable tracked edits. Inspect and preserve the intended work first.
- **Resetting a shared branch to erase a public commit.** Teammates may have based work on it. Prefer a reviewed revert for a forward correction.
- **Amending a published commit casually.** The replacement hash can disrupt everyone who fetched the old commit.
- **Reverting without examining later dependencies.** The inverse patch may break code that now relies on the original change.
- **Confusing an unstaged edit with a staged snapshot.** Inspect both diffs because they can differ.
:::

:::exam-lens Exam focus
- Identify the working tree, index, and `HEAD` as distinct places where changes are represented.
- Compare reset modes by which references, index contents, and files they affect.
- Select revert for a shared-history correction and explain why it adds a new commit.
- Recognize that amend and reset rewrite local history by changing references or commit identity.
- Review conflicts and dependent changes before accepting an inverse patch.
:::

## Summary

- Check branch, status, and diffs before any history repair.
- Amend and reset are useful for private work when their effects are understood.
- Revert adds a corrective commit and normally preserves shared commit ancestry.
- A hard reset can discard tracked changes, so reserve it for deliberate disposal.
- Treat a repair as a reviewed code change with tests and an incident link.
