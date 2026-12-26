---
id: nca-l-2.4
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-2.4]
lang: en
title: "Review, apply, and reclaim Nutanix licenses"
summary: "Check the licensed product and cluster scope, apply the appropriate license, and reclaim licenses before a cluster is decommissioned."
scenario: "An infrastructure team is adding capacity to one cluster and decommissioning another. The administrator must confirm license coverage and tier, apply licenses to the correct management scope, and return unused licenses before destroying the old cluster."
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
A company is adding nodes to its production cluster and retiring a smaller cluster at a remote office. The change ticket asks the administrator to confirm the new capacity is covered by the right license and to return unused licenses from the cluster being removed. The team also has Prism Central add-ons. Applying every license in one place without checking scope could leave a product unlicensed or create a mismatch between the cluster and its entitlement.
:::

## What you need to know

### Identify product, edition, and deployment scope

Before changing a license, identify the Nutanix product, edition, cluster, and deployment model involved. NCI editions are determined at the cluster level. Nutanix documents that term licenses are renewed for continued access to software and support. This means the operator must check both which entitlement applies and whether its term remains valid.

Do not assume that a license with a familiar label applies to every Nutanix feature. NCI, NCM, NUS, add-ons, and legacy AOS licenses have different scopes and rules. A license may cover a product tier, a cluster, a quantity of cores or usable storage, or a feature add-on. Confirm the current license details in the Nutanix console and the current product options documentation. If the deployment model or product portfolio is unclear, stop and confirm with the license owner before applying an entitlement.

### Match the management location to the license type

Nutanix's customer checklist distinguishes licensing for an Acropolis cluster and licensing for Prism Central add-ons. The checklist directs operators to the Prism Element licensing area for an Acropolis cluster and the Prism Central licensing area for Prism Central add-ons. This distinction matters because a product capability can be managed at a different scope from the underlying cluster license.

Before applying a license, confirm the console is connected to the intended cluster or Prism Central instance. Check that the selected license matches the product and tier in the change request. Review the current status, term, and any available quantity or capacity indicators. Apply the license through the documented workflow, then verify the resulting status in the same management scope.

### Rebalance after a cluster change

Adding or removing nodes changes the licensed capacity requirement. Moving nodes between clusters can also require the license allocation to be reviewed. Nutanix's current licensing guidance describes returning unused licenses to inventory after nodes are removed and reclaiming licenses when a cluster is being destroyed. The operator should compare the post-change cluster capacity with its assigned entitlement and resolve any mismatch.

Do not wait until a cluster is destroyed to ask how licenses will be recovered. The approved sequence should include removing or rebalancing licenses while the cluster is still available for management, then completing the decommissioning tasks. Keep the license owner involved, especially when the change includes multiple clusters or product add-ons.

### Apply and verify carefully

License operations can enable software, add features, or affect compliance reporting. Treat them as controlled administrative changes. Record the current license status and intended post-change state. Use the supported interface for the product. After applying or reclaiming a license, confirm the displayed product, tier, status, capacity, and expiration or renewal information.

If the status is unexpected, do not repeat the operation blindly. Check that you selected the right instance, that the entitlement is for the appropriate product and deployment, and that the source has available capacity. Capture the alert or status message and consult the current License Manager Guide or support process. A successful upload or click does not prove that the correct license was assigned.

License compliance is also separate from operational readiness. A licensed feature may still require configuration, prerequisites, or a trial enablement step. Conversely, do not infer that a capability is licensed because its menu appears in the UI. Verify the entitlement and the feature state before relying on it in production.

| Licensing task | Scope to verify | Evidence after the task |
|---|---|---|
| Review cluster entitlement | Product, cluster, edition, capacity, and term | Correct product and tier show an active status for the cluster |
| License an Acropolis cluster | Prism Element for the intended cluster, using the documented workflow | Cluster license status and capacity match the change record |
| License a Prism Central add-on | Prism Central instance and the named add-on | Add-on status is visible in the correct Prism Central scope |
| Add nodes or move nodes | Cluster capacity and assigned entitlement after the change | No unresolved license alert or capacity mismatch remains |
| Decommission a cluster | Return or reclaim applicable licenses before destruction | Unused entitlement is back in inventory and decommission record is complete |

## How it works in practice

The remote office cluster will be removed after its VMs move to production. One change request covers adding two nodes to production and retiring the old cluster.

1. List the product licenses and add-ons assigned to both clusters. Record their product, edition, capacity, and term.
2. Confirm the production cluster's post-expansion capacity and identify the entitlement needed for the new configuration.
3. Use the documented Prism licensing workflow for the cluster or Prism Central add-on that is being changed. Confirm the target management scope before applying anything.
4. Verify the production cluster's license status after the capacity change. Resolve any mismatch before closing that task.
5. Before destroying the remote cluster, reclaim its applicable licenses and return them to the license inventory.
6. Confirm the license inventory reflects the returned entitlement and keep the evidence with the decommission record.
7. Complete the cluster removal only after the license and workload owners confirm their respective tasks.

This sequencing avoids losing access to a cluster's management interface before its licenses are returned. It also keeps product entitlement work linked to the infrastructure change that caused it.

:::predict The production cluster expansion is covered by a license record with the right product name, but the console shows that record under a Prism Central add-on while the old cluster is still serving recovery workloads; what should the administrator do?
Verify cluster-level entitlement for the expanded cluster in its correct management scope, and defer reclaiming the old cluster’s license until service owners confirm retirement dependencies are complete.
:::

```oca-lab
{
  "id": "nca-24-expansion-and-cluster-retirement-branch",
  "title": "Reconcile entitlement before expansion and retirement",
  "type": "branch",
  "start": "scope-check",
  "nodes": {
    "scope-check": {
      "prompt": "The production cluster is adding nodes. The only matching product record appears in the Prism Central add-on view, while the request is for cluster coverage. Which action resolves the scope evidence?",
      "choices": [
        {
          "label": "Apply the visible record to the cluster because its product name matches.",
          "verdict": "avoid",
          "outcome": "The assignment would be made from a scope that the evidence identifies as an add-on view.",
          "explain": "A product name match does not establish that an entitlement is valid for this cluster. Verify product and management scope before applying it."
        },
        {
          "label": "Check the cluster entitlement in the documented cluster licensing workflow and confirm the add-on separately in Prism Central.",
          "verdict": "best",
          "outcome": "Cluster coverage and add-on status are reconciled as separate licensing facts.",
          "explain": "The ticket asks for cluster coverage, and the record is explicitly shown in an add-on view. The supported scope for each item must be verified independently.",
          "next": "retirement-order"
        }
      ]
    },
    "retirement-order": {
      "prompt": "The remote cluster is planned for retirement, but its recovery workload has not yet been accepted by the service owner. When should its applicable license be reclaimed?",
      "choices": [
        {
          "label": "After workload and recovery dependencies are accepted as complete, and before the cluster is destroyed, follow the current reclamation procedure and verify inventory.",
          "verdict": "best",
          "outcome": "The entitlement is reclaimed while the cluster is still manageable and after service dependencies are cleared.",
          "explain": "The unresolved owner acceptance is evidence that retirement is not ready. Reclamation belongs after dependency clearance and before destroying the management target."
        },
        {
          "label": "Reclaim it now because the decommission ticket has been approved.",
          "verdict": "avoid",
          "outcome": "The recovery workload still has an unresolved owner handoff.",
          "explain": "Approval of a plan does not demonstrate completion of each retirement dependency. Keep the existing assignment until the recovery service is accepted and the reclamation step is authorized."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Applying a cluster license to a Prism Central add-on scope.** Confirm which product and management instance the entitlement covers.
- **Ignoring term and capacity.** Check renewal status and cluster capacity, not just the license tier name.
- **Destroying a cluster before reclaiming licenses.** Return applicable entitlements while the cluster can still be managed.
- **Assuming a successful UI action proves correct assignment.** Verify product, tier, status, and capacity afterward.
- **Confusing license status with feature readiness.** Check prerequisites and configuration before using a licensed capability.
:::

:::exam-lens Exam focus
- Identify the product, license scope, and management interface for a licensing task.
- Recognize that NCI edition is applied at cluster scope and license terms must remain current.
- Understand when to apply, review, rebalance, or reclaim licenses.
- Place license reclamation before cluster destruction in a decommission workflow.
- Verify the resulting entitlement state after each operation.
:::

## Summary

- Check the product, edition, cluster, capacity, and term before licensing.
- Use Prism Element for the cluster licensing task and Prism Central for its add-ons, following the current vendor workflow.
- Review license allocation after node or cluster changes.
- Reclaim applicable licenses before destroying a cluster.
- Confirm the final status and returned inventory after each license operation.
