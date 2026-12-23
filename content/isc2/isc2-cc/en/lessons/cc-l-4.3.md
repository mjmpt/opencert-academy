---
id: cc-l-4.3
exam: isc2-cc
exam_version: "exam outline effective 2026-09-01"
objective_ids: [cc-4.3]
lang: en
title: "Cloud security: service and deployment models, shared responsibility and common risks"
summary: "The NIST definition of cloud computing (essential characteristics, service and deployment models), who secures what under the shared responsibility model, and the common cloud risks (misconfiguration, weak identity, data exposure, AI services) with their controls."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "SP 800-145, The NIST Definition of Cloud Computing (NIST)"
    checked: 2026-12-23
    expect: ["cloud computing", "essential characteristics"]
  - url: https://csrc.nist.gov/glossary/term/cloud_computing
    title: "Cloud computing (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["cloud computing"]
  - url: https://csrc.nist.gov/glossary/term/software_as_a_service
    title: "Software as a service (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["software"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Misconfigured cloud bucket exposes exported customer files
A travel agency moves its booking system, email and file storage to the cloud over six months. A security researcher then emails them: a storage bucket with 80,000 passport scans is open to the internet. The cloud provider's support team replies that their platform is secure and the bucket settings were the customer's choice. The agency's managing director is confused: "I thought the cloud provider handled security." The new security officer is asked to explain who is responsible for what, and to stop it happening again.
:::

## Compare service models, deployment models, and shared responsibility

### What cloud computing is

NIST SP 800-145 defines **cloud computing** as a model for enabling convenient, on-demand network access to a shared pool of configurable computing resources that can be rapidly provisioned and released with minimal management effort.

### Five essential characteristics

1. **On-demand self-service**: customers provision resources themselves, without human interaction with the provider.
2. **Broad network access**: services are available over the network from many device types.
3. **Resource pooling**: the provider serves many customers (**multi-tenancy**) from shared resources.
4. **Rapid elasticity**: resources scale out and in quickly, often automatically.
5. **Measured service**: usage is metered, so customers pay for what they use.

### Service models

- **Infrastructure as a service (IaaS)**: the provider supplies virtual machines, storage and networks. The customer manages the operating system, middleware, applications and data. Example: running your own servers on cloud VMs.
- **Platform as a service (PaaS)**: the provider manages the infrastructure and platform (OS, runtime, database engine). The customer manages applications and data. Example: a managed database or app hosting service.
- **Software as a service (SaaS)**: the provider delivers a complete application. The customer manages its data, users and settings. Example: online email and office suites.

### Deployment models

- **Public cloud**: services offered to the general public by a provider, on shared infrastructure.
- **Private cloud**: used by a single organization, on-premises or hosted.
- **Community cloud**: shared by organizations with common requirements, such as government agencies.
- **Hybrid cloud**: two or more of these combined, with data and applications moving between them.
- **Multicloud** (not a NIST model, but common): using services from several public providers.

### Shared responsibility

In every model, security is **shared** between provider and customer:

- The **provider** is always responsible for the physical datacenters, hardware and the core cloud infrastructure.
- The **customer** is always responsible for its **data**, its **identities and access**, and how it **configures** the services it uses.
- In between, responsibility shifts with the model: in IaaS the customer patches the OS; in PaaS the provider does; in SaaS the provider runs the whole application.

The open bucket is the customer's responsibility: the provider built a secure storage service, but the customer chose public access.

### Common cloud risks

- **Misconfiguration**: public storage, open management ports, disabled logging. A common cause of cloud data exposure.
- **Weak identity and access management**: no MFA, overly broad roles, leaked access keys in code repositories.
- **Insecure interfaces and APIs**: exposed APIs without authentication or rate limits.
- **Data exposure and residency**: data stored in the wrong region or shared too widely.
- **Account hijacking**: stolen admin credentials give control of everything.
- **Lack of visibility**: shadow IT and unknown resources.
- **Vendor lock-in and provider failure**: dependence on one provider's availability and terms.
- **AI services**: data sent to cloud AI services may be stored or used beyond what the organization expects; prompt injection can make AI apps leak data.

### Cloud security controls

- **Strong IAM**: MFA, least privilege roles, no long-lived keys, regular review.
- **Encryption** at rest and in transit, with key management (provider-managed or customer-managed keys).
- **Secure configuration baselines** and **cloud security posture management (CSPM)** tools that detect misconfigurations.
- **Logging and monitoring** of administrative actions and data access.
- **Network controls**: private endpoints, security groups, no public access by default.
- **Contracts and assurance**: service level agreements, data processing terms, provider audit reports (such as SOC 2 or ISO/IEC 27001 certificates), right to audit and exit plans.
- **Backups** independent of a single account or region.

### Cloud exit planning

Contracts should state how data is returned and deleted if the organization leaves the provider, so the exit does not become a data risk of its own.

```oca-walkthrough
{
  "id": "cc-l-4-3-shared-responsibility",
  "mode": "flow",
  "platform": "Cloud Security Model",
  "title": "Shifting control under the shared responsibility model",
  "caption": "As teams move from IaaS to SaaS, the provider manages more infrastructure, while data and identity stay with the customer.",
  "trademark": "Illustrative diagram aligned to the ISC2 Certified in Cybersecurity (CC) exam outline. ISC2 and Certified in Cybersecurity are trademarks of ISC2, Inc. OpenCert Academy is not affiliated with ISC2.",
  "nodes": [
    {
      "id": "iaas",
      "label": "IaaS",
      "sub": "Customer patches OS and apps"
    },
    {
      "id": "paas",
      "label": "PaaS",
      "sub": "Provider manages OS and runtime"
    },
    {
      "id": "saas",
      "label": "SaaS",
      "sub": "Provider runs application"
    },
    {
      "id": "cust",
      "label": "Always Customer",
      "sub": "Data, IAM, and classification"
    }
  ],
  "steps": [
    {
      "label": "1. IaaS control scope",
      "note": "The provider secures physical hosts and hypervisors; the customer configures OS patching, networks, and apps.",
      "activeNodes": [
        "iaas"
      ]
    },
    {
      "label": "2. PaaS control scope",
      "note": "The provider handles OS and runtime maintenance; the customer secures application code and configuration.",
      "activeNodes": [
        "paas"
      ]
    },
    {
      "label": "3. SaaS control scope",
      "note": "The provider operates the application platform; the customer configures tenants, roles, and sharing rules.",
      "activeNodes": [
        "saas"
      ]
    },
    {
      "label": "4. Constant customer duty",
      "note": "Across every model, the customer owns data classification, user lifecycle, and access policies.",
      "activeNodes": [
        "cust"
      ]
    }
  ]
}
```

## Verify who secures data, identity, OS, and hardware

The security officer's response:

```text
Immediate
  - Block public access on the bucket; enable account-wide "block public access"
  - Review access logs: who downloaded what, when (breach assessment)
  - Notify the data protection officer for breach notification decisions
Responsibility map (shared with management)
  Booking system (IaaS VMs): agency patches OS, configures firewall, data, IAM
  Email (SaaS): provider runs app; agency manages users, MFA, sharing settings
  Managed object-storage service: provider runs infrastructure; agency sets access
Ongoing controls
  - MFA for all cloud admins; remove 14 unused access keys
  - CSPM tool: daily scan, alerts for public storage or open ports
  - Encryption at rest with customer-managed keys for passport scans
  - Logging of all data access to a separate security account
  - AI policy: no passport or customer data into public AI tools
  - Review provider SOC 2 report yearly
```

### Explaining to the director

The officer draws a simple table: provider rows (buildings, hardware, platform software) and agency rows (data, users, settings). The open bucket sits in the agency's rows. The director now understands that moving to the cloud moved the hardware work, not the duty to protect customer data.

### Preventing recurrence

The CSPM tool flags two more risky settings in its first week: a database with a public IP address and logging turned off in one region. Both are fixed within a day.

Before deploying sensitive records or enterprise AI assistants in a cloud tenant, confirm regional residency rules, customer-managed key options, and logging responsibilities in the provider agreement. Enable centralized audit logs for identity changes, storage policy updates, and public endpoint exposure so misconfigurations trigger alerts within minutes rather than staying hidden until a breach. Assign clear ownership for cloud security posture reviews between the platform team and security operations. Shared responsibility succeeds only when both sides know exactly which controls they operate and how they verify them continuously.

For each service, make the shared-responsibility model operational with a small control record: the provider-managed layer, the customer setting or task, the accountable owner, and the evidence to review. For a managed object-storage service, that could mean confirming the provider operates the storage infrastructure while the customer controls identities, permissions, public-access settings, retention, and object classification. Before a production migration, test with a non-sensitive sample object: an approved test identity should read it, an unauthenticated request should be denied, and the access event should appear in the audit log. Check the actual console or API settings and retain a dated review record; do not infer safety from a provider’s general platform statement. If a sensitive bucket was exposed, preserve relevant logs and notify the privacy or incident-response owner so they can assess scope, legal duties, and notification decisions. The record should also name the provider assurance report and the data-return and deletion evidence required at contract exit.

:::predict In a SaaS application, who typically manages data classification, user access permissions, and MFA enforcement policies?
The customer remains accountable for their data, user identities, and access configuration even in SaaS.
:::

:::warning Avoid assuming the cloud provider secures your data configuration
- **Believing the provider handles all security.** Data, access and configuration are always the customer's.
- **Confusing service models.** In IaaS the customer patches the OS; in PaaS and SaaS they do not.
- **Leaving default or public settings** on storage and databases.
- **Storing access keys in code.**
- **Ignoring contracts and exit plans** when choosing a provider.
:::

:::exam-lens Assign security responsibilities across IaaS, PaaS, and SaaS
- Recall the NIST essential characteristics of cloud computing.
- Distinguish IaaS, PaaS and SaaS and the deployment models.
- Apply the shared responsibility model to a scenario.
- Identify common cloud risks and the controls for them.

Key takeaways:

- Cloud computing is on-demand, network-accessed, pooled, elastic and metered.
- IaaS, PaaS and SaaS shift more management to the provider in that order.
- Public, private, community and hybrid are the NIST deployment models.
- Customers always own their data, identities and configuration.
- Misconfiguration and weak IAM are the top cloud risks; CSPM, MFA, encryption and logging reduce them.
:::
