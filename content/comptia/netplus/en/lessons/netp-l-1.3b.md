---
id: netp-l-1.3b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.3]
lang: en
title: "Cloud connectivity: VPN, direct links and gateways"
summary: "How an organization reaches its cloud network, with VPN, dedicated circuits, private endpoints and the trade-offs among them."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4301
    title: "RFC 4301, Security Architecture for the Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ipsec"]
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["virtual private network"]
  - url: https://www.rfc-editor.org/rfc/rfc4364
    title: "RFC 4364, BGP/MPLS IP Virtual Private Networks (IETF)"
    checked: 2026-11-23
    expect: ["vpn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Latency spikes over public internet VPN push a direct-connect review
The retailer's web shop works, but checkout traffic to the on-premises database crosses an IPsec VPN over the public Internet. During a sale the tunnel flaps twice, latency jumps from 20 ms to 140 ms and orders time out. The CIO asks whether a "direct connection" would be better and what it costs. The technician has to compare the available connectivity options and recommend one, including a resilient design.
:::

## Compare site-to-site VPN, direct private links, and cloud gateways

### Option 1: Internet VPN

An IPsec VPN builds an encrypted tunnel across the Internet between your gateway and the provider's virtual private gateway. IPsec (RFC 4301) offers authentication and encryption at the IP layer. In tunnel mode the entire original packet is encapsulated, in transport mode only the payload is protected. Key points:

- Quick to deploy (minutes to hours), low cost, encrypted.
- Performance depends on the Internet path. Bandwidth is limited by the gateway and typically in the range of a gigabit per tunnel on common services.
- Use two tunnels to two provider endpoints and dynamic routing (BGP) for failover.

### Option 2: Dedicated private connection

Providers offer a physical or virtual circuit that bypasses the public Internet. Examples are named differently by each cloud (for example Direct Connect, ExpressRoute or Interconnect), but the concept is the same: a Layer 2 or Layer 3 circuit between your site or colocation cage and the provider's edge.

- Predictable latency and throughput.
- Traffic is private but **not encrypted by default**. Add IPsec or MACsec if policy requires encryption.
- Takes weeks to provision and has a recurring port or circuit cost.
- Often uses a carrier's MPLS network behind the scenes. MPLS VPNs (RFC 4364) separate customers by virtual routing and forwarding (VRF) instances.

### Option 3: Private endpoints and service links

A **private endpoint** exposes a platform service (for example object storage or a database) with a private IP address inside your VPC, so traffic never touches the public Internet. A **VPC peering** link joins two VPCs and routes between them, but is not transitive: if A peers with B and B with C, A cannot reach C through B. A **transit gateway** is a hub that connects many VPCs and VPNs and removes the full-mesh peering problem.

### Option 4: Connectivity from the user's side

Remote users reach SaaS directly over the Internet, which is why many companies add a **secure access service edge (SASE)** or **secure web gateway** instead of backhauling to the head office. **Zero trust network access (ZTNA)** gives each user a per-application tunnel instead of broad network access.

### Comparing the options

| Option | Latency | Encrypted | Setup time | Cost | Best for |
|---|---|---|---|---|---|
| Internet VPN | Variable | Yes | Hours | Low | Small sites, backup path, start-up |
| Dedicated circuit | Stable, low | Not by default | Weeks | High | Databases, large data transfer |
| Private endpoint | Low (inside provider) | Provider network | Minutes | Low | Platform services |
| Peering | Low | Provider network | Minutes | Low | Two VPCs in a small design |
| Transit gateway | Low | Provider network | Minutes | Per attachment | Many VPCs and sites |

### Routing across the link

Static routes work for one subnet each way. Dynamic routing with BGP (RFC 4271) advertises prefixes automatically and lets you prefer one path. Typical design: primary dedicated circuit with a higher BGP preference (local preference) and a VPN as the backup. Remember to set the **MTU**: an IPsec tunnel reduces it, and a maximum segment size clamp of about 1350 to 1400 bytes avoids stalled connections.

## Balance cost, encryption, and deterministic WAN throughput

The architect proposes a dedicated circuit as primary, with the existing VPN as backup:

```
Head office router  ==== dedicated circuit (BGP AS 65010) ====  Cloud gateway
                    ---- IPsec VPN (backup, BGP AS 65010)  ----
```

Configuration idea on an edge router (Cisco-style, simplified):

```
router bgp 65010
 neighbor 169.254.10.1 remote-as 64512
 neighbor 169.254.10.1 route-map PREFER-CIRCUIT in
 neighbor 169.254.20.1 remote-as 64512
route-map PREFER-CIRCUIT permit 10
 set local-preference 200
```

The circuit neighbor gets local preference 200, while the VPN neighbor keeps the default of 100, so the circuit wins as long as the session is up. When the circuit fails, BGP withdraws its routes and traffic shifts to the VPN within seconds.

To verify the path on a Linux host in the cloud:

```
$ traceroute -n 192.168.5.20
 1  10.20.2.1  0.4 ms
 2  169.254.10.1  1.1 ms
 3  192.168.5.20  3.2 ms
```

Hop 2 is the link address of the dedicated circuit. After a failover test, hop 2 would show the VPN tunnel address instead and latency would rise.

Before ordering, the team checks: bandwidth needed (the nightly backup alone is 800 GB), whether a colocation provider is nearby, the lead time and whether the policy requires encryption on the circuit. Data classified as confidential gets IPsec over the circuit.

### Cost and decision factors

Compare options on more than price per month. Ask how much data moves each day, whether the application is chatty (many small round trips suffer from latency), what the recovery time must be if the link fails, and whether a compliance rule demands that traffic never touches the public Internet. A database replica that sends 800 GB nightly is a good match for a dedicated circuit, because per-gigabyte transfer fees are usually lower on it. A development environment used by ten engineers is a good match for a VPN. Measure before you decide: run `ping` and `iperf3` across the existing VPN at peak time and record latency, jitter and throughput so the business case rests on numbers.

```
$ iperf3 -c 192.168.5.20 -t 10
[ ID] Interval        Transfer     Bitrate         Retr
[  5] 0.00-10.00 sec   412 MBytes   346 Mbits/sec   87
```

A high retransmission count (`Retr`) on a VPN path suggests loss or an MTU mismatch, which is evidence for a better path.

Verify BGP ASN assignments, redundant cross-connects in separate carrier facilities, and failover timers before migrating latency-sensitive workloads from IPsec VPNs to dedicated interconnects.

:::predict Why does a team still run IPsec over a dedicated private cloud interconnect?
A private direct link avoids the public internet and stabilizes latency, but adding IPsec provides end-to-end payload encryption across carrier infrastructure.
:::

:::warning Avoid relying on a single cloud link without failover routing
- **Assuming a dedicated circuit is encrypted.** Private does not mean encrypted.
- **Single circuit, single provider.** A backhoe or carrier outage drops it. Plan a second path.
- **Expecting VPC peering to be transitive.** Use a transit gateway when many networks must talk.
- **Forgetting MTU and MSS.** Tunnel overhead causes hangs on large transfers.
- **Overlapping prefixes.** BGP cannot fix two sites with the same subnet.
- **Backhauling SaaS traffic.** Sending Microsoft 365 or similar traffic through the data center adds latency without benefit.
:::

:::exam-lens Pick cloud connectivity options for SLA, throughput, and security
- Choose between VPN, direct connection, peering and private endpoints from requirements (cost, latency, speed of deployment, privacy).
- Explain that dedicated links are private but may need encryption added.
- Identify the purpose of a transit gateway and the non-transitive nature of peering.
- Describe site-to-site versus client VPN in a cloud scenario.
- Use a primary and a backup path with dynamic routing.

Key takeaways:

- Internet VPNs are quick and encrypted but share the Internet's unpredictability.
- Dedicated circuits deliver stable performance and need separate encryption if required.
- Private endpoints keep service traffic off the public Internet, and transit gateways simplify hub-and-spoke designs.
- BGP preference lets a circuit be primary and a VPN be backup.
- Plan unique address ranges, MTU and redundancy before the circuit is ordered.
:::
