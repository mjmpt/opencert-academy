---
id: oci-l-2.2
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-2.2]
lang: en
title: "Local and Remote VCN Peering"
summary: "Connect VCNs within the same region via Local Peering Gateways or DRGs, and peer VCNs across OCI regions using Remote Peering Connections over Oracle's private backbone."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/localVCNpeering.htm
    title: "Local VCN Peering using Local Peering Gateways (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Local VCN Peering"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/remoteVCNpeering.htm
    title: "Remote VCN Peering using a Legacy DRG (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Remote VCN Peering"]
  - url: https://docs.oracle.com/iaas/Content/Network/Tasks/managingDRGs.htm
    title: "Dynamic Routing Gateways (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Dynamic Routing Gateways"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Multi-Region Shared Services Peering
A retail organization operates an order-processing VCN (`10.10.0.0/16`) and an inventory VCN (`10.20.0.0/16`) in `us-ashburn-1`, plus a disaster recovery VCN (`10.30.0.0/16`) in `us-phoenix-1`. Engineers initially connected Ashburn VCNs with Local Peering Gateways and expected the Phoenix VCN to reach both Ashburn VCNs through a single peering link. Instead, traffic stops at the first VCN because LPG peering is strictly non-transitive. Choosing between LPGs and DRG peering fixes both same-region and cross-region routing.
:::

## Local VCN peering: LPG vs DRG in the same region

**Local VCN peering** connects two VCNs inside the same OCI region over Oracle's private network without traversing the public internet or requiring public IP addresses. OCI supports two distinct architectures for same-region VCN connectivity:

1. **Local Peering Gateway (LPG)**: a dedicated 1-to-1 peering gateway placed on each VCN.
2. **Dynamic Routing Gateway (DRG v2)**: a centralized virtual router that attaches multiple VCNs in the same region.

| Property | Local Peering Gateway (LPG) | Dynamic Routing Gateway (DRG v2) |
|---|---|---|
| Scope | Same region only | Same region (multi-VCN) and cross-region (via RPC) |
| Topology model | Point-to-point (one LPG per peer relationship) | Hub-and-spoke (one DRG attaches many VCNs) |
| Transitivity | **Non-transitive** between peered VCNs | **Transitive** across attached VCNs via DRG route tables |
| CIDR requirement | Non-overlapping CIDRs required | Non-overlapping CIDRs required for general routing |
| Typical fit | Simple 2-VCN direct link in one region | 3 or more VCNs, shared services hub, or hybrid access |

With LPGs, each peering connection links **one LPG in VCN A** to **one LPG in VCN B**. If VCN A peers with VCN B via an LPG, and VCN B peers with VCN C via another LPG, **VCN A cannot reach VCN C** through VCN B. To build full mesh across `N` VCNs using LPGs alone, you would need `N*(N-1)/2` separate LPG pairs. When connecting three or more VCNs in the same region, Oracle recommends attaching all VCNs to a single **DRG** instead of managing dozens of LPGs.

## Remote VCN peering across OCI regions

**Remote VCN peering** connects two VCNs located in **different OCI regions** (for example, `us-ashburn-1` and `us-phoenix-1`, or `eu-frankfurt-1` and `uk-london-1`) so instances communicate using private IP addresses over Oracle's global private backbone. You cannot use an LPG across regions.

To establish remote VCN peering:

1. Ensure each region has a **DRG** attached to the VCN you want to peer (modern DRG v2 supports remote peering directly without creating a separate legacy DRG).
2. Create a **Remote Peering Connection (RPC)** on the DRG in Region 1 and a second RPC on the DRG in Region 2.
3. Connect the two RPCs from one side by supplying the peer RPC's OCID and region name (cross-tenancy peering also requires matching IAM policies in both tenancies).
4. Update the **VCN subnet route tables** in both VCNs to direct traffic for the peer VCN's CIDR block to the local **DRG**, and verify that DRG route tables import routes from the RPC and VCN attachments.
5. Add **Security List or NSG rules** in both VCNs permitting the required ports from the peer VCN's CIDR (NSG-to-NSG source references do not cross peering boundaries; use the remote VCN or subnet CIDR block instead).

:::warning Peering fails or breaks when VCN CIDR blocks overlap
Before connecting an LPG or an RPC, verify that the CIDR blocks of both VCNs do not overlap. Even if only a single `/24` subnet inside a `/16` VCN overlaps with another VCN, OCI rejects or breaks the peering connection.
:::

## Cross-tenancy peering and IAM requirements

Both local peering (LPG) and remote peering (RPC) work across **different OCI tenancies** as well as within the same tenancy. When peering VCNs owned by two separate tenancies, one tenancy acts as the **requestor** and the other acts as the **acceptor**:

- **Acceptor tenancy**: creates an IAM policy using `Define tenancy`, `Endorse group`, and `Admit` statements. Specifically, the acceptor admits the requestor group to associate with and connect to the acceptor's LPG or RPC (`Admit group <requestor_group> of tenancy <requestor> to associate local-peering-gateways in compartment <comp>` or `remote-peering-connections`).
- **Requestor tenancy**: writes `Define tenancy <acceptor>` and `Endorse group <requestor_group> to associate local-peering-gateways in tenancy <acceptor>` (or `remote-peering-connections`) before running the `connect` operation.

Without matching `Endorse` and `Admit` IAM policies in both tenancies, the peering handshake returns an authorization error even if CIDR blocks and route tables are configured properly.

## Post-peering routing and security checklist

Creating and connecting an LPG or RPC only establishes the Layer 2/3 link; zero traffic flows until routing and security controls permit both directions:

1. **VCN subnet route tables (both VCNs)**: add a route rule in VCN A's subnet route tables targeting the peer CIDR (`10.20.0.0/16` or `10.30.0.0/16`) via the **LPG** (for local peering) or **DRG** (for remote peering or DRG-based local peering), and add the reciprocal route in VCN B.
2. **DRG route tables (for DRG or RPC peering)**: verify that the DRG route table attached to each VCN and RPC includes an import route distribution covering the peer attachment.
3. **Security Lists and NSGs (both VCNs)**: add ingress and egress rules matching the peer VCN or subnet CIDR block. Remember that NSG-to-NSG references work only inside the same VCN; across peered VCNs, you must specify the remote CIDR block.
4. **Overlapping CIDR audit**: confirm that neither VCN holds any secondary CIDR block overlapping with the peer VCN or any attached on-premises network.

| Failure symptom after peering | Most likely cause | Fix |
|---|---|---|
| Peering `connect` fails with permission error | Missing `Endorse` / `Admit` cross-tenancy IAM policy | Add paired tenancy policies in both requestor and acceptor root compartments |
| Peering `connect` rejected for CIDR conflict | Overlapping primary or secondary VCN CIDR blocks | Re-IP one VCN with a non-overlapping CIDR before peering |
| `PEERED` state active, traffic times out | Missing reciprocal VCN route rule or peer CIDR security rule | Add return route in destination subnet route table and CIDR allow rule in NSG/Security List |
| Hub VCN reached, third VCN unreachable | Expecting transitive routing across two LPGs | Attach all VCNs to one DRG v2 or configure explicit hub-VCN transit routing |

:::predict VCN A (`10.10.0.0/16`) is peered via LPG to VCN B (`10.20.0.0/16`) in `us-ashburn-1`. VCN B is attached to a DRG that has a Remote Peering Connection to VCN C (`10.30.0.0/16`) in `us-phoenix-1`. Can VCN A reach VCN C through VCN B without transit routing configuration?
No. An LPG connection is non-transitive by default, and VCN A's LPG does not automatically forward traffic through VCN B's DRG. Either attach VCN A directly to the Ashburn DRG or configure explicit hub-VCN transit routing on VCN B.
:::

## Configuring local and remote peering via OCI CLI

The commands below create and connect two Local Peering Gateways in one region, and then create and connect a Remote Peering Connection across regions.

```bash
# Local peering: create LPG in VCN A and LPG in VCN B (same region)
oci network local-peering-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.examplevcna \
  --display-name lpg-to-vcn-b

oci network local-peering-gateway create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --vcn-id ocid1.vcn.oc1.iad.examplevcnb \
  --display-name lpg-to-vcn-a

# Connect LPG A to LPG B
oci network local-peering-gateway connect \
  --local-peering-gateway-id ocid1.localpeeringgateway.oc1.iad.examplelpga \
  --peer-id ocid1.localpeeringgateway.oc1.iad.examplelpgb

# Remote peering: create RPC on Ashburn DRG and connect to Phoenix RPC
oci network remote-peering-connection create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --drg-id ocid1.drg.oc1.iad.exampledrgiad \
  --display-name rpc-to-phoenix

oci network remote-peering-connection connect \
  --remote-peering-connection-id ocid1.remotepeeringconnection.oc1.iad.examplerpciad \
  --peer-id ocid1.remotepeeringconnection.oc1.phx.examplerpcphx \
  --peer-region-name us-phoenix-1
```

Once the LPG or RPC reports status `PEERED`, add the reciprocal CIDR routes in each subnet's VCN route table and update security rules. Always test connectivity from both directions (`ping` or TCP port probe) to verify both forward and return routes plus security lists.

:::exam-lens What 1Z0-1072-26 tests on VCN peering
Remember that **LPG** handles **1-to-1 non-transitive** local peering in the same region, **DRG** handles **multi-VCN transitive** local peering and **cross-region RPCs**, and **non-overlapping CIDRs** are mandatory for all peered VCNs. Also know that cross-peering security rules must reference CIDR blocks rather than peer-VCN NSGs, and cross-tenancy peering requires paired `Endorse` and `Admit` IAM policies.
:::
