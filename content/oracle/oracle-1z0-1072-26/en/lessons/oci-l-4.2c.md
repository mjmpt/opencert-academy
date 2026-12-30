---
id: oci-l-4.2c
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-4.2]
lang: en
title: "OCI tagging, tag defaults, cost-tracking tags and tag-based access control"
summary: "How free-form tags differ from defined tags, how tag namespaces and tag defaults automate governance, and how tag-based access control restricts OCI IAM policies."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Tagging/Concepts/taggingoverview.htm
    title: "Overview of Tagging (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Tagging"]
  - url: https://docs.oracle.com/iaas/Content/Tagging/Tasks/managingtagsandtagnamespaces.htm
    title: "Tags and Tag Namespace Concepts (Oracle)"
    checked: 2026-12-30
    expect: ["Tags and Tag Namespace Concepts"]
  - url: https://docs.oracle.com/en-us/iaas/Content/Tagging/Tasks/managingtagdefaults.htm
    title: "Managing Tag Defaults (Oracle)"
    checked: 2026-12-30
    expect: ["Managing Tag Defaults"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cost Attribution and Environment Guardrail Request
Finance cannot separate cloud spend inside a shared `Apps` compartment because engineers invented inconsistent key names such as `costcenter`, `Cost_Center`, and `dept` when creating instances. At the same time, security wants development teams to manage only resources tagged as `dev` while preventing them from touching `prod` resources inside the same shared compartment. You need structured cost-tracking tags, automatic creator attribution on new resources, and tag-based access control.
:::

## Free-form tags vs defined tags and tag namespaces

OCI supports two tagging models, and the choice between them determines whether you can enforce schemas, track costs, and control IAM access:

- **Free-form tags**: Simple unverified `key: value` metadata strings attached directly to a resource. Anyone with permission to create or update the resource can apply or edit free-form tags. They require no schema, cannot restrict allowed values, **cannot be used for cost tracking**, and **cannot be referenced in IAM policies**.
- **Defined tags**: Structured tags governed by a **tag namespace** and **tag key definition**. Applied in `<namespace>.<key>=<value>` format (for example, `Operations.Environment=dev`), defined tags require explicit IAM permission (`use tag-namespaces`) to apply or modify, support predefined value lists, can be marked as **cost-tracking tags**, and power **tag-based access control (TBAC)**.

| Capability | Free-form tags | Defined tags |
|---|---|---|
| Schema and tag namespace | None | Defined inside a **tag namespace** in a compartment |
| Value validation | Free text only | Free text or predefined list of allowed values |
| Cost-tracking in Usage Reports | Not supported | Supported (enable cost-tracking flag on tag key) |
| Tag variables (`${iam.principal.name}`) | Not supported | Supported (including via tag defaults) |
| Tag-based access control (TBAC) | Not supported | Supported in IAM policy `where` clauses |
| Dedicated IAM permission to edit | No (anyone managing resource can edit) | Yes (`use tag-namespaces` / `manage tag-namespaces`) |

A **tag namespace** acts as the container for related tag key definitions and resides in a compartment (commonly a governance compartment or root). If a tag namespace is no longer wanted for new resources, you **retire** it first. Retired namespaces cannot be used to apply new tags, though existing tagged resources keep their metadata until removed. You can **reactivate** a retired namespace, or **delete** it only after retiring it.

## Automating governance with tag defaults and cost-tracking tags

Relying on engineers to remember tags during deployment leads to untagged resources. **Tag defaults** solve this by automatically applying defined tags to every new resource created inside a compartment (and inheriting down to its child compartments).

When configuring a tag default on a compartment, an administrator selects a defined tag key and sets either:

- **A static default value** (for example, automatically setting `Finance.CostCenter=CC-4100` on every resource created inside the `Analytics` compartment), or
- **A tag variable** such as `${iam.principal.name}` (records the IAM username or instance/dynamic-group principal who created the resource), `${iam.principal.type}`, or `${oci.datetime}`, or
- **User-applied value**, which forces the person or automation pipeline creating the resource to supply a value from the defined tag's allowed list before provisioning succeeds.

To enable **cost-tracking**, toggle the cost-tracking flag on the defined tag key definition inside its namespace (OCI allows up to 10 active cost-tracking tag keys per tenancy). Once active, that defined tag key appears as a filter and grouping dimension in OCI Cost Analysis and Usage Reports.

:::predict Predict before checking: you create a tag default on the `Apps` compartment setting `Operations.CreatedBy=${iam.principal.name}` and enable cost tracking on `Operations.CostCenter`. Does the tag default retroactively add `Operations.CreatedBy` to existing Compute instances launched last month?
No. Tag defaults apply only at resource **creation time** for newly created resources in the compartment and its subcompartments. Existing resources keep their current tags until updated explicitly (for example via bulk tagging or CLI scripts).
:::

## Tag-based access control (TBAC) in IAM policies

Tag-based access control lets you write one reusable IAM policy that grants or restricts access based on defined tags attached to the **target resource**, the **target compartment**, or the **calling principal (or group)**:

| Condition variable | What it inspects | Example `where` expression |
|---|---|---|
| `target.resource.tag.<ns>.<key>` | Defined tag on the target resource being accessed | `where target.resource.tag.Operations.Environment = 'dev'` |
| `target.resource.compartment.tag.<ns>.<key>` | Defined tag on the compartment holding the target resource | `where target.resource.compartment.tag.Compliance.Tier = 'pci'` |
| `request.principal.tag.<ns>.<key>` | Defined tag on the calling user or dynamic group | `where request.principal.tag.Operations.Team = 'payments'` |
| `request.principal.group.tag.<ns>.<key>` | Defined tag on an IAM group the caller belongs to | `where request.principal.group.tag.Operations.Env = target.resource.tag.Operations.Environment` |

Notice the dynamic matching pattern in the fourth row: by comparing `request.principal.group.tag` against `target.resource.tag`, a single policy statement can authorize dozens of application teams to manage only resources carrying their own team tag, without multiplying policy statements as new teams onboard.

## Interactive lab: enforce tag-based least privilege

Use the policy evaluator below to scope `app_devs` inside the shared `Apps` compartment. Currently, `allow-devs-all-env` grants `app_devs` access across all `Operations.Env` tags. Because OCI IAM has no explicit `Deny` rule, disable the overly broad rule and enable only the rules scoped to `Operations.Env=dev`, while keeping `Operations.Env=prod` resources and `tag-namespaces` governance restricted.

```oca-lab
{
  "id": "oci-l-4-2c-tbac-policy",
  "type": "policy",
  "title": "OCI Tag-Based Access Control (TBAC) Evaluation",
  "prompt": "Disable allow-devs-all-env and enable only the scoped ALLOW rules so app_devs can manage Operations.Env=dev instances and read Operations.Env=dev buckets, while prod resources and tag-namespaces remain implicitly denied.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "rules": [
    {
      "id": "allow-devs-all-env",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "*",
      "resource": "tag:Operations.Env=*",
      "enabled": true
    },
    {
      "id": "allow-dev-instances",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "manage:instances",
      "resource": "tag:Operations.Env=dev:instances",
      "enabled": false
    },
    {
      "id": "allow-dev-buckets",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "read:buckets",
      "resource": "tag:Operations.Env=dev:buckets",
      "enabled": false
    },
    {
      "id": "allow-devs-tag-admin",
      "effect": "ALLOW",
      "subject": "app_devs",
      "action": "manage:tag-namespaces",
      "resource": "tag:Operations.Env=admin:tag-namespaces",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "app_devs manages Compute instances tagged Operations.Env=dev",
      "subject": "app_devs",
      "action": "manage:instances",
      "resource": "tag:Operations.Env=dev:instances",
      "expect": "ALLOW",
      "explain": "Enable allow-dev-instances so developers can manage dev-tagged instances."
    },
    {
      "label": "app_devs reads Object Storage buckets tagged Operations.Env=dev",
      "subject": "app_devs",
      "action": "read:buckets",
      "resource": "tag:Operations.Env=dev:buckets",
      "expect": "ALLOW",
      "explain": "Enable allow-dev-buckets for read access to dev-tagged buckets."
    },
    {
      "label": "app_devs attempts to terminate instances tagged Operations.Env=prod",
      "subject": "app_devs",
      "action": "manage:instances",
      "resource": "tag:Operations.Env=prod:instances",
      "expect": "DENY",
      "explain": "Disable allow-devs-all-env so prod-tagged instances fall back to implicit deny."
    },
    {
      "label": "app_devs attempts to modify Operations tag namespace definitions",
      "subject": "app_devs",
      "action": "manage:tag-namespaces",
      "resource": "tag:Operations.Env=admin:tag-namespaces",
      "expect": "DENY",
      "explain": "Keep allow-devs-tag-admin disabled. Restricting tag-namespaces prevents users from retagging prod resources to dev."
    }
  ]
}
```

## Protecting tag namespaces and building TBAC with the OCI CLI

TBAC is only as trustworthy as your control over **who can apply or modify tags**. If a developer with `manage instances` in `Apps` also holds `use tag-namespaces` on the `Operations` namespace, that developer could theoretically update a `prod` instance's tag to `Operations.Env=dev` (if they already had update access) or tag new resources improperly to claim access. Therefore, separate **tag governance** (`manage tag-namespaces`, `use tag-namespaces`, `manage tag-defaults`) from workload developers, or restrict `use tag-namespaces` using `where` conditions so developers can apply only specific values.

Create a tag namespace, a cost-tracking defined tag key with allowed values, a tag default, and a TBAC policy using the OCI CLI:

```bash
# 1. Create a tag namespace in the Governance compartment
oci iam tag-namespace create \
  --compartment-id "$GOVERNANCE_COMPARTMENT_OCID" \
  --name "Operations" \
  --description "Governance and environment tags"

# 2. Create a cost-tracking defined tag key with predefined values
oci iam tag create \
  --tag-namespace-id "$OPS_NAMESPACE_OCID" \
  --name "Env" \
  --description "Workload lifecycle stage" \
  --is-cost-tracking true \
  --validator '{"validatorType":"ENUM","values":["dev","stage","prod"]}'

# 3. Set a tag default on Apps so new resources default to dev if unspecified
oci iam tag-default create \
  --compartment-id "$APPS_COMPARTMENT_OCID" \
  --tag-definition-id "$ENV_TAG_DEF_OCID" \
  --value "dev" \
  --is-required false

# 4. Create the TBAC policy on the Apps compartment
oci iam policy create \
  --compartment-id "$APPS_COMPARTMENT_OCID" \
  --name "AppDevs-Dev-TBAC" \
  --description "Allow AppDevs to manage only dev-tagged compute instances" \
  --statements '[
    "Allow group AppDevs to manage instance-family in compartment Apps where target.resource.tag.Operations.Env='\''dev'\''",
    "Allow group AppDevs to read buckets in compartment Apps where target.resource.tag.Operations.Env='\''dev'\''"
  ]'
```

:::warning Tagging and TBAC misconfigurations
- **Trying to reference free-form tags in policies**: Free-form tags are ignored by IAM policy conditions (`target.resource.tag` works strictly on **defined tags** inside a namespace).
- **Granting `manage all-resources` alongside TBAC**: If `AppDevs` holds `manage all-resources` in `Apps` (which includes `use tag-namespaces`), they can edit tags and bypass tag boundaries. Always scope permissions to specific families (`instance-family`, `buckets`) and keep `tag-namespaces` restricted.
- **Expecting `manage` on resources to work without `use tag-namespaces`**: When a compartment enforces a **required** tag default (`User-applied value`), users creating resources in that compartment must hold `use tag-namespaces` on the namespace used by the tag default.
:::

:::exam-lens Exam focus: tagging, tag defaults, and TBAC (oci-4.2)
Expect exam items distinguishing: (1) **defined tags** (require a tag namespace, support predefined lists, cost-tracking up to 10 active keys per tenancy, tag defaults, and TBAC) from **free-form tags** (ad-hoc, no cost tracking, no IAM policies); (2) **tag defaults** (apply automatically at resource creation time, support variables like `${iam.principal.name}`, inherit to child compartments); and (3) **TBAC variables** (`target.resource.tag.<ns>.<key>`, `request.principal.group.tag.<ns>.<key>`) paired with strict control of `tag-namespaces` permissions.
:::
