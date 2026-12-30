---
id: oci-l-2.2b
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-2.2]
lang: en
title: "Hybrid Connectivity with Site-to-Site VPN and FastConnect"
summary: "Connect on-premises data centers to OCI using redundant Site-to-Site VPN IPSec tunnels or dedicated FastConnect private and public peering virtual circuits."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/managingIPsec.htm
    title: "Site-to-Site VPN (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Site-to-Site VPN"]
  - url: https://docs.oracle.com/iaas/Content/Network/Concepts/fastconnectoverview.htm
    title: "FastConnect Overview (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["FastConnect Overview"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/managingDRGs.htm
    title: "Dynamic Routing Gateways (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Dynamic Routing Gateways"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Hybrid Data Center Cutover Without Public Internet Exposure
A manufacturing enterprise needs to migrate ERP application servers to OCI while keeping plant-floor MES databases on premises (`172.24.0.0/16`). Security compliance requires predictable low-latency bandwidth that never traverses the public internet for production traffic, plus an encrypted backup path over the internet if the primary fiber circuit fails. Combining OCI FastConnect with Site-to-Site VPN on a shared Dynamic Routing Gateway satisfies both availability and security targets.
:::

## Site-to-Site VPN architecture and redundant tunnels

**OCI Site-to-Site VPN** establishes an encrypted IPSec tunnel over the public internet between your on-premises router or firewall and an OCI **Dynamic Routing Gateway (DRG)**. Every IPSec connection consists of three core objects in OCI:

1. **DRG**: the cloud-side virtual router attached to your VCN (or multiple VCNs).
2. **Customer-Premises Equipment (CPE)**: an OCI logical object storing the public IP address and optional device vendor/shape metadata for your on-premises VPN device.
3. **IPSec Connection**: binds the CPE to the DRG and automatically provisions **two redundant IPSec tunnels** terminating on distinct Oracle VPN headends in separate fault domains or availability domains.

For each tunnel, you configure a shared secret (pre-shared key), IKE version (`IKEv1` or `IKEv2`), and routing mode:

- **BGP dynamic routing**: exchanges VCN and on-premises CIDR prefixes automatically over BGP using private ASNs (`16500` or Oracle's `31898` default depending on configuration, paired with your on-premises ASN) and inside-tunnel `/30` or `/31` BGP peering IPs. BGP detects dead tunnels quickly and fails over automatically.
- **Static routing**: manually specifies on-premises CIDR prefixes in the IPSec connection without running BGP on the CPE.
- **Policy-based vs route-based**: OCI recommends route-based VPNs (using `0.0.0.0/0` encryption domains with BGP or static routes) rather than legacy policy-based multiple phase-2 security associations.

When your CPE sits behind a NAT device on premises, enable NAT Traversal (**NAT-T**, UDP port 4500) alongside IKE (UDP port 500) and ESP (IP protocol 50).

## FastConnect dedicated private connectivity

**OCI FastConnect** provides a dedicated, private, high-bandwidth, low-latency network connection between your on-premises network and OCI without traversing the public internet. FastConnect terminates on a **DRG** for VCN connectivity or directly onto Oracle's public services network edge.

| Attribute | Site-to-Site VPN | FastConnect |
|---|---|---|
| Transport path | Public internet (encrypted via IPSec) | Dedicated private physical circuit (unencrypted by default; optional MACsec or VPN over FastConnect) |
| Typical bandwidth | Up to several hundred Mbps per tunnel | High-capacity dedicated port speeds (for example, 1 Gbps, 10 Gbps, 100 Gbps, 400 Gbps) |
| Latency consistency | Subject to internet routing jitter | Predictable low latency with SLA options |
| Provisioning speed | Minutes via Console/CLI | Days to weeks depending on partner/carrier cross-connects |
| Routing protocol | BGP or static routing | BGP required |
| Peering types | Private VCN traffic via DRG | **Private peering** (VCNs via DRG) and **Public peering** (OCI public services) |

### FastConnect connection models

Oracle supports three physical models to reach an OCI FastConnect location:

1. **Oracle FastConnect Partner**: connect through an Oracle-partnered network provider or cloud exchange (such as Megaport or Equinix) that already has circuits into OCI.
2. **Third-Party Network Carrier**: procure a dedicated circuit from a telecom carrier that extends into an OCI FastConnect facility.
3. **Colocation with Oracle**: if your equipment sits inside the same colocation facility as an OCI FastConnect location, order a direct physical cross-connect (Letter of Authorization) to Oracle's cage.

### Private peering vs public peering virtual circuits

Once the physical connection or partner circuit is ready, you provision one or more **Virtual Circuits** over it:

- **Private Peering Virtual Circuit**: connects to a **DRG** so on-premises servers reach private IPv4/IPv6 addresses inside your VCNs using BGP. You configure private `/30` or `/31` BGP peering addresses and your on-premises BGP ASN.
- **Public Peering Virtual Circuit**: connects on-premises networks to **public OCI services** (such as Object Storage, Autonomous AI Database public endpoints, or OCI APIs) over the dedicated FastConnect fiber instead of the public internet. Public peering does **not** attach to a DRG or VCN; instead, you advertise your owned public IPv4 prefixes over BGP, and Oracle verifies ownership before advertising OCI public service prefixes back.

:::warning FastConnect is private, not encrypted by default
FastConnect travels over dedicated private circuits rather than the public internet, so traffic is isolated from public routing but not IPSec-encrypted automatically. When compliance mandates wire encryption, enable MACsec on supported physical ports or run IPSec Site-to-Site VPN over a FastConnect Public Peering virtual circuit (or inside private peering).
:::

## FastConnect MTU, BGP tuning, and operational verification

Before switching production traffic onto FastConnect or Site-to-Site VPN, validate Layer 3 path characteristics and BGP advertisement behavior:

- **MTU and MSS clamping**: FastConnect supports 1500-byte standard MTU (and 9000-byte jumbo frames on supported private peering configurations when end-to-end infrastructure supports it). Site-to-Site VPN IPSec encapsulation adds header overhead, so keep ICMP Type 3 Code 4 (Fragmentation Needed) permitted and set TCP MSS clamping (typically around 1387 bytes or lower depending on encryption cipher overhead) on the CPE to avoid black-holed large packets.
- **BGP ASN and prefix limits**: OCI's default DRG BGP ASN is `31898` for commercial regions. Ensure your on-premises router does not advertise `0.0.0.0/0` unintentionally unless you deliberately plan to force all cloud internet egress back through on-premises firewalls, and verify your VCN subnet route tables route on-premises CIDRs to the DRG.
- **Tunnel verification**: even when only Tunnel 1 carries active traffic, verify both IPSec tunnels report `UP` and BGP `ESTABLISHED` in the OCI Console or CLI before closing your maintenance window. If your on-premises firewall uses asymmetric path checks, configure identical route preferences or active-passive BGP metrics (AS-path prepending) so return traffic follows the expected tunnel.

## Designing redundant hybrid failover

A single FastConnect circuit or a single VPN tunnel creates a single point of failure. For production workloads, follow Oracle's redundancy guidelines:

- **Dual FastConnect circuits**: terminate two virtual circuits on **diverse FastConnect locations** or separate physical routers/partners whenever available, using BGP local preference or AS-path prepending to steer active/active or active/passive traffic.
- **FastConnect + Site-to-Site VPN backup**: attach both FastConnect private peering and a Site-to-Site VPN IPSec connection to the **same DRG**. Because BGP on FastConnect and BGP on Site-to-Site VPN advertise the same on-premises CIDR, FastConnect naturally wins when healthy (or via shorter AS path / higher preference), and traffic fails over automatically to the encrypted IPSec tunnels if the FastConnect link drops.

:::predict A company needs to back up 20 TB of on-premises database archives to OCI Object Storage daily over a dedicated 10 Gbps FastConnect link without touching the public internet. Which virtual circuit type fits best without routing through a VCN?
A **Public Peering Virtual Circuit**. Public peering provides direct private connectivity over FastConnect to Oracle public services like Object Storage without passing through a VCN or DRG. (Alternatively, private peering through a DRG and hub VCN Service Gateway can reach Object Storage using private IPs.)
:::

## Provisioning CPE and IPSec VPN via OCI CLI

Automate hybrid onboarding by registering the CPE public IP, creating the IPSec connection with two tunnels on the DRG, and listing tunnel statuses.

```bash
# 1. Create the Customer-Premises Equipment (CPE) object
oci network cpe create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --ip-address 203.0.113.50 \
  --display-name hq-firewall-cpe

# 2. Create an IPSec connection linking the CPE to the DRG
oci network ip-sec-connection create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --cpe-id ocid1.cpe.oc1.iad.examplecpe \
  --drg-id ocid1.drg.oc1.iad.exampledrg \
  --static-routes '["172.24.0.0/16"]' \
  --display-name hq-to-ashburn-vpn

# 3. Inspect both auto-created IPSec tunnels (VPN headend IPs and status)
oci network ip-sec-tunnel list \
  --ipsc-id ocid1.ipsecconnection.oc1.iad.exampleipsc \
  --output table

# 4. List FastConnect virtual circuits in the compartment
oci network virtual-circuit list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --output table
```

After creating the IPSec connection, retrieve the two Oracle VPN headend public IP addresses and pre-shared keys using `oci network ip-sec-tunnel list` and `oci network ip-sec-psk get`. Configure both tunnels on your on-premises firewall so failover occurs automatically if one Oracle headend undergoes maintenance.

:::exam-lens What 1Z0-1072-26 tests on hybrid connectivity
Know that **Site-to-Site VPN** creates **two redundant IPSec tunnels** over the internet between a **CPE** and a **DRG**, supporting BGP or static routes. Contrast **FastConnect Private Peering** (VCN private IPs via DRG) with **Public Peering** (OCI public services like Object Storage over FastConnect using verified public prefixes), remember the three FastConnect models (Partner, Carrier, Colocation), and recognize pairing **FastConnect with Site-to-Site VPN** on the same DRG for resilient failover.
:::
