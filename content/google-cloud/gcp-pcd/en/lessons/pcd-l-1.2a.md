---
id: pcd-l-1.2a
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.2]
lang: en
title: "Apply retention and organization controls to application data"
summary: "Choose lifecycle, retention, and organization policy controls that preserve required records without retaining every object forever."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management"
    checked: 2026-12-19
    expect: ["Object Lifecycle Management", "lifecycle rule"]
  - url: https://cloud.google.com/storage/docs/bucket-lock
    title: "Bucket Lock"
    checked: 2026-12-19
    expect: ["retention policy", "Bucket Lock"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A mortgage processing team stores uploaded applications and generated decision reports in Cloud Storage. Auditors require finalized records to remain unchanged for a defined period, while temporary upload fragments should be removed quickly. Developers currently delete old objects with a broad scheduled script. The security lead replaces that script with explicit lifecycle and retention controls and checks that the policy matches legal and operational requirements.
:::

## What you need to know

### Retention rules and deletion rules solve different problems

Retention defines how long data must remain available or protected from deletion. A lifecycle rule automates object actions based on attributes such as age, storage class, or version state. A retention policy can prevent objects from being deleted or replaced before a specified period expires. The controls can be used together, but a lifecycle action cannot override a retention lock that still applies.

Start with a data inventory. Identify the record owner, legal or business retention requirement, minimum retention period, maximum retention period, and whether a record can be deleted earlier after a legal hold is released. Distinguish source records from derived copies, temporary files, backups, and analytics extracts. A policy applied to the wrong bucket can either delete required records or retain unnecessary copies.

For Cloud Storage, lifecycle management applies rules to objects in a bucket. Conditions determine which objects qualify, and actions define what happens. A rule can, for example, transition an object to a lower-cost storage class or delete an object after a defined age. Check that the selected conditions match the data lifecycle. Age is measured from object creation, which may not represent the date the underlying record became final.

### Retention policies create an intentional deletion barrier

A bucket retention policy requires objects to be retained for at least the configured period. Bucket Lock can lock a bucket retention policy so it cannot be reduced or removed. Locking is consequential. Verify the period, scope, project, bucket, and approval before applying it. A mistake can make objects unavailable for deletion for longer than intended.

Retention is not a substitute for access control, backups, or legal hold workflows. It does not decide who may read an object. IAM and uniform bucket-level access govern access. Versioning and replication have separate behavior. A retained object can still be exposed to an overly broad principal, so data protection and confidentiality controls remain necessary.

### Organization policies constrain resource configuration

Organization Policy Service lets an organization define constraints for resource configuration across a hierarchy. Policies can be inherited through folders and projects, with more specific policy configuration where allowed by the constraint. They help enforce boundaries such as permitted locations or resource settings. They do not replace IAM. A policy that limits where a bucket can be created does not decide which user can read its objects.

Review policy inheritance and exceptions before moving or creating resources. An application project may inherit a constraint from a folder, and the project team may not have permission to change it. Test the deployment in a nonproduction project or run a policy validation where supported. Document the approved exception and its owner rather than creating a separate, untracked production resource.

| Control | Main purpose | Example question |
|---|---|---|
| Lifecycle rule | Automate object transition or deletion | When should temporary objects age out? |
| Retention policy | Prevent deletion before a period expires | How long must a finalized record remain? |
| Bucket Lock | Make a retention policy immutable | Has the policy been approved and tested? |
| IAM | Grant read or write access | Which workload identity can access records? |
| Organization policy | Restrict resource configuration | Which locations or settings are permitted? |

## How it works in practice

The data owner maps each object prefix to a record class and lifecycle. The security reviewer checks applicable regulatory requirements and the deletion process. The team first tests rules on a staging bucket with representative object names and creation dates. It confirms that lifecycle transitions and deletions select only the intended classes. It verifies retention behavior before locking a policy.

```json
{
  "rule": [
    {
      "action": { "type": "Delete" },
      "condition": {
        "age": 45,
        "matchesPrefix": ["temporary-upload/"]
      }
    }
  ]
}
```

This example shows a possible lifecycle rule shape. The age and prefix are illustrative and must match the organization's retention schedule. Before applying it, the team checks whether objects have holds or retention policies that prevent deletion. It also checks whether the prefix is reused for finalized records.

For finalized records, the team configures a retention period only after confirming the legal requirement and bucket scope. A second reviewer checks the target bucket and setting before a lock operation. The application service account receives only the object permissions required to upload or retrieve its own records. A separate lifecycle operator owns policy changes and audit review.

An audit query or inventory process reports object counts, oldest and newest object dates, retention status, and access policy. The team reviews exceptions on a schedule. When a retention requirement changes, it updates the documented policy first, then evaluates whether the existing bucket configuration can be changed. It does not try to shorten a locked retention period through a lifecycle rule.

Retention rules should be tested against object generations and lifecycle transitions. A noncurrent generation may have a different retention need from the current version. A lifecycle transition to a colder storage class can change retrieval cost and time, while a delete action can have legal consequences. The records owner should sign off on the rule, and the platform owner should inspect the simulated object set before applying it broadly.

An organization may need to preserve data for a legal hold that is longer than its ordinary schedule. Keep the legal hold process separate from routine lifecycle automation. Confirm how a hold interacts with bucket retention policy and object deletion. A staff member should not be able to remove a hold as part of normal application operation. Record who can change the retention configuration and alert on policy changes.

:::warning Common pitfalls
- **Treating a lifecycle delete rule as a retention policy.** Lifecycle automates actions; retention can prevent early deletion.
- **Applying retention to a bucket without inventory.** Separate temporary, finalized, and derived data.
- **Locking a retention period before review.** Confirm scope and duration because the operation is difficult to reverse.
- **Assuming retention means confidentiality.** Continue to restrict access with IAM.
- **Using age when record finalization date matters.** Verify that object creation time represents the policy trigger.
- **Confusing Organization Policy with IAM.** One constrains configurations; the other grants principals access.
:::

:::exam-lens Exam focus
- Match lifecycle rules to transition and deletion requirements.
- Explain when retention policies and Bucket Lock are appropriate.
- Identify the effect of inherited organization constraints.
- Distinguish retention, IAM access, and organization policy controls.
- Test policy scope against object classes before enforcing it.
:::

:::predict The incident ticket reports: A records team finds that a lifecycle rule deleted draft exports as intended, but a finalized record was also removed before its retention date. The bucket contains both object classes under the same prefix. Which evidence-led interpretation and next administrative action best separates the competing causes while limiting operational risk?
The shared prefix may have put finalized records inside the draft rule scope, while object age may also differ from the retention trigger. Inventory names, versions, timestamps, holds, and classifications, pause broad cleanup through the approved path, and have the records owner confirm scope and retention before changing the rule.
:::

## Case evidence and resolution

Lifecycle actions and retention controls answer different questions. Lifecycle can transition or delete objects according to configured conditions. A retention policy prevents deletion before its period expires, while holds can preserve selected objects. The team inventories object names, creation times, versions, holds, and business classification, then checks the exact bucket scope and rule conditions. A prefix that once meant temporary may have been reused for finalized records.

The team considers whether the rule age is wrong or whether object placement is wrong. It compares creation timestamps and the record finalization date rather than assuming age represents the legal trigger. It pauses broad cleanup through the approved change path, preserves remaining records, and has the records owner confirm the schedule. A retention period is applied only after scope and duration review; Bucket Lock is treated as a consequential control requiring approval. Organization Policy can constrain allowed configurations but does not itself grant users access. Resolution therefore combines correctly scoped lifecycle behavior, retention design, IAM, and an auditable exception process.

## Summary

- Retention requirements begin with data classification and ownership.
- Lifecycle rules automate object actions, while retention policies block premature deletion.
- Bucket Lock should follow review of the exact bucket and period.
- IAM controls who can access objects; retention does not.
- Organization policies constrain resources across the hierarchy and do not replace IAM.
