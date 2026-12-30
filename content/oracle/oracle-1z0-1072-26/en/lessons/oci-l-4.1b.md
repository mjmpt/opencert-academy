---
id: oci-l-4.1b
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-4.1]
lang: en
title: "OCI compartments: hierarchy, isolation, moving resources and quotas"
summary: "How OCI compartments organize resources up to six levels deep across regions, support resource moves and cross-compartment wiring, and enforce compartment quotas."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Identity/Tasks/managingcompartments.htm
    title: "Managing Compartments (Oracle)"
    checked: 2026-12-30
    expect: ["Managing Compartments"]
  - url: https://docs.oracle.com/en-us/iaas/Content/Quotas/Concepts/resourcequotas.htm
    title: "Overview of Compartment Quotas (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Compartment Quotas"]
  - url: https://docs.oracle.com/iaas/Content/Identity/Concepts/overview.htm
    title: "Overview of Identity and Access Management (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Identity and Access Management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Sandbox Cost and Isolation Incident
Three application teams deployed test Compute instances and databases directly inside the tenancy root compartment. One team accidentally terminated a shared development database, and another team launched high-memory GPU shapes in a sandbox project, exhausting the tenancy service limit before production scale-out could run. You need a compartment hierarchy that isolates each team, moves existing instances out of the root compartment without rebuilding them, and caps GPU and database consumption in sandbox compartments.
:::

## What compartments do and how the root compartment works

A **compartment** is a logical, global container used to organize and isolate OCI cloud resources for access control, cost tracking, and quota enforcement. Every OCI resource you create (such as a Compute instance, VCN, subnet, Block Volume, or Object Storage bucket) must reside in **exactly one compartment**. When you open the Console in any subscribed region, the compartment picker filters which resources you view, even though the compartment object itself spans all subscribed regions in the tenancy.

Every tenancy begins with a **root compartment**, named after the tenancy and sharing the tenancy's OCID. Members of the `Administrators` group have full permissions in the root compartment and every subcompartment beneath it. Deploying application workloads directly in the root compartment makes least-privilege delegation difficult because policies attached to the root compartment cascade downward to every child compartment. Best practice is to reserve the root compartment for tenancy-wide IAM objects, network hubs, or shared billing policies, and place workloads in dedicated child compartments.

## Designing a compartment hierarchy (up to 6 levels deep)

OCI lets you nest compartments inside other compartments **up to 6 levels deep** below the root compartment. A logical structure mirrors your organization's ownership, environment lifecycle, or shared infrastructure model rather than copying a physical region layout. Because compartments are global, you do not need separate top-level compartments per region unless regulatory or administrative ownership differs by geography.

```text
Root Compartment (Level 0 - Tenancy)
├── SharedServices (Level 1)
│   ├── CoreNetwork (Level 2)      <-- Hub VCNs, DRGs, FastConnect
│   └── SecurityLogging (Level 2)  <-- Audit archives, Vaults
├── Engineering (Level 1)
│   ├── AppProd (Level 2)          <-- Production compute & DB
│   ├── AppStage (Level 2)
│   └── Sandbox (Level 2)          <-- Tight compartment quotas
└── Finance (Level 1)
    └── Reporting (Level 2)
```

Two naming rules trip up engineers during migrations. First, a compartment name must be **unique within its immediate parent compartment**, so `Engineering/Prod` and `Finance/Prod` can coexist cleanly, while two `Prod` compartments under `Engineering` cannot. Second, a compartment name cannot exceed 100 characters and may contain only letters, numbers, periods, hyphens, underscores, and plus signs.

:::predict Predict before checking: an application team wants their Compute instances in `Engineering/AppProd` to attach to a subnet located in `SharedServices/CoreNetwork`. Do you have to move the subnet into `AppProd` first?
No. Resources in different compartments can interact across compartment boundaries. As long as an IAM policy grants the instance owners (or service) `use` permission on `virtual-network-family` (or `subnets`) in `CoreNetwork`, the instance in `AppProd` can use a VNIC in the `CoreNetwork` subnet.
:::

## Moving resources, moving compartments, and deleting safely

To clean up the root compartment in the opening incident without rebuilding running servers, you can **move resources** and even **move entire compartments** to a new parent in the hierarchy. Most OCI resources (including Compute instances, VCNs, Block Volumes, and buckets) support changing their compartment directly via the Console or `change-compartment` CLI command.

When you move a resource from Compartment A to Compartment B, keep three operational behaviors in mind:

1. **Policies switch immediately**: Policies granting access in Compartment A stop applying to the moved resource; the policies in Compartment B (and B's ancestors) govern the resource right away. Verify that the owning team holds permissions in Compartment B before moving the resource, or they will lose visibility in the Console.
2. **Attached dependencies do not move automatically**: Moving a Compute instance does **not** move its attached Block Volumes, boot volume, or VCN subnet. If you want everything consolidated, move each resource explicitly or check cross-compartment policy grants.
3. **Compartment deletion requires emptiness**: You cannot delete a compartment that still contains active resources or subcompartments. Move or terminate all resources and child compartments first. Deleting a compartment is asynchronous and removes its name once cleanup finishes.

To move a Compute instance from the root compartment to `AppProd` using the OCI CLI:

```bash
# Move an existing compute instance to the target compartment
oci compute instance change-compartment \
  --instance-id "$INSTANCE_OCID" \
  --compartment-id "$APP_PROD_COMPARTMENT_OCID"

# List all subcompartments across the entire tree from root
oci iam compartment list \
  --compartment-id "$TENANCY_OCID" \
  --compartment-id-in-subtree true \
  --access-level ACCESSIBLE \
  --output table
```

Notice the `--compartment-id-in-subtree true` flag. By default, `oci iam compartment list` returns only direct children of the specified `--compartment-id`. Adding `--compartment-id-in-subtree true` walks all nested levels (up to 6 levels deep), and `--access-level ACCESSIBLE` avoids authorization errors when a user can see child compartments without holding `inspect` on every branch.

## Controlling spend and capacity with compartment quotas

Even with clean isolation, a developer with `manage instance-family` in `Sandbox` could still launch expensive GPU shapes or consume the entire tenancy's Compute core **service limit**. **Service limits** are tenancy-wide (or per-region / per-AD) capacity ceilings set by Oracle. **Compartment quotas** are policy-like rules written by tenancy administrators to carve out or block a subset of those limits per compartment.

Quota statements use three verbs (`set`, `unset`, and `zero`) and **must be created in the root compartment** by a member of `Administrators` (or a group granted `manage quotas` in the tenancy):

- **`zero`**: Sets the allowed count of a resource in the target compartment to zero, completely blocking creation (for example, blocking GPU shapes or Autonomous Databases in `Sandbox`).
- **`set`**: Establishes a hard numeric ceiling for a resource in the compartment (for example, capping standard E5 cores at 16 in `Sandbox`).
- **`unset`**: Removes a specific quota restriction so the compartment falls back to the tenancy service limit (often paired with `zero` wildcard rules to allow only one specific shape family).

```text
zero compute-core quotas in compartment Sandbox
unset compute-core quota standard-e5-core-count in compartment Sandbox
set compute-core quota standard-e5-core-count to 16 in compartment Sandbox where request.region = 'us-ashburn-1'
zero database quotas in compartment Sandbox
```

| Control mechanism | Who sets it | Scope | What happens when exceeded |
|---|---|---|---|
| Service limits | Oracle (raise via Console support request) | Tenancy, region, or availability domain | API rejects resource creation across the tenancy |
| Compartment quotas | Tenancy administrators (policy in root) | Named compartment (and subcompartments if inherited) | API blocks resource creation in that compartment only |
| Budgets | Cost management administrators | Compartment or cost-tracking tag | Sends email/alert notifications; does NOT block provisioning |

Notice how **Budgets** and **Compartment Quotas** solve different problems. A budget alerts you after spending crosses a threshold, whereas a compartment quota prevents the API call from provisioning restricted shapes or exceeding a resource count in the first place.

:::warning Compartment quota and hierarchy pitfalls
- **Quotas do not stop billing for existing resources**: Adding a `zero` quota prevents **new** creations. Existing running resources in that compartment stay active and keep incurring charges until terminated.
- **Forgetting compartment inheritance for policies**: A quota or IAM policy attached at a parent compartment applies downward to its child compartments. Put strict `Sandbox` quotas on the `Sandbox` compartment itself, not on `Engineering`, unless all `Engineering` subcompartments share that limit.
- **Using budgets expecting hard caps**: Budgets only emit alerts. Use compartment quotas when you need a hard technical block against launching unapproved shapes.
:::

:::exam-lens Exam focus: compartments and quotas (oci-4.1)
On the 1Z0-1072-26 exam, remember these exact constraints: (1) compartments are **global** across all subscribed regions and can be nested **up to 6 levels deep** below root; (2) moving a resource immediately switches its governing policies to the destination compartment without automatically moving attached volumes or subnets; (3) **compartment quotas** (`set`, `unset`, `zero`) are written in the root compartment to enforce hard resource caps, whereas **budgets** only send alerts; and (4) a compartment must be empty of all resources and subcompartments before deletion.
:::
