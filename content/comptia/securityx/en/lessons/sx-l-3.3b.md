---
id: sx-l-3.3b
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.3]
lang: en
title: "Troubleshooting DNSSEC, 802.1X/NAC, IDS/IPS, and secure routing"
summary: "Diagnose enterprise network trust failures across DNSSEC validation, IEEE 802.1X and NAC onboarding, inline IDS/IPS tuning, and BGP route security."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/81/2/final
    title: "NIST SP 800-81-2, Secure Domain Name System (DNS) Deployment Guide"
    checked: 2026-12-22
    expect: ["Secure Domain Name System"]
  - url: https://www.rfc-editor.org/rfc/rfc9364.html
    title: "RFC 9364, DNS Security Extensions (DNSSEC)"
    checked: 2026-12-22
    expect: ["DNSSEC"]
  - url: https://csrc.nist.gov/pubs/sp/800/94/final
    title: "NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems (IDPS)"
    checked: 2026-12-22
    expect: ["Intrusion Detection and Prevention"]
  - url: https://csrc.nist.gov/pubs/sp/800/189/final
    title: "NIST SP 800-189, Resilient Interdomain Traffic Exchange: BGP Security and DDoS Mitigation"
    checked: 2026-12-22
    expect: ["Resilient Interdomain Traffic Exchange"]
  - url: https://www.rfc-editor.org/rfc/rfc6810.html
    title: "RFC 6810, The Resource Public Key Infrastructure (RPKI) to Router Protocol"
    checked: 2026-12-22
    expect: ["Resource Public Key Infrastructure"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An enterprise campus completes a DNSSEC key rollover, enables IEEE 802.1X port enforcement on two office floors, switches its perimeter IPS from detect-only to inline blocking, and deploys RPKI Route Origin Validation on its edge BGP routers. Within twenty minutes, recursive resolvers return `SERVFAIL` for a public partner domain, conference-room phones lose network connectivity, an internal ERP reporting job is blocked mid-transfer, and one regional prefix disappears from the routing table. The network security engineer must restore each service cleanly without ripping out cryptographic validation or network access controls.

## What you need to know

### Troubleshooting DNSSEC validation chains

DNSSEC (RFC 9364 and NIST SP 800-81-2) adds cryptographic origin authentication and integrity to DNS responses using a chain of trust from the root zone down to the target domain. A validating resolver verifies signatures (`RRSIG`) with zone keys (`DNSKEY`) linked to the parent zone via Delegation Signer (`DS`) records.

When DNSSEC breaks, validating resolvers intentionally return `SERVFAIL` to protect clients from unverified records. Common root causes include:

- Broken DS-to-DNSKEY chain: during a Key Signing Key (KSK) rollover, the parent registrar holds an old `DS` record that no longer matches the child zone's active `DNSKEY`.
- Expired `RRSIG` signatures: automated zone re-signing failed or clocks drifted past signature validity windows.
- Missing UDP/TCP port 53 handling for large payloads: DNSSEC responses exceed classic 512-byte DNS limits. Firewalls blocking EDNS0 UDP sizes or TCP port 53 fallback cause validation timeouts.
- Split-horizon misconfiguration: internal unsigned records conflict with public signed delegation caches.

Compare a normal validating query against a Checking Disabled (`+cd`) query to distinguish a DNSSEC chain error from a generic DNS reachability outage. Never leave DNSSEC validation disabled on corporate resolvers to work around a broken domain.

### Troubleshooting IEEE 802.1X and Network Access Control (NAC)

IEEE 802.1X restricts switch port and enterprise Wi-Fi access using three roles: the supplicant (endpoint), the authenticator (switch or wireless controller), and the authentication server (commonly RADIUS).

Typical deployment failures include:

- Supplicant or certificate issues: EAP-TLS fails if the device lacks a valid client certificate, trusts the wrong RADIUS server CA, or cannot reach CRL/OCSP checks before network access is granted.
- RADIUS reachability and shared secret mismatches: typos in the shared secret, wrong NAS IP source addresses, or blocked UDP ports 1812/1813 stop authentications silently.
- Dynamic VLAN or ACL assignment errors: RADIUS authenticates the user yet returns a wrong or undefined VLAN ID, leaving the device isolated or lacking DHCP leases.
- Agentless and legacy peripherals: conference phones, printers, and badge readers often lack 802.1X supplicants. Place them in strict MAC Authentication Bypass (MAB) profiles constrained to narrow VLANs, port-security limits, and explicit ACLs so unauthorized devices cannot impersonate them.

Always confirm switches allow EAPOL traffic and necessary DHCP/remediation portal access before moving ports from monitor mode to closed enforcement.

### Troubleshooting inline IDS and IPS systems

NIST SP 800-94 distinguishes Intrusion Detection Systems (IDS, passive alerting) from Intrusion Prevention Systems (IPS, inline blocking). Deploying IPS inline introduces availability risk whenever false positives match benign enterprise traffic.

Common operational challenges include:

- False positives on proprietary protocols: internal ERP exports, backup jobs, or database replication trigger generic protocol-anomaly signatures. Tune exceptions narrowly by source, destination, and signature ID rather than disabling an entire rule category.
- Fail-open versus fail-closed behavior: decide explicitly per segment whether an inline IPS hardware failure should pass traffic (fail-open, preserving uptime) or drop traffic (fail-closed, preserving strict confidentiality).
- Blindness from encrypted or asymmetric traffic: an IDS/IPS that sees only one direction of a TCP flow misses multi-packet anomalies and generates spurious alerts.
- Performance and packet drops under burst load: undersized inline inspection buffers introduce latency spikes and TCP retransmissions during backup or patch windows.

### Securing and troubleshooting BGP routing

Interdomain routing relies on BGP, which historically trusted peers without cryptographic origin verification. NIST SP 800-189 recommends route filtering, prefix limits, RPKI Route Origin Validation (ROV), and control-plane protection to defend against accidental leaks and prefix hijacks.

With RPKI (RFC 6810 describes the RPKI-to-Router protocol), routers fetch cryptographically signed Route Origin Authorizations (ROAs) mapping valid IP prefixes and maximum prefix lengths (`maxLength`) to authorized Autonomous System Numbers (ASNs). Each BGP route is classified as Valid, NotFound (no ROA published), or Invalid (prefix announced by an unauthorized ASN or more-specific than `maxLength`). Dropping Invalid routes prevents hijacks and misconfigurations, yet a legitimate route disappears instantly if an enterprise announces a more-specific `/24` while its ROA only authorizes `/22` with `maxLength 22`. Always coordinate subnet de-aggregation changes with ROA updates before publishing routes.

### Network trust control troubleshooting comparison

| Control | Normal protective failure | Common root cause | Safe diagnostic step |
|---|---|---|---|
| DNSSEC | Resolver returns `SERVFAIL` | Mismatched `DS`/`DNSKEY`, expired `RRSIG`, blocked TCP/53 | Compare `dig +dnssec` against `dig +cd` |
| 802.1X / NAC | Port stays unauthenticated or wrong VLAN | RADIUS secret mismatch, cert expiry, missing MAB profile | Inspect RADIUS reject code and port auth state |
| Inline IPS | Benign business transfer dropped | Over-broad signature, asymmetric flow, buffer saturation | Correlate IPS signature ID and session timestamps |
| BGP / RPKI ROV | Legitimate prefix dropped from RIB | ROA `maxLength` mismatch or stale RPKI cache | Check ROA entry, ASN origin, and RTR cache sync |

## How it works in practice

The engineer resolves the four campus incidents using targeted diagnostics. First, DNSSEC testing compares a validating query against a checking-disabled query to confirm a broken `DS` chain rather than a network drop:

```sh
# Standard validating query (returns SERVFAIL when chain is broken)
dig +dnssec +multi partner.example.org A

# Diagnostic comparison disabling validation locally for this single query only
dig +cd +dnssec partner.example.org A

# Verify parent DS records match the child zone DNSKEY
dig +short partner.example.org DS
dig +short partner.example.org DNSKEY
```

The parent registrar holds an obsolete `DS` key tag while the child zone already retired that KSK. Contacting the partner DNS operator to publish the matching `DS` record restores `NOERROR` validation without disabling DNSSEC on corporate resolvers.

Second, on the access switch and RADIUS logs, conference phones fail EAP-TLS because they lack client certificates; assigning approved phone OU/hardware profiles to a dedicated voice VLAN via MAC Authentication Bypass and restricted ACLs restores telephony while blocking arbitrary laptops.

Third, IPS alert correlation identifies a single signature firing on legitimate ERP batch exports between two internal application hosts. The engineer adds a scoped suppression rule limited solely to that exact source IP, destination IP, port, and signature ID rather than turning off the entire rule set.

Fourth, the regional BGP router logs show the missing `/24` prefix marked `RPKI Invalid` because the enterprise's published ROA specifies `203.0.113.0/22` with `maxLength: 22` (note: documentation prefix example). Updating the ROA in the RIR portal to permit the planned `/24` announcement restores routing cleanly while preserving ROV filtering against unauthorized origins.

## Common pitfalls

- Disabling DNSSEC validation globally across resolvers whenever a single partner domain returns `SERVFAIL`. Confirm the broken `DS` or expired `RRSIG` and fix the authoritative zone.
- Switching enterprise switch ports straight to closed 802.1X enforcement without discovering printers, VoIP phones, and legacy IoT devices first.
- Leaving `maxLength` overly narrow or overly wide in RPKI ROAs. Too narrow drops legitimate subnet announcements; overly wide weakens protection against sub-prefix hijacking.
- Disabling entire IPS signature categories when one internal job causes a false positive. Write narrow, documented, time-bound exceptions instead.
- Blocking TCP port 53 at egress firewalls, which breaks DNSSEC large-response fallback and causes intermittent validation failures.
- Ignoring RPKI-to-Router cache freshness or RADIUS server failover pairs, creating single points of failure for core campus connectivity.

## Exam focus

- Troubleshoot DNSSEC `SERVFAIL` outcomes by checking `DS`, `DNSKEY`, `RRSIG` expiration, clock sync, and TCP/53 fallback.
- Diagnose IEEE 802.1X authentication failures across supplicant certificates, RADIUS shared secrets, dynamic VLAN assignment, and MAB isolation for legacy devices.
- Manage inline IDS/IPS trade-offs including false-positive tuning, fail-open versus fail-closed design, flow symmetry, and throughput bottlenecks.
- Apply BGP security controls including route filtering, prefix limits, and RPKI Route Origin Validation (`Valid`, `Invalid`, `NotFound`) alongside ROA `maxLength` alignment.
- Use read-only protocol diagnostics to isolate cryptographic or policy failures before making targeted configuration changes.

## Summary

- DNSSEC protects resolution integrity; `SERVFAIL` isolates broken `DS`/`DNSKEY` chains, expired signatures, or blocked TCP/53 fallback.
- 802.1X/NAC troubleshooting separates supplicant certificates, RADIUS transport, dynamic VLAN attributes, and constrained MAB profiles.
- Inline IPS requires phased monitor-to-block rollouts, narrow exception tuning, symmetric traffic visibility, and explicit failure modes.
- RPKI Route Origin Validation blocks unauthorized BGP announcements, provided legitimate prefix announcements stay aligned with published ROAs.
- Preserve core trust controls while diagnosing exact root causes through targeted, reversible configuration fixes.
