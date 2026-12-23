---
id: cdl-l-5.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: en
title: "Cloud security fundamentals: threats, cloud versus on-premises security, the CIA triad and encryption"
summary: "Common threats and their business impact, how security responsibilities change in the cloud, control, compliance, confidentiality, integrity and availability, key security terms, and encryption at rest, in transit and in use."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/security/encryption/default-encryption
    title: "Default encryption at rest (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["at rest"]
  - url: https://cloud.google.com/docs/security/encryption-in-transit
    title: "Encryption in transit (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in transit"]
  - url: https://cloud.google.com/confidential-computing/docs/confidential-computing-overview
    title: "Confidential Computing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["in use"]
  - url: https://cloud.google.com/sensitive-data-protection/docs/sensitive-data-protection-overview
    title: "Sensitive Data Protection overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Sensitive Data Protection"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Board security review before migrating pharmacy prescriptions
A regional pharmacy chain suffered a two-day store shutdown last year after a phishing email unleashed ransomware on a branch workstation. Before approving migration of the core prescription platform to Google Cloud, the board poses three blunt questions to the new CISO: "Which threats pose real business harm? Is the cloud genuinely safer than our locked server room? And how is sensitive patient data protected while stored, transmitted, and actively processed?"
:::

## Common cloud threats and their real business impact

Cloud leaders evaluate threats by operational consequence rather than abstract exploit jargon:

| Threat | How it strikes | Primary business impact |
|---|---|---|
| **DDoS** | Floods public endpoints with bogus requests | Site outages, lost revenue, brand harm |
| **Ransomware** | Encrypts critical files/systems for extortion | Extended downtime, recovery expense, data leaks |
| **Cryptomining** | Hijacks stolen compute keys to mine coins | Surprise cloud bills, degraded app performance |
| **Malware / viruses** | Malicious executables stealing or damaging data | Fraud, remediation cost, service interruption |
| **Phishing** | Deceptive lures capturing user credentials | Account takeover, common ransomware entry point |
| **Misconfiguration** | Over-permissive ACLs or public storage buckets | Accidental data breach, regulatory fines |
| **Unsecured third parties** | Weak supplier/partner portal reused as entry path | Supply-chain compromise |
| **Physical damage** | Fire, flood, power loss, hardware theft | Hardware outage and data destruction |
| **LLM / AI attacks** | Prompt injection, data leakage, model abuse | Exposed PII or harmful automated responses |

Notice that most real-world cloud breaches stem from **customer misconfiguration or compromised credentials**, not attacks breaking Google's physical datacenters.

## Shared security, the CIA triad, and essential terminology

On premises, your organization secures *everything*: fences, generators, switches, hypervisors, OS patches, apps, and user access. In Google Cloud, security is **shared**: Google defends physical facilities, custom hardware, global fiber networks, and managed service platforms, while customers own **identities, IAM permissions, configurations, application code, and data governance**. Software-defined cloud security strengthens consistency: guardrails apply automatically across hundreds of projects and emit immutable audit logs by default.

Five pillars frame every cloud security conversation:

- **Control**: retaining authority over who accesses resources, where records reside, and how encryption keys are managed.
- **Compliance**: satisfying laws, privacy mandates, and sector standards with verifiable evidence.
- **Confidentiality**: ensuring only authorized entities read sensitive records.
- **Integrity**: guaranteeing data stays accurate and unaltered (a modified prescription dosage harms patients directly).
- **Availability**: keeping systems responsive whenever authorized staff and customers need them.

Key operational terms that appear across exam scenarios include **data loss prevention (DLP)** (discovering and protecting sensitive patterns via **Sensitive Data Protection**), **privileged access** (high-impact admin roles requiring MFA and tight monitoring), **least privilege** (granting minimum access required for the job), **zero-trust architecture** (verifying identity, device, and context on every request regardless of network location), **security by default** (shipping protective settings turned on automatically), **security posture**, **cyber resilience**, **firewalls**, and **encryption**.

## Protecting data across all three states

| Data state | Where it resides | Google Cloud default / added protection |
|---|---|---|
| **At rest** | Persistent disks, Cloud Storage, BigQuery, Cloud SQL | **Encrypted by default** automatically; optional customer-managed keys (Cloud KMS) |
| **In transit** | Crossing networks between users, apps, or Google sites | **TLS** for HTTPS to Google Cloud services, with separate controls for application and backend links |
| **In use** | Actively loaded inside CPU/RAM during computation | **Confidential Computing** uses hardware protection to help keep supported VM memory private during processing |

For the pharmacy portal, confirm each connection separately. The public HTTPS connection can terminate at a load balancer. The path from that load balancer to the application needs its own protection and verification. Record the endpoint, the protocol, and the team that owns each certificate.

## Translating the pharmacy board's risk map

```text
Risk                         Primary Google Cloud safeguard              Owner
---------------------------  ------------------------------------------  -------------
Phishing -> ransomware       2-step verification, mail filtering, DR     IT / SecOps
Public storage bucket        Org Policy blocks public access + SCC       Cloud team
Cryptomining on leaked keys  Least privilege, no static keys, budgets    Cloud team
DDoS on patient portal       Cloud Armor at Google's global edge         Cloud team
Prescription data leakage    Sensitive Data Protection + default crypt   Data owner
Physical datacenter disaster Multi-zone HA + cross-region backups        Cloud team
Chatbot prompt injection     Model Armor prompt/output screening         AI team
```

The CISO's honest summary lands well with directors: Google Cloud provides stronger physical security, faster patching, and default encryption than any regional server room can match alone, yet the migration becomes genuinely safer **only** when the pharmacy executes its own identity, MFA, and configuration duties consistently.

## Turning security concepts into day-to-day operational habits

Boards understand frameworks best when paired with concrete everyday actions that staff execute reliably:

- **Preventing misconfiguration before deployment**: apply **Organization Policies** at the root or folder level (blocking public Cloud Storage buckets, prohibiting external IPs on internal databases, restricting deployments to approved geographic regions) so human typos fail safely instead of exposing sensitive records.
- **Protecting encryption keys intentionally**: Google Cloud encrypts data at rest automatically using Google-managed keys (**security by default**). Regulated sectors needing tighter cryptographic control or independent key revocation adopt **customer-managed encryption keys (CMEK)** inside **Cloud Key Management Service (Cloud KMS)** or external key management (EKM).
- **Defending against cryptomining and stolen credentials**: enforce **least privilege** across service accounts, eliminate static long-lived JSON keys downloaded to laptops, enforce **MFA / 2-step verification** everywhere, and configure **Cloud Billing budget alerts** so sudden unexpected GPU or VM spikes trigger instant investigation within hours rather than thirty days later on the monthly invoice.
- **Securing generative AI workloads**: treat prompts and retrieved documents as untrusted user inputs, apply **Model Armor** to screen prompt-injection attempts and sensitive-data leaks, and restrict connected AI agents strictly to least-privilege API scopes.

## Balancing control, compliance, and cyber resilience

Security teams measure success not by claiming zero attacks will ever occur, but by **cyber resilience**: detecting anomalies rapidly, containing compromised identities before lateral movement spreads, maintaining **tested multi-region immutable backups**, and restoring essential customer services (like pharmacy prescription fulfillment) swiftly inside agreed recovery targets.

Assigning clear **shared-responsibility ownership** inside an executive RACI matrix removes ambiguity before incidents strike. Verify annually that IT teams review IAM privileges, developers scan container dependencies, data owners classify regulated PII repositories, and leadership sponsors ongoing phishing and recovery drills across every retail branch and corporate office.

Documenting concrete **encryption and key-rotation standards** alongside least-privilege policies turns abstract boardroom commitments into auditable operational routines. Reviewing **Security Command Center** findings weekly ensures newly launched projects inherit identical protective defaults from day one rather than drifting into risky configurations over time, keeping customer health records safely guarded against accidental exposure. Pair automated posture checks with regular tabletop recovery exercises so staff act decisively during genuine security events and scheduled disaster-recovery audits.

:::predict A healthcare team encrypts patient records at rest in Cloud SQL and uses TLS in transit, yet regulators also require protection while sensitive analytics execute inside VM memory. Which Google Cloud capability closes that third state?
**Confidential Computing.** Hardware-backed memory encryption protects **data in use** while actively processed by CPUs, helping isolate it from the underlying host while computation continues.
:::

:::warning Encryption at rest never prevents a misconfigured public bucket
Default encryption protects against stolen physical hard drives, **not** against an IAM policy granting `allUsers` permission to download objects via HTTPS. Pair encryption with **least privilege**, **Organization Policies**, and **Security Command Center** monitoring.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-5.1
Recognize **cloud threats** (including **cryptomining**, **misconfiguration**, and **LLM attacks**), contrast **on-premises vs. shared cloud security**, distinguish **confidentiality, integrity, and availability**, and map **default encryption (at rest)**, **TLS (in transit)**, and **Confidential Computing (in use)** cleanly.
:::
