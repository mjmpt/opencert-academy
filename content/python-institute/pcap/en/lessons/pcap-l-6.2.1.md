---
id: pcap-l-6.2.1
exam: pcap
exam_version: "blueprint version 1.5, last revised 2026-11-02 (replaces PCAP-31-03; retirement date of 31-03 to confirm)"
objective_ids: [pcap-6.2.1]
lang: en
title: "Coordinating work with shared repositories, branches, commits and merge conflicts"
summary: "How a shared repository supports team work, how branches isolate changes, how clear commits and pull requests record and propose them, and how to resolve merge conflicts."
origin: ai-draft
sources:
  - url: https://devguide.python.org/getting-started/git-boot-camp/
    title: "Git bootcamp and cheat sheet (Python Developer's Guide)"
    checked: 2026-12-08
    expect: ["CONFLICT", "git rebase main"]
  - url: https://devguide.python.org/getting-started/pull-request-lifecycle/
    title: "Lifecycle of a pull request (Python Developer's Guide)"
    checked: 2026-12-08
    expect: ["Lifecycle of a pull request", "Resolving merge conflicts"]
  - url: https://pythoninstitute.org/pcap-exam-syllabus
    title: "PCAP-31-04 exam syllabus (Python Institute)"
    checked: 2026-12-08
    expect: ["Coordinate development work using shared repositories and version control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Two developers work on the same small Python project. One fixes a rule that rejects zero quantities in the order parser. The other changes the same function to report negative quantities with a clear message. Both work on the `main` branch of the shared repository, and both push on the same afternoon. The second push is rejected, because the remote branch has moved on. The developer pulls the changes and gets a merge conflict in the function. The change window closes in two hours. The team needs a way to keep each change separate, to propose it for review, and to resolve the overlap without losing either fix. This lesson covers the version control workflow that the syllabus asks for, using Git and the conventions of a shared repository.

## What you need to know

### Shared repositories

A **repository** stores the project files and their history. A **shared repository** is one copy that all team members can reach, usually on a server such as GitHub. Each developer also keeps a local copy, called a clone, and works there. The remote copy is the place where the team agrees on the current state. The Python Developer's Guide describes the same pattern for the CPython project: contributors work on their own clone, and they propose changes to the official repository.

A shared repository lets several people work in parallel. It also keeps a history, so you can see who changed a line and why, and return to an earlier state when a change causes trouble.

### Branches isolate changes

A **branch** is a named line of commits. The `main` branch holds the main line of the project. When you start a change, you create a branch from `main`, so that your work does not affect other people until you propose it. The Developer's Guide shows the pattern: create a new branch in your local clone from the main branch, make your changes there, and push the branch to your fork or to the shared repository.

Use one branch for one purpose. A branch named `fix/zero-quantity` tells the reviewer what the change does. Several branches can be worked on in parallel, and each one can be reviewed and merged on its own.

### Commits record meaningful changes

A **commit** saves a set of changes with a message. The Developer's Guide shows `git commit -m` with a message. Good commit messages say what changed and why, in a short line that can be read in a list of history. Commit small, complete steps. Each commit should leave the project in a state that you could test. A commit that mixes unrelated changes is hard to review and hard to revert.

### Pull requests propose changes

A **pull request**, also called a merge request on some platforms, proposes that a branch be merged into a shared branch. The Developer's Guide describes the lifecycle of a pull request. It includes creating the branch, pushing it, opening the request, receiving review comments, making changes, and keeping the automated checks green. Reviewers comment on the proposed code, and the author answers with new commits or a clear reply.

### Merge conflicts

A **merge conflict** happens when two branches change the same lines, and Git cannot decide which version to keep. Git stops the merge and marks the conflicting part of the file. The Developer's Guide says that when Git reports a conflict, you must resolve it before the merge is complete. You edit the file, keep the correct code, remove the markers, and then add and commit the file.

Conflicts can be prevented by keeping branches short, by updating your branch from `main` often, and by talking with the other contributors before you change the same function. The Developer's Guide shows a rebase onto `main` as one way to bring a branch up to date.

## How it works in practice

The first step is to create a branch from the current `main` and make the change. The commands below are the standard Git commands for this workflow.

```
git switch main
git pull origin main
git switch -c fix/zero-quantity
# edit parse.py and tests.py
git add parse.py tests.py
git commit -m "Reject zero quantities in parse_quantity"
git push -u origin fix/zero-quantity
```

Trace the workflow:

1. `git switch main` moves to the main branch. `git pull origin main` brings in the latest commits from the shared repository.
2. `git switch -c fix/zero-quantity` creates a new branch from the current state and switches to it. Your edits will not change `main`.
3. The edits are made to `parse.py` and the tests are added to `tests.py`.
4. `git add` stages the two files, and `git commit` records them with a clear message.
5. `git push -u origin fix/zero-quantity` sends the branch to the shared repository. The `-u` option sets the upstream branch, so later `git push` calls know where to send it.

After this, the second developer's push to `main` is not affected, because the work is on a separate branch. The developer opens a pull request from `fix/zero-quantity` to `main`.

When the second branch is merged first, the first developer's branch is behind `main`. Git may report a conflict. The Git message looks like this:

```
CONFLICT (content): Merge conflict in parse.py
Automatic merge failed; fix conflicts and then commit the result.
```

The file then contains markers around the two versions:

```text
def parse_quantity(text):
    value = int(text)
<<<<<<< HEAD
    if value < 0:
        raise ValueError("quantity cannot be negative")
    return value
=======
    if value < 1:
        raise ValueError("quantity must be at least 1")
    return value
>>>>>>> fix/zero-quantity
```

The part between `<<<<<<< HEAD` and `=======` is the version on the branch that the merge is building on. The part between `=======` and `>>>>>>>` is the version from your branch. The resolved function keeps the rule that covers both cases:

```python
def parse_quantity(text):
    value = int(text)
    if value < 1:
        raise ValueError("quantity must be at least 1")
    return value
```

The rule `value < 1` rejects both zero and negative numbers, so it keeps both intentions. After you edit the file, run the tests, then `git add parse.py` and `git commit`. Push the branch again, and the pull request updates. The reviewer sees the resolution as part of the pull request.

## Comparison: Git concepts

| Concept | What it is | Typical command | When to use it |
|---|---|---|---|
| Branch | a named line of commits | `git switch -c name` | every change, before editing |
| Commit | a saved set of changes with a message | `git commit -m "..."` | each small, complete step |
| Push | sends local commits to the shared repository | `git push` | when the branch is ready to share |
| Pull request | a proposal to merge a branch | web interface | before the change reaches `main` |
| Rebase onto main | replays your commits on top of the latest main | `git rebase main` | to update a branch and reduce conflicts |

## Common pitfalls

1. **Working directly on main.** Changes then reach the shared branch before review. Create a branch first.
2. **Mixing unrelated changes in one commit.** Reviewers cannot approve part of a commit. Split the work.
3. **Vague commit messages.** A message such as "fix" hides what changed. Name the behaviour that changed.
4. **Deleting conflict markers without reading both sides.** The two versions may both be needed. Read them, then decide.
5. **Letting a branch fall far behind main.** The longer a branch waits, the more likely a conflict becomes. Update it often.

## Exam focus

- Describe how branches let several people change the same project without interfering.
- Identify the parts of a conflict marker, and decide which version to keep or how to combine them.
- Choose a commit message and branch name that describe one purpose clearly.
- Explain why a pull request lets others review a change before it reaches the shared branch.

## Summary

- A shared repository is the agreed copy of the project, and each developer works on a local clone.
- A branch isolates one change, and `main` holds the main line of the project.
- A commit records a small, complete set of changes with a clear message.
- A pull request proposes a branch for review before it is merged.
- A merge conflict happens when two branches change the same lines, and it must be resolved before the merge completes.
- Keep branches short and update them from `main` often to reduce conflicts.
