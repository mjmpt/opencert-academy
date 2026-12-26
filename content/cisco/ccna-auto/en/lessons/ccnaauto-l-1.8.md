---
id: ccnaauto-l-1.8
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-1.8]
title: "Use Git to propose, inspect, and integrate changes"
summary: "An engineer must update a network automation repository for a branch rollout."
scenario: "An engineer must update a network automation repository for a branch rollout. The work needs a separate branch, a reviewable diff, a commit, and a safe way to share and integrate the result with a teammate's change."
sources:
  - url: https://netascode.cisco.com/docs/labs/vxlan/reference/understanding-git
    title: "A brief look at Git, Network as Code"
    checked: 2026-12-19
    expect: ["distributed version control system", "changes can be merged together"]
  - url: https://developer.cisco.com/docs/network-automation-delivery-model/cicd/
    title: "CI/CD, Network Automation Delivery Model"
    checked: 2026-12-19
    expect: ["version control system", "automated test and build system"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
An engineer must update a network automation repository for a branch rollout. The work needs a separate branch, a reviewable diff, a commit, and a safe way to share and integrate the result with a teammate's change. The engineer should be able to explain what each Git operation changes so an unfinished edit is not mistaken for an approved deployment.
:::

## What you need to know
### A local repository and a remote repository have different roles
`git clone` copies a repository into a local working directory and configures a remote, commonly named `origin`. The working directory contains the checked-out files. The local repository stores commits and branch references. The remote is a separately addressed repository used to exchange commits. A clone is not a live link that automatically synchronizes every file change.

After cloning, `git status` reports the relationship between the working tree, staging area, current commit, and configured upstream branch. Read it before switching branches or cleaning files. It helps show whether edits are untracked, modified, staged, or already committed. A clean status means the working tree has no uncommitted changes. It does not mean that the branch is up to date with the remote or that the code has passed review.

### Stage, inspect, and commit deliberate changes
Git separates editing files from preparing a commit. `git add` stages new or modified content. For a tracked file, `git add` stages its current content for the next commit. `git rm` stages removal of a tracked file and removes it from the working tree. `git rm --cached` removes a file from Git's index while leaving the working copy on disk. It does not erase the file from earlier commits.

Staging lets an engineer build a focused commit from selected changes. Use `git diff` to inspect unstaged differences and `git diff --cached` to inspect staged differences. A commit records the staged snapshot in local history. Write a message that explains the reason for the change. A commit does not automatically push the change to a remote or deploy it to a device.

Before a commit, check for generated files, credentials, unrelated edits, and unexpected deletions. If a sensitive value was staged, remove it from the staging area before committing and rotate it if it was exposed. Staging is a selection mechanism, not a security boundary. Do not rely on a later cleanup commit to remove a secret from history.

### Branches isolate changes, and merge integrates them
Use `git switch -c` to create and move to a new branch. A branch reference points to a commit and advances as new commits are made. It allows work to proceed without modifying another branch immediately. Use descriptive branch names related to the work or ticket.

To integrate work, update the target branch and merge the reviewed topic branch according to the team's process. A merge combines histories and may create a merge commit. If two edits overlap, Git can stop with a conflict. The engineer must examine the intended result, edit the conflicted files, stage the resolution, and complete the merge. Removing conflict markers without understanding both changes can produce a syntactically valid but operationally wrong configuration.

Git also supports rebase workflows, but the team should use its established approach. Rebase rewrites commit identities by replaying work onto another base. Do not rewrite shared history without understanding the coordination impact. For an exam scenario, recognize that branches separate changes, merge integrates them, and conflicts require deliberate resolution followed by testing.

### Push and pull exchange commits with a remote
`git push` sends local commits to a remote branch, subject to access and branch rules. A new local branch commonly needs an upstream association on its first push, for example `git push -u origin feature/name`. A successful push shares commits. It does not mean a pull request is approved or a pipeline has deployed the change.

`git pull` fetches remote changes and integrates them into the current branch using the configured behavior, often merge or rebase. Know the repository's policy before running it. If local and remote changes conflict, inspect status and diffs, resolve the conflict, and run tests. Fetching alone updates remote-tracking references without integrating them into the current branch. This distinction helps when you want to inspect incoming changes before applying them.

| Operation | Main effect | Typical check |
| --- | --- | --- |
| `clone` | Creates a local copy with a remote reference | Inspect `git remote -v` and `git status` |
| `add` or `rm` | Selects content or a tracked deletion for the next commit | Inspect `git diff --cached` |
| `commit` | Records staged content in local history | Read the commit message and inspect the commit diff |
| `push` | Shares local commits with a remote branch | Check remote branch and review status |
| `pull` | Fetches and integrates remote commits into the current branch | Review integration mode, conflicts, and tests |
| `branch` and `switch` | Creates, lists, or changes the current line of work | Check the branch name and uncommitted changes |
| `merge` | Integrates another branch's history | Resolve conflicts and test the combined result |
| `diff` | Shows changes between working tree, staging area, commits, or branches | Confirm the exact comparison before review |

### Diffs depend on the comparison you request
Plain `git diff` compares the working tree with the staging area. `git diff --cached` compares staged content with the current commit. `git diff main...feature/name` can be used to review changes from a common ancestor, depending on the branches and intended comparison. A diff shows textual changes. It cannot determine whether a network prefix is valid or whether a service interruption is acceptable. Pair it with domain review and automated validation.

## How it works in practice
An engineer starts with a clone, creates a focused branch, and checks the working state before editing:

```bash
git clone "$REPO_URL"
cd network-automation
git status
git switch -c change/branch-onboarding-validation
```

After editing a template and its test, inspect changes before staging, then inspect the staged selection:

```bash
git diff
git add templates/branch.yaml tests/test_branch.py
git diff --cached
git status --short
git commit -m "Validate branch onboarding data"
git push -u origin change/branch-onboarding-validation
```

The engineer opens the team's review request and waits for required approval and validation. If a teammate has updated the target branch, fetch or pull according to the repository policy. Resolve any conflict based on the desired configuration, not by accepting all changes from one side. Review the final diff and run tests on the combined branch. Only the approved deployment workflow applies the merged result to devices.

:::warning Common pitfalls
- Assuming `clone` continuously synchronizes files. It creates a local copy that must exchange commits explicitly.
- Staging every file with `git add .` without checking status. Generated artifacts or secrets may enter the commit.
- Treating `git rm --cached` as removal from all history. It only changes the index in a new revision.
- Confusing `push` with approval or deployment. It shares commits with a remote.
- Running `pull` without knowing whether the repository uses merge or rebase behavior. Follow team policy and inspect status.
- Resolving a conflict by deleting markers without validating the resulting network intent. Review and test the combined content.
:::

:::exam-lens Exam focus
- Select clone, add, remove, commit, push, pull, branch, merge, or diff for the stated workflow stage.
- Distinguish the working tree, staging area, local commit, and remote branch.
- Explain why conflicts need manual resolution and follow-up validation.
- Recognize that Git operations organize changes but do not grant production approval or perform a device deployment by themselves.
:::

:::predict The engineer has staged the branch onboarding template and test, while `git status` also lists an unrelated generated report and a teammate has pushed a change to the target branch; what sequence protects review scope and integration?
Inspect the staged diff and status, commit only the intended files, then fetch and integrate the teammate's change according to repository policy. Resolve any conflict based on the combined intended configuration, review the final diff, and run the required checks before requesting integration. A successful push only shares commits.
:::

## Summary
- Clone creates a local repository copy, and a branch isolates a line of work.
- Add and remove stage content; diff inspects unstaged or staged changes.
- Commit records staged content locally, while push shares commits remotely.
- Pull fetches and integrates remote work according to the configured policy.
- Merge conflicts need an intentional resolution, review, and testing before deployment.
