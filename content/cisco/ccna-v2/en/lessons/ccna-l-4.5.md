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

:::brief Retail WAN Redesign: Replacing Leased Lines Across 20 Stores and Securing Mobile Sales Laptops
A retailer plans to link 20 branch stores to HQ over commodity Internet circuits while giving traveling sales reps encrypted access from hotels. Auditors mandate strict **confidentiality, integrity, peer authentication, and anti-replay** across every untrusted link. Selecting between **Site-to-Site IPsec**, **Remote-Access IPsec/TLS VPN**, **IKEv2**, **ESP vs AH**, and **Tunnel vs Transport mode** defines a clean, auditable architecture.
:::

## Site-to-Site VPN vs Remote-Access VPN

| Characteristic | Site-to-Site VPN | Remote-Access VPN |
|---|---|---|
| **Endpoints** | Two network gateways (routers/firewalls) | Endpoint VPN client <-> HQ VPN headend/firewall |
| **Client software needed on user PCs?** | **No** (transparent to branch hosts) | **Yes** (VPN agent on each laptop/phone) |
| **Typical protocols** | **IPsec with IKEv2** (VTI / GRE over IPsec / DMVPN) | **TLS-based VPN** (TCP 443 passes hotel firewalls easily) or **IKEv2 IPsec** |
| **Retailer use case** | Always-on encrypted links from 20 stores to HQ | On-demand encrypted sessions for traveling sales staff |

## IPsec security services, protocols, and modes

IPsec (RFC 4301) is a framework of open standards rather than a single algorithm, delivering four core guarantees: **Confidentiality** (AES-GCM or AES-CBC encryption; retire weak DES/3DES), **Integrity** (SHA-2 HMAC or AEAD authentication tag; retire MD5/SHA-1), **Authentication** (X.509 digital certificates or strong pre-shared keys), and **Anti-replay** (monotonic 32-bit or 64-bit extended sequence numbers tracked inside a sliding receive window so captured packets replayed by an attacker are discarded immediately).

Because IPsec **Security Associations (SAs)** are strictly unidirectional, bidirectional traffic between Store and HQ requires **one inbound ESP SA and one outbound ESP SA** (each identified by a unique **Security Parameter Index (SPI)**, destination IP, and security protocol). **IKEv2** (RFC 7296) streamlines legacy IKEv1's six-message Phase 1 + three-message Phase 2 handshake into two round-trips (`IKE_SA_INIT` and `IKE_AUTH`), validates both peers, embeds **`NAT_DETECTION`** hashes to spot intermediate NAT devices automatically, and floats both control signaling and UDP-encapsulated ESP data onto **UDP 4500 (NAT-T)**. When a link drops silently without an interface down event, **Dead Peer Detection (DPD)** probes detect the failed remote gateway and tear down stale SAs so backup routes or secondary tunnels take over cleanly.

| Component | Protocol / Port | Exact Role |
|---|---|---|
| **IKE / IKEv2** (RFC 7296) | **UDP 500** (or **UDP 4500** with NAT-T) | Authenticates peers, runs Diffie-Hellman key agreement, and establishes unidirectional **Security Associations (SAs)** (two-way traffic uses an SA pair) |
| **ESP** (RFC 4303) | **IP Protocol `50`** | Provides **encryption (confidentiality)** + integrity + authentication + anti-replay; standard production choice |
| **AH** | **IP Protocol `51`** | Provides integrity & authentication across outer IP headers, **NO encryption**, and **breaks across NAT** |

| IPsec Mode | What gets protected | New Outer IP Header? | Primary Deployment |
|---|---|---|---|
| **Tunnel Mode** | **Entire original IP packet** (inner header + payload) | **Yes** (gateway public IPs) | **Site-to-site gateway VPNs** and remote-access VPNs |
| **Transport Mode** | **Payload only** (original IP header stays exposed) | **No** | Host-to-host encryption or **GRE over IPsec** (when GRE already adds the tunnel header and carries OSPF multicast) |

## Animated Site-to-Site IPsec IKEv2 + ESP Tunnel Mode flow

```oca-walkthrough
{
  "id": "ccna-l-4-5-ipsec-flow",
  "mode": "flow",
  "title": "Site-to-Site IPsec IKEv2 Negotiation and ESP Tunnel Mode Encapsulation",
  "caption": "Watch how Store and HQ gateways establish an IKEv2 control channel (UDP 500/4500), negotiate paired ESP SAs, and wrap private 10.x packets inside encrypted ESP Protocol 50 tunnel headers.",
  "trademark": "Original OpenCert Academy instructional diagram based on RFC 4301/4303/7296 IPsec and Cisco IOS XE VTI architecture. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    { "id": "pos", "label": "Store POS Terminal", "sub": "10.20.1.50 -> 10.0.0.50" },
    { "id": "st", "label": "Store Router", "sub": "198.51.100.20 (VTI Tunnel10)" },
    { "id": "inet", "label": "Public Internet", "sub": "UDP 500/4500 + IP Proto 50" },
    { "id": "hq", "label": "HQ Router", "sub": "203.0.113.10 (READY SA)" },
    { "id": "srv", "label": "HQ Order Server", "sub": "10.0.0.50 (Plaintext LAN)" }
  ],
  "edges": [
    { "from": "pos", "to": "st" },
    { "from": "st", "to": "inet" },
    { "from": "inet", "to": "hq" },
    { "from": "hq", "to": "srv" }
  ],
  "steps": [
    {
      "active": ["st", "inet", "hq"],
      "label": "Step 1: IKEv2 authenticates peers over UDP 500 (or UDP 4500 NAT-T)",
      "note": "Store (198.51.100.20) and HQ (203.0.113.10) verify CA certificates, run Diffie-Hellman key exchange, and bring the IKEv2 SA to READY before negotiating paired inbound/outbound ESP SAs."
    },
    {
      "active": ["pos", "st"],
      "label": "Step 2: Store POS sends private packet into route-based Tunnel10",
      "note": "POS sends 10.20.1.50 -> 10.0.0.50 with zero VPN client installed. Store Router routes 10.0.0.0/24 into Virtual Tunnel Interface Tunnel10 (protected by IPsec profile STORE-VPN)."
    },
    {
      "active": ["st", "inet"],
      "label": "Step 3: ESP Tunnel Mode encrypts whole packet and prepends outer IP header",
      "note": "Store Router encrypts the entire inner IP packet with AES-GCM (ESP IP Protocol 50) and adds a new outer header (src 198.51.100.20 -> dst 203.0.113.10). Internet observers see only gateway IPs."
    },
    {
      "active": ["hq", "srv"],
      "label": "Step 4: HQ decrypts, verifies integrity, and delivers to 10.0.0.50",
      "note": "HQ increments #pkts decaps / #pkts decrypt, strips the outer ESP tunnel header, and forwards the original private packet to HQ Order Server 10.0.0.50."
    }
  ]
}
```

## Reading IOS XE IPsec tunnel status and packet counters

A route-based **Virtual Tunnel Interface (VTI)** treats the IPsec tunnel like a normal routed interface (supporting OSPF across the VPN cleanly):

```text
interface Tunnel10
 ip address 172.31.10.1 255.255.255.252
 tunnel source GigabitEthernet0/0/0
 tunnel destination 198.51.100.20
 tunnel mode ipsec ipv4
 tunnel protection ipsec profile STORE-VPN
```

Verify both control plane (`show crypto ikev2 sa`) and data plane (`show crypto ipsec sa`):

```text
HQ# show crypto ikev2 sa
 Tunnel-id Local             Remote            Status
 1         203.0.113.10/500  198.51.100.20/500 READY

HQ# show crypto ipsec sa peer 198.51.100.20
    #pkts encaps: 15420, #pkts encrypt: 15420
    #pkts decaps: 15391, #pkts decrypt: 15391
```

- **No IKEv2 SA (`READY` absent)**: firewall blocking **UDP 500/4500**, mismatched pre-shared key/certificate, unreachable tunnel destination, or mismatched IKE encryption/integrity/DH proposals. Inspect **`show crypto ikev2 sa detailed`** to confirm negotiated ciphers, local/remote SPIs, and NAT-T status.
- **`#pkts encrypt` rising while `#pkts decrypt` stays `0`**: one-way encryption succeeded, yet return traffic never comes back -> check far-end routing, **NAT exemption** (`deny` rule in the NAT ACL so `10.20.1.0/24 -> 10.0.0.0/24` is not translated to the ISP IP), or an upstream firewall filtering **IP Protocol 50 (ESP)**.

## GRE over IPsec Transport Mode, MTU/MSS tuning, and exam differentiation

Understanding how **Tunnel mode** interacts with **GRE** and **MTU** resolves two classic architecture questions:

- **Why GRE over IPsec uses Transport Mode**: pure IPsec Tunnel mode drops multicast packets (`224.0.0.5` OSPF Hellos) unless wrapped inside a Virtual Tunnel Interface (VTI) or a **GRE (`IP Protocol 47`)** tunnel. Because GRE already prepends an outer IP header (`198.51.100.20 <-> 203.0.113.10`) around the GRE header and original LAN packet, applying **`tunnel protection ipsec profile ...`** with **IPsec Transport Mode** encrypts from the GRE header inward without duplicating the outer gateway IP header (saving 20 bytes per packet).
- **Preventing Path MTU black holes (`ip mtu` and `ip tcp adjust-mss`)**: adding a 20-byte outer IP header + ESP header/IV/trailer/padding (and optional 8-byte UDP 4500 NAT-T header) pushes 1,500-byte Ethernet frames past the WAN MTU. If ICMP "Fragmentation Needed" packets are blocked along the Internet path, small pings succeed while large HTTPS/SMB transfers hang silently. Standard remediation configures **`ip mtu 1400`** and **`ip tcp adjust-mss 1360`** directly on `interface Tunnel10`.

### Exam-option differentiation: IPsec roles, modes, and fault isolation

- **Transparent branch-to-HQ encryption for 20 stores with zero client agents**: **Site-to-Site IPsec VPN**; traveling staff laptops needing per-user auth behind hotel firewalls: **Remote-Access VPN** (TLS or IKEv2).
- **Requirement mandates encryption AND compatibility through an ISP NAT router**: choose **ESP (`IP Protocol 50`)** with NAT-T (`UDP 4500`), never **AH (`IP Protocol 51`)**.
- **`show crypto ipsec sa` shows `#pkts encrypt: 500, #pkts decrypt: 0`**: outbound SA is working; investigate return routing, missing NAT exemption on the far end, or a firewall dropping ESP (`IP 50`).

:::predict Diagnose before checking: why does `AH` fail completely when the branch router sits behind an ISP NAT gateway?
**AH (IP Protocol 51)** authenticates the **immutable fields of the outer IP header** (including source/destination IP) and provides **no encryption**. The instant an ISP NAT box rewrites the outer source IP, the AH integrity hash fails on the far end and every packet is dropped. Always deploy **ESP** (with **UDP 4500 NAT-T** when NAT is present).
:::

:::warning Common IPsec VPN pitfalls on CCNA 200-301 v2.0
- **Selecting AH when confidentiality/encryption is required**: AH authenticates only and sends payload in **cleartext**; always use **ESP** for encryption.
- **Confusing Tunnel mode with Transport mode**: Tunnel mode encrypts the **entire original IP packet** inside a **new outer IP header** (site-to-site); Transport mode keeps the original IP header and encrypts only payload (host-to-host or GRE over IPsec).
- **Forgetting IPsec ports and protocol numbers**: IKE = **UDP 500**, NAT-T = **UDP 4500**, ESP = **IP Protocol 50**, AH = **IP Protocol 51**.
- **Ignoring asymmetric `encrypt > 0, decrypt == 0` counters**: proves outbound tunnel works while return path (routing, NAT, or firewall filtering ESP) is broken.
- **Selecting legacy DES, 3DES, or MD5 proposals**: NIST SP 800-77 Rev. 1 deprecates them; use **AES / AES-GCM** with **SHA-2** and modern Diffie-Hellman groups.
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.5 IPsec VPN checklist
- Distinguish Site-to-Site (gateway-to-gateway, transparent to hosts) vs Remote-Access VPNs (endpoint client, TLS or IKEv2).
- Compare IKEv2 (`UDP 500` / `UDP 4500` NAT-T), ESP (`IP 50`, encrypts + authenticates), and AH (`IP 51`, no encryption, breaks across NAT), plus Tunnel mode vs Transport mode.
- Read `show crypto ikev2 sa` (`READY`) and `show crypto ipsec sa` (`#pkts encrypt` vs `#pkts decrypt`) to diagnose tunnel failures.
:::
