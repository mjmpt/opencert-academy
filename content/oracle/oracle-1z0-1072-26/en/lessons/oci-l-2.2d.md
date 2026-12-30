---
id: oci-l-2.2d
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-2.2]
lang: en
title: "OCI DNS and Traffic Management Steering Policies"
summary: "Configure public and private OCI DNS zones, views, listening and forwarding endpoints, and distribute global traffic using Traffic Management steering policies."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/DNS/Concepts/dnszonemanagement.htm
    title: "Overview of DNS (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Overview of DNS"]
  - url: https://docs.oracle.com/en-us/iaas/Content/DNS/Tasks/privatedns.htm
    title: "Private DNS (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Private DNS"]
  - url: https://docs.oracle.com/en-us/iaas/Content/TrafficManagement/Concepts/overview.htm
    title: "Overview of Traffic Management (Oracle Cloud Infrastructure)"
    checked: 2026-12-30
    expect: ["Overview of Traffic Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Hybrid Name Resolution and Multi-Region Active-Passive Failover
An airline booking platform operates clusters in `us-ashburn-1` and `eu-frankfurt-1` while keeping legacy directory servers on premises (`corp.internal`). Two requirements surfaced during disaster recovery testing: VCN instances must resolve `corp.internal` names through on-premises DNS servers while on-premises hosts resolve `db.oci.internal` private records in OCI, and external users visiting `book.example.com` must automatically route to European servers in Europe and fail over to Ashburn within seconds if Frankfurt fails a health check.
:::

## Public OCI DNS zones and alias records

**OCI Public DNS** provides globally distributed, Anycast-backed authoritative DNS hosting. You create **primary** zones (managed directly in OCI) or **secondary** zones (transferring records via AXFR from an external master name server), and protect zone integrity with **DNSSEC**.

Two capabilities frequently appear in architecture scenarios:

- **Alias records (`ALIAS`)**: standard DNS RFCs forbid placing a `CNAME` record at the zone apex (root domain such as `example.com`). OCI DNS supports `ALIAS` records so the zone apex can point directly to an OCI Load Balancer or Traffic Management steering policy without hardcoding static IP addresses.
- **Secondary DNS and TSIG keys**: authenticate zone transfers between external primary DNS servers and OCI secondary zones using Transaction Signatures (TSIG).

## Private DNS: views, resolvers, listening and forwarding endpoints

Every VCN automatically receives a **Private DNS Resolver** and a **default private view** containing system-generated `oraclevcn.com` records for VCN subnets and instances. You can create **custom private zones** (such as `oci.internal`) inside **custom private views** and attach those views to one or more VCN resolvers across the same region, allowing multiple peered VCNs to share private split-horizon DNS names without exposing them to the public internet.

To connect Private DNS with **on-premises DNS servers** (or resolvers in remote regions over VPN/FastConnect/RPC), configure endpoints and forwarding rules on the VCN's Private Resolver.

### Multi-VCN private DNS sharing vs hybrid resolution

Within a single OCI region, you do **not** need forwarding endpoints just to share private names between two peered VCNs. Instead, create a **custom private view** holding your internal zones (such as `db.oci.internal`), and attach that same private view to the **Private DNS Resolver** of every VCN that needs those records. Each VCN resolver evaluates its attached views in priority order before falling back to forwarding rules or the internet resolver.

When queries must cross between OCI and an **on-premises data center** (or a VCN in a **remote OCI region**), use **listening** and **forwarding** endpoints:

| Private DNS component | Traffic direction | Where it lives | Purpose |
|---|---|---|---|
| **Private Zone & View** | Internal VCN scope | Attached to VCN Resolver | Holds private `A`, `AAAA`, `CNAME`, `SRV`, and `PTR` records invisible on the public internet |
| **Listening Endpoint** | **Inbound** into VCN | Allocated private IP in a VCN subnet | Receives DNS queries sent from on-premises DNS servers or remote VCNs to resolve `oraclevcn.com` or custom private zones |
| **Forwarding Endpoint** | **Outbound** from VCN | Allocated private IP in a VCN subnet | Sends DNS queries out from the VCN to external/on-premises DNS servers when a resolver rule matches |
| **Forwarding Rule** | Domain match condition | On VCN Private Resolver | Matches specific domains (for example, `corp.internal`) or catch-all queries and sends them to target on-premises DNS IPs via a forwarding endpoint |

Remember to open **UDP and TCP port 53** in the Security Lists or NSGs for the subnet hosting your listening and forwarding endpoints. Without port 53 rules allowing the on-premises DNS server CIDR, hybrid DNS queries time out even when routing and forwarding rules are configured properly.

:::warning Avoid forwarding loops between OCI and on-premises DNS
If OCI forwards `corp.internal` to an on-premises DNS server and the on-premises DNS server has a conditional forwarder sending `corp.internal` (or a broad wildcard) back to the OCI listening endpoint, queries loop indefinitely until TTL expires. Scope forwarding rules strictly to non-overlapping domain suffixes (`corp.internal` -> on premises; `oci.internal` and `oraclevcn.com` -> OCI listening endpoint).
:::

:::predict An instance in `App-VCN` needs to resolve `erp.corp.internal` hosted on an on-premises Active Directory DNS server (`192.168.10.53`) over FastConnect. Which Private DNS components must you configure on `App-VCN`'s resolver?
Create a **Forwarding Endpoint** inside a subnet of `App-VCN` and add a **Forwarding Rule** for `corp.internal` pointing to `192.168.10.53` (ensuring Security Lists/NSGs permit outbound UDP/TCP port 53 to `192.168.10.53`). A Listening Endpoint is only needed for inbound queries coming from on premises into OCI.
:::

## Traffic Management steering policies and health checks

While Private DNS resolves internal names, **OCI Traffic Management Steering Policies** control how public (or private) DNS answers are returned to clients worldwide. You attach a steering policy to a domain record (such as `book.example.com`) and pair it with **OCI Health Checks** (HTTP, HTTPS, or TCP probes from distributed vantage points) so unhealthy endpoints are automatically excluded from DNS answers.

| Steering policy type | How it selects endpoints | Best-fit scenario |
|---|---|---|
| **Failover** | Priority-ordered pools; routes all traffic to Pool 1 unless health checks mark Pool 1 unhealthy, then fails over to Pool 2 | Active-passive disaster recovery across two OCI regions |
| **Load Balancer** | Distributes answers across healthy endpoints according to assigned numeric weights | Active-active traffic splitting (for example, 80% primary region, 20% canary region) |
| **Geolocation** | Matches the client's geographic region (continent, country, or state/province) to the nearest regional pool | Data residency compliance or routing European users to Frankfurt and US users to Ashburn |
| **ASN** | Matches the client resolver's Autonomous System Number (ISP or enterprise network) | Steering specific partner or carrier networks to dedicated ingress points |
| **IP Prefix** | Matches the client's source IP CIDR prefix (`198.51.100.0/24`) | Sending specific branch offices or test IP ranges to a staging endpoint |

Traffic Management evaluates policies inside the DNS query path using low TTLs (typically 30 to 60 seconds) so clients re-query frequently when an endpoint degrades. Each policy supports nested rule chains (for example, filtering by Geolocation first and then applying Failover inside each regional pool) and records health check history for post-incident review. Remember that DNS steering influences where clients resolve an IP address, whereas an OCI Load Balancer handles per-request HTTP/TCP health checks and immediate connection draining inside a single region.

## Managing DNS zones, resolvers, and steering via OCI CLI

Use `oci dns` commands to create public or private zones, inspect VCN private resolvers, and provision steering policies.

```bash
# 1. Create a public primary DNS zone
oci dns zone create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --name example.com \
  --zone-type PRIMARY \
  --scope GLOBAL

# 2. Create a private DNS zone inside a custom private view
oci dns zone create \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --name oci.internal \
  --zone-type PRIMARY \
  --scope PRIVATE \
  --view-id ocid1.dnsview.oc1.iad.exampleview

# 3. Inspect a VCN resolver's endpoints and attached views
oci dns resolver get \
  --resolver-id ocid1.dnsresolver.oc1.iad.exampleresolver \
  --scope PRIVATE

# 4. List Traffic Management steering policies in the compartment
oci dns steering-policy list \
  --compartment-id ocid1.compartment.oc1..exampleuniqueID \
  --output table
```

Notice the `--scope PRIVATE` flag on `oci dns zone create` and `oci dns resolver get`: private DNS resources require explicit private scope and view references so they never leak into public DNS zones.

:::exam-lens What 1Z0-1072-26 tests on DNS and Traffic Management
Clearly separate **Listening Endpoints** (inbound DNS queries from on-premises or remote VCNs into OCI Private DNS) from **Forwarding Endpoints + Rules** (outbound DNS queries from a VCN to external/on-premises servers). Know when to use **ALIAS** records at a public zone apex, and match each **Traffic Management steering policy** (**Failover**, **Load Balancer**, **Geolocation**, **ASN**, **IP Prefix**) paired with **Health Checks** to the exact business requirement.
:::
