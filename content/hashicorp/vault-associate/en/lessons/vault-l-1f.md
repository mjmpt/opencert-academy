---
id: vault-l-1f
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-1f
lang: en
title: Configure policies through the API, CLI, and UI
summary: Configure policies through the API, CLI, and UI.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/policies
  title: Policies (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - Policies are deny by default
  - Policies are written in HCL or JSON
  - describe which paths in Vault a user or machine is allowed to access
- url: https://developer.hashicorp.com/vault/docs/commands/policy
  title: policy command (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - Users can write, read, and list policies in Vault
  - vault policy write
  - vault policy list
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
A platform team is adding Kubernetes authentication for a new build namespace. The administrator must mount the method, configure how Vault validates service account tokens, and expose only the intended role to the workload. The change must be repeatable from the CLI or API and easy to inspect in the UI.
:::

## What you need to know

### A mount creates an authentication endpoint

An auth method is enabled at a mount path under `auth/`. The method type defines how Vault verifies evidence. The mount path identifies the configured instance clients use. Vault can run the same method at more than one path, which is useful when separate environments or trust configurations need independent settings. A custom mount changes the login URL and the CLI path parameter.

Mounting a method does not configure every trust detail. Kubernetes auth needs connectivity and validation settings for the Kubernetes API or a supported JWT validation arrangement, plus role mappings that constrain service accounts and namespaces. LDAP needs directory connection and user/group configuration. OIDC needs issuer, client, and claim mapping settings. Configuration fields are method-specific, so use that method's API documentation rather than transferring parameters from another backend.

Auth mounts have a lifecycle. Listing shows the enabled paths and types. Tuning can set mount-level options such as a human-readable description or token defaults where supported. Disabling a mount removes its configuration and logs out users authenticated through it. Re-enabling requires configuration again. Treat disablement as an access change with recovery steps, not as a harmless temporary toggle.

### Configure in CLI, API, or UI

The CLI `vault auth enable` command creates a mount. `-path` selects a non-default mount path. Method settings are then written to endpoints documented by that backend. Some methods provide a CLI command that writes those settings. The CLI `vault write` interface maps to the HTTP API and can be scripted for reviewed changes.

The system auth API manages mounts. Enabling a mount is an administrative operation against `/v1/sys/auth/<path>`. The JSON body identifies the auth type and may include mount options. Later configuration calls target the selected method's endpoints beneath its mount. A client must check status codes and preserve response details that are useful for diagnosis without logging credentials.

The UI exposes authentication methods and mount configuration to authorized operators. Menu labels can vary by Vault edition and version, and some method settings are more completely documented in the API. The UI is useful for interactive review, while CLI and API flows are useful for repeatable deployment. They modify the same Vault configuration. Do not assume a UI save creates a different kind of mount.

### Separate mount, method, role, and token

The mount is the configured instance and address prefix. The method is the authentication mechanism. A method-specific role or mapping specifies which presented identities qualify and what token properties they receive. The resulting token carries policies and lifecycle settings. Confusing these layers leads to common errors: a correct method can be mounted at a different path, or a valid login can return a token with insufficient policies.

Configuration should establish a narrow trust boundary. For Kubernetes, constrain accepted service account names and namespaces to the workload. For OIDC, validate issuer and relevant claims. For LDAP, restrict user and group lookup behavior to the intended directory. The precise fields differ by backend. Start from official method documentation and select only the settings required by the deployment.

### Compare the configuration interfaces

| Interface | Mount creation | Method configuration | Review strength |
|---|---|---|---|
| CLI | `vault auth enable` with optional custom path | Method-specific `vault write` commands | Commands can be reviewed and replayed |
| HTTP API | Write the system auth mount endpoint | Call the backend's documented configuration endpoints | Automation can validate status and returned data |
| UI | Choose an auth method and mount path in the operator interface | Fill the supported form fields | Makes the configured mount visible during interactive review |

## How it works in practice

The team will enable Kubernetes auth at `auth/build-k8s`. Before changing production, it confirms the intended Kubernetes API address, trust material, service account, namespace, and policy name with the platform owner. It then enables the mount and configures the backend using the exact fields required by the deployed Vault version.

```text
vault auth list
vault auth enable -path=build-k8s kubernetes
vault write auth/build-k8s/config \
    kubernetes_host="$KUBERNETES_HOST" \
    kubernetes_ca_cert=@/secure/path/cluster-ca.pem
```

This example shows the command shape, not every possible production setting. The operator must follow the Kubernetes auth documentation for the cluster's token review design and Vault version. Sensitive connection values should come from protected configuration, not a lesson, ticket, or shell history.

Next, an administrator creates a method role constrained to the build namespace and its service account, then assigns the least policy needed by the workload. Exact role fields should be checked against the method API reference. The team verifies the configured mount with `vault auth list` and reads back safe configuration fields where the API permits.

For API automation, the equivalent mount operation has this shape:

```text
PUT /v1/sys/auth/build-k8s
Content-Type: application/json
X-Vault-Token: <administrative-token>

{"type":"kubernetes","description":"Build cluster authentication"}
```

An automation client sends the request to the Vault address, checks for a successful response, and then configures the method-specific endpoint. It must not print the administrative token. The UI operator can confirm that `build-k8s` appears in the auth methods list and inspect the method settings. Before approval, the platform owner signs in through the intended service account and confirms the token receives only the expected policy.

### Evidence and outcome

The final change record includes the mount path, method type, role identifier, allowed namespace and service account, policy name, and a safe login test result. It omits the Kubernetes token, CA private material, and Vault administrative token. The test workload can log in at the custom mount and read its build configuration. A service account from another namespace fails the role constraints. That negative result checks the trust boundary rather than merely proving that the endpoint responds.

### Worked diagnostic: a configured mount with the wrong policy result

A reviewed Kubernetes role is configured beneath `auth/build-k8s`, and the workload's login request uses that mount. Authentication succeeds, but a subsequent read of `kv/data/build/config` returns 403. The role read-back names `build-config-read`; the policy read-back grants `read` on `kv/data/build/config`; the token's safe metadata shows only `default`. These observations point to different layers. The mount is reachable and the method role may be working, but the token did not receive the expected policy. Check the role's bound service account and namespace, the role's policy assignment, and the exact mount path used by the login. Then verify the policy name exists and read back its path rules. Do not solve the mismatch by granting a broad policy or changing unrelated auth mounts. After a reviewed correction, repeat the intended read and a neighboring-path denial with a representative test identity.

:::predict A login through `auth/build-k8s` succeeds, but safe token metadata lists only `default`; the role read-back says `build-config-read`. What should be checked before editing the policy document?
Trace the actual login mount and matched role, then compare that role's assigned policy names with the token metadata and confirm the named policy exists. The evidence indicates a role-to-token assignment mismatch, not yet a policy path defect. Verify the intended read and an out-of-scope denial after a narrow correction.
:::


```oca-lab
{
  "id": "vault-l-1f-trace-auth-policy-evidence",
  "type": "branch",
  "title": "Trace the auth role to its policy result",
  "prompt": "Use safe read-back evidence to find the narrow configuration layer that differs.",
  "trademark": "Illustrative Vault access administration exercise based on HashiCorp Vault documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Login at `auth/build-k8s` succeeds. The matched role read-back assigns `build-config-read`, but safe token metadata lists only `default`. What should be compared first?",
      "choices": [
        {"label": "Compare the matched role's policy assignment and the actual login mount with the token's safe policy metadata.", "verdict": "best", "outcome": "This locates the mismatch between role configuration and the issued token.", "explain": "A successful login does not prove that the expected policy was attached.", "next": "second"},
        {"label": "Replace the policy with a wildcard grant so the read can proceed.", "verdict": "avoid", "outcome": "A broad grant hides the assignment defect and expands access.", "explain": "Establish the failing layer before changing authorization scope."},
        {"label": "Disable and recreate the auth mount immediately.", "verdict": "avoid", "outcome": "Recreating the mount can disrupt clients and erase useful configuration evidence.", "explain": "Inspect the role and token result before considering a mount lifecycle change."}
      ]
    },
    "second": {
      "prompt": "The policy exists and grants only the required path. What validation closes the change?",
      "choices": [
        {"label": "Check only that the policy appears in the UI list.", "verdict": "avoid", "outcome": "A listed policy does not prove the workload received it or can use the intended path.", "explain": "Verify effective behavior with a representative identity."},
        {"label": "Test the intended read and a neighboring-path denial, then record the safe result and role path.", "verdict": "best", "outcome": "Both outcomes verify required access and the boundary around it.", "explain": "Keep tokens and secret values out of the evidence record."},
        {"label": "Add the policy directly to a long-lived operator token for the workload.", "verdict": "avoid", "outcome": "The workaround breaks the workload's intended authentication and policy lifecycle.", "explain": "Correct the method role mapping and validate a fresh workload login."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming the method's default path.** A custom mount must be reflected in client login URLs and CLI `-path` values.
- **Enabling a method without configuring its trust source.** Mount creation and backend setup are separate operations.
- **Copying settings from a different auth method.** Consult the selected backend's API reference for field names and behavior.
- **Leaving workload roles broad.** Restrict service account, namespace, issuer, or directory groups as the method supports.
- **Disabling a mount as a quick diagnostic.** Disablement removes configuration and logs out its authenticated users.
- **Treating a successful configuration write as a tested login.** Authenticate with the intended principal and check both allowed and denied outcomes.
:::

:::exam-lens Exam focus
- Explain how an auth method is mounted and addressed.
- Distinguish system mount configuration from method-specific configuration and role mapping.
- Choose CLI, API, or UI operations for enabling and configuring a backend.
- Recognize that custom mount paths affect later login requests.
- Verify both intended authentication and the returned token's access scope.
:::

## Summary

- Auth methods are mounted under `auth/` and can use custom paths.
- Enabling a mount and configuring the backend are separate steps.
- CLI, API, and UI operate on the same Vault auth configuration.
- Method-specific roles constrain accepted identities and token properties.
- Test a valid workload and a deliberately out-of-scope identity.
