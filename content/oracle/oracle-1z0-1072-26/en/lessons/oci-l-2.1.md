---
id: oci-l-2.1
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-2.1]
lang: en
title: "VCNs, Subnets, CIDR Sizing, and Reserved IPs"
summary: "Design Virtual Cloud Networks, size IPv4 CIDR blocks, choose between regional and AD-specific or public and private subnets, and account for OCI's three reserved subnet addresses."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/overview.htm
    title: "Networking Overview (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Networking Overview"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/managingVCNs_topic-Overview_of_VCNs_and_Subnets.htm
    title: "VCN and Subnet Management (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["VCN and Subnet Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Hospital Portal VCN Redesign
A regional clinic group is migrating an electronic health record portal to Oracle Cloud Infrastructure in `us-ashburn-1`. Their previous test deployment placed every compute node in a single `/24` AD-specific public subnet, leaving no room for multi-AD failover and exposing database interfaces to public IP assignment. Before the production cutover window opens on Sunday, you must segment the VCN into non-overlapping public and private regional subnets and verify exact address capacity for a `/26` application tier.
:::

## VCN architecture and CIDR block planning

A **Virtual Cloud Network (VCN)** is a customizable, software-defined private network that lives inside a single OCI region. When you create a VCN, you assign one or more contiguous IPv4 Classless Inter-Domain Routing (CIDR) blocks, and you can optionally enable IPv6. OCI supports IPv4 VCN CIDR blocks sized from `/16` (65,536 addresses) down to `/30` (4 addresses). Although OCI lets you assign public IPv4 space if you own it, standard practice uses private RFC 1918 ranges (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`).

Never reuse CIDR ranges across VCNs or on-premises networks that might ever connect. An overlapping CIDR block works while a VCN stands alone, then breaks routing when you later add a Dynamic Routing Gateway, Local Peering Gateway, or Site-to-Site VPN. Document an address allocation plan across regions, environments, and on-premises sites before launching the first instance.

You can attach multiple non-overlapping CIDR blocks to a single VCN, and you can add or modify CIDR blocks after creation when workloads outgrow the initial range. Each VCN also includes three default resources created automatically:

- **Default Route Table**: initially contains no route rules until you add gateways and destination CIDRs.
- **Default Security List**: includes starter stateful rules allowing inbound SSH (TCP port 22), specific ICMP traffic, and all outbound traffic.
- **Default DHCP Options**: provides DNS configuration (`Internet and VCN Resolver` by default) for instances in the VCN.

:::warning Avoid modifying default VCN objects for production tiers
Keep the Default Route Table and Default Security List untouched or locked down, and create dedicated route tables and security controls per subnet tier. Modifying the default security list to open an application port affects every subnet that forgets to specify a custom security list.
:::

## Regional vs AD-specific subnets and public vs private access

Within a VCN, you carve out **subnets** using non-overlapping subsets of the VCN's CIDR blocks. Every Compute instance VNIC, Load Balancer, or database system resides inside a specific subnet and receives an IP address from that subnet's range. Two architectural choices define every OCI subnet: **geographic scope** and **access type**.

| Subnet property | Option A | Option B | Operational impact |
|---|---|---|---|
| Geographic scope | **Regional** (recommended) | **AD-specific** | Regional subnets span all Availability Domains in the region so instances can fail over across ADs within one subnet; AD-specific subnets restrict resources to a single AD. |
| Access type | **Public subnet** | **Private subnet** | Public subnets allow VNICs to hold public IP addresses; private subnets prohibit public IP assignment on any VNIC (`prohibitPublicIpOnVnic: true`). |
| Internet reachability | Public subnet + IGW | Private subnet + NAT GW | A public subnet still cannot reach the internet without an Internet Gateway and route rule; private subnets use a NAT Gateway for outbound-only access. |
| Subnet CIDR immutability | Sized up front | Expanded via new subnet | You cannot resize an existing subnet's IPv4 CIDR block after creation, so leave address headroom or create an additional subnet. |

In multi-AD regions, Oracle recommends **regional subnets** for nearly all workloads. With a regional subnet, a single CIDR block supports web servers in Availability Domain 1, Availability Domain 2, and Availability Domain 3, and all three share the same route table and subnet security lists. You cannot convert an existing AD-specific subnet into a regional subnet later.

Remember that subnet **public vs private** status is a property set at creation time that controls whether VNICs inside that subnet may receive public IP addresses. Making a subnet public does not automatically expose instances to the internet; traffic still requires a public IP on the VNIC, a route table entry pointing to an Internet Gateway, and security rules permitting the flow. Conversely, if a subnet is private, OCI blocks anyone from assigning a public IP to any VNIC inside it, enforcing defense in depth for database and internal application tiers.

## OCI reserved IP addresses and CIDR math

Every IPv4 subnet in OCI reserves **three IP addresses** for internal networking functions. Because OCI reserves three addresses per subnet rather than two (traditional broadcast networking) or five (some other clouds), exam questions frequently test exact usable host counts.

1. **First IP address** (for example, `.0` in `/24` or `/26`): reserved as the **network address**.
2. **Second IP address** (for example, `.1` in `/24` or `/26`): reserved as the **default gateway address** for the subnet.
3. **Last IP address** (for example, `.255` in `/24` or `.63` in `/26`): reserved as the **network broadcast address**.

The remaining addresses are assignable to VNIC private IPs, load balancers, and managed endpoints. To calculate assignable IPv4 addresses in any OCI subnet with prefix `/n`, subtract 3 from `2^(32-n)`.

| Subnet mask | Total IPv4 addresses | Reserved by OCI | Assignable IPs | Typical role |
|---|---|---|---|---|
| `/24` | 256 | 3 | 253 | Large application or Kubernetes worker tier |
| `/26` | 64 | 3 | 61 | Mid-sized regional database or DMZ tier |
| `/28` | 16 | 3 | 13 | Small Load Balancer or bastion subnet |
| `/30` | 4 | 3 | 1 | Minimal point-to-point or single-endpoint subnet |

Work through `10.20.4.0/26` step by step. A `/26` prefix leaves 6 host bits (`32-26`), which yields `2^6 = 64` total addresses from `10.20.4.0` through `10.20.4.63`. OCI reserves `10.20.4.0` (network), `10.20.4.1` (default gateway), and `10.20.4.63` (broadcast). Subtracting those 3 reserved addresses leaves **61 assignable IP addresses**, starting at `10.20.4.2` and ending at `10.20.4.62`.

:::predict A subnet uses CIDR `10.20.4.128/28` in OCI. How many assignable IP addresses does it provide, and what is the first usable IP?
A `/28` block has 4 host bits (`32-28`), yielding `2^4 = 16` total addresses from `.128` through `.143`. OCI reserves `.128` (network), `.129` (default gateway), and `.143` (broadcast), leaving 13 assignable IP addresses (`16-3`) from `10.20.4.130` through `10.20.4.142`.
:::

## Interactive lab: OCI /26 subnet capacity check

Use the exercise below to verify the exact capacity and usable host boundaries for the clinic portal's `/26` application subnet (`10.20.4.0/26`). The calculation reflects the three-address reservation rule documented in OCI VCN and Subnet Management.

```oca-lab
{
  "id": "oci-l-2-1-subnet-cidr",
  "type": "subnet",
  "title": "Calculate usable IPv4 capacity in an OCI /26 subnet",
  "prompt": "The hospital application tier uses 10.20.4.0/26 as an OCI regional subnet. Determine the assignable IP count and first/last usable addresses.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "cidr": "10.20.4.0/26",
  "questions": [
    {
      "field": "usable",
      "label": "Assignable IPv4 addresses",
      "answer": "61",
      "explain": "A /26 subnet contains 64 total addresses (2^6). OCI reserves 3 addresses per subnet, leaving 61 assignable IPs."
    },
    {
      "field": "first",
      "label": "First assignable IPv4 address",
      "answer": "10.20.4.2",
      "explain": "OCI reserves the first address (10.20.4.0) for the network and the second address (10.20.4.1) for the default gateway."
    },
    {
      "field": "last",
      "label": "Last assignable IPv4 address",
      "answer": "10.20.4.62",
      "explain": "The block ends at 10.20.4.63, which OCI reserves as the broadcast address, making 10.20.4.62 the last assignable IP."
    }
  ]
}
```

## Provisioning VCNs and subnets via OCI CLI

In automated deployments, administrators create VCNs and regional subnets with explicit DNS labels and public-IP restrictions using the `oci network` CLI namespace. Notice how `--prohibit-public-ip-on-vnic true` enforces a private subnet, while omitting `--availability-domain` creates a regional subnet.

```bash
# Create a regional VCN with CIDR 10.20.0.0/16
oci network vcn create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --display-name clinic-prod-vcn \
  --cidr-blocks '["10.20.0.0/16"]' \
  --dns-label clinicprod

# Create a regional public subnet (prohibit-public-ip-on-vnic is false)
oci network subnet create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name web-public-subnet \
  --cidr-block 10.20.1.0/26 \
  --dns-label webpub \
  --prohibit-public-ip-on-vnic false

# Create a regional private subnet for the application tier
oci network subnet create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --display-name app-private-subnet \
  --cidr-block 10.20.4.0/26 \
  --dns-label apppriv \
  --prohibit-public-ip-on-vnic true
```

When DNS labels are enabled on both the VCN (`clinicprod`) and the subnet (`apppriv`), OCI assigns internal FQDNs in the format `<hostname>.<subnet_dns_label>.<vcn_dns_label>.oraclevcn.com`. DNS labels cannot exceed 15 alphanumeric characters, must start with a letter, and cannot be changed once assigned.

After creating a VCN, confirm its CIDR blocks and subnets before provisioning compute or database resources:

```bash
oci network vcn list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --output table

oci network subnet list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.exampleuniqueID \
  --output table
```

If an existing VCN runs short of address space, you can append a secondary non-overlapping CIDR block with `oci network vcn add-vcn-cidr` without recreating existing subnets. However, existing subnets keep their original CIDR boundaries, so new capacity must be allocated into new subnets carved from the added VCN CIDR block.

:::exam-lens What 1Z0-1072-26 tests on VCNs and subnets
Expect scenario questions on selecting **regional subnets** over AD-specific subnets for multi-AD resilience, distinguishing **public vs private subnets** (`prohibitPublicIpOnVnic`), preventing **CIDR overlap** across VCNs and on-premises networks, and calculating usable IPs using OCI's **3-address reservation rule** (`.0`, `.1`, and the last broadcast address). Also know that existing subnet CIDRs cannot be resized after creation, whereas additional non-overlapping CIDR blocks can be added to a VCN.
:::
