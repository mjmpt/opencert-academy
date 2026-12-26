---
id: ghf-l-003
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.3
lang: en
title: Read repositories, commits, and branches as parts of Git
summary: Explain how a repository contains project history, commits record snapshots, and branches provide separate
  lines of development.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-git/about-git
  title: About Git (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - The file history appears as snapshots in time called commits
  - The commits can be organized into multiple lines of development called branches
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/about-repositories
  title: About repositories (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A repository contains all of your code, your files, and each file's revision history
  - 'parallel version of your code that is contained within the repository'
- url: https://docs.github.com/en/pull-requests/reference/branches
  title: Branches (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Branches let you develop features, fix bugs, or safely experiment with new ideas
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
A public library's web team is preparing a new catalog search page while maintaining the current site. A staff member sees the term `main` and assumes it is the entire project; another calls each saved change a branch. The release coordinator needs everyone to understand the repository as a whole, commits as recorded snapshots, and branches as separate lines for proposed work.
:::

## What you need to know

### Repository: project files and their history

A Git repository is the project container that includes tracked files and their revision history. The files may include application code, documentation, tests, and configuration. A repository can be local on a developer's computer and can also have a remote copy hosted on GitHub. A clone is a local copy of a repository's data and history, so a developer can inspect prior commits and work without editing the hosted copy directly.

On GitHub, a repository is also the unit where collaborators see project files and use platform features such as issues and pull requests. The repository's visibility and permissions determine who can access it. Those platform properties do not change the basic Git meaning: the repository holds project content and its recorded history. Do not confuse a repository with an organization, which can own many repositories, or with a branch, which is one line of development within a repository.

### Commit: a recorded snapshot

A commit records a snapshot of the staged project changes in repository history. It has an identifier and metadata, including a message that should explain the purpose of the change. Commits are connected in history, so a team can compare one point with another and understand how the project evolved. A commit can include a change to one file or several related files.

The staging area lets the author choose which modifications the next commit will contain. If a developer edited the catalog page and an unrelated deployment file, they can stage only the intended files. Reviewing the staged difference before committing helps keep each snapshot understandable. The commit does not automatically include every file in the working directory, nor does it mean the change has been merged into the default branch.

### Branch: a movable line of development

A branch provides a separate line of development in the repository. Teams commonly create a branch from a default branch so a feature or fix can be developed without immediately changing that default branch. Commits made on the working branch extend its history. A pull request can then compare that branch with a base branch and present the proposed changes for review.

Branches are not separate repositories. They share repository history and can diverge as commits are added. When the work is accepted, a merge combines changes into another branch. A branch name such as `feature/catalog-search` is a label for a line of development, not a permanent copy of each file. The default branch is the repository's primary branch on GitHub and commonly serves as the base for new work, but the repository can configure a different name or default.

| Concept | What it groups or records | Example in the catalog project |
|---|---|---|
| Repository | Project files plus revision history | The complete catalog website project |
| Commit | A recorded snapshot of staged changes | Add a search input and its test |
| Branch | A separate line where commits can accumulate | `feature/catalog-search` |
| Pull request | A GitHub proposal to merge branch changes | Review the search feature before merging |

### How the three concepts relate

Think of the repository as the project and its recorded timeline. A commit is one point in that timeline. A branch is a named path through commits where new work can proceed. Multiple branches can refer to some of the same earlier commits and then gain different later commits. The branch does not duplicate the whole repository in a separate location; it identifies a line of history.

This relationship explains why a commit and a branch are not interchangeable. One branch can contain many commits. A commit can be present in more than one branch after merging. The repository can have several branches, and each branch points to a particular commit as its current tip. Changing files in the working directory alone does not create a commit or update a branch's recorded history.

## How it works in practice

The coordinator asks a developer to create a feature branch, make a focused edit, and record it before opening a pull request. The developer starts in a local clone and checks the current branch. Then they create and switch to a new branch, edit the search page, inspect the change, stage it, and commit:

```text
git status
git switch -c feature/catalog-search
git diff
git add src/catalog.html tests/catalog-search.test.js
git diff --staged
git commit -m "add catalog search field"
```

The new branch begins from the current branch's commit. The edits exist in the working directory until staged and committed. After the commit, the branch points to a new snapshot that includes the selected files. The repository now has the new commit in its local history, while the default branch remains unchanged.

After sharing the branch to GitHub, the developer opens a pull request with the default branch as the base. Reviewers inspect the changed files, discuss the implementation, and check test results. The pull request compares the proposed branch with the base branch. Once the team accepts it, merging brings the feature into the base line. The precise merge method can vary by repository policy, but the conceptual goal is to integrate the approved changes.

If work needs to pause, the branch preserves its own commits while other changes continue on the default branch. Before merging, the developer may need to incorporate updates from the base branch and resolve conflicts. A conflict occurs when Git cannot automatically combine edits, such as when two changes modify the same lines in incompatible ways. A person must review the intended result, run appropriate checks, and commit the resolution. Never resolve a conflict by blindly accepting one side without understanding the impact.

The coordinator can answer the original terminology questions precisely: `main` is the configured default branch, not the whole repository. Each commit is a recorded snapshot, and a branch is a line of development containing commits. The repository encompasses the project files and their history.

:::predict Two branches originally pointed to the same commit. A designer commits a new image on one branch. Will a teammate on the unchanged branch automatically see it in that branch’s files?
No. The new commit advances the branch used for the work. Compare the branch tips to find the image and review the change before incorporating it into the other branch.
:::

:::warning Common pitfalls
- **Calling a branch a separate repository.** A branch is a line of development inside a repository.
- **Calling a commit a working directory edit.** Uncommitted edits have not yet been recorded in history.
- **Assuming the default branch name is universal.** GitHub uses `main` by default for new repositories, but administrators can configure branch names.
- **Treating a pull request as a commit.** A pull request is a GitHub proposal that compares branches and supports review.
- **Staging everything without inspection.** Review staged files and differences so a commit captures the intended work.
:::

:::exam-lens Exam focus
- Identify a repository as project files and their revision history.
- Identify a commit as a recorded snapshot in history.
- Identify a branch as a separate line of development within a repository.
- Explain how a pull request uses branches to propose changes for review.
:::

## Summary

- A repository groups project files and recorded history.
- A commit records a snapshot of staged changes.
- A branch provides a line where new commits can be developed separately.
- Multiple branches can share earlier history and later be merged.
- GitHub pull requests compare a proposed branch with a base branch for discussion and review.
