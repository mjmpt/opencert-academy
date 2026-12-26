---
id: vaultadv-l-009
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1e
lang: en
title: Broker machine identity with AppRole
summary: Design AppRole issuance and delivery so a machine receives a narrow Vault token without spreading
  its SecretID.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/auth/approle
  title: Use AppRole authentication (HashiCorp)
  checked: '2026-12-13'
  expect:
  - The approle auth method allows machines or apps to authenticate with Vault-defined roles
- url: https://developer.hashicorp.com/vault/docs/auth/approle/approle-pattern
  title: Best practices for AppRole authentication (HashiCorp)
  checked: '2026-12-13'
  expect:
  - RoleID is an identifier that selects the AppRole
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
A finance company runs a nightly reconciliation service on virtual machines outside its Kubernetes clusters. The service needs read access to one Vault key-value path, but its old deployment image contains a long-lived Vault token. Security has asked the platform team to replace that token and document how each instance gets machine identity without exposing reusable credentials in image layers or build logs.
:::

## What you need to know

### AppRole separates role selection from proof

AppRole is a machine and application authentication method. An AppRole defines the policies and login constraints that apply when a client presents its credentials. The RoleID selects the configured role. The SecretID is a credential, comparable to a password, that should remain confidential. By default, SecretID is required, although the role can be configured differently. Treat a RoleID as an identifier and the SecretID as a secret even when the RoleID is not intended to be confidential.

Vault exchanges valid AppRole credentials for a Vault token. The token carries the policies and lifetime established by the role and token settings. The application should receive only the permissions needed for its work. A broad policy attached to a narrowly named role is still broad access. Make the policy path-specific, and test it with the same operation the service will perform.

AppRole fits systems that lack an external identity provider Vault can trust directly, or workflows where a trusted broker can deliver credentials. It does not create trust by itself. The security of the login depends on protecting SecretID issuance, transport, storage, and use. If the broker, image pipeline, or host administrator can read every credential, those systems are inside the trust boundary and need controls too.

### Pull issuance and response wrapping

In Pull mode, a trusted provisioning system asks Vault to generate a SecretID. That system can wrap the response so the raw SecretID is not returned directly to the target through ordinary configuration channels. A wrapping token is short-lived and single-use. The target unwraps it and obtains the SecretID, then logs in with RoleID and SecretID. This reduces exposure during transfer. It does not make a compromised target safe, because the target must ultimately use the credential.

Push mode means an external system chooses a SecretID and associates it with the role. This can support compatibility needs, but it requires that system to know the credential. For most new deployments, Pull mode with a trusted broker gives cleaner separation: the broker can deliver a wrapped value while the workload receives only the data needed to authenticate.

AppRole roles can constrain SecretIDs and resulting tokens by CIDR, time to live, and use count. These controls narrow credential reuse, but they must match real deployment behavior. A short use limit can break a restart or autoscaling event if several instances unexpectedly share one SecretID. A CIDR restriction can fail when egress addresses change. Design and test the constraints against the actual network and rollout process rather than copying values from a sample.

### Choose identity by workload environment

Different workload platforms can present stronger native identity than a stored SecretID. A cloud auth method can validate a cloud instance identity. Kubernetes auth can validate a service account token. OIDC or JWT auth can validate signed claims from an identity provider. AppRole remains useful when the machine environment has no such integration or a broker can manage credential distribution reliably.

For human operators, use an interactive identity method such as OIDC where appropriate. AppRole is oriented to automation and is less suitable for people because it makes credential distribution and lifecycle a separate operational problem. Avoid a shared AppRole for unrelated services. Separate roles make policy scope, revocation, and audit attribution easier to reason about.

### Token handling is part of authentication design

A successful login returns a token, not a permanent application identity. Give the token the minimum policies, lifetime, and renewal behavior needed for the service. Decide how the process receives and stores the token, how it renews or reauthenticates, and what happens when the workload shuts down. Do not write tokens, SecretIDs, or wrapping tokens into command transcripts, support tickets, or container image layers.

Audit records can show authentication activity and associated metadata, but metadata is not a substitute for protecting credentials. Keep metadata operationally useful and free of secrets. Use separate service identities so an incident responder can identify which role was used and revoke or rotate its credentials without disrupting unrelated workloads.

### Comparison

| Method or mode | Identity proof | Suitable situation | Main operational concern |
|---|---|---|---|
| AppRole Pull with wrapping | RoleID plus SecretID delivered through a broker | Machines with a controlled provisioning path | Protect the broker and one-time unwrap flow |
| AppRole Push | RoleID plus externally supplied SecretID | Compatibility with an existing credential issuer | Issuer must handle the secret safely |
| Kubernetes auth | Kubernetes service-account JWT validated with Kubernetes | Pods that can reach the configured cluster validation service | Keep role bindings narrow and TokenReview available |
| OIDC | Interactive identity provider claims | Human sign-in flows | Configure redirect and claim matching correctly |

## How it works in practice

The finance service reads one path, `kv/data/finance/reconciliation`. Create a policy that grants only that read. Enable AppRole at the default path, create a role, and have a provisioning broker deliver a wrapped SecretID. The policy syntax below assumes the KV v2 mount is named `kv`.

```hcl
# reconciliation-read.hcl
path "kv/data/finance/reconciliation" {
  capabilities = ["read"]
}
```

An operator with the required administrative permissions can install the policy and configure a role. Keep administrative credentials out of application automation. The example uses explicit short lifetime controls as a starting point for the service design; validate values against expected renewal and restart behavior.

```sh
vault policy write reconciliation-read reconciliation-read.hcl
vault auth enable approle
vault write auth/approle/role/reconciliation \
  token_policies="reconciliation-read" \
  secret_id_ttl="30m" \
  secret_id_num_uses=1 \
  token_ttl="15m" \
  token_max_ttl="1h"

vault read auth/approle/role/reconciliation/role-id
vault write -wrap-ttl=60s -force \
  auth/approle/role/reconciliation/secret-id
```

The role ID can be distributed as an identifier. The wrapping token should go through a protected channel to the intended instance, with its one-time and short-lived properties considered in the delivery workflow. The application unwraps the response token, obtains the SecretID, and performs a login. Avoid placing literal credentials in shell history. In production, use the client library or an approved secret injection mechanism that keeps values out of logs.

A safe rollout starts with a nonproduction role and a test path. Confirm that the service can read the required value and receives a permission denial for a neighboring path. Confirm that a second unwrap attempt fails, then rehearse instance replacement and reauthentication. If the service has multiple concurrent instances, provision each intended recipient separately or design a deliberate distribution model. Do not hand one single-use SecretID to an autoscaling group and assume it will serve every future instance.

After cutover, revoke the old token and remove it from deployment configuration, image history, and build variables. Rotate any credential that may have been exposed. Record the role name, policy, issuer owner, token behavior, and incident contact in the service runbook. The operator should be able to disable or replace this identity without changing unrelated roles.

```oca-lab
{
  "id": "vault-advanced-l-009-approle-delivery",
  "type": "branch",
  "title": "Recover a failed AppRole delivery",
  "prompt": "Use broker and workload evidence to separate credential delivery from policy scope.",
  "start": "delivery",
  "nodes": {
    "delivery": {
      "prompt": "The policy allows only the intended read path. Broker records show a wrapped SecretID response was delivered twice using the same wrapping token, and the workload has no successful unwrap. What is the next action?",
      "choices": [
        {
          "label": "Generate a fresh wrapped SecretID for the intended delivery and verify one successful unwrap without logging credential values.",
          "next": "access",
          "verdict": "best",
          "outcome": "The target receives a valid delivery attempt",
          "explain": "Wrapping tokens are short-lived and single-use. Reusing the same token does not repair delivery; a fresh wrapped response is needed."
        },
        {
          "label": "Add broader paths to the role policy so the workload can retry authentication.",
          "verdict": "avoid",
          "outcome": "Policy is widened without addressing delivery",
          "explain": "The evidence shows the target did not unwrap credentials. Policy scope applies after authentication and cannot fix failed delivery."
        }
      ]
    },
    "access": {
      "prompt": "The new delivery unwraps once and login succeeds. The service can read its approved path, but the team has not tested a neighboring path. What is the next check?",
      "choices": [
        {
          "label": "Grant the role a broader policy preemptively to avoid a future denial.",
          "verdict": "avoid",
          "outcome": "Unneeded access is granted without evidence",
          "explain": "A successful approved read does not justify expanding access. First test the explicit boundary."
        },
        {
          "label": "Test a neighboring path that should be denied, then document the result and retain the narrow policy if it is denied.",
          "verdict": "best",
          "outcome": "Both required access and isolation are verified",
          "explain": "A negative test checks the policy boundary. The documented evidence supports keeping the current narrow scope."
        }
      ]
    }
  }
}
```

## Worked case review

A nightly reconciliation service fails after a deployment. The image build log contains no credential, but the service’s runtime configuration points to a SecretID issued for another instance and the broker log shows that wrapped delivery was retried. Two theories compete: the role policy is wrong, or the workload consumed an expired or already-used wrapping token and never obtained a fresh SecretID. Inspect the role binding and policy against the required path, then review nonsecret issuance metadata and delivery timestamps. Never copy SecretID or wrapping token values into the ticket. Because wrapping tokens are short-lived and single-use, each intended delivery attempt needs a fresh wrapped response. Confirm the target received the correct response, unwrap occurred once, and login used the matching RoleID and SecretID. Once authentication succeeds, test the exact allowed read and a neighboring denied path. If access is granted too broadly, correct the policy; if delivery failed, repair the broker workflow. Do not widen policy to compensate for missing credentials. Revoke or rotate exposed credentials and remove the former long-lived token from deployment artifacts after cutover.

:::predict The broker retried delivery, and the target has no successful login. What should be checked before changing the role policy?

Check whether the target received and unwrapped a fresh, valid one-time wrapping token, and whether it then used the matching RoleID and SecretID. A delivery failure does not justify broadening the policy.
:::

:::warning Common pitfalls
- **Putting SecretID in an image or user data.** Deliver it at runtime through a protected broker and avoid persistent build artifacts.
- **Treating a wrapping token as reusable.** It is designed for one unwrap, so generate a new one for each delivery attempt.
- **Sharing one role across unrelated applications.** Create separate roles and policies to improve containment and audit attribution.
- **Setting a one-use limit without testing scale events.** Confirm how many instances and retries consume credentials during deployment.
- **Assuming AppRole itself provides an identity trust anchor.** Protect and monitor the broker that issues credentials.
:::

:::exam-lens Exam focus
- Distinguish the RoleID from the SecretID and explain their confidentiality needs.
- Choose AppRole when machine credentials require a controlled brokered workflow.
- Explain how response wrapping reduces SecretID exposure during delivery.
- Match role policies and credential constraints to the workload’s narrow access needs.
:::

## Summary

- AppRole maps machine credentials to a Vault role, policies, and login constraints.
- RoleID selects a role, while SecretID is a credential that must be protected.
- Pull issuance with response wrapping can reduce exposure between Vault and a workload.
- Short lifetimes, use limits, CIDR restrictions, and policy scope need workload-specific testing.
- Prefer native workload or interactive identity methods when they provide a better trust path.
