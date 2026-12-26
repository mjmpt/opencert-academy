---
id: pcse-l-2.3
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-2.3]
lang: en
title: "Establishing private connectivity"
summary: "Design private connectivity across VPCs, Google APIs, and on-premises data centers using Private Google Access, Private Service Connect, HA VPN, Cloud Interconnect, and Cloud NAT."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/private-google-access
    title: "Private Google Access (Google Cloud)"
    checked: 2026-12-08
    expect: ["private google access"]
  - url: https://cloud.google.com/vpc/docs/private-service-connect
    title: "Private Service Connect (Google Cloud)"
    checked: 2026-12-08
    expect: ["private service connect"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["ha vpn"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["cloud interconnect"]
  - url: https://cloud.google.com/nat/docs/overview
    title: "Cloud NAT overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["cloud nat"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An insurance company is migrating core claims workloads to Google Cloud under a strict compliance mandate: zero workloads may have public IP addresses, all traffic between the corporate data center and Google Cloud must be encrypted and redundant, on-premises batch jobs must query BigQuery without traversing the public internet, an external partner's SaaS billing engine hosted in another Google Cloud organization must be consumed privately without VPC peering, and internal VMs still need controlled outbound access to download OS security patches. You must select and configure the right private connectivity pattern for each flow.
:::

## What you need to know

### Private connectivity between VPCs and Google APIs

By default, a VM without an external IP address cannot reach Google APIs (`storage.googleapis.com`, `bigquery.googleapis.com`) unless private access is enabled:

- **Private Google Access (PGA)**: Enabled **per subnet** (`--enable-private-ip-google-access`). Lets VMs with only internal IP addresses reach Google APIs and services using Google's internal routing without leaving Google's network. Traffic goes to `private.googleapis.com` (`199.36.153.8/30`, covering most Google APIs) or `restricted.googleapis.com` (`199.36.153.4/30`, covering only VPC Service Controls supported APIs).
- **Private Google Access for on-premises hosts**: Allows on-premises servers connected via Cloud VPN or Cloud Interconnect to reach Google APIs privately by advertising `199.36.153.8/30` (`private.googleapis.com`) or `199.36.153.4/30` (`restricted.googleapis.com`) over BGP through Cloud Router and configuring on-premises DNS forwarders to resolve `*.googleapis.com` to those virtual IP ranges.
- **Restricted Google Access**: Specifically uses `restricted.googleapis.com` (`199.36.153.4/30`) paired with a VPC Service Controls perimeter so neither VMs nor on-premises hosts can reach unsupported Google APIs or consumer Google services.

### Private Service Connect (PSC)

**Private Service Connect (PSC)** creates private, service-oriented connectivity using **internal IP addresses inside your own VPC**, avoiding VPC Network Peering limitations (like overlapping IP ranges, shared routing tables, or non-transitivity):

- **PSC endpoints for Google APIs**: Deploy an internal IP from your own RFC 1918 subnet (for example `10.50.0.10`) and bind it to the `all-apis` or `vpc-sc` service bundle. Unlike the shared `199.36.153.x` VIPs used by Private Google Access, a PSC endpoint uses your own private IP, supports custom private DNS zones (`p.googleapis.com`), and can be reached cleanly across Cloud VPN, Interconnect, and peered networks without advertising `199.36.153.0/24`.
- **PSC for published services (producer -> consumer)**: A SaaS partner or internal platform team publishes a service behind an internal load balancer via a **Service Attachment**, and consumers connect to it from their VPC via a PSC endpoint or PSC backend. Even if producer and consumer VPCs have **overlapping IP subnets** or belong to **different organizations**, PSC handles NAT translation transparently and provides one-way (consumer-initiated) access without exposing the entire VPC.

### Hybrid connectivity and encryption between data centers and VPC

Connecting corporate data centers to Google Cloud privately uses two primary services:

- **HA VPN**: An IPsec VPN solution backed by a **99.99% SLA** when configured properly with **two redundant interfaces** on a Cloud VPN gateway connected to redundant peer VPN gateways using BGP on **Cloud Router**. HA VPN encrypts all traffic in transit with IPsec (up to 3 Gbps per tunnel across multiple tunnels) and traverses the public internet as an encrypted overlay.
- **Cloud Interconnect**: Provides dedicated physical private connections bypassing the public internet for higher bandwidth (10 Gbps / 100 Gbps Dedicated Interconnect, or 50 Mbps to 50 Gbps Partner Interconnect) and lower latency.
- **Encrypting Cloud Interconnect**: Standard Cloud Interconnect traffic travels over private fiber without IPsec encryption by default. When regulations require encryption in transit across the physical wire, choose either **MACsec for Cloud Interconnect** (link-layer encryption on Dedicated Interconnect) or **HA VPN over Cloud Interconnect** (IPsec tunnels carried inside private Interconnect VLAN attachments for end-to-end encrypted hybrid routing).

### Outbound connectivity with Cloud NAT

When Compute Engine VMs or GKE private nodes have **no external IP addresses**, they cannot initiate outbound connections to external internet endpoints (such as OS update mirrors or third-party payment webhooks).

**Cloud NAT** is a managed, software-defined, distributed NAT service running on Google's virtual networking stack (not a single proxy VM bottleneck):

- **Outbound only for unsolicited traffic**: Cloud NAT translates private source IPs to external NAT IP addresses for outbound connections and permits **only established return packets** back in. External hosts on the internet **cannot initiate** inbound connections to VMs behind Cloud NAT.
- **Regional and per-VPC/subnet**: Configure Cloud NAT on a regional Cloud Router to cover all subnets or selected subnets in that region.
- **Security alignment**: Pair Cloud NAT with VPC firewall egress rules or **Secure Web Proxy** when you also need Layer 7 FQDN filtering (remember Cloud NAT is L3/L4 address translation, not an L7 URL filter).

### Comparing private connectivity options

| Connectivity need | Recommended service | Encryption in transit | Handles overlapping CIDRs |
|---|---|---|---|
| VM without public IP -> Google APIs (simple) | Private Google Access (subnet setting) | TLS over Google backbone | N/A (uses `199.36.153.x` VIPs) |
| VM or on-prem -> Google APIs with custom private IP | Private Service Connect (`vpc-sc` / `all-apis`) | TLS over Google backbone | Yes |
| External SaaS partner or cross-org microservice | Private Service Connect (Service Attachment) | App TLS over private routing | Yes (NAT at PSC boundary) |
| Encrypted hybrid connection over internet | HA VPN (2 interfaces + Cloud Router BGP) | IPsec (99.99% SLA) | No (routed; avoid overlap) |
| High-bandwidth private hybrid link + encryption | HA VPN over Cloud Interconnect or MACsec | IPsec or MACsec | No (routed; avoid overlap) |
| Private VMs needing outbound internet access | Cloud NAT | Application-level (TLS) | N/A (outbound SNAT) |

## How it works in practice

You configure private connectivity for every flow in the insurance company's architecture.

First, enable **Private Google Access** on the regional subnet for private VMs, or better yet, create a **Private Service Connect** endpoint in `claims-vpc` bound to the `vpc-sc` bundle so both VMs and on-premises batch jobs use an internal `10.20.0.5` IP inside a VPC Service Controls perimeter:

```bash
# Reserve an internal IP address for the Private Service Connect endpoint
gcloud compute addresses create psc-google-apis-ip \
  --region=us-central1 \
  --subnet=claims-subnet \
  --addresses=10.20.0.5 \
  --purpose=PRIVATE_SERVICE_CONNECT \
  --project=prod-claims-01

# Create the PSC forwarding rule targeting the vpc-sc API bundle
gcloud compute forwarding-rules create psc-vpcsc-endpoint \
  --global \
  --network=claims-vpc \
  --address=psc-google-apis-ip \
  --target-google-apis-bundle=vpc-sc \
  --project=prod-claims-01
```

Configure a private Cloud DNS zone (`googleapis.com`) pointing `*.googleapis.com` via CNAME to `psc-vpcsc-endpoint.p.googleapis.com` (`10.20.0.5`), and configure the on-premises DNS forwarder to forward `*.googleapis.com` queries to Cloud DNS inbound forwarding IPs.

Second, consume the external partner's billing service privately using a **PSC endpoint** targeting their published Service Attachment URI (avoiding VPC peering and IP overlap completely):

```bash
# Reserve an internal IP for the partner billing PSC endpoint
gcloud compute addresses create psc-partner-billing-ip \
  --region=us-central1 \
  --subnet=claims-subnet \
  --addresses=10.20.0.25 \
  --project=prod-claims-01

# Connect to the partner's published Service Attachment
gcloud compute forwarding-rules create psc-partner-billing \
  --region=us-central1 \
  --network=claims-vpc \
  --address=psc-partner-billing-ip \
  --target-service-attachment=projects/partner-billing-prod/regions/us-central1/serviceAttachments/billing-sa \
  --project=prod-claims-01
```

Third, configure **HA VPN over Cloud Interconnect** (or dual-interface **HA VPN** if starting without fiber) with Cloud Router BGP so all hybrid traffic is encrypted end to end and achieves high availability.

Fourth, create a regional **Cloud Router** and **Cloud NAT** gateway so private VMs can pull OS patches without external IPs:

```bash
# Create a Cloud Router for NAT in us-central1
gcloud compute routers create nat-router-central \
  --network=claims-vpc \
  --region=us-central1 \
  --project=prod-claims-01

# Create a Cloud NAT configuration for all subnets in us-central1
gcloud compute routers nats create claims-cloud-nat \
  --router=nat-router-central \
  --region=us-central1 \
  --nat-all-subnet-ip-ranges \
  --auto-allocate-nat-external-ips \
  --enable-logging \
  --project=prod-claims-01
```

Enable Cloud NAT logging (`--enable-logging`) so outbound connection translations and dropped packets appear in Cloud Logging for auditing.

:::predict A claims batch host resolves `bigquery.googleapis.com` to a public address, although its Cloud Router advertises `199.36.153.4/30` and the VPN is healthy; which evidence should the administrator verify first, and what correction fits the observed failure?
Check the on-premises DNS forwarding and the returned address. The route advertisement proves a path exists for the restricted VIP range, but it does not change DNS answers. Configure the approved forwarding rule so the API name resolves to the restricted VIP, then confirm the host receives that answer and can reach the API through the existing hybrid route.
:::

```oca-lab
{
  "id": "pcse-l-2-3-claims-private-path",
  "type": "branch",
  "title": "Triage the claims data path",
  "prompt": "Use the recorded flow evidence to choose a safe private connectivity correction.",
  "start": "api-dns",
  "nodes": {
    "api-dns": {
      "prompt": "A data center batch host has a healthy HA VPN and Cloud Router advertises 199.36.153.4/30. Its query for bigquery.googleapis.com returns a public address. What should the administrator check next?",
      "choices": [
        {
          "label": "Inspect the on-premises DNS forwarding path and configure the approved Google API name resolution to the restricted VIP.",
          "next": "partner-service",
          "verdict": "best",
          "outcome": "The route and name resolution are checked as separate controls.",
          "explain": "The observed public answer points to DNS configuration. The existing BGP route does not rewrite a DNS response. Correct forwarding first, then verify the private answer and API path."
        },
        {
          "label": "Replace the redundant VPN with Cloud NAT because the host is resolving a public address.",
          "verdict": "avoid",
          "outcome": "The private hybrid route is discarded without fixing the name lookup.",
          "explain": "Cloud NAT provides outbound translation for supported Google Cloud workloads. It does not repair on-premises DNS or provide the required hybrid API route. Keep the healthy VPN and investigate DNS."
        }
      ]
    },
    "partner-service": {
      "prompt": "The partner billing service is published through a service attachment. The consumer and producer both use 10.40.0.0/16, and the consumer needs only this service. Which design should the team review?",
      "choices": [
        {
          "label": "Create a full VPC peering connection and ask the partner to renumber before testing.",
          "verdict": "avoid",
          "outcome": "A broad routed relationship is proposed for one service despite the known overlap.",
          "explain": "The overlapping ranges make ordinary peering unsuitable, and the consumer needs a single published service rather than broad network reachability. Preserve the limited service scope."
        },
        {
          "label": "Have the consumer use a Private Service Connect endpoint for the published attachment and validate the approved service connection.",
          "verdict": "best",
          "outcome": "The consumer receives service-scoped private access across the overlap.",
          "explain": "Private Service Connect is designed for consumer access to a published service and can handle overlapping address ranges at the service boundary. Validate the endpoint and producer approval before application cutover."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Forgetting DNS overrides for `*.googleapis.com` when using Private Google Access or PSC.** Simply enabling Private Google Access on a subnet or advertising `199.36.153.4/30` over Cloud Router does nothing if VMs or on-premises hosts still resolve `storage.googleapis.com` to public Google IPs. Always configure Cloud DNS private zones (`199.36.153.4/30` or the PSC endpoint IP).
- **Assuming Cloud Interconnect is encrypted by default.** Dedicated and Partner Interconnect transmit traffic over private circuits, not encrypted IPsec tunnels. Add **HA VPN over Cloud Interconnect** or **MACsec** whenever encryption in transit over the circuit is mandatory.
- **Using VPC Network Peering to consume an external SaaS partner service.** Peering fails when IP subnets overlap, exposes full subnet routes bilaterally, and eats into peering limits. Use **Private Service Connect** instead.
- **Treating Cloud NAT as an ingress firewall or L7 URL proxy.** Cloud NAT performs outbound SNAT and allows only return traffic for established flows; it does not filter destinations by URL or hostname. Pair with firewall egress rules or Secure Web Proxy for L7 egress control.
- **Configuring only one HA VPN tunnel or static routing.** HA VPN's 99.99% SLA requires **both** interfaces (`0` and `1`) connected to redundant peer gateways using dynamic **BGP** routing on Cloud Router.
:::

:::exam-lens Exam focus
- Know how **Private Google Access**, **Restricted Google Access (`199.36.153.4/30`)**, and **Private Google Access for on-premises hosts** work (including BGP advertisement + DNS resolution).
- Choose **Private Service Connect (PSC)** for consuming published services across overlapping CIDRs/organizations or accessing Google APIs (`vpc-sc` / `all-apis`) via your own private VPC IP.
- Choose **HA VPN** (99.99% SLA, IPsec), **Cloud Interconnect** (dedicated bandwidth), and **HA VPN over Cloud Interconnect** or **MACsec** when both high-bandwidth private connectivity and link/payload encryption are required.
- Use **Cloud NAT** so private VMs without external IPs can initiate outbound connections (for patching or external APIs) without accepting unsolicited inbound connections.
:::

## Summary

- Private Google Access (per-subnet) and Restricted Google Access (`199.36.153.4/30`) let private VMs and on-premises hosts call Google APIs without public internet egress.
- Private Service Connect maps Google API bundles (`vpc-sc`, `all-apis`) and external published services to private IPs in your own VPC, eliminating CIDR overlap and VPC peering sprawl.
- HA VPN delivers 99.99%-SLA IPsec encryption over the internet or on top of Cloud Interconnect VLAN attachments, while MACsec encrypts Dedicated Interconnect links at Layer 2.
- Cloud NAT provides managed outbound-only SNAT for private compute workloads without exposing VMs to inbound internet traffic.
