---
id: ghactions-l-024
exam: github-actions
objective_ids:
- gha-actions-5
lang: en
title: Choose an action distribution model
summary: Match public, private, or Marketplace distribution to the audience, access model, and release process.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/creating-actions/about-custom-actions
  title: About custom actions
  checked: '2026-12-13'
  expect:
  - "your repository must be public"
  - "Actions can run directly on a machine or in a Docker container"
- url: https://docs.github.com/en/actions/creating-actions/publishing-actions-in-github-marketplace
  title: Publishing actions in GitHub Marketplace
  checked: '2026-12-13'
  expect:
  - action.yml
  - GitHub Marketplace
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
A software company has built an action that applies standard labels and validates release metadata. Three groups want to use it: teams in the same organization, selected partner repositories, and unrelated customers. The platform lead must choose how to distribute each use without assuming that a Marketplace listing makes private code public or that a public repository grants access to company-only dependencies.
:::

## What you need to know

### Distribution begins with the audience

An action is reusable automation described by metadata and implemented in JavaScript, Docker, or composite steps. Its distribution model determines who can discover and access its source. A public repository is a straightforward option when broad reuse and transparent review are intended. Consumers can reference the repository and a release or commit. Public availability also means the action's source and associated documentation can be inspected by anyone, so credentials, internal endpoints, and proprietary implementation details must not be included.

A private repository keeps source access restricted, but the access behavior depends on where the action is used. Within one organization, private repository actions can support internal reuse when the organization and repository access settings permit it. A private action is not automatically usable by every repository merely because it exists. Confirm the organization policy, repository visibility, and permissions for the consuming workflow. When an action is shared outside its owning organization, private access requires a deliberate supported access arrangement. It should not be treated as a general public distribution channel.

GitHub Marketplace is a discovery and listing channel for eligible public actions. A Marketplace listing does not change the underlying repository into private content, and publishing requires a repository that meets Marketplace requirements. The action metadata file must be at the repository root for automatic listing. Keep the listing, source repository, release tags, and support information aligned. A listing is useful when external users need to find and evaluate a reusable action. It is not required for every public action.

### Repository location and references

Consumers invoke an action by specifying a repository reference, and sometimes a path within that repository. The chosen reference should make change management deliberate. A mutable branch reference can move as maintainers change code. A release tag communicates a version boundary, while a full commit SHA identifies an immutable revision of repository content. Security guidance for callers may require pinning third-party actions to full commit SHAs. The publisher should document supported versions and publish changes in a way that lets users review what changed.

An action repository can contain documentation, tests, and release notes alongside metadata and implementation. If a repository contains several actions in subdirectories, each action has its own metadata location and callers use a path reference. Marketplace automatic listing expectations differ: the action intended for listing needs its metadata at the repository root. Organize repositories around the audience and maintenance model. Do not scatter nearly identical copies across repositories unless there is a clear ownership or compatibility reason.

### Marketplace eligibility and maintenance

Before publishing, check the current Marketplace instructions for prerequisites and required metadata. The publishing flow asks the owner to select a repository and provide listing details. Use a name and description that explain the task, and classify the action with suitable categories. Terms acceptance is part of publishing. The repository must expose the action metadata in the location expected by Marketplace. These checks make the listing understandable, but they do not prove that the action is safe or maintained.

A publisher remains responsible for support and releases. Keep a changelog or release notes, test supported runner environments, and communicate breaking changes. Review issues and security reports. A Marketplace listing may attract users who cannot inspect every implementation detail before use, so keep permissions narrow and document network access, inputs, outputs, and side effects. Avoid embedding long-lived credentials. If the action needs cloud access, prefer a short-lived federation design where supported, and let the consuming repository provide its own authorization context.

### Comparing the models

| Model | Suitable audience | Main operational consideration |
|---|---|---|
| Private repository action | Controlled internal teams | Configure visibility and access for each consumer |
| Public repository action | Anyone who can access public GitHub content | Source is openly inspectable; publish stable references and docs |
| Marketplace listing | External users discovering an eligible public action | Listing has requirements and creates an ongoing support expectation |

These choices are not always exclusive. A public action can also have a Marketplace listing. A private action may be shared inside a company without a public listing. A team should select the narrowest model that still serves the intended audience, then document how consumers obtain and update it.

## How it works in practice

The platform team splits the request by audience. The internal label action stays in a private organization repository. Organization administrators confirm that allowed repositories can access the source and that workflow policy permits the action reference. The team gives its consuming workflows a versioned reference and tests access from a representative repository before rollout. It avoids referencing the default branch in production because that makes updates implicit.

For partner teams that should inspect the implementation but do not need company-only code, the team publishes a separate public action repository. It includes a root `action.yml`, usage examples, tests, and release notes. The team reviews the repository for secrets and internal endpoints before making it public. It tags an initial release and records the corresponding full commit SHA for consumers that need immutable pinning. Updating the action involves a reviewed code change, tests, a new release, and communication to consumers.

For broad discovery, the team submits the eligible public action to Marketplace. It confirms the root metadata and fills in the listing details. After publication, the team monitors issues and releases. Users can discover the action there, but their workflow still references the repository and a chosen version or commit. Marketplace discovery does not remove the need to review permissions, source code, and changes.

A useful repository metadata file has a clear name and description, typed inputs, declared outputs when appropriate, and a supported runtime declaration. It should not ask for a token unless the task needs one. If it does, explain the minimum permissions required and whether the caller can supply a token with a narrower scope. Do not use a Marketplace badge as a security review. Before adoption, the consuming organization can review maintainers, source, permissions, release history, and dependency behavior.

The release process should preserve compatibility. For a nonbreaking correction, publish a new patch-level reference according to the project's stated policy. For a behavior change that requires consumer edits, document the migration and provide a new major reference. Consumers decide when to update, which is why immutable references and clear release notes matter. A private internal action may use a coordinated rollout, but the owning team still needs to know which repositories have adopted the change.

During an incident, identify the exact action reference used by the failing run. A Marketplace name alone is not enough to reconstruct what code ran. The workflow file and run metadata identify the repository and ref. If a tag has been moved, a full commit reference provides a stronger record of the code revision. Keep a record of approved references for critical deployment workflows and review unexpected changes before rerunning them.

:::predict Evidence: internal teams need the action, selected partner repositories need controlled access, and unrelated customers should discover a separate reusable tool; the action contains company-only dependencies. Which distribution decision keeps each audience boundary explicit?
Answer: use a private repository with approved access for internal and selected consumers, and publish a separate public action only if its source and dependencies are suitable for broad access; a Marketplace listing does not grant access to private dependencies.
:::

:::warning Common pitfalls
- **Assuming Marketplace is required for reuse.** A repository reference can support reuse without a Marketplace listing.
- **Treating a private repository as automatically accessible.** Verify organization policy and consumer access explicitly.
- **Publishing internal material in a public action repository.** Review source, examples, endpoints, and history for sensitive information.
- **Putting metadata only in a subdirectory and expecting automatic Marketplace listing.** Place listing metadata at the repository root when following the Marketplace flow.
- **Using a floating reference for a controlled production dependency.** Follow the consumer's pinning policy and record the selected revision.
- **Believing a Marketplace listing certifies safety.** Review code, permissions, maintainers, dependencies, and release history.
:::

:::exam-lens Exam focus
- Match a private repository to controlled internal reuse and validate consumer access.
- Recognize that a public repository exposes source to a broad audience.
- Distinguish public action hosting from Marketplace discovery.
- Identify the root metadata requirement for Marketplace publication.
- Explain why publication still requires versioning, documentation, and maintenance.
:::

## Summary

- Select distribution based on the intended consumers and source visibility.
- Private actions need explicit access configuration for consuming repositories.
- A public action can be reused without appearing in Marketplace.
- Marketplace provides discovery for eligible public actions, with repository and metadata requirements.
- Stable references, release notes, testing, and support remain the publisher's responsibility.
