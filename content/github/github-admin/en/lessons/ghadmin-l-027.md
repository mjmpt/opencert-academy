---
id: ghadmin-l-027
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-4.1
lang: en
title: Configure reusable workflows for governed repositories
summary: Configure reusable GitHub Actions workflows with explicit inputs, secrets, access, and permissions.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows
  checked: '2026-12-13'
  expect:
  - For a workflow to be reusable, the values for on must include workflow_call
  - You call a reusable workflow by using the uses keyword
  - The caller workflow must still pass the secret
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations
  title: Reusing workflow configurations
  checked: '2026-12-13'
  expect:
  - Reusable workflows are called directly within a job
  - The GITHUB_TOKEN permissions passed from the caller workflow can be only downgraded
  - For private repositories, the Access policy on the Actions settings page of the called workflow's repository
    must be explicitly configured
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference
  checked: '2026-12-13'
  expect:
  - Pin actions to a full-length commit SHA
  - make sure that the GITHUB_TOKEN is granted the minimum required permissions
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
An enterprise maintains several application repositories with similar build, test, and release workflows. Each repository has drifted: one still publishes artifacts on pull requests, another passes a broad token, and a third silently uses an outdated deployment workflow. The platform team wants a shared workflow that repository owners can call without hiding its inputs, secrets, permissions, or version.
:::

## What you need to know

### Reusable workflows package job-level automation

A reusable workflow is designed to be called by another workflow. It lives in `.github/workflows` and declares `workflow_call` under the `on` key. The caller uses the reusable workflow at the job level with `jobs.<job_id>.uses`. This differs from a normal action, which is invoked by a step using `steps[*].uses`. A composite action groups steps. A reusable workflow can define jobs, runners, dependencies, and permissions for a larger process.

Use a reusable workflow for shared job structure and governance. A composite action groups steps inside a job. A workflow template creates a copy that can diverge, while a reusable workflow calls a centrally maintained definition.

### Define a clear interface

A called workflow can declare typed inputs and named secrets through `on.workflow_call`. Callers pass inputs with `with` and secrets with `secrets`. The value type must match the declared type. Make required inputs explicit and give them names tied to a business function, such as `environment-name` or `test-command`. Avoid encoding a large set of independent controls into one opaque input string. A clear interface lets repository owners review what they are asking the shared workflow to do.

Secrets should be passed deliberately. A caller can pass a secret by name, or workflows in the same organization or enterprise can use `secrets: inherit`. Inheritance can be convenient, but it may expose more secrets than the called workflow needs. Prefer explicit mapping where practical. The caller must still pass secrets. If a secret is absent, a referenced value can resolve to an empty string without an automatic run failure unless the reusable workflow declares the secret as required. Required checks confirm that the caller passed the key, not that the stored value is nonempty.

Environment secrets require special care. The caller job cannot set an `environment` when it calls a reusable workflow. A job inside the called workflow can set its environment, and the environment’s secret can take precedence over a repository or organization secret with the same name. Review this behavior before centralizing deployment logic. Name and scope secrets so that test jobs cannot accidentally receive production credentials.

### Control repository access and versions

A workflow can call another workflow in the same repository. It can also call a workflow in another repository when visibility and repository access settings allow it. For private workflow repositories, configure the called repository’s Actions access policy to permit the intended callers. The caller repository’s Actions settings must also allow actions and reusable workflows. A broken access policy often looks like a YAML problem, so check both repositories’ settings before rewriting valid workflow syntax.

A cross-repository reference includes owner, repository, workflow path, and a reference. A branch or tag is convenient but can change. A full commit SHA gives a stable reference and is the safest documented option for reusable workflows in another repository. Same-repository relative paths use the version from the caller’s commit. Define a version update process so teams receive security and behavior fixes without an unreviewed branch moving underneath them. Record the workflow owner and supported version in the platform documentation.

### Keep permissions within the caller’s grant

The caller job controls permissions passed to `GITHUB_TOKEN`. A called workflow can maintain or reduce those permissions, but it cannot grant more access. Set the narrow permissions required for the call at the caller job, then configure the reusable workflow to use only those capabilities. If no permissions are specified in the calling job, the called workflow receives the default `GITHUB_TOKEN` permissions. Organization and repository defaults therefore matter, but explicit minimal permissions make the dependency easier to audit.

Runner assignment uses the caller’s context, and hosted-runner billing is charged to the caller. A called workflow from the same organization can access self-hosted runners made available to the caller repository. Moving workflow YAML does not move the runner, secrets, or repository context.

### Build a governed shared pattern

A platform workflow should keep its inputs, secret names, token permissions, and outputs small. It should fail clearly if required inputs are missing, avoid echoing sensitive values, and expose outputs only when callers need them. Teams should understand which repository contains the workflow, how its reference is updated, and which events can trigger it. Separate untrusted pull request validation from privileged deployment work. A reusable workflow does not remove trigger risks or make code safe to execute with production credentials.

Before rollout, test two repositories with different visibility and runner needs. Confirm inputs resolve, verify least-privilege token behavior, and document support ownership and rollback.

### Review change and supply chain risk

A central workflow is a high-impact dependency. A change to it can affect every caller, and a third-party action inside it can access the data and token permissions available to its job. Review code changes, action references, permissions, and secret flow before publishing a new version. Pin third-party actions to verified full-length commit SHAs where required by policy. Restrict changes to the reusable workflow repository and require review from its owners. Monitor the audit record and run outcomes after rollout.

A green run does not prove that every caller uses the intended version. Branch references can move; a SHA reference remains fixed until changed. Record each caller’s reference. When fixing a vulnerability, identify callers and prioritize updates from that inventory.

## How it works in practice

The platform team keeps a reusable test workflow in `.github/workflows/ci-reusable.yml` in a private `platform-workflows` repository. It uses a fixed test command and a read-only token permission. It runs on a GitHub-hosted runner and does not receive deployment secrets:

```yaml
name: Shared CI
on:
  workflow_call:
jobs:
  test:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@11bd71901bbe5b1630ceea73d27597364c9af683 # v4.2.2
      - name: Run tests
        run: make test
```

A caller uses the workflow in a job:

```yaml
jobs:
  verify:
    permissions:
      contents: read
    uses: example-org/platform-workflows/.github/workflows/ci-reusable.yml@v1
```

The example uses a tag for readability. For production, the team can pin the reusable workflow to an approved commit SHA and document how that reference is updated. It enables caller access in the reusable workflow repository and checks that the caller’s Actions settings permit the reference. It runs the workflow against a test branch, reviews logs for accidental secret output, and confirms that the job has only contents read permission. If the workflow needs deployment credentials, create a separate deployment workflow and protected environment rather than passing those credentials through every test run.

| Reuse method | Called as | Update behavior | Review focus |
|---|---|---|---|
| Reusable workflow | A job with `uses` | Callers follow their selected reference | Inputs, secrets, permissions, runner, access policy |
| Composite action | A step with `uses` | Callers follow their selected action reference | Step behavior and action dependency pinning |
| Workflow template | Copied into a repository | Each repository owns its copy | Template updates and local drift |

:::predict The called workflow is accessible at the pinned reference. The caller grants only read permission, while the deployment job requires write access and the target environment is awaiting approval. What is the correct diagnosis?
A central platform team publishes a reusable deployment workflow. The evidence must be interpreted with the alert, policy, identity, or network context described above. The administrator should choose the narrowest supported correction, preserve the relevant audit evidence, and verify the outcome against the original symptom. The specific resolution in this case follows from the observed record, not from assumptions about what usually fails.
:::

:::warning Common pitfalls
- **Calling a workflow inside `steps`.** Reusable workflows are called at job level; actions run as steps.
- **Assuming a private workflow is automatically visible.** Configure access in the called repository and allow usage in the caller.
- **Inheriting every secret by convenience.** Pass only the values the called workflow needs.
- **Expecting a called workflow to add token permissions.** Its `GITHUB_TOKEN` permissions can only stay the same or become more restrictive.
- **Using a moving branch without change control.** Pin an approved reference or define how reference updates are reviewed.
- **Giving deployment credentials to pull request tests.** Separate untrusted validation from privileged jobs and protected environments.
:::

:::exam-lens Exam focus
- Configure `workflow_call`, inputs, secrets, and caller job-level `uses` correctly.
- Distinguish a reusable workflow from a composite action and a workflow template.
- Check access policy, workflow reference, runner availability, and caller context.
- Pass only required secrets and constrain `GITHUB_TOKEN` permissions.
:::

## Worked case: evidence to decision

A central platform team publishes a reusable deployment workflow. The first caller repository runs successfully, but a second repository fails when the called workflow tries to access a deployment environment. The team has two competing theories: the reusable workflow reference is unavailable to that repository, or the caller’s permissions and environment rules do not provide the access the job expects. The administrator checks the called repository’s access settings, the exact workflow reference, and the caller’s effective permissions. They compare the failing job’s requested permissions with the caller grant and inspect environment protection requirements. The evidence shows the workflow is available, but the caller does not grant the required deployment permission and the environment requires an approval that the test run never received. The platform owner updates the documented interface and asks the repository owner to grant only the needed permission and complete the environment review. They test with a non-production deployment target before using the production environment. The shared workflow is versioned to a reviewed reference, and callers receive a clear contract describing required inputs and permissions. This prevents a one-repository success from being mistaken for proof that every caller has equivalent authority.

## Summary

- Reusable workflows centralize job-level automation; composite actions group steps.
- A called workflow must declare `workflow_call` and be accessible to its caller.
- Callers pass inputs and secrets explicitly or use inheritance within the documented boundary.
- A called workflow cannot increase the caller’s `GITHUB_TOKEN` permissions.
- Govern references, runners, secret exposure, and changes to shared workflow code.
