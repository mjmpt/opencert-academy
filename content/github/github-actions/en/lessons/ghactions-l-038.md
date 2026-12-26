---
id: ghactions-l-038
exam: github-actions
objective_ids:
- gha-secure-6
lang: en
title: Pin third-party actions to immutable revisions
summary: Reduce supply-chain risk by resolving action references to reviewed commit identities and maintaining an
  update process.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - "Pin references to actions to a commit SHA in your workflow files"
  - verify it is from the action's repository and not a repository fork
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions
  title: Using pre-written building blocks in your workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You must use a commit's full SHA value, and not an abbreviated value
  - SHAs are immutable and therefore more reliable than tags or branches
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Scenario
A software publisher uses community actions to package releases and upload signed artifacts. A maintainer notices that one workflow points to a moving major-version tag, while another action is referenced through its default branch. The security owner needs a policy that makes the code reviewed today the code that runs tomorrow, without leaving dependencies frozen indefinitely.
:::

## What you need to know

### A reference determines what code runs

A workflow step using `owner/action@ref` asks GitHub to run the action identified by `ref`. A branch name such as `main` can move whenever its owner pushes. A tag such as `v3` is also a name that a repository owner may move or delete. A full commit SHA identifies a particular Git commit and is the immutable reference recommended by GitHub when a workflow needs a fixed action revision.

Pinning narrows one supply-chain risk: an action repository's later tag or branch change will not silently change the workflow's selected commit. It does not prove that the selected code is safe. Review the action source, verify the SHA belongs to the intended repository rather than a fork, assess its permissions and network behavior, and consider its transitive dependencies. A pinned action can still contain a vulnerability or malicious code if that revision was not trustworthy when approved.

GitHub's secure-use guidance also describes dependency lockfiles as a way to record and verify action commits, including transitive dependencies, for repositories that adopt that mechanism. Check current product support and organization policy before choosing between a lockfile and direct SHA references. A lockfile does not remove the need to assess the action and maintain the locked dependency set.

### Tags, branches, and full SHAs

Tags are easier for humans to read and can simplify updates, but a tag is a movable name. A branch reference is more visibly dynamic because it follows the branch tip. A full commit SHA gives stable selection, but it does not automatically receive upstream fixes. The team must deliberately review new releases, compare changes, test the update, and replace the old SHA.

| Reference form | What the workflow selects | Operational tradeoff |
|---|---|---|
| `@main` or another branch | Current branch head | Automatically follows changes, including unexpected ones |
| `@v4` or another tag | Commit currently named by the tag | Readable, but can move and needs creator trust |
| Full commit SHA | A specific commit | Stable selection; updates require review and workflow change |
| Supported dependency lockfile | Recorded action commits and possibly transitive dependencies | Centralized verification, subject to current platform support |

Some organizations enforce a policy that actions must use full-length commit SHAs. Such a policy can cover actions from GitHub and internal repositories too. Before enabling it, inventory workflow references, establish an update process, and understand any lockfile exceptions described by the current policy page. Enforcement is useful only when teams can identify and remediate rejected references.

### Supply-chain review is more than pinning

Review the action's repository, release notes, source code, permissions, and behavior around inputs and secrets. Marketplace badges or popularity are signals, not proof of safety. An action can access values available to the job, so keep secrets out of jobs that do not need them and use least-privilege token permissions. If a third-party action receives untrusted pull request content, inspect how it handles that content and whether it can write to the repository or publish artifacts.

Use a trusted source to resolve the full SHA. Confirm that the commit is in the expected upstream repository. A fork may have a similar name and a valid commit hash but different code. Record the upstream version or release associated with the SHA in a comment or dependency inventory so maintainers can later identify the intended update. Do not rely on the comment as enforcement; the SHA is the selected code identity.

### Update policy and emergency response

Pinning creates a maintenance obligation. Schedule regular review for upstream security advisories and releases. When an action update is needed, inspect the diff from the current commit, confirm the new SHA is from the original repository, run the workflow in a controlled context, and merge the reviewed pin. For an urgent vulnerability, disable or remove the affected integration if a safe revision is not yet available. Avoid switching to a floating branch as a quick fix because that removes the stable selection while increasing uncertainty.

## How it works in practice

During the publisher's audit, maintainers inventory every `uses:` entry in workflow files and reusable workflows. They mark local actions separately because those references point into the repository. For each third-party reference, they verify the owner, repository, selected revision, and job permissions. They then replace movable refs with full SHAs taken from the upstream action repository and preserve a nearby release label for maintainers.

```yaml
steps:
  - name: Check out source
    uses: actions/checkout@FULL_40_CHARACTER_COMMIT_SHA # upstream release vX.Y.Z
  - name: Package release
    uses: publisher/package-action@FULL_40_CHARACTER_COMMIT_SHA # upstream release vA.B.C
```

The placeholders above indicate that the team must insert verified full commit values; they are not valid workflow references. Do not copy a SHA from an unrelated example, a fork, or a search snippet. In a real change, compare the selected commit with the upstream repository's release and review the source diff from the previously approved commit.

The team next adds a pull request check that rejects action references that fail its approved policy. If the organization uses GitHub's native requirement for full-length SHA pins, administrators configure and test that policy at the repository or organization scope. The maintainers document how to update pins and who reviews emergency dependency changes. A rollout starts with a report-only inventory where possible, then enforcement after known exceptions are resolved.

A reviewer should be able to answer four questions from the change record: which upstream repository supplied the code, which exact commit runs, what changed from the prior approved revision, and what test covers the workflow path. This creates a traceable dependency decision without treating a hash as a security review.

### Worked diagnostic: a stable pin still needs a maintenance path

A full commit SHA keeps a workflow pointed at one action revision; it does not freeze the team's responsibility to review updates. In the publisher's inventory, distinguish external actions from local actions and record each upstream repository, exact commit, and associated release. If a security advisory affects the pinned revision, compare the candidate update with the current one and confirm the new SHA belongs to the intended upstream repository, not a similarly named fork.

Avoid solving a stale pin by replacing it with a moving branch. That restores automatic movement but also removes the stable selection the policy was meant to provide. Test the reviewed update in a controlled workflow and keep the release label as human-readable context. The comment is not enforcement; the SHA identifies the selected code.

:::predict Evidence: the action at a reviewed full SHA has an upstream security fix, but the team has not reviewed the new release. Should it replace the SHA with @main to obtain the fix immediately?
No. A branch reference follows a moving branch tip and removes stable selection without reviewing the code. Review the upstream change, verify the new full SHA in the expected repository, test it in a controlled context, and update the pin through the team's dependency process.
:::

:::warning Common pitfalls
- **Using a major tag as if it were immutable.** Tags are convenient labels, but the action owner can move them. Pin a full SHA when the policy requires stable code selection.
- **Copying an abbreviated hash.** GitHub's guidance requires the full SHA value. Confirm the full commit identity in the upstream repository.
- **Pinning a fork by mistake.** Verify the repository owner and source before approving the commit.
- **Assuming a pin guarantees safety.** Review the selected revision, permissions, inputs, and secret handling.
- **Never updating a pinned action.** A pin does not receive upstream fixes automatically. Review releases and advisories on a defined schedule.
- **Enforcing pins before inventorying workflows.** Identify all dependencies and approved exceptions first, then test policy impact before enforcement.
:::

:::exam-lens Exam focus
- Explain why a branch or tag may resolve to different code later.
- Select a full commit SHA when stable action code selection is required.
- Identify verification of the upstream repository as part of pin review.
- Recognize the maintenance tradeoff: stable revisions require deliberate security updates.
:::

## Summary

- Action references can point to movable branches, movable tags, or fixed commits.
- A full commit SHA is GitHub's immutable reference mechanism for an action revision.
- Verify the SHA belongs to the intended upstream repository and review the selected code.
- Pinning limits silent reference changes but does not establish that code is safe.
- Maintain a regular process for evaluating and testing updated action commits.
