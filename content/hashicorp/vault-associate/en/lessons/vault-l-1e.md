---
id: vault-l-1e
exam: vault-associate
exam_version: "Vault Associate 003; Vault 1.19"
objective_ids: [vault-1e]
lang: en
title: "Authenticate through the CLI, API, and UI"
summary: "The login endpoint is specific to the mounted auth method."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/vault/docs/auth
    title: Auth Methods (HashiCorp Vault)
    checked: 2026-12-12
    expect:
      - Auth methods can be enabled/disabled using the CLI or the API.
  - url: https://developer.hashicorp.com/vault/api-docs/auth/token
    title: Token API (HashiCorp Vault)
    checked: 2026-12-12
    expect:
      - Creates a new token. Certain options are only available when called by a root token.

review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A release engineer can reach the Vault server but receives a denial when reading an application setting. The support ticket does not say whether login failed or whether an issued token lacks permission. The responder reproduces the flow using a browser, the CLI, and an HTTP client, while keeping credentials and token output out of the ticket.
:::

## What you need to know

### Authentication is a method-specific exchange

An auth method verifies evidence from a person or workload and returns a Vault token. The login route depends on the enabled method and its mount path. The default mount for a method often follows `auth/<type>`, but an administrator can choose another path or mount the same method more than once. Therefore, a client must use the configured mount rather than infer it from the method name.

The CLI command `vault login` can perform login for supported methods. With `-method`, it selects a method; `-path` identifies a custom mount. Method-specific options supply the required evidence. Vault CLI can cache a successful token locally for later commands, so the operator must understand the host account and token helper behavior. In shared terminals, a login can outlive the immediate command.

An API client posts to the login endpoint implemented by that method. A successful login response contains authentication data, including a client token. Subsequent requests present the token in `X-Vault-Token` or the supported bearer authorization header. A client should parse the login response, handle errors, and avoid logging the returned token. The method API documentation defines its request fields and response shape.

The UI presents configured login choices and submits the selected method's credentials through a browser flow. The visible choices can depend on server configuration and UI login settings. A browser session and a CLI session are different client experiences. They still rely on Vault authentication and authorization rules.

### Separate login from permission evaluation

Authentication answers whether Vault accepts the presented evidence. Authorization evaluates whether the resulting token may perform an operation on a path. A login response proves the method accepted credentials. It does not prove that `read` is allowed on a secret path. Conversely, a permission denial after a valid token does not by itself mean the password or identity provider failed.

Troubleshoot in sequence. Check the Vault address and namespace context, confirm the mount name, use the method's required fields, and determine whether login returned a token. Then issue a safe operation that represents the requested path and verb. A token lookup can help inspect metadata when permitted, but it does not replace checking the target operation. Do not copy tokens into shell transcripts or support records.

Some auth methods call an external service during authentication and token renewal. Disabling an auth mount logs out users authenticated through it, but a token may otherwise remain usable for its original grant period if the upstream identity changes. The response depends on the method and token lifecycle. During response planning, consider both future authentication and already-issued tokens.

### Compare the client surfaces

| Client | Login input | Token handling | Best diagnostic value |
|---|---|---|---|
| CLI | Method flag, optional custom path, method fields | May cache token locally | Shows a repeatable operator command and mount selection |
| HTTP API | Method-specific JSON sent to login route | Client must store and send token header | Exposes exact request path and response handling |
| UI | Selected configured method and interactive form | Browser maintains authenticated session | Reproduces the user's configured sign-in experience |

The interfaces do not grant different permissions merely because one is a browser. The token and identity context returned from the chosen method determine the later authorization evaluation. A team should test each surface only when it is part of the actual user workflow.

## How it works in practice

The application uses AppRole mounted at `auth/automation`. The support engineer first verifies that mount exists, then performs a CLI login in a controlled terminal. The SecretID comes from the approved secret delivery process, not a command copied into the issue.

```text
vault auth list
vault login -method=approle -path=automation role_id="$ROLE_ID"
vault token lookup
```

The CLI may prompt for the SecretID when it is not supplied as an argument. This avoids placing it in shell history. The responder notes whether login completed and checks safe token metadata. The next step is a deliberately bounded read. If the mount is KV version 2 at `secret/`, the data API request includes `data/` in its path.

```text
curl --silent --show-error \
  --header "X-Vault-Token: $VAULT_TOKEN" \
  "$VAULT_ADDR/v1/secret/data/release/config"
```

The API client should keep the token in a protected process environment or secret manager and suppress response headers that could expose it in logs. The endpoint and HTTP method should match the engine version and operation. A `403` after a successful login directs the investigation toward the policy attached to the token, the entity or group context, and the requested path. A login error directs it toward credential fields, auth mount, or method configuration.

For the browser reproduction, the engineer opens the Vault UI at the same address and namespace, selects the configured AppRole login option if exposed, and supplies the same approved test identity. The browser test is useful when UI-specific settings or mount visibility may differ. The engineer then attempts the same low-risk path and records only the result and safe error text.

### Worked diagnosis and result

The test account authenticates successfully in all three clients. The token lookup shows the expected workload identity, while the target API read returns a permission denial. The responder compares the token's policy names with the approved deployment design and finds that the policy covers `secret/data/build/config`, but the application requests `secret/data/release/config`. The policy owner corrects the scope through change control. Repeating the same request succeeds; an adjacent `secret/data/payroll/config` request remains denied. The final evidence identifies an authorization path mismatch, not a login defect.

### Diagnostic follow-up

The CLI login completes and token lookup shows the expected method, but a browser attempt reports that the AppRole mount is unavailable. The application API read also returns 403. Separate the client-surface issue from the authorization issue: verify the configured auth mount path and namespace used by the UI, then inspect the policy route for the CLI token. Confirm whether the browser offers the configured method rather than assuming UI visibility from CLI configuration. Do not place SecretIDs or bearer tokens in browser diagnostics or a support ticket. Repeat a low-risk request with a controlled identity and record only the mount, safe error, path, and outcome.

:::predict CLI login succeeds but the UI reports an unavailable AppRole mount, while the CLI's read returns 403. What should be diagnosed separately?
Check UI mount visibility, namespace, and configured login method separately from the CLI token's attached policy, exact request path, and effective capability. Keep credentials out of evidence. A UI mount issue and a post-login policy denial are different failures.
:::

:::warning Common pitfalls
- **Using a default auth path after the mount was renamed.** Check `vault auth list` or the server configuration for the actual mount.
- **Sending credentials to a secret read endpoint.** First call the login operation for the selected method.
- **Treating token issuance as proof of secret access.** Test the requested operation using the issued token.
- **Calling every 403 a bad credential.** A permission denial after login usually requires policy and path analysis.
- **Putting a SecretID or token directly in a shared command.** Use protected input and redact outputs from transcripts.
- **Assuming an upstream account disable revokes every issued token immediately.** Inspect the method and token lifecycle during offboarding.
:::

:::exam-lens Exam focus
- Trace method-specific credentials to a successful token response.
- Select CLI flags and mount path for a non-default auth mount.
- Explain how an API client presents a token on later requests.
- Compare browser login with CLI and API while preserving the same authorization model.
- Distinguish authentication errors from permission failures on a requested path.
:::

## Summary

- An auth method verifies credentials and returns a Vault token.
- The method mount determines the login path for CLI and API clients.
- CLI, API, and UI provide distinct ways to authenticate to Vault.
- A successful login does not establish access to a later secret operation.
- Protect cached tokens, request headers, and login material from logs.
