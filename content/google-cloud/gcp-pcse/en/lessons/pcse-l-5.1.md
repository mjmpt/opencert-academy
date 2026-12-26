---
id: pcse-l-5.1
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-5.1]
lang: en
title: "Adhering to regulatory and industry standards requirements for the cloud"
summary: "Apply the shared responsibility model, determine compliance scope, configure Assured Workloads, Access Transparency, Access Approval, organization policies, and regionalization, and map regulatory controls to Google Cloud services."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/framework/security/compliance
    title: "Meet regulatory, compliance, and privacy needs (Google Cloud)"
    checked: 2026-12-08
    expect: ["compliance"]
  - url: https://cloud.google.com/docs/security/overview/whitepaper
    title: "Google security overview (Google Cloud)"
    checked: 2026-12-08
    expect: ["shared responsibility"]
  - url: https://cloud.google.com/assured-workloads/docs/overview
    title: "Overview of Assured Workloads (Google Cloud)"
    checked: 2026-12-08
    expect: ["assured workloads"]
  - url: https://cloud.google.com/cloud-provider-access-management/access-transparency/docs/overview
    title: "Overview of Access Transparency (Google Cloud)"
    checked: 2026-12-08
    expect: ["access transparency"]
  - url: https://cloud.google.com/cloud-provider-access-management/access-approval/docs/overview
    title: "Overview of Access Approval (Google Cloud)"
    checked: 2026-12-08
    expect: ["access approval"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A multinational healthcare and payments enterprise is migrating regulated workloads (HIPAA patient records in the US, EU sovereign data under GDPR, and a PCI-DSS cardholder data environment) onto Google Cloud. The compliance officer presents three mandates before go-live: regulated workloads must be strictly isolated in scope from non-regulated corporate apps, data and administrative support personnel access must stay within approved geographic regions with cryptographic customer approval before any Google support engineer can view customer content, and external auditors will request technical evidence proving network segmentation, encryption, and full audit log coverage. You must architect the compliance environment and map every mandate to native Google Cloud controls.
:::

## What you need to know

### Evaluating the shared responsibility model

Under the **shared responsibility model**, security and regulatory compliance are divided between Google Cloud and the customer, shifting based on service model:

- **Google's responsibility (security *of* the cloud)**: Physical data centers, hardware lifecycle, network backbone, host virtualization, and compliance certifications of the underlying platform (ISO 27001, SOC 2, PCI-DSS infrastructure, HIPAA BAA coverage).
- **Customer's responsibility (security *in* the cloud)**:
  - **IaaS (Compute Engine)**: Customer manages OS patching, host firewalls, IAM, encryption key choices, VPC design, and application code.
  - **PaaS / Containers (GKE, Cloud Run, App Engine)**: Google manages underlying hosts/control planes (partially or fully depending on Autopilot vs Standard), while the customer manages container images, runtime policies, IAM, network policies, and data controls.
  - **SaaS / Managed data & AI (BigQuery, Cloud Storage, Gemini Enterprise)**: Google patches and operates the service, while the customer owns IAM governance, data classification, regional placement, CMEK/EKM, VPC Service Controls, and audit log review.
- **Compliance is never inherited automatically**: Running on a PCI-DSS or HIPAA-certified Google Cloud service does not make your application compliant until you configure the required customer controls and sign the relevant agreements (such as a HIPAA BAA).

### Determining scope and technical needs

**Scope reduction** is one of the highest-leverage compliance patterns:

- **Isolate regulated environments into dedicated folders and projects**: Never mix cardholder data (PCI-DSS) or PHI (HIPAA) in the same project or VPC as general marketing websites. Dedicated **folders** (`fldr-pci-cde`, `fldr-hipaa`) and projects shrink the Cardholder Data Environment (CDE) or regulated boundary that auditors must inspect.
- **Separate compute, data, network, and storage needs**: Check whether the regulation requires dedicated single-tenant compute (**Sole-Tenant Nodes** for hardware isolation or licensing), strict geographic **regionalization** (regional vs multi-regional vs global services), specific network segmentation (separate VPCs, VPC Service Controls, Cloud NGFW), or specific storage immutability (**Bucket Lock** retention policies).

### Assured Workloads

**Assured Workloads** automates the creation and continuous monitoring of compliance-ready **folders** aligned to specific regulatory frameworks (such as **EU Data Boundary**, **HIPAA**, **FedRAMP Moderate/High**, **CJIS**, **IL4**, **Australia**, **Canada**, or **Japan** sovereign controls):

- **Automated Organization Policies**: On folder creation, Assured Workloads automatically applies strict constraints (restricting resource locations to approved regions, restricting available Google Cloud services to framework-compliant services, and requiring CMEK where mandated).
- **Data residency and personnel access controls**: Depending on the selected compliance regime, Assured Workloads enforces **regionalized services** and restricts Google support/engineering personnel access by geography or security clearance (for example, US Persons or EU-based support staff).
- **Continuous compliance monitoring**: Detects violations of the regime's guardrails inside Security Command Center (`ASSURED_WORKLOADS` compliance findings). Note: Assured Workloads applies its guardrails to a **folder** created specifically by Assured Workloads (you cannot convert an existing non-compliant folder retroactively without moving compliant projects in).

### Access Transparency and Access Approval

Regulated industries often demand visibility and control over **cloud provider administrative access** (for example, when Google support investigates a support ticket):

- **Access Transparency**: Generates near-real-time, immutable audit logs whenever Google personnel access your customer content (including the engineer's location, reason/support ticket ID, affected resource, and timestamp). Note: Access Transparency requires an eligible Google Cloud support tier / Assured Workloads or Enterprise support and is enabled at the Organization level.
- **Access Approval**: Builds on top of Access Transparency by giving you **explicit cryptographic approval control**. Before Google support personnel can access your customer content during troubleshooting, Google sends an approval request (to Cloud Console, email, or Pub/Sub). Only after an authorized customer approver (`roles/accessapproval.approver`) signs/approves the request (for a bounded time window) is access permitted. Combine Access Approval with **Cloud EKM Key Access Justifications** so external KMS keys also automatically reject any request lacking a valid customer-approved justification.

### Regionalization and mapping compliance requirements

When mapping regulatory frameworks (GDPR, HIPAA, PCI-DSS) to Google Cloud controls:

- **Regionalization of data and services**: Enforce `constraints/gcp.resourceLocations` to lock storage, databases, KMS keys, and AI endpoints to specific regions (for example `in:eu-locations` or `in:us-locations`). Avoid global or multi-regional endpoints when strict single-country/single-region residency is required, and verify where metadata or logs are stored (route Cloud Logging buckets to regional buckets like `europe-west4` instead of `global`).
- **Network and access segmentation**: Map segmentation mandates to separate VPCs, Cloud NGFW policies, Private Service Connect, and **VPC Service Controls** perimeters.
- **Audit log coverage and evidence**: Map logging/monitoring mandates to Cloud Audit Logs (Admin Activity + Data Access logs), VPC Flow Logs, centralized locked Cloud Logging buckets, and Security Command Center compliance benchmark dashboards (PCI-DSS, CIS, NIST 800-53, HIPAA).

### Comparing compliance governance controls

| Control | Primary function | Preventive or detective | Key compliance benefit |
|---|---|---|---|
| Assured Workloads | Provisions compliance-aligned folders | Both (policies + SCC monitoring) | Enforces regionality, service allowlists, and personnel controls |
| Organization Policies (`gcp.resourceLocations`) | Restricts resource regions and configs | Preventive | Guarantees data residency at resource creation time |
| Access Transparency | Logs Google staff access to customer data | Detective / Audit evidence | Proves when, why, and from where Google personnel accessed content |
| Access Approval | Requires customer approval before Google access | Preventive | Gives customers explicit sign-off over support/maintenance access |
| Security Command Center Compliance Reports | Evaluates posture against CIS, PCI, NIST, HIPAA | Detective / Continuous | Maps live controls to audit evidence and flags gaps |

## How it works in practice

You build a segmented compliance hierarchy isolating the EU GDPR environment and PCI-DSS scope.

First, create an **Assured Workloads** folder for the EU workload using the `EU_REGIONS_AND_SUPPORT` compliance regime so resource locations, compliant services, and EU-based support controls are enforced automatically from day one:

```bash
# Create an Assured Workloads regulated folder for EU workloads
gcloud assured workloads create \
  --organization=123456789012 \
  --location=europe-west4 \
  --display-name="EU-Regulated-Workloads" \
  --compliance-regime=EU_REGIONS_AND_SUPPORT \
  --billing-account=billingAccounts/012345-6789AB-CDEF01
```

Second, create a regional Cloud Logging bucket (`europe-west4`) with a locked retention policy so audit logs themselves never leave the EU region (`global` logging buckets are not restricted to EU storage by default):

```bash
# Create a regional locked log bucket inside europe-west4 for EU audit compliance
gcloud logging buckets create eu-audit-logs \
  --location=europe-west4 \
  --retention-days=2555 \
  --enable-analytics \
  --project=sec-eu-logging-01

gcloud logging buckets update eu-audit-logs \
  --location=europe-west4 \
  --locked \
  --project=sec-eu-logging-01
```

Third, enable **Access Transparency** and **Access Approval** on the regulated folder (or organization) so every Google support interaction is logged and requires customer authorization, and inspect **Key Access Justifications** if using Cloud EKM:

```bash
# Enable Access Approval on the regulated project/folder for Compute, Storage, and BigQuery
gcloud access-approval settings update \
  --project=prod-eu-patient-01 \
  --enrolled_services="all" \
  --notification_emails="sec-approvers@enterprise.example"

# Grant the dedicated compliance approvers group permission to approve requests
gcloud projects add-iam-policy-binding prod-eu-patient-01 \
  --member="group:compliance-approvers@enterprise.example" \
  --role="roles/accessapproval.approver"
```

Fourth, isolate the PCI-DSS cardholder data environment (`prod-pci-cde`) in its own dedicated VPC and **VPC Service Controls** perimeter, enable **Data Access audit logs** on all CDE data services, enforce **CMEK** and **Uniform bucket-level access**, and export **Security Command Center** compliance reports (PCI-DSS / HIPAA / CIS benchmarks) to provide continuous audit evidence.

:::warning Common pitfalls
- **Assuming Google Cloud compliance certifications make your deployed app automatically compliant.** Google certifies the underlying infrastructure and services (shared responsibility *of* the cloud), while you remain responsible for IAM, encryption choices, network segmentation, logging, and data residency (*in* the cloud).
- **Routing EU or sovereign audit logs into the default `global` Cloud Logging bucket.** Compliance residency mandates cover logs too. Create regional Cloud Logging buckets (`europe-west4`) and configure organization/folder log settings or aggregated sinks to keep log storage inside the required region.
- **Trying to apply Assured Workloads retroactively to an existing populated folder.** Assured Workloads provisions and governs a new compliance folder; existing projects must be migrated into the Assured Workloads folder (after ensuring their existing resources comply with its policies).
- **Enabling Access Transparency without Access Approval when explicit pre-access sign-off is required.** Access Transparency *records* Google personnel access after or during the event (detective), whereas **Access Approval** *blocks* access until a customer approver approves the request (preventive).
- **Mixing regulated and non-regulated workloads in a single Shared VPC or project.** Putting general corporate workloads in the same project or flat VPC as cardholder or PHI workloads expands the audit scope dramatically, increasing audit cost and compliance risk.
:::

:::predict An auditor confirms that a regulated folder enforces approved resource locations. A support access event appears in the audit evidence, but the customer had no approval request to accept or reject before the access. Which control is missing for that requirement?
Access Approval is missing or not enrolled for the affected service. A location policy controls where supported resources may be created, while Access Transparency records eligible Google personnel access. Neither provides the customer's pre-access decision. Verify service eligibility and enrollment, assign a tightly scoped approver group, and test the approval notification and expiry path before relying on it for the regulated workload.
:::

:::exam-lens Exam focus
- Apply the **shared responsibility model** across IaaS, PaaS, and SaaS: determine which controls Google manages versus what the security engineer must configure.
- Know **Assured Workloads** for automated compliance folder provisioning (data residency, allowed services, regional/cleared support personnel controls, continuous SCC monitoring).
- Distinguish **Access Transparency** (audit logs of Google personnel access) from **Access Approval** (explicit customer approval required before Google support accesses data) and **Key Access Justifications** (with Cloud EKM).
- Minimize compliance **scope** by isolating regulated workloads into dedicated folders, projects, VPCs, and **VPC Service Controls** perimeters, and enforce **regionalization** across both workload resources and **regional Cloud Logging buckets**.
:::

## Summary

- Under the shared responsibility model, Google secures the cloud platform while customers configure identity, network segmentation, data encryption, logging, and regional placement inside the cloud.
- Isolating regulated workloads (HIPAA, PCI-DSS, GDPR) into dedicated folders, projects, and VPC perimeters minimizes compliance audit scope.
- Assured Workloads enforces compliance-regime organization policies, regionalization, and personnel access restrictions at the folder level.
- Access Transparency provides audit logs of Google staff access, while Access Approval adds explicit customer authorization prior to access.
- Regional Cloud Logging buckets, Data Access audit logs, CMEK, and Security Command Center compliance benchmarks deliver verifiable audit evidence.
