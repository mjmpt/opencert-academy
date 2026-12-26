---
id: ghactions-l-027
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-2
lang: en
title: Operating hosted and self-hosted runners
summary: Choose and govern runner capacity by trust, connectivity, and maintenance needs
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/runners/github-hosted-runners
  title: GitHub-hosted runners reference
  checked: '2026-12-13'
  expect:
  - The list of GitHub Actions IP addresses returned by the API is updated once a week
- url: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners
  title: Adding self-hosted runners
  checked: '2026-12-13'
  expect:
  - "You can add a self-hosted runner to a repository, an organization, or an enterprise"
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
A healthcare software company runs pull request checks on GitHub-hosted Linux runners. Its deployment workflow also needs access to a private package registry and a database migration service. The infrastructure lead must choose between GitHub-hosted and self-hosted capacity, control tool setup, and keep production credentials away from general test jobs.
:::

## What you need to know

### Hosted and self-hosted execution

A runner is the machine or execution environment that receives a job. GitHub-hosted runners are managed by GitHub. A workflow selects a runner through `runs-on`, commonly with labels such as `ubuntu-24.04` or `windows-2025`. GitHub provisions a fresh virtual machine for each hosted job, then removes it when the job finishes. The team does not patch its operating system or maintain the runner application.

Self-hosted runners are machines that your organization, enterprise, or repository operates. They can be physical servers, virtual machines, or a supported cloud environment. Your team controls installed software, network placement, and machine lifecycle. The team also owns updates, capacity, monitoring, and cleanup. Persistent state on a self-hosted machine can affect later jobs, so treat every job as potentially influenced by earlier code unless the runner is reset or isolated.

Choose based on the workload boundary. A standard hosted runner is usually suitable for ordinary build and test work that can use its network reachability and image. A self-hosted runner can reach an internal system or use specialized hardware, but that convenience creates an expanded trust boundary. Do not send untrusted pull request code to a machine that has production access or durable credentials.

### Labels and routing

A self-hosted runner registers with labels. Workflows request labels in `runs-on`; a job can be scheduled only when an available runner matches the requested set. The `self-hosted` label distinguishes self-hosted machines, while operating system and architecture labels can further constrain placement. Add a custom label for a capability, such as `internal-package-network`, only when that capability is real and documented.

Labels are routing hints, not a security policy. A label does not prove that the machine is patched, that a secret is protected, or that a repository is authorized to run there. Use runner groups and access policies to control which repositories can use a set of runners. Then use labels to select the required operating system, architecture, or workload profile. Keep the two controls aligned when a repository moves between teams.

GitHub-hosted larger runners provide more compute and enterprise features such as runner groups, autoscaling, and, for supported configurations, static IP ranges or private networking. They are still GitHub-hosted. A larger runner is a managed pool that can process concurrent jobs, not one permanently assigned machine. A standard hosted runner and a larger runner therefore differ in capabilities, but both shift operating system maintenance to GitHub.

### Provisioning and capacity

For self-hosted runners, install the runner application on a supported operating system, register it at the intended repository, organization, or enterprise scope, and keep it available to accept jobs. Plan a maintenance process for runner updates and host updates. Monitoring should cover online status, disk pressure, queue delay, job duration, and unexpected process or network activity. Use ephemeral or automatically replaced runners for workloads where persistent state could expose another job.

Scale according to queued work and job duration. A single always-on machine may be adequate for a low-volume internal repository, but it creates a queue and a single point of failure. A larger fleet needs a defined maximum, clear ownership, and an autoscaling or replacement mechanism. Avoid adding machines without measuring demand. More runners do not correct a workflow that spends most of its time downloading dependencies or waiting on external services.

Hosted runner images include common tools, but image contents can change. If a workflow depends on a specific tool version, install or select it explicitly and verify the version. For example, a test job can install a pinned runtime using the vendor's setup action, then print the version before executing the suite. A custom image on an eligible larger runner can reduce repeated setup time, but the image itself needs patching, provenance, and a rebuild cadence.

### Job isolation and permissions

A runner executes repository-controlled workflow code. A contributor who can modify a workflow can often cause commands to run on the runner. This is especially important for self-hosted machines connected to private networks. Separate runners by trust level. Do not share a privileged deployment runner with public pull request validation. Restrict runner group access to repositories that need it, and prefer separate pools for production deployment, internal integration tests, and untrusted contributions.

Use a short-lived `GITHUB_TOKEN` with only the permissions the job needs. Set permissions at workflow or job level, such as `contents: read`, then grant a deployment permission only to the deploy job. Keep cloud credentials out of runner images and host environment variables. Prefer OpenID Connect federation when a cloud provider supports it. If a secret is needed, scope it to an environment or repository and expose it only to the job that consumes it.

### Comparison table

| Choice | Typical use | Operational responsibility | Main boundary to review |
| --- | --- | --- | --- |
| Standard GitHub-hosted runner | General build and test jobs | GitHub maintains runner image and lifecycle | Image changes, public network access, and hosted IP ranges |
| Larger GitHub-hosted runner | Higher resource demand or managed networking features | GitHub manages the pool; organization controls configuration | Plan eligibility, runner group access, and networking mode |
| Self-hosted runner | Internal connectivity, custom hardware, or specialized software | Your team patches, monitors, scales, and replaces hosts | Repository trust, network reachability, persistence, and credentials |

## How it works in practice

A platform team starts by moving ordinary tests to a standard hosted runner. A separate self-hosted group runs integration tests against an internal staging endpoint. The workflow makes the separation visible:

```yaml
name: Build and integration
on:
  pull_request:
  workflow_dispatch:

permissions:
  contents: read

jobs:
  unit:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/test-unit.sh

  integration:
    if: github.event_name == 'workflow_dispatch'
    runs-on: [self-hosted, linux, x64, staging-network]
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/test-integration.sh
```

This example illustrates routing, but production workflows should pin third-party actions to reviewed full commit SHAs according to organization policy. The manual trigger condition is not a substitute for repository access controls. The integration job should be available only to trusted operators and repositories, and its runner should not contain production secrets. If pull requests need integration coverage, use a protected staging environment and a runner pool designed for untrusted code, or arrange the test service through an isolated test network.

Before registering a runner, decide its scope. A repository-level runner is dedicated to one repository. An organization-level runner can serve selected repositories through runner groups. Enterprise-level administration can define shared capacity and policy across organizations. Broader scope improves reuse but increases the impact of a misconfiguration. Write down who can alter group access, labels, machine images, and network rules.

For a self-hosted deployment runner, use an ephemeral machine or a reliable reset process. The workflow should obtain deployment identity just before deployment, use it for the narrow operation, and discard it afterward. The machine should not accept interactive access from broad user groups. Restrict outbound access to necessary services, and keep an inventory of runner version and host patch status. If the machine goes offline, diagnose its service state and network path before increasing workflow timeouts.

A capacity review should use runner queue time, active job count, and utilization. If jobs wait while all runners are busy, add capacity or reduce job demand after checking the cause. If runners are idle but jobs remain queued, inspect label matching and group access. A job that requests both `linux` and `arm64` cannot use a runner that has only `linux` and `x64`. The run history and runner diagnostics help distinguish a capacity shortage from a routing mismatch.

:::predict Evidence: public pull requests need ordinary tests, while a trusted operator also needs an integration job to reach an internal staging service; the staging runner has persistent state. Which runner boundary is appropriate?
Answer: run untrusted pull request tests on GitHub-hosted runners and restrict the staging self-hosted runner group to trusted repositories and operators, with reset or ephemeral execution and no unnecessary production credentials.
:::

```oca-lab
{
  "id": "ghactions-l-027-runner-trust-boundary",
  "type": "branch",
  "title": "Separate public validation from internal integration",
  "prompt": "Use the synthetic runner access and workload evidence to choose a trust boundary.",
  "start": "pool",
  "nodes": {
    "pool": {
      "prompt": "Public pull requests need ordinary tests. A trusted operator needs an integration job on an internal staging network, and the self-hosted runner has persistent state. What should the platform team do?",
      "choices": [
        {
          "label": "Use GitHub-hosted runners for untrusted pull request tests and a separate, restricted self-hosted group for the trusted staging job.",
          "verdict": "best",
          "outcome": "The internal network path is not exposed to arbitrary pull request code.",
          "explain": "Separate runner pools by trust level and workload need.",
          "next": "route"
        },
        {
          "label": "Run both workloads on the same self-hosted runner because it already has the required tools.",
          "verdict": "avoid",
          "outcome": "Untrusted code can execute near internal connectivity and persistent state.",
          "explain": "Convenience does not justify sharing a privileged runner boundary."
        }
      ]
    },
    "route": {
      "prompt": "The staging job remains queued even though one self-hosted runner is online. The job requests `linux`, `x64`, and `staging-network`; the runner has only `linux` and `x64`. What should be checked?",
      "choices": [
        {
          "label": "Remove all labels and grant every repository access to the runner group.",
          "verdict": "avoid",
          "outcome": "The job may route broadly without proving its staging capability or trust.",
          "explain": "Keep routing labels and repository access narrow and aligned."
        },
        {
          "label": "Verify that the runner is authorized through its group and has every requested label, including the documented staging capability.",
          "verdict": "best",
          "outcome": "The routing mismatch and repository access boundary are both reviewed.",
          "explain": "All requested labels must match, and labels do not replace runner-group authorization."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating labels as access control. Labels select matching machines, while runner groups and repository policies control who can use them.
- Running fork or public pull request code on a persistent internal runner. Separate trust boundaries and avoid exposing private network access to untrusted jobs.
- Assuming GitHub-hosted images are immutable. Select or install required tool versions explicitly and check the version in the job log.
- Installing production credentials in a runner image. Retrieve scoped credentials at runtime and prefer short-lived federation where available.
- Scaling the fleet before measuring queues. Verify that matching runners are online and that workflows request the correct labels.
- Using one runner pool for every environment. Separate high-trust deployment work from ordinary build and test work.
:::

:::exam-lens Exam focus
- Choose hosted or self-hosted execution based on management, hardware, and network requirements.
- Explain what `runs-on` labels do and why labels do not replace access controls.
- Identify the operational duties that accompany self-hosted runners.
- Select runner scope and groups to limit repository access.
- Recognize why ephemeral machines and separate trust pools reduce cross-job exposure.
:::

## Summary

- Hosted runners shift operating system and runner lifecycle management to GitHub.
- Self-hosted runners provide control and connectivity, with added patching and security duties.
- Labels route jobs to matching runners; groups govern repository access.
- Protect persistent and network-connected runners from untrusted workflow code.
- Measure queueing and utilization before changing runner capacity.
