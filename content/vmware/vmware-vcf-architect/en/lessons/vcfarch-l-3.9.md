---
id: vcfarch-l-3.9
exam: vmware-vcf-architect
exam_version: "2V0-13.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-arch-3.9]
title: "Design for Security"
summary: "Build defense-in-depth security designs for VMware Cloud Foundation covering identity, segmentation, tenant isolation, encryption, and continuous compliance."
scenario: "A financial services firm must tighten lateral movement controls, isolate business unit tenants, and detect unauthorized configuration drift across its VCF workloads."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2026/11/04/announcing-vmware-compliance-and-configuration-management-for-continuous-enforcement-across-workloads/
    title: "Announcing VMware Compliance and Configuration Management for Continuous Enforcement Across Workloads"
    checked: 2026-12-18
    expect: ["unauthorized file changes", "auto-remediates"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/11/07/vmware-cloud-foundation-automation-all-apps-organization-configurations/
    title: "VMware Cloud Foundation Automation: All Apps Organization Configurations"
    checked: 2026-12-18
    expect: ["org admin", "networking plumbing is in place"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
Following an internal audit, a financial services firm asks its architecture team to redesign security controls across its VMware Cloud Foundation (VCF) environment. Auditors identified three major gaps. First, developers share broad network access between test and production segments, creating an unacceptable risk of lateral movement. Second, tenant teams sometimes receive excessive infrastructure privileges when requesting resources. Third, quarterly manual hardening checks miss unauthorized file changes and configuration drift between audit cycles.

The firm needs a documented security architecture that applies least privilege, isolates tenant organizations inside VCF Automation, enforces micro-segmentation with NSX, encrypts sensitive data at rest and in transit, and uses continuous compliance enforcement that detects drift and auto-remediates approved baselines without interrupting regulated trading hours.
:::

## What you need to know

Security is the S in the AMPRS design framework (Availability, Manageability, Performance, Recoverability, Security). In VCF, security is not a perimeter firewall placed in front of a flat cluster. It is a layered architecture spanning identity, management plane hardening, network segmentation, tenant isolation, workload protection, encryption, and continuous compliance monitoring.

### Identity, RBAC, and tenant isolation

Every security design starts with authentication, authorization, and accountability. Integrate VCF management components with a centralized enterprise identity provider using role-based access control (RBAC) and multi-factor authentication. Apply least privilege by separating duties across platform administrators, network security engineers, backup operators, and auditors.

In VCF Automation, multi-tenant environments rely on Organizations to isolate teams and business units. When a platform admin prepares an All Apps organization, they ensure the underlying networking plumbing is in place before handing operational control to an Org Admin. The Org Admin manages tenant-level users, projects, and resource consumption inside approved guardrails without gaining unrestricted access to the underlying vCenter or NSX management plane. Documenting this boundary prevents privilege creep and keeps audit scopes clear.

### Network segmentation and micro-segmentation

Perimeter controls alone cannot stop attackers who enter through a phishing link or a compromised web server. VCF security designs combine north-south gateway firewalls with east-west micro-segmentation inside NSX. Place management, storage, vMotion, replication, and tenant traffic on separate VLANs or overlay segments. Use identity-aware or tag-based distributed firewall policies so security rules follow workloads across host migrations rather than relying solely on static IP addresses.

Adopt a default-deny posture for sensitive workload tiers once traffic baselines are mapped. Log denied flows to a central SIEM platform so security operations can spot probing or misconfigured rules early.

### Encryption and key management

Protect sensitive data at rest and in motion according to regulatory requirements. Evaluate vSAN data-at-rest encryption, VM encryption for high-sensitivity workloads, and TLS for all management and API endpoints. Plan how encryption keys are managed: store keys in an external Key Management System (KMS) rather than co-locating key servers exclusively on the encrypted cluster itself, which avoids circular dependencies during recovery. Account for certificate lifecycle automation so expiring TLS certificates do not cause outages or prompt operators to disable verification.

### Continuous compliance and drift remediation

Point-in-time audits leave blind spots between reviews. Security baselines such as CIS Benchmarks, STIG, or internal hardening guides must be evaluated continuously across both infrastructure and guest workloads. VMware Compliance and Configuration Management capabilities help teams detect unauthorized file changes, identify configuration drift, and apply policies that auto-remediates non-compliant states according to approved rules. Always document exceptions formally with an owner, compensating control, and expiration date.

### Comparison of VCF security control layers

| Security layer | Primary control | Threat addressed | Typical owner |
| --- | --- | --- | --- |
| Identity and RBAC | Centralized IdP, MFA, least-privilege roles | Credential abuse and privilege escalation | Identity and Platform team |
| Tenant isolation | VCF Automation Organizations, Org Admin guardrails | Cross-tenant access and accidental change | Cloud Platform team |
| Network segmentation | NSX distributed firewall and overlay isolation | Lateral movement and unauthorized east-west traffic | Network Security team |
| Encryption and keys | vSAN encryption, VM encryption, external KMS, TLS | Theft of media, eavesdropping, unencrypted traffic | Security Engineering |
| Continuous compliance | Baseline enforcement, drift detection, auto-remediation | Unauthorized file changes and configuration drift | SecOps and Compliance |

### Security trade-offs with other AMPRS qualities

Security controls interact directly with performance, availability, and manageability. Encryption adds modest CPU overhead unless hardware offload is available. Strict default-deny firewall rules increase initial design and testing effort. Aggressive auto-remediation can break a fragile legacy service if an exception is missing. Record each trade-off explicitly in the design document so business owners approve the balance between risk reduction and operational friction.

## How it works in practice

Approach a VCF security design systematically from governance down to workload enforcement:

1. **Map regulatory and business security requirements.** Identify frameworks that apply to the organization (such as PCI DSS, HIPAA, ISO 27001, or internal policies). Record data classification levels, encryption mandates, audit retention periods, and approved exception workflows before choosing technical controls.
2. **Design role separation and tenant boundaries.** Define distinct administrative groups for management infrastructure, security policy authoring, audit read-only access, and tenant operations. In VCF Automation, complete organization onboarding with pre-validated networking plumbing in place so each Org Admin operates strictly within assigned quotas, networks, and projects.
3. **Establish a tiered network security model.** Separate management, infrastructure, and workload networks first. Build security groups using tags and attributes (for example, `tier:database`, `env:prod`, `app:payments`) instead of brittle IP lists. Start new micro-segmentation rules in monitor or log-only mode during a change window, validate legitimate application flows, then enforce block rules incrementally.
4. **Plan encryption, certificates, and secrets.** Select an external, highly available KMS topology for data-at-rest encryption. Standardize TLS certificate issuance and renewal across vCenter, NSX, VCF Automation, and VCF Operations. Eliminate shared local admin accounts except for audited break-glass credentials stored outside the platform.
5. **Configure continuous compliance and controlled remediation.** Define machine-readable baselines covering host settings, guest OS configurations, and critical file integrity. Enable alerting for unauthorized file changes and drift. Test rules that auto-remediates drift in a non-production environment first, and schedule automated remediation windows around sensitive business periods such as market close.
6. **Integrate centralized logging and incident response.** Forward authentication logs, firewall drop events, API audit trails, and compliance findings to a tamper-resistant SIEM. Define alert thresholds and escalation paths so high-severity events trigger immediate triage during both business hours and off-hours change windows.

In the financial services firm's remediation rollout, the architect keeps production payment apps in monitor-only firewall mode for two weeks to catalog batch jobs and monitoring agents. Only after application owners sign off on the flow map does the security team enforce default-deny east-west rules.

:::predict Auditors find unauthorized file changes two hours after a quarterly scan, while a trading workload has an approved configuration exception until the next maintenance window. What control design detects the change without blindly disrupting the exception?
Answer: Apply continuous compliance monitoring with an explicitly scoped, owned, expiring exception, and route the finding through the approved remediation workflow. The exception must not suppress unrelated drift or become permanent.
:::

:::warning Common pitfalls
- **Granting broad vCenter or NSX access to tenant admins.** Handing infrastructure admin roles to application teams bypasses Organization guardrails and undermines audit separation of duties. Delegate tenant tasks to an Org Admin instead.
- **Turning on default-deny rules without baselining traffic.** Enforcing strict NSX distributed firewall policies before mapping application dependencies, backups, and monitoring flows causes immediate production outages.
- **Relying only on annual or quarterly compliance scans.** Static audits miss unauthorized file changes and drift that occur days after an assessment. Continuous monitoring and controlled auto-remediation close that exposure window.
- **Co-locating key management inside the encrypted cluster.** Placing the sole KMS server on storage that requires that KMS to decrypt creates an unrecoverable startup deadlock after a full power event.
- **Sharing administrative accounts.** Using a single root or admin login across multiple engineers breaks non-repudiation and complicates forensic investigations after an incident.
- **Auto-remediating without exception management.** Enforcing global configuration remediation on legacy workloads that require documented deviations can interrupt critical business processes during peak hours.
:::

:::exam-lens Exam focus
For exam `2V0-13.25` objective `vmware-vcf-arch-3.9`, prepare for scenario questions that evaluate architectural security decisions and AMPRS trade-offs:

- Apply **least privilege** and **separation of duties** when designing RBAC across management domains, workload domains, and VCF Automation Organizations.
- Understand how an **Org Admin** operates within pre-configured **networking plumbing** and guardrails rather than managing core fabric infrastructure.
- Choose **micro-segmentation** and tag-based distributed firewall policies to prevent lateral movement while keeping policies portable during workload migration.
- Distinguish **point-in-time compliance audits** from **continuous enforcement** that detects unauthorized file changes and auto-remediates approved baselines.
- Identify **encryption key management** dependencies, especially external KMS placement and certificate lifecycle planning.
- Evaluate trade-offs between security rigor, operational manageability, and performance impact, and document any risk acceptance with compensating controls.

Look for constraints in the exam prompt such as compliance mandates, multi-tenant requirements, or limited security staff. Select the design that reduces attack surface systematically while remaining maintainable.
:::

## Summary

Designing for security in VMware Cloud Foundation layers identity controls, tenant isolation, network segmentation, encryption, and continuous compliance across both management and workload planes. Separate platform administration from tenant Org Admin responsibilities inside VCF Automation once networking plumbing is in place. Use NSX micro-segmentation with tag-based policies to restrict lateral movement, manage encryption keys externally, centralize security logging, and apply continuous compliance monitoring that detects unauthorized file changes and safely auto-remediates drift.
