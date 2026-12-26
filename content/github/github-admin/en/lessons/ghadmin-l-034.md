---
id: ghadmin-l-034
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-4.8
lang: en
title: Connect GitHub Actions to an external secret store
summary: Connect GitHub Actions to an external secret vault while keeping credentials scoped, encrypted, and short
  lived.
origin: ai-draft
status: draft
sources:
- url: https://docs.github.com/en/actions/security-guides/using-secrets-in-github-actions
  title: Using secrets in GitHub Actions
  checked: 2026-12-13
  expect:
  - Secrets are not passed to the runner when a workflow is triggered from a forked repository
  - Secrets are not automatically passed to reusable workflows
- url: https://docs.github.com/en/actions/concepts/security/openid-connect
  title: OpenID Connect
  checked: 2026-12-13
  expect:
  - request a short-lived access token from the cloud provider through OIDC
  - long-lived GitHub secrets
---

:::brief Scenario
A finance company is moving deployment credentials out of repository settings after an internal review found the same long-lived cloud key in several workflows. The security team already operates a vault and wants approved Actions jobs to request a deployment credential only while they run. The administrators must preserve a reviewable trust boundary and avoid exposing credentials to pull requests from forks.
:::

## What you need to know

### The vault connection has two parts

An external vault integration does not make every workflow trustworthy. First establish how the workflow proves its identity to the vault. Then define which vault path or secret it may read. The identity exchange and the authorization policy are separate controls. A workflow with valid identity can still be denied access to a production secret when its repository, branch, environment, or audience does not match policy.

Prefer short-lived credentials where the vault supports a federated identity flow. With OpenID Connect, a workflow requests an identity token from GitHub and presents it to the external provider. The provider validates claims and issues a time-limited credential. This avoids copying a static cloud credential into GitHub. The provider-side trust policy should match the smallest useful set of claims, such as the organization, repository, branch or protected deployment environment. Match the exact issuer and audience expected by the provider. A broad wildcard can let an unintended repository request credentials.

Some vault products require an initial client credential or a machine identity. Treat that bootstrap credential as a secret with its own rotation, owner, and narrow permissions. Store it at the smallest supported scope. Organization secrets can be made available to selected repositories; repository secrets are limited to one repository; environment secrets can be protected by environment reviewers and deployment rules. A secret available to a workflow is not automatically safe to print or pass to every action.

### Encrypted values and workflow boundaries

GitHub Actions secrets are encrypted when stored and exposed to workflows through the secrets context. Masking helps prevent accidental disclosure in logs, but it does not prevent a malicious or overly broad workflow from sending a credential elsewhere. Do not echo secret values, include them in command arguments that may be logged, or put them in artifacts. Restrict which events can reach the job and which actions execute before a secret is used.

A workflow triggered from a fork does not receive secrets. Reusable workflows also do not inherit secrets automatically. The caller must pass secrets deliberately or use the documented inheritance behavior. Review both caller and reusable workflow permissions. A reusable workflow may be centrally maintained, but the caller still controls its inputs and event context. Avoid using `pull_request_target` as a shortcut for giving untrusted code secrets. Separate validation of untrusted contributions from protected deployment jobs.

### Scope, environments, and least privilege

Use a deployment environment when release approval or branch restrictions are required. The job should declare the environment so GitHub can apply its protection rules before secrets become available. Keep development, staging, and production vault paths separate. Grant each workflow identity access only to the intended path and operations. Read-only validation should not receive a credential that can alter production resources.

An action that retrieves a secret is part of the trust chain. Pin third-party actions to a full commit SHA under organizational policy, review updates, and limit token permissions. Prefer maintained vendor actions or direct API integrations when appropriate. Keep secret values out of outputs and job summaries. If a job needs a secret only in one step, retrieve or expose it as late as practical and avoid exporting it to later steps.

| Method | Credential lifetime and control | Suitable use |
| --- | --- | --- |
| Long-lived GitHub secret | Persists until rotated or deleted; access is controlled by GitHub secret scope | Legacy systems that cannot federate, with strict scope and rotation |
| OIDC federation | Provider issues a short-lived credential after claims pass trust policy | Cloud or vault products that support workload identity federation |
| Self-hosted runner environment | Local runner configuration may expose credentials to every eligible job | Dedicated, isolated runner groups with careful host administration |

## How it works in practice

A platform team keeps the production deployment workflow in a protected repository. The repository has an `infra-prod` environment with required reviewers and a branch restriction for `main`. The cloud vault trusts only the GitHub issuer, the expected audience, and the subject corresponding to that repository and environment. The workflow requests an OIDC token, exchanges it through the provider's supported login action, and retrieves only the deployment-specific secret. The following illustrates the access boundary; the exact login action and claim names depend on the provider.

```yaml
name: deploy
on:
  push:
    branches: [main]
permissions:
  contents: read
  id-token: write
jobs:
  release:
    environment: infra-prod
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Authenticate to the approved vault
        uses: vendor/vault-login@v2
        with:
          role: infra-prod-deployer
      - name: Read deployment credential
        uses: vendor/vault-read@v2
        with:
          path: secret/data/infra/prod/deployer
```

In production, use the action pinning policy and exact supported inputs established by your organization. The important controls are explicit `id-token: write`, a narrowly scoped job environment, and vault-side validation. `id-token: write` permits requesting an OIDC token; it does not grant repository write access. Keep `contents: read` unless the job has a documented reason for more. Do not grant `secrets: inherit` to a reusable workflow unless all inherited values are necessary and the called workflow is trusted.

Before enabling the production path, test a nonproduction role with a harmless credential. Confirm the provider rejects a different repository, branch, or environment. Check job logs for accidental output and inspect the action permissions. Then test the deployment approval path with the expected reviewers. A pull request from a fork should run only the validation workflow and should not receive the vault credential.

The operational record should identify the workflow file, responsible team, vault role, secret path, environment protection rule, and rotation or review date. Alert on unexpected federation failures and denied vault access. A sudden increase in access denials may indicate a changed branch name or claim configuration, while successful access from an unexpected subject indicates a trust policy that is too broad. Store diagnostic metadata such as job URL and run identifier, never the secret value.

:::predict A cloud deployment fails before receiving a short-lived credential. The workflow run is from the main repository, not a fork. The job requests an OIDC token, but the cloud trust configuration names a different repository and environment. A long-lived credential is also stored as a GitHub secret from an earlier design. Which evidence best explains the failure and the safe next step?
The trust configuration mismatch is the strongest explanation: the requested identity does not satisfy the configured repository and environment conditions. The fact that the run is not from a fork removes one common reason secrets are unavailable, but it does not make the cloud trust match. Compare the job's actual repository and environment identity with the provider's configured trust conditions. Correct the narrowly scoped condition through the normal change process, then verify the job can request the short-lived credential. Do not fall back to exposing the old long-lived secret merely to make the run pass. Keep the existing credential protected while the owner determines whether it can be retired after the new path is verified. Record the identity claims and outcome without recording token material.
:::

:::warning Common pitfalls
- Treating log masking as a permission boundary. Masking is a last-resort display control. Restrict who can trigger and modify the job.
- Allowing every repository to use an organization secret. Select repositories explicitly and review that set periodically.
- Trusting only an organization claim in the vault. Match repository and deployment context so a different repository cannot obtain production access.
- Giving a validation workflow an `id-token: write` permission without a need. Grant it only to the job that performs the trusted deployment.
- Assuming reusable workflows receive caller secrets. Pass only the required secret or configure deliberate inheritance after review.
- Running deployment steps for fork-originated changes. Keep untrusted contribution checks separate from the protected deployment event.
:::

:::exam-lens Exam focus
- Distinguish storing a long-lived encrypted secret from obtaining a short-lived credential through federation.
- Trace both GitHub secret scope and vault-side authorization before diagnosing access.
- Recognize that fork-triggered workflows do not receive secrets by default.
- Identify reusable workflow secret passing as an explicit boundary.
- Reduce exposure with environment rules, minimal token permissions, trusted actions, and narrow vault roles.
:::

## Summary

- A vault integration requires workflow identity and a separate vault authorization decision.
- Federated OIDC can replace long-lived cloud credentials where the provider supports it.
- Limit trust claims to the repository and protected deployment context.
- GitHub encrypts stored secrets and masks many outputs, but workflows can still disclose values.
- Fork events and reusable workflows have explicit secret boundaries.
- Keep deployment credentials scoped, short lived, and out of logs and artifacts.
