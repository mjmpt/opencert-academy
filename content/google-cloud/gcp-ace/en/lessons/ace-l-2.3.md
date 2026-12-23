---
id: ace-l-2.3
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.3]
lang: en
title: "VPC networks, subnets and IP addressing"
summary: "Design and create custom-mode VPC networks and subnets, reserve IP addresses and use Private Google Access."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks (Google Cloud)"
    checked: 2026-11-23
    expect: ["auto mode", "custom mode"]
  - url: https://cloud.google.com/vpc/docs/private-google-access
    title: "Private Google Access (Google Cloud)"
    checked: 2026-11-23
    expect: ["private google access"]
  - url: https://cloud.google.com/compute/docs/regions-zones
    title: "Regions and zones (Google Cloud)"
    checked: 2026-11-23
    expect: ["region", "zone"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A new production environment needs a network. The company has an on-premises range of 10.0.0.0/8 partly in use, expects to run workloads in two regions and wants VMs without public IPs that can still reach Google APIs. The default network in the new project uses auto-created subnets that overlap parts of the on-premises range. You replace it with a planned design.
:::

## VPC design, subnets and IP planning

### VPC basics

A **Virtual Private Cloud (VPC) network** is a global, software-defined network in a project. Unlike some clouds, a Google Cloud VPC is **global**: one network can have subnets in many regions, and VMs in different regions on the same VPC can communicate over internal IPs without extra routing. **Subnets** are **regional**, and each subnet has a primary IPv4 range and optionally secondary ranges (used for GKE Pods and Services). A subnet's range can be expanded but not shrunk.

### Auto mode and custom mode

| Mode | What it does | Use |
|---|---|---|
| Auto mode | Creates one subnet per region automatically from a fixed block (10.128.0.0/9) | Quick tests only |
| Custom mode | You create each subnet and choose its ranges | Production and any hybrid setup |

Auto mode ranges can overlap with on-premises or other VPCs, which blocks peering and VPN. Production designs use custom mode. An auto mode network can be converted to custom mode, and the change cannot be reversed. Google also creates a `default` network in new projects unless an organization policy skips it, and it comes with permissive firewall rules, so most organizations delete it.

### IP addresses

- **Internal IPs** come from subnet ranges. They can be ephemeral or reserved static.
- **External IPs** are public. They can be ephemeral or reserved static, and are billed. VMs without one can use Cloud NAT for outbound internet access.
- Some addresses in each subnet are reserved: the network address, the default gateway, the second-to-last address and the broadcast address, which means the first and the last two usable-looking addresses are not available to VMs.
- **Alias IP ranges** let one VM interface hold several IPs, which GKE uses for Pods.

### Private Google Access

A VM without an external IP cannot reach Google APIs over the internet. Turning on **Private Google Access** on its subnet lets those VMs reach Google APIs and services using internal routing. It is a setting on the subnet, not on the VM, and it is the reason a locked-down VM can still reach Cloud Storage or Artifact Registry. For private access to specific Google or partner services, **Private Service Connect** provides endpoints inside your VPC.

### Planning ranges

Plan ranges as a table before creating anything. Keep ranges non-overlapping with on-premises, other VPCs that you might peer with, and each other. Leave room to grow: a /24 holds about 250 VMs, a GKE cluster may need secondary ranges of /14 or larger depending on Pod counts.

## Build custom-mode subnets cleanly

Create the custom VPC and two regional subnets with Private Google Access, flow logs and a secondary range for GKE:

```bash
gcloud compute networks create retail-vpc --subnet-mode=custom --bgp-routing-mode=global

gcloud compute networks subnets create app-eu4 --network=retail-vpc \
  --region=europe-west4 --range=10.20.0.0/20 \
  --enable-private-ip-google-access --enable-flow-logs \
  --secondary-range=pods=10.64.0.0/14,services=10.68.0.0/20

gcloud compute networks subnets create app-eu1 --network=retail-vpc \
  --region=europe-west1 --range=10.21.0.0/20 \
  --enable-private-ip-google-access
```

Check, reserve an address and expand a subnet that has filled up:

```bash
gcloud compute networks subnets list --network=retail-vpc
gcloud compute addresses create ingress-ip --region=europe-west4
gcloud compute networks subnets expand-ip-range app-eu4 --region=europe-west4 --prefix-length=19
```

Delete the unsafe `default` network, after you confirm nothing uses it:

```bash
gcloud compute firewall-rules list --filter="network:default" --format="value(name)" | xargs -r gcloud compute firewall-rules delete -q
gcloud compute networks delete default
```

The same network in Terraform:

```hcl
resource "google_compute_network" "retail" {
  name                    = "retail-vpc"
  auto_create_subnetworks = false
  routing_mode            = "GLOBAL"
}

resource "google_compute_subnetwork" "app_eu4" {
  name                     = "app-eu4"
  region                   = "europe-west4"
  network                  = google_compute_network.retail.id
  ip_cidr_range            = "10.20.0.0/20"
  private_ip_google_access = true
}
```

### A range plan

| Purpose | Range | Region |
|---|---|---|
| App subnet | 10.20.0.0/20 | europe-west4 |
| App subnet | 10.21.0.0/20 | europe-west1 |
| GKE Pods | 10.64.0.0/14 | europe-west4 |
| GKE Services | 10.68.0.0/20 | europe-west4 |
| On-premises | 10.0.0.0/16 | not in Google Cloud |

None of these overlap, which keeps VPN and peering possible later.

### Reading a network plan like an administrator

When you review a design, check four things. The first is **overlap**: list every range, including on-premises, partner and other VPCs, and confirm none collide. The second is **headroom**: for each subnet estimate the number of VMs, internal load balancer addresses and GKE nodes, and multiply by the growth you expect over two years. The third is **placement**: subnets in the regions where workloads run, with a second region for recovery. The fourth is **egress**: decide how private VMs reach the internet (Cloud NAT) and Google APIs (Private Google Access or Private Service Connect).

Two details cause exam errors. Internal DNS works inside a VPC without any setup: each VM gets a name like `web-tool.europe-west4-a.c.ecom-web-dev-4822.internal`, and Cloud DNS can add private zones for your own names. And the VPC routes between subnets automatically, so VMs in `europe-west4` and `europe-west1` can reach each other when firewall rules allow it, and traffic between regions uses Google's backbone.

For GKE, use VPC-native clusters with secondary ranges named in the subnet. Pods then get routable alias IPs, which lets firewall rules and flow logs see Pod addresses. A subnet with `purpose=PRIVATE` is a normal subnet, while special purposes exist for proxy-only subnets used by Envoy-based load balancers and for Private Service Connect.

Flow logs deserve a mention. Turning on VPC Flow Logs for a subnet samples traffic records for troubleshooting and security analysis, at a cost proportional to volume. Enable them on sensitive subnets with a sampling rate and metadata choices that balance cost and detail, and send them to a sink that your security team owns.

## Operational gotchas to watch for

- **Keeping the default network.** It has broad rules and overlapping ranges. Replace it.
- **Using auto mode for production.** Overlap with on-premises breaks hybrid links.
- **Planning /24 for everything.** GKE and large clusters can exhaust a small range, and shrinking is not possible.
- **Forgetting Private Google Access.** Private VMs then fail to reach Cloud Storage or Artifact Registry.
- **Assuming subnets are global.** Subnets are regional, while the VPC is global.
- **Releasing a reserved static IP in use by a DNS record.** Track reservations.

:::warning VPC networks are global, subnets are regional
A single Google Cloud VPC spans the entire globe automatically with zero extra routing appliances between regions, while each subnet belongs to **one region** and hosts VMs across any zone within that region. Plan non-overlapping CIDR ranges across every subnet that might ever peer with on-premises or other VPCs.
:::

:::predict Two teams create custom-mode VPCs using the default `10.128.0.0/20` subnet range in `us-central1` because it looked harmless in their lab notes. Later they try to configure **VPC Network Peering**. What happens?
Peering fails immediately because subnet IP ranges **cannot overlap** between peered VPC networks. Re-IP one VPC before peering, or reserve unique non-overlapping CIDR blocks in a central IPAM sheet before creating subnets.
:::

Remember **auto-mode VPCs** are convenient for quick prototypes but risk CIDR collisions in enterprise environments because they assign the same predefined ranges in every region. Always choose **custom-mode VPCs** for real environments, and document secondary IP ranges reserved for GKE Pods and Services.

:::exam-lens What the exam tests
- Choose custom mode over auto mode and explain why.
- Know that VPCs are global and subnets are regional.
- Use Private Google Access so VMs without external IPs reach Google APIs.
- Create networks, subnets and reserved addresses with gcloud.
- Plan non-overlapping ranges for hybrid and peering.
:::
