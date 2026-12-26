---
id: ghactions-l-039
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-7
lang: en
title: Set an action policy that matches the trust boundary
summary: Restrict which actions can run, then make the exception path explicit and reviewable.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository
  title: Managing GitHub Actions settings for a repository (GitHub)
  checked: '2026-12-13'
  expect:
  - require actions to be pinned to a full-length commit sha
  - "limit the actions and reusable workflows a workflow can run"
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/managing-organization-settings/disabling-or-limiting-github-actions-for-your-organization
  title: Disabling or limiting GitHub Actions for your organization (GitHub)
  checked: '2026-12-13'
  expect:
  - "limit the actions and reusable workflows a workflow can run"
  - require actions to be pinned to a full-length commit sha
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
A health services company finds an unfamiliar third-party action in a pull request from a team repository. The action requests a write-capable token and has no documented owner. The platform team needs to keep approved automation available while preventing unreviewed actions from running across the organization.
:::

## What you need to know

### Policy scope and inheritance

GitHub Actions policy settings control which actions and reusable workflows people can use. An organization can set a policy for its repositories, and a repository can have its own settings within the limits imposed above it. Enterprise settings can also establish a broader boundary. The effective setting matters: a repository administrator cannot use a local allow list to override a more restrictive organization policy. When a workflow fails before its first step because an action is disallowed, check the governing enterprise and organization settings before changing YAML.

The broad choices have different trust consequences. Allowing all actions gives authors the most flexibility, but every workflow author becomes responsible for evaluating new dependencies. Allowing actions created by GitHub narrows the source set, yet does not mean every action in every allowed category is appropriate for every job. A selected-actions policy offers a narrower list. It can allow actions from specific owners, selected repositories, or selected tags and branches, depending on the policy pattern. Those patterns should correspond to a real review decision, not a convenient wildcard that makes the policy meaningless.

GitHub also provides a setting that requires actions to be pinned to a full-length commit SHA. A tag such as `v4` is readable and convenient, but its target can move. A full commit SHA identifies a particular revision. Pinning makes the code reference stable; it does not certify that the code is safe. Review the action source, maintainer, permissions, release history, and behavior before approving the SHA. Repeat that review when deliberately updating it.

### Unverified creators and review evidence

A creator or publisher verification indicator is one signal about identity. It does not replace code review, provenance checks, or an assessment of what an action can access. Conversely, an action without a verification badge is not automatically malicious. If organizational policy permits it, an owner can document why it is needed, inspect the source and dependencies, check the exact revision, and record a named reviewer. The critical question is whether the organization has an explicit, auditable basis for trusting that exact action version.

Treat actions as software dependencies. They execute with the permissions, environment, and input data available to their job. A marketplace listing is a discovery mechanism, not a security approval. Read `action.yml` and the implementation, confirm that the repository belongs to the expected maintainer, and check whether the action passes untrusted values to shell commands. Limit `GITHUB_TOKEN` permissions independently. A trusted action with broad permissions can still cause unnecessary damage if compromised or misconfigured.

### Build a policy that can be operated

A useful policy defines a default, an allow-list maintenance owner, a review record, and an update process. Keep the allowed set small enough that reviewers can understand it. Use exact repository and ref patterns where practical. If a team needs a new action, the request should identify its purpose, source repository, selected revision, required permissions, and fallback. The policy owner can then add a narrow exception, and a second reviewer can confirm the source and SHA.

A deny-by-default approach reduces surprise, but it shifts work to governance. Teams need a route for requesting approved dependencies and enough notice to update workflows. If the policy allows all actions from a selected organization, a compromised or newly published repository under that organization could expand the trusted set. Scope should match ownership and review capability. Policy exceptions should be removed when no workflow requires them.

An action policy is an operational rule, so it needs an exception process that can be followed during a real change window. Define whether repositories may use all actions, only actions in selected owners, or only a reviewed internal set. Consider reusable workflows in the same policy because they can introduce additional actions into a run. If a team requests an exception, ask for the repository, exact action reference, purpose, maintainer, and review evidence. Record the decision and a review date rather than granting an open-ended wildcard. Make sure teams understand the policy's effect on existing workflows before enforcement, and identify blocked runs through the Actions interface. At the repository level, verify that local settings do not contradict organization policy. A useful policy is strict enough to reduce surprise but clear enough that maintainers can update dependencies without bypassing governance. Reassess the allowlist when an action changes ownership or release practices.

## How it works in practice

A central platform team first inventories workflows and records each external action repository and reference. It compares the list with the organization’s policy, checks each implementation, and selects approved full commit SHAs. It then applies a selected-actions policy and communicates the request path to repository owners. For a new dependency, a pull request includes the action’s purpose and exact reference. The reviewer verifies the source and permissions, then the policy owner adds only the necessary pattern.

A repository workflow might contain:

```yaml
steps:
  - uses: actions/checkout@<reviewed-full-commit-sha>
    with:
      persist-credentials: false
```

The placeholder represents a real reviewed 40-character commit SHA, not a literal value to paste. The team checks GitHub’s current documentation for policy pattern syntax and the exact behavior of its organization setting. It does not infer a pattern from a different policy scope. After changing policy, run a small representative workflow and inspect the audit trail or settings page to confirm the intended policy is effective.

When a run reports that an action is blocked, the incident owner records the repository, workflow, action reference, event, and policy scope. If it is an approved dependency with an outdated tag, update the workflow to the reviewed SHA and test it. If the action is unknown, do not broaden the policy just to get a green check. Find the workflow owner and determine whether a supported GitHub action or a maintained internal action can meet the need.

| Control | What it constrains | What it does not prove |
|---|---|---|
| Selected action allow list | Which sources or refs workflows may invoke | That allowed code is benign |
| Full-SHA requirement | Which immutable revision is referenced | That the selected revision was reviewed |
| Publisher verification | A signal about publisher identity | That the implementation follows least privilege |
| Job token permissions | Resources the workflow token may change | That action code has no other exposed secrets |

### Worked diagnostic: resolve a blocked action at the governing scope

A workflow blocked before its first step may be enforcing policy rather than failing in action code. Record the repository, workflow, event, exact action reference, and error, then check enterprise and organization settings before editing YAML. A repository-level allow list cannot override a more restrictive setting above it. If the action is unknown and requests a write-capable token, do not widen the policy just to get a green run.

For a legitimate dependency request, ask for the purpose, upstream repository, exact revision, permissions, and review evidence. Verify the owner and source, inspect the action implementation and its access to job data, then have the policy owner add only the narrow pattern required. Recheck the effective setting and run a representative workflow. Remove an exception after no workflow needs it.

:::predict Evidence: a repository run is blocked before its first step by organization policy. The action's owner is undocumented, its workflow job has write permission, and a maintainer proposes allowing every action from any owner. Should the policy owner add that wildcard?
No. First verify the governing policy scope and evaluate the exact action source, owner, revision, and required permissions. If approved, add a narrow exception for the reviewed dependency and keep the job's token permissions least-privileged. A broad wildcard would allow unrelated sources without establishing trust.
:::

```oca-lab
{
  "id": "gha-039-action-policy-review",
  "type": "branch",
  "title": "Review a blocked action before granting an exception",
  "prompt": "Synthetic policy request: an unfamiliar action is blocked before the first step. Its maintainer is unclear, the workflow requests a write-capable token, and the platform policy permits only reviewed action references. Choose the review step, then the policy change.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "What should happen before any allow-list change?",
      "choices": [
        {
          "label": "Verify the exact upstream repository and revision, inspect its code and permissions, and record a named review.",
          "verdict": "best",
          "outcome": "This establishes what code is being requested and what access it needs.",
          "explain": "A blocked action is not a reason to trust an unknown source.",
          "next": "second"
        },
        {
          "label": "Allow all actions from all owners so the workflow can run.",
          "verdict": "avoid",
          "outcome": "This removes the source boundary without resolving ownership or permission concerns.",
          "explain": "Review the exact dependency and keep scope narrow."
        }
      ]
    },
    "second": {
      "prompt": "The action passes review and is required by this workflow. What policy response fits?",
      "choices": [
        {
          "label": "Remove the organization policy and let repository maintainers decide independently.",
          "verdict": "avoid",
          "outcome": "That broadens trust for unrelated workflows and repositories.",
          "explain": "Keep the governing policy intact."
        },
        {
          "label": "Have the policy owner add the narrow reviewed source or reference pattern, then verify effective settings.",
          "verdict": "best",
          "outcome": "A narrow exception matches the approved dependency while preserving the policy boundary.",
          "explain": "Record the decision and review date."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a marketplace badge as approval.** Review the source and exact revision, then record the decision.
- **Allowing every action to unblock one workflow.** Identify the failed reference and grant the narrowest justified policy exception.
- **Assuming a full SHA means safe code.** Pinning makes the reference stable; human or automated review still has to assess behavior.
- **Using a broad owner wildcard without ownership review.** Confirm who can publish under that scope and whether the organization can review changes.
- **Forgetting reusable workflows.** Include reusable workflow sources in the inventory and policy analysis, not only individual actions.
- **Changing repository settings without checking inheritance.** Determine whether enterprise or organization controls govern the effective setting.
:::

:::exam-lens Exam focus
- Choose a selected-actions policy when an organization needs an explicit source allow list.
- Explain the security benefit and limitation of full-length commit SHA pinning.
- Distinguish publisher identity signals from an implementation security review.
- Diagnose a blocked action by checking effective policy scope and the referenced source.
:::

## Summary

- Action policies control eligible dependencies at enterprise, organization, and repository scopes.
- Narrow allow lists reduce exposure but require a maintained exception process.
- Full commit SHAs make references immutable, not inherently trustworthy.
- Review source, permissions, publisher, and exact revision before approval.
- Keep reusable workflows in the same dependency inventory.
