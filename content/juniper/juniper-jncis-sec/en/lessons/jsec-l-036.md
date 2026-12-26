---
id: jsec-l-036
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ssl-2
lang: en
title: Choose client or server protection for an SSL proxy
summary: Compare forward and reverse proxy direction, certificate use, policy placement, and expected session behavior.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/application-identification/topics/topic-map/security-ssl-proxy.html
  title: SSL Proxy
  checked: '2026-12-13'
  expect:
  - client protection (forward proxy) and server protection (reverse proxy) are supported
  - Proxying outbound session, that is, locally initiated SSL session to the Internet
  - Proxying inbound session, that is, externally initiated SSL sessions from the Internet to the local server
- url: https://www.juniper.net/documentation/us/en/software/junos/application-identification/topics/topic-map/security-ssl-proxy-forward-reverse-proxy.html
  title: Configuring SSL Proxy
  checked: '2026-12-13'
  expect:
  - set security policies from-zone untrust to-zone trust policy 1 then permit application-services ssl-proxy server-protection-profile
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
A healthcare provider has two separate inspection requests. The workstation team wants outbound web sessions inspected for malware, while the application team needs inbound TLS termination before traffic reaches a legacy scheduling server. Both requests mention SSL proxy, but the traffic direction, certificate role, and policy placement differ.
:::

## What you need to know

### Client protection is forward proxy

Client-protection SSL proxy handles a locally initiated session from an internal client to an outside server. The SRX terminates the client-side TLS session and initiates another toward the destination. It presents a generated certificate for the requested destination, signed by the proxy root CA, so the managed client must trust that CA. The actual destination presents its own certificate to the SRX on the second connection.

This mode is useful when an organization authorizes inspection of outbound encrypted traffic. Decrypted traffic can be made available to applicable security services such as IDP or application identification. The proxy profile is not a universal decrypt switch for every flow: Juniper documents that a related SSL security feature must be active for the session, otherwise the proxy can bypass it. Therefore, a policy review must include both the SSL proxy attachment and the services expected to consume decrypted traffic.

Outbound policy direction follows the client’s trust-zone to the external server’s zone. The decision to inspect should consider user notice, approved scope, privacy requirements, compatibility, and the operational owner of the root CA. Use selective scope where the architecture calls for exceptions or exclusions. Do not widen a pilot policy just because a single destination has a certificate issue.

### Server protection is reverse proxy

Server-protection SSL proxy handles an externally initiated session toward a local server. The SRX is placed between the external client and the protected service. It terminates TLS from the client and establishes a separate TLS connection to the server. In this direction, the SRX must present the protected service’s server certificate and associated private key to the external client. The SRX then acts as a TLS client toward the internal server.

This mode centralizes the client-facing TLS endpoint at the SRX while enabling inspection or other policy controls. The certificate must identify the public service name expected by external clients. The origin server’s certificate is separate and applies to the SRX-to-server leg. A forward-proxy root CA distributed to employee browsers is not a replacement for the service’s public certificate.

Policy direction reflects the connection’s initiation. For an inbound connection, the source zone is commonly untrust and the destination zone is the zone containing the protected server. Juniper’s configuration example attaches a `server-protection-profile` under a policy’s `permit application-services ssl-proxy` hierarchy. Confirm the zones, application match, service profile, and destination object against the actual topology before committing.

### Direction predicts certificate ownership

A useful first question is who initiated the TLS session and whom the SRX represents at each endpoint. In forward proxy, the client initiated toward a third-party site, and the SRX generates a site-named certificate signed by the organization’s proxy CA. In reverse proxy, the outside client initiated toward an organization service, and the SRX presents that service’s certificate. The destination server’s identity remains subject to validation on the SRX’s server-facing connection.

Both modes split the original end-to-end TLS relationship into two independent TLS sessions. This means compatibility and troubleshooting must examine both legs. A successful client-to-SRX handshake does not prove that the SRX can negotiate with the server. Conversely, an SRX-to-server handshake can succeed while the client rejects the certificate presented by the SRX. Logs and packet observations should identify which leg failed before changing trust or protocol settings.

| Decision | Client protection, forward proxy | Server protection, reverse proxy |
|---|---|---|
| Initiator | Internal client | External client |
| Protected connection | Outbound access to an external server | Inbound access to a local service |
| Client-facing identity | Generated destination certificate signed by proxy root CA | Protected service certificate loaded for the service |
| Typical policy direction | Trust or user zone toward untrust | Untrust toward the server zone |
| Main trust planning | Distribute proxy CA to managed clients | Maintain service certificate and its private key on SRX |

### Operational constraints apply to both

The SRX acts as a server on one leg and a client on the other, so certificate checks, protocol support, and application compatibility matter on both sides. Juniper documents TLS 1.2 and TLS 1.3 support and notes that older versions are deprecated in recent releases. Confirm platform behavior rather than assuming every protocol or cipher combination works. A server requiring client-certificate authentication is a concern: Juniper states that SSL proxy does not support client authentication, and sessions requiring it are dropped.

Inspection changes the trust and privacy boundary. An enterprise proxy root CA can issue certificates for multiple destinations to managed endpoints. The root key needs strong custody, and policy scope should match the intended traffic. In reverse proxy, the SRX holds the private key for the public service certificate. Treat these as distinct key-management responsibilities.

## How it works in practice

For the provider’s outbound workstation request, map the flow from the internal endpoint zone to the Internet zone. Confirm the proxy root CA is deployed to the managed test endpoint and that its private key is loaded and referenced by the intended profile. Attach the client-protection profile to the matching outbound security policy. Ensure the policy enables a relevant inspection service and test a permitted web destination. The browser should display the destination name with the configured enterprise proxy CA as issuer. Confirm that the SRX validated the actual web server’s certificate on its separate connection.

For the inbound scheduling application request, map the external client’s flow to the server zone. Load the service certificate and private key on the SRX, then reference the server-protection profile from the inbound policy. A simplified policy hierarchy follows the Juniper documented form:

```text
set security policies from-zone untrust to-zone trust policy scheduling then permit application-services ssl-proxy server-protection-profile
```

The actual configuration must also include the appropriate match conditions and permit action for the deployment. Validate that the profile selects the correct service certificate and that the certificate covers the DNS name external clients use. Test from an external client. Check the certificate presented by the SRX, then separately verify connectivity from the SRX to the internal server. Do not conclude that the second TLS leg is healthy solely from a successful public-side handshake.

During troubleshooting, label the endpoints and legs explicitly. For forward proxy, ask whether the client trusts the generated issuer and whether the SRX accepts the external server certificate. For reverse proxy, ask whether the SRX presents the expected service certificate and whether the server-facing session succeeds. Use policy counters, SSL proxy logs, and a controlled capture where permitted. Avoid turning off validation as a first response; that can turn a diagnosable certificate problem into unverified server access.

Before production rollout, stage one test policy and document its source and destination zones, proxy profile, service certificate or root CA, inspection service, and rollback path. For outbound inspection, coordinate client trust deployment before enabling broad coverage. For inbound termination, coordinate certificate renewal with the application owner and confirm that the SRX can reload the replacement key material without disrupting the service. In both cases, maintain a test that checks both TLS legs after upgrades or certificate changes.

:::predict An application owner reports that an inbound HTTPS service fails after reverse proxy inspection was enabled. The SRX has the server certificate configured, but the policy's destination is an unrelated test host. What evidence decides whether to alter the profile or policy scope?
Confirm the live session's source, destination, zone pair, and application against the intended service, then verify which security policy matched and whether SSL proxy is enabled there. Reverse proxy uses the local server certificate, so its presence alone does not prove that the correct traffic is selected. If the session misses the intended policy, correct scope through change control before replacing certificate material. If the policy matches, inspect certificate validity and proxy diagnostics. Keeping those hypotheses separate avoids changing a working certificate to repair a targeting error, or attaching inspection to a broader rule than approved.
:::

:::warning Common pitfalls
- **Choosing a mode from the word “SSL” alone.** Determine whether the client is going outbound or an external client is reaching a local service.
- **Using the proxy root CA for an inbound public service.** Reverse proxy presents the protected service certificate to external clients.
- **Forgetting client trust in forward proxy.** The generated destination certificate is trusted only if the endpoint recognizes its issuer.
- **Treating one successful handshake as proof of end-to-end health.** The proxy creates two sessions, and either leg can fail independently.
- **Attaching a profile without an active consumer service.** Check the Juniper documented conditions under which proxy inspection is actually used.
- **Ignoring client-certificate authentication requirements.** SSL proxy does not support client authentication, and mandatory client-certificate sessions are dropped.
:::

:::exam-lens Exam focus
- Classify a flow as client protection or server protection from its initiator and direction.
- Select the correct certificate role for the client-facing side of each mode.
- Read policy zones in relation to session direction and identify where the profile belongs.
- Explain why the SRX has two TLS sessions and why each leg requires independent validation.
- Recognize client-authentication and protocol compatibility as potential session constraints.
:::

## Summary

- Forward proxy inspects outbound sessions initiated by internal clients.
- Reverse proxy handles inbound sessions initiated by external clients toward local servers.
- Forward proxy presents a generated destination certificate signed by the enterprise proxy CA.
- Reverse proxy presents the protected service certificate to the outside client.
- Troubleshoot the client-facing and server-facing TLS legs separately.
