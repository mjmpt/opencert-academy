---
id: cnpa-l-013
exam: cnpa
objective_ids:
- cnpa-2.5
lang: en
title: Protecting the CI/CD pipeline from untrusted changes
summary: Protecting the CI/CD pipeline from untrusted changes.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - the minimum required permissions
  - Use secrets for sensitive information
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets
  title: Using secrets in GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Using secrets in GitHub Actions
  - Creating secrets for a repository
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPA curriculum, unversioned
---

:::brief Scenario
A regional health provider finds that a test workflow can publish a container image using a production credential. The release manager also sees pull request code running on a self-hosted runner with access to internal systems. The security review must reduce both credential exposure and the chance that unreviewed code crosses a trust boundary.
:::

## What you need to know

### Pipeline as a security boundary
A CI/CD pipeline receives source code, tools, credentials, and permissions, then produces artifacts or changes deployed systems. That makes the pipeline part of the production attack surface. A malicious or compromised dependency can execute during a build with the same authority available to that job. Security therefore depends on limiting what each job can access, when it can access it, and which code is allowed to run in that context.

Treat workflow configuration as executable policy. A change to a workflow can add a new command, print environment data, request broader permissions, or alter deployment conditions. Require review from owners who understand deployment and security policy. Protect the default branch and require status checks before merging. A green test result proves only that configured checks passed. It does not prove that the workflow itself is safe or that the tested source is the source that will be deployed.

### Separate trust levels and credentials
A pull request from a contributor should be treated as untrusted until reviewed. Do not expose production credentials to jobs that execute that code. On GitHub Actions, repository secrets are accessible to workflows with sufficient repository context; a workflow author can also access the token through contexts. Set token permissions narrowly, preferably read-only by default, then grant additional rights only to a job that needs them. Use environment protection and required reviewers for sensitive deployment environments where appropriate.

Short-lived credentials reduce the time a stolen credential remains useful. Where the cloud provider supports federation from the CI identity, prefer an identity token exchanged for limited cloud access over a long-lived static key. Constrain the trust policy to the intended repository, branch or environment, audience, and action. The exact claims vary by provider, so verify the provider's current identity federation documentation before writing a policy. Never place secrets in source, command-line arguments that are logged, artifacts, caches, or job output. Masking helps with accidental output, but it is not a substitute for keeping sensitive values out of the process.

### Runner isolation and dependencies
A runner executes build scripts and often downloads third-party actions, packages, and container images. Use isolated, disposable runners for untrusted workloads. A persistent self-hosted runner may retain files, credentials, or network access from one job to another. Separate runners by trust level and avoid routing external pull requests to a privileged runner. Pin third-party actions to reviewed immutable references when the platform supports it, and update those references through an auditable process. Restrict network access where a job does not need broad egress.

Build dependencies are inputs to the pipeline. Lock dependency versions and verify package sources. For container builds, use known base images and publish provenance or attestations when the platform supports them. Scan source and built artifacts, but do not confuse a scanner report with complete assurance. Protect the workflow definition, dependency update path, and artifact registry together. A secure source repository can still publish an unsafe artifact if an untrusted build step can replace the output after checks finish.

### Logs, artifacts, and deployment gates
Logs and artifacts can expose credentials, personal data, or internal topology. Limit retention and access to what the team needs. Do not upload `.env` files, raw configuration containing credentials, or full runner workspaces. Use deployment gates that verify the expected branch and artifact identity. Prefer promoting the exact artifact that passed tests rather than rebuilding from mutable dependencies during deployment. A deployment job should have only the permissions needed to publish or deploy its artifact.

A useful review asks: which event starts this workflow, what code does it execute, which identities are available, what can those identities change, and what output leaves the job? The answers should be visible in workflow configuration and repository settings. Record exceptions with an owner and review date. When a credential may have appeared in logs, revoke or rotate it, inspect use, and remove affected logs according to the platform process.

## Comparison

| Control | Reduces | Does not replace |
|---|---|---|
| Least-privilege job token | Damage from a compromised job | Review of workflow changes |
| Protected deployment environment | Unreviewed production release | Safe build and artifact handling |
| Ephemeral isolated runner | Cross-job persistence | Dependency and code review |
| Secret masking | Accidental log disclosure | Keeping secrets out of untrusted jobs |
| Artifact scanning | Known vulnerable content | Artifact provenance and access controls |

## How it works in practice

A provider team has a workflow that tests pull requests and another workflow that deploys releases. First inspect triggers and permissions. Pull request jobs receive read-only repository access, run on isolated hosted workers, and receive no production secret. The release workflow runs only for a protected branch or approved release event. Its deploy job targets a protected environment, obtains narrowly scoped credentials, and deploys an artifact identified by the tested commit.

A minimal GitHub Actions permission block can make the baseline explicit:

```yaml
permissions:
  contents: read

jobs:
  test:
    permissions:
      contents: read
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make test
```

This example illustrates permission scoping, not a complete production workflow. The action reference should be reviewed and pinned according to the organization's policy. Do not add a deployment secret to the test job. Put deployment in a separate job with its own narrowly scoped permissions and environment protection. Ensure that the tested artifact is the one promoted. A separate build at deploy time can produce different bytes if dependencies or tags changed.

For an incident where an unauthorized workflow printed a credential, treat the value as compromised even if the log appears masked. Revoke it, examine audit events and cloud activity, identify artifacts created by affected runs, and rerun from a known revision. Remove or restrict access to logs if they contain sensitive material. Then fix the exposure path and add a regression check to workflow review. Merely deleting the visible line from the workflow does not invalidate a credential already copied elsewhere.

The platform team should document ownership for workflow files, runner groups, action allowlists, environment approvals, and registry publishing. A team that cannot identify who can change these settings cannot reliably evaluate the pipeline's trust boundary. Keep the process usable: a developer should know how to request a permission or deployment, and the approver should see the exact commit, artifact, and target environment.


### Worked case: a pull request reaches a privileged runner

A repository audit finds that an external pull request ran on a self-hosted worker. The job log contains no visible credential, and the run ended successfully. The worker can reach an internal package mirror, while the release workflow has access to a production publishing credential. The repository maintainer argues that masking and a successful scan make the run acceptable. The security engineer sees a trust-boundary problem even without evidence of theft.

The evidence supports several conclusions with different confidence. The workflow event and runner assignment establish that unreviewed code executed on a worker with internal reachability. A clean visible log does not prove that the process could not read or transmit data. A successful scan only reports what that scanner checked. The team reviews runner labels, workflow permissions, event conditions, and available network paths. They confirm that the pull request job has read-only repository permissions but shares a persistent worker group with trusted builds. That persistence creates a possible cross-job exposure even though the token is limited.

The immediate response is to disable routing from external pull requests to that worker group and inspect recent job activity and runner state. The team separates untrusted jobs onto disposable isolated runners and checks the workflow conditions before restoring service. They rotate the publishing credential because the shared worker boundary means exposure cannot be ruled out from logs alone. The new design grants the deployment credential only to the protected release job, with approval and artifact identity checks. This response does not claim that a compromise occurred. It matches the demonstrated access path and uncertainty, then reduces both persistent-runner risk and credential scope. The audit record preserves the exact workflow revision and runner assignment so follow-up review can distinguish confirmed behavior from suspected misuse.

:::predict What does the evidence justify even though no credential appears in the log?

Treat the shared runner as an exposed trust boundary, stop untrusted routing, inspect runner activity, and rotate credentials whose exposure cannot be ruled out. A clean log or scan does not establish that the job lacked access.
:::

:::warning Common pitfalls
- **Giving every job the deployment token.** Isolate deployment and grant credentials only to that job.
- **Assuming masked values cannot leak.** Avoid passing secrets to code or actions that do not need them.
- **Running external pull requests on a privileged self-hosted worker.** Use isolated runners and separate trust classes.
- **Treating a successful scan as proof of safety.** Review workflow logic, identity permissions, and artifact flow as well.
- **Rebuilding during deployment from moving tags.** Promote the tested artifact and verify its identity.
- **Using broad cloud keys for convenience.** Prefer scoped, short-lived identity and rotate exposed credentials promptly.
:::

:::exam-lens Exam focus
- Identify pipeline components that can expose source, secrets, or artifacts.
- Select least-privilege permissions for jobs and deployment identities.
- Distinguish untrusted contribution workflows from protected release workflows.
- Explain why runner isolation and artifact integrity matter together.
:::

## Summary

- A CI/CD pipeline is a security boundary because it executes code with assigned authority.
- Separate pull request testing from production deployment credentials and permissions.
- Use isolated runners, reviewed dependencies, and protected deployment gates.
- Masking and scanning help, but neither replaces access control or careful workflow design.
- If a secret may have leaked, revoke it and investigate its use.
