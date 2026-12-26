---
id: vaultadv-l-010
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1e
lang: en
title: Bind Kubernetes workloads to Vault roles
summary: Configure Kubernetes authentication around service account identity, TokenReview validation, and narrowly
  scoped Vault roles.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/auth/kubernetes
  title: Kubernetes auth method (HashiCorp)
  checked: '2026-12-13'
  expect:
  - authenticate with Vault using a Kubernetes Service Account Token
- url: https://developer.hashicorp.com/vault/api-docs/auth/kubernetes
  title: Kubernetes auth method API (HashiCorp)
  checked: '2026-12-13'
  expect:
  - validates service account JWTs and verifies their existence with the Kubernetes TokenReview API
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
A software company runs separate reporting and invoicing pods in a managed Kubernetes cluster. Both need Vault, but the reporting job may read only a reporting credential and the invoicing service may read only its own database password. An audit finds that both deployments use the default service account and a static Vault token copied into manifests. The platform team needs workload authentication tied to Kubernetes identity and a repeatable way to test each binding.
:::

## What you need to know

### Kubernetes auth validates a service account token

The Kubernetes auth method lets a workload authenticate to Vault using a Kubernetes Service Account Token. Vault validates the JWT and uses the Kubernetes TokenReview API to check whether the service account token is valid. Signature validation and TokenReview serve related but distinct roles: the signed token provides claims, while TokenReview asks Kubernetes to validate the presented token against cluster state.

This means the Vault server needs the correct Kubernetes API address and trust material, and the identity used to call TokenReview needs permission to use that API. When Vault runs inside Kubernetes, configuration may use local service account files, but operators should still verify which identity and CA are being used. When Vault runs outside the cluster, configure the API address, CA information, and reviewer credentials deliberately. A working network route alone does not grant authorization to review tokens.

### Bind a Vault role to exact workload identity

A Kubernetes auth role maps Kubernetes namespaces and service account names to Vault policies and token settings. Narrow binding matters. If a role accepts every service account in a namespace, a newly created pod in that namespace may inherit access unexpectedly. If two applications need different secrets, give them different Kubernetes service accounts and separate Vault roles.

A Vault policy then controls which Vault paths the issued token can access. The identity binding and policy work together: the role answers which Kubernetes identity can log in and which policies it receives; the policy answers what those tokens can do. Do not grant a broad policy merely because the role binding is narrow. A compromised pod can use every capability attached to its resulting token.

Service account tokens are credentials. Avoid mounting a token into containers that do not need it. Follow the cluster's token projection and rotation practices, and ensure the workload presents the current token rather than a copied, long-lived value. Kubernetes deployments can use Vault Agent auto-auth to read the token from the pod and obtain a Vault token, keeping application code from implementing the login exchange itself.

### TokenReview permissions and cluster changes

The identity Vault uses for TokenReview needs permission to create tokenreviews. A common configuration grants the `system:auth-delegator` ClusterRole to a dedicated service account. Keep this identity distinct from application service accounts. Application pods should not receive TokenReview privileges just because the Vault server needs them.

Cluster upgrades can affect issuer and audience behavior. HashiCorp documents a compatibility note for Kubernetes 1.21 and later concerning issuer validation settings. Treat upgrade notes as version-specific operational requirements: inspect the auth method configuration, compare it with the Kubernetes version and token issuer behavior, and validate logins before shifting production traffic. Do not apply a compatibility setting blindly without understanding which check it changes.

If a pod can obtain a token but Vault rejects login, inspect the role name, service account name, namespace, token issuer, configured Kubernetes host, CA trust, and TokenReview authorization. Check Vault operational logs and Kubernetes authorization events. Avoid troubleshooting by widening the role binding to all namespaces or granting cluster-admin. Those changes can mask the mismatch and create a much larger access path.

### Compare Kubernetes auth with JWT auth

Vault also supports JWT auth with Kubernetes service-account tokens. The Kubernetes method calls TokenReview to confirm token validity with the cluster. JWT auth validates a signed JWT against configured issuer keys and claim constraints. HashiCorp documents tradeoffs for short-lived Kubernetes tokens, so choose based on token lifecycle, network topology, and the validation model available to Vault.

| Consideration | Kubernetes auth | JWT auth with Kubernetes token |
|---|---|---|
| Validation model | TokenReview against Kubernetes API | JWT signature and configured claims |
| Cluster API dependency at login | Yes, for TokenReview | Depends on configured key discovery and validation setup |
| Binding controls | Kubernetes role fields such as namespace and service account | JWT role claim matches and audience constraints |
| Main design question | Can Vault reliably reach and authenticate to TokenReview? | Are issuer keys and claims configured and rotated correctly? |

## How it works in practice

Use distinct Kubernetes service accounts for the two applications. The snippets show the relevant identity and policy relationships. Configure the Vault Kubernetes auth method with the cluster API details and a reviewer identity before creating the roles. The exact host and CA values depend on the cluster, so keep them in the protected operations configuration rather than copying a development endpoint.

```sh
vault auth enable kubernetes
vault write auth/kubernetes/config \
  kubernetes_host="https://kubernetes-api.example.internal" \
  kubernetes_ca_cert=@cluster-ca.crt \
  token_reviewer_jwt="${VAULT_TOKEN_REVIEWER_JWT}"

vault policy write reporting-read reporting-read.hcl
vault write auth/kubernetes/role/reporting \
  bound_service_account_names="reporting" \
  bound_service_account_namespaces="finance" \
  policies="reporting-read" \
  token_ttl="15m"
```

The reviewer JWT in the command is illustrative. Avoid literal secrets in command history or shared terminals. Prefer a protected configuration path that supports the chosen Vault deployment and renewal model. Ensure the reviewer service account has only the required TokenReview access. If Vault is running in a pod and relies on local token files, verify the mounted identity instead of assuming the default service account is suitable.

The Kubernetes manifest should name the intended account explicitly:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: reporting
  namespace: finance
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: reporting
  namespace: finance
spec:
  template:
    spec:
      serviceAccountName: reporting
      containers:
      - name: app
        image: registry.example.internal/reporting:stable
```

Test the binding using a token from the reporting pod and the matching role. Confirm the login returns the expected Vault token, then read the approved path. Next, test a path that should be denied. Repeat with the invoicing service account against the reporting role and confirm it cannot authenticate. Negative tests are essential because an overly broad role can make the positive test appear successful.

When a pod is recreated, its service account identity remains the selector, while its projected token material may change. The client or Vault Agent must read the available current token and reauthenticate as needed. Monitor authentication failures, TokenReview API errors, and token renewal behavior during rollouts. Document who owns the reviewer identity, how its permissions are reviewed, and how to rotate or replace its credentials.

## Worked case review

A rollout moves reporting and invoicing pods to Kubernetes auth. Reporting can log in, invoicing is denied, and Vault logs show TokenReview errors during the invoicing attempts. Both deployments still show the default service account in their manifests. One team proposes binding the Vault role to every service account in the namespace; another suspects the reviewer identity cannot call TokenReview. Read the evidence by layer. First verify the actual service account and namespace presented by the pod against the role binding. Then check Vault’s Kubernetes API address, CA trust, and reviewer authorization. A TokenReview error points to the validation path and must not be hidden by widening the role. Give each workload a purpose-specific service account and role, grant TokenReview capability only to the Vault-side reviewer identity, and keep each policy limited to its own path. Test positive access for each workload and a negative cross-role login. Capture the effective pod identity and the relevant safe error details, excluding tokens. After rollout, verify token rotation and reauthentication behavior and assign ownership for reviewer credentials and cluster upgrades.

:::predict Reporting authenticates but invoicing gets TokenReview errors, and both pods use the default account. What should be corrected and validated before widening the role?

Give each workload its intended service account and verify namespace binding, then repair Vault’s reviewer authorization or API trust indicated by TokenReview errors. Test each workload’s own path and cross-role denial before rollout.
:::

:::warning Common pitfalls
- **Using the default service account for every pod.** Create purpose-specific service accounts and bind roles to exact names and namespaces.
- **Giving application pods TokenReview permissions.** Grant the reviewer capability to the Vault-side identity that performs validation.
- **Confusing JWT signature validation with TokenReview.** Confirm which validation path the selected auth method uses.
- **Ignoring API reachability or CA trust.** Test Vault-to-cluster connectivity and TLS trust before changing role bindings.
- **Widening access to fix a mismatch.** Inspect issuer, audience, namespace, service account, and reviewer configuration first.
:::

:::exam-lens Exam focus
- Describe how Kubernetes service-account tokens authenticate workloads to Vault.
- Explain the purpose of TokenReview and the Vault identity that needs access to it.
- Map service account names and namespaces to distinct Vault policies.
- Compare Kubernetes auth with JWT auth using Kubernetes-issued tokens.
:::

## Summary

- Kubernetes auth accepts service-account tokens and validates them through Kubernetes TokenReview.
- Vault roles bind Kubernetes namespace and service account identity to Vault policies.
- The Vault-side reviewer identity needs TokenReview permissions; application pods do not.
- Separate service accounts and narrow policies reduce cross-application access.
- Troubleshoot token, issuer, CA, API, and binding details before broadening permissions.
