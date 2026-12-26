---
id: vcfadm-l-4.1e
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.1, vmware-vcf-admin-4.2]
title: "Validate and import an existing vCenter deployment"
summary: "Scope the inventory import, check compatibility, and verify the resulting workload domain."
scenario: "A company has an existing vCenter with three clusters and wants to manage one VCF workload domain through its new VCF instance. The owner expects to select a single cluster, but the import workflow scope and network readiness have not been reviewed."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/03/vcf-9-0-deployment-pathways/
    title: "Deployment Pathways for VMware Cloud Foundation 9"
    checked: 2026-12-18
    expect: ["all clusters within the vcenter server are imported", "nsx is deployed as part of the conversion process if it is not already present", "import a vcenter deployment into vcf"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/02/05/how-to-converge-a-vmware-vsphere-environment-to-vmware-cloud-foundation-9-0/
    title: "How to Converge a VMware vSphere Environment to VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["the vcenter will be added as a workload domain", "configuration changes to support the import"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A company has an existing vCenter with three clusters and wants to manage one VCF workload domain through its new VCF instance. The owner expects to select a single cluster, but the import workflow scope and network readiness have not been reviewed.

Importing an existing vCenter deployment into VCF can preserve current workloads while bringing the environment under VCF management. The inventory scope matters. The VCF 9 deployment-pathways article states that all clusters within the vCenter are imported and configured as part of a workload domain. Before selecting Import, identify every cluster and object managed by that vCenter and confirm that the resulting domain boundary matches the organization's intent.
:::

## What you need to know

### Import and Converge have different destinations

Import adds an existing vCenter environment to an already established VCF instance as a workload domain. Converge reuses an existing vSphere environment to form the management domain of a VCF instance when that management plane is not yet established. These operations have different destination boundaries and should not be substituted for each other.

Map the current inventory to its intended owner before starting. If the team has already deployed a VCF management domain, an existing vCenter may be a workload-domain import candidate. If the target should become the management foundation, evaluate the converge path. Record which vCenter, clusters, and NSX components are in scope. Review whether the outcome should be one domain under an existing fleet or a new VCF instance.

### Inventory scope includes every cluster on the vCenter

The documented VCF 9 import path imports all clusters under the selected vCenter into the workload domain. This can affect production, development, edge, or specialized clusters managed by the same vCenter. Inventory all clusters and their hosts, datastores, network configurations, resource reservations, and workload criticality. If the desired management boundary is only one cluster, do not assume the standard vCenter import has cluster-level scope.

Discuss the scope with application owners and vCenter administrators. Determine whether clusters can share one workload-domain lifecycle and ownership model. If the inventory includes clusters with incompatible change windows or security boundaries, address that before import. Create a domain mapping that names each cluster and explains why it belongs in the resulting domain.

### Run the supported compatibility and connectivity checks

Review host models, firmware, ESX versions, storage, and network configurations against the supported VCF release. The deployment-pathways article describes broad interoperability for combinations of vSphere, vSAN, and NSX, but a specific environment still must pass compatibility and configuration checks. The planning guide identifies configuration, compatibility, and connectivity checks as final pre-deployment steps.

Check storage topology and health across all in-scope clusters. The article describes import support for vSAN designs and external storage such as NFS, VMFS on FC, and iSCSI. Verify the actual release requirements, host count, datastore paths, and policy readiness. Check physical networks, vDS and VLAN mappings, NSX state, IP allocations, DNS, NTP, and required ports. Do not equate “supported storage type” with “this inventory is validated.”

The import workflow can deploy NSX as part of the process if it is not already present, according to the VCF 9 pathway description. Review the impact on host preparation, network design, and operational ownership. If NSX already exists, confirm the version and configuration are supported for the import path. Document the expected network state before and after the operation.

### Preserve a before-state and change record

Capture the current vCenter inventory, cluster membership, host state, storage configuration, network configuration, and alarms before beginning. Run the official validation workflow and retain its output. Resolve blocking findings and explain any warnings that remain. Confirm the change window, stakeholder contacts, backup or recovery plan, and criteria to stop the workflow.

The import pathway is intended to bring existing infrastructure under VCF management. It does not mean that no configuration change occurs. The process may prepare hosts and deploy management components. Ensure the operations team understands which tasks are automated and which prerequisites are owned by vSphere, storage, or network teams. Communicate expected maintenance effects to workload owners.

| Check | Why it matters | Decision evidence |
|---|---|---|
| Import versus Converge destination | The target domain and management ownership differ | Approved map of source vCenter to VCF instance/domain |
| All vCenter clusters | Import scope may include more clusters than the request names | Reconciled inventory and owner sign-off |
| Host and software compatibility | Unsupported versions or configurations can block or impair management | Compatibility and configuration report |
| Storage and networks | Every cluster must have usable paths and supported configuration | Datastore health, VLAN/NSX plan, DNS/NTP, port review |
| NSX state | NSX may be deployed or incorporated during the workflow | Supported version and before/after network design |
| Recovery and stop conditions | Protects workload owners and narrows incident response | Approved change plan and validation checkpoints |

## How it works in practice

The existing vCenter manages production, development, and edge clusters. The VCF team wants to import it as a new workload domain.

1. Confirm that the target VCF management domain already exists, so Import is the intended destination.
2. Export or record the vCenter inventory and identify all clusters that the workflow will include.
3. Obtain written approval from each cluster owner for the shared workload-domain lifecycle and maintenance model.
4. Validate host and software compatibility, storage type and health, NSX state, network configuration, DNS, NTP, and firewall ports.
5. Run the supported pre-check workflow and review every failed or warning item. Resolve blockers and record accepted residual risks.
6. Confirm backup/recovery coverage and stop conditions. Tell application owners which management changes and checks are planned.
7. Start the import through the supported VCF workflow. Monitor host preparation and domain registration.
8. Verify all expected clusters are present in the new workload domain, their hosts and storage are healthy, and VCF Operations sees the domain.
9. Confirm workload health and identify the new owners for lifecycle, network, storage, and vCenter operations.

If the inventory scope is too broad, stop before import and redesign the vCenter or domain boundary using a supported method. Do not proceed on the assumption that an import wizard will silently omit clusters. If import validation reports a network or host issue, correct it in the source environment and rerun checks rather than creating a parallel manual configuration.

:::predict The precheck reports a compatibility warning for one cluster, while the ticket lists only a single intended cluster. What evidence decides whether the import can proceed?
Compare the complete vCenter inventory scope with the approved import boundary and inspect the warning against the affected cluster. The documented inventory includes every cluster on that vCenter, so a one-cluster ticket does not prove the remaining clusters are out of scope. Resolve scope and compatibility before importing.
:::

```oca-lab
{
  "id": "vcfadm-41e-import-scope-branch",
  "title": "Resolve the import boundary",
  "type": "branch",
  "start": "boundary",
  "nodes": {
    "boundary": {
      "prompt": "The precheck lists three clusters on vCenter vc-prod-02. The approved change names only C1, while C2 and C3 appear in inventory. What do you do first?",
      "choices": [
        {
          "label": "Proceed because the change request names C1.",
          "verdict": "avoid",
          "outcome": "The import may affect unreviewed inventory.",
          "explain": "A narrow ticket description does not override the broader inventory scope reported by the precheck."
        },
        {
          "label": "Pause and reconcile complete inventory scope with the approved import boundary and owner records.",
          "verdict": "best",
          "outcome": "Scope is explicit before the import decision.",
          "explain": "The precheck covers all three clusters, so the ticket alone does not show whether C2 and C3 are excluded or unintentionally included.",
          "next": "compatibility"
        }
      ]
    },
    "compatibility": {
      "prompt": "After scope is reconciled, C1 has a compatibility warning. The other clusters are confirmed out of scope. What evidence should close the decision?",
      "choices": [
        {
          "label": "Treat the warning as harmless because C2 and C3 are excluded.",
          "verdict": "avoid",
          "outcome": "A relevant C1 finding remains unresolved.",
          "explain": "Excluding unrelated clusters narrows scope but does not resolve the warning on C1."
        },
        {
          "label": "Record the exact warning and verify the supported compatibility result and required remediation with the owner.",
          "verdict": "best",
          "outcome": "The decision is tied to the affected cluster and documented check.",
          "explain": "A warning must be evaluated against its specific object; clean scope does not erase it."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Assuming Import and Converge create the same kind of destination.
- Expecting a standard import to select only one cluster from a multi-cluster vCenter.
- Skipping compatibility checks because one cluster already runs workloads successfully.
- Assuming all vSAN, NFS, FC, or iSCSI environments are automatically compatible.
- Ignoring that NSX may be deployed or prepared during the VCF import workflow.
- Beginning before each cluster owner accepts the shared domain lifecycle and change window.
- Treating import as an inventory-only registration with no infrastructure preparation.
:::

:::exam-lens Exam focus
- Distinguish importing a vCenter as a workload domain from converging it to a management domain.
- Identify that the VCF 9 import workflow scope includes all clusters managed by the selected vCenter.
- Select compatibility, storage, networking, DNS/NTP, and NSX checks before import.
- Verify all clusters and components after registration with the VCF instance.
:::

## Summary

- Import adds an existing vCenter deployment as a workload domain to an established VCF instance.
- The documented import scope includes all clusters in that vCenter.
- Check the source inventory, host compatibility, storage, networking, and NSX state before starting.
- Retain pre-check output, owner approvals, recovery criteria, and a before-state inventory.
- After import, verify all clusters, health, VCF Operations inventory, and operational ownership.
