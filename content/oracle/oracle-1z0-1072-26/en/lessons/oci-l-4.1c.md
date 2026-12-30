---
id: oci-l-4.1c
exam: oracle-1z0-1072-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [oci-4.1]
lang: en
title: "OCI IAM policies: syntax, verbs, resource types, inheritance and least privilege"
summary: "How OCI IAM additive-only Allow statements work, including cumulative verbs, aggregate versus individual resource types, compartment attachment rules, and conditional policies."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Identity/Concepts/policies.htm
    title: "How Policies Work (Oracle)"
    checked: 2026-12-30
    expect: ["How Policies Work"]
  - url: https://docs.oracle.com/en-us/iaas/Content/Identity/Concepts/policysyntax.htm
    title: "Policy Syntax (Oracle)"
    checked: 2026-12-30
    expect: ["Policy Syntax"]
  - url: https://docs.oracle.com/iaas/Content/Identity/Reference/policyreference.htm
    title: "Policy Reference (Oracle)"
    checked: 2026-12-30
    expect: ["Policy Reference"]
  - url: https://docs.oracle.com/iaas/Content/Identity/Concepts/policygetstarted.htm
    title: "Getting Started with Policies (Oracle)"
    checked: 2026-12-30
    expect: ["Getting Started with Policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Over-Privileged Operations Group Audit
An internal audit flagged the `AppOps` group because a legacy onboarding policy granted them `manage all-resources in tenancy`. An operator can currently delete Object Storage buckets in the `FinanceProd` compartment even though their job only requires viewing Compute instances in `AppProd`, attaching or detaching Block Volumes in `AppProd`, and viewing VCN configurations in `NetworkShared`. You must replace the broad rule with least-privilege OCI IAM policies.
:::

## Additive-only evaluation: why OCI IAM has no Deny statement

In OCI IAM, every request starts as **implicitly denied**. Access is granted exclusively through **Allow** statements inside IAM policy documents. Unlike AWS IAM, **OCI IAM has no explicit `Deny` statement**. Policies are strictly **additive**: if a user belongs to two groups and either group holds an `Allow` statement covering the requested action and compartment, the request succeeds.

Because there is no `Deny` keyword to override an overly broad grant, enforcing least privilege in OCI relies on three mechanisms:

1. **Remove or narrow broad `Allow` statements** rather than trying to write an exception rule.
2. **Scope the `location` clause** to the lowest appropriate compartment instead of `in tenancy`.
3. **Add `where` conditions** to restrict operations, permissions, regions, tags, or network sources on the `Allow` statement itself.

## OCI IAM policy syntax, verbs, and resource types

Every OCI policy statement follows one structured grammar:

```text
Allow <subject> to <verb> <resource-type> in <location> [where <conditions>]
```

Each clause controls a specific part of the authorization check:

- **`<subject>`**: Usually `group <name>` (or `'DomainName'/'GroupName'` for a non-default identity domain) or `dynamic-group <name>`. Special keywords include `any-user`, `any-group`, and `service <service_name>`.
- **`<verb>`**: Cumulative access levels ordered from narrowest to broadest.
- **`<resource-type>`**: Either `all-resources`, an **aggregate family** (such as `instance-family`, `virtual-network-family`, `volume-family`, `object-family`), or an **individual resource type** (such as `instances`, `vcns`, `subnets`, `volumes`, `buckets`, `objects`).
- **`<location>`**: `in tenancy` or `in compartment <compartment_name>` (or a nested path `in compartment Parent:Child`).
- **`where <conditions>`**: Optional filter using `=`, `!=`, or `in (...)`, combinable with `all { ... }` or `any { ... }`.

| Verb | Capabilities included | Example use case |
|---|---|---|
| `inspect` | List resources without reading confidential metadata or resource contents | Auditing resource inventory (`inspect vcns`) |
| `read` | Includes `inspect` plus reading full metadata and actual resource contents | Reading object data or instance metadata (`read instances`) |
| `use` | Includes `read` plus working with existing resources (update, start/stop, attach) without creating or deleting | Attaching existing Block Volumes or launching instances into an existing subnet (`use volumes`) |
| `manage` | Includes `use` plus all permissions, including creating and deleting resources | Full lifecycle ownership by an application team (`manage instance-family`) |

Knowing when to use an **aggregate family** versus an **individual resource type** prevents silent failures. For instance, launching a Compute instance requires `manage instance-family` (or `manage instances` plus `read` on images), `use volume-family` (for boot and block volumes), and `use virtual-network-family` (to attach a VNIC to a subnet). Using an individual resource type like `instances` alone allows listing or managing the instance object, while `instance-family` bundles `instances`, `instance-images`, `volume-attachments`, `console-histories`, and related compute resources.

## Interactive lab: enforce OCI IAM least-privilege rules

Use the policy evaluator below to remediate the `app_ops_group` audit finding. Remember that OCI IAM has no explicit `Deny` statement: any request not covered by an active `ALLOW` rule falls back to an implicit deny. Disable the legacy broad rule and enable only the minimum `ALLOW` rules required for `app_ops_group` to read instances in `app-prod`, use volumes in `app-prod`, and inspect VCNs in `network-shared`, while leaving `finance-prod` buckets denied.

```oca-lab
{
  "id": "oci-l-4-1c-iam-policy",
  "type": "policy",
  "title": "OCI IAM Additive Least-Privilege Evaluation",
  "prompt": "Disable the legacy broad tenancy rule and enable only the scoped ALLOW rules so app_ops_group can read app-prod instances, use app-prod volumes, inspect network-shared VCNs, and cannot delete finance-prod buckets.",
  "trademark": "Illustrative local OCI exercise based on Oracle Cloud Infrastructure documentation. Oracle and Oracle Cloud Infrastructure are trademarks or registered trademarks of Oracle and/or its affiliates. OpenCert Academy is not affiliated with or endorsed by Oracle.",
  "rules": [
    {
      "id": "allow-tenancy-manage-all",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "*",
      "resource": "compartment:*",
      "enabled": true
    },
    {
      "id": "allow-app-read-instances",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "read:instances",
      "resource": "compartment:app-prod/instances",
      "enabled": false
    },
    {
      "id": "allow-app-use-volumes",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "use:volumes",
      "resource": "compartment:app-prod/volumes",
      "enabled": false
    },
    {
      "id": "allow-net-inspect-vcns",
      "effect": "ALLOW",
      "subject": "app_ops_group",
      "action": "inspect:vcns",
      "resource": "compartment:network-shared/vcns",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "app_ops_group reads instances in app-prod",
      "subject": "app_ops_group",
      "action": "read:instances",
      "resource": "compartment:app-prod/instances",
      "expect": "ALLOW",
      "explain": "Enable allow-app-read-instances so operators can view instance metadata in app-prod."
    },
    {
      "label": "app_ops_group attaches volumes in app-prod",
      "subject": "app_ops_group",
      "action": "use:volumes",
      "resource": "compartment:app-prod/volumes",
      "expect": "ALLOW",
      "explain": "Enable allow-app-use-volumes so operators can attach and use existing volumes without deleting them."
    },
    {
      "label": "app_ops_group inspects VCNs in network-shared",
      "subject": "app_ops_group",
      "action": "inspect:vcns",
      "resource": "compartment:network-shared/vcns",
      "expect": "ALLOW",
      "explain": "Enable allow-net-inspect-vcns for read-only VCN inventory visibility."
    },
    {
      "label": "app_ops_group attempts to delete buckets in finance-prod",
      "subject": "app_ops_group",
      "action": "manage:buckets",
      "resource": "compartment:finance-prod/buckets",
      "expect": "DENY",
      "explain": "Disable allow-tenancy-manage-all. Because OCI IAM has no explicit Deny, removing the broad Allow leaves finance-prod implicitly denied."
    }
  ]
}
```

## Policy inheritance, attachment rules, and delegation

Where you **attach** a policy determines both who can edit the policy and which compartments it can reference:

1. **Inheritance flows downward**: A policy attached to the root compartment (`tenancy`) applies to every compartment beneath it. A policy attached to `Engineering` applies to `Engineering` and its subcompartments (`AppProd`, `Sandbox`).
2. **Attachment scope rule**: A policy can reference `in compartment X` only if the policy is attached to `X` or an ancestor of `X`. You cannot attach a policy to `AppProd` and write `in tenancy`, nor attach a policy to `AppProd` and write `in compartment Finance`.
3. **Delegation boundary**: If you attach a policy for `AppProd` to the root compartment (`in compartment Engineering:AppProd`), only root-level policy administrators can modify it. If you attach that policy directly to `AppProd`, a compartment admin granted `manage policies in compartment AppProd` can maintain it locally without gaining rights over sibling compartments.

:::predict Predict before checking: a tenancy administrator grants `NetworkAdmins` `manage policies in compartment SharedServices`. Can a member of `NetworkAdmins` attach a new policy to `SharedServices` that reads `Allow group Auditors to inspect all-resources in tenancy`?
No. The policy's `in <location>` clause cannot refer to a compartment higher than the compartment to which the policy is attached. A statement referencing `in tenancy` must be attached to the root compartment (`tenancy`).
:::

## Conditional policies and CLI verification

When verbs and compartments are still too coarse, add a `where` clause. For example, to let `AppOps` manage instances in `AppProd` except deleting instances (`INSTANCE_DELETE`), or restrict actions to one region (`us-ashburn-1`), combine `request.permission` or `request.region` inside `where`:

```text
Allow group AppOps to read instances in compartment Engineering:AppProd
Allow group AppOps to use volumes in compartment Engineering:AppProd
Allow group AppOps to inspect vcns in compartment SharedServices:CoreNetwork
Allow group AppDevs to manage instances in compartment Engineering:Sandbox where all {request.region='us-ashburn-1', request.permission!='INSTANCE_DELETE'}
```

Apply and inspect policies from an authorized home-region CLI session with `oci iam policy`:

```bash
# Create the scoped policy attached to the Engineering compartment
oci iam policy create \
  --compartment-id "$ENGINEERING_COMPARTMENT_OCID" \
  --name "AppOps-AppProd-Policy" \
  --description "Least-privilege compute and volume access for AppOps" \
  --statements '[
    "Allow group AppOps to read instances in compartment AppProd",
    "Allow group AppOps to use volumes in compartment AppProd"
  ]'

# Inspect active policies in the compartment
oci iam policy list --compartment-id "$ENGINEERING_COMPARTMENT_OCID" --output table
```

Notice that when the policy is attached directly to `Engineering`, the statement uses `in compartment AppProd` (or `Engineering:AppProd`), which is valid because `AppProd` is a child of `Engineering`. If a user still fails an API call after you create a policy, check four items in order: the user's group membership and identity domain prefix, the exact compartment hierarchy path, whether a dependent resource (such as a subnet or KMS key) sits in a separate compartment without its own policy grant, and whether a `where` condition rejected the request.

:::warning Troubleshooting policy failures and over-broad grants
- **Missing cross-compartment grants**: Granting `manage instance-family in compartment AppProd` does not let a user launch an instance into a subnet in `CoreNetwork`. Add `use virtual-network-family in compartment CoreNetwork` (or on `SharedServices`).
- **Stale mental model from AWS IAM**: Expecting an explicit `Deny` rule to override `Allow group AllStaff to manage all-resources in compartment Sandbox` will fail because OCI IAM has no `Deny` syntax. Always split groups or remove the broad `Allow` statement.
- **Wrong attachment compartment**: Attaching a policy with `in compartment AppProd` to `AppStage` fails validation because `AppProd` is a sibling, not a child, of `AppStage`.
:::

:::exam-lens Exam focus: OCI IAM policy evaluation (oci-4.1)
Expect scenario questions on: (1) **additive evaluation with no Deny statement**; (2) the cumulative verb order **`inspect` < `read` < `use` < `manage`**; (3) matching an **attachment compartment** to the `in compartment` target (equal or ancestor); (4) **downward inheritance** across nested compartments; and (5) granting permissions on both Compute and Network compartments when launching an instance into a shared VCN subnet.
:::
