---
id: ace-l-1.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.2]
lang: en
title: "Billing accounts and linking projects"
summary: "Understand billing accounts, payments profiles, the roles needed to link projects and how costs map to projects."
origin: ai-draft
sources:
  - url: https://cloud.google.com/billing/docs/concepts
    title: "Billing concepts (Google Cloud)"
    checked: 2026-11-23
    expect: ["billing account", "payments profile"]
  - url: https://cloud.google.com/billing/docs/how-to/modify-project
    title: "Enable, disable, or change billing for a project (Google Cloud)"
    checked: 2026-11-23
    expect: ["billing account"]
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Google Cloud)"
    checked: 2026-11-23
    expect: ["resource hierarchy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
Finance asks you why a new project cannot create any VMs: the console says billing is not enabled. In the same meeting they want to know which department caused last month's spike and who is allowed to move projects between their two billing accounts. You need to explain how billing accounts relate to projects and who may change that relationship.
:::

## Billing account types and project links

### Billing account and payments profile

A **Cloud Billing account** holds the payment method and receives the charges for the projects linked to it. It is a resource of its own, not a project. It is connected to a **payments profile**, which stores the legal name, address and payment instruments. One payments profile can serve several billing accounts, and one billing account can pay for many projects.

There are two kinds of billing account for most people. A **self-serve** account pays by card or direct debit and is billed automatically. An **invoiced** account is paid by invoice and is set up through sales. The exam does not ask you to choose one for a scenario very often; it asks how roles and links work.

### One project, one billing account

A project is linked to **at most one** billing account at a time, and a billing account can have many projects. Without a link (or with a closed account) the project can still exist, but paid services stop working. Free-tier resources and the free trial credit also need the link to be active. If the billing account is closed or suspended, projects linked to it stop being able to use paid resources, and a resource may be shut down after a grace period.

You can change the link at any time, but the person doing it needs rights on both sides: permission to change billing on the project and permission to link projects on the billing account.

### Billing roles

| Role | Scope | Allows |
|---|---|---|
| Billing Account Administrator (`roles/billing.admin`) | Billing account | Manage everything, including IAM on the account |
| Billing Account User (`roles/billing.user`) | Billing account | Link projects to the account |
| Billing Account Viewer (`roles/billing.viewer`) | Billing account | View costs and usage |
| Project Billing Manager (`roles/billing.projectManager`) | Project or organization | Link and unlink the project's billing account |
| Billing Account Creator (`roles/billing.creator`) | Organization | Create billing accounts |

The key exam fact: to attach a project to a billing account, you need a role with the right permission on the project (such as Project Billing Manager or Owner) **and** Billing Account User or Administrator on the billing account. Having Project Owner alone is not enough, because the project's owner may not be trusted with the company's payment method.

### Cost attribution

Charges are recorded against the project that used the service and against the billing account that paid. Reports can then be grouped by project, service, SKU, location and **labels**. Labels are key-value pairs set on resources, and they flow into billing data so you can split costs across teams inside one project or across several.

## Link and audit project billing

Resolve the finance meeting in four steps.

1. See which billing account a project uses:

```bash
gcloud billing projects describe ecom-web-dev-4822
```

The output shows `billingAccountName` and `billingEnabled`. If `billingEnabled` is false the project has no active billing.

2. List the billing accounts you can see:

```bash
gcloud billing accounts list
```

3. Link the project:

```bash
gcloud billing projects link ecom-web-dev-4822 --billing-account=0X0X0X-0X0X0X-0X0X0X
```

A person lacking the Billing Account User role on that account receives a permission error naming `billing.resourceAssociations.create`. Granting the role on the billing account fixes it:

```bash
gcloud billing accounts add-iam-policy-binding 0X0X0X-0X0X0X-0X0X0X \
  --member="group:platform-team@retail.example" --role="roles/billing.user"
```

4. Check cost by project in the Billing console reports or in exported data (lesson 1.2b).

In Terraform, a project and its link are declared together:

```hcl
resource "google_project" "dev" {
  name            = "E-commerce web dev"
  project_id      = "ecom-web-dev-4822"
  folder_id       = var.dev_folder_id
  billing_account = var.billing_account_id
}
```

### Designing around billing

Some organizations use one billing account for the whole company, because cost reports are consolidated and committed-use discounts are shared. Others use one per business unit when invoices have to be separate or paid by different legal entities. Both are fine. What matters for administration is deciding who holds Billing Account User, and giving that role to a controlled group rather than to every project creator.

When you migrate a project between billing accounts, existing resources keep running with no interruption, and charges follow the new account from the moment of the link. Historical cost stays on the old account.

### A worked permission check

Suppose Dana is Project Owner on `ecom-web-dev-4822` and wants to move it from the `retail-trial` billing account to `retail-main`. She runs the link command and gets a permission error. The error is correct. Owner on the project gives her the right to detach the project from `retail-trial`, but nothing on `retail-main` allows her to attach projects to it. The platform administrator grants her group `roles/billing.user` on `retail-main` only, not on the whole organization, and the command then succeeds. If Dana had been the one to lose the old link without having a new one, the project would have stayed unbilled and its VMs would have stopped after the grace period. The safe sequence is always: get the role on the target account, link to the target, then confirm with `gcloud billing projects describe` that `billingEnabled` is true.

Subaccounts, which resellers use, exist but are out of scope for this exam. What you should recall is the shape: organization, billing account, projects, with billing roles granted on the billing account and project-level roles granted on the project.

## Operational gotchas to watch for

- **Assuming Project Owner can set billing.** Without a billing role on the account, the link fails.
- **Granting Billing Account Administrator broadly.** It also controls IAM on the account. Give most people Billing Account User or Viewer.
- **Linking a trial project to a company account by accident.** Review the project's account before you create expensive resources.
- **Expecting the free trial credit to cover everything.** It has an expiry and a service scope. Read the credit terms in the billing console.
- **Closing a billing account with projects still linked.** Those projects lose paid service access. Move them first.
- **No labels.** Without labels, a single project shared by several teams cannot be split in cost reports.

:::predict Finance splits one billing account into two subaccounts for separate business units while keeping the same parent payments profile. Does moving an existing project between billing accounts delete running VMs?
No. Relinking a project to a new active Cloud Billing account changes where future usage charges accrue without stopping running VMs or deleting storage. Only disabling billing entirely (or leaving a project without an active billing account) suspends billable services and risks shutdown.
:::

Document every project's billing account ID, owning cost center, and label taxonomy (`env`, `team`, `cost-center`) in your provisioning checklist so monthly cost allocation stays transparent across departments.

:::exam-lens What the exam tests
- Name the roles needed to link a project to a billing account and why two permissions are involved.
- Explain that a project links to one billing account at a time.
- Diagnose "billing is not enabled" as a missing or inactive link.
- Choose the least-privilege billing role for finance, platform and auditing staff.
- Use labels and project structure to attribute cost.
:::
