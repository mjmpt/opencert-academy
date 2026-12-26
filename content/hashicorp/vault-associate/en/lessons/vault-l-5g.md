---
id: vault-l-5g
exam: vault-associate
exam_version: "Vault Associate 003; Vault 1.19"
objective_ids: [vault-5g]
lang: en
title: "Mounting a secrets engine deliberately"
summary: "Mounting a secrets engine deliberately: concepts, configuration, operational checks, and common access decisions."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/vault/docs/commands/secrets/enable
    title: Enable secrets engine command
    checked: '2026-12-12'
    expect:
    - vault secrets enable
    - -path=
  - url: https://developer.hashicorp.com/vault/api-docs/system/mounts
    title: Mounts API
    checked: '2026-12-12'
    expect:
    - /sys/mounts
    - type
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A SaaS operations team is adding a second Key/Value mount for a payroll integration. The default `secret/` mount already contains unrelated application configuration, and the access policy review requires a clear boundary. The operator must enable the engine at a documented path, verify the mount, and ensure the UI and API users see the same resulting configuration.
:::

## What you need to know

### A mount is a named route to a plugin

Vault routes requests by path. Enabling a secrets engine registers a mount at a path such as `secret/`, `transit/`, or `payroll-kv/`. The mount path is part of every subsequent request and policy path. A client reading `payroll-kv/data/benefits` reaches a different endpoint from `secret/data/benefits`, even if both mounts use KV v2.

The engine type and its mount path are related but distinct settings. The type selects the implementation, while the path gives that mounted instance its API namespace. Operators can mount multiple instances of an engine with different paths and configurations. This lets a team separate data or operational ownership without pretending that path naming alone grants security. Policies, namespaces, authentication, and administrative controls still determine who can use or configure each mount.

### Select the interface by the work and the caller

The CLI is useful for an operator at a terminal because it provides commands for enablement and readback. The HTTP API is appropriate for automation and makes the mount operation explicit as a request to the system mounts endpoint. The web UI provides a guided workflow for a human administrator. All three interfaces act on Vault's same server state, subject to the caller's token capabilities and namespace.

Do not infer that a UI button bypasses policy. If the token cannot create a mount, the UI operation should fail just as an API request does. Likewise, a successful command from a root or highly privileged token does not show that the intended operator role has correct permissions. Test using the least-privileged administrative identity that owns the change.

### Type, path, and options deserve separate review

A secrets engine may have configurable options and tuning properties. These are not interchangeable with data stored inside the engine. A mount's path, type, description, local behavior, and configuration belong to the system mount management API. Secret values belong to the engine-specific API below that mount. Keep those layers distinct in change records because the access policies and operational effects differ.

Mount paths are case-sensitive API components in practice, and clients must use the exact configured path. Choose stable names that describe ownership or workload. Renaming a mount is not the same as changing a display label. It changes request paths and policy references, and applications need coordinated updates. Before moving or disabling a mount, inventory clients, policies, automation, and any replication or namespace implications.

### Verify before exposing the new path

After enabling, inspect the mount list or read the specific mount configuration. Confirm the type, path, and options. Then test the intended operation with a narrow token. A mount can exist while an application still receives permission denied because the policy path is wrong. Conversely, a broad policy may allow access across mounts unintentionally. Validate both the server configuration and a representative client request.

Mounting an engine is an administrative action, not the creation of a secret. Enabling KV does not populate any data. Enabling Transit does not create a key. Enabling a database engine does not configure a database connection. Each engine has a separate setup workflow documented under its own API and documentation pages.

### Consider the consequences of disabling

Disabling a mount removes its route and the data stored under it. A disabled mount cannot serve normal reads or writes. Treat disablement as a data-impacting operation and confirm backups, ownership, retention requirements, and application dependencies before a planned change. In particular, do not use `vault secrets disable` as a casual way to hide a mount during testing. The command can delete the engine's stored data, depending on engine and storage behavior.

## How it works in practice

The operator records the requested path and engine type, enables the mount, and reads back the server's view. The CLI example uses a KV v2 mount at a dedicated path:

```sh
vault secrets enable -path=payroll-kv kv-v2
vault secrets list -detailed
vault read sys/mounts/payroll-kv
```

The first command creates a route named `payroll-kv/`. The list operation shows mounted engines and their types. Reading the system mount endpoint checks the particular configuration. If the request is automated, the equivalent operation is a write to `/v1/sys/mounts/payroll-kv` with a body selecting the engine type, for example `{"type":"kv","options":{"version":"2"}}`. The caller needs the appropriate system mount capabilities.

In the UI, an administrator opens the Secrets area, chooses the action to enable or create a secrets engine, selects the engine type, supplies the mount path, reviews options, and confirms. UI wording can change between Vault editions and versions, so the stable concepts are engine type, path, and configuration. The operator then returns to the mount listing and checks the new entry rather than relying solely on a success toast.

A deployment pipeline should encode the same desired type and path in its configuration management, then perform a readback. Avoid parallel manual and automated ownership of the same mount because one process may overwrite the other's settings. Store no Vault token in the pipeline definition; use the approved authentication method and a narrowly scoped token at runtime.

| Interface | Best fit | Verification step |
|---|---|---|
| CLI | Interactive operator workflow and shell automation | List mounts and read the mount endpoint |
| HTTP API | Repeatable integration and configuration management | Inspect the response and query `/sys/mounts` |
| Web UI | Guided human administration | Return to the mount list and inspect type and path |

### Diagnostic follow-up

The CLI reports success enabling `payroll-kv`, but the mount listing shows a different type or path than the deployment pipeline's desired configuration. Read back the exact system mount entry and compare type, options, and path with the reviewed change. Check for an existing mount or a second owner that could have changed the configuration. Do not write real payroll values until the mount and policy boundary are verified. Resolve ownership between manual and automated configuration, then test with a disposable value and least-privilege identity. Capture only mount metadata and test outcome in the ticket.

:::predict Enable reports success, but mount read-back shows a different type or path than intended. What should be checked before storing values?
Compare the exact `/sys/mounts` read-back, mount listing, desired type/options/path, and ownership of manual or automated configuration. Resolve the drift, then verify with a disposable value and least-privilege identity before storing real data.
:::

```oca-lab
{
  "id": "vault-l-5g-verify-a-new-mount-bef",
  "type": "branch",
  "title": "Verify a new mount before use",
  "prompt": "Reconcile the mount read-back with the approved desired state.",
  "trademark": "Illustrative Vault administration exercise based on HashiCorp Vault documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The enable command succeeds, but read-back shows the wrong type or path. What should be checked first?",
      "choices": [
        {
          "label": "Write payroll values and see which engine accepts them.",
          "verdict": "avoid",
          "outcome": "Real data should not be used to diagnose unverified mount configuration.",
          "explain": "Use mount metadata and a disposable test value."
        },
        {
          "label": "Compare mount listing and exact system mount read-back with approved path, type, and options.",
          "verdict": "best",
          "outcome": "The review uses server state as evidence rather than the success message.",
          "explain": "Check whether another owner or automation changed the mount.",
          "next": "second"
        },
        {
          "label": "Change policies to grant all paths access to the requested identity.",
          "verdict": "avoid",
          "outcome": "Authorization broadening cannot correct the wrong mount type or path.",
          "explain": "Resolve mount configuration first."
        }
      ]
    },
    "second": {
      "prompt": "The mount is corrected and read-back matches the approved spec. What confirms the boundary before real use?",
      "choices": [
        {
          "label": "Trust the UI success toast and skip read-back.",
          "verdict": "avoid",
          "outcome": "A transient message does not establish persisted mount state.",
          "explain": "Check the mount listing and system entry."
        },
        {
          "label": "Store a real payroll secret and print it for confirmation.",
          "verdict": "avoid",
          "outcome": "This exposes sensitive data and is unnecessary for mount verification.",
          "explain": "Use synthetic data and safe response evidence."
        },
        {
          "label": "Use a disposable value and least-privilege identity, verify the expected route and denied unrelated route, then retain mount metadata and outcome.",
          "verdict": "best",
          "outcome": "The test checks both intended behavior and scope.",
          "explain": "Do not store tokens or real values in the ticket."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Assuming enabling an engine also configures it. Follow the engine-specific setup after mount creation.
- Using a path in policy that differs from the mount's actual path. Read back the configured mount and test a narrow token.
- Treating a mount path as a cosmetic label. It is an API namespace used by clients and policies.
- Testing only with a root token. Verify with the role intended to own the administration task.
- Disabling a mount to hide it temporarily. Confirm the data and dependency impact first because disabling can remove stored engine data.
:::

:::exam-lens Exam focus
- Identify the difference between engine type and mount path.
- Recognize the CLI, UI, and API as interfaces to the same Vault system operation.
- Understand that token capabilities govern mount administration.
- Separate mounting an engine from configuring it or writing a secret.
:::

## Summary

- A mount registers an engine at a request path.
- The type selects the engine; the path names its API route.
- CLI, API, and UI operations use Vault authorization and server state.
- Verify the mount after creation and test the intended policy separately.
- Disabling a mount can affect or remove its stored data.