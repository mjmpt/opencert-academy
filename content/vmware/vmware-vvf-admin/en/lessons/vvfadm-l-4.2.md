---
id: vvfadm-l-4.2
exam: vmware-vvf-admin
exam_version: "2V0-16.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vvf-admin-4.2]
title: "Manage clusters, lifecycle images, and compliance in VVF"
summary: Perform Day 2 cluster lifecycle management, image-based updates, host maintenance, compliance enforcement, and template governance.
scenario: A scheduled quarterly patching ticket requires updating an eight-host VVF 9.0 cluster without workload downtime while resolving configuration drift flagged by security auditors. The administrator must use image-based lifecycle management and automated compliance tooling.
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/23/vsphere-in-vcf-9-0-whats-new/
    title: "What's New with vSphere in VMware Cloud Foundation 9.0?"
    checked: 2026-12-18
    expect: ["the minimum supported esx version that vcenter 9.0 can manage is esx 8.0", "clusters and hosts must use image-based lifecycle management", "vcenter version must be higher or equal to the target esx version"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/11/04/announcing-vmware-compliance-and-configuration-management-for-continuous-enforcement-across-workloads/
    title: "Announcing VMware Compliance and Configuration Management for Continuous Enforcement Across Workloads"
    checked: 2026-12-18
    expect: ["automated infrastructure hardening", "unauthorized file changes", "auto-remediates"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/09/18/10-vmware-cloud-foundation-9-enhancements-simplifying-your-day-2-operations/
    title: "10 VMware Cloud Foundation 9.0 Enhancements: Simplifying Your Day 2 Operations"
    checked: 2026-12-18
    expect: ["hosts and clusters -> datacenter object -> new cluster -> new sddc cluster", "in vcf 9.0 creation and expansion of clusters is performed through vcenter"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An enterprise platform team receives two tickets in the same week. First, a quarterly patching ticket requires updating an eight-host production cluster to the latest ESX 9.0 security patch and NIC vendor add-on with zero planned downtime for customer applications. Second, an internal security audit flags two hosts in that cluster for configuration drift: unauthorized file changes on one host and inconsistent hardening parameters on another.

Day 2 management in VVF 9.0 centers on eliminating manual per-host tinkering. Instead of SSH-ing into individual servers to apply VIBs or hand-edit config files, administrators manage clusters declaratively through image-based lifecycle management, vCenter cluster workflows, and continuous compliance and configuration enforcement.
:::

## What you need to know

### Declarative image-based lifecycle management

In version 9.0, clusters and hosts must use image-based lifecycle management. A cluster image acts as a single desired state blueprint applied uniformly across every host in the cluster. It contains:

- **ESX base version:** The exact hypervisor release and patch build.
- **Vendor add-on:** Server-vendor drivers and management agents packaged as one validated bundle.
- **Firmware and drivers add-on:** Optional integration with hardware support managers (HSMs) to update BIOS, BMC, NIC, and storage firmware alongside ESX in one maintenance pass.
- **Independent components:** Approved third-party modules such as monitoring or backup agents.

When an administrator updates the cluster image, vSphere Lifecycle Manager compares every host against the new specification and highlights exact drift before touching production. Staging downloads payloads to hosts in advance so the maintenance window stays short. During remediation, hosts enter Maintenance Mode in a rolling sequence, DRS evacuates running VMs automatically via vMotion, updates install, hosts reboot and exit Maintenance Mode, and compliance returns to 100 percent.

### Cluster creation and expansion workflows

Modern Day 2 operations consolidate cluster lifecycle directly into vCenter. In VCF/VVF 9.0, creation and expansion of clusters is performed through vCenter workflows rather than juggling disconnected legacy tools. When expanding a cluster, administrators stage the new host with a compatible base ESX version, verify network and storage readiness, and join it directly to the target cluster. The cluster image then immediately checks compliance and remediates the new node to match every sibling host.

| Management task | Legacy manual approach | Modern VVF 9.0 declarative approach | Operational advantage |
|---|---|---|---|
| Host patching and upgrades | Baseline update groups and per-host VIB scripts | Single cluster-wide image-based lifecycle specification | Eliminates driver mismatch and silent drift |
| Firmware alignment | Separate vendor tools run outside change windows | Optional HSM-integrated firmware and drivers add-on | Synchronizes ESX and hardware firmware safely |
| Cluster expansion | Manual post-join checklists and custom scripts | vCenter cluster workflow with immediate image check | New nodes match production baseline automatically |
| Security hardening | Periodic spreadsheet audits and manual SSH fixes | Continuous compliance and configuration management | Detects unauthorized file changes and auto-remediates |
| VM template lifecycle | Ad hoc local VM templates cloned across sites | Curated content libraries with versioned templates | Prevents template sprawl and unpatched builds |

### Continuous compliance and configuration management

Point-in-time hardening checks fail the moment an administrator changes a firewall rule during an emergency outage and forgets to revert it. VMware Compliance and Configuration Management provides automated infrastructure hardening across managed workloads and hosts.

It continuously monitors target configurations against approved baselines, flags unauthorized file changes or setting drift, and optionally auto-remediates deviations before the next audit cycle. Pairing declarative lifecycle images (software/driver state) with continuous compliance management (configuration/security state) closes both major sources of production drift.

### Identity, RBAC, and template governance

Day 2 management also includes access hygiene and content control. Assign least-privilege roles at the lowest practical inventory scope (cluster, folder, resource pool, or vSphere Namespace) using federated corporate identity groups instead of local accounts. Regularly review temporary higher-privilege permissions granted during incident bridges and revoke them promptly when tickets close.

For virtual machine provisioning, organize golden OS images inside subscribed content libraries rather than scattering standalone templates across dozens of datastores. Versioning images in a central library lets administrators patch one source template, publish the updated version automatically, and retire deprecated builds cleanly.

## How it works in practice

The platform administrator executes the quarterly patching and audit-remediation tickets in one controlled sequence:

1. Verify vCenter 9.0 backup status and confirm the vCenter version sits equal to or higher than the target ESX image patch version.
2. Check host compatibility and confirm enough free cluster capacity exists to run N-1 (at least one host in Maintenance Mode) without violating HA admission control.
3. Update the cluster's desired image in vSphere Lifecycle Manager with the new ESX patch release and vendor add-on, then run a pre-check and compliance scan.
4. Resolve any pre-check blockers in advance (such as mounted ISO images, pinned VMs, or local-only storage attachments).
5. Stage the updated image to all eight hosts prior to the change window to minimize remediation time.
6. Run rolling remediation during the approved window, verifying DRS evacuates each host cleanly and each updated node passes vDS, datastore, and HA checks before moving to the next host.
7. Run a compliance scan using automated infrastructure hardening tooling to inspect the unauthorized file changes flagged by auditors and apply auto-remediation where approved.
8. Record the completed image version, remediation report, and clean compliance status directly in both tickets before closing them.

### Separate image drift from configuration drift

The two audit findings in this ticket require different evidence. The unauthorized file change is not automatically an image problem. A cluster image describes the software payload and its desired component versions. A file changed after deployment may instead indicate a configuration change, an agent action, or an approved troubleshooting step that was not recorded. The administrator should preserve the compliance finding, its host, timestamp, and affected path before remediation. Compare it with the change record and the approved baseline. If the file change is unauthorized, use the compliance management workflow to restore the approved state where that action is approved. Rebuilding the whole host image without understanding the finding can erase useful evidence and may not prevent the same configuration change from recurring.

The second host has inconsistent hardening parameters. That finding also needs classification. If the setting is part of the cluster image or a managed component, image compliance can identify the host's divergence. If it is a security configuration control, compare the effective setting with the approved hardening baseline and the scope where the control is enforced. A host-specific exception can be legitimate, but it should have an owner, reason, and expiry or review date. An unexplained exception is drift, even when the host remains reachable and its workloads appear healthy. Keep the two findings separate in the ticket so the remediation record states which control corrected each condition.

### Protect the maintenance window with evidence

Zero planned downtime is an availability goal, not a promise that every remediation step is risk free. A rolling sequence protects workload continuity only when the cluster has enough spare capacity and evacuation can complete. N-1 capacity is a useful check, but administrators should also inspect actual VM placement, reservations, affinity rules, and storage accessibility. A cluster can pass a broad capacity calculation while one constrained workload cannot move. A mounted installation image or a local device connection can also block a host from entering maintenance mode. Resolve those conditions before the window instead of discovering them after the first host is drained.

Pre-check output should be treated as operational evidence. Record the image version, add-on selection, host compliance results, and blockers. A vendor add-on mismatch may point to a hardware compatibility issue, a stale desired image, or a host that was prepared outside the normal workflow. Do not select a different driver bundle solely to clear a warning. Confirm the intended hardware and software combination against the approved design, then correct the desired state or the host preparation. Stage payloads in advance when practical, but verify staging succeeded on every host. Staging reduces work during the window; it does not prove that the image is applicable.

During remediation, advance one host at a time and verify it returns to service before continuing. Check that management connectivity, storage access, distributed networking, and HA membership recover. If evacuation stalls, pause the sequence and inspect the specific VM or device constraint. A forced workaround can turn a controlled rolling update into an application outage. After each host is healthy, compare its image compliance result with the cluster target. At completion, retain the final report with the change record and confirm workload owners see normal service. This evidence supports both the patching ticket and the audit response.

### Keep the desired state governable

An image is only useful when its owner controls how it changes. Limit cluster image editing rights to the lifecycle role, review changes through the normal change process, and record why a component or vendor add-on is included. This reduces the chance that a temporary compatibility test becomes permanent cluster state. When expanding a cluster through the vCenter workflow, verify the new host's identity, network configuration, storage reachability, and hardware profile before joining it. The resulting compliance check is a useful acceptance gate, not a substitute for validating that the host belongs in that cluster.

Template governance is related but distinct. A content library helps teams distribute known templates and track versions. It does not patch already deployed VMs automatically. Assign an owner to each supported template, publish a new version after the maintenance process, and communicate which workloads still use an older version. This prevents a clean cluster image from creating a false impression that guest operating systems are also current. Cluster lifecycle, host configuration compliance, and guest template maintenance should each have a named owner and evidence source.

:::predict Case evidence: the image compliance scan reports all eight hosts at the desired ESX build, but the security scan still reports an unauthorized file change on host 6. Which control should the administrator investigate first?
Investigate the configuration compliance finding and its change history. The cluster image is already compliant, so changing the ESX image does not explain or correct the file-level deviation. Preserve the affected path and timestamp, compare them with approved changes, then use the authorized compliance remediation for that control.
:::

```oca-lab
{
  "id": "vvfadm-42-cluster-remediation-branch",
  "type": "branch",
  "title": "Triage a cluster maintenance window",
  "prompt": "Use the maintenance ticket evidence to choose the next controlled action.",
  "start": "capacity-review",
  "nodes": {
    "capacity-review": {
      "prompt": "The eight-host cluster has enough aggregate spare CPU, but a pinned VM cannot move from host 3 and an ISO remains mounted. What is the best next step before remediation?",
      "choices": [
        {"label": "Resolve the VM placement constraint and detach the approved-to-remove ISO, then rerun the pre-check.", "verdict": "best", "outcome": "The blockers are addressed before a host is drained.", "explain": "Aggregate capacity does not prove that every VM can evacuate. The pinned VM and mounted ISO are concrete host maintenance blockers, so clear or formally resolve them and validate the resulting state before the window." , "next": "drift-review"},
        {"label": "Start remediation on host 3 because the cluster has enough aggregate CPU capacity.", "verdict": "avoid", "outcome": "The specific evacuation blockers remain unresolved.", "explain": "The capacity summary does not override the pinned VM or mounted media. Starting anyway risks a stalled maintenance operation and consumes the window while the workload remains on the host."}
      ]
    },
    "drift-review": {
      "prompt": "After the image scan passes, the audit still lists a changed protected file on host 6 with no matching approved change record. What should the administrator do?",
      "choices": [
        {"label": "Record the finding and use the approved configuration compliance process to investigate and remediate the file-level deviation.", "verdict": "best", "outcome": "The remaining issue is handled by its matching control and evidence trail.", "explain": "A passing image scan confirms the desired host software image. It does not authorize or explain a protected file change, so preserve the finding and resolve it through the configuration compliance workflow."},
        {"label": "Change the cluster ESX image and rerun remediation to overwrite the file without reviewing the finding.", "verdict": "avoid", "outcome": "The proposed image change is not tied to the reported evidence.", "explain": "The image already passes, and the audit finding concerns a protected file. Altering the cluster image could add unrelated risk while discarding the context needed to determine how the file changed."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- Running remediation without verifying vCenter backups and N-1 cluster capacity headroom first.
- Trying to use legacy update baselines on version 9.0 clusters that require image-based lifecycle management.
- Leaving ISO files mounted or VMs pinned with strict host affinity, causing DRS evacuation to stall mid-remediation.
- Ignoring pre-check warnings or vendor add-on mismatches until the maintenance window has already started.
- Fixing security drift manually over SSH on one host while leaving no continuous compliance enforcement to prevent recurrence.
- Leaving local templates scattered across datastores instead of consolidating them into versioned content libraries.
:::

:::exam-lens Exam focus
- Explain the components of a declarative cluster image (ESX base, vendor add-on, firmware/drivers add-on, components).
- Remember that version 9.0 requires image-based lifecycle management and that cluster creation/expansion is performed through vCenter.
- Describe the role of rolling Maintenance Mode, DRS evacuation, and pre-check validation during remediation.
- Recognize automated infrastructure hardening, unauthorized file change detection, and auto-remediation as core continuous compliance capabilities.
- Apply least-privilege RBAC and content library governance to Day 2 operational scenarios.
:::

## Summary

Day 2 management in VVF 9.0 relies on declarative state rather than manual per-host maintenance. Image-based lifecycle management keeps every host in a cluster aligned to one validated ESX, driver, and firmware specification with rolling non-disruptive remediation. Continuous compliance and configuration management strengthens security by detecting unauthorized file changes and auto-remediating configuration drift. Together with vCenter cluster workflows, least-privilege RBAC, and versioned content libraries, these controls keep production clusters predictable and audit-ready.
