---
id: vaultadv-l-037
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-7d
lang: en
title: Require independent approval with control groups
summary: Control groups add identity-based approval to selected Vault operations. A request returns a response wrapping
  token while the configured factors are pending. Authorizers approve through the control group workflow, after
  which the requester unwraps the response. ACL capabilities still define the outer permission boundary.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/enterprise/control-groups
  title: Use control groups for authorization
  checked: '2026-12-13'
  expect:
  - Control Groups add additional authorization factors
  - response wrapping token
  - controlled_capabilities
- url: https://developer.hashicorp.com/vault/tutorials/enterprise/control-groups
  title: Manage access to Vault with joint controller authorization
  checked: '2026-12-13'
  expect:
  - Control Groups
  - authorizer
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
A regional bank lets application operators read ordinary configuration without delay. A production signing key, however, requires a second person to approve each read during a change window. The Vault team needs the workflow to preserve the operator's request while reviewers authorize it, without granting reviewers direct access to the secret.
:::

## What you need to know

### The additional authorization step

A Vault Enterprise control group adds one or more authorization factors to a request that already matches an ACL policy. The caller must still have a token with the policy and the relevant capability. When the request triggers a control group, Vault does not return the requested secret immediately. It returns a limited duration response wrapping token. The token accessor can be provided to the authorizers. Once the factors are satisfied, the requester uses the wrapping token to unwrap and process the original request.

This split matters during incident response. The requester initiates a specific operation and retains the wrapped result. The authorizer confirms the request through an identity group requirement. Approval is not a general grant of the reviewer's policy to the requester.  Teams should still verify the caller, path, operation, and change record before authorizing.

### Factors, groups, and thresholds

A control group factor can require a number of approvals from members of specified Vault identity groups. Configure identity groups deliberately. If a person belongs to multiple listed groups, an authorization may satisfy more than one factor, as the documentation describes. Do not assume that two factor blocks always mean two different people. Model membership and the intended separation of duties together.

A factor can limit which ACL capabilities trigger it with `controlled_capabilities`. Without that field, the factor applies to all operations on the policy path. The controlled capabilities must be a subset of the capabilities granted by the policy stanza. For example, an ACL cannot grant only `read` and then define `list` as a controlled capability. The base ACL and the approval requirement form a combined decision. The control group does not create a capability the token never had.

### Request lifecycle and time limits

The request path, caller's token, policy, control group factors, and authorizer identity determine the outcome. A request can be pending until required approvals arrive or its configured time window ends. In a pending state, the requester must preserve the response wrapping token safely. It is a bearer credential for that response, so avoid writing it to a shared ticket or general log. The accessor is useful for approval operations because it refers to the request without exposing the wrapped response itself.

A control group policy can define a time to live for the pending workflow. The value should fit the organization's review process. An extremely short window can make legitimate approvals fail during a handoff. A long window can leave sensitive requests pending beyond the change window. Make expiration part of the runbook and document how to identify abandoned requests.

### Separate routine and sensitive operations

A single path can expose routine reads while requiring approval for writes, or it can require approval for every capability. This is accomplished by setting `controlled_capabilities` on the factor. The policy's `capabilities` list remains the maximum set allowed to the caller. This gives an operator a direct read path for low-risk data while forcing a controlled write path for a sensitive operation.

Be careful when policy stanzas overlap. Vault evaluates matching policy paths, and an additional broad stanza can change the effective permission. Keep the controlled path narrow, test each intended operation with representative tokens, and inspect the effective policies attached to those tokens. A change to identity group membership can also change who is eligible to approve, even when the policy text stays the same.

### Authorization evidence and operational ownership

Requester and authorizer need separate responsibilities. An approver should understand what the request will do, not merely click an approval prompt. Record the request context, ticket, path, capability, requester identity, approver identity, and final result in the organization's change system. Vault audit devices remain important for request and authorization evidence. Do not assume a control group replaces audit logging, policy review, or incident handling.

Assign a team to maintain group membership and another to review policy changes when the risk warrants it. Test the entire flow in a nonproduction namespace or environment before enabling it for a live signing key. Validate the pending state, a successful approval, an insufficient approval, an ineligible authorizer, and expiration. Include the rewrap or unwrap actions in the runbook so operators do not mistake a pending response for a completed read.

### Choose the narrowest control boundary

Use a dedicated path for the sensitive object when possible. A broad path such as `secret/*` can create approval steps for unrelated applications and make reviewers habituated to prompts. Conversely, a path that is too narrow may omit a sibling credential that has the same risk. Map the data classification and the application operation to the policy path before writing the stanza.

Prefer identity groups over hard-coded user assumptions. Group membership then becomes an auditable administrative control and policy rules stay stable as staff change. Use distinct groups for distinct approval roles when independent people must participate. Review inherited identity and group relationships in the environment. If the same identity can satisfy multiple thresholds, the implementation may not enforce the human separation intended by the policy author.

## How it works in practice

A bank's signing service can read the key. A separate operations group must approve key reads during a release. The stanza below grants the read capability and requires one group member to approve it. The mount and path are examples; verify the actual KV mount and secret path before deployment.

```hcl
path "kv/data/payments/signing-key" {
  capabilities = ["read"]
  control_group = {
    ttl = "2h"
    factor "release-approver" {
      identity {
        group_names = ["payments-approvers"]
        approvals = 1
      }
    }
  }
}
```

First validate the policy syntax and mount path in a test environment, then write and attach it through the team's normal policy deployment process. Confirm that the requester can read an ordinary configuration path without approval and that the signing-key read instead produces a wrapping response. Give the authorizer the request accessor through the approved channel. After an eligible group member authorizes, the requester unwraps the response and confirms the expected secret version. Test an identity outside the group and verify that it cannot satisfy the factor.

For a policy that permits routine reads and controlled writes, the ACL could grant both capabilities and scope the factor to writes. A read then stays direct while a write invokes authorization. Keep such a policy separate from the key example if the data's classification requires every read to be reviewed. Document the exact behavior in the service runbook so application owners know whether a returned wrapping token is a successful response or a pending step.

## Comparison

| Mechanism | Decision it makes | Appropriate use |
|---|---|---|
| ACL capability | Whether a token may perform an operation on a path | Baseline least privilege |
| Control group factor | Whether eligible identity group members approve a matching request | High-impact request requiring human authorization |
| Sentinel policy | Whether a policy rule evaluates true for a request or control group workflow | Additional Enterprise policy logic |
| Audit device | What Vault request and response activity is recorded | Investigation and accountability |

## Worked case: A control group request is waiting

A sensitive operation has passed the caller's ordinary policy check but remains pending. The response includes a wrapping token for authorization, and the configured control group requires two distinct authorized approvers. One approver has already authorized; the requester asks the on-call operator to retry the original operation repeatedly because the service window is closing. The evidence indicates a control-group authorization step is incomplete, not that the policy should be widened or the request should be replayed as a new action. Confirm the request's pending state and expiry, notify the designated second approver through the approved workflow, and preserve the original authorization context. Each approver should review the operation details before authorizing. If the request expires, follow the documented renewal or resubmission process rather than sharing the wrapping token or bypassing the threshold. Keep the requester, approvers, and operation identity auditable. This resolves the wait without weakening the independent approval requirement.

:::predict One of two required approvers has authorized a pending sensitive operation. What is the correct next action?
Have the designated second approver review and authorize the same pending request within its valid period. The threshold is incomplete, so repeated execution or policy expansion would not satisfy the required independent approval.
:::

:::warning Common pitfalls
- Treating approval as a substitute for the caller's ACL capability. The request still needs a permitted operation.
- Forgetting that an unset `controlled_capabilities` applies the factor to all operations on the path.
- Configuring a controlled capability that the ACL stanza does not grant. Keep both capability sets consistent.
- Assuming two factors necessarily require two unique people. Check identity group overlap and authorization semantics.
- Copying a response wrapping token into a broadly visible ticket. Share only the required accessor through an approved process.
- Testing only successful approval. Also exercise rejected, ineligible, and expired workflows.
:::

:::exam-lens Exam focus
- Explain why the initial response is wrapped while factors remain outstanding.
- Identify the role of the authorizer's identity group and approval threshold.
- Determine whether a factor applies to all operations or only its controlled capabilities.
- Preserve the ACL capability boundary when adding approval requirements.
:::

## Summary

- Control groups add identity-based authorization to a permitted Vault request.
- A pending request returns a limited duration response wrapping token.
- Authorizers satisfy configured factors, then the requester unwraps the response.
- Controlled capabilities narrow which operations trigger a factor.
- Test group membership, approval thresholds, expiration, and audit evidence.
