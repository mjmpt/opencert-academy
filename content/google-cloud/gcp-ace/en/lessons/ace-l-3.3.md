---
id: ace-l-3.3
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.3]
lang: en
title: "Managing networks: Shared VPC, peering and Private Service Connect"
summary: "Share networks across projects with Shared VPC, connect VPCs with peering, publish services privately and troubleshoot connectivity."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/shared-vpc
    title: "Shared VPC (Google Cloud)"
    checked: 2026-11-23
    expect: ["shared vpc", "host project"]
  - url: https://cloud.google.com/vpc/docs/vpc-peering
    title: "VPC Network Peering (Google Cloud)"
    checked: 2026-11-23
    expect: ["peering"]
  - url: https://cloud.google.com/vpc/docs/private-google-access
    title: "Private Google Access (Google Cloud)"
    checked: 2026-11-23
    expect: ["private google access"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
The retailer now has twelve projects across three departments, and each created its own VPC. Overlapping ranges block a planned peering, firewall rules differ by team, and the network engineer cannot see traffic across projects. Leadership wants one centrally managed network that application teams use without owning it, plus a private connection to a partner's service.
:::

## Shared VPC, peering and Private Service Connect

### Shared VPC

**Shared VPC** lets an organization connect resources from several projects to one VPC network that lives in a **host project**. The projects that use it are **service projects**. Subnets belong to the host project's network, and resources in service projects, such as VMs and GKE clusters, get internal IPs from those subnets. Central network and security engineers manage subnets, firewall rules, routes and VPN in the host project, and application teams create resources in their own service projects, with their own billing, IAM and quotas.

Requirements and roles:

| Item | Detail |
|---|---|
| Needs an organization | Shared VPC is available only inside an organization |
| Shared VPC Admin | `roles/compute.xpnAdmin`, enables the host project and attaches service projects |
| Subnet-level access | `roles/compute.networkUser` on a subnet or the host project lets a service project user use it |
| One host per service project | A service project attaches to exactly one host project |
| Host project cannot be a service project | The roles are exclusive |

Subnet-level `networkUser` grants are the least-privilege design: the finance team may use only the finance subnets, even though the network is shared.

### VPC Network Peering

**VPC Network Peering** connects two VPC networks, in the same or different projects or organizations, over internal IPs, using Google's network without gateways. Both sides must create a peering for it to become active. Key rules:

- Peered subnets must not overlap.
- Peering is **not transitive**. If A peers with B and B peers with C, A cannot reach C through B.
- Each network keeps its own firewall rules and routes, and custom routes are exchanged only if you enable import and export.
- Peering has limits on the number of peerings and on forwarding rules, which matter in large designs.

### Choosing between sharing and peering

| Need | Choose |
|---|---|
| Central control of one network used by many teams | Shared VPC |
| Connect independently owned networks (partners, other business units) | VPC peering |
| Publish one service to many consumers without exposing the network | Private Service Connect |
| Reach Google APIs privately | Private Google Access or a Private Service Connect endpoint |

### Private Service Connect

**Private Service Connect (PSC)** exposes a service through an **endpoint** with an internal IP in the consumer's VPC. The producer publishes a **service attachment**. Consumers connect without peering and without overlap concerns, since traffic is network-address translated. PSC can also reach Google APIs and managed services such as Cloud SQL with private addresses.

### Connectivity testing and flow data

**Network Intelligence Center** includes Connectivity Tests, Network Topology and Performance Dashboard. VPC Flow Logs, firewall rules logging and packet mirroring give evidence for troubleshooting and security.

## Connect projects without overlapping CIDRs

Create the host project and attach two service projects. You need the Shared VPC Admin role at the organization or folder:

```bash
gcloud compute shared-vpc enable net-hub-prod
gcloud compute shared-vpc associated-projects add ecom-web-prod-4821 --host-project=net-hub-prod
gcloud compute shared-vpc associated-projects add fin-app-prod-5530 --host-project=net-hub-prod
```

Let a team use only its own subnet:

```bash
gcloud compute networks subnets add-iam-policy-binding fin-eu4 \
  --project=net-hub-prod --region=europe-west4 \
  --member="group:finance-devs@retail.example" --role="roles/compute.networkUser"
```

Create a VM in a service project on the shared subnet by giving the full subnet path:

```bash
gcloud compute instances create fin-report-1 --project=fin-app-prod-5530 --zone=europe-west4-a \
  --subnet=projects/net-hub-prod/regions/europe-west4/subnetworks/fin-eu4 --no-address
```

For GKE in a service project, the GKE service agent and Google APIs service account also need `roles/compute.networkUser` and `roles/container.hostServiceAgentUser` in the host project.

Peer two independent VPCs. The command must be run on both sides:

```bash
gcloud compute networks peerings create to-partner --network=retail-vpc \
  --peer-project=partner-prod-1 --peer-network=partner-vpc \
  --import-custom-routes --export-custom-routes
# the partner runs the mirror command from their project
gcloud compute networks peerings list --network=retail-vpc
```

Publish an internal service with Private Service Connect. The producer creates a service attachment, and the consumer creates an endpoint:

```bash
gcloud compute service-attachments create orders-api \
  --region=europe-west4 --producer-forwarding-rule=orders-ilb-fr \
  --connection-preference=ACCEPT_MANUAL --consumer-accept-list=partner-prod-1=5 \
  --nat-subnets=psc-nat-subnet

gcloud compute addresses create orders-endpoint-ip --region=europe-west4 --subnet=partner-subnet
gcloud compute forwarding-rules create orders-endpoint --region=europe-west4 \
  --network=partner-vpc --address=orders-endpoint-ip \
  --target-service-attachment=projects/ecom-web-prod-4821/regions/europe-west4/serviceAttachments/orders-api
```

Check effective routes and firewalls of a VM, which is a quick view when a connection fails:

```bash
gcloud compute networks get-effective-firewalls retail-vpc
gcloud compute routes list --filter="network:retail-vpc" --format="table(name,destRange,nextHopGateway,nextHopPeering,priority)"
```

### Troubleshooting order

1. Do the source and destination share a VPC, a peering or a Shared VPC attachment?
2. Do ranges overlap? Peering and VPN will not work if they do.
3. Is there a route? Check effective routes.
4. Does a firewall rule allow the flow in the right direction?
5. Is the service listening, and does the health check agree?

### Migrating twelve project networks to one

The retailer cannot flip a switch. A realistic plan has four steps. First, inventory ranges in every project and pick a non-overlapping plan for the new host project, using ranges that also avoid the on-premises data center. Second, build the host project network with custom subnets, firewall baselines (deny by default, IAP and health check allows) and Cloud NAT. Third, move workloads gradually: VMs cannot change networks in place, so create new instances or managed instance group templates on the shared subnets, shift traffic through the load balancer and delete the old ones. GKE clusters are re-created in the shared subnets with secondary ranges. Fourth, remove the old project VPCs and, where an old network must stay for a while, peer it with the shared VPC as a temporary bridge, as long as ranges do not overlap.

Centralization also changes responsibilities. The network team owns subnets, routes and firewall rules, so application teams must ask for a rule to open a port. Solve that with a self-service process: a repository of Terraform for firewall rules reviewed by the network team, with service-account targets so that teams open ports only for their own workloads. Use organization policy constraints such as `compute.restrictSharedVpcSubnetworks` and `compute.restrictVpcPeering` to stop projects from creating unplanned connections.

```oca-walkthrough
{
  "id": "ace-l-3-3-shared-vpc-psc",
  "mode": "flow",
  "platform": "Google Cloud VPC",
  "title": "Shared VPC host/service project routing flow",
  "caption": "How a central host project shares subnets with multiple service projects while keeping firewall governance centralized.",
  "trademark": "Illustrative browser simulation based on Google Cloud documentation. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage, and Cloud IAM are trademarks of Google LLC. OpenCert Academy is not affiliated with or endorsed by Google.",
  "nodes": [
    {
      "id": "host",
      "label": "Host Project",
      "sub": "net-hub-prod (VPC + FW)"
    },
    {
      "id": "sub",
      "label": "Shared Subnet",
      "sub": "europe-west1 /22"
    },
    {
      "id": "svc",
      "label": "Service Project",
      "sub": "ecom-web-prod-4821"
    },
    {
      "id": "psc",
      "label": "Private Service Connect",
      "sub": "Private Google/Partner APIs"
    }
  ],
  "steps": [
    {
      "label": "1. Central Host Project",
      "note": "Network admins own VPCs, subnets, Cloud Router, Cloud NAT, and Firewall rules in one host project.",
      "activeNodes": [
        "host"
      ]
    },
    {
      "label": "2. Share Subnets",
      "note": "Grant compute.networkUser on specific subnets to each service project's team or service agents.",
      "activeNodes": [
        "sub"
      ]
    },
    {
      "label": "3. Deploy Workloads",
      "note": "Application teams deploy VMs and GKE clusters inside their own service project attached to the shared subnet.",
      "activeNodes": [
        "svc"
      ]
    },
    {
      "label": "4. Reach Managed APIs",
      "note": "Private Service Connect provides private endpoint IPs to Google or third-party services without VPC peering transitivity limits.",
      "activeNodes": [
        "psc"
      ]
    }
  ]
}
```

## Operational gotchas to watch for

- **Assuming peering is transitive.** Connect every pair or use a hub with proxy or VPN.
- **Granting `networkUser` on the whole host project.** Prefer subnet-level grants.
- **Overlapping ranges.** They block peering and hybrid links, and cannot be fixed without recreating subnets.
- **Forgetting the second side of a peering.** The state stays INACTIVE until both sides exist.
- **Using Shared VPC without an organization.** It is not available.
- **Missing GKE service agent roles.** Cluster creation fails with permission errors in the host project.

:::warning VPC Network Peering is non-transitive
If VPC A peers with VPC B, and VPC B peers with VPC C, VMs in VPC A **cannot** reach VMs in VPC C through VPC B automatically. Either peer A directly with C, use **Private Service Connect** for managed APIs, or route through a dedicated network appliance/hub architecture.
:::

:::predict Five application teams each need their own Google Cloud project for clean IAM and billing separation, yet one central network team wants full control over all subnets, Cloud NAT, and firewall rules. Which architecture matches?
**Shared VPC**. Create a central **host project** holding the VPC and subnets, attach each team's project as a **service project**, and grant `roles/compute.networkUser` only on the specific subnets each team needs.
:::

Remember that VPC peering requires **non-overlapping CIDR blocks** across connected networks. Document subnet assignments in a shared IPAM sheet before creating new development or staging VPCs.

:::exam-lens What the exam tests
- Choose Shared VPC, peering or Private Service Connect from the requirement.
- Name the roles for Shared VPC administration and for subnet use.
- State peering limits: overlap, non-transitivity and two-sided creation.
- Troubleshoot reachability with routes, firewalls and Connectivity Tests.
- Recognise when Private Google Access or PSC replaces public paths.
:::
