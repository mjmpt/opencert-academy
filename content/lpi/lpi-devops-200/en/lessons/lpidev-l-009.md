---
id: lpidev-l-009
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-701.3
lang: en
title: Tags and worktrees for controlled releases
summary: Use Git tags to identify release history and worktrees to support parallel tasks without mixing files.
origin: ai-draft
sources:
- url: https://git-scm.com/docs/git-tag
  title: git-tag reference
  checked: '2026-12-13'
  expect:
  - Annotated tags are meant for release
- url: https://git-scm.com/docs/git-worktree
  title: git-worktree reference
  checked: '2026-12-13'
  expect:
  - Manage multiple working trees attached to the same repository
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
A medical software vendor must prepare version 4.8 while an urgent defect fix is being developed for version 4.7. The release manager needs an exact source reference for the shipped build, while the engineer wants a second checkout to avoid stashing unfinished work or switching files repeatedly.
:::

## What you need to know

### Tags identify a point in history

A Git tag names a particular object, commonly a commit. Unlike a branch, a tag is intended to identify a fixed point rather than advance with new commits. Teams use version tags to connect source history to release notes, build artifacts, and deployment records. A tag alone does not build, sign, publish, or deploy software; automation and access policy perform those actions.

Git supports lightweight and annotated tags. A lightweight tag is a simple reference to an object. An annotated tag is a separate Git object that includes a tagger, date, message, and potentially a cryptographic signature. Annotated tags are generally more useful for releases because they can carry release metadata and signature information. If a team relies on signed tags, verify the signing identity and the project’s trust policy rather than assuming any tag is authentic.

Tags are not normally moved by everyday commit operations. A versioning mistake should be handled deliberately because other people may already have fetched the tag or used it to create an artifact. Deleting and recreating a public release tag can make two systems associate the same version name with different source. Prefer a new corrective version and preserve the original release record unless project policy requires otherwise.

### Release evidence needs a chain

A release process should state which commit is tagged and which checks completed for it. If the build runs after the tag is created, capture the resulting artifact digest and build information. If the artifact is built first, ensure the tag points to the exact source used. This chain supports incident response: a support engineer can map a running binary back to a source commit and its review.

A version tag is not itself a guarantee that the commit is safe. A maintainer can create a tag on an unreviewed branch, or a pipeline can use a tag that does not meet its policy. Protect release creation through permissions and automation. Keep release notes accurate and avoid reusing a tag name for a new binary.

### Worktrees provide parallel directories

A Git worktree lets one repository have multiple working directories attached to it. Each working tree has its own checked-out files and `HEAD`, while sharing the repository’s underlying object database and most refs. This can be useful when one person must patch an older maintenance branch while leaving current feature work open in another directory.

A branch is generally checked out in only one worktree at a time. This guard reduces accidental simultaneous edits to the same branch through separate directories. A detached worktree can inspect a commit without creating or switching a branch, but commits made there require a deliberate reference if they are to remain easy to find. Worktrees are not independent clones or backups. Removing a worktree does not create an archival copy, and corruption or loss of the shared repository affects all its worktrees.

Worktrees also consume disk for checked-out files and may run separate builds. Check generated files, caches, local configuration, and port allocation before starting multiple services. Keep environment-specific secrets outside tracked files and follow the repository’s access controls. A second checkout can reduce context switching, but it does not isolate credentials or network side effects by itself.

| Tool | What it points to or separates | Best fit | Does not provide |
|---|---|---|---|
| Branch | A movable commit reference | Ongoing line of development | A second directory or backup |
| Tag | A named fixed object reference | Release or milestone identification | Build provenance by itself |
| Worktree | A directory with its own checkout state | Concurrent tasks in one repository | Separate object storage or security boundary |
| Clone | A separate repository copy | Independent development or backup workflow | Automatic synchronization with the original |

## How it works in practice

The release manager confirms that the candidate commit passed required checks and is the intended release source. The team creates an annotated tag with a clear message, verifies the reference, and records the tag in the release process. The engineer then adds a separate worktree for the urgent maintenance branch.

```sh
git status --short --branch
git log -1 --oneline
git tag -a v4.8.0 -m "Release 4.8.0"
git show --no-patch --decorate v4.8.0
git push origin v4.8.0

git fetch origin
git worktree add ../service-4.7-hotfix -b hotfix/4.7 origin/release/4.7
git worktree list
```

The path and branch names are examples. Before creating a worktree, check that the target branch exists and is not already checked out elsewhere. The worktree command creates a new local branch from the specified remote-tracking ref. The operator should verify the resulting branch and commit before editing. A push of the tag is a separate action from pushing a branch, and repository policy may restrict who can publish release tags.

Inside the maintenance directory, run the focused test suite, commit the change, and push the hotfix branch through its normal review process. Keep the 4.8 checkout untouched. If the release branch needs the fix too, merge or cherry-pick the reviewed change according to the project’s backport process. Do not copy files manually between checkouts because that loses the clear commit relationship and can omit related changes.

When finished, inspect the worktree list and confirm the maintenance changes are committed or safely preserved. Remove only the worktree directory that is no longer needed, using Git’s worktree management command after verifying the path. Deleting a worktree directory manually can leave administrative metadata that needs pruning. Conversely, pruning metadata does not recover uncommitted content from a removed directory.

### Record artifact identity

A robust release record includes the tag name, commit identifier, build run, artifact checksum, and approval evidence. A tag makes the source reference readable; the commit identifier makes it precise. A checksum identifies the built file bytes. These values answer different questions and should not be substituted for each other.


### Worked diagnostic: a release tag and artifact disagree

Support reports that the deployed package behaves like an earlier release. The release record names tag `v4.8.0`, but its recorded commit differs from the commit used by the build job. The artifact digest matches the deployed file, so the file identity is stable; the provenance link is inconsistent. This is a release evidence problem until the team establishes which source revision produced the artifact. Moving the public tag to make the record look consistent would erase useful evidence and could cause consumers to resolve the same version name differently.

Preserve the tag object, commit IDs, build run, artifact checksum, and deployment record. Inspect the build job's checked-out revision and whether it consumed a mutable branch name or the tag. Verify the artifact digest from the registry using the approved read-only process. If the artifact came from the wrong commit, stop further promotion and follow the release incident procedure. Publish a corrected version with a new tag after required checks, and keep the original evidence available for investigation. If the recorded commit is wrong but the artifact is correct, correct the provenance record with an auditable amendment rather than altering the tag.

Then add a release gate that checks the tag target and build revision before publication and stores the digest with the run. A tag, commit, and checksum answer different questions; record all three.
:::predict Evidence: the deployed artifact digest is stable, but the release record's tag commit differs from the build job's checked-out commit. What must be preserved before deciding whether to publish a correction?
Preserve the tag object, both commit IDs, build run, checksum, and deployment record. Determine the actual artifact source. Do not move a public tag to conceal the mismatch.
:::

:::warning Common pitfalls
- **Treating a tag as a moving branch.** A release tag should continue to identify the intended source point.
- **Assuming the tag proves approval.** Verify required checks, reviewers, permissions, and signing policy separately.
- **Recreating a published version tag.** Consumers may already associate it with an artifact. Publish a new version for corrections.
- **Treating worktrees as isolated clones.** They share repository data and are not independent backups or credential boundaries.
- **Removing a worktree with uncommitted changes.** Check status and preserve work before removal.
- **Building two checkouts on the same local port.** Configure separate ports and state directories for concurrent services.
:::

:::exam-lens Exam focus
- Compare branch and tag references by whether they normally move as work advances.
- Distinguish lightweight tags from annotated tags and understand release metadata.
- Explain what repository state is shared between worktrees and why they are not backups.
- Choose worktrees when parallel checkouts are needed without switching one directory repeatedly.
- Trace a release from tag to commit and artifact evidence.
:::

## Summary

- Tags provide names for specific source objects, often release commits.
- Annotated tags carry metadata and can include a cryptographic signature.
- Worktrees support multiple checkout directories attached to one repository.
- Branches cannot generally be checked out in multiple worktrees simultaneously.
- A trustworthy release record connects source, checks, tag, build, and artifact identity.
