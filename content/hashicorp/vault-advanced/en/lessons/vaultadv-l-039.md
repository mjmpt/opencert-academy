---
id: vaultadv-l-039
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-8a
lang: en
title: Configure Vault Agent auto-auth and token sinks
summary: Select an authentication method and sink that fit the workload, protect token files, and understand
  renewal and wrapping behavior.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/agent-and-proxy/autoauth
  title: What is Auto-authentication?
  checked: '2026-12-13'
  expect:
  - Auto-auth consists of two parts
- url: https://developer.hashicorp.com/vault/docs/agent-and-proxy/autoauth/sinks/file
  title: 'Auto-auth sink: File'
  checked: '2026-12-13'
  expect:
  - The path to use to write the token file
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A payments service runs on a dedicated Linux host and must read database credentials from Vault after restart. The operations team currently copies a token into a deployment environment variable, where it can appear in diagnostics. They want Vault Agent to authenticate from the host identity and provide a narrowly accessible token file to the service.

## What you need to know

### Auto-auth joins a method to one or more sinks

Vault Agent auto-auth obtains a Vault token by using an authentication method configured for the workload environment. The method might use a platform identity or another supported credential source. A sink is the destination where Agent writes the token when its value changes. These are separate decisions: the method establishes identity, while the sink controls delivery to the local consumer. Do not select a method simply because its configuration is familiar. Match it to a credential that the host can prove and that can be rotated without embedding a long-lived secret in an image.

Agent retries failed authentication with exponential backoff. Successful authentication can be followed by token renewal, subject to the token and authentication method behavior. Revocation, expiry limits, or other invalidation can prevent renewal. Auto-auth does not support tokens with limited use counts because it does not track the remaining uses. In particular, an AppRole configuration used with auto-auth must use an unlimited `token_num_uses` value of zero. Treat this as a method compatibility constraint, not a general recommendation to make every token unlimited in every context.

### Sinks are credential boundaries

A file sink is straightforward for a local process, but the file becomes a credential. Set ownership and filesystem permissions outside Vault Agent as part of host provisioning, limit which service account can read it, and keep it out of logs, backups accessible to broad operators, and support bundles. A sink path should be stable and private to the workload. Avoid common shared temporary directories for durable token delivery. If a destination is mounted into a container, verify the host and container access controls together.

Multiple sinks can be configured, but each additional copy broadens exposure and complicates rotation. Before adding a second sink, identify a distinct consumer and its access boundary. A token written to two places has to be protected in both places. Applications should read the token from the intended file or use a local Agent integration instead of copying it into command-line arguments, where process inspection can reveal it.

### Renewal and response wrapping change the lifecycle

Auto-auth renews eligible tokens until Vault denies renewal. A response-wrapped token from the authentication method cannot be unwrapped and renewed by Agent, so the end client must handle it. Alternatively, a sink can response-wrap the token after it is fetched. Sink wrapping permits Agent to keep renewing and reauthenticate, but the wrapping creation path is `sys/wrapping/wrap`; it cannot provide the same method-origin validation signal. Select wrapping based on the receiving client's trust model and the required lifecycle.

A sink may also encrypt its output using supported Diffie-Hellman options. Encryption at rest in the output channel does not eliminate the need to protect the configuration and filesystem. Keep key material and any initial exchange parameters under the same least-privilege model as the token. Do not claim that a sink encryption option protects a token after a trusted consumer decrypts it.

### Namespace and mount selection are operationally significant

The auth method's mount path defaults to `auth/<method type>` when not specified. A namespace can be set for the method. Environment and command-line namespace settings have precedence rules, and the method namespace affects the client used for sink wrapping and templating. Make namespace selection explicit where the deployment uses Enterprise namespaces, then test against the intended mount. A valid login against the wrong namespace can still produce a token that cannot access the desired secrets.

### Choose identity and delivery together

A production design should document the host identity, auth method, role or equivalent server-side binding, policy scope, sink path, owner, mode, consumer, and rotation response. The policy should grant only the paths and operations the application needs. Agent does not repair an overly broad policy. Likewise, a restrictive policy does not make an exposed token file safe if unrelated users can read it.

## How it works in practice

For a Linux service using AppRole, provision the role ID and secret ID through a protected host mechanism, not in the container image or source repository. Use a file sink at a workload-specific path. Ensure the Vault policy attached to the role grants only the required secret read. Example Agent configuration:

```hcl
auto_auth {
  method {
    type = "approle"
    mount_path = "auth/approle"
    config = {
      role_id_file_path = "/etc/vault/payments-role-id"
      secret_id_file_path = "/run/credentials/payments-secret-id"
      token_num_uses = 0
    }
  }
  sink {
    type = "file"
    config = {
      path = "/run/payments/vault-token"
      mode = 0640
    }
  }
}
```

The exact file sink options and method options should be checked against the installed Agent version. Create `/run/payments` with the service group as owner before startup, and restrict the role ID and secret ID files to the Agent service account. Start Agent under its own service manager unit. Have the payments process read the token file only when it needs a Vault request. Do not print the token during health checks.

A deployment review should test four states. On a clean start, confirm Agent authenticates and creates the sink. On Vault unavailability, confirm the service handles the missing or stale credential without exposing it. After token renewal, confirm the sink receives the current value and the application can use it. After revocation, confirm the old token stops working and the recovery path obtains a fresh identity credential. Use Vault audit records and Agent logs for metadata and errors, never to copy token contents.

## Comparison

| Choice | Use when | Main operational concern |
|---|---|---|
| Platform identity auth method | The host or workload can present a verifiable cloud or orchestrator identity | Bind the server-side role to the correct identity claims |
| AppRole auto-auth | A controlled machine credential bootstrap is already in place | Protect and rotate the SecretID; do not bake it into an image |
| File sink | A local process needs a token file | File ownership, permissions, and stale-file handling |
| Method response wrapping | The client must validate the wrapped response origin | Agent cannot unwrap and renew that wrapped token |
| Sink response wrapping | Agent must retain renewal behavior while delivering a wrapped token | The wrapping path is generic and is not method-origin evidence |

## Common pitfalls

- Putting a SecretID or token in an image, environment dump, or repository. Deliver bootstrap credentials through a protected runtime mechanism.
- Allowing every local user to read the sink. Provision a private directory and a narrowly scoped group.
- Assuming auto-auth can manage a limited-use token. Use a compatible token configuration and check the method documentation.
- Treating method wrapping and sink wrapping as equivalent. Account for the different renewal and origin-validation behavior.
- Adding several sinks for convenience. Identify consumers and secure every copy before enabling one.
- Debugging a failed login by printing credentials. Inspect method status and sanitized Agent logs instead.

## Exam focus

- Separate the role of an auto-auth method from the role of a sink.
- Choose token delivery based on the workload's local access boundary.
- Predict how wrapping affects Agent renewal and what creation-path evidence is available.
- Recognize that limited-use tokens are unsupported by auto-auth tracking.
- Include namespace, mount, policy, and filesystem controls in a production configuration decision.

## Summary

- Auto-auth obtains a token through a method suited to the workload identity.
- A sink writes the token to a consumer location and creates a credential boundary.
- Renewal depends on token validity and wrapping configuration.
- Protect sink files and bootstrap credentials with least privilege.
- Verify namespace, auth mount, policy scope, and recovery behavior during deployment.
