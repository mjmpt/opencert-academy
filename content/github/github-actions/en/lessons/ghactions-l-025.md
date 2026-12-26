---
id: ghactions-l-025
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-6
lang: en
title: Releasing an action with a stable version contract
summary: Choose release tags that communicate compatibility, then maintain references users can adopt safely.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/create-and-publish-actions/using-immutable-releases-and-tags-to-manage-your-actions-releases
  title: Using immutable releases and tags to manage your action's releases
  checked: '2026-12-13'
  expect:
  - If your release contains breaking changes for existing workflows
  - If your release contains new backwards-compatible functionality
- url: https://docs.github.com/en/actions/how-tos/create-and-publish-actions/release-and-maintain-actions
  title: Releasing and maintaining actions
  checked: '2026-12-13'
  expect:
  - We recommend creating releases using semantically versioned tags
  - "Tagged releases can be published directly to GitHub Marketplace and consumed by workflows across GitHub"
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
A payroll platform team maintains an action that uploads signed build files. Several repositories call it through `uses: acme/build-upload@v2`. A proposed change renames an input and alters the artifact layout, while another change only fixes a retry condition. The release owner needs references that let consumers choose deliberate upgrade behavior and that make incompatible changes visible.
:::

## What you need to know

### A tag is a consumer interface

An action reference usually names a repository and a Git ref. For example, `acme/build-upload@v2` asks GitHub to use the ref named `v2`. That ref is part of the action's public interface. Consumers may copy it into many workflow files, so moving it changes what code those workflows receive without changing their source. A release strategy must account for both code changes and reference behavior.

Semantic version labels describe compatibility intent. A major release signals that existing callers may need edits. A minor release signals added behavior that should remain compatible. A patch release signals a compatible correction. The label alone does not prove the code is safe or that the tag cannot move. Choose the version class based on its effect on existing workflows.

### Release-specific tags and moving aliases

GitHub documents two patterns when immutable releases are enabled. A release-specific tag, such as `v1.4.2`, identifies the release commit and should remain fixed. A major alias such as `v1` can move to a newer compatible release so consumers receive compatible improvements while retaining the same workflow reference. A minor alias such as `v1.4` can move to compatible patch releases within that minor line. The precise policy depends on whether the repository enables immutable releases and how its maintainers publish tags.

These references serve different needs. A full commit SHA gives a workflow a fixed code identity, useful when a repository reviews every dependency update. A release-specific version tag is easier to recognize. A moving major tag reduces routine update work, but a future run can execute newer code with identical workflow text. An organization can impose stricter pinning than an action maintainer's aliases.

The action author must not imply that a mutable alias is immutable. Release notes should identify the release, compatibility class, changed inputs or outputs, and migration steps. Consumers should know whether their chosen ref moves. With full SHA pinning, callers use a release commit while maintainers publish independently.

### Backward compatibility is about callers

Assess compatibility from the workflow author's perspective. Adding an optional input with a safe default can preserve callers. Removing an input, changing its meaning, changing a required output, or requiring a new permission can break them. A change to an action's internal implementation might also break consumers if it changes output files, exit behavior, network access, or required runner software.

Do not treat every code change as a patch. A one-line edit that changes the default deployment target may have a large operational effect. Conversely, a substantial internal refactor can be compatible if its documented contract and observable behavior remain stable. Test existing examples and representative caller workflows. Document known platform constraints and how a consumer can migrate.

### Immutable release behavior

When immutable releases are enabled, GitHub's documented workflow distinguishes a release-specific tag from tags that can be updated later. A maintainer can create the immutable release for a deliberate snapshot, then manage major and minor aliases as the compatible line evolves. If an immutable release is not used, the Git tag update process is different. Confirm repository settings before following a procedure that force-updates aliases. Never assume that deleting and recreating a tag is a harmless way to repair a release.

If an alias points to the newest compatible commit, keep it aligned with the release. A major alias should point at the latest related minor or patch version. A minor alias should point at the latest patch version in its line. Automate this only after tests and review. Restrict who can move tags, and retain the release record. This helps incident responders identify the code a workflow ran.

### Compare common reference strategies

| Reference | What the caller gets | Operational tradeoff |
|---|---|---|
| Full commit SHA | A fixed commit identity | Updates require an explicit caller change |
| Release tag such as `v2.3.1` | A readable release identifier | Safe only when release tags are maintained as fixed snapshots |
| Major alias such as `v2` | Latest compatible release in that major line | Convenient upgrades, but code can change without workflow edits |
| Branch such as `main` | Whatever commit the branch currently names | Fast iteration, weak release predictability for production callers |

The organization may require a reference format through policy. A publisher should give consumers enough information to satisfy it. A repository that pins actions by SHA can use a reviewed dependency update process. A small project may choose a major alias and monitor release notes. The risk decision depends on the consumer's operational context, not the version string alone.

## How it works in practice

The payroll team separates a breaking input rename from a retry bug fix. It tests both changes against a fixture workflow and a staging caller. The rename becomes a new major release because existing workflows pass the old input. The retry correction becomes a patch release on the compatible line. The release notes explain the old and new input names and show the migration.

The action repository uses a release branch for validation. A workflow runs tests for the proposed commit, then the release owner reviews the results and creates a release-specific tag. After publishing, the owner advances the maintained major alias to the new compatible release. The exact commands depend on repository release settings, so the owner checks the immutable release configuration before moving any tag.

```yaml
steps:
  - name: Upload payroll artifacts
    uses: acme/build-upload@v2
    with:
      destination: payroll-staging
```

This reference is readable, but the caller has accepted the maintainer's compatible-update policy for `v2`. If the enterprise requires immutable inputs, a dependency update review records the selected commit instead. That workflow may look like this:

```yaml
steps:
  - name: Upload payroll artifacts
    uses: acme/build-upload@0123456789abcdef0123456789abcdef01234567
    with:
      destination: payroll-staging
```

The sample SHA is illustrative and must be replaced with a verified release commit. The team records the release URL and commit in its dependency review. It does not copy an unverified SHA from an issue comment. For a major release, migration work updates the renamed input and runs the calling repository's tests before merge.

The release checklist covers contract review, tests against supported runner environments, release notes, immutable release creation where enabled, and alias updates. The owner checks that the tag resolves to the intended commit after publication. If the alias moved too early, callers might execute code before the documented release is ready. If it was not moved, consumers using the alias will not receive the compatible release as intended.

For a security correction, document the affected release range and the fixed release. Consumers pinned to a SHA need an explicit update. Consumers using a moving alias may receive the correction on a later run, but should still inspect the release notes and confirm that the new behavior is appropriate. A mutable tag is not a substitute for incident communication.

:::predict Evidence: consumers reference `@v2`, and a proposed release changes a required input in a way that breaks existing callers. Which release action preserves the version contract?
Answer: keep the `v2` reference on a backward-compatible release, publish the breaking contract under a new major reference after review, and communicate the change; consumers needing an exact revision can pin a reviewed full commit SHA.
:::

```oca-lab
{
  "id": "ghactions-l-025-release-contract",
  "type": "branch",
  "title": "Keep a breaking action release behind a new contract",
  "prompt": "Use the synthetic consumer and release-tag evidence to preserve compatibility.",
  "start": "breaking",
  "nodes": {
    "breaking": {
      "prompt": "Several repositories use `@v2`. The proposed action release changes a required input and breaks those callers. How should the publisher handle the change?",
      "choices": [
        {
          "label": "Keep the `v2` alias on a compatible release and publish the breaking contract under a new major reference after review.",
          "verdict": "best",
          "outcome": "Existing callers retain the expected contract while new adopters can select the changed interface.",
          "explain": "A tag is part of the consumer interface; a breaking input change needs a deliberate version boundary.",
          "next": "pin"
        },
        {
          "label": "Move `v2` to the breaking implementation without updating callers or release notes.",
          "verdict": "avoid",
          "outcome": "Existing workflows can fail without a caller edit or clear migration path.",
          "explain": "A movable alias should not silently change the contract."
        }
      ]
    },
    "pin": {
      "prompt": "A regulated consumer requires the exact action revision to remain stable until an approved update. What reference should its workflow use?",
      "choices": [
        {
          "label": "Use `@main` because it always provides the most recent implementation.",
          "verdict": "avoid",
          "outcome": "The action source can change without a caller workflow edit.",
          "explain": "A branch reference does not identify a fixed revision."
        },
        {
          "label": "Use a reviewed full commit SHA from the intended action repository and update it through the normal dependency review.",
          "verdict": "best",
          "outcome": "The workflow requests an exact source revision and future changes remain deliberate.",
          "explain": "Verify the SHA origin and maintain reviewed updates."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Calling a breaking change a patch.** Existing workflows can fail when an input or output contract changes. Classify from the caller's point of view and provide a migration path.
- **Assuming a version-looking tag cannot move.** A semantic label alone does not enforce immutability. Check the repository's release settings and tag controls.
- **Advancing an alias before release validation.** Callers may run unreviewed code. Gate tag movement on successful validation and release approval.
- **Using `main` for production without a reason.** The branch can change between runs. Prefer a reviewed release ref or commit pin that matches local policy.
- **Publishing release notes without the exact contract changes.** Consumers cannot judge upgrade impact. List changed inputs, outputs, permissions, and migration actions.
- **Treating a SHA as proof of trust.** A SHA identifies code but does not establish that the code is safe. Review provenance and source before adopting it.
:::

:::exam-lens Exam focus
- Classify a change as major, minor, or patch based on compatibility for existing workflow callers.
- Explain how release-specific tags differ from maintained major and minor aliases.
- Select a fixed commit reference when reproducibility or policy requires it.
- Describe release controls that prevent accidental tag movement.
:::

## Summary

- Action versioning communicates compatibility expectations to workflow consumers.
- A release-specific tag can identify a fixed snapshot, while an alias may intentionally move.
- Major, minor, and patch choices depend on the effect on callers.
- Test and review before publishing or moving a maintained tag.
- Consumers choose between readable aliases and fixed commit references according to policy and risk.
