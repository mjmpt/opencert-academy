---
id: sp8-l-3.2
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-3.2]
lang: en
title: "Securing the infrastructure: zones, Zero Trust, secure access, SSE and identity hygiene"
summary: "Where to place devices, how Zero Trust decides access, how to give secure remote and administrative access, and how to manage service accounts and privilege creep."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://learn.microsoft.com/en-us/entra/global-secure-access/overview-what-is-global-secure-access
    title: "What is Global Secure Access? (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["Security Service Edge"]
  - url: https://learn.microsoft.com/en-us/windows-server/identity/ad-ds/manage/group-managed-service-accounts/group-managed-service-accounts/group-managed-service-accounts-overview
    title: "Group Managed Service Accounts overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["group Managed Service Accounts"]
  - url: https://csrc.nist.gov/pubs/sp/800/46/r2/final
    title: "SP 800-46 Rev. 2, Guide to Enterprise Telework, Remote Access, and BYOD Security (NIST)"
    checked: 2026-11-24
    expect: ["telework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Pen test finding: flat VPN and six-year-old service account
A healthcare billing firm finishes an annual penetration test with one critical finding. The tester phished one billing clerk, authenticated to the corporate full-tunnel VPN, traversed a flat internal network directly to application servers, discovered a service account whose password had not rotated in six years, and pivoted into the billing database as an administrator. The remediation mandate gives infrastructure one quarter to introduce security zones, replace broad VPN access with Zero Trust network access, and eliminate static service account passwords.
:::

## Designing security zones and placing defensive appliances

A **security zone** groups assets sharing identical trust levels and exposure profiles: internet edge, **screened subnet (DMZ)** for public-facing web servers, internal user VLANs, application tiers, isolated database tiers, and a restricted management zone accessed exclusively through a **jump server (bastion host)**. Traffic crossing zone boundaries must traverse an explicit enforcement point enforcing default-deny policy.

Device placement and failure behavior determine whether defenses actually protect traffic:

- **Active vs. passive**: active devices inspect and alter or block live traffic (firewall, IPS, WAF); passive devices observe mirrored copies without affecting packet flow (IDS sensor, network tap).
- **Inline vs. tap/SPAN**: inline appliances sit directly in the forwarding path; tap or monitor ports receive duplicate frames safely out of band.
- **Fail-open vs. fail-closed**: when an inline security device crashes or loses power, **fail-open** keeps traffic flowing (favoring availability at the cost of security), whereas **fail-closed** drops packets (favoring protection at the cost of availability).

| Appliance | Primary layer | Core operational role |
|---|---|---|
| Packet filter (Layer 4 firewall) | Network / transport | Permits or blocks traffic by IP, port, and protocol |
| Next-generation firewall (NGFW) | Up to Layer 7 | Adds application ID, user identity awareness, and integrated IPS |
| Web application firewall (WAF) | Application (HTTP/S) | Filters SQLi, XSS, traversal, and API abuse in front of web apps |
| Unified threat management (UTM) | Mixed | Combines firewall, VPN, IPS, and filtering for smaller branch offices |
| Forward / reverse proxy | Application | Mediates and inspects outbound user browsing or inbound web sessions |
| Load balancer | Transport / application | Distributes traffic across pools, terminates TLS, executes health checks |

At the LAN edge, **IEEE 802.1X** authenticates devices before switch ports open. The endpoint (**supplicant**) passes credentials or machine certificates through the switch or AP (**authenticator**) to a RADIUS server (**authentication server**) using an **EAP** method such as EAP-TLS. Unauthenticated or non-compliant devices land in a restricted guest or quarantine VLAN.

## Zero Trust, ZTNA, SASE, and SSE remote access

**NIST SP 800-207** discards implicit network-location trust: every session request must authenticate identity, evaluate device posture, and authorize access to one specific resource.

```oca-walkthrough
{
  "id": "sp8-3-2-zero-trust-flow",
  "mode": "flow",
  "title": "NIST SP 800-207 Zero Trust access decision flow",
  "caption": "Trace how a remote user request is evaluated dynamically by the control plane before the data plane opens a per-app session.",
  "trademark": "Illustrative architecture schematic aligned with NIST SP 800-207 (Zero Trust Architecture). OpenCert Academy is independent and not affiliated with NIST or CompTIA.",
  "nodes": [
    { "id": "subject", "label": "User & Device" },
    { "id": "pep", "label": "Policy Enforcement Point" },
    { "id": "pdp", "label": "Policy Engine & Admin (PDP)" },
    { "id": "app", "label": "Target Resource" }
  ],
  "steps": [
    {
      "label": "1. Subject requests single app",
      "note": "A remote employee attempts to open the billing portal. No standing network tunnel exists between the laptop and the server VLAN.",
      "activeNodes": ["subject", "pep"],
      "activeEdge": "subject->pep",
      "badge": "No implicit trust"
    },
    {
      "label": "2. PEP queries control plane",
      "note": "The Policy Enforcement Point pauses traffic and forwards user identity, MFA claim, EDR posture, and resource context to the Policy Engine.",
      "activeNodes": ["pep", "pdp"],
      "activeEdge": "pep->pdp",
      "badge": "Control plane"
    },
    {
      "label": "3. Policy evaluation and token issue",
      "note": "The Policy Engine checks enterprise policy and risk signals. If healthy and authorized, the Policy Administrator signals the PEP to permit the session.",
      "activeNodes": ["pdp", "pep"],
      "activeEdge": "pdp->pep",
      "badge": "Per-session authZ"
    },
    {
      "label": "4. Scoped data-plane access",
      "note": "The PEP forwards HTTPS 443 traffic strictly to the billing portal. Lateral access to databases or SSH consoles remains denied.",
      "activeNodes": ["pep", "app"],
      "activeEdge": "pep->app",
      "badge": "Least privilege"
    }
  ]
}
```

Remote access architectures evolve along this same principle:

- **Traditional VPN**: establishes an encrypted IPsec or TLS tunnel to a corporate network (covered in **NIST SP 800-46 Rev. 2**), yet broad subnets expose internal servers when unmanaged devices connect.
- **Zero Trust network access (ZTNA)**: publishes individual applications over outbound connectors so authenticated, healthy endpoints never receive routable access to the full LAN.
- **SD-WAN**: steers inter-branch traffic across multiple links using software-defined policy.
- **SASE and SSE**: **Secure Access Service Edge (SASE)** converges networking and cloud-delivered security at the edge. **Security Service Edge (SSE)** encompasses the core security controls: Secure Web Gateway (SWG), Cloud Access Security Broker (CASB), and ZTNA (for example, Microsoft Entra Global Secure Access).

## Infrastructure identity hygiene: gMSA and privilege creep

Network controls break down quickly when stale privileged identities linger. **Privilege creep** happens as employees transfer teams while keeping old group memberships; periodic access reviews and role-based groups stop accumulation.

For Windows workloads, **group Managed Service Accounts (gMSA)** eliminate static, human-known service passwords by delegating cryptographically strong automatic password generation and rotation directly to Active Directory:

```powershell
New-ADServiceAccount -Name gmsa-billing -DNSHostName gmsa-billing.corp.example `
  -PrincipalsAllowedToRetrieveManagedPassword "BillingAppServers"
Install-ADServiceAccount -Identity gmsa-billing
```

Administrative sessions must traverse hardened **jump servers** or privileged access workstations (PAWs) enforcing MFA and session recording.

## Connectivity governance and firewall rule hygiene

Every permitted path between security zones expands your effective attack surface. Before approving any new server or SaaS connector, architecture review teams answer three concrete questions:

1. **Zone placement**: based on data classification and exposure, does this asset belong in the DMZ, application tier, database tier, user LAN, or OT zone?
2. **Minimum required flows**: exactly which source subnets, destination hosts, protocols, and TCP/UDP ports are strictly necessary for business operation?
3. **Compromise blast radius**: if this workload is breached tonight, which adjacent systems could an attacker reach using existing firewall rules or service identities?

Recording those three answers inside both the **network diagram** and **firewall rule comment fields** prevents "mystery rules" from accumulating for years. When a project retires, engineers immediately see which ACL lines belong to it and remove them cleanly without risking an outage.

## Operationalizing Zero Trust without breaking legacy apps

Organizations rarely migrate from a flat LAN to full Zero Trust in a single weekend. Start by inventorying critical applications and routing staff access through an **identity-aware ZTNA proxy** one workload at a time, leaving legacy protocols untouched briefly inside tightly isolated VLANs. Pair ZTNA with **device posture checks** (OS patch level, active disk encryption, healthy EDR agent) and migrate shared Windows service accounts to **gMSA** or cloud managed identities so lateral credential harvesting stalls immediately.

At the same time, retire stale firewall exceptions on a quarterly review cycle: pull hit counts from every zone ACL, confirm business owners still need rules with active hits, and disable rules showing zero traffic for 90 days before removing them permanently. Combine **SASE / SSE** cloud inspection for traveling laptops with strict **802.1X EAP-TLS** enforcement inside branch offices so remote and onsite workers experience identical identity-first security boundaries regardless of which network they join.

## Replaying the penetration test against the new design

```text
Zones:
  Z1 Internet -> Z2 DMZ (portal + WAF) -> Z3 App Tier -> Z4 Billing DB
  Z5 User LAN (802.1X EAP-TLS)           Z6 Management (MFA jump server)

Inter-zone policy (default deny):
  Z5 -> Z3    : HTTPS 443 only via ZTNA connector
  Z3 -> Z4    : TCP 1433 from billing app servers only
  Z6 -> Z3/Z4 : SSH/RDP from jump server only with session recording

Identity remediation:
  Replace full-tunnel VPN for general staff with per-app ZTNA
  Migrate svc-billing to gmsa-billing (no interactive logon allowed)
  Quarterly access reviews covering admin and service accounts
```

Re-running the tester's original path now stops cold at every layer: the phished user reaches only the billing web interface via ZTNA with zero route to Z4, and the static password that granted access to the database no longer exists.

:::predict A branch office firewall sits between the public internet and a patient records database. If its hardware bypass fails during a power spike, should it fail open or fail closed?
**Fail closed.** Exposing regulated patient records directly to uninspected internet traffic creates catastrophic breach risk. Document the availability trade-off and deploy redundant active-passive firewall pairs so protection stays continuous without sacrificing uptime.
:::

:::warning Put the WAF in front of web apps and avoid broad VPNs
A WAF placed passively on a tap port cannot block SQL injection in real time; place it inline ahead of public web servers. Likewise, avoid dropping remote employees onto flat internal subnets over full-tunnel VPN when per-app ZTNA can restrict reach to the exact services their role requires.
:::

:::exam-lens What SY0-801 tests on sp8-3.2
Distinguish **active vs. passive**, **inline vs. tap**, and **fail-open vs. fail-closed**. Know how **802.1X (supplicant, authenticator, RADIUS/EAP)** guards switch ports, compare **VPN**, **ZTNA**, **SD-WAN**, **SASE**, and **SSE**, and recognize how **gMSA** removes static service account password risk.
:::
