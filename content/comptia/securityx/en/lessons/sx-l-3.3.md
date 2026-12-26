---
id: sx-l-3.3
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.3]
lang: en
title: "Troubleshooting network controls: firewalls, VPNs, TLS inspection, and segmentation"
summary: "Diagnose enterprise network security outages across stateful firewalls, IPsec VPN tunnels, TLS decryption proxies, and segmented routing zones."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy"
    checked: 2026-12-22
    expect: ["Firewalls and Firewall Policy"]
  - url: https://csrc.nist.gov/pubs/sp/800/77/r1/final
    title: "NIST SP 800-77 Rev. 1, Guide to IPsec VPNs"
    checked: 2026-12-22
    expect: ["IPsec VPNs"]
  - url: https://csrc.nist.gov/pubs/sp/800/52/r2/final
    title: "NIST SP 800-52 Rev. 2, Guidelines for the Selection, Configuration, and Use of Transport Layer Security (TLS) Implementations"
    checked: 2026-12-22
    expect: ["Transport Layer Security"]
  - url: https://www.rfc-editor.org/rfc/rfc8446.html
    title: "RFC 8446, The Transport Layer Security (TLS) Protocol Version 1.3"
    checked: 2026-12-22
    expect: ["Transport Layer Security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
During a network maintenance window, an enterprise migrates a branch site to a new IKEv2 IPsec tunnel, tightens egress firewall rules between segmentation zones, and enables outbound TLS inspection for corporate workstations. At shift start, three outages appear: the site-to-site VPN negotiates Phase 1 yet drops application traffic, a legacy payment client fails TLS handshakes through the proxy, and a redundant firewall pair sporadically resets long-lived database connections. The network security engineer must locate each root cause systematically using protocol evidence and policy logs.
:::

## What you need to know

### Troubleshooting stateful firewalls and segmentation

NIST SP 800-41 Rev. 1 recommends explicit, ordered, least-privilege firewall rules paired with logging for denied and unexpected flows. When legitimate traffic drops after a change, inspect rule processing, state tables, and routing in sequence:

- Rule shadowing and ordering: firewalls evaluate rules top down and stop at the first match. A broad deny rule placed above a specific allow rule silently shadows the permit; conversely, an overly broad allow above a deny creates an unintended exposure.
- Asymmetric routing: stateful firewalls track TCP handshakes and return flows. If outbound packets exit Firewall A while return packets enter Firewall B without synchronized state tables, Firewall B sees an unexpected mid-stream packet and drops it.
- Application-layer mismatch: a next-generation firewall matching Layer 7 application signatures may block valid traffic running on a non-standard port even when the Layer 4 port rule appears to allow it.
- NAT and return path issues: missing return routes, double NAT, or exhausted ephemeral NAT port pools break outbound connectivity intermittently during peak hours.
- Zone boundary leaks: verify both source and destination zones plus VLAN tagging, because missing return-zone rules mimic physical link failures.

### Troubleshooting IPsec VPNs (IKEv1 and IKEv2)

IPsec (NIST SP 800-77 Rev. 1) secures site-to-site and remote traffic in two distinct negotiation stages: Phase 1 (IKE SA) authenticates peers and secures the control channel; Phase 2 (IPsec Child SA) negotiates encryption for actual data traffic and traffic selectors.

Common enterprise failure causes include:

- Phase 1 (IKE) mismatches: mismatched encryption algorithm, integrity hash, Diffie-Hellman group, lifetime, peer ID, or pre-shared key/certificate trust. UDP port 500 carries initial IKE; UDP port 4500 carries NAT Traversal (NAT-T) when a NAT device sits between peers.
- Phase 2 (Child SA) mismatches: Phase 1 shows "up," yet no traffic passes because Phase 2 proposals, Perfect Forward Secrecy (PFS) groups, or traffic selectors (interesting traffic subnets) differ between sides. Route-based VPNs avoid many selector mismatches compared to policy-based VPNs.
- MTU and fragmentation black holes: adding ESP and UDP encapsulation overhead shrinks effective payload size below standard 1500-byte Ethernet frames. If ICMP "Fragmentation Needed" packets are blocked along the path, small pings succeed while large HTTPS downloads or file transfers stall (classic Path MTU Discovery failure). Lowering tunnel MTU or clamping TCP MSS solves the issue cleanly.
- Dead Peer Detection (DPD) and idle timeouts: stale Security Associations after ISP failovers leave traffic routed into a dead tunnel until rekeying or DPD clears the SA.

### Troubleshooting TLS inspection and modern TLS 1.3

TLS inspection proxies decrypt outbound HTTPS to scan for threats and enforce data-loss policy, then re-encrypt traffic toward the destination. Decrypting enterprise traffic introduces privacy, compliance, and technical obligations:

- Certificate pinning: mobile apps, OS updaters, and some API clients reject any certificate not signed by a hard-coded pin, even if the corporate proxy root CA is installed in the OS trust store.
- Missing trust store distribution: Java, Python, Go, or container runtimes often ignore the OS root certificate store and maintain their own CA bundles, triggering handshake errors until the proxy CA is added securely.
- Protocol and cipher mismatches: RFC 8446 (TLS 1.3) removes legacy ciphers, static RSA key exchange, and renegotiation, and encrypts more of the handshake. Outdated middleboxes that cannot handle TLS 1.3 extensions or mutual TLS (mTLS) break client-authenticated APIs.
- Privacy and compliance bypass: exclude healthcare, banking, and legal categories where decryption violates policy or law, and log bypass exceptions formally.

Never downgrade production TLS policies to TLS 1.0 or 1.1 to accommodate a proxy bug. Verify which side of the handshake fails (client-to-proxy versus proxy-to-origin) using handshake alerts and packet captures.

### Network security control troubleshooting comparison

| Control | Common failure symptom | Leading root cause | Diagnostic artifact |
|---|---|---|---|
| Stateful firewall | Connection drops or sporadic TCP resets | Shadowed rule, asymmetric routing, L7 mismatch | Policy hit counters, session table, drop logs |
| IPsec VPN (Phase 1) | Tunnel never reaches established state | IKE proposal, peer ID, cert, or UDP 500/4500 block | IKE negotiation logs and peer identity checks |
| IPsec VPN (Phase 2) | Small pings work, bulk transfers stall | Mismatched traffic selectors, MTU/MSS black hole | Child SA status, ICMP/PMTUD check, TCP MSS |
| TLS inspection proxy | Handshake failed or untrusted issuer | Unpinned/missing CA bundle, cert pinning, mTLS | Proxy bypass list, TLS alert code, `openssl` trace |

## How it works in practice

The engineer diagnoses all three branch outages systematically with non-disruptive commands. First, they confirm the IPsec tunnel state and test Path MTU behavior using the Don't Fragment bit (`-M do` on Linux):

```sh
# Check IKE and IPsec Child SA status on strongSwan
sudo swanctl --list-sas

# Test whether 1400-byte encapsulated frames traverse the tunnel without fragmentation
ping -M do -s 1372 -c 4 10.40.20.10
```

When 64-byte pings succeed while 1372-byte payloads fail silently, the engineer adjusts TCP MSS clamping on the tunnel interface to 1360 bytes and aligns the remote site's Phase 2 subnet selectors, immediately restoring branch traffic.

Second, they inspect the failing payment client's TLS connection from the proxy boundary to verify whether the break occurs against the origin server or the corporate inspection CA:

```sh
# Inspect negotiated TLS version, cipher suite, and certificate chain
openssl s_client -connect payments.example.org:443 -servername payments.example.org -tls1_3 </dev/null

# Verify firewall route symmetry and active nftables or policy rule hit counts
ip route get 10.40.20.10
sudo nft list ruleset
```

The TLS trace confirms the payment client enforces certificate pinning and mTLS client authentication. Rather than disabling TLS inspection globally, the engineer adds a narrow, owner-approved, domain-validated bypass entry strictly for the payment API endpoint and documents its expiry review. Third, enabling active-active state synchronization (or enforcing symmetric routing via consistent ECMP/priority paths) stops the redundant firewall pair from dropping long-lived database sessions.

:::predict A branch VPN passes 64-byte probes, but a 1,372-byte payload with fragmentation prohibited fails. Both peers show an established Child SA. Which fault deserves investigation first?
Investigate effective path MTU, blocked fragmentation-needed feedback, and TCP MSS handling. The established Child SA makes a basic Phase 1 failure less likely, while the size-dependent symptom points to an MTU black hole. Confirm selectors and routing as supporting checks before changing crypto policy.
:::

```oca-lab
{
  "id": "sx33-firewall-vpn-triage",
  "type": "branch",
  "title": "Triage VPN and firewall symptoms",
  "prompt": "Follow the packet evidence and choose a scoped diagnostic response.",
  "start": "vpn",
  "nodes": {
    "vpn": {
      "prompt": "A branch VPN passes small probes, but larger transfers fail when fragmentation is prohibited. Both peers report an established Child SA. What should the administrator check first?",
      "choices": [
        {
          "label": "Lower the tunnel encryption strength and disable fragmentation controls across the VPN fleet.",
          "verdict": "avoid",
          "outcome": "Unnecessary security and scope change",
          "explain": "The available evidence does not indicate a crypto mismatch, and a fleet-wide change would expand risk without isolating the path issue."
        },
        {
          "label": "Check effective path MTU, fragmentation-needed feedback, and TCP MSS handling, then compare tunnel counters and routes.",
          "verdict": "best",
          "outcome": "MTU evidence collected",
          "explain": "The size-dependent failure with an established Child SA points to an MTU black hole. Read-only path and tunnel checks can confirm it before a targeted change.",
          "next": "firewall"
        }
      ]
    },
    "firewall": {
      "prompt": "A redundant firewall pair sporadically resets database sessions. Logs show outbound packets on one peer and return packets on the other, whose session table lacks the connection. What should be verified?",
      "choices": [
        {
          "label": "Add a broad permit rule for database traffic on both peers without checking the return path.",
          "verdict": "avoid",
          "outcome": "Session cause remains unresolved",
          "explain": "A permit rule does not supply missing connection state or correct asymmetric routing, and it can widen access unnecessarily."
        },
        {
          "label": "Confirm symmetric routing and session-state synchronization for the affected flow, using route and session logs.",
          "verdict": "best",
          "outcome": "Stateful path isolated",
          "explain": "The two peers see opposite directions and the return peer lacks state, which supports checking asymmetric routing and synchronization for this path."
        }
      ]
    }
  },
  "trademark": "Illustrative defensive administration exercise. CompTIA and SecurityX are trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with or endorsed by CompTIA."
}
```

:::warning Common pitfalls
- Leaving Phase 2 selectors slightly misaligned across a site-to-site VPN (for example, `/23` on one side and `/24` on the other). Both peers must match traffic selectors identically.
- Blocking all ICMP traffic blindly at perimeter firewalls. Dropping ICMP Type 3 Code 4 (Fragmentation Needed) breaks Path MTU Discovery across VPN tunnels and causes silent stalls.
- Assuming a corporate root CA installed in the Windows or macOS trust store covers every application. Custom runtimes, CLI tools, and pinned apps fail TLS inspection unless handled explicitly.
- Placing broad allow or deny rules without reviewing hit counts and ordering, shadowing narrower exception rules below them.
- Downgrading TLS versions or weakening IPsec crypto suites to make a migration pass quickly. Fix the mismatched peer configuration or upgrade the legacy endpoint instead.
- Inspecting decrypted TLS traffic belonging to sensitive personal or regulated financial categories without documented legal review and approved bypass lists.
:::

:::exam-lens Exam focus
- Troubleshoot stateful firewall failures involving rule order shadowing, asymmetric routing, NAT pools, and Layer 7 application matching.
- Diagnose IPsec VPN failures separately across Phase 1 (IKE SA, UDP 500/4500), Phase 2 (Child SA, PFS, selectors), and Path MTU/MSS clamping.
- Identify TLS inspection failure modes including certificate pinning, isolated application CA bundles, mTLS breakage, and TLS 1.3 compatibility.
- Balance decryption visibility against privacy, regulatory exclusions, and narrow, documented bypass policies.
- Use read-only session tables, route lookups, SA listings, and TLS handshake traces to verify fixes before altering global policies.
:::

## Summary

- Firewall troubleshooting checks rule order, zone definitions, L7 classification, NAT, and symmetric return routing.
- IPsec tunnels separate Phase 1 control negotiation from Phase 2 traffic protection; always verify selectors, UDP 500/4500, and effective MTU.
- TLS inspection requires proper CA distribution, explicit handling for pinned or mTLS clients, and approved privacy exclusions.
- Blocking ICMP fragmentation feedback causes deceptive outages where small packets succeed and larger transfers hang.
- Fix root configuration mismatches with narrow documented rules rather than downgrading encryption or disabling inspection globally.
