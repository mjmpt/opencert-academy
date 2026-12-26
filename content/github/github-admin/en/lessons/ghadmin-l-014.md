---
id: ghadmin-l-014
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-2.4
lang: en
title: Set standards for workflows, branching, reviews, and releases
summary: Establish enforceable GitHub Actions standards and connect them to reviewable branch and release processes.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/actions/concepts/about-actions-policies
  title: About Actions policies
  checked: '2026-12-13'
  expect:
  - Actions policies are available at the enterprise, organization, and repository levels
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/enforcing-policies/enforcing-policies-for-your-enterprise/enforcing-policies-for-github-actions-in-your-enterprise
  title: Enforcing policies for GitHub Actions in your enterprise
  checked: '2026-12-13'
  expect:
  - Require actions to be pinned to a full-length commit SHA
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
A software publisher discovers that product teams have copied different workflow templates into dozens of repositories. Some workflows run third-party actions by mutable tags, and repository owners can enable events that the security team has not reviewed. A release workflow also needs a controlled exception for a vendor action. You are asked to establish enterprise standards without disabling legitimate builds.
:::

## What you need to know

### Standards need a clear level of control

GitHub Actions settings exist at enterprise, organization, and repository scopes. An enterprise policy can set a consistent baseline across organizations. Organization settings can tailor that baseline for a business unit when enterprise policy permits. Repository settings and workflow files handle local needs, but they should not undermine centrally enforced requirements.

Policies and workflow syntax solve different problems. A workflow file declares jobs, triggers, permissions, and referenced actions. Actions policies determine which workflows or actors can run under the configured protections. A repository convention alone is weak if every team can change it. Conversely, an enterprise allowlist can limit sources but does not review whether a workflow has appropriate permissions or safe handling of data.

### Control events and actors

Workflow execution protections can restrict who may trigger workflows and which events are permitted. Event choices include `push`, `pull_request`, `pull_request_target`, and `workflow_dispatch`. Actor rules can distinguish contributors from identities allowed to execute workflows. This matters when an event could expose a privileged token or secrets to untrusted changes. The safest standard is to allow only the actors and events required by an approved process, then test that routine developer work still functions.

A central policy can override a permissive or misconfigured repository workflow. If a run is blocked, the administrator should read the policy error, identify the responsible scope, and decide whether the workflow has a valid business need. Do not respond by broadening the enterprise rule for every organization when a narrow repository or action exception is sufficient.

### Govern action sources and references

An enterprise can allow all actions, only actions and reusable workflows in the enterprise, or enterprise content plus selected external sources. A strict enterprise-only choice also blocks actions authored by GitHub, including commonly used actions. Therefore, a usable policy needs an explicit inventory of required actions and a maintenance process for that inventory.

A full-length commit SHA identifies an immutable revision more precisely than a tag or branch. Enterprise policy can require actions to be pinned to a full-length SHA. Reusable workflows can still be referenced by tag under the documented policy behavior, so teams must understand the distinction. Dependency lockfiles can also affect how the policy evaluates references. Review the current policy documentation before designing an allowlist around tags.

Reusable workflows reduce duplicated workflow logic. They do not automatically make a caller safe. The caller still chooses the trigger and passes inputs and secrets according to the workflow interface. Administrators should review who can modify the reusable workflow, which repositories can call it, the permissions granted, and how breaking changes are introduced.

| Standard | Enterprise control | Repository responsibility |
|---|---|---|
| Allowed workflow actors | Define centrally permitted actors | Limit write access and document authorized operators |
| Permitted events | Block risky or unnecessary trigger events | Use only events needed for the build or release |
| Action sources | Allow enterprise and selected external sources | Reference approved actions at reviewed versions |
| SHA pinning | Require full commit SHA for actions | Update pins through reviewed change requests |
| Reusable workflows | Permit approved shared workflow sources | Pass minimal inputs and permissions |

## How it works in practice

The publisher’s approved inventory contains a shared build workflow, `actions/checkout`, and one vendor release action. The vendor action has a reviewed commit SHA. Teams need `push` and `pull_request` for normal validation, while manual release dispatch is restricted to release maintainers.

1. At enterprise settings, open **Policies**, then **Actions**. Confirm which organizations may use Actions and whether any policy already controls action sources.
2. Select the enterprise plus selected non-enterprise actions pattern. Add the required GitHub-authored action and the vendor release action using reviewed references. Confirm whether lockfiles are in use before choosing allowlist syntax.
3. Require actions to use full-length commit SHAs. Create a maintenance ticket to review updates, because pinned references do not float to new versions.
4. Configure workflow execution protections for actors and events. Permit the expected pull request and push processes. Restrict manual dispatch to the release group and evaluate whether any workflow needs `pull_request_target` at all.
5. Publish a reusable build workflow from a controlled repository. Give callers a documented interface and minimum required token permissions. Require code review for changes to that repository.
6. Test with one internal repository and one repository that should be denied. Verify expected successful runs, blocked event messages, and the behavior of code scanning. Actions policies should be evaluated without disabling Actions if code scanning depends on it.
7. Roll out to a pilot organization, publish the decision and exception process, then expand. Track denied runs so administrators can distinguish an unapproved workflow from an omitted legitimate dependency.

The target state is a centrally governed, reviewable workflow supply chain. Teams keep autonomy over build steps inside the guardrails. An exception names the repository, action, reason, owner, and review date. This is more manageable than an undocumented global wildcard or a policy that blocks every workflow.

### Branch, review, and release conventions

Workflow governance sits alongside source control governance. A team can require pull requests, code owner review, status checks, and protected release branches through repository rules and branch protection settings. These controls answer who can merge a change and which checks must pass. Actions policies answer which workflows and action sources are allowed to execute. The controls complement each other, but neither substitutes for the other.

For a release, make the required checks visible on the pull request and keep the release workflow owned by a small, reviewed group. Limit write permissions for the workflow token to what the job needs. Separate validation of untrusted contributions from publishing steps that hold credentials. When teams report blocked runs, capture the event, actor, repository, and policy level. That evidence lets an administrator adjust a narrow rule without weakening unrelated repositories.

### Evidence review: a release workflow can run an unapproved action

Before a release, a repository administrator finds that the workflow uses an action reference that is not pinned to a full length commit SHA. The enterprise policy requires SHA pinning. A second workflow in the same repository uses a SHA pinned action and passes its checks. The release manager reports that the first workflow has run successfully for months and asks for a temporary exception. Successful prior runs are evidence that the workflow executed, but not that it meets the enterprise policy.

The administrator compares three explanations. The action may be approved but referenced in a mutable way, leaving a supply chain control gap. It may be outside the enterprise’s permitted action policy, which is a separate restriction. Or the release is urgent enough to require the documented exception process. The admin checks the effective enterprise, organization, and repository policies and inspects the exact action reference. The working SHA pinned workflow shows the required pattern is already in use locally. No evidence yet shows that the release depends on the unpinned action or that a policy exception has been approved.

The resolution is to identify the action revision that the workflow is intended to run, validate the change through the repository’s normal review and checks, and update the reference to a full length SHA if that revision is approved. The administrator verifies the workflow under the effective policy before the release. If the team cannot validate a safe revision in time, it escalates through the organization’s documented exception authority and records scope, reason, owner, and review point. The administrator does not silently relax the enterprise policy or treat a green prior run as approval.

Branch and release controls support this decision by keeping the workflow change reviewable and associating the release with its validated source revision. A workflow policy setting does not replace code review, required status checks, or release authorization. The case record should preserve the original reference, approved replacement, check results, and any exception decision so the next release does not repeat the same ambiguity.

:::predict ghadmin-l-014-predict Given the enterprise requires full length SHA pinning and only prior successful runs support the current mutable action reference, what must happen before the release workflow runs under policy?
The action reference must be changed to an approved full length commit SHA and validated through the repository’s review and checks, or the authorized exception process must explicitly approve a bounded exception. A history of successful execution does not meet the stated pinning requirement.
:::

```oca-lab
{
  "id": "github-admin-014-action-policy-release",
  "type": "branch",
  "title": "Resolve an action policy release block",
  "prompt": "Use the effective policy and workflow evidence to select a compliant release decision.",
  "start": "reference",
  "nodes": {
    "reference": {
      "prompt": "The enterprise requires actions to be pinned to a full length commit SHA. The release workflow uses a mutable action reference. Another workflow uses a SHA and passes. What is the best next step?",
      "choices": [
        {
          "label": "Identify and approve the intended action revision, update the reference to its full length SHA, then review and validate the workflow.",
          "next": "release",
          "verdict": "best",
          "outcome": "The workflow is brought into the stated policy",
          "explain": "The policy names a specific pinning requirement. A passing workflow using a SHA demonstrates a viable local pattern, while the mutable reference remains noncompliant. Review and validation confirm the intended revision."
        },
        {
          "label": "Keep the mutable reference because it has run successfully for months.",
          "verdict": "avoid",
          "outcome": "Execution history is mistaken for policy compliance",
          "explain": "Prior success does not satisfy the enterprise requirement to pin actions to a full length commit SHA. The reference must be corrected or an authorized exception considered."
        }
      ]
    },
    "release": {
      "prompt": "The intended SHA is known, but its workflow validation has not completed before the release window. What is the defensible decision?",
      "choices": [
        {
          "label": "Hold the workflow until validation completes, or seek a bounded exception from the documented authority with an owner and review point.",
          "verdict": "best",
          "outcome": "Release risk remains under accountable control",
          "explain": "The known SHA resolves the reference format but does not prove the workflow change is safe. Validation or an explicit authorized exception is needed before proceeding."
        },
        {
          "label": "Disable the enterprise pinning policy for every repository until the release is complete.",
          "verdict": "avoid",
          "outcome": "A local release issue creates enterprise wide exposure",
          "explain": "The evidence identifies one workflow. Relaxing the enterprise control broadly is disproportionate and bypasses the documented exception authority."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Allowing only enterprise actions without checking dependencies.** This can block GitHub-authored actions such as checkout. Inventory required sources first.
- **Treating a tag as immutable.** Tags can move. Use reviewed full commit SHAs when the policy requires immutable references.
- **Disabling Actions to solve action-source risk.** That can also block code scanning and GitHub Code Quality workflows.
- **Allowing every actor to dispatch privileged workflows.** Separate contributors from trusted release operators.
- **Assuming reusable workflows remove caller risk.** Review caller triggers, permissions, inputs, and secret passing.
:::

:::exam-lens Exam focus
- Distinguish workflow syntax from enterprise policy enforcement.
- Choose an appropriate scope for a company-wide standard and a narrow exception.
- Compare event and actor controls with action-source allowlists.
- Explain why SHA pinning and reusable workflow governance support repeatable administration.
:::

## Summary

- Actions policies can govern workflow execution at enterprise, organization, and repository levels.
- Actor and event rules constrain who can run which workflows.
- Action-source policies need a tested inventory to preserve required dependencies.
- Full-length commit SHAs identify exact action revisions more reliably than mutable tags.
- A reusable workflow still requires careful caller permissions and ownership.
