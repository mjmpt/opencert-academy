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
  - url: https://www.rfc-editor.org/rfc/rfc8210.html
    title: "RFC 8210, The Resource Public Key Infrastructure (RPKI) to Router Protocol, Version 1"
    checked: 2026-12-22
    expect: ["The Resource Public Key Infrastructure (RPKI) to Router Protocol", "trusted cache"]
  - url: https://www.rfc-editor.org/rfc/rfc6811.html
    title: "RFC 6811, BGP Prefix Origin Validation"
    checked: 2026-12-22
    expect: ["BGP Prefix Origin Validation", "NotFound: No VRP Covers the Route Prefix", "Invalid: At least one VRP Covers the Route Prefix"]
  - url: https://www.rfc-editor.org/rfc/rfc8481.html
    title: "RFC 8481, Clarifications to BGP Origin Validation Based on RPKI"
    checked: 2026-12-22
    expect: ["policy MUST NOT be applied", "Set State, Don't Act"]
  - url: https://www.rfc-editor.org/rfc/rfc3849.html
    title: "RFC 3849, IPv6 Address Prefix Reserved for Documentation"
    checked: 2026-12-22
    expect: ["2001:DB8::/32", "reserved prefix for use in documentation"]
  - url: https://www.rfc-editor.org/rfc/rfc9319.html
    title: "RFC 9319, The Use of maxLength in the Resource Public Key Infrastructure (RPKI)"
    checked: 2026-12-27
    expect: ["minimal ROAs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An enterprise campus completes a DNSSEC key rollover, enables IEEE 802.1X port enforcement on two office floors, switches its perimeter IPS from detect-only to inline blocking, and deploys RPKI Route Origin Validation on its edge BGP routers. Within twenty minutes, recursive resolvers return `SERVFAIL` for a public partner domain, conference-room phones lose network connectivity, an internal ERP reporting job is blocked mid-transfer, and one regional prefix disappears from the routing table. The network security engineer must restore each service cleanly without ripping out cryptographic validation or network access controls.
:::

## What you need to know

### Troubleshooting DNSSEC validation chains

DNSSEC (RFC 9364 and NIST SP 800-81-2) adds cryptographic origin authentication and integrity to DNS responses using a chain of trust from the root zone down to the target domain. A validating resolver verifies signatures (`RRSIG`) with zone keys (`DNSKEY`) linked to the parent zone via Delegation Signer (`DS`) records.

When DNSSEC breaks, validating resolvers intentionally return `SERVFAIL` to protect clients from unverified records. Common root causes include:

- Broken `DS`-to-`DNSKEY` chain: during a Key Signing Key (KSK) rollover, the parent registrar holds an old `DS` record that no longer matches the child zone's active `DNSKEY`.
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

With RPKI, resource holders publish signed Route Origin Authorizations (ROAs). Relying-party software validates the signed objects and builds a local set of Validated ROA Payloads (VRPs). RFC 8210 version 1 defines how routers receive prefix-origin data from a trusted cache. A route is `Valid` when at least one VRP covers its prefix, permits its prefix length through `maxLength`, and lists the route's origin Autonomous System Number (ASN). It is `NotFound` when no VRP covers the route prefix. It is `Invalid` when one or more VRPs cover the route prefix but none matches its length and origin ASN.

These labels describe validation state. They do not decide whether a route is accepted or rejected. RFC 8481 says an operator's route policy must not act on the state without specific configuration. A locally configured policy may reject an `Invalid` route, so a legitimate announcement can disappear when its ROA does not authorize the announced prefix length or ASN. Confirm the intended prefix and origin before changing a ROA. Keep `maxLength` limited to planned announcements and monitor cache freshness.

### Network trust control troubleshooting comparison

| Control | Normal protective failure | Common root cause | Safe diagnostic step |
|---|---|---|---|
| DNSSEC | Resolver returns `SERVFAIL` | Mismatched `DS`/`DNSKEY`, expired `RRSIG`, blocked TCP/53 | Compare `dig +dnssec` against `dig +cd` |
| 802.1X / NAC | Port stays unauthenticated or wrong VLAN | RADIUS secret mismatch, cert expiry, missing MAB profile | Inspect RADIUS reject code and port auth state |
| Inline IPS | Benign business transfer dropped | Over-broad signature, asymmetric flow, buffer saturation | Correlate IPS signature ID and session timestamps |
| BGP / RPKI ROV | Configured route policy rejects a legitimate prefix | VRP origin or `maxLength` mismatch, stale cache, or unexpected local policy | Check the validation state, ROA/VRP, origin ASN, cache freshness, and route policy |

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

Fourth, trace a rejected announcement using documentation prefixes. The only covering VRP lists `2001:db8:1200::/40` with `maxLength: 40`. Even with the correct origin ASN, `2001:db8:1234::/48` is `Invalid`. The local policy rejects it. Never advertise these RFC 3849 examples globally. For a real change, confirm the approved prefix and origin ASN. If this is the only more-specific announcement, publish a ROA for that exact `/48` and ASN. Raising the aggregate limit to 48 would also authorize unplanned prefixes. After the cache refreshes, verify that the route is `Valid` and that the configured policy accepts it.

:::predict A validating resolver returns SERVFAIL for one partner zone, while a checking-disabled diagnostic query returns an address. The parent DS key tag differs from the active child DNSKEY, and other domains resolve normally. What should the operator do?
Ask the partner zone owner to correct the parent DS record so it matches the active DNSKEY, then verify normal validation. The evidence isolates a broken DNSSEC chain for that zone. Keep resolver validation enabled and avoid masking the mismatch with a global policy change.
:::

```oca-lab
{
  "id": "sx33b-dnssec-nac",
  "type": "branch",
  "title": "Triage two campus trust alerts",
  "prompt": "Use resolver and access-control evidence to identify a scoped repair.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "One partner domain fails validation. A checking-disabled query returns data, and its parent DS does not match the child DNSKEY. What is the next action?",
      "choices": [
        {
          "label": "Keep validation enabled, provide the mismatch evidence to the partner DNS owner, and retest after the DS correction.",
          "verdict": "best",
          "outcome": "Controlled evidence-based decision",
          "explain": "The evidence points to a zone-specific chain mismatch and supports an owner-led repair.",
          "next": "release"
        },
        {
          "label": "Disable DNSSEC validation for all corporate resolvers until the partner responds.",
          "verdict": "avoid",
          "outcome": "Control gap remains",
          "explain": "This hides validation failures for every domain and weakens a protective control."
        }
      ]
    },
    "release": {
      "prompt": "Conference phones fail 802.1X, while RADIUS logs show no client certificate for those devices. Laptops on the same switches authenticate normally. What should be reviewed?",
      "choices": [
        {
          "label": "Use the approved phone profile for a restricted voice VLAN with its required ACLs, then verify the port state.",
          "verdict": "best",
          "outcome": "Controlled evidence-based decision",
          "explain": "The evidence isolates a legacy device authentication gap and supports a constrained documented profile."
        },
        {
          "label": "Move every unauthenticated device to the production user VLAN.",
          "verdict": "avoid",
          "outcome": "Control gap remains",
          "explain": "That removes the access boundary for devices that have not authenticated."
        }
      ]
    }
  },
  "trademark": "Illustrative defensive administration exercise. CompTIA and SecurityX are trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA."
}
```

:::warning Common pitfalls
- Disabling DNSSEC validation globally across resolvers whenever a single partner domain returns `SERVFAIL`. Confirm the broken `DS` or expired `RRSIG` and fix the authoritative zone.
- Switching enterprise switch ports straight to closed 802.1X enforcement without discovering printers, VoIP phones, and legacy IoT devices first.
- Setting `maxLength` without matching the approved announcement plan. A value that is too narrow prevents a legitimate route from matching. An overly broad value authorizes more-specific announcements by the listed ASN than the plan requires.
- Disabling entire IPS signature categories when one internal job causes a false positive. Write narrow, documented, time-bound exceptions instead.
- Blocking TCP port 53 at egress firewalls, which breaks DNSSEC large-response fallback and causes intermittent validation failures.
- Ignoring RPKI-to-Router cache freshness or RADIUS server failover pairs, creating single points of failure for core campus connectivity.
:::

:::exam-lens Exam focus
- Troubleshoot DNSSEC `SERVFAIL` outcomes by checking `DS`, `DNSKEY`, `RRSIG` expiration, clock sync, and TCP/53 fallback.
- Diagnose IEEE 802.1X authentication failures across supplicant certificates, RADIUS shared secrets, dynamic VLAN assignment, and MAB isolation for legacy devices.
- Manage inline IDS/IPS trade-offs including false-positive tuning, fail-open versus fail-closed design, flow symmetry, and throughput bottlenecks.
- Interpret RPKI Route Origin Validation states from covering VRPs, origin ASN, and `maxLength`, then apply the operator's configured route policy.
- Use read-only protocol diagnostics to isolate cryptographic or policy failures before making targeted configuration changes.
:::

## Summary

- DNSSEC protects resolution integrity; `SERVFAIL` isolates broken `DS`/`DNSKEY` chains, expired signatures, or blocked TCP/53 fallback.
- 802.1X/NAC troubleshooting separates supplicant certificates, RADIUS transport, dynamic VLAN attributes, and constrained MAB profiles.
- Inline IPS requires phased monitor-to-block rollouts, narrow exception tuning, symmetric traffic visibility, and explicit failure modes.
- RPKI assigns origin-validation states from validated VRPs. Operator-configured routing policy decides how to handle each state.
- Preserve core trust controls while diagnosing exact root causes through targeted, reversible configuration fixes.
