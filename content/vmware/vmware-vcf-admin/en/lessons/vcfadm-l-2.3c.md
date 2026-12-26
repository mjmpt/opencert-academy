---
id: vcfadm-l-2.3c
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.3]
title: "Deploy a vSAN cluster with a verified design"
summary: "Plan host, network, device, and capacity requirements before creating a vSAN datastore."
scenario: "A platform team is preparing a new vSAN cluster for a remote office. The change ticket lists servers but omits their storage devices, uplink design, capacity target, and failure requirements. The administrator must turn the request into a validated deployment plan."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/19/network-traffic-separation-in-vsan-storage-clusters-for-vcf-9-0/
    title: "Network Traffic Separation in vSAN Storage Clusters for VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["vSAN storage clusters in vcf 9.0", "the network traffic separation feature is only available"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/15/vcf-edge-9-0-single-host-edge-site-deployment/
    title: "VCF Edge 9.0: Single Host Edge Site Deployment"
    checked: 2026-12-18
    expect: ["login to the workload domain vcenter and create a new cluster for the edge site", "enable drs and ha, select the esx image", "provide the name for vds and configure the adapter"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A platform team is preparing a vSAN cluster for a remote office. The change ticket lists the server models but does not state which storage devices are installed, how the uplinks connect, what capacity the service needs, or which failures it must tolerate. The operations lead must turn the request into a validated deployment plan before the servers enter service.

Deploying a vSAN cluster is a joint compute, storage, and network task. The administrator must verify hardware support, device eligibility, network connectivity, cluster membership, and the intended failure behavior. A cluster can be created in vCenter yet remain unsuitable for production if any of these dependencies are missing.
:::

## What you need to know

### Define the target design first

Record the service requirements before claiming devices or creating the datastore. Include usable capacity, performance expectations, growth, backup, failure tolerance, network topology, and operations ownership. Identify whether the cluster serves compute and storage together or acts as a vSAN storage cluster that provides shared storage for other vSphere clusters.

The role affects the topology and networking choices. VMware's VCF 9 guidance describes vSAN storage clusters as a way to provide centralized shared storage for vSphere clusters. The network traffic separation feature described for VCF 9.0 is available only when deploying a vSAN cluster using the vSAN storage cluster option. The administrator should select that deployment role intentionally.

### Verify the hardware and device design

Check the server model, storage controller, devices, firmware, and vSAN architecture against current compatibility information. Ensure the intended devices are available to vSAN and are not reserved for another use. Confirm the selected architecture matches the hardware. This is especially important when comparing ESA and OSA designs because they have different device requirements.

Capacity planning should include policy overhead and operational headroom. Raw device capacity is not the same as capacity available for VM data. The amount available depends on the architecture, storage policy, resilience requirement, and the free-space reserve needed for operations. Estimate the workload demand, then confirm the cluster has sufficient usable capacity under the chosen policy.

### Prepare the network

vSAN traffic requires a usable network path between cluster hosts. Plan the physical switch ports, uplinks, VLAN or segment, addressing, and any traffic separation required by the design. Check that the selected network path is consistent across the hosts. A single missing VLAN or incorrect uplink can prevent hosts from communicating as expected.

If the design uses vSAN storage cluster traffic separation, confirm that the cluster deployment option supports it and that the network configuration matches the chosen traffic model. Do not copy traffic settings from a different cluster role. Validate MTU and other network settings against the vendor design documentation and the physical network configuration.

### Create the cluster and enable vSAN

Use the intended vCenter and datacenter, create the cluster, add only the planned hosts, and enable the required cluster features. The VCF Edge example shows creating a datacenter object, creating a cluster with DRS, HA, and vSAN enabled, and adding the ESX hosts. That workflow illustrates the order in which the cluster structure and host membership are established.

The exact wizard and available options vary by topology and product version. Select the intended vSAN architecture and deployment role, then claim the approved devices. Confirm that the hosts show the expected storage configuration and that vCenter creates the intended vSAN datastore. Do not claim devices until the team has confirmed that they are intended for vSAN and that existing data can be removed or migrated.

### Validate health and usable capacity

After creation, verify cluster health, host connectivity, device status, datastore visibility, and capacity. Confirm each host is part of the cluster and that the expected devices contribute capacity. Review vSAN health checks and correct warnings before placing production workloads.

The administrator should also test that a representative VM can use the datastore under the selected policy. Confirm that the policy is compliant and that the VM's data placement matches the intended service level. Document capacity ownership and alert response so that the cluster remains supportable after deployment.

| Deployment stage | Main decision | Evidence to collect |
|---|---|---|
| Design | Cluster role, ESA or OSA, capacity, and failure requirements | Approved design and current compatibility review |
| Preparation | Host devices, firmware, network paths, and host membership | Inventory, network checks, and device eligibility |
| Creation | Target vCenter, cluster settings, architecture, and device claiming | Cluster configuration and datastore inventory |
| Validation | Health, policy compliance, capacity, and workload access | Health results, compliance state, and VM test |

### Keep the operational boundary clear

Once deployed, identify which team manages host hardware, network connectivity, vSAN health, storage policy, capacity, backup, and recovery. A design that relies on several teams must name each handoff. If capacity alarms arrive without an owner, the technical configuration may be correct but the service is not operationally complete.

## How it works in practice

The remote office cluster will host a small scheduling service and several utility VMs. The administrator prepares the deployment as follows:

1. Confirm the workload's usable capacity, performance, backup, and host-failure requirements with the service owner.
2. Decide whether the hosts will provide compute and storage together or serve as a dedicated vSAN storage cluster.
3. Check server, controller, device, firmware, and vSAN architecture compatibility.
4. Verify the planned uplinks, VLAN, addressing, and traffic paths on the physical switches and each ESX host.
5. In the intended vCenter, create the datacenter and cluster, set the required cluster features, and add the approved hosts.
6. Enable the selected vSAN deployment option and claim only the approved devices.
7. Verify datastore creation, host participation, storage health, usable capacity, and network connectivity.
8. Deploy a test VM, apply its policy, confirm compliance, and document the support owners before production use.

If the datastore does not have the expected capacity or a health check reports a fault, pause production placement. Reconcile the device inventory and policy overhead with the approved design before continuing.

:::predict The remote-office host models are listed, but device eligibility, uplinks, capacity target, and failure requirements are absent. Should deployment proceed because the servers are named?
No. Complete the supported hardware and device check, network and uplink plan, usable capacity estimate, and failure requirement before creating the cluster. A server model list alone does not establish a viable vSAN design.
:::

```oca-lab
{
  "id": "vcfadm-23c-vsan-deployment",
  "type": "branch",
  "title": "Validate remote vSAN design",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The remote-office ticket lists host models but omits storage devices, uplinks, capacity target, and failure requirements. What should happen before cluster creation?",
      "choices": [
        {
          "label": "Create the cluster with defaults and use health warnings to discover the missing design later.",
          "verdict": "avoid",
          "outcome": "Unknown requirements become production changes",
          "explain": "Health checks cannot replace a capacity target, a supported device design, or a defined failure objective."
        },
        {
          "label": "Complete hardware and device qualification, document uplinks, estimate usable capacity, and define the failure objective.",
          "next": "evidence",
          "verdict": "best",
          "outcome": "The design has evidence for its dependencies",
          "explain": "Each missing item affects whether the cluster can be supported and meet the service requirement. Validate them before deployment."
        }
      ]
    },
    "evidence": {
      "prompt": "The design review confirms supported devices, the planned uplinks, and the required capacity reserve. What is the next deployment gate?",
      "choices": [
        {
          "label": "Add the reporting workload first and infer capacity from its initial datastore placement.",
          "verdict": "avoid",
          "outcome": "Workload placement precedes acceptance checks",
          "explain": "Initial placement does not prove reserve, failure behavior, or cluster health under the intended policy."
        },
        {
          "label": "Create and configure the cluster to the approved design, then verify health and usable capacity before admitting workloads.",
          "verdict": "best",
          "outcome": "Implementation is checked against the plan",
          "explain": "Post-configuration health and capacity evidence show whether the deployed cluster meets the reviewed design."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Creating a cluster before defining its role. Decide whether it combines compute and storage or provides shared storage to other clusters.
- Claiming devices without checking their current use. Confirm that the selected disks are available for vSAN.
- Estimating usable capacity from raw device totals. Include the selected policy and operational reserve.
- Configuring vSAN networking on only some hosts. Validate consistent uplinks and network paths across the cluster.
- Assuming cluster creation proves health. Review vSAN health, datastore visibility, and policy compliance.
- Leaving capacity and alert ownership undefined. Assign the operating teams before production workloads arrive.
:::

:::exam-lens Exam focus
- Identify the design inputs needed before deploying a vSAN cluster.
- Select the cluster role and deployment option that match the storage service.
- Verify hardware, device, firmware, network, and capacity requirements.
- Use cluster health and policy compliance to decide whether production placement is ready.
:::

## Summary

- vSAN deployment depends on a verified compute, device, and network design.
- Decide the cluster role before selecting the vSAN deployment option.
- Confirm hardware compatibility and estimate usable capacity under the selected policy.
- Enable vSAN and claim only the devices approved for the cluster.
- Check health, datastore visibility, policy compliance, and VM access before production use.
