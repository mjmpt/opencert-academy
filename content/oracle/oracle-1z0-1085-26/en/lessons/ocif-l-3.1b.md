---
id: ocif-l-3.1b
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-3.1]
lang: en
title: "Defense in depth, encryption defaults, and compliance controls"
summary: "Apply defense-in-depth layering in OCI across edge, network, host, IAM, and data encryption, plus Oracle compliance programs and security design principles."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Security/Concepts/security_overview.htm
    title: "Security Overview (Oracle)"
    checked: 2026-12-30
    expect: ["Security Overview"]
  - url: https://docs.oracle.com/iaas/Content/KeyManagement/Concepts/keyoverview.htm
    title: "Overview of Vaults and Key Management (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Vaults and Key Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Healthcare compliance readiness assessment
A healthcare startup migrating patient portals into OCI wants to prove to external auditors that no single misconfiguration can expose medical records. Instead of relying solely on one perimeter firewall or a single password policy, the security lead builds a layered **defense-in-depth** architecture covering network boundaries, identity, host isolation, default encryption, and continuous monitoring.
:::

## Defense in depth across OCI architecture layers

**Defense in depth** means applying multiple independent security controls across every layer of an architecture so that if one control fails or is bypassed, subsequent layers contain the blast radius.

In OCI, you implement defense in depth across five concentric layers:

1. **Perimeter and Edge layer**: Protect public-facing applications against volumetric floods and web exploits using always-on **OCI DDoS Protection** (Layer 3/4), **OCI Web Application Firewall (WAF)** (Layer 7 OWASP rules and rate limiting), and **OCI DNS** with DNSSEC.
2. **Network isolation layer**: Separate tiers into **public and private subnets** inside a VCN, filter traffic at the VNIC boundary using **Network Security Groups (NSGs)** and **Security Lists**, route OCI service traffic over private **Service Gateways**, and remove public IP addresses from backend servers.
3. **Identity and Governance layer**: Enforce **least-privilege IAM policies**, isolate teams in **compartments**, require **Multi-Factor Authentication (MFA)** for human users, use **Dynamic Groups** (instance/resource principals) instead of hardcoded API keys, and enforce guardrails via **Security Zones**.
4. **Compute and Host layer**: Start from hardened Platform or CIS-compliant images, patch OS packages via **OS Management Hub**, access private instances strictly via **OCI Bastion** (instead of internet-facing SSH), and use **Confidential Computing** or **Dedicated VM Hosts** when hardware/memory isolation mandates apply.
5. **Data and Detection layer**: Encrypt data in transit with TLS 1.2/1.3 and at rest using **AES-256** (with Oracle-managed or customer-managed **OCI Vault** keys), enforce WORM immutability via **Retention Rules**, and monitor posture continuously with **OCI Cloud Guard** and **OCI Audit** logs.

## OCI encryption defaults: at rest and in transit

A defining security characteristic of OCI is that **encryption is enabled by default** rather than sold as a premium add-on:

- **Encryption at rest**: OCI encrypts Block Volumes, Boot Volumes, Object Storage buckets, File Storage file systems, and Autonomous Databases at rest automatically using **256-bit Advanced Encryption Standard (AES-256)**.
- **Oracle-managed keys versus Customer-managed keys**: By default, Oracle generates, stores, and rotates the encryption keys on your behalf (zero setup required). When regulations or corporate security policies demand full control over key lifecycle, rotation schedules, or immediate revocation, you integrate **OCI Vault** to supply **Customer-Managed Keys (CMKs)** stored in FIPS 140-2/140-3 Level 3 Hardware Security Modules (HSMs).
- **Encryption in transit**: All OCI API calls, Console sessions, Object Storage transfers, and inter-region control-plane links run over **TLS**. Inside a VCN, customer traffic between Compute instances can also leverage application-level TLS or IPsec/MACsec over FastConnect for end-to-end confidentiality.

| Security control area | OCI default behavior | Customer hardening upgrade |
|---|---|---|
| **Storage encryption at rest** | Enabled by default (AES-256, Oracle-managed keys) | Customer-managed keys (CMKs) in **OCI Vault** HSMs |
| **Network virtualization isolation** | Offloaded to isolated SmartNIC / network fabric | Private subnets + VNIC-level **NSGs** + **Service Gateway** |
| **Administrative SSH/RDP access** | No remote access allowed without route + firewall | Private subnet + time-limited **OCI Bastion** sessions |
| **IAM access evaluation** | Implicit deny by default for non-admins | Compartment-scoped least-privilege policies + **MFA** |
| **Security posture visibility** | OCI Audit logs API activity automatically | **Cloud Guard** detectors/responders + **Security Zones** |

:::exam-lens Core OCI security design principles
Expect `ocif-3.1` exam questions to test OCI's core security design principles:
1. **Security by default**: Encryption at rest, tenant network isolation, and implicit IAM deny are active out of the box.
2. **Least privilege**: Grant each user, group, or service principal only the minimum verbs and compartments required for its job.
3. **Zero-trust / defense in depth**: Never trust a network solely by IP perimeter; combine private subnets, NSGs, MFA, Bastion, and Vault keys.
4. **Separation of duties**: Isolate network admins, security admins, and database admins using compartments and targeted IAM policies.
:::

## Compliance certifications and auditability

Under the shared responsibility model, organizations in regulated industries must verify that Oracle's underlying cloud platform satisfies industry standards before deploying regulated workloads. Oracle maintains independent third-party attestations across global regions, including:

- **SOC 1, SOC 2, and SOC 3** reports
- **ISO/IEC 27001, 27017, 27018, and 27701**
- **PCI DSS** (for payment card environments)
- **HIPAA** (via Business Associate Agreement for US healthcare)
- **FedRAMP High / DoD IL** (in US Government Cloud realms) and **GDPR** alignment (including **Oracle EU Sovereign Cloud**)

Crucially, **Oracle's compliance certification covers the Oracle-managed layers only**. Achieving HIPAA or PCI DSS compliance for an actual application still requires the customer to configure encryption keys, logging, network isolation, and access controls properly inside their tenancy. Customers access third-party audit reports and attestation packages through Oracle Cloud Compliance documentation portals when preparing vendor risk questionnaires.

To support customer audits, **OCI Audit** records every REST API call made across your tenancy (Console clicks, CLI commands, Terraform runs, and SDK calls) automatically, capturing who made the call, source IP, timestamp, and response status. Audit logs are immutable, retained for 365 days by default inside OCI Audit, and can be exported via **Service Connector Hub** into Object Storage Archive buckets or external SIEM platforms for multi-year retention.

## Designing a defense-in-depth checklist for new workloads

Before promoting any healthcare or regulated production workload to live traffic in OCI, security leads walk through a consistent five-point defense-in-depth checklist:

1. **Eliminate direct internet exposure on backend tiers**: Place databases, internal microservices, and admin consoles inside private subnets with zero public IP addresses, exposing only a hardened Load Balancer protected by **OCI WAF** in the public subnet.
2. **Enforce key ownership where regulations require it**: Attach **OCI Vault** Customer-Managed Keys (CMKs) to sensitive Block Volumes, File Storage systems, and Object Storage buckets, and store database credentials in **OCI Vault Secrets**.
3. **Replace static SSH jump hosts and shared keys**: Route administrative terminal sessions through **OCI Bastion** and enforce **MFA** plus corporate SSO federation across all Identity Domain users.
4. **Prevent drift proactively**: Place production compartments inside a **Security Zone** so non-compliant changes fail before creation, and monitor the tenancy continuously using **OCI Cloud Guard**.
5. **Preserve tamper-evident logs and immutable backups**: Archive **OCI Audit** and VCN Flow Logs to Object Storage buckets protected by **Retention Rules**, and test Volume Backup restores across Availability Domains regularly.

:::predict A security auditor asks whether enabling AES-256 encryption on OCI Object Storage and Block Volumes requires purchasing an add-on license or enabling a special flag at bucket creation. What is the accurate answer?
No add-on or special flag is required for baseline encryption. OCI encrypts Object Storage buckets, Block Volumes, Boot Volumes, and File Storage at rest **by default** using AES-256 with Oracle-managed keys; you only configure **OCI Vault** if your policy requires **customer-managed encryption keys (CMKs)** or Bring Your Own Key (BYOK).
:::

:::warning Avoid single-layer security assumptions
- **Do not treat default encryption at rest as access control**: Encryption at rest protects physical disks if drives are discarded, yet authorized IAM principals (or misconfigured public buckets) decrypt data automatically when reading via the API. Always pair encryption with strict IAM policies and private bucket visibility.
- **Do not treat OCI's PCI or HIPAA attestation as automatic app compliance**: Oracle attests the underlying cloud services; your VCN rules, patching, WAF, logging, and Vault usage determine whether your deployed workload passes an audit.
:::

Layering edge protection, private VCN segmentation, least-privilege IAM, OCI Vault key ownership, and continuous Audit/Cloud Guard monitoring gives healthcare and enterprise workloads verifiable defense in depth from edge to disk.
