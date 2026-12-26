---
id: jsec-l-037
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ssl-3
lang: en
title: Apply and verify SSL proxy on SRX policies
summary: Select forward or reverse proxy for the protected endpoint, attach a suitable profile to a narrowly matched
  policy, and verify sessions with configuration and operational evidence.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/application-identification/topics/topic-map/security-ssl-proxy-forward-reverse-proxy.html
  title: Configuring SSL Proxy
  checked: '2026-12-13'
  expect:
  - Applying an SSL Proxy Profile to a Security Policy
  - show services ssl
- url: https://www.juniper.net/documentation/us/en/software/junos/application-identification/topics/topic-map/security-ssl-proxy.html
  title: SSL Proxy
  checked: '2026-12-13'
  expect:
  - client protection (forward proxy)
  - server protection (reverse proxy)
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
A regional healthcare network needs inspection of staff web traffic after a malware alert. Its change ticket covers outbound HTTPS from a staff zone, but a separate application team also asks whether the same profile can protect a public web server. The firewall administrator must choose the correct proxy direction, avoid broad unintended decryption, and collect evidence that the policy is active.
:::

## What you need to know

### Choose the proxy direction by endpoint

SSL proxy makes the SRX an intermediary that terminates one encrypted connection and establishes another. In client protection, also called forward proxy, the SRX sits between an internal client and an external server. The session begins inside the network. The firewall can decrypt the client to server flow for selected security services, then establish the server-facing connection. This is the common design for inspecting employee web access.

In server protection, also called reverse proxy, an external client connects toward an internal server. The SRX terminates the client-side TLS connection and opens a separate connection to the protected server. The firewall needs the server certificate and corresponding private key in its certificate repository, and the proxy profile references that certificate. This allows security services to inspect traffic headed to the server. It is not interchangeable with forward proxy merely because both involve HTTPS.

The profile choice follows the certificate material. A forward proxy profile uses a root CA to issue certificates trusted by managed clients, together with the relevant trusted CA configuration. A reverse proxy profile identifies the local server certificate. The documented configuration table says a profile with neither `root-ca` nor `server-certificate` fails commit validation. Configuring both together in the same profile also fails. Multiple profiles can exist, but one policy uses only one of them. These checks make the profile type an explicit design decision.

### Policy scope controls which sessions are handled

The proxy profile alone does not select traffic. A security policy defines source zone, destination zone, addresses, and application match criteria. SSL proxy is enabled as an application service on the matching policy. Start with the narrow set in the change request, such as staff clients to approved outbound web traffic. Avoid attaching a decrypting service to a catch-all rule without determining what else that rule permits.

SSL proxy can provide application visibility and enable other inspection services on decrypted traffic. But a policy match does not guarantee every TLS session will be proxied. The feature overview lists protocol and handshake limitations, including unsupported client certificate authentication and dropped sessions where client certificate authentication is mandatory. It also notes that a related SSL security feature must be active for a session. Check platform and release support in Feature Explorer before relying on a feature in a production design.

Certificate validation is part of the security boundary. The forward proxy must present a certificate chain that managed clients trust. The SRX validates the remote server according to its trust settings. Juniper documents an option to ignore server authentication failures, but warns that this means websites are not authenticated. Treat that control as a diagnostic aid, not a steady-state repair for expired or untrusted certificates.

### Logs and counters answer different questions

Configuration inspection establishes what the device is meant to do. Session logs help explain individual decisions, such as a session being allowlisted, dropped, ignored, or allowed after an error. Operational statistics show aggregate proxy activity. Neither one alone proves that the intended traffic is being inspected correctly. Correlate timestamps, zones, addresses, policy name, and a controlled test session.

An allowlist intentionally bypasses inspection for selected destinations or URL categories. It can reduce processing or handle a documented exception, but it also creates an inspection gap. Record the business owner and review date for each exception. If a browser reports a certificate error, first compare the client trust chain, firewall profile, server certificate validation, policy match, and any allowlist entry. Do not solve an unexplained error by globally ignoring remote authentication failures.

| Design choice | Use it when | Key configuration evidence |
|---|---|---|
| Forward proxy | Protect internal clients connecting to outside servers | Root CA in profile, outbound policy, managed client trusts proxy CA |
| Reverse proxy | Protect an internal server from external clients | Server certificate and key loaded, inbound policy references profile |
| Allowlist exception | A specific destination must bypass proxy processing | Address or category is explicit, justified, and logged or reviewed |

## How it works in practice

The healthcare ticket requests outbound inspection for a dedicated staff subnet. The administrator first confirms that the trust and untrust zones and the intended policy already exist. In configuration mode, the administrator creates a forward profile and attaches it as an application service on that policy. The following illustrates the documented hierarchy; the CA profile must already be prepared for the environment.

```text
set services ssl proxy profile STAFF-FWD root-ca OCA-ROOT
set services ssl proxy profile STAFF-FWD trusted-ca all
set services ssl proxy profile STAFF-FWD protocol-version tls13
set security policies from-zone trust to-zone untrust policy staff-web match source-address STAFF-SUBNET
set security policies from-zone trust to-zone untrust policy staff-web match destination-address any
set security policies from-zone trust to-zone untrust policy staff-web match application junos-https
set security policies from-zone trust to-zone untrust policy staff-web then permit application-services ssl-proxy profile-name STAFF-FWD
commit check
commit
```

The exact command syntax for an application service can depend on the policy framework and Junos release. The administrator checks the device CLI reference and the matching configuration guide before applying the change. The example is not a substitute for confirming the configured policy hierarchy on the target SRX. The important control is that the proxy profile is tied to an explicit policy match, rather than applied as an unexamined device-wide behavior.

Before commit, review the candidate configuration and confirm that the forward profile has a root CA but no server certificate. Confirm the application match represents the ticket. Review the existing policy order and other services. If this environment uses unified policies, follow the unified policy workflow and its default-profile behavior instead of copying a traditional policy example blindly. After commit, generate one controlled HTTPS request from a test host in the matched subnet.

For troubleshooting, compare the effective policy and profile with operational data. Juniper documents `show services ssl` as a configuration check in its reverse proxy procedure and `show services ssl proxy statistics` for proxy statistics. SSL proxy logs can indicate whitelist, error, or dropped-session outcomes. A zero counter increase may indicate the test missed the policy, the session used an exception, or no SSL-related feature triggered proxy processing. It is evidence to investigate, not proof by itself that the appliance is defective.

```text
show services ssl
show services ssl proxy statistics
show security policies from-zone trust to-zone untrust policy staff-web
```

For the separate public application server, create a reverse profile using that server's certificate identifier and attach it only to the inbound policy. Do not reuse the forward profile. Verify the private key is present and that the certificate identity matches the hosted service. If the certificate lookup fails during handshake, the reverse proxy cannot continue that handshake. Test with the server owner during the approved window and confirm both client-facing and server-facing TLS behavior.

:::predict During a scheduled decryption pilot, a subset of partner sessions drops at handshake while ordinary staff browsing succeeds. Logs identify client certificate authentication on the partner connections. Should the team enable ignore-server-authentication-failures to restore them?
No. The documented SSL proxy limitation includes client certificate authentication, and ignoring server authentication failures addresses a different validation condition while weakening server identity checks. Preserve the narrow pilot boundary, confirm the affected sessions and feature support for the platform and release, and communicate the limitation to the application owner. If the service requires mutual client authentication, exclude that traffic through an approved policy design or use a supported path. Do not treat successful ordinary browsing as proof that the partner handshake should be proxyable.
:::

```oca-lab
{
  "id": "jsec037-proxy-handshake-review",
  "type": "branch",
  "title": "Triage partner TLS failures",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Partner sessions drop at handshake with client certificate authentication. Staff browsing works. Best interpretation?",
      "choices": [
        {
          "label": "Check the documented SSL proxy limitation and verify platform and release support.",
          "next": "disposition",
          "verdict": "best",
          "outcome": "evidence choice 1: Evidence isolates the decision.",
          "explain": "Different handshake requirements can explain why ordinary browsing succeeds while partner traffic fails."
        },
        {
          "label": "Assume the proxy CA is invalid because all TLS failures share a certificate cause.",
          "verdict": "avoid",
          "outcome": "evidence choice 2: The proposed shortcut lacks support.",
          "explain": "Client certificate authentication differs from client trust of a forward-proxy certificate."
        }
      ]
    },
    "disposition": {
      "prompt": "Mutual client authentication is mandatory. What is the safe disposition?",
      "choices": [
        {
          "label": "Ignore server authentication failures globally and include all partner traffic.",
          "verdict": "avoid",
          "outcome": "disposition choice 2: The alternative exceeds or ignores the evidence.",
          "explain": "That setting addresses server authentication and does not resolve client certificate handling."
        },
        {
          "label": "Keep the pilot narrow and use an approved supported policy path, documenting the limitation.",
          "verdict": "best",
          "outcome": "disposition choice 1: The next action is bounded and verifiable.",
          "explain": "A scoped reviewed path avoids weakening unrelated certificate validation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Selecting direction from the word “HTTPS.”** Determine which endpoint initiates the connection. Internal client to Internet is forward proxy; Internet client to internal server is reverse proxy.
- **Using a server certificate for outbound client protection.** Forward proxy needs the signing CA material and client trust arrangement. A server certificate profile represents a different proxy role.
- **Attaching a profile without checking policy scope.** Read the zones, addresses, application, ordering, and existing services before commit.
- **Ignoring certificate failures globally.** This removes remote server authentication. Correct the trust, certificate, or revocation issue instead.
- **Treating a successful commit as a successful inspection test.** Confirm the intended session with logs, statistics, and a known test endpoint.
- **Copying configuration across releases or policy frameworks.** Validate syntax, platform support, and unified-policy behavior for the target release.
:::

:::exam-lens Exam focus
- Identify whether client protection or server protection matches the traffic direction.
- Match `root-ca` and `server-certificate` choices to the intended proxy profile.
- Explain why SSL proxy must be attached to a security policy that selects the traffic.
- Use configuration, session logs, and statistics as complementary troubleshooting evidence.
:::

## Summary

- Forward proxy inspects outbound sessions initiated by internal clients.
- Reverse proxy protects an internal server from externally initiated sessions and uses its server certificate and private key.
- A profile must use the certificate material appropriate to its role, and one policy uses one proxy profile.
- Policy match criteria determine the traffic to which the application service applies.
- Logs and statistics help diagnose sessions, while a controlled test confirms the change outcome.
- Do not weaken server certificate authentication to hide an unexplained failure.
