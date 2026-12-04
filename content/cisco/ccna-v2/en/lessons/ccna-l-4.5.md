---
id: ccna-l-4.5
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.5]
lang: en
title: "IPsec VPNs: site-to-site and remote access, IKE, ESP and AH, tunnel and transport modes"
summary: "How IPsec protects traffic between sites and for remote users, what IKE, ESP and AH each do, when tunnel or transport mode is used, and how to read IPsec status on IOS."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc4301
    title: "RFC 4301, Security Architecture for the Internet Protocol (IETF)"
    checked: 2026-11-25
    expect: ["IPsec"]
  - url: https://www.rfc-editor.org/rfc/rfc4303
    title: "RFC 4303, IP Encapsulating Security Payload (ESP) (IETF)"
    checked: 2026-11-25
    expect: ["Encapsulating Security Payload", "transport mode", "tunnel mode"]
  - url: https://www.rfc-editor.org/rfc/rfc7296
    title: "RFC 7296, Internet Key Exchange Protocol Version 2 (IKEv2) (IETF)"
    checked: 2026-11-25
    expect: ["Internet Key Exchange"]
  - url: https://csrc.nist.gov/pubs/sp/800/77/r1/final
    title: "SP 800-77 Rev. 1, Guide to IPsec VPNs (NIST)"
    checked: 2026-11-25
    expect: ["IPsec"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A retailer wants to connect its 20 stores to headquarters over ordinary internet links instead of expensive leased lines. Its sales staff also need secure access to the order system from hotels and customer sites. The CFO has approved the budget, and the security officer has one condition: nothing crosses the internet unencrypted, and the design must be explainable to the auditors. The network lead asks you to write the VPN section of the design: which VPN type serves which need, which protocols do the work, and how the team will check that tunnels are healthy.

## What you need to know

### What a VPN provides

A VPN builds a private, protected path across a network you do not control. IPsec, the IETF security architecture for IP, can provide:

- **Confidentiality**: encryption so others cannot read the data.
- **Integrity**: proof that data was not changed in transit.
- **Authentication**: proof of who the peer is.
- **Anti-replay**: protection against captured packets being sent again.

### Two kinds of VPN

| | Site-to-site VPN | Remote access VPN |
|---|---|---|
| Endpoints | Two gateways: routers or firewalls | A client on a user device and a VPN headend |
| Who runs VPN software | Only the gateways; hosts behind them need nothing | Each user device runs a VPN client |
| Lifetime | Always on, or brought up by traffic | Started by the user when needed |
| Typical protocols | IPsec with IKEv2 | IPsec with IKEv2, or TLS-based VPN clients |
| Retailer use | Stores to headquarters | Sales staff on the road |

Remote access VPNs often use TLS-based clients because TLS passes through almost every firewall and hotel network. IPsec remote access with IKEv2 is also common. Both protect the user's traffic to the headend.

### IPsec building blocks

| Component | Protocol | Role |
|---|---|---|
| **IKE** (Internet Key Exchange) | UDP 500; UDP 4500 with NAT traversal | Authenticates the peers with pre-shared keys or certificates, and negotiates algorithms and keys |
| **ESP** (Encapsulating Security Payload) | IP protocol 50 | Encrypts and authenticates the payload; the normal choice |
| **AH** (Authentication Header) | IP protocol 51 | Authenticates and protects integrity, but does **not** encrypt; breaks when NAT changes the header |

**IKEv2** is the current version. It sets up a protected channel between the peers first, then creates the IPsec security associations that carry user traffic. IKEv1 did the same in two phases, often called phase 1 and phase 2, and you still meet those terms in older designs.

### Security associations

A **security association (SA)** is a one-way agreement between two peers on the algorithms, keys and lifetime used to protect traffic. Two-way traffic needs a pair of IPsec SAs. SAs expire and are renegotiated, so keys change regularly.

### Tunnel mode and transport mode

| Mode | What is protected | New IP header | Typical use |
|---|---|---|---|
| **Tunnel mode** | The whole original IP packet | Yes, with the gateway addresses | Site-to-site and most remote access |
| **Transport mode** | Only the payload; the original IP header stays | No | Host-to-host, or GRE over IPsec |

In tunnel mode, the store PC's packet to 10.0.0.50 is wrapped inside a new packet from the store router's public address to the headquarters router's public address. The internet sees only the two gateway addresses.

### Algorithms

Current designs use AES for encryption, often AES-GCM, which also provides integrity, or AES with SHA-2 for integrity. Diffie-Hellman groups let the peers create shared keys without sending them. Older algorithms such as DES, 3DES and MD5 should not be used.

### Related designs

- **GRE over IPsec** carries multicast, such as routing protocol hellos, inside an IPsec-protected tunnel.
- **Virtual tunnel interfaces** treat the IPsec tunnel as a routed interface, so normal routing decides what goes through it.
- **DMVPN** builds dynamic tunnels between many sites, including direct spoke-to-spoke tunnels.

## How it works in practice

The design section for the retailer:

```text
Stores to HQ (site-to-site)
  Gateways: store router <-> HQ router
  Key exchange: IKEv2, certificates from the company CA
  Protection: ESP in tunnel mode, AES-GCM
  Routing: one tunnel interface per store, OSPF over the tunnel
  Internet path: store traffic to HQ only; local internet breakout stays in the store

Sales staff (remote access)
  Client: company VPN client on managed laptops
  Headend: HQ firewall
  Authentication: user certificate plus MFA through the company identity provider
  Split tunneling: only company networks go through the VPN
```

### A tunnel interface on IOS

A route-based site-to-site tunnel on IOS uses a tunnel interface with IPsec protection. The IKEv2 proposal, policy, keyring and IPsec profile are defined separately and referenced by name. A simplified view of the tunnel part:

```text
interface Tunnel10
 ip address 172.31.10.1 255.255.255.252
 tunnel source GigabitEthernet0/0/0
 tunnel destination 198.51.100.20
 tunnel mode ipsec ipv4
 tunnel protection ipsec profile STORE-VPN
```

The full IKEv2 configuration has several parts whose exact options depend on the IOS XE release, so the team follows the platform configuration guide and tests the template in the lab before the first store.

### Checking tunnel health

```text
HQ# show crypto ikev2 sa
 Tunnel-id Local             Remote            Status
 1         203.0.113.10/500  198.51.100.20/500 READY

HQ# show crypto ipsec sa peer 198.51.100.20
    #pkts encaps: 15420, #pkts encrypt: 15420
    #pkts decaps: 15391, #pkts decrypt: 15391
```

- IKEv2 status READY means the peers authenticated and agreed on keys.
- Encrypt and decrypt counters both rising means traffic flows both ways.
- Encrypt rising while decrypt stays at zero means packets leave but nothing returns: check routing or the far end.
- No IKE SA at all points to reachability on UDP 500 or 4500, a key or certificate mismatch, or proposals that do not match.

## Common pitfalls

- **Choosing AH for confidentiality.** AH does not encrypt; use ESP.
- **Mixing up the modes.** Tunnel mode adds a new outer header; transport mode keeps the original one.
- **Blocking UDP 500 or 4500, or IP protocol 50**, on a firewall in the path.
- **Mismatched proposals** between peers, such as different encryption or Diffie-Hellman settings.
- **Thinking remote access means site-to-site.** Remote access serves individual devices with a client; site-to-site joins networks through gateways.

## Exam focus

- Compare site-to-site and remote access VPNs and pick one for a scenario.
- Describe the roles of IKE, ESP and AH, including which one encrypts.
- Explain tunnel mode and transport mode.
- Know the ports and protocols: UDP 500, UDP 4500 with NAT traversal, IP 50 and 51.
- Interpret IKE and IPsec SA status and packet counters.

## Summary

- IPsec gives confidentiality, integrity, authentication and anti-replay for IP traffic.
- Site-to-site VPNs join networks through gateways; remote access VPNs connect single devices.
- IKE negotiates keys and authenticates peers; ESP encrypts; AH only authenticates.
- Tunnel mode protects the whole packet with a new header; transport mode protects only the payload.
- Rising encrypt counters with zero decrypts usually mean a problem on the return path.
