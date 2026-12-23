---
id: pca-l-2.1
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-2.1]
lang: en
title: "Configuring hybrid and multicloud network topologies"
summary: "How to connect Google Cloud to on-premises and other clouds: Dedicated and Partner Interconnect, Cross-Cloud Interconnect, HA VPN, Cloud Router and BGP, Network Connectivity Center hub-and-spoke designs, and redundancy for SLAs."
origin: ai-draft
sources:
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview"
    checked: 2026-11-24
    expect: ["interconnect"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview"
    checked: 2026-11-24
    expect: ["ha vpn"]
  - url: https://cloud.google.com/network-connectivity/docs/network-connectivity-center/concepts/overview
    title: "Network Connectivity Center overview"
    checked: 2026-11-24
    expect: ["network connectivity center"]
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks"
    checked: 2026-11-24
    expect: ["vpc"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Global branch rollout requires redundant hybrid cloud routing
A manufacturing company has two data centers in Germany, 40 factories across Europe, an analytics platform on Google Cloud, and an ERP system that a recent acquisition runs on another public cloud. The factories send sensor data to Google Cloud; the analytics team needs ERP data from the other cloud; the data centers host systems that will stay for years. The network team must design connectivity that meets a 99.99 percent availability target for the data center links, works for many small sites, and does not route everything through the data centers.
:::

## Configure Cloud Interconnect, HA VPN, Cloud Router, and BGP

### Connectivity options

| Option | Path | Bandwidth | Notes |
|---|---|---|---|
| Dedicated Interconnect | Your router connects physically to Google's network in a colocation facility | 10 Gbps or 100 Gbps circuits (bundled) | Highest bandwidth; you need presence in a supported facility |
| Partner Interconnect | Through a supported service provider | From 50 Mbps up to tens of Gbps | When you are not in a colocation facility or need smaller capacity |
| Cross-Cloud Interconnect | Dedicated physical link from Google Cloud to another cloud provider | 10 or 100 Gbps | Private, high-bandwidth multicloud |
| HA VPN | IPsec tunnels over the internet | Per tunnel limits; several tunnels for more | 99.99 % SLA when configured with two interfaces and redundant peers |
| Classic VPN | Legacy IPsec | Lower | Prefer HA VPN for new designs |

All of these use **Cloud Router** to exchange routes dynamically with BGP. VLAN attachments connect Interconnect circuits to a VPC through Cloud Router.

### Redundancy for availability SLAs

Interconnect SLAs depend on topology: Google's documentation describes redundant designs (connections in different edge availability domains and metros, with Cloud Routers in more than one region) for 99.9 and 99.99 percent availability. HA VPN reaches its 99.99 percent SLA only with both gateway interfaces used and redundant tunnels. Single connections have no such SLA. When the requirement says "99.99 %", choose the documented redundant topology.

### Network Connectivity Center

**Network Connectivity Center (NCC)** is a hub-and-spoke model for connectivity. **Spokes** can be VPN tunnels, Interconnect attachments, router appliances (for example SD-WAN devices) and VPC networks; the **hub** connects them so sites can reach each other and Google Cloud through Google's network. NCC is useful when many sites or VPCs need to communicate without building a mesh of individual connections, and for site-to-site data transfer over Google's backbone.

### Multicloud

Options for connecting to other clouds: Cross-Cloud Interconnect for high-bandwidth private links, HA VPN to the other cloud's VPN gateways for smaller needs, and private service publishing (Private Service Connect) for specific services. Data transfer costs apply on both clouds, so place processing where the data is.

### Routing and design choices

- **Dynamic routing mode** of a VPC (regional or global) decides whether Cloud Routers advertise and learn routes for all regions or only their own.
- Use **custom route advertisements** to control which prefixes are sent to on-premises.
- Avoid overlapping IP ranges between environments.
- Plan **MTU** consistently (Interconnect supports larger MTUs; VPN reduces effective MTU).

### Choosing between the options

Ask four questions. How much bandwidth do you need now and in two years? Above a few gigabits per second, Interconnect is usually the answer. Is the traffic sensitive to latency and jitter (databases, replication, voice)? Interconnect gives more predictable performance than the internet. Can you reach a colocation facility where Google is present? If yes, Dedicated Interconnect; if not, Partner Interconnect. Do you need encryption on the link? HA VPN encrypts by design; for Interconnect, use MACsec where supported or run HA VPN over Interconnect. Many companies combine options: Interconnect for data centers, HA VPN for small sites and as a backup path.

```oca-walkthrough
{
  "id": "pca-l-2-1-hybrid-flow",
  "mode": "flow",
  "platform": "Hybrid Cloud Connectivity",
  "title": "Redundant hybrid routing over Interconnect and Cloud Router",
  "caption": "Dynamic BGP sessions switch traffic automatically when a carrier path degrades.",
  "trademark": "Illustrative architecture schematic aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud, BigQuery, GKE, Cloud Run, Pub/Sub, Dataflow, and Cloud Interconnect are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "nodes": [
    {
      "id": "onprem",
      "label": "On-Premises DC",
      "sub": "Border routers"
    },
    {
      "id": "ic",
      "label": "Cloud Interconnect",
      "sub": "Dual attachments"
    },
    {
      "id": "cr",
      "label": "Cloud Router",
      "sub": "Dynamic BGP"
    },
    {
      "id": "vpc",
      "label": "Google Cloud VPC",
      "sub": "Regional subnets"
    }
  ],
  "steps": [
    {
      "label": "1. On-prem edge routers",
      "note": "Two redundant routers peer across separate carrier circuits.",
      "activeNodes": [
        "onprem"
      ]
    },
    {
      "label": "2. Dedicated/Partner Interconnect",
      "note": "Private links bypass the public internet for predictable latency and throughput.",
      "activeNodes": [
        "ic"
      ]
    },
    {
      "label": "3. Cloud Router BGP exchange",
      "note": "Learns on-prem prefixes and advertises VPC routes dynamically with failover.",
      "activeNodes": [
        "cr"
      ]
    },
    {
      "label": "4. Private VPC delivery",
      "note": "Global or regional routing delivers packets privately to internal workloads.",
      "activeNodes": [
        "vpc"
      ]
    }
  ]
}
```

## Design dynamic failover across redundant carrier paths

The architect's design:

1. **Data centers**: Dedicated Interconnect at two colocation facilities in Frankfurt and Berlin metros, two connections per metro in different edge availability domains, VLAN attachments to Cloud Routers in `europe-west3` and `europe-west10`, global dynamic routing on the Shared VPC. This follows the documented topology for 99.99 percent.
2. **Factories**: HA VPN from each factory's firewall (two tunnels to the two HA VPN interfaces) registered as spokes in a **Network Connectivity Center** hub, so factories reach Google Cloud directly instead of hairpinning through the data centers.
3. **Other cloud**: Cross-Cloud Interconnect (10 Gbps, redundant) between the acquisition's cloud region and `europe-west3`, with BGP to the other cloud's router.
4. **Routing**: custom advertisements send only Google Cloud prefixes to the factories; on-premises summarizes its ranges.

Creating an HA VPN gateway and Cloud Router for a factory:

```bash
gcloud compute vpn-gateways create havpn-ew3 --network=vpc-prod --region=europe-west3
gcloud compute routers create cr-ew3-vpn --network=vpc-prod --region=europe-west3 --asn=64514
gcloud compute vpn-tunnels create factory17-t0 --region=europe-west3 \
  --vpn-gateway=havpn-ew3 --interface=0 --peer-external-gateway=factory17-gw \
  --peer-external-gateway-interface=0 --router=cr-ew3-vpn --ike-version=2 \
  --shared-secret="<secret-from-secret-manager>"
```

A second tunnel uses interface 1, and BGP sessions are added for both. The factory then appears as a spoke in the NCC hub.

Use two HA VPN tunnels across separate interfaces for a 99.99% SLA, or combine dual Interconnect attachments in separate edge availability domains with BGP MED preferences.

:::predict Which Google Cloud service exchanges dynamic BGP routes between on-premises routers and a VPC?
Cloud Router learns and advertises VPC subnet routes dynamically over Cloud Interconnect or HA VPN using BGP.
:::

:::warning Avoid relying on a single Dedicated Interconnect circuit for mission-critical SLAs
- **One Interconnect connection for a 99.99 % requirement.** It has no such SLA. Use the documented redundant topology.
- **HA VPN with only one tunnel.** It loses the HA SLA. Configure both interfaces.
- **Hairpinning all site traffic through data centers.** It adds latency and load. Use NCC or direct VPN spokes.
- **Overlapping IP ranges with other clouds or acquisitions.** Routing fails. Plan or translate ranges early.
- **Regional dynamic routing when workloads span regions.** Some regions do not learn on-premises routes. Choose global mode when needed.
- **Ignoring egress costs between clouds.** Large transfers can dominate the bill. Process data near where it lives.

- **No monitoring of the hybrid links.** A degraded circuit goes unnoticed until users complain. Alert on BGP session state, link utilization and packet loss for every connection.
:::

:::exam-lens Meet hybrid SLA tiers with HA VPN, Interconnect, and dynamic routing
- Choose Dedicated Interconnect, Partner Interconnect, Cross-Cloud Interconnect or HA VPN from bandwidth, location, privacy and SLA requirements.
- Design redundant topologies for 99.9 and 99.99 percent availability.
- Use Cloud Router and BGP, dynamic routing modes and custom advertisements.
- Use Network Connectivity Center for hub-and-spoke connectivity among many sites.

Key takeaways:

- Interconnect gives private high-bandwidth links; HA VPN gives encrypted links over the internet with a 99.99 % SLA when redundant.
- Cross-Cloud Interconnect connects to other clouds privately.
- Cloud Router exchanges routes by BGP; routing mode and advertisements control reachability.
- Network Connectivity Center connects many sites and VPCs in a hub-and-spoke model.
- Availability SLAs depend on redundant topology.
- Monitor BGP sessions, utilization and loss on every hybrid connection, and test failover between paths.
:::
