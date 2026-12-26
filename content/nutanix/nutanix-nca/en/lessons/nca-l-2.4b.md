---
id: nca-l-2.4b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-2.4]
lang: en
title: "Reconcile license scope during expansion and retirement"
summary: "Track cluster-level entitlements through growth and decommissioning, then verify the product and management scope."
scenario: "An organization adds nodes to production and retires a remote cluster. The administrator must confirm entitlement coverage, avoid releasing a license too early, and record the final state."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure (NCI)"
    checked: 2026-12-18
    expect: ["NCI editions are determined at the cluster level", "All SKUs deliver term licenses", "Licenses must be renewed for continued access to software and support"]
  - url: https://www.nutanix.com/go/customer-checklist
    title: "Nutanix Customer Checklist"
    checked: 2026-12-18
    expect: ["To license an Acropolis cluster", "To license Prism Central add-ons"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An organization adds capacity to its production cluster while retiring a smaller remote cluster. The change ticket asks the administrator to confirm that the expanded cluster has the correct entitlement and to release the license from the retired environment. Prism Central add-ons are also in use. The operator must keep cluster and management scope separate and avoid releasing an entitlement before the old environment is ready to retire.
:::

## What you need to know

### License review follows the deployed product and scope

Identify the product, edition, deployment model, cluster, and management components before changing licensing. Nutanix documents that NCI editions are determined at the cluster level. A central management view may include several clusters, but the license assignment for one cluster should be reviewed in its own context. Do not infer the entitlement from an aggregate inventory count.

Term licenses also have a validity period. Nutanix states that licenses must be renewed for continued access to software and support. Check the term and applicable renewal status when planning an expansion or retirement. A future renewal date does not mean the license is assigned to the correct cluster, and a valid assignment does not remove the need to plan renewal.

### Expansion changes the inventory to reconcile

Before adding capacity, record the target cluster, current edition, node count, assigned entitlement, and expected post-change configuration. Confirm the product and scope required by the design with the contract or support portal records. If the expansion changes capacity or product usage, determine whether additional entitlement or a different tier is required. Do not treat hardware compatibility as proof of license coverage.

Apply the entitlement through the documented licensing workflow for the relevant product. Nutanix customer guidance describes licensing an Acropolis cluster from Prism Element and licensing Prism Central through its own settings. These are separate scopes. Confirm the management target before entering or applying a license. If the console presents a warning or mismatch, record the message and resolve it through the vendor guidance rather than experimenting on a different cluster.

### Retirement has a safe order

Decommissioning can involve data migration, workload shutdown, cluster removal, license reclamation, and infrastructure disposal. Confirm that the service owners have accepted workload migration and that required data and recovery records are retained. The license should be released only when the old cluster no longer needs it and the vendor's current procedure says it is safe to do so.

Do not remove licensing as a shortcut to shut down a cluster. First verify cluster identity, workload status, replication or recovery dependencies, and support case needs. Document the approved retirement plan and the person who authorizes it. After reclaiming the entitlement, verify that it appears available for reassignment or is otherwise reflected correctly in the support portal or target console.

### Keep infrastructure and management licensing distinct

An NCI cluster license and Prism Central add-on entitlement may apply to different objects. Review each product separately. Confirm which features are included in the cluster edition and which require an add-on or separate entitlement. Product pages and contracts can change, so use current vendor documentation and the organization's procurement record for a real deployment.

Reconciliation should produce a traceable mapping from entitlement to target. Record the product, edition, term, cluster or management plane, assignment date, and evidence of the resulting state. When several clusters are involved, use their unique identifiers. Avoid writing license keys or sensitive activation data into content, tickets accessible to broad audiences, or unsecured notes.

| Change stage | License checks | Operational evidence |
|---|---|---|
| Before expansion | Product, edition, target cluster, term, expected capacity | Contract or portal record and current cluster assignment |
| After expansion | Correct cluster and feature scope | Console result, node inventory, any mismatch warning |
| Before retirement | Workload migration, data retention, dependencies, approval | Owner acceptance and retirement checklist |
| License reclamation | Correct old target and vendor supported release step | Reclamation result and entitlement availability |
| Final reconciliation | New and retired targets, terms, add-ons | Updated mapping and renewal owner |

## How it works in practice

For the production expansion and remote cluster retirement, keep separate records and use a controlled order.

1. Capture the production and remote cluster identifiers, current editions, term status, and assigned license scope.
2. Compare the production cluster's planned node and feature changes with contract and vendor entitlement records.
3. If coverage is unclear, resolve it with procurement or vendor support before applying the license or expanding capacity.
4. Apply or verify the production entitlement through the documented cluster licensing workflow. Confirm the result on that target.
5. Before retiring the remote cluster, verify that workloads, data, protection relationships, and support needs are addressed.
6. Follow the vendor's current license reclamation procedure for the retiring target. Capture the task or confirmation.
7. Verify the entitlement state for both the production and retired environments, including any Prism Central add-on scope.

Suppose Prism Central shows the production and remote clusters in one inventory. Do not assume one visible license status covers both. Identify the cluster-level assignment for each and compare it with the intended edition. If the production change needs an additional feature, confirm the applicable entitlement and licensing path before relying on that feature.

Suppose the remote cluster is powered down but still has a recovery relationship or retained workloads. Do not release its license solely because no users currently connect to it. Confirm the service owner has approved the retirement, the data has been retained as required, and no recovery task still depends on the cluster. If those checks are incomplete, keep the cluster and license state unchanged while the retirement plan is resolved.

If the license application reports an error, preserve the exact cluster target, product, message, and time. Check whether the attempted change applied partially before retrying. Do not try the same key on a different cluster to see whether it works. Use the documented support route when the portal and console disagree or when entitlement ownership is unclear.

At closure, keep a simple before and after mapping. It should show which entitlement covers the expanded production cluster, which entitlement was reclaimed from the retired cluster, whether add-ons remain in use, and who owns renewal. This is useful for audit, procurement, and the next capacity change.

If the organization has more than one contract or renewal date, keep each entitlement tied to its source record. A spreadsheet row labeled only “Nutanix license” cannot show whether it covers NCI, a cluster add-on, or a particular term. Reference the procurement record or portal object without copying sensitive activation data. Ask the contract owner to confirm ambiguous assignments. This prevents a license cleanup from removing coverage that another active cluster still depends on.

:::predict A consolidated inventory shows an available entitlement after the remote cluster was powered off, but its recovery relationship remains active and the production cluster’s license view shows a capacity warning; which evidence determines the safe next steps?
Resolve production cluster coverage in the cluster licensing scope, and keep the remote entitlement assigned until recovery dependencies and retirement approval are confirmed. Powered off does not mean decommissioned.
:::

:::warning Common pitfalls
- **Using a multi-cluster total as proof of cluster-level coverage.** Check each cluster's assignment and edition.
- **Confusing Prism Central add-ons with cluster licensing.** Verify the scope of each product separately.
- **Releasing a license before services and recovery dependencies are retired.** Complete the decommissioning checks first.
- **Assuming hardware expansion proves entitlement coverage.** Compare design and contract records.
- **Retrying a license operation after an unclear result.** Preserve evidence and confirm partial state before retrying.
:::

:::exam-lens Exam focus
- Identify license product, edition, term, and target scope.
- Distinguish cluster licensing from Prism Central add-on scope.
- Sequence license review and reclamation with expansion and decommissioning.
- Verify the final assignment and retain a supportable record.
:::

## Summary

- NCI edition scope is checked at the cluster level.
- Term validity and correct target assignment are separate checks.
- Confirm coverage before expansion and complete service retirement before reclaiming a license.
- Treat Prism Central add-ons as a distinct scope when required.
- Record the final mapping, evidence, and renewal owner.
