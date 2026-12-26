---
id: sscp-l-5.3
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-5.3]
lang: en
title: "Secure protocols: TLS, IPsec, SSH and authenticated channels"
summary: "Secure protocols combine authentication, key exchange, encryption and integrity for channels. TLS protects application sessions, IPsec protects network packets, and SSH protects remote administration. Configuration floors matter more than negotiation features left open to downgrade. Certificate validation and endpoint identity decide whether encryption reaches the right party. Protocol health needs monitoring for obsolete versions, weak suites and expired certificates."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/52/r2/final
    title: "NIST SP 800-52 Rev. 2, TLS Implementation Guidelines (NIST)"
    checked: 2026-12-10
    expect: ["Guidelines for the Selection, Configuration, and Use of Transport Layer Security (TLS) Implementations"]
  - url: https://www.rfc-editor.org/rfc/rfc8446.txt
    title: "RFC 8446, TLS 1.3 (IETF)"
    checked: 2026-12-10
    expect: ["Transport Layer Security (TLS) Protocol Version 1.3"]
  - url: https://www.rfc-editor.org/rfc/rfc9325.txt
    title: "RFC 9325, Recommendations for Secure Use of TLS and DTLS (IETF)"
    checked: 2026-12-10
    expect: ["Recommendations for Secure Use of Transport Layer Security (TLS)"]
  - url: https://www.rfc-editor.org/rfc/rfc4301.txt
    title: "RFC 4301, Security Architecture for IP (IETF)"
    checked: 2026-12-10
    expect: ["Security Architecture for the Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc4251.txt
    title: "RFC 4251, Secure Shell Protocol Architecture (IETF)"
    checked: 2026-12-10
    expect: ["Secure Shell"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A clinic connects three sites over the internet, lets administrators manage servers remotely, and publishes a patient portal over HTTPS. A review finds one VPN using obsolete settings, SSH open to password guessing, and a portal certificate whose name visitors must click past warnings to accept. The manager asks which secure protocol belongs where and what configuration proves each one. This lesson maps TLS, IPsec and SSH to their proper jobs and the settings that keep them honest.
:::

## What you need to know

### What a secure protocol must join together

A secure protocol is more than encryption on a wire. It must authenticate the other endpoint, agree fresh session keys without exposing secrets, encrypt traffic, detect tampering, and resist replay across connections. Key exchange that leaves identity unauthenticated invites man in the middle attackers to terminate both sides separately. Encryption without integrity invites bit flipping and padding tricks. Negotiation that allows obsolete versions invites downgrade attacks when servers accept weak options for compatibility. Strong designs bind these pieces into one authenticated handshake, derive ephemeral session keys for forward secrecy, and expire sessions on sound lifetimes. Exam stems signal protocol needs with path descriptions: application data over public networks points toward TLS, packet streams between sites point toward IPsec, and remote shell administration points toward SSH. Naming the layer and the parties correctly is the first decision. Configuration floors then decide whether the chosen protocol actually delivers its promises.

### TLS for application sessions

Transport Layer Security protects client server application traffic, most visibly HTTPS for browsers and APIs. The handshake authenticates the server through certificates, optionally authenticates clients, agrees ephemeral keys, and derives symmetric session keys for bulk protection. Modern guidance favours TLS 1.3 where possible and enforces TLS 1.2 as a floor with strong forward secret suites, disabling retired ciphers, compression tricks and renegotiation weaknesses. Certificate validation is part of the protocol promise: hostname matching, chain trust, expiry and revocation awareness. A portal certificate warning users to click through destroys server authentication even if traffic is encrypted to an impostor. Mutual TLS extends client authentication for service to service calls using certificates on both sides. Operations monitor expiry dates, suite acceptance from outside scans, and error rates after floors rise. Exam answers should pair protocol version floors with verified certificates and forward secrecy, not encryption alone.

### IPsec and SSH at their layers

IPsec operates at the network layer, protecting IP packets between hosts, gateways or sites. Security associations define algorithms, keys and lifetimes, internet key exchange negotiates them, and encapsulation or transport modes decide what is protected. Site to site IPsec VPNs suit branch links, while host to host IPsec can secure sensitive flows across shared networks. Its strength is transparency to applications, its cost is configuration complexity around security associations, network address translation and firewall passage for IKE and ESP traffic. Secure Shell, SSH, protects remote administration and tunnelling at the application layer. Host key verification authenticates servers, public key user authentication resists password guessing, and channel protections carry shell, file transfer and forwarded connections. SSH exposed for password sign in without rate limits repeats the clinic guessing problem. Exam stems distinguish layers by scope: whole site traffic suggests IPsec, browser and API sessions suggest TLS, and administrator shells suggest SSH with key based sign in.

### Configuration, monitoring and retirement

Secure protocols decay through compatibility exceptions. Old clients demand weak suites, expired certificates linger on forgotten subdomains, and VPN gateways keep obsolete transforms enabled for a partner nobody uses. Health programmes scan protocol posture from outside like an attacker, inventory certificates with expiry alerts, test validation from user devices, and retire versions by published dates. Logging handshake failures reveals downgrade attempts and broken clients before users complain. Key exchange sizes, signature algorithms and session lifetimes follow current standards rather than vendor defaults frozen at purchase. Incident response treats protocol compromise seriously, since session keys and trust anchors bound exposure. Exam answers that combine correct layer choice with tested floors, verified identities and expiry monitoring beat answers naming a modern protocol while leaving warnings, passwords or obsolete suites in place. Encryption to the wrong party, or through a weakened negotiation, is failure wearing a premium label.

## How it works in practice

The clinic audits each channel from outside and records fixes. The extract below shows a TLS check pattern and the resulting configuration decisions.

```text
Outside protocol check pattern, clinic portal
Inspect the negotiated parameters presented to a client:
openssl s_client -connect portal.clinic.example:443 -servername portal.clinic.example
Record from the output: protocol version, cipher suite, certificate dates and issuer.
Decisions recorded after the audit:
  Portal: TLS 1.2 minimum with forward secret suites, certificate name corrected
  Partner API: mutual TLS for clinic systems, plain partner calls refused
Site links: IPsec tunnels between gateways only, IKE and ESP paths limited by rule
Administration: SSH key sign in only, password sign in disabled, host keys pinned in docs
```

Layer choice and configuration discipline appear together. The portal uses TLS with verified identity, site links use IPsec between gateways where whole traffic flows need protection, and administration uses SSH without password exposure. The outside check matters because protocol posture should be judged as clients and attackers see it, not as administrators hope it is configured. Certificate correction restores authentication that encryption alone could not provide. For the exam, place the protocol at the right layer, authenticate the endpoint, enforce version and suite floors, protect keys with forward secrecy where supported, and monitor expiry and downgrade attempts. A named modern protocol with click through warnings is not secure communication.

### Comparison

| Protocol | Layer and parties | Signature configuration |
| --- | --- | --- |
| TLS | Application sessions, client and server | Version floor, forward secret suites, verified certificates |
| IPsec with IKE | Network packets, hosts or site gateways | Strong transforms, scoped security associations and lifetimes |
| SSH | Remote administration sessions and tunnels | Host key verification and key based user sign in |
| Mutual TLS | Applications authenticating both endpoints | Certificates on client and server with rotation discipline |
| Plain HTTP or telnet style | No channel protection | Refused for sensitive paths, replaced by secure protocols |

Match protocol to layer and parties, then prove configuration. Identity verification decides whether encrypted traffic reaches the intended endpoint.

:::predict A scheduled transfer uses an encrypted connection. After a server replacement the client reports an unfamiliar host identity. Should the operator accept the new identity based on the maintenance window alone?
Pause the transfer and verify the replacement identity against the approved record through an independent channel. The window explains why a change might occur. It does not establish which server answered.
:::

:::warning Common pitfalls
- Choosing TLS for site traffic or IPsec for browser sessions by ignoring layers.
- Accepting certificate warnings that destroy server authentication while traffic stays encrypted.
- Leaving obsolete versions and weak suites enabled for forgotten compatibility.
- Exposing SSH password sign in to unlimited guessing from public networks.
- Negotiating encryption without integrity, replay resistance or endpoint identity.
:::

:::exam-lens Exam focus
- Place TLS, IPsec and SSH at their correct layers for the traffic in a stem.
- Require authenticated key exchange with forward secrecy and integrity protection.
- Enforce version and cipher floors and monitor downgrade attempts.
- Verify certificates, host keys and both endpoints where mutual authentication applies.
- Track certificate expiry, protocol scans and retirement of obsolete settings.
:::

## Summary

- Secure protocols combine authentication, key exchange, encryption and integrity for channels.
- TLS protects application sessions, IPsec protects network packets, and SSH protects remote administration.
- Configuration floors matter more than negotiation features left open to downgrade.
- Certificate validation and endpoint identity decide whether encryption reaches the right party.
- Protocol health needs monitoring for obsolete versions, weak suites and expired certificates.
