---
id: ocif-l-4.2b
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-4.2]
lang: en
title: "Tagging for cost tracking, compartment quotas, and service limits"
summary: "Organize cloud spend with OCI Free-Form and Defined Tags, enforce compartment resource boundaries with Quotas, and manage tenancy Service Limits."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Tagging/Concepts/taggingoverview.htm
    title: "Overview of Tagging (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Tagging"]
  - url: https://docs.oracle.com/iaas/Content/General/Concepts/servicelimits.htm
    title: "Limits by Service (Oracle)"
    checked: 2026-12-30
    expect: ["Limits by Service"]
  - url: https://docs.oracle.com/iaas/Content/General/Concepts/resourcequotas.htm
    title: "Overview of Compartment Quotas (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Compartment Quotas"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-team governance escalation
Three issues surfaced on the same afternoon in a growing OCI tenancy: two teams deploying into a shared networking compartment need separate cost attribution per project, a student sandbox group accidentally launched expensive GPU shapes, and a production Kubernetes rollout failed because the tenancy reached its regional VCN or OCPU ceiling. Solving these requires **OCI Tagging**, **Compartment Quotas**, and **Service Limits**.
:::

## Free-Form Tags versus Defined Tags for cost tracking

When multiple applications share a compartment (such as `SharedCompute` or `SharedNetwork`), grouping costs solely by compartment no longer tells finance which project owns each resource. **OCI Tagging** attaches key-value metadata directly to cloud resources so Cost Analysis, Budgets, and Cost Reports can slice spend accurately.

OCI offers two tag types, and choosing between them matters both operationally and on the exam:

1. **Free-Form Tags**: Simple, unstructured `key: value` strings (for example, `Project: Alpha`) that any user with permission to create or update a resource can type freely. Because there is no schema enforcement, typos (`costcenter`, `CostCenter`, `cost-center`) fragment billing reports, and **Free-Form Tags cannot be used directly for Cost-Tracking in Budgets** (or strict IAM tag-based policies).
2. **Defined Tags**: Schema-governed tags managed inside a **Tag Namespace** (such as `Finance.CostCenter`) with strict **Tag Keys** and optional **predefined value lists** (for example, allowing only `Retail`, `Payments`, or `Analytics`). Only authorized tag administrators can define namespaces and keys, preventing spelling drift. Crucially:
   - Defined tags can be flagged as **Cost-Tracking Tags** (up to 10 active cost-tracking tag keys per tenancy) so they appear as dedicated filter/grouping columns in **Cost Analysis**, **Budgets**, and **Cost Reports**.
   - **Tag Defaults** can automatically apply mandatory defined tags (including dynamic variables such as `${iam.principal.name}` for creator tracking) whenever anyone creates a resource inside a compartment.

| Tagging feature | Free-Form Tags | Defined Tags |
|---|---|---|
| **Schema and namespace** | None (unstructured text) | Managed inside a **Tag Namespace** (`Namespace.Key`) |
| **Allowed-value validation** | None (typos possible) | Supports predefined lists and Tag Defaults |
| **IAM access control** | Tied to resource update permission | Separate IAM permissions to manage namespaces vs apply tags |
| **Cost-Tracking Tags & Budgets** | Not supported for cost-tracking tags | **Supported** (mark as Cost-Tracking Tag for Cost Analysis & Budgets) |
| **Tag Defaults (auto-apply at creation)** | No | **Yes** (enforce tags automatically per compartment) |

## Service Limits versus Compartment Quotas

Resource provisioning in OCI is governed by two complementary boundaries: **Service Limits** (imposed by Oracle on your tenancy) and **Compartment Quotas** (imposed by your own tenancy administrators on specific compartments).

- **Service Limits**: Default maximum quantities of resources Oracle allocates per tenancy (per region or per Availability Domain), such as the maximum number of VCNs per region, maximum `VM.Standard.E5.Flex` OCPUs per AD, or maximum Object Storage buckets. Service limits protect both Oracle's shared capacity and customers from runaway automation. When a legitimate production workload needs higher capacity, an administrator checks current usage under **Governance & Administration -> Tenancy Management -> Limits, Quotas and Usage** and submits a **Service Limit Increase** request to Oracle Support.
- **Compartment Quotas**: Hard resource-count limits written as policy-like statements by **tenancy administrators** to restrict how much of the tenancy's Service Limit a specific **compartment** may consume. Compartment Quotas allow three statement actions:
  1. **`set`**: Sets the maximum count for a resource in a compartment (for example, `set compute-core quota standard-e5-core-count to 10 in compartment DevSandbox`).
  2. **`unset`**: Removes a specific quota restriction.
  3. **`zero`**: Completely blocks provisioning of a specific resource type inside that compartment (for example, `zero compute-core quota gpu-a10-count in compartment DevSandbox`).

Notice how **Compartment Quotas** differ from **Budgets**: a Budget monitors dollars and sends email warnings; a Compartment Quota blocks the API request *before* an unauthorized GPU or oversized database is created.

## How Quota policies and Tag Defaults work together

In large tenancies, **Tag Defaults** and **Compartment Quotas** operate as an automated guardrail pair inside every new project compartment:

1. **Tag Defaults enforce accountability**: When an administrator creates a child compartment (`ProjectAlpha`), they attach a Tag Default requiring `Finance.CostCenter = Alpha` and `Operations.Owner = ${iam.principal.name}`. Even if an engineer launches a Compute VM using Terraform or the CLI without specifying tags, OCI injects both Defined Tags automatically at creation time so zero untagged spend leaks into Cost Analysis.
2. **Compartment Quotas enforce technical boundaries**: Alongside the Tag Default, the tenancy admin writes a Quota policy scoped to `ProjectAlpha` capping standard Compute OCPUs (`set compute-core quota standard-e5-core-count to 16 in compartment ProjectAlpha`), zeroing out expensive GPU or Bare Metal shapes (`zero compute-core quota ...`), and limiting Block Volume storage (`set block-storage quota total-storage-gb to 2000 in compartment ProjectAlpha`).
3. **Tenancy Service Limits stay protected**: Because `ProjectAlpha` cannot consume beyond its Quota, sandbox teams cannot exhaust the tenancy's shared regional Service Limits and accidentally block production autoscaling pools in sibling compartments.

Administrators can inspect current regional usage against tenancy Service Limits using the OCI Console or CLI before planning large cutovers:

```bash
# Check current Compute service limit values and regional usage in AD-1
oci limits value list \
  --compartment-id ocid1.tenancy.oc1..exampletenancy \
  --service-name compute \
  --availability-domain "Uocm:PHX-AD-1" \
  --output table
```

:::exam-lens Service Limits versus Compartment Quotas versus Budgets
Keep these three governance controls crisp for `ocif-4.2`:
- **Tenancy hits Oracle's default regional ceiling** (e.g., `ServiceLimitExceeded`) -> Request a **Service Limit Increase** from Oracle.
- **Admin wants to block developers from creating GPU shapes or >8 OCPUs in `DevSandbox`** -> Create a **Compartment Quota** (`zero` or `set`).
- **Finance wants an email alert when `DevSandbox` spend reaches 80% of $500** -> Create an **OCI Budget**.
:::

## Interactive decision lab: tagging, quotas, and limits governance

Walk through the three governance escalations below and select the exact OCI control that resolves each ticket.

```oca-lab
{
  "id": "ocif-l-4-2b-governance-branch",
  "type": "branch",
  "title": "Resolve tagging, quota, and service limit governance tickets",
  "prompt": "Choose the exact OCI governance control needed for cost attribution, sandbox guardrails, and regional capacity limits.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "start": "g1",
  "nodes": {
    "g1": {
      "prompt": "Ticket 1: Finance needs reliable Cost Analysis filtering and Budget alerts by CostCenter across shared compartments, without typos like 'cost-center' or 'CostCtr'.",
      "choices": [
        {
          "label": "Create a Defined Tag namespace (Finance.CostCenter) with predefined allowed values, mark it as a Cost-Tracking Tag, and attach a Tag Default to compartments",
          "next": "g2",
          "verdict": "best",
          "outcome": "Schema-enforced cost attribution with automatic defaults",
          "explain": "Defined Tags prevent typos, support Tag Defaults for automatic application, and integrate directly as Cost-Tracking Tags in Cost Analysis and Budgets."
        },
        {
          "label": "Instruct developers to type a Free-Form Tag named CostCenter on each VM",
          "next": "g2",
          "verdict": "avoid",
          "outcome": "Prone to typos and unusable as a Cost-Tracking Tag",
          "explain": "Free-Form Tags lack schema enforcement and cannot serve as Cost-Tracking Tags for Budgets."
        },
        {
          "label": "Use a Compartment Quota to enforce CostCenter labels",
          "next": "g2",
          "verdict": "avoid",
          "outcome": "Quotas cap resource quantities, not metadata tags",
          "explain": "Compartment Quotas restrict counts of compute cores, VCNs, or volumes rather than applying metadata tags."
        }
      ]
    },
    "g2": {
      "prompt": "Ticket 2: An administrator wants to make it impossible for anyone in the StudentSandbox compartment to provision any GPU instances.",
      "choices": [
        {
          "label": "Create a Compartment Quota using the 'zero' statement for GPU cores on StudentSandbox",
          "next": "g3",
          "verdict": "best",
          "outcome": "Hard API-level block on GPU creation in StudentSandbox",
          "explain": "A Compartment Quota 'zero' statement blocks launching GPU shapes inside the target compartment immediately."
        },
        {
          "label": "Set an OCI Budget of $50 on StudentSandbox",
          "next": "g3",
          "verdict": "avoid",
          "outcome": "Sends an email alert after money is spent; does not block GPUs",
          "explain": "Budgets notify only after spend crosses a threshold and never stop API launches."
        },
        {
          "label": "Submit a Service Limit Decrease request to zero for the whole tenancy",
          "next": "g3",
          "verdict": "avoid",
          "outcome": "Blocks GPUs in production compartments across the entire tenancy too",
          "explain": "Service Limits apply tenancy-wide per region/AD; Compartment Quotas scope restrictions to StudentSandbox alone."
        }
      ]
    },
    "g3": {
      "prompt": "Ticket 3: A production OKE deployment in Frankfurt fails because the tenancy reached the default Oracle ceiling of 50 Virtual Cloud Networks (or OCPU limit) in that region.",
      "choices": [
        {
          "label": "Submit a Service Limit Increase request from the Tenancy Limits page in the OCI Console",
          "verdict": "best",
          "outcome": "Raises the Oracle-enforced regional ceiling for your tenancy",
          "explain": "Only a Service Limit Increase approved by Oracle raises the tenancy-wide regional or AD capacity limit."
        },
        {
          "label": "Write a Compartment Quota 'set' statement higher than the tenancy Service Limit",
          "verdict": "avoid",
          "outcome": "Cannot exceed Oracle's underlying Service Limit",
          "explain": "Compartment Quotas can only restrict a compartment to less than or equal to the tenancy's Service Limit."
        },
        {
          "label": "Raise the monthly OCI Budget amount",
          "verdict": "avoid",
          "outcome": "Budgets do not alter technical capacity limits",
          "explain": "Budgets track financial spend thresholds and have zero effect on technical resource limits."
        }
      ]
    }
  }
}
```

:::predict Your tenancy has a Service Limit of 20 `VM.Standard.E5.Flex` OCPUs in `AD-1`. An administrator writes a Compartment Quota `set` rule allowing up to 30 `VM.Standard.E5.Flex` OCPUs in the `ProdApp` compartment. How many OCPUs can `ProdApp` actually launch in `AD-1`?
Only **20** OCPUs. A **Compartment Quota** can never grant more capacity than the tenancy's underlying **Service Limit**; if `ProdApp` needs 30 OCPUs, the administrator must request a **Service Limit Increase** from Oracle to raise the tenancy limit first.
:::

:::warning Governance pitfalls to avoid
- **Confusing Free-Form Tags with Cost-Tracking Tags**: Always create **Defined Tags** when finance requires clean cost allocation and Budget tag filters.
- **Using IAM policies instead of Compartment Quotas for numeric caps**: IAM policies control *whether* a group can create a resource type (`manage instance-family`), not *how many* OCPUs or volumes they may create. Numeric caps require **Compartment Quotas**.
- **Waiting until launch day to check Service Limits**: Check **Limits, Quotas and Usage** early before major migrations or disaster-recovery failovers so Oracle can approve higher GPU, OCPU, or FastConnect limits in advance.
:::

Combining **Defined Tags** (with Tag Defaults) for clean cost attribution, **Compartment Quotas** for internal guardrails, and proactive **Service Limit** tracking completes OCI financial and operational governance.
