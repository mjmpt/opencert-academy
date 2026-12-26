---
id: cissp-l-5.6
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-5.6]
lang: en
title: "Implement authentication systems"
summary: "How Kerberos, RADIUS, TACACS+, LDAP and the web federation protocols authenticate users and devices, what each protects, their weaknesses, and where each fits in an enterprise."
origin: ai-draft
sources:
  - url: https://datatracker.ietf.org/doc/html/rfc4120
    title: "RFC 4120, The Kerberos Network Authentication Service (V5) (IETF)"
    checked: 2026-11-25
    expect: ["kerberos"]
  - url: https://datatracker.ietf.org/doc/html/rfc2865
    title: "RFC 2865, Remote Authentication Dial In User Service (RADIUS) (IETF)"
    checked: 2026-11-25
    expect: ["radius"]
  - url: https://csrc.nist.gov/glossary/term/single_sign_on
    title: "Single sign-on (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["single sign-on"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A university's identity team maps its authentication systems before a security review. Students and staff sign in to Windows lab PCs and file servers. Thousands of laptops and phones join campus Wi-Fi every morning. Network engineers log in to 600 switches and routers. And everyone uses dozens of cloud applications. The reviewer asks why four different protocols are in use and whether each is configured safely. The identity lead needs to explain which system handles each job, how it works and where its weak points are.
:::

## What you need to know

### Kerberos

**Kerberos** (version 5, RFC 4120) provides authentication inside a trusted network domain, such as a Windows Active Directory domain. It uses symmetric cryptography and tickets, so passwords are not sent over the network.

Components:

- **Key distribution center (KDC)**, which contains the **authentication service (AS)** and the **ticket-granting service (TGS)**.
- **Principals**: users and services, each with a secret key shared with the KDC.
- **Tickets**: the **ticket-granting ticket (TGT)** and **service tickets**.

The flow:

1. The user authenticates to the AS and receives a **TGT**, encrypted with a key only the KDC knows, plus a session key.
2. When the user needs a service, the client presents the TGT to the TGS and receives a **service ticket** for that service.
3. The client presents the service ticket to the service, which can decrypt it with its own key and trust the user's identity.

Strengths: single sign-on within the domain, mutual authentication, no passwords on the wire. Weaknesses: the KDC is a single point of failure and a prime target; tickets have timestamps, so clocks must be synchronized (implementations allow only a small clock skew); stolen tickets and weak service account passwords enable attacks such as pass-the-ticket and offline cracking of service tickets.

### RADIUS

**RADIUS** (RFC 2865) provides centralized authentication, authorization and accounting for network access: Wi-Fi with 802.1X, VPNs and switch port authentication. A network device acts as the RADIUS client and sends the user's request to the RADIUS server.

Key properties: it uses UDP; it combines authentication and authorization in one exchange; and it protects only the user's password inside the message with a shared secret, while other attributes travel in clear. For 802.1X, the inner EAP method (for example EAP-TLS with certificates) provides the strong authentication, and RADIUS carries it.

### TACACS+

**TACACS+** is mainly used for **device administration**: engineers logging in to network devices. It uses TCP, encrypts the entire payload, and separates authentication, authorization and accounting. That separation allows **per-command authorization**, such as allowing an engineer to run show commands but not configuration commands, and detailed command accounting for audit.

| Feature | RADIUS | TACACS+ |
|---|---|---|
| Transport | UDP | TCP |
| Encryption | Password attribute only | Entire payload |
| AAA functions | Authentication and authorization combined | Separated |
| Command authorization | Limited | Per command |
| Typical use | Network access: Wi-Fi, VPN, 802.1X | Device administration |

**Diameter** is a newer AAA protocol, used mainly in mobile carrier networks, designed to address RADIUS limitations.

### LDAP

The **Lightweight Directory Access Protocol** queries and updates directories of users, groups and devices. Applications often authenticate users with an LDAP bind. Plain LDAP sends credentials in clear, so use **LDAPS** or LDAP with StartTLS, use dedicated, least-privilege bind accounts and protect against LDAP injection in applications.

### Web and cloud authentication

For web and cloud applications, **SAML 2.0** and **OpenID Connect** provide federated single sign-on through an identity provider, while **OAuth 2.0** handles delegated API authorization. These connect the enterprise directory to SaaS without new passwords.

### Single sign-on across systems

Single sign-on means one authentication gives access to many systems. Kerberos provides it inside the domain; SAML and OIDC provide it for web and cloud. The common risk is concentration: the KDC and the identity provider must be the best-protected systems in the organization.

### Hardening the authentication systems themselves

Authentication servers are high-value targets. Domain controllers and KDCs belong in their own protected tier, managed only from privileged access workstations. RADIUS and TACACS+ servers need redundancy, because when they fail, nobody can join Wi-Fi or log in to network devices; local fallback accounts must exist but stay locked in the vault. All of these systems should send their logs to the SIEM, where failed authentication bursts, unusual ticket requests and changes to the systems themselves raise alerts.

## How it works in practice

### The university's map

```text
Job                                  System        Configuration checks
Lab PC and file server sign-in       Kerberos (AD) Clock sync via NTP; strong service
                                                   account passwords or managed accounts;
                                                   monitoring for unusual ticket requests
Campus Wi-Fi                         RADIUS +      EAP-TLS with device certificates for
                                     802.1X        staff; server certificate validation
                                                   enforced on clients; shared secrets
                                                   unique per access controller
Network device admin login           TACACS+       Per-command authorization: helpdesk
                                                   read-only, engineers full; command
                                                   accounting to the SIEM; local fallback
                                                   account in the vault
Application directory lookups        LDAPS         Least-privilege bind account; no
                                                   anonymous binds
Cloud applications                   SAML / OIDC   SSO through the cloud IdP with MFA;
                                                   SCIM provisioning
```

### A Wi-Fi sign-in, end to end

1. A staff laptop connects to the campus SSID.
2. The access point (authenticator) asks for 802.1X authentication.
3. The laptop presents its certificate through EAP-TLS, carried inside RADIUS to the server.
4. The RADIUS server validates the certificate and returns accept, with a VLAN assignment.
5. Accounting records start and stop of the session for audit.

:::predict A campus laptop presents a certificate for Wi-Fi authentication, but the user reports that the laptop repeatedly asks to trust an unfamiliar RADIUS server certificate. Should the help desk tell the user to continue?
No. Ask the user to stop and report the prompt through the approved support channel. The network team should confirm the expected server identity and certificate chain, then determine whether the device configuration is outdated or the connection is not the approved campus service. Do not instruct users to bypass certificate validation to restore convenience. Check the RADIUS logs and access point configuration, and compare the affected device with a known-good managed laptop. If the server certificate changed legitimately, update the managed profile through the controlled device management process and communicate the verified change. Record the affected network, time, device identifier, and resolution. EAP-TLS can authenticate a client certificate, but clients also need to validate the server so that they send credentials only to the intended service. The help desk should have a short escalation path for certificate prompts because an incorrect response can train users to accept untrusted infrastructure. Review the event for configuration drift and confirm that the profile enforces validation on all managed clients.
:::

```oca-lab
{
  "id": "cissp-5-6-radius-branch-v1",
  "type": "branch",
  "title": "Handle a Wi-Fi certificate prompt",
  "start": "prompt",
  "nodes": {
    "prompt": {
      "prompt": "A managed laptop asks whether to trust an unfamiliar campus RADIUS server certificate. What should the user do?",
      "choices": [
        {"label": "Stop and report the prompt through the approved support channel.", "verdict": "best", "outcome": "The connection is held for verification.", "explain": "Users should validate the intended authentication server before proceeding.", "next": "verify"},
        {"label": "Accept the certificate to get online quickly.", "verdict": "avoid", "outcome": "The laptop may connect without verifying the expected server.", "explain": "Bypassing validation weakens the client side of the authentication exchange."}
      ]
    },
    "verify": {
      "prompt": "The network team confirms a legitimate certificate renewal. How should managed laptops receive the change?",
      "choices": [
        {"label": "Ask users to accept the prompt manually on each device.", "verdict": "avoid", "outcome": "Users are trained to accept certificate prompts without a reliable check.", "explain": "Manual trust decisions do not provide consistent managed configuration."},
        {"label": "Deploy the verified server identity through device management and confirm enforcement.", "verdict": "best", "outcome": "Managed clients validate the intended RADIUS service consistently.", "explain": "A controlled profile update preserves server certificate validation."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Ignoring clock synchronization for Kerberos.** Skewed clocks cause authentication failures.
- **Weak service account passwords in a Kerberos domain.** Service tickets can be cracked offline.
- **Assuming RADIUS encrypts everything.** Only the password attribute is protected; rely on EAP methods and secure transport.
- **Using RADIUS for device administration where per-command control is needed.** TACACS+ fits better.
- **Plain LDAP binds.** Credentials travel in clear; use LDAPS or StartTLS.
- **Not validating server certificates on Wi-Fi clients.** Users then connect to fake access points.
:::

:::exam-lens Exam focus
- Describe the Kerberos components and ticket flow and its main weaknesses.
- Compare RADIUS and TACACS+ by transport, encryption and AAA separation.
- Choose an authentication system for network access, device administration, directory lookups and cloud SSO.
- Explain how SSO concentrates risk on the KDC or identity provider.
:::

## Summary

- Kerberos uses a KDC with AS and TGS to issue TGTs and service tickets; clocks must be synchronized.
- RADIUS uses UDP, combines authentication and authorization and protects only the password.
- TACACS+ uses TCP, encrypts the full payload and separates AAA for per-command control.
- LDAP needs LDAPS or StartTLS and least-privilege bind accounts.
- SAML and OIDC federate web sign-in; OAuth 2.0 authorizes API access.
- Protect the KDC and identity provider as the most critical identity systems.
