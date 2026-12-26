---
id: vault-l-1a
exam: vault-associate
exam_version: "Vault Associate 003; Vault 1.19"
objective_ids: [vault-1a]
lang: en
title: "Authentication methods establish a trusted client"
summary: "Auth methods validate a presented identity and issue a Vault token."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/vault/docs/auth
    title: Auth Methods (HashiCorp Vault)
    checked: 2026-12-12
    expect:
      - Auth methods can be enabled/disabled using the CLI or the API.
  - url: https://developer.hashicorp.com/vault/docs/auth/approle
    title: AppRole authentication
    checked: 2026-12-12
    expect:
      - The default endpoint is auth/approle/login . If this auth method was enabled at a different path

review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A regional operations team has employees, a Kubernetes workload, and an automation runner. Each was given a long-lived Vault token by hand. During a review, the team must explain what happens at login and what a later policy denial means. The answer determines whether to repair identity validation or authorization.
:::

## What you need to know

### Authentication is a credential exchange

An auth method is a Vault component that accepts a kind of credential and validates it using a configured trust source. A client sends evidence to a login endpoint. The method checks that evidence, then Vault issues a token if authentication succeeds. That token is presented on later requests. Vault evaluates its policies against the requested path and operation.

This sequence has separate failure points. A rejected login points toward credential format, trust configuration, issuer availability, or role constraints. A successful login followed by a denied read points toward token policies, the path, or the operation. Changing policy to address a failed login is the wrong layer. Reissuing credentials will not repair an authorization rule that omits the requested capability.

Authentication therefore establishes a request identity, while authorization decides what that identity can do. The token links the steps. It can carry policy names and identity context, but it does not make every later operation permissible. A support ticket should record the method mount, whether login succeeded, the relevant token context, and the denied path. It must not include the raw credential or token.

### Mounts route requests

Auth methods are enabled at mount paths. Vault's token auth method is enabled by default. Other methods are enabled when the deployment needs them. A client addresses a method through its mount, so two mounts of the same method can support separate integrations and configuration. The mount is a routing name. It does not confer access to a secrets path.

This is easy to confuse because secrets engines also have mount paths. Their jobs differ. An auth mount receives login requests and produces a token. A secrets engine mount handles operations such as reading a key-value secret or asking a database engine for credentials. A caller may authenticate against one path and later request data from another. The token policy must permit that later operation.

A useful request trace is: credential sent to `auth/<mount>/login`, method validates it, Vault returns a token, client sends that token to a secrets endpoint, and policy evaluation allows or denies the operation. The first path is about login. The second is about requested data or service. Keep both in diagrams and incident notes.

### Methods trust different evidence

A directory-backed method can validate a user against an enterprise directory. OIDC can connect interactive sign-in to an identity provider. AppRole uses a RoleID and may require a SecretID, so it is often used for applications that need an explicit bootstrap credential. JWT login validates a signed token against configured expectations. Cloud and Kubernetes methods can use identity evidence issued by those platforms.

No method removes trust decisions. It locates them. With LDAP, the directory and Vault configuration matter. With OIDC or JWT, the issuer and claims matter. With AppRole, role settings and SecretID delivery matter. A design review should name the authority that can create or revoke the presented evidence, not just the Vault method name.

### Compare the authentication boundary

| Component | Input | Result | Review question |
|---|---|---|---|
| Auth method | Credential or identity evidence | Vault token | Which authority validates this caller? |
| Token policy | Token plus path and operation | Allow or deny decision | Does this token have the required capability? |
| Secrets engine | Authorized request | Secret or service operation | Is this the intended resource endpoint? |

An operator diagnosing an outage can use this separation as a decision tree. If login fails, inspect the method-specific evidence and configuration. If login works but the operation fails, inspect the token's policies and the exact path. If access succeeds against an unexpected endpoint, verify mount routing and the client configuration. Each branch calls for different owners and different evidence.

### Token auth has a distinct use

Token auth accepts an existing Vault token. It is not a general substitute for validating a user's or workload's primary identity. It is useful when a token has already been provisioned and its lifecycle is managed elsewhere in the workflow. The operator must still consider token scope, expiration, and revocation. A token copied into a scheduled job becomes a credential that the job owner must protect.

Root tokens are also tokens, not a separate login method. Their broad authority makes them unsuitable as routine application credentials. An auth method should issue a token suited to the task. Least privilege belongs in the resulting token policy and method role settings, with each control reviewed for its own purpose.

## How it works in practice

A change ticket asks the team to replace a runner's manually copied token with AppRole. First, an administrator enables AppRole at a documented mount if it is not already enabled. The team creates a role named for the runner function and associates a narrow policy. The role configuration defines whether a SecretID is required and how login tokens are constrained. A separate process provisions the RoleID and SecretID to the runner through an approved secret-delivery mechanism.

The operator checks the mount and role before testing. Example commands show the sequence; placeholder variables represent protected values and must not be copied from a real environment into a ticket:

```text
vault auth list
vault write auth/approle/role/deploy token_policies="deploy-read"
vault read auth/approle/role/deploy/role-id
vault write auth/approle/login role_id="$ROLE_ID" secret_id="$SECRET_ID"
```

The login response contains a token. The runner presents that token in a separate request to the intended secrets path. The operator verifies the response without printing the token, then tests one allowed read and one request that should remain denied. The first test proves the intended access works. The second helps detect an accidental broad policy. If the login endpoint rejects the request, inspect the role and credential delivery. If login succeeds but the read is denied, inspect the policy path and capability instead.

The change record captures mount name, role name, policy name, intended runner identity, and the safe test result. It also names who rotates or revokes the SecretID and what event triggers that action. A reviewer can evaluate the design without receiving the secret itself.

### Diagnostic follow-up

The runner's login succeeds, and the token lookup shows the expected workload identity, but the read to `kv/data/build/config` returns 403. This evidence places the failure after authentication. Check the token's policy names and the policy's exact API path, including the mount and engine version. Compare the requested route with the saved policy rather than changing the auth role first. Then inspect effective capabilities as the representative workload identity and repeat a safe read in a non-production namespace. Keep the token out of command output, tickets, and logs. A successful login proves credential validation, not authorization to every secret path.

:::predict The runner logs in successfully with the expected identity, but its `kv/data/build/config` request returns 403. Which evidence separates an authentication defect from an authorization mismatch?
Check the successful login result and safe token identity metadata, then compare attached policy names, exact KV API path, and effective capability on that route. Repeat only a safe test read. Login validates the principal; policy evaluation decides access to the requested path.
:::

:::warning Common pitfalls
- Treating a successful login as proof of data access. Check the token's policy evaluation on the requested path.
- Editing policies to fix a rejected credential. Diagnose the method and its trust configuration first.
- Assuming a mount name grants permissions. It routes the login request and nothing more.
- Confusing auth mounts with secrets engine mounts. Identify whether the client is logging in or requesting a resource.
- Recording tokens in support tickets. Preserve useful metadata and redact credential values.
:::

:::exam-lens Exam focus
- Explain that an auth method validates credentials and obtains a Vault token.
- Trace the token from login to a later authorized request.
- Distinguish auth method configuration from policy evaluation.
- Recognize token auth as acceptance of an existing Vault token.
- Identify whether a failure belongs to authentication, routing, or authorization.
:::

## Summary

- Auth methods validate identity evidence and return Vault tokens.
- Later requests are evaluated using the token's policies and the requested path.
- Mount paths route methods and engines, but do not grant capabilities.
- Different methods trust different authorities and credential forms.
- Diagnose login failures separately from policy denials.
