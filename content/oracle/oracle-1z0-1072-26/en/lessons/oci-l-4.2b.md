---
id: oci-l-4.2b
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-4.2]
lang: en
title: "OCI network sources: public IP CIDRs, VCN source lists and IP-based policies"
summary: "How OCI network sources combine public IPv4 CIDRs and VCN private IP ranges to restrict IAM policy permissions and sign-on access using request.networkSource.name."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Identity/Tasks/managingnetworksources.htm
    title: "Managing Network Sources (Oracle)"
    checked: 2026-12-30
    expect: ["Managing Network Sources"]
  - url: https://docs.oracle.com/en-us/iaas/Content/Identity/Concepts/policysyntax.htm
    title: "Policy Syntax (Oracle)"
    checked: 2026-12-30
    expect: ["Policy Syntax"]
  - url: https://docs.oracle.com/iaas/Content/Identity/Concepts/policies.htm
    title: "How Policies Work (Oracle)"
    checked: 2026-12-30
    expect: ["How Policies Work"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Stolen API Key Containment Ticket
A developer accidentally pushed an OCI CLI configuration file with an API signing key to a third-party vendor ticket. Although the security team rotated the key immediately, the CISO wants a preventive control so that even if a production administrator's credentials are stolen in the future, OCI API calls for production compartments succeed only when originating from the corporate VPN egress IPs or the private administration subnet inside the shared operations VCN.
:::

## What OCI network sources do

An OCI **network source** is a global IAM resource (created in your home region) that defines an allowed list of IP addresses from which requests can originate. A single network source can contain two kinds of entries:

1. **Public IP addresses or CIDR blocks**: IPv4 addresses or ranges for corporate offices, VPN gateways, NAT gateways, or jump hosts on the public internet (for example, `198.51.100.16/28`).
2. **Virtual Cloud Network (VCN) sources**: Specific OCI VCN OCIDs paired with one or more private IPv4 addresses or private CIDR blocks inside that VCN (for example, VCN `ocid1.vcn.oc1.iad.aaaa...` with CIDR `10.20.4.0/24`).

Just like creating a dynamic group, **creating a network source does not block or restrict anything on its own**. A network source only takes effect when you reference it inside an IAM policy `where` condition (using `request.networkSource.name`) or attach it to an identity domain sign-on policy.

## Public IP CIDRs vs VCN private IP entries

Understanding how OCI sees the source IP of an API request prevents the most common network-source outage. When a Compute instance inside a private subnet calls an OCI service such as Object Storage, IAM, or Vault, its apparent source IP depends on the VCN routing path:

| Traffic path to OCI API | What OCI IAM evaluates as the source | Required network source entry |
|---|---|---|
| Corporate workstation via corporate VPN | VPN public egress IPv4 address or CIDR | Public IP CIDR (`198.51.100.16/28`) |
| Private subnet VM via **NAT Gateway** | NAT Gateway's reserved public IP | Public IP `/32` (`203.0.113.45/32`) |
| Private subnet VM via **Service Gateway** | Source VCN OCID plus the VM's private IP | VCN OCID + private subnet CIDR (`10.20.4.0/24`) |
| Public subnet VM with ephemeral/reserved public IP | Instance's public IPv4 address | Public IP `/32` (prefer Service Gateway + VCN source instead) |

Pay close attention to the **Service Gateway** row. Traffic routed over a Service Gateway stays on Oracle's internal network fabric and never acquires a public IP address. If you add only your NAT Gateway's public IP to a network source and then route Object Storage calls through a Service Gateway, every request from that VM fails authorization until you add the VCN OCID and private subnet CIDR to the network source.

:::predict Predict before checking: an application VM in private subnet `10.20.4.0/24` reads secrets from OCI Vault via a Service Gateway. You create a network source `OpsPerimeter` containing only your corporate office public CIDR `198.51.100.0/24` and attach `Allow dynamic-group app-dg to read secret-family in compartment Prod where request.networkSource.name='OpsPerimeter'`. What happens when the VM fetches a secret?
The request is denied. Traffic through the Service Gateway carries the VM's VCN OCID and private IP `10.20.4.x`, not the corporate public CIDR. You must add the VCN OCID and `10.20.4.0/24` to `OpsPerimeter` (or create a separate VCN network source for workloads).
:::

## Enforcing IP restrictions in IAM policy conditions

To bind an IAM policy to a network source, add `request.networkSource.name` in the `where` clause of an `Allow` statement. You can require a single network source, allow any of several network sources with `in (...)`, or combine network source checks with other conditions using `all { ... }`:

```text
# Allow ProdAdmins to manage Prod only from CorpAndBastion network source
Allow group ProdAdmins to manage all-resources in compartment Prod where request.networkSource.name = 'CorpAndBastion'

# Allow either CorpAndBastion or BackupVCN for Object Storage operations
Allow group StorageOps to manage object-family in compartment Backups where request.networkSource.name in ('CorpAndBastion', 'BackupVCN')

# Require BOTH network source AND target compartment condition
Allow group DbAdmins to manage autonomous-database-family in compartment Finance where all {request.networkSource.name = 'CorpAndBastion', request.region = 'us-ashburn-1'}
```

Because OCI IAM evaluates policies **additively** and has no `Deny` statement, a network-source condition restricts only the `Allow` statement where it appears. If a user belongs to both `ProdAdmins` (restricted by `where request.networkSource.name = 'CorpAndBastion'`) and the default `Administrators` group (`Allow group Administrators to manage all-resources in tenancy`, which has no `where` clause), that user can still manage `Prod` from any public IP on the internet.

To enforce a strict IP perimeter for administrators, you must either remove human administrators from any unrestricted `Allow` group (placing them only in groups whose policies carry `where request.networkSource.name = ...`) or configure an identity domain **sign-on policy** to block Console/SSO logins outside the allowed network perimeter. Keep in mind that sign-on policies govern interactive Console/IdP sessions, whereas IAM policy `where request.networkSource.name` conditions govern every OCI API, CLI, SDK, and Console action, including requests authenticated with API signing keys.

## Creating and attaching a network source with the OCI CLI

Network sources are managed in the tenancy root compartment from the home region using `oci iam network-source`. Below is the complete workflow to define a hybrid network source combining corporate VPN public CIDRs and a private management subnet inside an operations VCN, then attach a conditional policy:

```bash
# 1. Create the network source in the tenancy root (home region)
oci iam network-source create \
  --compartment-id "$TENANCY_OCID" \
  --name "CorpAndBastion" \
  --description "Corporate VPN egress IPs and Ops VCN bastion subnet" \
  --public-source-list '["198.51.100.16/28"]' \
  --virtual-source-list "[{\"vcnId\": \"$OPS_VCN_OCID\", \"ipRanges\": [\"10.20.4.0/24\"]}]"

# 2. Verify the created network source entries
oci iam network-source list \
  --compartment-id "$TENANCY_OCID" \
  --output table

# 3. Create an IAM policy requiring CorpAndBastion for ProdAdmins
oci iam policy create \
  --compartment-id "$TENANCY_OCID" \
  --name "ProdAdmins-IP-Restricted" \
  --description "Restrict ProdAdmins management to CorpAndBastion network source" \
  --statements '["Allow group ProdAdmins to manage all-resources in compartment Prod where request.networkSource.name='\''CorpAndBastion'\''"]'
```

Before applying a network-source restriction to tenancy-wide administrative groups, always test the policy against a non-critical group or keep a documented break-glass recovery procedure in your identity domain so a VPN outage or IP change does not lock out every administrator.

:::warning Network source pitfalls that break access or bypass controls
- **Leaving the user in an unrestricted group**: Adding `where request.networkSource.name = ...` to one policy does not override another unrestricted `Allow` statement (such as `Administrators`) granted to the same user.
- **Confusing VCN Security Lists with IAM Network Sources**: Security Lists and Network Security Groups (NSGs) filter **network packets** entering or leaving VNICs inside a VCN. IAM Network Sources filter **OCI control-plane and service API calls** based on caller IP or VCN source.
- **Forgetting Service Gateway VCN entries**: Private instances reaching OCI services via a Service Gateway do not use a public IP; include their VCN OCID and private CIDR in `--virtual-source-list`.
- **Using a network source name with typos**: IAM policy creation validates compartment names, but check the exact network source name spelling in `request.networkSource.name` carefully so requests do not silently fail.
:::

:::exam-lens Exam focus: network sources and conditional policies (oci-4.2)
For `oci-4.2`, remember these exam scenarios: (1) use an **IAM network source** (`request.networkSource.name`) to restrict API/CLI/Console access by corporate public IP CIDRs or VCN private CIDRs, rather than VCN Security Lists/NSGs (which control subnet/VNIC packet traffic); (2) traffic from a private subnet through a **Service Gateway** requires the **VCN OCID + private IP range** in the network source; and (3) because OCI policies are additive, a user who still belongs to an unrestricted `Allow` group bypasses a conditional restriction on another group.
:::
