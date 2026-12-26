---
id: ghadmin-l-029
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-4.3
lang: en
title: Scope runner groups and choose a runner model
summary: Match job requirements to hosted or self-hosted runners, then use runner groups to limit which repositories
  can reach sensitive capacity.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/runners/runner-groups
  title: Runner groups
  checked: '2026-12-13'
  expect:
  - Use runner groups to control access to runners and organize runners across your organization or enterprise
  - Runners can only be in one group at a time
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference
  checked: '2026-12-13'
  expect:
  - can be persistently compromised by untrusted code in a workflow
  - create boundaries by organizing your self-hosted runners into separate groups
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
A medical software company maintains ordinary Linux build jobs, a licensed macOS signing workflow, and a private integration test that must reach an internal service. The infrastructure team has a small self-hosted pool, while developers ask for a faster larger runner. You need to route each workload to suitable capacity and prevent unrelated repositories from using privileged machines.
:::

## What you need to know

### Hosted and self-hosted choices

GitHub-hosted runners are managed by GitHub and selected using runner labels or a runner group. Each job runs on a fresh instance of the image specified by `runs-on`. This model is useful when a workflow needs standard build environments and does not need direct access to private network resources. Larger hosted runners provide additional capacity options, and runner groups can control access to larger runners.

Self-hosted runners are machines managed by your organization or enterprise. They can provide specialized hardware, software, or network access that is unavailable on a standard hosted image. The organization assumes responsibility for operating system updates, installed tools, network boundaries, monitoring, and cleanup. Persistent machines may retain files or credentials between jobs, so treat the runner as an execution environment that receives workflow code, not as a trusted workstation.

The choice is based on requirements and risk. If a hosted image meets the build need, it avoids much of the infrastructure maintenance burden. If private network access or specialized hardware is required, a self-hosted runner or a supported hosted networking configuration may be needed. Document the reason, owner, repositories, and data exposure for each special pool.

### Runner groups as access boundaries

Runner groups collect runners and can restrict which organizations or repositories use them. They also route workflow jobs to a defined pool. A runner belongs to one group at a time. Newly created runners go to the default group unless registration specifies a different group, so administrators should inspect default-group membership during onboarding.

At the organization level, runner groups can be configured so selected repositories can access the pool. Enterprise groups can additionally limit which organizations may use them, and organization owners can apply repository-level access restrictions. These are layered controls. A repository must be within the group’s permitted scope, and the workflow must request a matching group or runner label.

Groups can also set concurrency limits for capacity and cost management. A concurrency limit can prevent a burst of jobs from exhausting a pool, but it does not make the runners safer. Access policy, machine hardening, and workflow permissions remain separate controls.

### Job routing with groups and labels

Use `jobs.<job_id>.runs-on` to choose where a job runs. A group selects a pool. Labels narrow the eligible runners within that pool. When a job specifies both a group and labels, a runner must satisfy both conditions. This makes the workflow’s routing intent readable: a release job can target the signing group and a particular operating system label.

A job that names a group does not grant the repository access to that group. The administrator must first configure group access. Conversely, making a group accessible does not force a workflow to use it. Repository scope and workflow routing solve different parts of the decision.

### Self-hosted runner security

Self-hosted runners do not have the same guarantee of a fresh isolated virtual machine for each job. Untrusted workflow code can compromise a persistent machine. Public repositories are especially risky because outside contributors can propose pull requests. Private and internal repositories also need careful review because a user with read access may be able to fork and submit changes.

Limit runner group access to repositories with a justified need. Avoid placing signing keys or broad cloud credentials on a shared machine. Keep network reach narrow, separate pools by trust level, and use short-lived credentials where the workflow design supports them. Do not treat environment-secret approval as full isolation. A job that runs on a self-hosted host still interacts with that host’s files, processes, and network.

## How it works in practice

The medical company uses hosted runners for routine tests. The macOS signing job uses a dedicated group with access granted only to the release repository. The private integration test uses a self-hosted group on a segmented network, accessible only to two private repositories. A public documentation repository cannot use either privileged group.

First, create organization runner groups under **Settings, Actions, Runner groups**. Define repository access as selected repositories for the signing and private integration groups. Confirm that each runner is assigned to the intended group rather than the default group. If an enterprise-level group is shared with the organization, verify both organization access and the repository restriction.

Then select the group in workflow YAML. The following example expresses a restricted runner group and a platform label:

```yaml
jobs:
  sign:
    runs-on:
      group: release-signing
      labels: macOS
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@v6
      - run: ./scripts/sign-package.sh
```

The example is illustrative. The label must match the configured runner, and the action reference must comply with the organization’s action policy. Never add a signing group to a broad repository set just to resolve a queued job. Check that the repository is authorized, the runner is online, and its labels match the workflow.

For the private integration workload, define a separate group and avoid sharing it with unrelated build jobs. The runner should reach only the test services it needs. Keep secrets scoped to the job or environment, and verify that the workflow cannot print them or persist them in artifacts. After a run, inspect logs and the runner host for unexpected processes or changes according to the organization’s operational procedure.

Before migration, compare each workload against the runner options:

| Requirement | Suitable starting point | Main administrative concern |
| --- | --- | --- |
| Standard build tools and public dependencies | GitHub-hosted standard runner | Choose a supported image and required permissions |
| Higher compute capacity with hosted management | Larger hosted runner in a controlled group | Capacity, access scope, and any network requirements |
| Private service access through Azure VNET | Supported GitHub-hosted larger runner configuration | VNET controls, routes, outbound rules, and inbound blocking |
| Custom hardware or software under company control | Self-hosted runner in a restricted group | Host patching, persistence, secrets, and network isolation |
| Public repository pull request code | Prefer GitHub-hosted isolated execution | Never expose a privileged persistent host to untrusted code |

Finally, test both a permitted repository and a deliberately excluded repository. A permitted job should match its `runs-on` group and labels. An excluded repository should be unable to schedule on the sensitive pool. Review this behavior whenever repository ownership, runner labels, or group membership changes.

:::predict The release repository is allowed by `release-signing`, and its job requests that group plus `macOS`. The runner is online with the label but its administration record places it in the default group. What is the first correction?
A release repository reports jobs waiting for a runner after the team moved signing jobs to a restricted group. The evidence must be interpreted with the alert, policy, identity, or network context described above. The administrator should choose the narrowest supported correction, preserve the relevant audit evidence, and verify the outcome against the original symptom. The specific resolution in this case follows from the observed record, not from assumptions about what usually fails.
:::

```oca-lab
{
  "id": "github-admin-029-case-branch",
  "type": "branch",
  "title": "Restore restricted runner routing",
  "prompt": "Read the complete evidence at each node before choosing. Each decision has one best action and one action to avoid.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The release repository is authorized for `release-signing` and requests that group plus `macOS`. The online runner has the label but its record places it in the default group. What is the first correction?",
      "choices": [
        {
          "label": "Add every repository to the group and remove the group selector from the workflow.",
          "verdict": "avoid",
          "outcome": "Unrelated repositories gain access to the runner.",
          "explain": "The selector requires the group and label to match, so the current default-group assignment cannot satisfy it."
        },
        {
          "label": "Assign the runner to the intended restricted group, then retry from the authorized release repository.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The authorized repository can use the runner in its intended group.",
          "explain": "The mismatch is runner group assignment; widening repository access would weaken the boundary and not establish intended routing."
        }
      ]
    },
    "verify": {
      "prompt": "The authorized repository now completes a controlled signing test. A second repository remains excluded. What should the administrator verify before closing the change?",
      "choices": [
        {
          "label": "Assume the boundary is correct because the permitted repository succeeded.",
          "verdict": "avoid",
          "outcome": "The test does not establish which other repositories can use the group.",
          "explain": "Success from one repository does not establish that the second repository is denied."
        },
        {
          "label": "Confirm the excluded repository cannot schedule on the group and retain the successful run and access review as evidence.",
          "verdict": "best",
          "outcome": "The negative test verifies that the excluded repository remains blocked.",
          "explain": "A positive test proves only the permitted path; the excluded path must also be checked."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming groups are only labels.** A group controls access and routing. Configure repository access separately from the workflow selector.
- **Leaving a sensitive runner in the default group.** Runners may enter the default group automatically. Check and move them during registration.
- **Using labels as a security boundary.** Labels select matching machines, but group access policy determines which repositories may use the pool.
- **Sharing a self-hosted pool across trust zones.** A compromised job can affect later work on a persistent host. Separate pools and limit credentials.
- **Assuming private repositories make a host safe.** Fork-based contributions and workflow changes still require risk review.
- **Choosing self-hosted capacity for convenience alone.** Prefer hosted runners when they meet the requirement and reduce maintenance and exposure.
:::

:::exam-lens Exam focus
- Distinguish machine ownership and isolation characteristics of hosted and self-hosted runners.
- Use groups to control repository access and route jobs to capacity.
- Recognize that labels and groups can be combined and both must match.
- Identify the risk of untrusted code on persistent self-hosted infrastructure.
- Choose separate groups for workloads with different trust and network requirements.
:::

## Worked case: evidence to decision

A release repository reports jobs waiting for a runner after the team moved signing jobs to a restricted group. The workflow requests group `release-signing` and label `macOS`. The group access page lists only the release repository, the runner is online, and its displayed labels include `macOS`. A second repository has a similar workflow but is intentionally excluded. The plausible causes are an access mismatch, a group or label mismatch, or an unrelated capacity issue. The administrator verifies the exact repository identity, group membership, workflow selector, runner group assignment, and labels. The evidence confirms the signing repository is authorized but the runner was placed in the default group during registration, so it cannot satisfy the requested group. The runner is reassigned through the supported administration flow and the job is retried in a controlled run. The excluded repository remains excluded and is checked to confirm it cannot use the signing pool. The administrator does not widen group access or remove the label as a shortcut. The test establishes both the permitted path and the denied boundary, while preserving a clear audit trail for runner ownership and intended workload.

## Summary

- Hosted runners reduce host maintenance and use fresh job instances.
- Self-hosted runners support custom environments but require strict operational controls.
- Runner groups scope access and route jobs; labels narrow matching machines.
- Repositories need explicit access to sensitive groups, and workflows must request them.
- Separate pools by trust level and keep host credentials and network reach minimal.
