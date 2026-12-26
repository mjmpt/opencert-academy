---
id: ccnaauto-l-2.7
exam: ccna-auto
exam_version: "v1.1"
lang: en
objective_ids: [ccnaauto-2.7]
title: "Choose basic, token, or API key authentication"
summary: "A network automation job can read inventory but fails when it submits a change."
scenario: "A network automation job can read inventory but fails when it submits a change. The engineer must identify which credential scheme the API expects, send it in the right place, and protect it in a scheduled job."
sources:
  - url: https://developer.cisco.com/docs/catalyst-center/2-3-7-7/authentication/
    title: "Authentication, Cisco Catalyst Center API"
    checked: 2026-12-19
    expect: ["token-based authentication", "X-Auth-Token"]
  - url: https://developer.cisco.com/docs/thousandeyes/authentication/
    title: "Authentication, ThousandEyes API"
    checked: 2026-12-19
    expect: ["HTTP bearer authentication scheme", "Authorization"]
review: { expert: { by: "", date: "" }, second: { by: "", date: "" } }
origin: ai-draft
status: draft
---
:::brief Scenario
A scheduled change script calls a network controller to find devices, then calls a second service to read test results. The controller rejects the first request with 401. The second service accepts a token in the `Authorization` header, while the controller requires the script to obtain a short-lived token first. The engineer must read each API's authentication documentation and keep the two credential flows separate.
:::

:::predict The Catalyst Center token endpoint accepts Basic credentials and returns X-Auth-Token. A resource call using Authorization: Bearer with that value returns 401. What correction follows the documented flow?
Send the acquired token in the X-Auth-Token header for Catalyst Center resource requests, and keep the separate service bearer format confined to the API that documents it.
:::

## What you need to know
### Authentication identifies the caller
Authentication is the process by which a service checks a caller's identity. Authorization determines what that authenticated caller may do. An API may accept valid credentials but still reject an operation because the associated account or token lacks permission. Treat those outcomes differently during diagnosis. A 401 commonly means that authentication is absent or invalid. A 403 commonly means that the identity is known but the requested action is not permitted, although the exact behavior belongs to the API contract.

Never infer the authentication scheme from a product name, an SDK example, or a request that happened to work in a browser. Locate the scheme, token acquisition procedure, header or parameter name, credential lifetime, required permissions, and revocation procedure in the documentation for the exact API version and endpoint. Check whether a proxy, base URL, tenant, or controller version changes the authentication endpoint.

### Basic authentication sends a username and password
HTTP Basic authentication encodes a username and password as Base64 and places the result in an `Authorization` header. Encoding is not encryption. A captured Basic credential can be recovered, so send it only over correctly validated HTTPS and only to the intended host. Do not put credentials in a URL, source file, ticket, shell history, or debug log.

Some Cisco APIs use Basic authentication only to obtain a token. Catalyst Center documents a POST to its authentication endpoint with Basic credentials. The response provides an access token, which the client then sends in the `X-Auth-Token` header on later requests. This is a two-step flow: the initial credential authenticates the token request, and the token authenticates subsequent API operations. The returned token has a limited lifetime, so a long-running client must detect expiry and obtain a fresh one according to the product's documented behavior.

Do not send Basic credentials to every resource request just because the token endpoint uses Basic authentication. A request that has the wrong header can fail even when the username and password are correct. Conversely, do not send a controller token as a bearer token unless that API explicitly defines that scheme. Header names and formats are part of the API contract.

### Custom tokens and bearer tokens
A token is a credential issued by a service or administrator. It may represent a user, an application, a role, a tenant, or a constrained set of permissions. A bearer token grants access to whoever possesses it. The common bearer format is `Authorization: Bearer <token>`, but a Cisco API can define a different header such as `X-Auth-Token`. A custom token is not automatically interchangeable with an OAuth access token or with a token from another Cisco product.

Read how the token is created, which permissions it carries, how long it remains valid, whether it can be refreshed, and how to revoke it. An expired token can return 401. A token lacking a required permission may return 403. A clock problem or wrong API host can also make a seemingly current token unusable. Compare the issuer, audience or service, scope, host, and expiration when those details are documented. Do not decode a token and assume that undocumented fields are a supported interface.

The ThousandEyes API documentation describes bearer authentication with an API key or an OAuth bearer token in the `Authorization` header. Its guidance distinguishes organization-level API keys for production automation from user-associated OAuth tokens for testing and exploration. That is a product-specific choice, not a universal rule that every API key uses bearer syntax or every OAuth token is suitable for unattended jobs.

### API keys identify an integration
An API key is a credential that an API associates with an application, organization, or user context. The API documentation may require the key directly in a custom header, as a bearer value, or in another defined location. Follow the specific product instructions. Keys often live longer than session tokens, which makes scoping, storage, rotation, and revocation especially important.

Use the least privilege available. Separate development and production credentials. Prefer an organization-managed integration identity when the service supports it and the automation should not stop when one employee leaves. Remove unused keys and rotate them after suspected exposure or according to local policy. During rotation, create the replacement, update the protected runtime configuration, verify the integration, and revoke the old key. Avoid printing a key while diagnosing a failed request.

### Put credentials in the runtime environment safely
Keep secrets outside the repository. A local development script can read a credential from an environment variable that is populated by a secure shell or secret manager. A production runner should use its supported secret store or workload identity mechanism. Restrict who can read the stored value. Avoid command-line arguments when process listings or job logs could expose them. Redact authorization headers and token responses from logs.

The request should be assembled so that ordinary diagnostic output shows the method, host, path, status, and safe correlation identifiers while hiding credential values. Do not include an API key in a query string because URLs are commonly copied into access logs, browser history, monitoring systems, and support tickets. Use HTTPS with certificate validation. Disabling certificate verification may expose credentials to an intermediary and should not be used as a routine workaround.

| Scheme | Common request form | Key operational concern |
| --- | --- | --- |
| Basic | `Authorization: Basic ...` | Password is recoverable from the encoding; protect transport and account |
| Custom token | Product-defined header such as `X-Auth-Token` | Respect issuer, lifetime, header name, and permissions |
| Bearer token | `Authorization: Bearer ...` | Anyone holding the token can use its granted access |
| API key | Product-defined header or bearer value | Limit scope, secure storage, rotation, and revocation |

### Diagnose authentication failures in order
First confirm the API host, path, version, and TLS connection. Next compare the required scheme and header with the actual request. Check that the secret was loaded into the process and was not empty, truncated, quoted incorrectly, or copied with whitespace. Confirm whether a token is expired and whether it belongs to the correct controller or organization. Finally, check the account and operation permissions.

Do not retry a bad credential indefinitely. Repeated unauthorized requests can trigger lockout or source blocking in some services. Stop the job, correct the credential flow, and follow the vendor's recovery guidance. If a credential may have entered a log or Git history, treat it as exposed: revoke or rotate it, then assess where it was copied. Deleting the visible line from the latest revision does not remove a secret from prior Git commits.

## How it works in practice
For a controller that exchanges Basic credentials for a custom token, the client can isolate token acquisition from resource access:

```python
import os
import requests

base = os.environ["CATALYST_CENTER_URL"].rstrip("/")
session = requests.Session()
session.verify = True
auth = session.post(
    f"{base}/dna/system/api/v1/auth/token",
    auth=(os.environ["CC_USERNAME"], os.environ["CC_PASSWORD"]),
    timeout=20,
)
auth.raise_for_status()
token = auth.headers.get("X-Auth-Token")
if not token:
    raise RuntimeError("authentication response did not contain a token")
result = session.get(
    f"{base}/dna/intent/api/v1/network-device",
    headers={"X-Auth-Token": token},
    timeout=20,
)
result.raise_for_status()
```

The endpoint and response details must match the controller release being used. The sample intentionally does not print the password, token, or full response. A production client should also handle token expiry, safe retries for read operations, pagination, and structured API errors. For another service, change the authentication code only after checking that service's documented scheme.

:::warning Common pitfalls
- Treating Base64 as encryption or sending Basic credentials over an unverified connection.
- Assuming all Cisco products use the same token header or token lifetime.
- Confusing successful authentication with authorization to perform a change.
- Putting an API key in a URL or committing it to a configuration file.
- Logging request headers or token responses during troubleshooting.
- Retrying 401 responses repeatedly and triggering lockout controls.
- Reusing one broad credential for development, testing, and production.
:::

:::exam-lens Exam focus
- Identify the scheme and exact credential placement from API documentation.
- Explain why Basic authentication must be protected by HTTPS.
- Distinguish initial Basic authentication from a later custom token header.
- Recognize the bearer format and the need to protect token possession.
- Select safe storage, least privilege, rotation, and revocation practices.
- Separate an authentication failure from a permission failure.
:::

## Summary
- Authentication proves caller identity; authorization controls allowed actions.
- Basic authentication encodes credentials but does not encrypt them.
- A controller may exchange Basic credentials for a custom access token.
- Bearer syntax and API key placement depend on the product documentation.
- Store secrets outside source code, limit access, redact logs, and rotate exposed credentials.
