---
id: vaultadv-l-023
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-3a
lang: en
title: Introduce Vault clients through trusted workload identity
summary: Replace embedded bootstrap credentials with verifiable workload identity and narrowly scoped Vault roles.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/validated-designs/vault/administration-guide/authentication-for-applications
  title: Authentication for applications (HashiCorp)
  checked: '2026-12-13'
  expect:
  - secret zero or secure introduction
  - Platform integration
- url: https://developer.hashicorp.com/vault/docs/auth/kubernetes
  title: Kubernetes auth method (HashiCorp)
  checked: '2026-12-13'
  expect:
  - bound_service_account_names
  - TokenReview API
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
A payment company finds a Vault token copied into a container image during a release review. Every replica uses the same long-lived credential, so the team cannot tell which workload requested a database password. The platform lead must replace the embedded token with an identity flow that proves which workload is running and gives it only its required policy.
:::

## What you need to know

### Secure introduction and secret zero

A Vault client must authenticate before it can request a Vault token. The difficult first step is securely supplying proof to the application without already having a secret stored inside it. This bootstrap problem is commonly called secret zero or secure introduction. An image containing a Vault token does not solve it. It moves the credential into a place with a wide distribution path: registries, build logs, developer workstations, and every node that pulls the image.

A stronger pattern starts with an identity provided by a trusted platform. A Kubernetes pod can present a service account token. A cloud virtual machine can use its platform identity. Vault validates the proof through the corresponding auth method and issues a Vault token associated with policies. The platform proof should be scoped to the workload, and the Vault role should bind that proof to a specific identity and grant only the needed paths. Authentication establishes who the caller is; the resulting policy controls what it can do.

### Match identity boundaries to policy boundaries

Use distinct service accounts for workloads that have different privileges or owners. If unrelated applications share an identity, Vault cannot distinguish them at that boundary, even if they run in separate deployments. Bind the Kubernetes auth role to the expected service account and namespace. Avoid binding a production role to the namespace's default service account, because pods that omit an explicit service account may inherit it.

A Kubernetes auth login is validated through Kubernetes TokenReview. Vault needs a way to make that request. A reviewer JWT can be configured explicitly, Vault can use its local service account token when Vault runs in Kubernetes, or the client JWT can be used as the reviewer token with the required Kubernetes permissions. These choices shift operational responsibility. A static reviewer token must be kept and rotated securely. Local short-lived tokens need a Vault deployment and compatible version/configuration. Client-token review avoids storing a long-lived reviewer credential, but requires appropriate delegator bindings for clients.

### Protect the proof in transit and at rest

A service account token is a bearer credential. A process that steals it may be able to act as that pod until the token expires or is revoked. Do not copy it into logs, environment dumps, debugging bundles, or another container without a need. Use TLS to protect the connection to Vault and validate Vault's certificate. A client must not treat a successful TCP connection as proof that the server is the intended Vault cluster.

Vault returns its own token after successful login. That token is also sensitive. Prefer an agent or another managed token lifecycle where it fits, set bounded token TTLs and policies, and plan renewal or reauthentication. A short-lived platform token does not automatically make every Vault token short-lived. Review the auth role's issued token properties separately.

### Comparison

| Introduction pattern | Initial proof | Main operational tradeoff |
|---|---|---|
| Embedded Vault token | Secret in image or deployment | Easy to copy and difficult to attribute per workload |
| Kubernetes auth | Pod service account JWT | Requires role bindings, TokenReview connectivity, and service-account discipline |
| Cloud platform auth | Platform-issued identity | Tied to the cloud identity and trust configuration |
| AppRole with delivered secret ID | Role ID and secret ID | Requires a secure delivery and rotation process for the secret ID |

## How it works in practice

A team deploys `billing-api` in the `payments` namespace. It creates a dedicated Kubernetes service account, `billing-api`, and configures a Vault Kubernetes role to accept only that name and namespace. The Vault policy attached to the role grants read access only to the application's database credential path. The team tests the login using a non-production role before rolling the change to production.

The core role shape is:

```sh
vault write auth/kubernetes/role/billing-api \
  bound_service_account_names=billing-api \
  bound_service_account_namespaces=payments \
  policies=billing-api-read \
  audience=vault \
  ttl=15m
```

The exact audience must match the token and cluster configuration in use. The role is not a substitute for the policy: the role selects eligible identities and attaches authorization. The policy still needs to limit paths and capabilities. The team verifies the role and policy through review, then tests both an allowed read and a denied read. A successful login alone does not demonstrate least privilege.

The Vault operator configures Kubernetes auth with a reachable API endpoint and a trust path appropriate to where Vault runs. For Vault running inside the cluster, omitting the reviewer token and CA can allow Vault to read its mounted local service account token and CA file on supported versions. If Vault runs outside Kubernetes, the operator selects and secures an explicit reviewer arrangement. Network policy and firewall rules should permit only the required API and Vault traffic.

During rollout, remove the static token from the deployment specification and rebuild the image from a clean source revision. Revoke the exposed token and inspect audit records for its use. Rotate any credentials that the token could read. Confirm that the new workload obtains the expected Vault token, that unrelated service accounts fail role binding, and that policy tests reject neighboring paths. Keep a rollback plan that does not reintroduce the leaked credential.

### Evidence and operations

Record the service account, namespace, Vault auth mount, role, policy, token TTL, and responsible application owner. Alert on repeated authentication failures and review audit events for unexpected role use. When a workload is renamed or moved, update the binding deliberately rather than broadening it to a wildcard. A namespace migration can change the identity tuple, so coordinate the Kubernetes and Vault changes as one deployment.

### Case evidence and decision

The change owner should also inventory every location where the shared credential may have propagated, including image tags and deployment references, then coordinate a controlled replacement using the supported token lifecycle procedure. Avoid assuming that deleting one image tag removes copies already pulled by nodes. Confirm the new role mapping against the intended workload identity and capture only non-secret authentication metadata in the ticket. This creates a verifiable migration record without spreading credential material.

:::predict A release audit finds one shared Vault token in an image used by twelve replicas; a Kubernetes service account identity is available and each replica needs one read path. Which remediation addresses attribution and scope?
Remove the embedded token and use the workload's trusted platform identity with the corresponding Vault auth method. Bind the role to the specific service account identity and attach a policy limited to the required read path. Rebuilding the image is insufficient if the replacement still embeds a common token. Determine whether the exposed token remains valid and respond through documented administrative controls without copying it into tickets or logs. Then test authentication from a representative replica, inspect the resulting policy behavior, and confirm a write or unrelated path is denied. Roll out gradually and verify that each replica authenticates through the intended identity flow. Identity proof answers who is calling; policy answers what it may do. Both are required for least privilege.
:::

:::warning Common pitfalls
- **Putting a Vault token in an image.** Remove it, revoke it, and treat image history and build artifacts as exposed.
- **Binding a role to the default service account.** Create a dedicated account so unrelated pods cannot inherit the same identity.
- **Using a broad namespace or wildcard binding.** Bind the exact service account and namespace required by the workload.
- **Assuming the pod JWT is the Vault token.** The JWT proves platform identity; Vault separately issues a Vault token with policies and a TTL.
- **Ignoring reviewer-token lifecycle.** Choose a supported review pattern and test expiration, renewal, and API access.
- **Testing only successful login.** Also verify denied paths and rejection of an unbound identity.
:::

:::exam-lens Exam focus
- Explain why secure introduction avoids static credentials in application artifacts.
- Select a platform identity that matches the workload environment.
- Identify the service account and namespace bindings that constrain Kubernetes auth.
- Distinguish Kubernetes TokenReview credentials from the Vault token returned to a client.
- Relate authentication identity to the policies and TTL attached to the issued Vault token.
:::

## Summary

- Secure introduction solves how a machine proves identity before it has a Vault token.
- Platform identity can remove embedded bootstrap secrets from application images.
- Kubernetes auth roles should bind a dedicated service account and namespace.
- TokenReview design affects how reviewer credentials are stored and maintained.
- Verify both allowed and denied access, then revoke exposed credentials during migration.
