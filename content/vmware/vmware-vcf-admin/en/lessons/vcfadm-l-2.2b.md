---
id: vcfadm-l-2.2b
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.2]
title: "Configure a vSphere cluster for workload needs"
summary: "Translate workload availability and network needs into a cluster configuration plan."
scenario: "A service team asks for a new vSphere cluster for a customer portal. The ticket mentions high availability and a distributed switch but leaves host placement, network preparation, and validation undefined. The administrator must turn the request into a safe cluster change."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/15/vcf-edge-9-0-single-host-edge-site-deployment/
    title: "VCF Edge 9.0: Single Host Edge Site Deployment"
    checked: 2026-12-18
    expect: ["enable drs and ha", "select the esx image and complete the cluster creation", "provide the name for vds and configure the adapter"]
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
A service team requests a new vSphere cluster for a customer portal. The ticket asks for high availability and a distributed switch. It does not specify which hosts will join, which network services are ready, or how the team will validate the cluster before deploying the portal. The administrator must turn the request into a configuration plan.

In VCF 9, cluster creation and expansion are performed through vCenter. The operator should plan the cluster as a set of compute, network, storage, and lifecycle choices. Enabling a feature without checking its dependencies can leave the cluster visible but not ready for the workload.
:::

## What you need to know

### Start from workload requirements

Cluster configuration should follow the workload's needs and the VCF design. Before creating or changing a cluster, identify the service level, expected capacity, maintenance needs, network paths, and storage requirements. Record which hosts will participate and which vCenter will manage the result.

High availability and distributed switching are not just checkboxes. They affect how hosts and workloads behave during a failure and how network configuration is applied across the cluster. The team should confirm that the hosts, uplinks, VLANs, addressing, and storage paths support the intended design. If a dependency is not ready, resolve it before the production change.

### Create the cluster through the intended vCenter

The VCF 9 operational guidance places cluster creation and expansion in vCenter. It gives the navigation path `Hosts and Clusters > Datacenter Object > New Cluster > New SDDC Cluster`. The administrator should verify the selected datacenter and vCenter before creating the cluster. A correct cluster in the wrong inventory location can still be an operational error.

During cluster creation, the administrator selects the cluster options and ESX image, then completes the workflow. The exact options depend on the target design. Do not copy settings from a different cluster without checking whether the same availability, network, storage, and lifecycle requirements apply.

### Configure availability deliberately

The VCF Edge deployment example shows enabling Distributed Resource Scheduler (DRS) and vSphere High Availability (HA) during cluster creation. These features address different operational needs. DRS helps manage workload placement across hosts. HA responds to host failures by restarting protected virtual machines when cluster conditions allow.

The team should decide which service needs each capability and check the required cluster prerequisites in current product documentation. A feature being enabled does not guarantee that the application will meet its recovery objective. The workload owner must define acceptable interruption and the operations team must validate the configured behavior.

### Prepare the network consistently

A distributed switch applies network configuration across participating hosts. The operator must plan switch name, physical adapter mapping, VLAN or segment requirements, and management and VMkernel traffic. Use the approved network design for the workload domain. Avoid assuming that a switch name or uplink layout from a lab cluster is suitable for production.

The VCF Edge walkthrough shows the administrator providing a vDS name and configuring the adapter as part of cluster setup. That illustrates why host readiness and physical network preparation matter. If physical switch ports do not match the planned configuration, hosts may lose connectivity during migration or workload placement.

### Apply lifecycle configuration as a cluster standard

The cluster's ESX image is part of its desired state. Select an image that is compatible with vCenter, host hardware, and required components. Check compliance before remediation. A cluster should not contain hosts with unexplained differences that make upgrades unpredictable.

When adding hosts, determine whether the host will inherit cluster configuration or requires preparation first. Validate network and storage reachability, image compliance, and hardware support. This also helps distinguish a cluster design issue from an individual host configuration issue.

| Cluster area | Question for the change review | Validation evidence |
|---|---|---|
| Host membership | Are the correct ESX hosts assigned to the cluster? | Inventory shows each intended host under the target cluster |
| Availability | Are DRS and HA configured for the service requirement? | Cluster settings and a planned operational validation |
| Networking | Do switch, uplink, VLAN, and VMkernel plans match the approved design? | Host connectivity and network path checks |
| Lifecycle | Do hosts comply with the selected image and supported components? | Image compliance and pre-check results |

### Validate the cluster before adding workloads

The cluster should pass configuration checks before production VMs are deployed. Confirm host membership, network connectivity, storage access, lifecycle compliance, and enabled availability features. Review the change window and make sure the application owner can test the service after deployment.

Validation should include both configuration evidence and a workload test. A cluster can show an enabled HA setting while the application still has an incorrect dependency or a recovery procedure that nobody has exercised. Keep the validation within the approved change plan and report any exception to the service owner.

## How it works in practice

The administrator prepares the portal cluster in a change window:

1. Confirm the workload domain, managing vCenter, cluster purpose, and participating ESX hosts.
2. Check that the host hardware, ESX versions, storage, and physical network meet the VCF design.
3. Use the intended vCenter inventory path to create the SDDC cluster.
4. Select the cluster image and the availability features required by the service.
5. Configure the distributed switch name and adapter mapping from the approved network design.
6. Review host configuration, network connectivity, storage paths, and image compliance.
7. Verify DRS and HA settings against the workload requirement and change plan.
8. Ask the application owner to validate the portal after its VMs are deployed.

If the cluster cannot meet a prerequisite, stop and update the change plan. Do not work around the problem by placing the workload on an unreviewed host or network.

:::predict The portal cluster ticket says HA and a distributed switch, but gives no host placement or network validation. What evidence should block workload admission?
Hold workload admission until host placement, consistent distributed switch connectivity, HA behavior, and cluster health are validated. The labels “HA” and “distributed switch” do not prove that the configured cluster meets the portal service requirements.
:::

:::warning Common pitfalls
- Creating a cluster in the wrong vCenter or datacenter. Confirm the inventory destination first.
- Enabling HA without defining what the application requires after a host failure. Include an application-level validation.
- Applying a distributed switch without checking physical uplinks and VLAN paths. Verify the network design on each host.
- Selecting an ESX image without checking compatibility and hardware components. Review image compliance before remediation.
- Adding workloads before confirming storage and network access. Validate paths before service deployment.
- Treating a completed wizard as proof of readiness. Review cluster checks and test the workload.
:::

:::exam-lens Exam focus
- Select cluster settings based on the workload and VCF design.
- Recognize the VCF 9 vCenter workflow for cluster creation and expansion.
- Distinguish DRS, HA, networking, and lifecycle configuration concerns.
- Decide whether a cluster is ready for workloads using validation evidence.
:::

## Summary

- Plan cluster membership and settings from workload requirements.
- In VCF 9, cluster creation and expansion use the intended vCenter workflow.
- Configure availability and distributed networking according to the approved design.
- Check the cluster image, hardware support, and host connectivity.
- Validate the cluster before deploying production workloads.
