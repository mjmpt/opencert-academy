---
id: vcfadm-l-2.2a
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.2]
title: "Prepare ESX hosts and vCenter for VCF compute"
summary: "Check the management relationship and lifecycle model before adding compute capacity."
scenario: "An infrastructure team plans to add three ESX hosts to a VCF workload cluster. The hosts run a supported release, but the ticket does not identify their managing vCenter or the cluster lifecycle method. The team must confirm the compute control plane before adding the hosts."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/23/vsphere-in-vcf-9-0-whats-new/
    title: "What's New with vSphere in VMware Cloud Foundation 9.0?"
    checked: 2026-12-18
    expect: ["the minimum supported esx version that vcenter 9.0 can manage is esx 8.0", "clusters and hosts must use image-based lifecycle management", "vcenter version must be higher or equal to the target esx version"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["each esx host is configured as part of a cluster", "each workload domain is built with its own vcenter server"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An infrastructure team has a change window to add three ESX hosts to a VMware Cloud Foundation (VCF) workload cluster. The hosts have been installed and inventoried. The ticket does not identify which vCenter Server will manage them or whether the cluster is managed with an image or legacy baselines. The change lead needs to confirm both points before the hosts join production capacity.

This is a compute management decision, not just a host installation task. A host must be compatible with its vCenter and cluster lifecycle configuration. The team should verify the management relationship, target version, and image model before it changes the cluster.
:::

## What you need to know

### vCenter manages host and cluster inventory

In a vSphere environment, ESX hosts provide compute resources and vCenter Server manages the inventory of hosts, clusters, and virtual machines. VCF uses this familiar relationship. A workload domain has a vCenter Server for management. The administrator should know the managing vCenter and target cluster before changing a host's placement.

Confirm the destination before connecting or adding a host. The wrong vCenter can put inventory under an unintended management boundary. This can affect access permissions, monitoring, lifecycle operations, and how the team locates workloads later. Record the source management system, destination vCenter, cluster name, and owner in the change ticket.

### Verify version compatibility

The vCenter and ESX versions must be compatible. VMware's VCF 9 vSphere guidance states that vCenter 9.0 does not manage ESX 7.0 or earlier. The minimum supported ESX version it can manage is ESX 8.0. The vSphere Lifecycle Manager recommendation engine also ensures that a target ESX image does not exceed the vCenter version.

This relationship matters during both initial host placement and later updates. A host can be physically reachable and still be an unsupported management target. Before a change, check the exact product interoperability information for the versions in use. Do not rely on a version remembered from another environment.

### Use the cluster lifecycle model required by vSphere 9

vSphere 9 uses image-based lifecycle management for clusters and hosts. VMware states that baseline-managed clusters and standalone hosts are not supported in vSphere 9. Existing baseline-managed ESX 8.x inventory may continue to be managed, but must transition to images to upgrade to ESX 9. New clusters and hosts use image-based lifecycle management.

An image defines the desired software state for a cluster or host. The lifecycle operation compares the installed state with that desired state, checks compliance, and applies the selected remediation. A team should align hosts in a cluster to a known image model instead of patching each server as an unrelated unit.

| Management choice | What it describes | vSphere 9 consideration |
|---|---|---|
| vCenter assignment | Which vCenter manages the host and cluster inventory | Confirm the intended workload domain and destination before adding the host |
| Image-based lifecycle | Desired software specification applied to hosts or clusters | Required lifecycle model for vSphere 9 clusters and hosts |
| Baseline lifecycle | Older update model based on baselines | Existing ESX 8.x systems may remain managed, but must transition before upgrade to ESX 9 |

The vCenter assignment and lifecycle model solve different problems. A host may be managed by the right vCenter but still need a lifecycle transition. Conversely, an image does not correct an incorrect inventory destination.

### Prepare host configuration before cluster membership

Before a host joins a cluster, confirm its network and storage configuration follows the intended design. Management connectivity must be stable so vCenter can communicate with the host. The host must also be able to access the network and storage required by the target workloads. Check the host name, management addressing, DNS registration, and planned uplinks against the approved design.

Avoid treating a successful connection to vCenter as proof that the host is ready. A host may appear in inventory while still lacking a correct virtual switch, VMkernel interface, datastore path, or lifecycle image. A change plan should identify which configuration is inherited at cluster level and which settings must be validated on the host.

### Protect the change boundary

Adding hosts affects the cluster's resource pool and may affect maintenance planning. Confirm available capacity, ownership, and the expected maintenance window. If the cluster uses a desired image, verify the host hardware and components can comply with it. Review pre-check results before remediation. A failed compliance check should be investigated before the host is used for workloads.

The team should also agree on a rollback decision. If the host cannot meet the cluster configuration or the vCenter reports a compatibility error, stop the addition and return the host to its prior state. Do not bypass a compatibility failure just to meet the window.

## How it works in practice

The team prepares the three hosts in a change record before adding them:

1. Identify the VCF workload domain, its managing vCenter, and the destination cluster.
2. Record the current host versions and compare them with the vCenter and target image versions.
3. Confirm the cluster uses image-based lifecycle management. If a legacy host must be upgraded to ESX 9, plan the transition from baseline management first.
4. Validate management network, DNS, uplinks, and storage reachability against the approved cluster design.
5. Review the intended image and check that host hardware and vendor components are supported.
6. Connect the host to the intended vCenter and add it to the target cluster using the supported vCenter workflow.
7. Check image compliance and pre-check results. Resolve failures before the host carries production workloads.
8. Confirm the new host appears in the intended inventory and can reach required networks and datastores.

The change owner then records the final host versions and cluster compliance state. This makes later lifecycle work easier to audit and troubleshoot.

:::predict Three ESX hosts show a supported release, but the ticket does not name their managing vCenter or cluster lifecycle method. Is the release check enough to add them?
No. Confirm the intended vCenter and cluster lifecycle model first, then verify compatibility and host configuration against that control plane. A supported version alone does not establish that the hosts belong in this cluster.
:::

```oca-lab
{
  "id": "vcfadm-22a-host-readiness",
  "type": "branch",
  "title": "Gate ESX host admission",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The three hosts report a supported release, but the ticket omits their managing vCenter and cluster lifecycle method. Choose the next administrative action.",
      "choices": [
        {
          "label": "Add the hosts to the first reachable vCenter and resolve lifecycle warnings later.",
          "verdict": "avoid",
          "outcome": "Inventory ownership is guessed",
          "explain": "This can place hosts under the wrong control plane and create avoidable lifecycle drift. Reachability is not evidence of intended ownership."
        },
        {
          "label": "Verify the target vCenter and lifecycle method, then compare host versions and configuration against that cluster before admission.",
          "next": "evidence",
          "verdict": "best",
          "outcome": "Control plane and compatibility are established",
          "explain": "A supported release is necessary but does not identify the managing inventory or lifecycle authority. Confirm both, then validate the host configuration."
        }
      ]
    },
    "evidence": {
      "prompt": "The intended vCenter is confirmed and the hosts pass the cluster compatibility review. What should the change owner record before completing admission?",
      "choices": [
        {
          "label": "Record only that all three hosts are online because their release number matched.",
          "verdict": "avoid",
          "outcome": "Key configuration evidence is missing",
          "explain": "Online state and release match do not show lifecycle alignment or a healthy cluster configuration."
        },
        {
          "label": "Record the target cluster, lifecycle baseline, host configuration checks, and post-add health result in the change ticket.",
          "verdict": "best",
          "outcome": "Admission has an auditable baseline",
          "explain": "The ticket now ties the three hosts to the approved cluster and captures evidence that can be compared after the change."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Adding a host before identifying the managing vCenter. Confirm the workload domain and destination cluster first.
- Assuming a reachable host is a compatible host. Check the supported version relationship and interoperability data.
- Mixing image-based and baseline lifecycle assumptions. Plan the required transition before upgrading to vSphere 9.
- Treating host installation as complete configuration. Verify management networking, storage reachability, and cluster image compliance.
- Ignoring image components and hardware support. Check the full desired image against the server model and vendor add-ons.
- Continuing after a pre-check failure. Investigate the failed condition before admitting the host to workloads.
:::

:::exam-lens Exam focus
- Identify which vCenter and cluster should manage a host.
- Check the vCenter and ESX version relationship before adding or upgrading hosts.
- Recognize the image-based lifecycle requirement in vSphere 9.
- Separate vCenter inventory ownership from cluster lifecycle configuration.
- Use compliance and pre-check results to decide whether a host is ready for production.
:::

## Summary

- vCenter manages ESX host, cluster, and VM inventory.
- Confirm the target workload domain and vCenter before changing host placement.
- vCenter and ESX versions must follow the supported compatibility relationship.
- vSphere 9 uses image-based lifecycle management for clusters and hosts.
- Validate networking, storage access, hardware support, and image compliance before production use.
