---
id: lpidev-l-007
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.3
lang: en
title: Branches and integration choices for shared delivery
summary: Choose a branch and integration approach that keeps concurrent software changes reviewable and recoverable.
origin: ai-draft
sources:
- url: https://git-scm.com/docs/git-branch
  title: git-branch reference
  checked: '2026-12-13'
  expect:
  - List, create, or delete branches
- url: https://git-scm.com/docs/git-merge
  title: git-merge reference
  checked: '2026-12-13'
  expect:
  - Join two or more development histories together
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
A software team maintains a payment service and a set of deployment manifests. Two engineers need to change the same repository during a release week. The team lead wants each change isolated, reviewed, and integrated without losing the connection between the work and the tested release candidate.
:::

## What you need to know

### A branch is a movable name

Git stores snapshots as commits. A branch name points to one commit and moves when a new commit is made while that branch is checked out. Creating a branch does not copy the repository files into a second full repository. It creates a separate line of work that can share existing commit history. This makes branches inexpensive and useful for short-lived features, fixes, and experiments.

A commit records a tree, parent reference or references, author and committer metadata, and a message. The current branch is commonly represented by `HEAD`. When a developer commits on a branch, Git advances that branch pointer. If the branch is checked out and a commit is created, the name moves forward while earlier commits remain reachable through their ancestry.

A branch does not itself enforce review or access controls. A team hosting service can add pull request rules, required checks, and permissions. Locally, Git will allow a developer to create and integrate branches regardless of the organization’s review process. Keep repository policy explicit: naming conventions help people locate work, but protection rules enforce the gate.

### Merge preserves integration history

When two lines of development have diverged, a merge combines them. If one branch is already an ancestor of the other, Git can perform a fast-forward by moving the current branch pointer forward. A fast-forward adds no merge commit. If both lines contain unique commits, Git generally creates a merge commit with both histories as parents, unless configured or instructed otherwise.

A merge commit records that the two histories were joined. It is useful when the team wants the repository graph to show integration boundaries or when parallel work has meaningful context. A merge can produce conflicts when the same region was edited incompatibly. Git pauses and marks the affected files; a developer resolves the content, stages the resolution, and completes the merge. A conflict is a request for a human decision, not a reason to accept one side blindly.

### Rebase changes the base of commits

Rebase takes commits from one line and replays them onto another starting point. The resulting commits have new identities because their parent relationships and therefore their hashes change. The file changes may be equivalent, but the history is different. Rebase can make a private feature branch appear as a straight line after the target branch advances.

The key operational distinction is whether other people rely on the commits being rewritten. Rewriting local, unpublished work is usually manageable. Rewriting commits already published and used by collaborators can invalidate their references and make later integration confusing. Agree on a policy before force-pushing rewritten history. When collaboration is uncertain, use merge to preserve the published ancestry.

### Select the workflow by coordination needs

A long-lived branch model can separate development, release, and production lines, but it requires regular synchronization and careful backports. A short-lived branch with a pull request reduces the time that work diverges. Trunk-based development keeps integration frequent and often uses feature flags to control unfinished behavior. No workflow removes the need to test the combined result.

| Approach | History effect | Useful when | Main coordination cost |
|---|---|---|---|
| Fast-forward merge | Moves a pointer, adds no merge commit | The target has not diverged | Integration boundary is not recorded as a commit |
| Merge commit | Joins histories with a two-parent commit | Preserving the fact of integration matters | Graph contains visible branches |
| Rebase | Recreates commits on a new base | Cleaning private work before sharing | Rewritten commits must not surprise collaborators |
| Direct shared-branch commits | Advances the shared line directly | Small teams with explicit controls | Concurrent work can collide without review isolation |

## How it works in practice

The payment team creates a feature branch from the current main line. The engineer checks repository state first so unrelated local changes are not accidentally included. After implementing and committing the change, the engineer fetches current remote references and checks whether main moved. The team uses a pull request to review the diff and run tests.

```sh
git status --short
git switch main
git pull --ff-only origin main
git switch -c feature/retry-timeout
# edit files and run the project's checks
git add src/retry.py tests/test_retry.py
git commit -m "Add bounded payment retry timeout"
git fetch origin
git diff --check origin/main...HEAD
git log --oneline --graph --decorate --all -12
```

The `git diff --check` step detects whitespace errors in the proposed difference. It does not prove correctness. The reviewer still checks behavior, tests, configuration compatibility, and the change request. The graph command helps show whether the feature branch has diverged from the tracked main reference. A branch that is behind may need to be updated under the team’s chosen merge or rebase policy.

For a merge-based local update, the engineer can merge the current main reference into the feature branch, resolve conflicts, run checks again, and push the resulting history. For a rebase-based policy, the engineer can rebase private commits onto the updated main reference before publishing. The exact integration command should match the hosting rules and repository policy. Avoid assuming that a green local test means the remote branch protection requirements have passed.

After approval, the host may merge the pull request using a merge commit, squash merge, or rebase merge. Squashing produces a new commit representing the pull request as one change. Rebase merging replays commits onto the destination line. These hosting operations can produce a different history shape from a local `git merge`; check which method the team uses when tracing a production change to its source review.

### Conflict handling

When an integration stops with conflicts, inspect the status and conflict markers. Understand the intended behavior on both sides before editing. Remove markers, preserve the required behavior, run focused tests, stage only resolved files, and continue or conclude the operation using the relevant command. If the conflict reflects a design disagreement rather than text overlap, ask the owners to decide before choosing a result. A syntactically valid resolution can still silently remove a required check or change.


### Worked diagnostic: a rebase is requested on a shared branch

A maintainer asks an engineer to rebase a feature branch after another commit appears in the remote history. The local branch contains three commits, and a teammate's review link points to one of their hashes. The remote branch also has new commits. The key evidence is that the branch has been shared and another person may have based work on it. Rebasing would create replacement commit IDs and can make the review and collaboration history confusing.

Before acting, fetch the remote and compare local and remote history with a graph view. Check the branch policy, identify whether the new remote commit is a prerequisite or a conflicting change, and ask the branch owner to choose the integration method. If shared history should remain stable, merge the remote branch or use the team's approved integration workflow. If the branch is confirmed private and no one depends on its existing commits, a rebase may be appropriate, but preserve a backup reference and inspect the resulting diff before pushing. Resolve each conflict according to intended behavior, not by accepting one side wholesale.

After integration, run targeted tests and inspect the commit graph and final patch. Explain any changed commit IDs in the review. The goal is to preserve a reliable collaboration record while incorporating the needed base change.
:::predict Evidence: a teammate's review link references one local commit, and the remote branch now has new commits. What should be established before choosing rebase?
Confirm who depends on the shared history and review the branch policy. For a shared branch, use the team's history-preserving integration path unless the owner explicitly coordinates a rewrite.
:::

:::warning Common pitfalls
- **Treating a branch as a backup.** A branch is a name pointing to history. It does not replace an independent backup or remote copy.
- **Rebasing shared commits without agreement.** Rewriting published identities disrupts collaborators. Confirm ownership and policy first.
- **Merging without reviewing the combined behavior.** Both changes can pass separate tests and fail together. Run checks after integration.
- **Assuming a pull request enforces policy by itself.** Configure required reviews and checks in the hosting service.
- **Resolving conflicts by accepting one whole side.** Compare intent and tests because both sides may contain necessary changes.
:::

:::exam-lens Exam focus
- Distinguish a branch pointer from a copied repository or backup.
- Explain when a fast-forward or merge commit can result.
- Compare merge and rebase by their effects on commit ancestry and identity.
- Select a workflow that fits whether commits are private or already shared.
- Recognize that review and required checks are hosting policy, not inherent branch behavior.
:::

## Summary

- Branches provide movable names for independent lines of commits.
- Merge joins histories and can preserve an explicit integration point.
- Rebase recreates commits on a new base and changes their identities.
- Resolve conflicts by understanding both changes, then test the combined result.
- Review rules and required checks must be configured by the repository host.
