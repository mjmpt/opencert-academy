---
id: ica-l-024
exam: istio-ica
exam_version: ICA curriculum released 2025-08-12
objective_ids:
- istio-ica-security-2
lang: en
title: Authenticate workloads with mTLS and JWT
summary: Choose peer authentication for workload connections and request authentication
  for JWTs, then use validated identity claims in authorization rules.
origin: ai-draft
sources:
- url: https://istio.io/latest/docs/concepts/security/
  title: Istio Security (Istio)
  checked: '2026-12-13'
  expect:
  - mutual TLS
- url: https://istio.io/latest/docs/tasks/security/authentication/authn-policy/
  title: Authentication Policy (Istio)
  checked: '2026-12-13'
  expect:
  - PeerAuthentication
  - RequestAuthentication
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
A healthcare platform has moved its appointment service into an Istio mesh. The internal service must accept encrypted connections only from mesh workloads, while a public API route also needs a signed access token from the identity provider. The operations team must configure both checks without mistaking encrypted transport for proof that a bearer token is valid.
:::

## What you need to know

### Peer identity and mutual TLS

Mutual TLS authenticates both ends of a connection and encrypts traffic between participating workloads. Istio provisions workload credentials and uses the workload identity when peers establish an mTLS connection. A `PeerAuthentication` resource sets how inbound connections to workloads are handled. Its `mtls` mode can be `STRICT`, `PERMISSIVE`, or `DISABLE`. `STRICT` requires mTLS. `PERMISSIVE` accepts both mTLS and plaintext, which helps during migration but does not enforce encryption for every caller. `DISABLE` turns off Istio mutual TLS for the selected scope.

Peer authentication can be configured at mesh, namespace, or workload scope. A workload specific policy can override a broader policy for selected pods. Port level settings refer to the workload port, not a service port that might map to a different target port. Confirm the pod labels and ports from the deployed workload before relying on the policy. A namespace default can establish a baseline while a narrow exception handles a legacy endpoint during migration.

The automatic mTLS behavior used for outbound connections helps clients choose mTLS when the destination supports it. That client behavior is not the same as an inbound enforcement policy. If the receiver must reject plaintext, configure an effective strict peer policy. Check the effective configuration and test an actual plaintext client where feasible. Encryption without an authorization policy also does not answer which workload may call an operation. Treat transport identity and permission as distinct controls.

### JWT request authentication

`RequestAuthentication` tells the proxy how to validate JSON Web Tokens from configured issuers. A JWT provider describes an issuer and the public key material or remote JWKS URI used to verify signatures. It can also specify where the token is expected, such as an authorization header. A valid token supplies request principal and claims that later policies can inspect.

A request authentication policy does not by itself require every request to present a token. Requests without a token can pass authentication without a JWT identity. Invalid tokens are rejected, but to require a valid identity for a protected endpoint, pair token validation with `AuthorizationPolicy` rules that match the validated principal or claims. This separation is intentional: authentication establishes trustworthy attributes; authorization decides which requests must carry them and what they can access.

Do not treat arbitrary request headers as validated claims. Match attributes produced by the configured JWT validation. Limit accepted issuers, use the correct audience when the policy supports it, and protect the JWKS endpoint. A valid signature alone does not establish that the token was intended for this API or that its subject has permission to perform an operation.

### Combining both controls

A single request can have a workload identity from mTLS and user or application identity from a JWT. These identify different actors. The mTLS principal describes the calling workload. The token describes a user or client represented by the signed claims. Authorization can use one or both, depending on the trust model. For example, an internal gateway workload might be trusted to reach the appointment API only when the end user token also carries an approved role.

When a request fails, diagnose each layer separately. A TLS handshake failure points toward peer authentication, certificates, or trust configuration. A request rejected for token validation points toward issuer, signature, key retrieval, token location, or token validity. A 403 after successful authentication often indicates authorization rules do not match the established principal, claim, method, or path. Logs and proxy configuration help distinguish those causes.

Avoid introducing permissive modes as an untracked permanent fix. During migration, measure which workloads still use plaintext, migrate them, and then move to strict enforcement. Keep a rollback plan scoped to the affected namespace or workload. For tokens, coordinate key rotation and issuer changes with the identity provider before rollout.

## How it works in practice

The appointment API uses pod label `app: appointments` in namespace `care`. The mesh already issues workload certificates. The team first requires mTLS inbound to that service. It then configures a JWT issuer for the public API. The example uses a documentation placeholder for the key server address, which must be replaced with the identity provider's actual JWKS endpoint.

```yaml
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: appointments-mtls
  namespace: care
spec:
  selector:
    matchLabels:
      app: appointments
  mtls:
    mode: STRICT
---
apiVersion: security.istio.io/v1
kind: RequestAuthentication
metadata:
  name: appointment-jwt
  namespace: care
spec:
  selector:
    matchLabels:
      app: appointments
  jwtRules:
  - issuer: "https://identity.example.org/"
    jwksUri: "https://identity.example.org/.well-known/jwks.json"
    fromHeaders:
    - name: Authorization
      prefix: "Bearer "
```

A separate allow policy requires the validated claim for the protected operation. The following illustrates a claim match and is not a substitute for confirming the exact claim schema issued by the identity provider:

```yaml
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: appointments-read
  namespace: care
spec:
  selector:
    matchLabels:
      app: appointments
  action: ALLOW
  rules:
  - from:
    - source:
        requestPrincipals: ["*"]
    to:
    - operation:
        methods: [GET]
        paths: ["/api/appointments/*"]
    when:
    - key: request.auth.claims[role]
      values: ["scheduler"]
```

Apply the resources first in a nonproduction namespace. Confirm the selected pods, inspect the generated proxy configuration, and send controlled requests with a valid token, an invalid signature, an absent token, and a token without the required role. The valid role request should reach the application. Invalid credentials should be rejected, and an absent token should fail authorization on the protected operation. Also test mTLS from an in-mesh workload. A plaintext probe should fail under strict mode unless an intentional port exception applies.

```sh
kubectl apply -f appointment-security.yaml
kubectl get peerauthentication,requestauthentication,authorizationpolicy -n care
istioctl analyze -n care
istioctl proxy-config listeners deploy/appointments -n care
```

Before production rollout, confirm that the token's issuer string exactly matches the configured value and that the JWKS endpoint is reachable from the proxy environment. Establish an operational owner for key rotation and certificate issues. Monitor expected failure codes and proxy logs during the change. Do not solve an authentication failure by adding a broad allow rule. That hides the layer that failed and can expose unrelated operations.

### Control comparison

| Resource or behavior | Establishes | Does not establish | Typical decision |
|---|---|---|---|
| PeerAuthentication | Inbound transport mode for workload connections | User token validity or operation permission | Require encrypted, mutually authenticated workload traffic |
| RequestAuthentication | Validated JWT attributes when a token is present | Requirement that every request contain a token | Validate accepted issuers and expose claims to policy |
| AuthorizationPolicy | Which matched requests are permitted | Cryptographic identity by itself | Require principal, claim, method, or path conditions |

:::warning Common pitfalls
- **Treating PERMISSIVE as enforcement.** It allows plaintext and mTLS during migration, so move to strict mode when clients are ready.
- **Assuming RequestAuthentication requires a token.** Pair it with authorization rules that require a validated request principal or claim.
- **Using JWT and workload identity interchangeably.** They represent different actors and trust sources.
- **Configuring a service port instead of the workload port.** Verify the destination pod port for any port level exception.
- **Debugging only the application.** TLS or JWT rejection can occur in the proxy before the request reaches the container.
:::

:::exam-lens Exam focus
- Choose PeerAuthentication for inbound workload mTLS mode.
- Choose RequestAuthentication to validate JWT issuers and tokens.
- Explain why authorization is needed to require JWT identity or restrict claims.
- Diagnose transport, token validation, and authorization failures as separate layers.
:::

:::predict The appointment service requires STRICT peer mTLS and RequestAuthentication validates issuer https://id.example.test. A request from a mesh workload completes a TLS handshake but receives 401. The proxy reports a peer identity, while the request has no Authorization bearer token. A second request with an invalid token also receives 401. Is the transport policy or JWT validation responsible, and what two checks separate them?
JWT validation is responsible for these HTTP 401 results. The peer identity proves the connection established with workload mTLS, but it does not supply or validate a bearer token. Check that the request carries a token and that its issuer, audience, signature, and expiration satisfy the configured RequestAuthentication expectations. Then test a valid token and a missing-token request separately. STRICT peer mTLS protects the workload connection; it cannot make an absent or invalid JWT acceptable.
:::

## Summary

- Strict peer authentication requires mTLS for selected inbound workload traffic.
- Permissive mode accepts plaintext and mTLS, useful during staged migration.
- RequestAuthentication validates configured JWTs and exposes trusted attributes.
- AuthorizationPolicy determines which authenticated requests may proceed.
- Workload identities and JWT identities describe different principals.
