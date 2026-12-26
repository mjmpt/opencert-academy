---
id: gdp-l-026
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-4.3
lang: en
title: Choose replication and data locations for resilience
summary: Balance location, replication behavior, and recovery objectives for a resilient data design.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/storage/docs/locations
  title: Bucket locations
  checked: '2026-12-13'
  expect:
  - The location type determines how your data is replicated and priced
- url: https://docs.cloud.google.com/storage/docs/availability-durability
  title: Data availability and durability
  checked: '2026-12-13'
  expect:
  - Object writes to a bucket are only confirmed as successful after data has been redundantly stored
- url: https://docs.cloud.google.com/backup-disaster-recovery/docs/concepts/backup-dr
  title: Backup and DR overview
  checked: '2026-12-13'
  expect:
  - Backup vault enforces write once, read many (WORM) immutability and indelibility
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
A public transit analytics team serves dashboards from a regional data pipeline. A continuity review requires the object data to remain available after a regional outage, while a second dataset must stay in a specific jurisdiction. The team has confused multiple regions with a backup copy and needs to choose location and replication behavior that fits each requirement.
:::

## What you need to know

:::predict A transit dashboard must remain available after a regional outage, but a separate dataset is contractually restricted to one jurisdiction; why is a single multi-region bucket not enough evidence for both requirements?
The dashboard's availability requirement and the restricted dataset's location requirement are distinct constraints. Select and verify a suitable location for each dataset, then assess application dependencies and the applicable residency boundary rather than treating broad geographic replication as proof of jurisdictional compliance.
:::

### Location controls redundancy and placement
Cloud Storage bucket location determines where object data is stored and how the service replicates it. A region places data in one selected region and provides redundancy across availability zones within that region. A dual-region stores data redundantly across two selected regions. A multi-region stores data across a broader geographic area within its boundary. These choices affect availability, data residency, latency, and pricing. Choose the location when creating the bucket and verify it against the organization's data-location policy.

Regional redundancy handles a zone failure, but it is not cross-region protection. Dual-region and multi-region locations provide cross-region redundancy. Cloud Storage routes requests and can continue serving data following a regional outage when the data has replicated. Cross-region replication is asynchronous, so recent writes may not yet be present in another region when an outage occurs. Default replication has published targets, while turbo replication is an optional faster option for dual-region buckets. Do not describe asynchronous replication as zero data loss.

An RPO expresses tolerated data loss, while an RTO expresses tolerated service restoration delay. A dual-region or multi-region Cloud Storage bucket is designed for automated serving during a regional outage, but the stated data availability behavior does not eliminate every dependency in an application. Compute, identity, network, and downstream services must also be available. A full disaster recovery plan includes workload failover, communications, access, and recovery tests.

### Replication is not backup
Default geographic redundancy inside a location protects availability if infrastructure becomes unavailable. Cross-bucket replication creates an additional independent bucket with its own location, encryption, access, storage class, and retention settings. It asynchronously copies new and updated live objects. It does not automatically copy source deletions, lifecycle rules, existing objects at job creation, or noncurrent object versions. Existing data may need a separate one-time transfer. These details matter when the goal is a recoverable historical copy rather than a second serving location.

A second bucket can support a jurisdictional copy, separate ownership, or a development and production boundary. It also creates extra operational responsibilities. Operators must align destination access, retention, lifecycle configuration, encryption, and monitoring. Because replication delay depends on locations and workload characteristics, cross-bucket replication does not provide a fixed RPO. Use a documented recovery process and verify lag if the business has a strict loss window.

### Apply residency and recovery constraints together
A jurisdiction rule may prohibit placing data outside a specified boundary. A broad multi-region can be unsuitable if the required boundary is narrower than its supported region set. A dual-region can provide precise control over a pair of regions when both satisfy policy. A regional bucket may be appropriate when residency dominates, but it does not provide region-level redundancy. The correct decision balances compliance, availability, access latency, and cost with the service owner.

## How it works in practice

For the transit dashboards, the team stores derived, regenerable aggregates in a regional bucket close to its compute because a regional outage can be handled by recomputing them. Raw daily feed files needed by dashboards during a region outage go into a dual-region whose two regions satisfy data policy. A legal dataset that must remain in a defined jurisdiction uses a location explicitly allowed by the legal review, with a second bucket only if that copy also meets the same policy.

The operator records a location decision before creating the bucket:

```text
Dataset: validated transit event files
Availability target: continue reads after one regional outage
Residency boundary: approved two-region pairing
Recovery point: accept asynchronous replication window only if business owner approves
Recovery test: read sample object from the surviving location path
```

This decision record makes the tradeoff explicit. The team creates the bucket in the selected location, validates its metadata, and tests access from the workload's identity. For tighter RPO needs on a supported dual-region, it evaluates turbo replication and its documented scope. It does not assume that choosing a multi-region means every application component is also replicated.

For an independent second bucket, the platform owner configures cross-bucket replication and separately reproduces required controls. They first perform a one-time transfer for existing objects, then verify the event-driven replication of new writes. They test what happens when a source object is deleted and confirm that the destination copy remains according to the policy. They set an appropriate lifecycle policy on the destination because source lifecycle configuration is not copied. They also verify that noncurrent versions required for recovery were explicitly transferred.

During a disaster exercise, the team checks that the destination data is readable, credentials are available, application configuration points to the chosen recovery location, and the dataset is within the accepted recovery point. It records missing objects and time to restore service. If a location choice changes, the team plans a controlled data migration; it does not treat the bucket location as a casual runtime setting. A location decision is an architectural commitment with data movement and validation work.

### Compare location and copy patterns

| Pattern | Redundancy behavior | Useful when | Important limit |
| --- | --- | --- | --- |
| Regional bucket | Across zones in one region | Local access and regional processing | Does not by itself protect against a region outage |
| Dual-region bucket | Across two selected regions | Cross-region availability with controlled pairing | Replication across regions is asynchronous |
| Multi-region bucket | Across locations within a broad area | Broad availability within a data boundary | Specific storage regions are chosen by Google within that boundary |
| Cross-bucket replication | Independent destination bucket | Separate ownership, location, or controls | Async, no fixed RPO, source deletions and lifecycle rules are not copied |

The word “replica” does not guarantee backup semantics. Confirm behavior for deletes, versions, access, and retention.

:::warning Common pitfalls
- Assuming a regional bucket survives a full regional outage overstates its redundancy. Use a location with cross-region redundancy when the requirement demands it.
- Treating a dual-region as synchronous write replication ignores asynchronous behavior. Include the replication window in RPO decisions.
- Assuming a second bucket automatically contains old data misses the initial transfer requirement. Seed existing objects and validate the inventory.
- Expecting destination deletion to mirror source deletion is incorrect for cross-bucket replication. Test deletion behavior and plan destination cleanup deliberately.
- Believing bucket location alone enforces every residency control skips organizational and service-specific constraints. Confirm the exact approved boundary.
- Counting replicated corrupted data as backup confuses availability with recovery. Preserve independent points and test restoration.
:::

:::exam-lens Exam focus
- Select regional, dual-region, or multi-region placement from availability, location, and cost requirements.
- Distinguish zone redundancy from regional redundancy.
- Recognize asynchronous cross-region replication and evaluate RPO needs.
- Identify cross-bucket replication gaps for existing objects, deletes, versions, and lifecycle policies.
- Treat replication and backup as complementary controls tied to different failure modes.
:::

## Summary

- Bucket location controls geographic placement and replication behavior.
- Regional buckets provide zone redundancy; dual-region and multi-region choices provide cross-region redundancy.
- Cross-region replication is asynchronous, so strict RPO needs require explicit evaluation.
- Cross-bucket replication maintains independent buckets but does not mirror all source state.
- Residency, availability, latency, and cost must be decided together.
- Test the data and the application recovery path, not only the storage configuration.
