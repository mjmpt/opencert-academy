---
id: vault-l-2c
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-2c
lang: en
title: Interpret Vault policy capabilities
summary: Interpret Vault policy capabilities.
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
A finance reporting service can fetch a credential when it already knows the key name, but its startup process cannot discover the available connection entries. The application owner asks for “full read access” to fix the deployment. The access engineer must determine whether the client issues a `read` request, a `list` request, or both, and grant only the capabilities needed on the relevant routes.
:::

## What you need to know

### Capabilities describe permitted API operations

A capability is an operation category associated with a policy path. Vault commonly maps capabilities to HTTP methods: `read` to GET, `create` and `update` to POST or PUT, `patch` to PATCH, `delete` to DELETE, and `list` to LIST. The mapping is useful but not a strict translation of business intent. Consult the endpoint API documentation because Vault authorization follows the API operation, not the label an application gives its button.

`read` allows retrieval at a path. A database credentials endpoint may generate fresh credentials through a GET request, so its capability is still `read` even though the operation creates a database user as a side effect. This is a key distinction: capabilities follow the Vault endpoint contract. Do not assign `create` just because the business outcome is “create credentials.”

`list` permits enumeration at a path when the mounted backend supports listing. It differs from reading a known object. A client can have read on `secret/data/app/config` and still fail when it tries to enumerate `secret/metadata/app`. In KV v2, the list route usually concerns metadata; reading values uses the data route. Vault does not filter names returned by a list operation according to policies. Keep confidential information out of key names and grant enumeration only where the client needs it.

`create` and `update` are separate labels, but many Vault endpoints do not distinguish them. HashiCorp’s policy reference notes that most operations require both, while `update` often permits initial creation as well. If the API documents a meaningful difference, use that contract. For a generic write endpoint, do not assume one capability will cover both new and existing values. A safe test in a non-production mount can establish whether the specific route accepts the intended write.

`patch` permits a partial update through an API method that supports PATCH. It is not a general substitute for update. If the endpoint does not expose a patch operation, adding `patch` does not make the application’s POST succeed. `delete` permits removal at the route. That permission may create a difficult recovery incident, so separate it from ordinary read or write duties when deletion is not a normal part of the service workflow.

`sudo` applies to root-protected API paths. It supplements the ordinary capability needed for the action; it does not replace `read`, `delete`, or another required operation. A request to a protected endpoint may need `sudo` and the relevant action capability. Use endpoint documentation to identify the protected operation. A routine secret reader should not receive `sudo` merely because an administrator example includes it.

`deny` explicitly forbids access and takes precedence over other capabilities. Vault also denies by default when there is no matching grant. The difference is practical: default denial leaves the request without an allow rule, while an explicit deny can override an applicable allow. Because policy path specificity also matters, avoid building complex exception mazes. Keep the allowed region narrow and test the resulting access through the actual token.

Other capability names appear in Vault documentation, including `subscribe` for event subscription and `recover` for recovering data from a snapshot. Their presence does not mean every secrets engine supports those actions. The endpoint and backend determine whether a capability is meaningful. For the associate exam, recognize the common operations and understand that special or backend-specific actions require documentation checks.

### Effective capability inspection has a scope

Vault’s `vault token capabilities` command and the `/sys/capabilities-self` API can inspect effective permissions for a token and path. The self-capabilities endpoint derives results from policies on the token and policies available through its entity and group memberships. It reports the token used to make the call, so testing another identity requires that identity or an authorized mechanism representing it.

A capability lookup is not a complete application test. The API reference states that parameter-level constraints are not evaluated by the lookup, so an allowed capability does not guarantee every request payload will pass. The lookup also says nothing about whether the client sends the expected path or whether the secret engine can perform the operation. Combine it with a safe request and endpoint-specific evidence.

| Capability | Typical API mapping | Decision cue |
|---|---|---|
| `read` | GET | Retrieve known data or invoke a GET endpoint |
| `list` | LIST | Enumerate keys or child paths where supported |
| `create`, `update` | POST or PUT | Write data; endpoint may require both |
| `patch` | PATCH | Change only selected fields through a supported route |
| `delete` | DELETE | Remove data or configuration |
| `sudo` | No single verb | Access a root-protected endpoint plus its operation capability |
| `deny` | No single verb | Explicitly block a matching request |

## How it works in practice

The reporting service reads a known Vault KV v2 value, then lists the metadata path during startup to discover configured regions. An initial capability inspection shows `read` on `reporting/data/connection/eu`, but `[deny]` on `reporting/metadata/connection`. The application’s request log, with token and values removed, confirms that the second request is LIST on the metadata endpoint.

The policy can express those separate needs:

```hcl
path "reporting/data/connection/eu" {
  capabilities = ["read"]
}

path "reporting/metadata/connection" {
  capabilities = ["list"]
}
```

This grant does not allow the reporting process to change stored credentials or delete any key. If the process needs to list descendants rather than one exact prefix, the reviewer must choose a path prefix matching that intended enumeration. The reviewer should also remember that Vault returns names without filtering individual children. The organization should use neutral key names and not encode account numbers or confidential customer data in them.

For an API action outside ordinary secret retrieval, inspect the endpoint’s method and required capability. The command-line interface can print a candidate policy requirement for supported commands through `-output-policy`. That output is a starting point for review, not a reason to grant every listed permission without checking the workload. For a protected system endpoint, determine whether `sudo` is required in addition to the operation capability.

The operator then checks the exact paths using the application’s token. The result is recorded in a table alongside the expected operation. The application performs one read and one list against synthetic values. It also attempts an out-of-scope write in a test environment, which must be denied. If the lookup reports a grant but the real request fails, inspect the method, request body constraints, engine behavior, and token identity. If the lookup denies the path, inspect attached policies and the path matcher before adding a new capability.

The acceptance evidence should show that the app can do its required work without silently gaining unrelated powers. A list result should be treated as potentially revealing key names. A delete test should never target production data. A parameter-restricted write should be validated with allowed and disallowed sample payloads because capability inspection alone does not evaluate those parameter rules.

| Test | Expected decision | What it demonstrates |
|---|---|---|
| Read the approved EU connection value | Allow | `read` is present on the data route |
| Enumerate the approved connection prefix | Allow | `list` is present on the metadata route |
| Update a credential from the report token | Deny | No write capability was added |
| Read the adjacent payroll route | Deny | Path scope remains bounded |

### Diagnostic follow-up

Capability inspection shows `read` on `reporting/data/connection/eu` and `deny` on `reporting/metadata/connection`. A redacted request log confirms startup sends LIST to the metadata route. The failure is not a missing read grant. Confirm that listing names is a documented application need, then grant `list` only on the approved metadata prefix. Test the actual request with synthetic values and verify an adjacent payroll path and a write remain denied. Remember that listing exposes key names even when values stay protected. Do not copy secret values or bearer tokens into diagnostics while gathering this evidence.

:::predict Read capability exists on the data path, but the redacted request log shows LIST to metadata and capability is denied there. What is the narrow correction and what negative checks matter?
Confirm that enumeration is required, then grant `list` only to the intended metadata prefix. Test the real list against synthetic data and verify an adjacent path and write remain denied. Data read capability does not imply metadata list permission.
:::

:::warning Common pitfalls
- **Equating a business action with its capability name.** Check the Vault endpoint’s HTTP method and policy requirements.
- **Treating `read` as permission to enumerate.** Test the separate LIST request and KV v2 metadata route.
- **Assuming `create` and `update` always divide new and existing values.** Many Vault operations require both or allow creation through update.
- **Adding `sudo` as a universal administrator switch.** It is for root-protected paths and commonly accompanies another capability.
- **Using capability inspection as proof that a payload will work.** Parameter constraints and backend behavior need separate request tests.
- **Granting delete because a broad example contains it.** Include deletion only when the workload has a documented removal task.
:::

:::exam-lens Exam focus
- Map a Vault API operation to the corresponding capability while allowing for non-identical business semantics.
- Separate reading known data from listing names or child paths.
- Explain when `sudo` supplements an operation and why `deny` overrides grants.
- Choose minimum capabilities for a workload’s documented request sequence.
- State what token capability inspection proves and what it does not validate.
:::

## Summary

- Capabilities authorize Vault API operations on matching paths.
- HTTP methods are useful clues, but endpoint documentation determines the required policy.
- `read` and `list` serve different client requests and may use different KV v2 routes.
- `sudo` supplements access to root-protected paths; `deny` blocks matching grants.
- Capability lookup reflects the supplied token but does not validate parameter constraints.
- Verify required operations and forbidden operations with safe test data.
