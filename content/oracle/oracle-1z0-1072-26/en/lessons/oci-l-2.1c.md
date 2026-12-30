---
id: oci-l-2.1c
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-2.1]
lang: en
title: "VCN Route Tables and Core Gateways"
summary: "Configure VCN route tables with longest-prefix matching and select between Internet Gateway, NAT Gateway, Service Gateway, and Dynamic Routing Gateway."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/managingroutetables.htm
    title: "VCN Route Tables (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["VCN Route Tables"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/managingIGs.htm
    title: "Internet Gateway (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Internet Gateway"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/NATgateway.htm
    title: "NAT Gateway (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["NAT Gateway"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/servicegateway.htm
    title: "Access to Oracle Services: Service Gateway (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Service Gateway"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/managingDRGs.htm
    title: "Dynamic Routing Gateways (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Dynamic Routing Gateways"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Private App Tier Outbound Patching and Object Storage Backup
An insurance analytics platform deploys web load balancers in a public subnet, Python batch workers in a private subnet, and nightly database backups targeting OCI Object Storage. Security policy forbids public IP addresses on the batch and database subnets, forbids routing Object Storage backups over the public internet, and requires private IP reachability back to the corporate headquarters data center. Choosing the right OCI gateway for each subnet route table ensures traffic stays on the exact path policy requires.
:::

## How VCN route tables evaluate traffic

Every subnet in a VCN associates with **exactly one VCN route table** (if you do not select a custom table, it inherits the VCN's Default Route Table). Route tables determine where packets go when they leave the VCN or cross to another network; you do **not** add a route rule for local VCN-to-VCN subnet traffic because OCI routes intra-VCN traffic automatically.

Each route rule contains a **destination CIDR block** (or an Oracle Services Network service CIDR label for a Service Gateway) and a **target** (gateway, LPG, or private IP). When a packet leaves a VNIC toward an address outside the VCN, OCI evaluates the subnet's route table using **longest prefix match**:

- Suppose a route table contains both `0.0.0.0/0` targeting a NAT Gateway and `10.50.0.0/16` targeting a Dynamic Routing Gateway.
- A packet destined for `10.50.12.40` matches `10.50.0.0/16` because `/16` is more specific than `/0`.
- A packet destined for `198.51.100.10` matches `0.0.0.0/0` and exits through the NAT Gateway.

Route rules only apply to outbound traffic leaving the subnet toward external targets (plus special ingress route tables attached to gateways for transit routing). You cannot point two conflicting rules at the exact same destination CIDR inside one VCN route table.

## Choosing between the four core VCN gateways

OCI provides four primary gateways at the VCN edge, each designed for a distinct traffic direction and trust boundary.

| Gateway | Traffic direction | Target subnet type | Public IP required on instance? | Primary use case |
|---|---|---|---|---|
| **Internet Gateway (IGW)** | Bidirectional (inbound and outbound) | Public subnet | Yes (VNIC public IP) | Public web servers, bastion hosts, public load balancers |
| **NAT Gateway** | Outbound only (blocks unsolicited inbound) | Private subnet | No (uses NAT Gateway public IP) | OS package updates, calling external SaaS APIs from private nodes |
| **Service Gateway (SGW)** | Private path to Oracle Services Network | Private or public subnet | No | Private access to OCI Object Storage, Autonomous AI Database, Streaming |
| **Dynamic Routing Gateway (DRG)** | Bidirectional private/hybrid routing | Private or public subnet | No | Site-to-Site VPN, FastConnect, Remote VCN Peering, multi-VCN transit |

### Internet Gateway (IGW)

An **Internet Gateway** connects the VCN edge to the public internet for resources that hold public IP addresses in a public subnet. A VCN can have **only one Internet Gateway**. You route `0.0.0.0/0` to the IGW in the public subnet's route table. Even with an IGW route, an instance in that public subnet cannot send or receive internet traffic unless its VNIC has an ephemeral or reserved public IP and security rules allow the ports.

### NAT Gateway

A **NAT Gateway** enables instances in a **private subnet** (which have no public IPs) to initiate outbound connections to the internet for software patches, container image pulls, or third-party webhooks while blocking any unsolicited inbound connections from the internet. By default, OCI assigns an ephemeral public IP to the NAT Gateway, or you can attach a **reserved public IP** when external partners require a predictable egress address for IP whitelisting. A NAT Gateway also includes a **Block Traffic** switch so administrators can pause all outbound internet access instantly during an incident without deleting route rules.

### Service Gateway (SGW)

A **Service Gateway** gives VCN resources private access to public Oracle Cloud Infrastructure services without passing traffic through an Internet Gateway or traversing the public internet. In your route table, you select a **Service CIDR Label** as the destination instead of a numeric CIDR block:

- **`OCI <region> Object Storage`**: routes only Object Storage traffic over Oracle's private network fabric.
- **`All <region> Services In Oracle Services Network`**: routes traffic for Object Storage, Autonomous AI Database, Container Registry, and other regional Oracle Services Network endpoints over the private fabric.

Using `All <region> Services In Oracle Services Network` prevents data exfiltration over the internet while allowing private instances to call OCI APIs, pull images from OCIR, and stream backups to Object Storage. Because a Service Gateway also supports an optional **route table association** on the gateway itself, you can pair it with transit routing for on-premises backups.

### Dynamic Routing Gateway (DRG)

A **Dynamic Routing Gateway (DRG)** acts as a virtual router connecting your VCN to external private networks. Unlike IGW, NAT Gateway, and Service Gateway (which live inside a single VCN), a DRG is a standalone regional resource attached to one or more VCNs. You attach a DRG to connect:

- On-premises networks via **Site-to-Site VPN** or **FastConnect**.
- VCNs in other OCI regions via **Remote Peering Connections (RPCs)**.
- Multiple VCNs in the same region for hub-and-spoke transit routing.

:::warning Combining NAT Gateway and Service Gateway in the same private route table
If a private subnet has `0.0.0.0/0 -> NAT Gateway` and no Service Gateway route rule, connections to Object Storage still exit to the public internet through the NAT Gateway. Always add an explicit route rule for `All <region> Services In Oracle Services Network -> Service Gateway` so Oracle service traffic stays on the private OCI backbone.
:::

:::predict A private subnet has a route rule `0.0.0.0/0 -> IGW`. Will instances in that private subnet reach the internet?
No. Instances in a private subnet cannot receive public IP addresses, and an Internet Gateway requires each communicating VNIC to have a public IP. Outbound internet access from a private subnet requires a NAT Gateway.
:::

## Interactive lab: gateway selection decision tree

Walk through the gateway selection decisions for the insurance analytics platform to verify which OCI gateway matches each traffic flow.

```oca-lab
{
  "id": "oci-l-2-1c-gateway-decision",
  "type": "branch",
  "title": "Select the right OCI VCN gateway for each workload",
  "prompt": "Route each traffic requirement in the analytics VCN to the appropriate OCI gateway without breaking security boundaries.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "Ticket 1: Nightly database backups in a private subnet must upload 500 GB snapshots to OCI Object Storage without traversing the public internet. Which gateway should the private route table target?",
      "choices": [
        {
          "label": "Service Gateway targeting All <region> Services In Oracle Services Network (or OCI <region> Object Storage)",
          "next": "step2",
          "verdict": "best",
          "outcome": "Private Oracle backbone path selected",
          "explain": "A Service Gateway keeps Object Storage traffic inside Oracle's private network fabric without requiring public IPs or internet routing."
        },
        {
          "label": "NAT Gateway targeting 0.0.0.0/0",
          "verdict": "avoid",
          "outcome": "Exits via public internet",
          "explain": "A NAT Gateway sends traffic over the public internet to Object Storage public endpoints instead of keeping it private."
        },
        {
          "label": "Internet Gateway targeting 0.0.0.0/0",
          "verdict": "avoid",
          "outcome": "Blocked on private subnet",
          "explain": "Private subnet VNICs cannot have public IPs, so an Internet Gateway cannot carry their traffic."
        }
      ]
    },
    "step2": {
      "prompt": "Ticket 2: Private Python batch workers need outbound HTTPS access to download packages from an external vendor repository, with zero unsolicited inbound connections allowed. Which gateway applies?",
      "choices": [
        {
          "label": "NAT Gateway with 0.0.0.0/0 in the private subnet route table",
          "next": "step3",
          "verdict": "best",
          "outcome": "Outbound-only internet access configured",
          "explain": "A NAT Gateway allows private subnet resources to initiate outbound connections while blocking unsolicited inbound internet traffic."
        },
        {
          "label": "Service Gateway targeting Object Storage",
          "verdict": "avoid",
          "outcome": "Reaches Oracle services only",
          "explain": "A Service Gateway only reaches Oracle Services Network endpoints, not external third-party internet repositories."
        }
      ]
    },
    "step3": {
      "prompt": "Ticket 3: Internal risk dashboards in the private subnet must exchange traffic with servers in the corporate on-premises data center (192.168.0.0/16) over an encrypted tunnel. Which gateway belongs in the route table?",
      "choices": [
        {
          "label": "Dynamic Routing Gateway (DRG) targeting 192.168.0.0/16",
          "verdict": "best",
          "outcome": "Hybrid private routing enabled",
          "explain": "A DRG terminates Site-to-Site VPN and FastConnect connections for private hybrid traffic between OCI VCNs and on-premises networks."
        },
        {
          "label": "Local Peering Gateway (LPG)",
          "verdict": "avoid",
          "outcome": "VCN-to-VCN in same region only",
          "explain": "An LPG only connects two VCNs in the same OCI region and does not terminate on-premises VPN or FastConnect links."
        }
      ]
    }
  }
}
```

## Creating gateways and route tables with OCI CLI

Create the gateways inside the VCN, look up the regional service OCID for the Service Gateway, and bind the route rules into separate public and private route tables.

```bash
# 1. Create an Internet Gateway for the public subnet
oci network internet-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name clinic-igw \
  --is-enabled true

# 2. Create a NAT Gateway for private outbound patching
oci network nat-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name clinic-natgw

# 3. Discover available Oracle Services Network CIDR labels in the region
oci network service list --all --output table

# 4. Create a Service Gateway using the All Services OCID from step 3
oci network service-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name clinic-sgw \
  --services '[{"serviceId":"ocid1.service.oc1.iad.exampleallservices"}]'

# 5. Create a private route table combining NAT GW, Service GW, and DRG
oci network route-table create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name app-private-rt \
  --route-rules '[
    {"destination":"0.0.0.0/0","destinationType":"CIDR_BLOCK","networkEntityId":"ocid1.natgateway.oc1.iad.example"},
    {"destination":"all-iad-services-in-oracle-services-network","destinationType":"SERVICE_CIDR_BLOCK","networkEntityId":"ocid1.servicegateway.oc1.iad.example"},
    {"destination":"192.168.0.0/16","destinationType":"CIDR_BLOCK","networkEntityId":"ocid1.drg.oc1.iad.example"}
  ]'
```

Notice the two `destinationType` values in the route table JSON: `CIDR_BLOCK` for IPv4 prefixes (IGW, NAT Gateway, DRG, LPG, private IP) and `SERVICE_CIDR_BLOCK` for Service Gateway rules. After updating a route table, associate it with the target subnet (`oci network subnet update --rt-id <route-table-ocid>`).

:::exam-lens What 1Z0-1072-26 tests on route tables and gateways
Know the exact mapping between subnet type, gateway, and traffic direction: **IGW** for bidirectional public subnet access, **NAT Gateway** for private subnet outbound-only internet access, **Service Gateway** for private Oracle Services Network access (such as Object Storage) without internet exposure, and **DRG** for on-premises VPN/FastConnect and remote peering. Always verify longest-prefix match when multiple CIDR rules overlap in a single route table.
:::
