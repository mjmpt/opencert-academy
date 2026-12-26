---
id: gdp-l-024
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-4.2
lang: en
title: Automate lifecycle transitions and archival retention
summary: Use lifecycle rules to transition or remove objects when documented conditions are met.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/storage/docs/lifecycle
  title: Object Lifecycle Management
  checked: '2026-12-13'
  expect:
  - configuration contains a set of rules which apply to current and future objects
- url: https://docs.cloud.google.com/storage/docs/managing-lifecycles
  title: Manage object lifecycles
  checked: '2026-12-13'
  expect:
  - Applying a configuration file replaces any existing lifecycle rules
- url: https://docs.cloud.google.com/storage/docs/storage-classes
  title: Storage classes
  checked: '2026-12-13'
  expect:
  - Storage class set for an object affects the object's availability and pricing model
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional news service keeps raw ingest files for 400 days, publishes cleaned extracts for analysts, and must preserve a subset of signed records for seven years. A storage review finds that one broad age-based rule would move every object, including records still queried by auditors. The administrator needs scoped rules and a safe deployment process.
:::

## What you need to know

:::predict A bucket policy deployment proposes one new transition rule, but the reviewed live configuration also has two delete rules and a retention-related rule; which check should block an apply until the change is ready?
Retrieve and compare the complete current lifecycle configuration, then merge and review every intended rule before applying it. A lifecycle configuration update replaces the existing rule set, so submitting only the new transition can remove other controls.
:::

### Lifecycle rules are bucket policies
Object Lifecycle Management runs actions on objects that satisfy configured conditions. A rule contains one action and one or more conditions. An object must match every condition in that rule. Multiple rules can describe alternate cohorts, and when rules overlap, Google documents precedence behavior. Delete takes precedence over a SetStorageClass action. This makes rule review important: overlapping criteria can cause a different result than an operator expects.

Lifecycle actions include deleting an object, changing its storage class, and aborting incomplete multipart uploads. Conditions include object age, creation date, custom time, live status, storage class, prefix or suffix, size, and noncurrent version details. Age is measured from object creation, which is tied to completed upload for ordinary objects. If the rule is intended to track a business date such as invoice close, age may not represent that date. A custom time condition can express a business-defined date when the producer sets the metadata correctly.

Rules apply to current and future objects in a bucket. They do not operate as a one-time migration command. Lifecycle changes can take up to 24 hours to take effect, and actions are asynchronous. A large bucket can take substantially longer to process all eligible objects. This matters when tightening a deletion rule: a previously active configuration can continue to act during propagation. Plan a change window with the old and new criteria in view.

Lifecycle is not a full records-management system. It can automate object actions, but a team still needs approved retention periods, legal hold decisions, recovery controls, and an audit trail. The policy owner should define which prefix or labels identify each record class, what date starts retention, and whether a delete action is authorized. Keep rules narrow enough that one bucket can contain distinct cohorts safely, or separate buckets when ownership and control requirements differ.

### Preserve and replace configuration deliberately
Applying a lifecycle configuration file replaces the bucket's existing lifecycle rules. A deployment that contains only the new transition can silently remove old delete or retention-related rules. Before editing, retrieve the current complete configuration, save it with the infrastructure change, merge the intended changes, and compare the final policy in review. Restrict permission to update bucket configuration and record the approver.

When a lifecycle action deletes a live object, soft delete behavior may retain it for a configured duration, but operators should not treat that as a substitute for an approved backup. The policy must be checked alongside soft-delete settings, object versioning, retention policies, and downstream restore procedures. A recovery exercise should prove the required data can be found and restored within the organization's target.

## How it works in practice

The news service establishes three cohorts. Raw files can transition to Coldline after the active processing period and be deleted after the approved 400-day retention. Analyst extracts remain Standard while dashboards query them, then move to Nearline under a separate prefix rule. Signed records are copied into a controlled records bucket with a seven-year retention process owned by legal operations. The team does not infer a seven-year period from Archive storage; class and retention are distinct settings.

A sample rule can express an age-based transition and a prefix cohort. The exact deployed file must include every current rule and use the accepted bucket lifecycle schema.

```json
{
  "rule": [
    {
      "action": {"type": "SetStorageClass", "storageClass": "COLDLINE"},
      "condition": {"age": 45, "matchesPrefix": ["raw/"]}
    }
  ]
}
```

The administrator first exports the current lifecycle configuration, merges this proposed rule, and reviews whether another rule overlaps the `raw/` prefix. They confirm that 45 days exceeds the active processing period, that the target class meets read needs, and that no minimum-duration exposure creates an unexpected charge. They stage the file and apply it with `gcloud storage buckets update gs://BUCKET --lifecycle-file=FILE`. The command acts on the entire supplied configuration; it is not an append operation.

After the update, the team checks the resulting configuration and uses object metadata and Cloud Monitoring metrics to observe outcomes. Usage logs can help identify lifecycle actions. A sample is tested by placing representative objects with known creation dates and prefixes in a nonproduction bucket. Test data should include a recent object, an eligible object, a nonmatching prefix, and an object that matches two rules. The owner verifies the expected action, then records the deployed version and next review date.

A rule change that postpones deletion needs special care because the prior configuration can remain active during propagation. The administrator should avoid making a safety-critical retention correction at the last moment. When immediate large-scale deletion is required, the lifecycle system may be too asynchronous for the operational deadline. Use the documented batch approach and a separate approval path where appropriate.

### Compare policy mechanisms

| Need | Lifecycle management | Separate control to review |
| --- | --- | --- |
| Move objects to colder class | SetStorageClass action | Access logs and minimum duration economics |
| Remove temporary files | Delete action with scoped condition | Approved retention and recovery behavior |
| Retain prior object generations | Conditions for noncurrent versions | Object versioning and restore test |
| Preserve signed records | May automate class or expiry action | Retention policy, legal review, immutable backup |

The lifecycle policy should make routine operations predictable. It should not be the only safeguard for high-value records.

:::warning Common pitfalls
- Using age when the business clock starts at invoice close or publication can expire records too early. Set and validate the metadata that reflects the required date.
- Assuming multiple conditions are alternatives is incorrect. All conditions within one rule must match.
- Adding a lifecycle file as if it were a patch can delete previous rules. Retrieve and merge the complete configuration.
- Overlapping a Delete rule with a class transition can result in deletion taking precedence. Simulate representative objects against every rule.
- Expecting changes to take effect instantly ignores propagation and asynchronous processing. Schedule changes early and monitor their results.
- Storing a seven-year record in Archive alone does not enforce seven-year retention. Use the records control that actually prevents premature deletion.
:::

:::exam-lens Exam focus
- Identify the action and all conditions that govern an object.
- Distinguish object age from business-defined custom time.
- Predict outcomes when rules overlap, including delete precedence.
- Know that a lifecycle configuration file replaces existing rules and changes are not immediate.
- Separate cost optimization from retention, legal hold, and backup requirements.
:::

## Summary

- Lifecycle rules automate object actions from conditions attached to a bucket.
- Every condition in one rule must match, while alternate rules can define separate cohorts.
- Configuration updates replace the prior rule set and may take up to 24 hours to take effect.
- Use scoped prefixes and a tested configuration review to reduce unintended actions.
- Storage transitions and deletion are operational tools, not complete records governance.
- Monitor outcomes and preserve an independent recovery path for important data.
