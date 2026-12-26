---
id: ghactions-l-037
exam: github-actions
objective_ids:
- gha-secure-5
lang: en
title: Federate a deployment identity with OIDC
summary: Replace a stored cloud credential with a short-lived token issued after a constrained GitHub Actions identity
  is trusted.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/secure-your-work/security-harden-deployments/oidc-in-cloud-providers
  title: Configuring OpenID Connect in cloud providers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - without having to store any credentials as long-lived GitHub secrets
  - 'id-token: write'
- url: https://docs.github.com/en/actions/reference/security/oidc
  title: OpenID Connect reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Defines the subject claim that is to be validated by the cloud provider
  - This setting only enables fetching and setting the OIDC token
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
A media company deploys a container image from its `release` branch to a cloud production account. The workflow currently reads a static cloud access key from repository secrets, and the platform team must rotate it after each contractor handoff. The security review asks for federated authentication that only trusts the intended repository and deployment context.
:::

## What you need to know

### Identity exchange instead of a stored key

OpenID Connect (OIDC) lets a workflow request a signed identity token from GitHub and present it to an external identity provider. The cloud side validates the token and, when its trust conditions match, issues a short-lived cloud access token. The workflow uses that access token for deployment. This removes the need to keep a long-lived cloud credential in GitHub secrets, but it does not remove the need to authorize the workflow carefully.

The exchange has two trust decisions. GitHub issues a token for a particular workflow run. The cloud provider decides whether the token's issuer, audience, and subject or other claims satisfy its configured policy. Treat the cloud policy as the actual boundary. A workflow permission that allows requesting a token does not itself grant permission to modify a cloud resource.

### Workflow permission and provider trust

The workflow or the job that requests an OIDC token must have `id-token: write`. That permission allows the job to request the token. It is not a general cloud-write permission and does not change `GITHUB_TOKEN` repository permissions. Set other permissions separately, using the smallest set needed by the job. A deployment that checks out source may also need `contents: read`.

The cloud provider must be configured to trust GitHub's OIDC issuer and to issue credentials only when claim conditions match. At least one condition is required to prevent untrusted repositories from obtaining access. A subject can identify a repository and branch, or a protected environment, depending on how the workflow is designed and the provider's supported conditions. A broad wildcard can accidentally include forks or unrelated branches. Match the claims that represent the intended deployment boundary, then test both allowed and denied cases.

Claims and subject formats can change as GitHub evolves. The current OIDC reference documents standard claims such as `iss`, `aud`, and `sub`, and notes newer immutable subject formats for some repositories. Copying an old subject string into a new trust policy without checking the repository's actual format can make a valid deployment fail. Conversely, an overly broad condition may silently authorize more workflows than intended. Use the current reference and provider-specific configuration guide for the cloud in use.

### Environments and reusable workflows

A GitHub environment can add branch or tag restrictions and approval rules to a deployment. If the cloud trust policy relies on an environment claim, the workflow must reference that environment, and its protection rules should match the change process. Environment approval and OIDC trust are separate controls: one governs whether a deployment job proceeds in GitHub, while the other governs whether the external provider accepts the identity token.

Reusable workflows can centralize deployment logic, but token permission must be granted in the appropriate caller or job context. External reusable workflows have additional permission considerations documented by GitHub. Keep the trust conditions aligned with the actual workflow identity, including reusable workflow details where relevant. A deployment workflow should not gain production access merely because a different workflow uses the same reusable file.

### Compare credential choices

| Method | Credential lifetime and handling | Main control to review |
|---|---|---|
| Long-lived cloud key in a secret | Stored until rotated or revoked | Secret access, rotation, and accidental exposure |
| OIDC token exchanged for cloud access | Identity token and exchanged credential are run-bound or short-lived according to provider behavior | Claim conditions, audience, scope, and cloud role permissions |
| Broad shared service account | Often reused across repositories or jobs | Large blast radius and difficult ownership boundaries |

OIDC does not automatically make a cloud role least-privileged. The provider role still needs narrow permissions for the actual deployment. A token with a short lifetime can still cause harm during that lifetime if its role can change unrelated resources.

OIDC removes the need to keep a long-lived cloud key in GitHub, but it does not remove the need for an authorization design. GitHub issues a signed identity token for a workflow job, and the cloud provider checks its claims against a trust configuration before issuing cloud access. Configure that trust to identify the intended repository and, where appropriate, the branch, environment, or reusable workflow. Avoid a rule that accepts every repository in an organization when only one deployment project is intended. The workflow also needs the permission to request an ID token, and the job should receive the smallest cloud role that supports its task. Inspect the token claims expected by the provider and ensure the workflow's subject matches them. For production, connect the job to a protected environment and keep the provider policy aligned with the same deployment boundary. A successful token exchange proves identity conditions matched; it does not by itself prove the job's cloud permissions are narrowly scoped.

## How it works in practice

The platform team first creates a cloud identity provider entry for GitHub's issuer, then creates a role whose trust policy matches the repository and release context. Provider syntax differs, so do not paste AWS, Azure, or Google examples into one another. The workflow requests an OIDC token, and a provider login action exchanges it for cloud credentials. The following excerpt shows the GitHub-side permission shape; the provider action and its inputs must follow that provider's official guide.

```yaml
name: deploy
on:
  push:
    branches: [release]
permissions:
  contents: read
jobs:
  production:
    environment: production
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@FULL_COMMIT_SHA
      - name: Exchange GitHub identity for cloud access
        uses: PROVIDER/OIDC-ACTION@FULL_COMMIT_SHA
```

The placeholder references are deliberate: select and verify the provider's maintained action and pin it according to the action security policy. Configure the external trust policy to match the intended repository and the release or environment claim. Grant the resulting cloud role only the deployment operations required by this job. Avoid adding unrelated permissions at workflow scope when a single job needs OIDC.

For the rollout, test a run from the permitted release context and verify the provider's audit log records the expected subject and role. Then test a run from an untrusted branch or repository and confirm the provider denies exchange. Check that the job cannot obtain production credentials before an environment approval if approval is part of the design. Document the claim values and role boundary so that repository transfers, renames, or claim-format changes trigger a deliberate review.

### Worked diagnostic: distinguish token request permission from cloud authorization

OIDC has two separate decisions. The job needs id-token: write to request a GitHub identity token. The provider then evaluates its configured issuer, audience, and subject or other supported claims before issuing cloud access. If the exchange fails, compare the token identity the workflow is designed to present with the provider trust condition. If exchange succeeds but deployment is denied, inspect the cloud role permissions separately. A token request permission is not a cloud resource permission.

For production, keep the condition tied to the intended repository and deployment context. If the provider policy trusts a broad organization wildcard while only one release repository should deploy, narrow it before enabling the workflow. Environment protection can add an approval boundary in GitHub, but it does not replace provider-side trust checks. Record allowed and denied test cases so a later trust-policy edit does not silently expand the production boundary.

:::predict Evidence: the production job has id-token: write, but the cloud provider rejects the token because its subject names the release environment while the trust rule expects a branch subject. Does adding cloud write permission to GITHUB_TOKEN fix this exchange?
No. GITHUB_TOKEN repository permissions are separate from OIDC provider trust. Compare the workflow's actual identity claims with the provider's expected subject and configure the intended repository and environment boundary. Keep id-token: write only on the job that requests the identity token.
:::

```oca-lab
{
  "id": "gha-037-oidc-trust-boundary",
  "type": "branch",
  "title": "Align OIDC claims with cloud trust",
  "prompt": "Synthetic production case: only repository acme/webapp should deploy from its protected production environment. The job needs an identity token; the provider trust rule currently accepts repo:acme/*:ref:refs/heads/release. Choose the permission boundary, then the provider trust boundary.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Which GitHub permission belongs on the deployment job that requests the identity token?",
      "choices": [
        {
          "label": "Grant id-token: write to the deployment job and keep other permissions minimal.",
          "verdict": "best",
          "outcome": "This permits requesting the token without turning it into general cloud write access.",
          "explain": "The provider still decides whether claims are trusted.",
          "next": "second"
        },
        {
          "label": "Grant write-all so the job can reach the cloud.",
          "verdict": "avoid",
          "outcome": "Broad repository permissions do not authorize a cloud identity exchange and exceed the stated need.",
          "explain": "id-token permission and cloud role permissions are separate controls."
        }
      ]
    },
    "second": {
      "prompt": "Which trust condition best matches the stated deployment boundary?",
      "choices": [
        {
          "label": "Match the intended repository and protected production environment claims, then grant the resulting cloud role only deployment permissions.",
          "verdict": "best",
          "outcome": "The condition identifies the repository and deployment context the provider is meant to trust.",
          "explain": "Test both allowed and denied identities."
        },
        {
          "label": "Keep the broad acme wildcard because all release branches are trusted.",
          "verdict": "avoid",
          "outcome": "The wildcard can admit repositories beyond acme/webapp.",
          "explain": "Scope trust to the repository and environment required."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating `id-token: write` as cloud authorization.** It only enables requesting the GitHub token. The provider's trust policy and role permissions make the authorization decision.
- **Leaving the provider condition broad.** A condition that matches every branch or repository can authorize unplanned workflows. Constrain the identity claims to the deployment boundary.
- **Reusing a copied subject value without checking it.** Confirm the current claim format for the repository and the provider's matching syntax.
- **Putting the permission at an unnecessarily broad scope.** Grant OIDC token access to the deployment job that needs it, and specify other required permissions explicitly.
- **Assuming OIDC replaces least privilege.** Scope the cloud role narrowly and review its permissions independently from token lifetime.
- **Skipping negative tests.** Verify that an unauthorized branch, environment, or repository cannot exchange a token.
:::

:::exam-lens Exam focus
- Distinguish GitHub token-request permission from cloud authorization.
- Identify the role of provider trust conditions on token claims.
- Choose OIDC federation when a workflow needs cloud access without a stored long-lived credential.
- Recognize that environment protection, identity trust, and cloud role permissions are separate controls.
:::

## Summary

- OIDC lets GitHub Actions exchange a run identity for external short-lived access.
- The requesting workflow needs `id-token: write`, which does not grant cloud resource access.
- The cloud provider must validate issuer and claim conditions before issuing credentials.
- Narrow both the trusted workflow identity and the resulting cloud role.
- Test an allowed deployment and a denied identity before relying on the policy.
