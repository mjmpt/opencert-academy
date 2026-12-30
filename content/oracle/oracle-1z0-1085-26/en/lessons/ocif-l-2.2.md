---
id: ocif-l-2.2
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-2.2]
lang: en
title: "Networking fundamentals: VCNs, subnets, route tables, and gateways"
summary: "Learn how OCI Virtual Cloud Networks, public and private regional subnets, OCI's three-IP reservation rule, route tables, and gateways direct network traffic."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/overview.htm
    title: "Networking Overview (Oracle)"
    checked: 2026-12-30
    expect: ["Networking Overview"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/managingVCNs.htm
    title: "VCN and Subnet Management (Oracle)"
    checked: 2026-12-30
    expect: ["VCN and Subnet Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Network provisioning review
An administrator is carving out a new Virtual Cloud Network (`10.10.0.0/16`) for a three-tier corporate portal. The public web subnet needs inbound and outbound internet access, the private application subnet needs outbound internet access only to fetch OS security patches, and the private database subnet must reach OCI Object Storage for backups without ever traversing the public internet. Mapping each subnet to the right OCI gateway prevents accidental public exposure.
:::

## Virtual Cloud Networks (VCNs) and CIDR blocks

A **Virtual Cloud Network (VCN)** is your customizable, software-defined private network inside an OCI region. Like a traditional datacenter network, a VCN defines private IPv4 (and optional IPv6) address spaces, subnets, route tables, firewalls, and gateways.

Key VCN properties to know for `ocif-2.2`:

- **Regional scope**: Every VCN resides within a **single OCI region** and spans all Availability Domains in that region automatically.
- **CIDR address ranges**: You assign one or more non-overlapping RFC 1918 private IPv4 CIDR blocks (such as `10.0.0.0/16` or `172.16.0.0/16`), between `/16` and `/30` in size. If you plan to peer multiple VCNs or connect to on-premises networks, ensure their CIDR blocks do not overlap.
- **Non-overlapping subnets**: You divide the VCN's CIDR block into smaller subnets (for example, `10.10.1.0/24` for web servers and `10.10.2.0/26` for app servers).

Every newly created VCN automatically includes a set of **default virtual network components** so basic connectivity works quickly while keeping customization modular:

- **Default Route Table**: Initially empty (no external gateway routes), allowing intra-VCN routing only until you add Internet, NAT, Service, or Dynamic Routing Gateway rules.
- **Default Security List**: Permits outbound traffic and limited inbound SSH/ICMP inside the VCN; production teams usually replace or tighten default rules immediately.
- **Default DHCP Options**: Supplies DNS resolution inside the VCN (using OCI's Internet and VCN Resolver so instances resolve internal hostnames and public DNS names automatically).

## Public versus private subnets and OCI's 3-IP rule

A **subnet** is a logical subdivision of a VCN. By default, OCI creates **regional subnets**, meaning instances placed in any Availability Domain within the region can attach their Virtual Network Interface Cards (VNICs) to that subnet.

Every subnet is configured at creation as either **public** or **private**:

- **Public subnet**: VNICs created in this subnet may receive a public IPv4 address (optional per instance) and can route traffic via an Internet Gateway.
- **Private subnet**: VNICs created in this subnet **cannot** be assigned public IPv4 addresses (`prohibitPublicIpOnVnic = true`), ensuring instances inside cannot receive direct inbound internet connections.

In every IPv4 subnet, OCI reserves **three IP addresses** for internal infrastructure:

1. **First address** (network address, such as `.0` in `/24` or `/26`).
2. **Second address** (default gateway for the subnet, such as `.1`).
3. **Last address** (network broadcast address, such as `.255` in `/24` or `.63` in `/26`).

Therefore, an OCI subnet with CIDR prefix `/n` provides **`2^(32-n)` minus 3** assignable IPv4 addresses.

| CIDR prefix | Total addresses | OCI reserved | Assignable host IPs | Typical placement |
|---|---|---|---|---|
| `/24` | 256 | 3 | 253 | Large application or Kubernetes node pool |
| `/26` | 64 | 3 | 61 | Mid-sized private app or database tier |
| `/28` | 16 | 3 | 13 | Public Load Balancer or Bastion subnet |
| `/30` | 4 | 3 | 1 | Minimal single-endpoint link |

## Interactive lab: OCI /26 subnet capacity check

Practice applying OCI's three-reserved-IP rule on the `10.10.2.0/26` application subnet from the portal's design review.

```oca-lab
{
  "id": "ocif-l-2-2-subnet-cidr",
  "type": "subnet",
  "title": "Calculate usable IPv4 addresses in an OCI /26 subnet",
  "prompt": "The private application tier uses 10.10.2.0/26 as an OCI regional subnet. Calculate the assignable host capacity and boundary IP addresses.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "cidr": "10.10.2.0/26",
  "questions": [
    {
      "field": "usable",
      "label": "Assignable IPv4 addresses",
      "answer": "61",
      "explain": "A /26 subnet has 6 host bits (2^6 = 64 total addresses). Subtracting OCI's 3 reserved addresses leaves 61 assignable IPs."
    },
    {
      "field": "first",
      "label": "First assignable IPv4 address",
      "answer": "10.10.2.2",
      "explain": "OCI reserves 10.10.2.0 (network) and 10.10.2.1 (default gateway), so 10.10.2.2 is the first assignable IP."
    },
    {
      "field": "last",
      "label": "Last assignable IPv4 address",
      "answer": "10.10.2.62",
      "explain": "The /26 block ends at 10.10.2.63 (reserved broadcast address), making 10.10.2.62 the last assignable IP."
    }
  ]
}
```

## Route tables and OCI VCN gateways

While security rules decide whether packets are permitted, **route tables** decide where packets leaving a subnet travel. Each subnet attaches to **one route table** (default or custom). Traffic destined for IP addresses inside the VCN's own CIDR block routes locally by default without needing an explicit route rule. Traffic leaving the VCN requires a **gateway** and a matching route rule.

OCI provides five primary VCN gateways, each built for a distinct traffic path:

1. **Internet Gateway (IGW)**: Provides bidirectional internet access (inbound and outbound) for resources in a **public subnet** that have public IP addresses. Route rule target: `0.0.0.0/0` -> Internet Gateway.
2. **NAT Gateway (NGW)**: Enables instances in a **private subnet** (which have no public IP addresses) to initiate **outbound** internet connections (for example, downloading OS updates or external APIs) while blocking unsolicited inbound connections from the internet. Route rule target: `0.0.0.0/0` -> NAT Gateway.
3. **Service Gateway (SGW)**: Allows private-subnet resources to access **public OCI services** (such as Object Storage, Autonomous Database endpoints, or Container Registry) **over the private Oracle network backbone** without ever touching the public internet. Route rule target: `All <Region> Services in Oracle Services Network` -> Service Gateway.
4. **Dynamic Routing Gateway (DRG)**: A virtual router attached to a VCN to handle private hybrid and cross-VCN traffic. A DRG connects your VCN to **on-premises networks** (via Site-to-Site VPN or FastConnect) and supports **remote or multi-VCN peering** across regions or between many VCNs.
5. **Local Peering Gateway (LPG)**: Connects two VCNs inside the **same OCI region** over private OCI networking without traversing the internet (note that DRG v2 can also peer multiple local and remote VCNs in a hub-and-spoke topology).

| Traffic requirement | Subnet type | Required OCI gateway | Route destination |
|---|---|---|---|
| Public web server accepting HTTPS from internet users | Public | **Internet Gateway** | `0.0.0.0/0` |
| Private app VM downloading packages from external repos | Private | **NAT Gateway** | `0.0.0.0/0` |
| Private DB backing up to Object Storage without internet | Private | **Service Gateway** | `All <Region> Services in OSN` |
| Corporate office reaching private VCN over VPN or FastConnect | Private (or both) | **Dynamic Routing Gateway (DRG)** | Corporate CIDR (e.g., `192.168.0.0/16`) |
| Two VCNs in the same region exchanging private traffic | Private | **Local Peering Gateway (LPG)** or **DRG** | Peer VCN CIDR |

:::exam-lens NAT Gateway versus Service Gateway
A classic `ocif-2.2` exam trap asks how a private subnet should back up data to **OCI Object Storage**. Even though a **NAT Gateway** can reach Object Storage's public endpoint over the internet, the secure and recommended OCI answer is a **Service Gateway**, because traffic stays entirely inside Oracle's private network backbone and avoids internet routing and egress paths.
:::

:::predict A private subnet contains an application VM that needs both OS updates from an external internet mirror (`0.0.0.0/0`) and private backups to OCI Object Storage. You configure two route rules in the subnet's route table: `0.0.0.0/0` -> NAT Gateway, and `All IAD Services in Oracle Services Network` -> Service Gateway. Which rule wins when the VM uploads a backup to Object Storage in Ashburn?
The **Service Gateway** rule wins. OCI route tables evaluate the **most specific matching prefix** (longest prefix match). The Oracle Services Network CIDR list is far more specific than the `0.0.0.0/0` default route, so Object Storage traffic stays privately on the Oracle backbone via the Service Gateway while external OS repository traffic exits through the NAT Gateway.
:::

:::warning Gateway configuration pitfalls
- **Adding a gateway without updating the subnet route table**: Creating an Internet Gateway or NAT Gateway in the VCN does nothing until you add a matching route rule in the subnet's route table.
- **Confusing subnet public/private flags with security rules**: Placing a VM in a public subnet and routing `0.0.0.0/0` to an IGW still requires a Security List or NSG rule allowing inbound port 443 and assigning a public IP to the VNIC.
:::

By pairing regional subnets with longest-prefix route tables and the exact gateway for each traffic boundary, you keep private tiers unreachable from the public internet while enabling updates, backups, and hybrid connectivity cleanly.
