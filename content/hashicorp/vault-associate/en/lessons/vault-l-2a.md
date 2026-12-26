---
id: vault-l-2a
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-2a
lang: en
title: Policies provide deny-by-default access control
summary: Policies provide deny-by-default access control.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/policies
  title: Policies (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - Policies are deny by default
  - Policies are written in HCL or JSON
  - describe which paths in Vault a user or machine is allowed to access
- url: https://developer.hashicorp.com/vault/api-docs/system/policies
  title: ACL policies API (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - Create/update ACL policy
  - GET /sys/policies/acl
  - policy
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
A payroll integrator authenticates successfully, then receives permission denied when it tries to read a credential from Vault. The on-call engineer sees a valid login response and assumes the application has broad access. The security review must trace how policy documents become permissions on the token, and show why the denied request has no grant.
:::

## What you need to know

### A policy is a rule set attached by name

Vault policies define which operations a token may perform on API paths. An ACL policy consists of path stanzas and capabilities. The document is stored under a name, and a token receives policy names through token creation or an authentication method's mapping. Uploading a policy does not attach it to every authenticated user. This separation lets administrators keep authoring authority away from ordinary application identities.

Vault starts with denial. An empty policy grants nothing, and an authenticated token can still lack permission for every secret path. A path stanza grants a capability only where its matcher applies. If a token has no matching grant for its requested operation, Vault denies that request. This default makes omissions safer than accidental access, but it means debugging requires the exact API path and operation rather than a vague label such as “read the payroll secret.”

Policy evaluation is not the same as authentication. An auth method checks credential evidence and issues a token. The token can carry token policies, while identity entities and groups can contribute additional policies. Vault combines applicable policy data according to its path-priority rules. Therefore a policy file by itself is not a complete explanation of effective access. Review the token’s policies and its identity-derived grants, then inspect the path pattern that matches the request.

The capabilities describe Vault operations, not business roles. `read` permits retrieval on a path; it does not mean “payroll employee.” `update` and `create` relate to write requests, and Vault endpoints may need both depending on whether they distinguish new from existing data. `list` handles enumeration and is separate from reading a known item. `delete` allows removal. `sudo` is additionally needed on root-protected API paths, along with the ordinary operation capability. Choose rights from actual endpoint behavior.

Policies apply across Vault API paths. A path may be a secret engine request, a system configuration endpoint, or an authentication configuration route. A secret engine stores, transforms, or issues data; a policy determines which token operations are permitted there. An auth method validates credentials and returns a token; the policy rules then govern later API requests. Changing an ACL document cannot fix a disabled engine or an invalid login credential.

Named policies encourage reuse, but reuse has a cost. If three integrations all receive `billing-reader`, editing that policy changes the effective permission of all three. Before narrowing an existing document, inventory the tokens, roles, entities, and groups that can receive it. When consumers have different data boundaries or duties, separate policy names make ownership and impact clearer. Shared grants are appropriate only when the clients truly have the same access contract.

Policy rules can overlap. Vault applies path-specific matching rules, and `deny` always wins when it is present in the applicable result. Rules with identical paths from different policies can contribute a union of capabilities unless a deny applies. Avoid relying on textual order like a firewall configuration. Read the documented priority behavior, use explicit paths that communicate intent, and verify the outcome with a token that represents the target client.

An ACL policy is also distinct from Sentinel policies. The Vault policy concepts documentation describes ACL policies as path and capability rules. Sentinel supplies condition-based policy evaluation in supported Vault Enterprise offerings. For the associate objective, recognize ACL policy behavior and do not assume that a path stanza evaluates arbitrary business conditions such as request time or device posture.

### Evidence that closes an access review

A useful review record includes principal, authentication mount, effective policy names, API path, operation, and expected result. The record should not contain a token value or secret payload. Test a representative workload token, not a root token. Pair a permitted request with a nearby request that should remain outside scope. A successful capabilities query is useful evidence of path grants, but the endpoint documentation warns that parameter-level constraints are not evaluated by that lookup.

## How it works in practice

The payroll application reads a known credential from a KV v2 mount called `finance`. Its API operation is a GET to the versioned data endpoint. The team has already confirmed that its AppRole login succeeds and that the resulting token includes the policy named `payroll-runtime`. The first diagnostic step is to examine that policy document, not to issue the token broader privileges.

Suppose the intended permission is read access to a single application record. The team can express the contract as a path grant:

```hcl
path "finance/data/payroll/processor" {
  capabilities = ["read"]
}
```

This policy does not permit listing all keys, changing the record, or reading sibling application records. Those absences are deliberate. If the application later discovers a list endpoint, the team must identify the corresponding metadata path and decide whether enumeration is required. It should not add `list` to the data stanza merely because a UI presents both actions together.

For this incident, the request trace shows the app called `finance/data/payroll/processor`, but the policy contains `finance/data/payroll/processor/config`. The strings differ by a path segment. A precise policy correctly denies the request. The operator confirms the application’s expected API path from its client configuration, edits the reviewed policy file to the actual record path, and publishes it under the same name only after checking consumers. A second operator reads back the stored document.

The team then checks effective access as the workload token. A command-line check can query capabilities for a token and path; the equivalent self-capabilities API returns the capabilities of the token used for the call. The test should be performed by the application identity or an authorized diagnostic process representing it. The operator records the path and result without recording the token. A read of the processor record should be allowed, while a read of a sibling record should be denied.

The observed results provide two different forms of evidence. The policy read-back proves what document Vault stores. The client capability result proves what Vault calculates for that token on the tested path. A safe application request then confirms the service can use that grant. If a capabilities lookup disagrees with the document, inspect identity groups and every attached policy before modifying the ACL. If the lookup agrees but the API request still fails, inspect the endpoint’s required parameters and request method.

| Control layer | Question to answer | Evidence to collect |
|---|---|---|
| Authentication | Did Vault validate the intended principal? | Auth method and login result |
| Policy storage | Which rules exist under the named policy? | Read-back of the ACL document |
| Policy assignment | How did this token receive policy names? | Token and identity mapping metadata |
| Request authorization | Does a grant match this path and operation? | Effective capabilities and safe request result |

### Diagnostic follow-up

The payroll token includes `payroll-runtime`, and the saved policy read-back grants `read` on `finance/data/payroll/processor/config`. The application request is to `finance/data/payroll/processor`. Compare the complete route segment by segment and check effective capabilities for the exact requested path. Do not add a wildcard or broad mount grant because the policy is already narrowly denying a different path. If the application route is correct, update the reviewed policy to that exact record, read it back, and test the approved record plus a sibling denial with a representative token. Preserve the existing limit on list, write, and delete operations.

:::predict Policy read-back grants the exact `.../processor/config` path, but the app requests `.../processor` and receives denial. What should be changed and verified?
Compare the route segments and confirm the application’s intended endpoint. If `.../processor` is correct, revise only that policy path, read back the stored document, check effective capability for the exact route, and verify a sibling path remains denied.
:::

:::warning Common pitfalls
- **Treating a successful login as a permission grant.** Login proves the auth method accepted credentials; inspect the returned token’s policy context separately.
- **Assuming the policy name on one token is the complete grant set.** Identity groups can contribute further permissions, so enumerate the applicable policy sources.
- **Giving a workload a policy-management rule to fix a data read.** Separate administration of ACL documents from application access to secrets.
- **Using root credentials for the verification request.** Root authority masks missing grants and cannot demonstrate workload behavior.
- **Changing a shared policy before finding its consumers.** Map each token and identity that can receive the name, then stage the modification.
- **Treating the UI’s combined action as one API capability.** Inspect the client’s actual requests and authorize each operation individually.
:::

:::exam-lens Exam focus
- Explain how an ACL document is stored by name and then associated with token or identity policy context.
- Distinguish credential validation from the later path and capability decision.
- Predict denial when a request lacks a matching path grant or operation capability.
- Describe why inspecting only one policy may omit identity-derived permissions.
- Recognize the blast radius of editing a named policy used by multiple clients.
:::

## Summary

- ACL policy stanzas pair API path patterns with Vault capabilities.
- Authentication issues a token, while policy evaluation governs subsequent requests.
- Policy publication and policy assignment are separate administrative actions.
- Effective access can include token policies and identity or group policy grants.
- Verify policy text and workload permissions with separate evidence.
- Vault’s default denial makes missing grants fail closed.
