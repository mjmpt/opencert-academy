---
id: pca-l-1.3
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.3]
lang: en
title: "Designing networks: VPC, Shared VPC, peering, Private Service Connect and load balancing"
summary: "How to design Google Cloud networks: global VPCs and subnets, firewall policies, routes, Shared VPC for central control, VPC Network Peering, Private Service Connect, and choosing a load balancer."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks (Google Cloud)"
    checked: 2026-11-24
    expect: ["vpc"]
  - url: https://cloud.google.com/vpc/docs/shared-vpc
    title: "Shared VPC (Google Cloud)"
    checked: 2026-11-24
    expect: ["shared vpc"]
  - url: https://cloud.google.com/vpc/docs/vpc-peering
    title: "VPC Network Peering (Google Cloud)"
    checked: 2026-11-24
    expect: ["peering"]
  - url: https://cloud.google.com/vpc/docs/private-service-connect
    title: "Private Service Connect (Google Cloud)"
    checked: 2026-11-24
    expect: ["private service connect"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview"
    checked: 2026-11-24
    expect: ["load balancer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-team landing zone separates network admin from app projects
A bank is setting up Google Cloud for 30 application teams. The security team wants one central team to own networking, firewall rules and connections to the data centers. Application teams want their own projects and freedom to deploy. A payments partner exposes a service that must be consumed privately, without going over the internet, and the bank's own API must be published to partners the same way. The architect must design a network that gives central control, team autonomy and private connectivity.
:::

## Design VPCs, Shared VPC, peering, Private Service Connect, and load balancing

### VPC basics on Google Cloud

A **VPC network** in Google Cloud is a **global** resource: one VPC can have subnets in many regions, and instances in different regions talk over Google's backbone without extra gateways. **Subnets** are regional and define IP ranges (primary and secondary ranges, the latter used by GKE pods and services). Routing is handled by system-generated routes, custom static routes and dynamic routes learned by **Cloud Router** via BGP. **Private Google Access** lets VMs without external IP addresses reach Google APIs.

### Firewall rules and policies

VPC firewall rules allow or deny traffic per network, using targets (network tags or service accounts), sources, protocols and ports. **Firewall policies** group rules and can be applied at the **organization or folder level** (hierarchical firewall policies) or to networks (global and regional network firewall policies). Hierarchical policies let the central security team enforce rules that projects cannot override, such as blocking certain ports organization-wide, while delegating other decisions with a "go to next" action.

### Shared VPC

**Shared VPC** lets a **host project** own a VPC network that **service projects** attach to. Network administrators manage subnets, routes, firewall policies and hybrid connections in the host project; application teams create VMs, GKE clusters and serverless connectors in their service projects using the shared subnets they are granted (`compute.networkUser` on specific subnets). This gives central control with team autonomy and is the usual enterprise pattern.

### VPC Network Peering

**VPC Network Peering** connects two VPC networks (same or different organizations) so they exchange subnet routes privately. It is non-transitive (A peered with B and B with C does not connect A to C), the IP ranges must not overlap, and each side keeps its own firewall rules. Peering suits connecting a few networks with full mutual reachability.

### Private Service Connect

**Private Service Connect (PSC)** lets a consumer reach a service through an **endpoint** with an internal IP address in the consumer's own VPC. It works for Google APIs, Google-managed services and **published services** of other organizations (a producer exposes a service attachment behind an internal load balancer). Unlike peering, PSC exposes only the service, not whole networks, and overlapping IP ranges are not a problem. It is the preferred pattern for consuming and publishing services privately between organizations.

### Load balancer choice

| Need | Load balancer |
|---|---|
| Global HTTP(S) with one anycast IP, CDN, Cloud Armor | Global external Application Load Balancer |
| Regional HTTP(S) for data residency or regional rules | Regional external Application Load Balancer |
| Internal HTTP(S) between services | Internal Application Load Balancer |
| TCP or UDP, preserve client IP, non-HTTP protocols | External or internal passthrough Network Load Balancer |
| TCP with TLS offload at the proxy | Proxy Network Load Balancer |

Application Load Balancers work at layer 7; Network Load Balancers at layer 4. Many questions turn on global versus regional and external versus internal.

### Container networking

GKE clusters should be **VPC-native** (alias IPs from secondary ranges), often private (nodes without external IPs), with Gateway or Ingress to create load balancers. Plan IP ranges for nodes, pods and services early, because they are hard to change later.

### Planning IP addresses

Address planning is the network decision that is hardest to change later. Reserve non-overlapping ranges for every region, environment and on-premises site before the first subnet is created, leave room for growth, and plan GKE pod and service ranges, which use many addresses. Keep the plan in one place (an IPAM tool or a shared document) and allocate ranges through the network team. Overlapping ranges block peering, complicate hybrid routing and force NAT workarounds that make troubleshooting slow.

```oca-walkthrough
{
  "id": "pca-l-1-3-shared-vpc-flow",
  "mode": "flow",
  "platform": "Google Cloud Networking",
  "title": "Global LB into Shared VPC and Private Service Connect",
  "caption": "Traffic enters globally at the edge and flows privately across host and service projects.",
  "trademark": "Illustrative architecture schematic aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud, BigQuery, GKE, Cloud Run, Pub/Sub, Dataflow, and Cloud Interconnect are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "nodes": [
    {
      "id": "glb",
      "label": "Global External LB",
      "sub": "Anycast IP + Armor"
    },
    {
      "id": "host",
      "label": "Shared VPC Host",
      "sub": "Central subnets/FW"
    },
    {
      "id": "svc",
      "label": "Service Project",
      "sub": "App GKE / Cloud Run"
    },
    {
      "id": "psc",
      "label": "Private Service Connect",
      "sub": "Managed API endpoint"
    }
  ],
  "steps": [
    {
      "label": "1. Edge ingress",
      "note": "Global Application Load Balancer terminates TLS and filters attacks with Cloud Armor.",
      "activeNodes": [
        "glb"
      ]
    },
    {
      "label": "2. Host VPC routing",
      "note": "Central network team owns subnets, firewalls, and Cloud Router in the host project.",
      "activeNodes": [
        "host"
      ]
    },
    {
      "label": "3. App workloads",
      "note": "Application teams deploy workloads in attached service projects using shared subnets.",
      "activeNodes": [
        "svc"
      ]
    },
    {
      "label": "4. Private managed API access",
      "note": "Private Service Connect reaches Google APIs and partner services privately without public IPs.",
      "activeNodes": [
        "psc"
      ]
    }
  ]
}
```

## Route service-to-service traffic privately without overlapping CIDRs

The bank's design:

1. **Organization structure**: a networking folder with a host project `net-prod-host` and `net-nonprod-host`; application projects in team folders.
2. **Shared VPC**: `vpc-prod` with subnets per region and per team (`snet-payments-ew1`, `snet-lending-ew1`), each team granted `networkUser` only on its subnets.
3. **Firewall**: a hierarchical firewall policy at the organization blocks inbound SSH and RDP from the internet and allows IAP ranges for admin access; network firewall policies in the host project define allowed east-west flows using service accounts.
4. **Hybrid**: Cloud Interconnect to the data centers terminates in the host project with Cloud Router (covered in the hybrid lesson).
5. **Partner service**: a **PSC endpoint** in `vpc-prod` targets the payment partner's service attachment, so applications reach it at `10.20.0.5` with no internet path.
6. **Bank API for partners**: published with a PSC service attachment behind an internal Application Load Balancer, so partners consume it privately from their own VPCs.

Creating a PSC endpoint to a published service:

```bash
gcloud compute addresses create psc-partner-pay \
  --region=europe-west1 --subnet=snet-psc-ew1 --addresses=10.20.0.5
gcloud compute forwarding-rules create psc-partner-pay \
  --region=europe-west1 --network=vpc-prod --address=psc-partner-pay \
  --target-service-attachment=projects/partner-prod/regions/europe-west1/serviceAttachments/pay-api
```

Application teams deploy freely in their projects, while the network team keeps control of addressing, routing, firewalls and external connections.

Allocate non-overlapping RFC 1918 CIDR blocks via a central IPAM plan before creating host and service projects so future acquisitions and hybrid links connect cleanly without renumbering.

:::predict Why do large enterprises often prefer Shared VPC over full-mesh VPC peering?
Shared VPC centralizes firewall, subnet, and hybrid routing control in a host project while avoiding peering limits and non-transitive routing complexity.
:::

:::warning Avoid relying on VPC Network Peering for transitive multi-hop routing
- **One VPC per project for 30 teams.** It multiplies connections and rules. Use Shared VPC for central control.
- **Peering to share a single service between organizations.** It exposes whole networks and fails with overlapping ranges. Use Private Service Connect.
- **Expecting transitive peering.** It does not exist. Design hub patterns with PSC, VPN or Network Connectivity Center.
- **Small IP ranges for GKE.** Pods and services run out of addresses. Plan secondary ranges generously.
- **Project-level firewall rules for organization-wide policies.** Teams can change them. Use hierarchical firewall policies.
- **The wrong load balancer type.** Global versus regional and layer 7 versus layer 4 matter; match them to requirements.
:::

:::exam-lens Select the right Google Cloud network topology for team boundaries
- Design global VPCs, regional subnets, routes and firewall policies, including hierarchical policies.
- Choose Shared VPC for central network control with service projects.
- Choose VPC Network Peering or Private Service Connect for private connectivity.
- Pick the right Cloud Load Balancing product.
- Plan GKE networking (VPC-native, private clusters, IP ranges).

Key takeaways:

- Google Cloud VPCs are global; subnets are regional.
- Shared VPC centralizes networking while teams keep their own projects.
- Peering connects networks; Private Service Connect exposes services privately without network merging.
- Hierarchical firewall policies enforce organization-wide rules.
- Load balancer choice follows scope (global or regional), exposure (external or internal) and layer.
:::
