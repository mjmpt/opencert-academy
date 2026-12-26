---
id: ghactions-l-034
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-2
lang: en
title: Evaluate Marketplace actions before adoption
summary: Assess an action's source, maintenance, permissions, and release reference before allowing it into a workflow.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - significant risk in sourcing actions from third-party repositories
  - always audit the source code
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions
  title: Using pre-written building blocks in your workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - use a commit's full SHA value
  - verify it is from the action's repository
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax
  title: Metadata syntax reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Actions require a metadata file
  - The preferred format is action.yml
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
A platform team is standardizing release workflows across forty repositories. A Marketplace action promises to sign artifacts, but the team has not used its publisher before. The action requests a repository token and runs code on the same runner that handles release files. The team needs a repeatable review decision before approving broad adoption.
:::

## What you need to know

### A Marketplace listing is a discovery point

GitHub Marketplace helps users find actions, but a listing is not a security certification. A verified creator badge can help establish publisher identity, but it does not prove that every release is safe, that the action is maintained, or that its code handles secrets correctly. Review the linked repository and the exact code revision that a workflow will execute.

Start with provenance. Confirm the repository owner, source location, maintainers, release history, and whether the release reference points into the expected repository rather than a fork. Read the metadata file to understand the action type, inputs, outputs, and runtime. For custom actions, GitHub requires metadata in `action.yml` or `action.yaml`; the metadata describes the action's execution. It does not prove the implementation is safe, so inspect the code path too.

### Understand what the action can reach

An action runs as part of a workflow job and can interact with the workspace, environment variables, credentials, and other job steps. A compromised action may expose secrets or use the job token to make repository changes. Review what the action reads and writes, which hosts it contacts, whether it logs input values, and whether it downloads additional code dynamically. Pay special attention to actions that run before or after a step that places sensitive material in the workspace.

Permissions are a workflow control. Specify the minimum `GITHUB_TOKEN` permissions for the job or workflow, and do not assume that a trusted brand needs broad write access. If an action only needs to read repository content, it should not receive package publishing or repository administration rights. Separate sensitive deployments into a job with only the actions and secrets that job requires.

### Select a reference that matches the review

A branch or tag reference can move. A full commit SHA pins a workflow to an exact Git object, so the code does not change just because a tag is retargeted. Verify that the SHA belongs to the intended action repository and corresponds to the release you inspected. An abbreviated SHA is not sufficient for this purpose.

A SHA pin also has a maintenance cost. It does not automatically move to later fixes, so assign an owner to monitor advisories and update the reviewed SHA deliberately. GitHub notes that Dependabot alerts for vulnerable GitHub Actions rely on semantic version references, so teams should weigh detection and update processes when choosing references. Where available, a workflow dependency lockfile can record exact action commits, verify source identity, and cover transitive action dependencies. Follow the organization's approved dependency control.

### Marketplace policy and ongoing trust

Organizations can restrict which actions are allowed. A review process can permit specific repositories or publishers, require approval for unverified actions, and deny actions that do not meet policy. The policy should align with an inventory of actions actually used. Do not confuse allowlisting with source review: a permitted action can later change if its workflow reference floats, and a trusted release can still have unsafe behavior.

Trust is not permanent. Monitor the action's repository for security advisories, releases, ownership changes, and dependency updates. Establish a response plan for withdrawing an action or updating its pinned revision. For widely reused actions, centralize the reviewed reference in a reusable workflow or controlled internal catalog, while ensuring the central component itself has a clear maintainer and update path.

A Marketplace listing is a starting point for evaluation, not proof that an action is safe for a particular repository. Read its metadata and source code, identify the maintainer, and check whether releases and security reports are handled consistently. Inspect the action's inputs, network access, scripts, and requested permissions. An action executes inside a workflow job and may interact with the token and files available to that job, so place it in a job with only the access it needs. Prefer a full commit SHA when the workflow requires a fixed reviewed implementation. A version tag is easier to read but can move, so the team needs a policy for updates and verification. For a critical deployment step, retain the review record and test an update in a lower-risk workflow first. Revisit the action when its ownership, release process, dependency set, or required permissions change. This turns adoption into an ongoing supply-chain decision rather than a one-time catalog choice.

## How it works in practice

For the proposed signing action, the platform team first reads its Marketplace description and follows the source repository link. They verify that the release tag and commit exist in that repository, inspect the metadata and implementation, and test it without production credentials. They check whether it contacts only expected endpoints and whether it emits logs that might reveal signing material. They then decide the exact permissions and inputs the workflow should provide.

A workflow reference should use the reviewed full SHA, for example:

```yaml
permissions:
  contents: read
jobs:
  sign:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@8f4b7f84864484a7bf31766abe9204da3cbe65b3
      - uses: acme-artifacts/signer@0123456789abcdef0123456789abcdef01234567
        with:
          input-directory: dist
```

The SHA shown for the hypothetical signer illustrates the full-length format, not a real vendor recommendation. Before adoption, replace it only with a verified commit from the intended repository. The example grants an OIDC permission to show that permissions are job-specific, but a real signing design should request only capabilities required by its signing mechanism. A workflow policy should also restrict which repositories can call the action.

The review record should identify the action repository, reviewed commit, release notes, inputs, permissions, network behavior, and owner responsible for updates. Test failure and cancellation paths. Confirm that debug output does not print tokens or signed payloads. Validate behavior on a throwaway repository with non-production credentials, then have the security owner approve the policy entry. If the action's publisher changes ownership or the pinned revision receives a relevant advisory, suspend use pending another review.

### Compare trust signals

| Signal or control | What it contributes | What it does not establish |
|---|---|---|
| Verified creator badge | Publisher identity signal from GitHub | Safe implementation or safe future releases |
| Marketplace popularity | Evidence that users discovered or adopted it | Code quality, maintenance commitment, or lack of compromise |
| Release tag | Human-readable release selection | Immutable code identity if the tag can move |
| Full commit SHA | Exact revision selection when verified against source repository | Automatic security updates or review of transitive downloads |
| Source audit | Review of behavior at a chosen revision | Future behavior if the workflow later uses another ref |
| Organization allow policy | Limits which actions may run | Assurance that every permitted action remains safe |

:::predict Evidence: the signing action listing has a verified creator badge, but the workflow reference is a movable tag and the action job has `contents: write`; the reviewed source only needs repository reads and OIDC. What should the platform team change before adoption?
Answer: verify and pin the inspected full commit SHA, reduce permissions to the capabilities the signing flow requires, and record an owner for future updates. The badge does not establish implementation safety.
:::

```oca-lab
{
  "id": "ghactions-l-034-action-review",
  "type": "branch",
  "title": "Review an action before broad use",
  "prompt": "Use the synthetic repository and workflow evidence to decide whether the action is ready for organization policy.",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "The Marketplace listing is popular and shows a verified creator, but its source repository has a different owner from the workflow reference. The proposed job also has `contents: write`. What should reviewers do?",
      "choices": [
        {
          "label": "Pause adoption, verify the intended repository and exact release source, inspect implementation behavior, and reduce permissions to the reviewed need.",
          "verdict": "best",
          "outcome": "The team resolves provenance and authority questions before granting trust.",
          "explain": "Marketplace signals do not replace source and permission review.",
          "next": "reference"
        },
        {
          "label": "Allow the action across all repositories because popularity and the badge prove the code is safe.",
          "verdict": "avoid",
          "outcome": "A broad policy is granted without establishing the executed code identity.",
          "explain": "Neither popularity nor a verified creator badge certifies the implementation."
        }
      ]
    },
    "reference": {
      "prompt": "The publisher confirms the intended repository, and the team reviewed commit `0123456789abcdef0123456789abcdef01234567`. How should the release workflow reference and maintain it?",
      "choices": [
        {
          "label": "Replace the SHA with a floating major tag and assume it will remain identical to the reviewed code.",
          "verdict": "avoid",
          "outcome": "The workflow may execute code that differs from the reviewed revision.",
          "explain": "Tags can move; verify each update against the source and policy."
        },
        {
          "label": "Use the verified full commit SHA and assign an owner to monitor advisories and review deliberate updates.",
          "verdict": "best",
          "outcome": "The workflow selects the reviewed revision while retaining an update process.",
          "explain": "A fixed SHA is stable but does not automatically receive later fixes."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating Marketplace presence as endorsement.** Follow the source link and review the implementation and permissions yourself.
- **Trusting a verified badge as a code audit.** Use it as one identity signal, then inspect the repository, release, and behavior.
- **Pinning an unverified fork SHA.** Confirm the commit belongs to the intended source repository and matches the reviewed release.
- **Using a full SHA and forgetting updates.** Assign an owner to track advisories and update pins through a reviewed change.
- **Granting broad token permissions to simplify setup.** Determine the minimal permission set and isolate jobs that need sensitive access.
- **Allowing an action but ignoring its dependencies.** Inspect runtime downloads and transitive components, or use a control that locks and verifies those dependencies.
:::

:::exam-lens Exam focus
- Distinguish an identity signal from evidence about implementation behavior.
- Explain why third-party actions can access job context and credentials.
- Choose a full-length, source-verified SHA when an immutable reference is required.
- Identify the update and advisory tracking responsibility created by pinning.
- Apply organization action policies alongside review of code, permissions, and maintenance.
:::

## Summary

- A Marketplace listing helps locate an action, but it does not certify its safety.
- Review the repository, metadata, implementation, release practices, and permissions.
- Third-party code can affect the job's workspace and credentials, so minimize access.
- A full commit SHA selects an exact reviewed revision when verified against the correct repository.
- Pinning requires deliberate maintenance so security fixes are adopted.
- Combine source review, least privilege, policy controls, and ongoing ownership.
