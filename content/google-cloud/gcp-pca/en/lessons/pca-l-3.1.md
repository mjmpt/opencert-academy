---
id: pca-l-3.1
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-3.1]
lang: en
title: "Designing for security: IAM, resource hierarchy and separation of duties"
summary: "How to design identity and access on Google Cloud: organizations, folders and projects, IAM roles and policies, groups, service accounts and least privilege, deny policies, organization policies and separation of duties."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview"
    checked: 2026-11-24
    expect: ["iam"]
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy"
    checked: 2026-11-24
    expect: ["resource hierarchy"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Organization Policy Service overview"
    checked: 2026-11-24
    expect: ["organization policy"]
  - url: https://cloud.google.com/architecture/framework/security
    title: "Well-Architected Framework: security pillar"
    checked: 2026-11-24
    expect: ["security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief IAM audit eliminates primitive Owner roles across production projects
A fintech company grew from 10 to 300 engineers in two years. Its Google Cloud organization has 180 projects created ad hoc, many engineers have the Owner role on production projects "to move faster", service accounts are shared across applications, and an auditor found that the same person can change payment code and approve its release. The new CISO asks the architect to redesign identity and access so that it scales, follows least privilege, and enforces separation of duties.
:::

## Design resource hierarchy, IAM policies, and separation of duties

### The resource hierarchy

Google Cloud resources sit in a hierarchy: **organization** at the top, **folders** (which can nest), **projects**, then resources. IAM policies and organization policies set at a level are **inherited** by everything below it. Design the hierarchy around how you want to apply policy: for example folders by environment (production, non-production, sandbox) and then by business unit or team, or the reverse. Projects are the unit of billing, quotas and many IAM boundaries; give each application and environment its own project.

### IAM concepts

- **Principals**: Google accounts, groups, service accounts, federated identities, domains.
- **Roles**: collections of permissions. **Basic roles** (Owner, Editor, Viewer) are too broad for production. **Predefined roles** match services and tasks (for example `roles/storage.objectViewer`). **Custom roles** contain exactly the permissions you choose.
- **Allow policies** bind principals to roles on a resource. **Deny policies** block specific permissions regardless of allow policies, useful as guardrails (for example deny deleting projects except for a platform group).
- **IAM Conditions** limit bindings by attributes such as time, resource name or tags.
- **Principal access boundary** policies limit which resources a principal may access.

Grant roles to **groups**, not individuals, so joiners and leavers are handled in the identity provider.

### Service accounts

Service accounts are identities for workloads. Good practice: one service account per application or workload, least-privilege roles, **no downloaded keys** (use attached service accounts, Workload Identity Federation for GKE, or Workload Identity Federation for external workloads), and impersonation for humans who need to act as a service account temporarily. Organization policies can disable key creation.

### Organization policies

The **Organization Policy Service** sets constraints on what can be done, independent of who has permission: restrict resource locations, disable service account key creation, require OS Login, restrict external IPs on VMs, restrict which domains can be granted IAM roles (domain-restricted sharing), require uniform bucket-level access. They are inherited and can be overridden only where allowed.

### Separation of duties

No single person should be able to perform conflicting actions, such as writing code and approving its deployment, or administering IAM and auditing it. Implement it by:

- Separate groups for developers, release approvers, security administrators and auditors.
- Deployments only through pipelines; humans have no direct write access to production.
- Approval steps in the pipeline by a different group.
- Security and audit logs in a separate project that application teams cannot modify.
- Break-glass accounts for emergencies, monitored and reviewed.

### Least privilege over time

Use **IAM Recommender** and the **Policy Analyzer** to find unused permissions and replace broad roles with narrower ones. Review access quarterly.

### Designing the folder structure

Two common patterns exist. **Environment first** (production, non-production at the top, then business units) makes it easy to apply strict policies to all production at once. **Business unit first** (retail, payments at the top, then environments) suits companies whose units have very different rules or budgets. Many organizations combine them with a shallow structure: a few top-level folders for shared services, security and sandboxes, and environment folders inside business units. Whichever you choose, keep the tree shallow (three or four levels), name folders consistently, and automate project creation so every project lands in the right place with labels for owner, cost center and data classification.

```oca-walkthrough
{
  "id": "pca-l-3-1-org-hierarchy",
  "mode": "flow",
  "platform": "Cloud Resource Manager",
  "title": "IAM and Org Policy inheritance across the hierarchy",
  "caption": "Policies applied at higher nodes cascade downward to simplify enterprise governance.",
  "trademark": "Illustrative architecture schematic aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud, BigQuery, GKE, Cloud Run, Pub/Sub, Dataflow, and Cloud Interconnect are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "nodes": [
    {
      "id": "org",
      "label": "Organization",
      "sub": "Root domain"
    },
    {
      "id": "folder",
      "label": "Folders",
      "sub": "Prod / Non-Prod"
    },
    {
      "id": "proj",
      "label": "Projects",
      "sub": "Billing & isolation"
    },
    {
      "id": "res",
      "label": "Resources",
      "sub": "VMs / Buckets / BQ"
    }
  ],
  "steps": [
    {
      "label": "1. Organization root",
      "note": "Global guardrails like allowed regions and domain-restricted sharing apply here.",
      "activeNodes": [
        "org"
      ]
    },
    {
      "label": "2. Departmental folders",
      "note": "Separate Production, Staging, and Sandbox policies cleanly.",
      "activeNodes": [
        "folder"
      ]
    },
    {
      "label": "3. Project trust boundary",
      "note": "Projects isolate APIs, billing, quotas, and workload IAM bindings.",
      "activeNodes": [
        "proj"
      ]
    },
    {
      "label": "4. Individual resources",
      "note": "Effective permissions are the union of inherited Allow bindings minus Deny policies.",
      "activeNodes": [
        "res"
      ]
    }
  ]
}
```

## Apply least privilege with groups, custom roles, and conditions

The architect's redesign:

1. **Hierarchy**: organization `fintech.example` with folders `production`, `non-production`, `sandbox`, `shared-services`, `security`; inside production, folders per business line; one project per application per environment, created by a project factory pipeline.
2. **Groups** from the identity provider synced to Cloud Identity: `payments-devs`, `payments-release-approvers`, `platform-admins`, `security-admins`, `auditors`.
3. **Roles**: developers get Viewer-level predefined roles in production and full predefined developer roles in non-production; deployments to production run as a pipeline service account; release approvers can approve pipeline steps but cannot change code repositories.
4. **Guardrails**: organization policies for EU-only locations, no service account keys, uniform bucket-level access, domain-restricted sharing; a deny policy preventing anyone but `platform-admins` from deleting production projects.
5. **Audit**: logs routed to a locked log bucket in the `security` folder; `auditors` have read-only access there.

A deny policy as a guardrail:

```json
{
  "displayName": "Deny project deletion except platform admins",
  "rules": [{
    "denyRule": {
      "deniedPrincipals": ["principalSet://goog/public:all"],
      "exceptionPrincipals": ["principalSet://goog/group/platform-admins@fintech.example"],
      "deniedPermissions": ["cloudresourcemanager.googleapis.com/projects.delete"]
    }
  }]
}
```

Owner bindings on production drop from 140 to 3 break-glass identities.

### Access reviews and joiner-mover-leaver

Access design fails when people change jobs. Tie Google Cloud groups to the HR-driven identity lifecycle: when someone joins, they get group memberships for their role; when they move teams, old groups are removed; when they leave, the identity provider disables them everywhere. Run quarterly reviews where group owners confirm members, and use IAM Recommender reports to remove unused roles.

Prefer Workload Identity Federation for external CI/CD and Kubernetes workloads so services exchange short-lived tokens instead of downloading static JSON key files.

:::predict Why should Google Cloud IAM policies assign roles to Google Groups rather than individual user emails?
Groups keep permissions aligned with job functions so onboarding, transfers, and offboarding update access centrally without policy sprawl.
:::

:::warning Avoid granting primitive Owner/Editor roles or long-lived service account keys
- **Basic roles in production.** Owner and Editor grant far too much. Use predefined or custom roles.
- **Roles granted to individuals.** Leavers keep access. Grant to groups.
- **Shared service accounts.** One compromise affects many apps. One service account per workload.
- **Service account keys.** They leak. Use attached identities and federation; block key creation.
- **Flat project structure.** Policies cannot be applied consistently. Design folders around policy needs.
- **Same person codes and approves.** Separate duties through groups and pipelines.

- **Break-glass accounts without monitoring.** Emergency accounts with high privileges are attractive targets. Store their credentials securely, alert on every sign-in and review each use.
:::

:::exam-lens Trace IAM inheritance from Organization down to individual resources
- Design organizations, folders and projects for policy inheritance.
- Choose basic, predefined or custom roles, allow and deny policies, and conditions.
- Apply service account best practices and keyless authentication.
- Use organization policies as guardrails.
- Implement separation of duties with groups, pipelines and separate audit projects.

Key takeaways:

- The resource hierarchy carries IAM and organization policies down to resources.
- Grant least-privilege roles to groups; avoid basic roles in production.
- One service account per workload, with no keys.
- Organization policies and deny policies are guardrails that hold regardless of permissions.
- Separation of duties keeps any one person from completing a risky action alone.
- Keep the folder tree shallow and automate project creation with labels for owner, cost center and data classification.
:::
