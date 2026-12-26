---
id: ghadmin-l-028
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-4.2
lang: en
title: Enforce organization policy for GitHub Actions
summary: Set central workflow and action rules that let teams build while blocking unapproved execution paths.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-organization-settings/disabling-or-limiting-github-actions-for-your-organization
  title: Disabling or limiting GitHub Actions for your organization
  checked: '2026-12-13'
  expect:
  - You can choose to disable GitHub Actions for all repositories in your organization
  - Require actions to be pinned to a full-length commit SHA
- url: https://docs.github.com/en/actions/concepts/about-actions-policies
  title: About Actions policies
  checked: '2026-12-13'
  expect:
  - Actions policies are available at the enterprise, organization, and repository levels
  - define an allowlist that controls who can trigger GitHub Actions workflows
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
A regional payments company finds that several repositories use third-party workflow actions that have not passed supplier review. Teams still need GitHub Actions for builds, but security requires a known action set and predictable trigger permissions. You are asked to establish organization policy without breaking the approved release workflows.
:::

## What you need to know

### Policy scope and precedence

GitHub Actions settings include controls at enterprise, organization, and repository scope. Organization owners manage organization settings in **Settings, Actions, General**. An enterprise can impose a policy that an organization cannot loosen. Start by checking the enterprise policy before troubleshooting a disabled or unavailable option. Repository workflow files cannot override a central restriction.

The organization policy can disable Actions for every repository, allow only selected repositories, or govern which actions and reusable workflows are available. These are different decisions. Disabling the service stops workflow execution. Restricting repositories limits where execution is possible. Restricting action sources controls the dependencies a workflow may call. A company that still needs builds should avoid using a total disable as a substitute for dependency governance.

### Allowing approved actions

An allow policy can permit actions from selected owners or repositories. Depending on the chosen policy, administrators can allow GitHub-authored actions, Marketplace actions from verified creators, and specified actions or reusable workflows. An organization-only policy blocks actions authored by GitHub as well as external publishers. That can block common dependencies such as `actions/checkout`, so enumerate the actual workflow dependencies before enforcing it.

An action reference usually has the form `OWNER/REPOSITORY@TAG-OR-SHA`. A reusable workflow reference includes its repository path and workflow file. Policies may match tags, branches, or commit SHAs. Tags are mutable references. Requiring a full-length commit SHA makes the referenced code immutable at the workflow reference level. It also requires a maintenance process to review and update pins when approved versions change.

Dependency lockfiles affect matching. When a workflow is covered by a dependency lockfile, policy evaluation checks each locked dependency by its commit SHA. A policy entry naming only a tag may not match the locked dependency. Administrators should account for lockfile behavior when choosing exact allowlist entries. Test policy changes against representative workflows before broad rollout.

### Trigger protections

Actions policy can govern who may trigger workflows and which events may run them. Actor rules distinguish contributors from identities permitted to start workflows. Event rules can control events such as `push`, `pull_request`, `pull_request_target`, and `workflow_dispatch`. This helps reduce the chance that untrusted input reaches a privileged workflow or that an untrusted identity starts a sensitive manual deployment.

Treat event restrictions as part of workflow design. For example, a deployment may legitimately require a manual dispatch from a release manager, while a test workflow may run for pull requests. Apply the smallest permissions and event set that fits the process. A denied run fails with a policy error, which is useful evidence that a control applied. It is not proof that every workflow is configured safely.

### Testing and operational ownership

Before enforcement, inventory workflows and reusable workflows across the organization. Record the action owner, repository, version reference, trigger events, required secrets, and repository purpose. Ask maintainers to replace unapproved dependencies or document why an exception is needed. A broad wildcard allowlist can reduce friction but also weakens the review boundary.

Roll out a change in a test organization or limited repository set where possible. Capture representative build, pull request, and release runs. Then enforce centrally and watch failures. When a job fails, distinguish a policy denial from a missing permission, invalid workflow syntax, or unavailable runner. A policy error identifies a central rule that must be resolved by an administrator, not by editing workflow YAML to bypass it.

## How it works in practice

The payments company has three approved external dependencies and one internal reusable deployment workflow. The security team requires exact action versions, while release engineers need a manual production trigger. Start with an inventory and validate the policy in a test repository.

In the organization, open **Settings, Actions, General**. Choose the policy that allows GitHub-authored actions and only the specified external actions and reusable workflows. Include each exact approved dependency reference and the internal workflow path. Do not select organization-only actions if workflows need `actions/checkout` or other GitHub-authored actions. Enable full-length SHA pinning after maintainers update each action reference and confirm the resulting run.

The workflow should express only the intended trigger and permissions. This illustrative fragment uses a pinned action reference and does not grant broad token rights:

```yaml
name: Verify release
on:
  workflow_dispatch:
    inputs:
      release_tag:
        required: true
        type: string
permissions:
  contents: read
jobs:
  verify:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@<reviewed-full-commit-sha>
      - run: ./scripts/verify-release.sh "${{ inputs.release_tag }}"
```

The placeholder must be replaced with a reviewed full commit SHA before the workflow runs. Confirm that the allow policy accepts the exact reference. Do not paste an invented SHA into production configuration. If the organization uses a dependency lockfile, verify how the locked SHA is evaluated by the policy.

Next, review whether the organization must permit `workflow_dispatch`. If production deployment should be started only by a release manager, configure actor rules for the approved role or identity and restrict relevant events centrally. Keep pull request validation on the events it needs. A blanket event prohibition can stop legitimate CI, while a blanket allow can weaken the intended boundary.

For rollout, test a representative pull request, a normal push build, and the controlled release dispatch. Record the expected result for each. If an event is denied, use the policy error and audit information to identify the relevant rule. Update the policy through a reviewed change, then rerun the workflow. Do not remove central restrictions simply to make one failing job green.

### Policy review matrix

| Control | Primary question | Useful evidence | Typical risk if too broad |
| --- | --- | --- | --- |
| Actions enabled | Which repositories need workflow execution? | Repository inventory and owner | Unneeded repositories can run code |
| Source allowlist | Which action and workflow publishers passed review? | Dependency list and pinned references | Unknown code can enter build jobs |
| SHA pinning | Can a mutable tag change the executed code? | Full commit reference and update record | A publisher can move a tag |
| Actor rule | Who may initiate sensitive workflows? | Role and release process | Untrusted users can start privileged work |
| Event rule | Which event is allowed to run each workflow? | Trigger inventory and test results | Untrusted event data can reach privileged logic |

:::predict The failed workflow uses `vendor/build@v3`, which is absent from the organization allowlist. A working repository uses an approved full commit SHA. What should the administrator do before changing central policy?
After an organization changes its Actions policy, one repository can still run an approved build while another reports that a third-party action is blocked. The evidence must be interpreted with the alert, policy, identity, or network context described above. The administrator should choose the narrowest supported correction, preserve the relevant audit evidence, and verify the outcome against the original symptom. The specific resolution in this case follows from the observed record, not from assumptions about what usually fails.
:::

```oca-lab
{
  "id": "github-admin-028-case-branch",
  "type": "branch",
  "title": "Diagnose the Actions policy block",
  "prompt": "Read the complete evidence at each node before choosing. Each decision has one best action and one action to avoid.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The failed workflow references `vendor/build@v3`, absent from the organization allowlist. A working workflow uses an approved full commit SHA. What should happen first?",
      "choices": [
        {
          "label": "Keep the central restriction. Route the exact action reference through the organization’s review process and validate the approved reference in a limited repository.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The blocked action goes through review while the restriction stays active.",
          "explain": "The evidence identifies one unapproved reference; a broad policy relaxation is not needed to investigate it."
        },
        {
          "label": "Disable the organization restriction so both workflows can run while the dependency is reviewed.",
          "verdict": "avoid",
          "outcome": "Other repositories can now run actions outside the approved list.",
          "explain": "Removing the restriction expands execution sources organization-wide to resolve one dependency."
        }
      ]
    },
    "verify": {
      "prompt": "The action is reviewed and approved at a full commit SHA. The limited repository succeeds, while an unrelated repository remains blocked by its own trigger policy. What should the administrator verify next?",
      "choices": [
        {
          "label": "Treat action approval as proof that any repository and actor can trigger workflows safely.",
          "verdict": "avoid",
          "outcome": "An unreviewed trigger can still run the workflow.",
          "explain": "An allowed action reference does not remove trigger protections or determine who can start a workflow."
        },
        {
          "label": "Confirm the allowed action and trigger controls independently, then record the tested scope and approved reference.",
          "verdict": "best",
          "outcome": "The team verifies the dependency and trigger policy separately.",
          "explain": "Dependency source approval and trigger authorization govern different decisions and both need verification."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Selecting organization-only sources without checking dependencies.** This blocks GitHub-authored actions that teams may rely on. Inventory first, then include required approved sources.
- **Treating a tag as an immutable version.** A tag can move. Use reviewed full commit SHAs when the policy requires them.
- **Adding a tag allowlist entry while workflows use lockfiles.** The policy may evaluate the locked SHA instead. Match the reference mechanism actually in use.
- **Disabling Actions to solve an allowlist problem.** A full disable stops all workflows in scope. Restrict sources or repositories when execution must continue.
- **Letting repository owners bypass central intent.** Check enterprise-level controls and apply organization policy centrally.
- **Testing only the default branch.** Pull request and manual events can be governed differently. Exercise each necessary trigger before enforcement.
:::

:::exam-lens Exam focus
- Separate service availability, repository scope, action source, actor, and event decisions.
- Predict why an organization-only source policy can block GitHub-authored actions.
- Recognize the security and maintenance tradeoff between tags and full commit SHAs.
- Identify when an enterprise policy overrides an organization setting.
- Choose a narrow trigger policy that preserves required CI and release paths.
:::

## Worked case: evidence to decision

After an organization changes its Actions policy, one repository can still run an approved build while another reports that a third-party action is blocked. A team proposes disabling the central restriction temporarily. The administrator compares the enterprise policy, organization allowlist, repository setting, workflow reference, and trigger context. Evidence shows the failing workflow references a tag that is absent from the organization’s approved action set, while the successful workflow uses an approved full commit SHA. The control is working as configured. The action owner submits the dependency for review, including the repository need and requested version. After approval, the organization updates its policy deliberately and validates the workflow in a limited repository before broader use. Trigger permissions are reviewed separately because allowing an action source does not establish which events or actors may trigger a workflow. The administrator keeps the policy in place during the review and communicates the exact blocked reference to the owner. This avoids turning a narrow dependency issue into organization-wide execution exposure. The change record captures the action, version, scope, approver, and test result so future reviews can distinguish an approved dependency from a similarly named unreviewed one.

## Summary

- Organization Actions settings govern whether workflows run and which sources they may use.
- Enterprise policy can constrain settings below it.
- Source allowlists and workflow trigger protections address different risks.
- Full commit SHAs make references stable, but require deliberate update management.
- Test common triggers and action dependencies before broad enforcement.
