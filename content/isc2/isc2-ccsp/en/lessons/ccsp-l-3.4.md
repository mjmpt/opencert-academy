---
id: ccsp-l-3.4
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-3.4]
lang: en
title: "Planning and implementing security controls for cloud infrastructure"
summary: "How to plan cloud infrastructure controls: physical and environmental protection for on-premises parts, system, storage and communication protection, identification, authentication and authorization in cloud environments, and audit mechanisms such as log collection, correlation and packet capture."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/210/final
    title: "NIST SP 800-210, General Access Control Guidance for Cloud Systems"
    checked: 2026-11-24
    expect: ["access control"]
  - url: https://csrc.nist.gov/pubs/sp/800/63/4/final
    title: "NIST SP 800-63-4, Digital Identity Guidelines"
    checked: 2026-11-24
    expect: ["digital identity"]
  - url: https://cloudsecurityalliance.org/research/cloud-controls-matrix
    title: "CSA Cloud Controls Matrix"
    checked: 2026-11-24
    expect: ["cloud controls matrix"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A logistics company has finished its cloud risk assessment and now must turn the treatments into a control plan for its hybrid environment: an on-premises warehouse server room, two cloud providers and a SaaS ERP. The auditor wants controls mapped to a framework, the operations team wants to know what to implement first, and the CFO wants to see that money goes to the biggest risks. The cloud security lead builds the control plan.
:::

## What you need to know

### Using a control framework

Control catalogs such as **NIST SP 800-53**, **ISO/IEC 27001 Annex A** and the **CSA Cloud Controls Matrix (CCM)** give structured lists of controls. The CCM is cloud-specific and maps to other frameworks, which helps show auditors coverage across standards. Select controls based on risk, then document implementation, responsibility (customer, provider, shared) and evidence.

### Physical and environmental protection (on-premises parts)

Hybrid environments still have rooms, closets and devices on-premises: server rooms, network equipment, branch firewalls, hardware security modules. Controls: physical access control and logging, cameras, environmental monitoring (temperature, humidity, water), UPS and generators, fire suppression, and secure disposal of media.

### System, storage and communication protection

- **System protection**: hardened images, patching, endpoint and workload protection, secure boot, configuration management and drift detection.
- **Storage protection**: encryption at rest with appropriate key ownership, access control, versioning and backups, immutable storage for critical data.
- **Communication protection**: TLS everywhere, private connectivity for hybrid links, segmentation with security groups and firewalls, web application firewalls, DDoS protection, DNS security.

### Identification, authentication and authorization

NIST SP 800-210 gives access control guidance for cloud systems across IaaS, PaaS and SaaS; NIST SP 800-63 covers digital identity and authentication assurance.

- **Identification**: unique identities for every person and workload; a single authoritative identity provider federated to cloud providers and SaaS.
- **Authentication**: MFA for all users, phishing-resistant methods (FIDO2 security keys, platform authenticators) for administrators; workload identity federation instead of long-lived keys.
- **Authorization**: role-based or attribute-based access, least privilege, separation of duties, just-in-time elevation, periodic access reviews, and automated deprovisioning from HR events.

### Audit mechanisms

- **Log collection**: cloud audit logs (management and data), OS and application logs, network flow logs, SaaS audit logs, identity logs.
- **Correlation**: a SIEM correlates events across sources and raises alerts (for example sign-in from a new country followed by a role change).
- **Packet capture**: traffic mirroring services and virtual taps capture packets for deep investigation where needed; captures contain sensitive data and must be protected and retained briefly.
- **Time synchronization** and **log integrity** protection.

### Prioritizing

Implement controls that reduce the highest risks first and that are cheap and broad: MFA, blocking public storage, logging, least privilege. Then add depth: segmentation, advanced detection, DLP.

### Compensating controls

Sometimes the preferred control is not possible: a legacy system cannot use MFA, or a SaaS service does not support customer-managed keys. A **compensating control** reduces the same risk another way: put the legacy system behind a gateway that enforces MFA, restrict its network access to a jump host, add monitoring for unusual use, or limit the data stored in the SaaS service. Document why the primary control is not possible, how the compensating control addresses the risk, who approved it and when it will be reviewed. Auditors accept compensating controls when the reasoning and evidence are clear.

### Control inheritance

Controls operated by the provider are **inherited** by the customer: physical security, hypervisor patching, hardware disposal. List them in the control plan with the evidence source (provider report section), so the plan is complete and auditors see which controls the customer does not operate itself.

## How it works in practice

The lead's control plan (extract):

| Control area | Control | Framework mapping | Responsibility | Priority |
|---|---|---|---|---|
| Identity | SSO with MFA for all; FIDO2 keys for admins | CCM IAM, 800-53 IA-2 | Customer | 1 |
| Identity | JIT admin roles with approval; quarterly access reviews | CCM IAM, 800-53 AC-2, AC-6 | Customer | 1 |
| Storage | Block public access organization-wide; CMEK for Restricted data | CCM DSP, 800-53 SC-28 | Customer | 1 |
| Logging | Central SIEM with cloud, SaaS and identity logs; 1-year retention | CCM LOG, 800-53 AU-2, AU-6 | Customer | 1 |
| Network | Segmented VPCs, WAF for public apps, private hybrid links | CCM IVS, 800-53 SC-7 | Customer (config), provider (infrastructure) | 2 |
| Systems | Hardened images, weekly rebuilds, workload protection agents | CCM TVM, 800-53 CM-6, SI-2 | Customer | 2 |
| Physical (warehouse room) | Badge access, camera, temperature and water sensors, UPS | 800-53 PE | Customer | 2 |
| Packet capture | Traffic mirroring on demand for investigations, 7-day retention | 800-53 AU, IR | Customer | 3 |
| Provider physical | Data center controls | Provider reports | Provider | Evidence yearly |

Correlation rule example:

```
Rule: risky-admin-activity
Trigger: sign-in from new country or unmanaged device
  AND within 30 minutes: role assignment change OR logging configuration change
Severity: high
Response: page on-call, suspend session through identity provider, open incident
```

Each control has an owner, an implementation date and evidence (configuration exports, screenshots avoided in favor of automated reports).

### Measuring control effectiveness

Controls must be checked, not just deployed: percentage of users with phishing-resistant MFA, number of public storage findings, mean time to revoke access for leavers, log source coverage, and alert response times. Report these to the risk committee so the control plan shows real reduction in risk.

### Worked example: control evidence

A control plan becomes useful when each requirement has an implementation owner and evidence source. For a privileged access control, evidence might include the approved role definition, current membership, elevation approval records, and a periodic review result. A policy document alone does not demonstrate that the production configuration follows it. The team also defines what happens when the control fails, who receives the alert, and how quickly access is removed. Provider inherited controls need evidence within scope for the service and period under review. Shared controls need a clear split: the provider may operate the platform capability while the customer configures its tenant policy. Metrics should measure coverage and operation, such as the portion of privileged users enrolled in the required authentication method and the time to revoke a departed worker. Sampling should be risk based and reproducible. Findings become tracked remediation items with owners and dates, then the next review confirms closure using evidence.

:::predict An audit dashboard reports full privileged account coverage, but temporary support accounts are outside the inventory. What should the control owner verify?
Reconcile the privileged role assignments with support and emergency account lists. Check approval, authentication and expiry evidence for each omitted identity. Recalculate coverage using the full population and schedule a follow-up check after the missing accounts are enrolled or disabled.
:::

:::warning Common pitfalls
- **Controls without a framework mapping.** Audits become long debates. Map controls to standards.
- **Shared identities and long-lived keys.** Accountability and security suffer. Unique identities, federated, keyless.
- **Logging without correlation.** Signals stay isolated. Use a SIEM with correlation rules.
- **Packet captures kept indefinitely.** They contain sensitive data. Retain briefly and protect.
- **Forgetting on-premises parts of hybrid environments.** A weak server room undermines cloud controls. Include them.
- **Controls deployed but never measured.** Gaps go unnoticed. Track effectiveness metrics.
:::

:::exam-lens Exam focus
- Plan physical and environmental controls for on-premises parts of cloud environments.
- Implement system, storage and communication protection.
- Design identification, authentication and authorization for cloud environments.
- Use audit mechanisms: log collection, correlation, packet capture.
- Map controls to frameworks and prioritize by risk.
:::

## Summary

- Select controls from frameworks such as NIST SP 800-53, ISO/IEC 27001 and the CSA CCM, based on risk.
- Protect systems, storage and communications in every layer the customer controls.
- Strong identity, authentication and authorization are the first priority.
- Collect, correlate and protect logs; capture packets only when needed.
- Measure control effectiveness and report it.
