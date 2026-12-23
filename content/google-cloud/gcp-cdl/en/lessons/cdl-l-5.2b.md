---
id: cdl-l-5.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.2]
lang: en
title: "Network and data protection products, and how Google Cloud earns trust"
summary: "What Cloud VPC, firewalls, Cloud VPN, Cloud Interconnect, Cloud Armor, Identity-Aware Proxy, Certificate Manager, Cloud Logging, IAM, Sensitive Data Protection and Confidential Computing do, and how transparency, audits, sovereignty and data residency build trust."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/vpc
    title: "VPC networks (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["VPC network", "firewall"]
  - url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
    title: "Cloud VPN overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud VPN", "IPsec"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Dedicated Interconnect", "Partner Interconnect"]
  - url: https://cloud.google.com/armor/docs/cloud-armor-overview
    title: "Cloud Armor overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["DDoS", "WAF"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Identity-Aware Proxy"]
  - url: https://cloud.google.com/certificate-manager/docs/overview
    title: "Certificate Manager overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Certificate Manager"]
  - url: https://cloud.google.com/security/compliance
    title: "Compliance resource center (Google Cloud)"
    checked: 2026-11-24
    expect: ["compliance", "Compliance Reports Manager"]
  - url: https://cloud.google.com/assured-workloads/docs/overview
    title: "Assured Workloads overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Assured Workloads", "data residency"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Regulatory and DPO questions before moving a German insurer
A German insurance company prepares to migrate its policy-administration platform to Google Cloud. Works council members, the Data Protection Officer (DPO), and financial regulators each raise concrete requirements: private high-bandwidth links back to headquarters, DDoS and web-attack shielding for the public portal, VPN-less remote access for claims adjusters, strict EU data boundaries, and verifiable proof that Google honors its published security commitments.
:::

## Network security and hybrid connectivity products

Google Cloud pairs software-defined isolation with specialized edge and identity defenses:

| Business requirement | Google Cloud product | Key operational trait |
|---|---|---|
| Isolated private cloud network | **Cloud VPC** | Global software-defined network with regional subnets |
| Allow/deny traffic by IP, port, tag | **VPC Firewall rules / policies** | Default-deny ingress; stateful least-privilege filtering |
| Encrypted office link over internet | **Cloud VPN** | **IPsec** tunnel; rapid setup, moderate bandwidth |
| Private high-bandwidth datacenter link | **Cloud Interconnect** | **Dedicated** (direct physical) or **Partner** (carrier); skips public internet |
| Stop DDoS and SQLi/XSS at edge | **Cloud Armor** | Global DDoS protection + **WAF** behind load balancers |
| Zero-trust internal app access | **Identity-Aware Proxy (IAP)** | Checks identity and device context; replaces broad VPNs |
| Automated TLS lifecycle | **Certificate Manager** | Provisions and renews HTTPS certificates automatically |

Alongside network products sit four core identity and data safeguards: **IAM** (least-privilege access bindings), **Cloud Logging** (immutable audit history), **Sensitive Data Protection** (discovers, classifies, and masks/de-identifies PII), and **Confidential Computing** (protects data actively processed in memory).

## How Google Cloud earns and proves customer trust

Enterprise trust relies on **independent evidence**, never marketing assurances:

| Trust question from DPO / regulator | Google Cloud verification mechanism |
|---|---|
| Does Google follow rigorous security controls? | **Third-party audits** (ISO/IEC 27001, SOC 1/2/3, PCI DSS) |
| Where do auditors download signed reports? | **Compliance Reports Manager** inside the Compliance Resource Center |
| How are government data requests handled? | Published **Transparency Reports** and strict legal-review policies |
| Can resources stay strictly inside the EU? | **Data residency** boundaries enforced by **Assured Workloads** |
| Do customers control keys and access? | **Digital sovereignty** controls (customer-managed keys, regional access) |

**Data residency** specifies *where* data physically resides; **digital sovereignty** spans broader authority over data access, operational personnel, cryptographic keys, and software control.

## Choosing between Cloud VPN and Cloud Interconnect

Connecting corporate offices or legacy datacenters cleanly into a **Cloud VPC** depends on bandwidth predictability, latency targets, and compliance rules:

- **Cloud VPN**: establishes encrypted **IPsec** tunnels traversing the public internet. Ideal for branch offices, rapid proof-of-concept setups, backup failover paths, and moderate variable bandwidth. Lower upfront lead time and zero physical cross-connect hardware required.
- **Dedicated Interconnect**: provisions direct private physical fiber links (10 Gbps or 100 Gbps) inside a supported colocation facility between your router and Google's network. Traffic never touches the public internet, delivering consistent low latency, high throughput, and reduced egress pricing.
- **Partner Interconnect**: delivers private high-bandwidth connectivity through an approved telecom carrier partner when your datacenter sits outside Google colocation buildings or requires smaller sub-10 Gbps capacity tiers.

Many regulated enterprises deploy **redundant Partner or Dedicated Interconnect links** as their primary private transport paired with **Cloud VPN** as an inexpensive secondary failover path.

## Protecting public apps, internal consoles, and sensitive datasets

Modern perimeter security layers distinct controls matching each threat layer:

- **Cloud Armor** sits directly in front of Google Cloud external load balancers, absorbing volumetric **DDoS** floods at Google's global edge and enforcing **WAF rules** stopping OWASP Top Ten attacks (SQL injection, XSS, remote file inclusion) alongside geographic IP allow/deny lists.
- **Identity-Aware Proxy (IAP)** enforces **zero-trust access** for internal corporate applications and administrative SSH/RDP consoles. Instead of granting remote staff broad LAN reach over legacy VPNs, IAP verifies identity, group membership, and managed-device compliance on every single session.
- **Certificate Manager** eliminates outage-causing expired TLS certificates by automating issuance, deployment, rotation, and renewal across load balancers and global regions.
- **Sensitive Data Protection** scans Cloud Storage, BigQuery, and live API streams to discover personal identifiers (credit card numbers, national IDs, medical numbers) automatically and **de-identify, redact, or tokenize** sensitive fields before loading data into analytics or developer test sandboxes.
- **Confidential Computing** complements default at-rest and TLS in-transit encryption by isolating **data in use** inside hardware-encrypted CPU memory enclaves during sensitive financial or healthcare processing.

## Building auditor confidence through Assured Workloads and transparency

Regulated boards frequently ask not just *whether* controls work, but *how* to prove compliance to external examiners quickly. **Assured Workloads** wraps selected folders in automated compliance guardrails enforcing regional **data residency**, access transparency controls, and approved cryptographic standards so engineers cannot accidentally deploy non-compliant resources outside approved boundaries. Meanwhile, the **Compliance Reports Manager** lets authorized staff download current third-party **ISO/IEC 27001, SOC 1/2/3, and PCI DSS** audit reports directly on demand, while published **Transparency Reports** document publicly how Google handles legal and government data requests. Together, verifiable controls and open reporting shorten lengthy vendor security questionnaires and accelerate regulated cloud approvals.

## Operationalizing trust checks during ongoing change windows

Compliance is never a one-time checkbox signed at migration launch. Configure automated **Cloud Monitoring** and **Security Command Center** rules alerting immediately whenever a developer adds an overly broad `0.0.0.0/0` VPC firewall rule, disables **Cloud Armor** WAF policies on a public load balancer, or removes **Sensitive Data Protection** scanning templates on test buckets. Pairing **Assured Workloads** preventive guardrails with **quarterly Compliance Reports Manager reviews** ensures both technical reality and signed third-party audit documentation remain completely aligned throughout every product release and regulatory inspection cycle.

Reviewing **Cloud VPN** and **Cloud Interconnect** capacity metrics alongside **Cloud Armor** blocked-traffic dashboards once per quarter keeps hybrid connectivity fast, DDoS defenses tuned, and TLS certificates current across every customer-facing region without surprise outages or audit exceptions.

## Blueprinting the German insurer's landing zone

```text
Connectivity:
  HQ datacenter   -> Partner Interconnect (redundant dual links to europe-west3)
  Branch offices  -> Cloud VPN (IPsec failover path)

Perimeter & networking:
  1 global VPC; regional subnets strictly inside europe-west3 and europe-west4
  Ingress firewall: deny all except HTTPS 443 from load balancer ranges
  Public portal:    Application Load Balancer + Cloud Armor (DDoS + WAF)
  TLS certs:        Certificate Manager with automated renewal

Workforce & data:
  Adjuster app:     Identity-Aware Proxy (managed devices + claims-adjusters group)
  Non-prod data:    Sensitive Data Protection masks real policyholder PII
  Audit & EU zone:  Cloud Logging (1-year archive) + Assured Workloads EU boundary
                    ISO 27001 / SOC 2 reports pulled from Compliance Reports Manager
```

Claims adjusters open internal web apps cleanly in their browser with zero VPN client installed, while EU residency boundaries stop engineers from accidentally provisioning a bucket outside Europe.

:::predict A bank connects two datacenters needing guaranteed 20 Gbps private throughput that never crosses the public internet. Should they pick Cloud VPN or Cloud Interconnect?
**Cloud Interconnect** (**Dedicated** or **Partner Interconnect**). **Cloud VPN** encrypts traffic over the public internet using IPsec and targets moderate bandwidth, whereas **Cloud Interconnect** delivers dedicated private high-bandwidth links.
:::

:::warning Network firewalls do not block SQL injection or XSS
Layer 3/4 **VPC firewall rules** filter IP addresses, ports, and protocols. Protecting public web applications against **DDoS floods and OWASP web attacks** requires **Cloud Armor** (WAF) attached to the external load balancer.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-5.2b
Match **Cloud VPC**, **firewalls**, **Cloud VPN (IPsec)**, **Cloud Interconnect (Dedicated vs. Partner)**, **Cloud Armor (DDoS/WAF)**, **IAP (VPN-less zero trust)**, and **Certificate Manager** accurately. Distinguish **data residency** (location) from **digital sovereignty** (broader control), and recall **Transparency Reports**, **Compliance Reports Manager**, **third-party audits**, and **Assured Workloads**.
:::
