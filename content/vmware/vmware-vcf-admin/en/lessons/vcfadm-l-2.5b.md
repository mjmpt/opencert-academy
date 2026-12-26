---
id: vcfadm-l-2.5b
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.5]
title: "Prepare and activate vSphere Supervisor"
summary: "Validate compute, network, storage, and content prerequisites before provisioning Supervisor."
scenario: "A change window is booked to enable Supervisor on a workload cluster. The operator has a storage policy and IP spreadsheet but has not checked cluster services, load balancing, or the Content Library. A failed activation would consume the window and delay a VKS pilot."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2026/08/13/operationalizing-vmware-cloud-foundation-control-plane-for-kubernetes-workloads/
    title: "Operationalizing VMware Cloud Foundation Control Plane for Kubernetes Workloads"
    checked: 2026-12-18
    expect: ["vSphere ha and drs enabled", "supported load balancer", "subscribed content library"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/12/11/simplifying-kubernetes-deployment-with-vmware-vsphere-kubernetes-service-quickstart/
    title: "Simplifying Kubernetes Deployment with VMware vSphere Kubernetes Service Quickstart"
    checked: 2026-12-18
    expect: ["both must be enabled on the target cluster", "a storage policy", "management and workload networks"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A change window is booked to enable Supervisor on a workload cluster. The operator has a storage policy and IP spreadsheet but has not checked cluster services, load balancing, or the Content Library. A failed activation would consume the window and delay a VKS pilot.

Supervisor activation joins multiple infrastructure dependencies. Validate compute readiness, storage policy, network design, load balancing, and Kubernetes image availability before starting the workflow. The exact wizard and supported design depend on the VCF release and selected networking stack. A quickstart wizard introduced in VCF 9.1.2 has a narrower scope than the advanced Supervisor workflow. Treat wizard steps and labels as release-specific, while validating the underlying design inputs for every activation.
:::

## What you need to know

### Compute prerequisites

Select the vSphere cluster that will host Supervisor and verify that vSphere HA and DRS are enabled. The cited VKS Quickstart workflow specifies DRS in Fully Automated mode. These services support placement and recovery of Supervisor and workload VMs. Check cluster compatibility, available CPU and memory, host connectivity, and any maintenance state. A cluster with insufficient headroom may pass early configuration checks and fail later during control plane placement or workload provisioning.

Confirm that the selected hosts have consistent networking and can reach the required management endpoints. If the design spans zones, validate the zone mapping and capacity distribution. Supervisor activation is a cluster-level platform change, so the change record should identify the target cluster and its scope. Do not select a cluster only because it has spare resources today. Confirm that it is the intended production or pilot boundary.

### Storage policy and capacity

Select a supported storage policy for Supervisor control plane disks. The policy must be available to the target cluster and have enough capacity for the control plane and expected workload use. VKS workload storage also depends on the storage policies exposed to the vSphere Namespace. Validate the datastore health, policy compliance, capacity, and failure-domain design before activation.

Storage requirements include more than a successful policy selection. A policy can exist but be inaccessible to the target cluster, noncompliant on a datastore, or too constrained to satisfy placement. Check the actual policy compliance and available space. Where persistent Kubernetes volumes are planned, validate that the storage class and namespace policy allow claims to be provisioned. Leave capacity for normal growth and lifecycle operations.

### Network and load-balancing prerequisites

Choose the supported Supervisor network stack. VCF networking with VPC and a vSphere Distributed Switch path have different configuration inputs and capabilities. The selected management and workload networks need defined port groups or VPC constructs, IP ranges, masks, and gateways. Confirm that addresses are unique and routable where required. Reserve addresses for control plane and service endpoints according to the selected design.

The VCF 9.1.2 VKS Quickstart supports vSphere Distributed Switch networking with Foundation Load Balancer (FLB). For NSX-based networking, the cited article directs administrators to the advanced Supervisor deployment workflow. Do not apply a quickstart's restrictions to every release or workflow. Check which wizard and load balancer integration applies to the actual VCF version.

Load balancing is a required design input for API and workload entry points. Confirm the supported load balancer, address pool, network reachability, and service mode. In VPC centralized connectivity, the service-mode matrix matters. VCenter Supervisor requires Centralized Active/Standby in the cited VCF 9 networking guidance. Ensure the upstream routes and firewall rules permit the necessary control plane communications.

### Content Library and Kubernetes images

The VKS cluster needs a Content Library to provide Kubernetes node images. The VKS Quickstart article shows a subscribed library synchronized with release images such as Ubuntu and Photon OS. Validate that the selected library is reachable, subscribed to the intended depot or source, and has synchronized images for the planned release. A library object without usable templates does not satisfy the cluster deployment dependency.

Plan the Kubernetes version and image lifecycle before users request clusters. Confirm which releases are available, how the library synchronizes updates, and who approves a version change. In environments without direct internet access, the repository or image distribution design requires additional preparation. Verify the supported air-gapped procedure for the product release before the change window.

| Dependency | Pre-activation check | Evidence before workload use |
|---|---|---|
| Compute | HA/DRS state, compatible hosts, capacity, and maintenance status | Cluster health and available placement resources |
| Storage | Policy availability, compliance, and free capacity | Supervisor policy selected and namespace policy usable |
| Network | Management/workload paths, address ranges, gateways, and routes | No overlap, endpoint reachability, and selected stack supported |
| Load balancing | Compatible integration, service mode, and address pool | API endpoint address and backend path are provisioned |
| Content Library | Subscription and image synchronization state | Node image for the selected Kubernetes release is visible |

## How it works in practice

For a VKS pilot, the operator will enable Supervisor on a four-host workload cluster, use a vSAN storage policy, assign static control plane IPs, and provide VDS workload networking.

1. Verify vSphere HA and DRS are enabled and that DRS is in Fully Automated mode for the documented Quickstart path.
2. Check cluster health, host connectivity, CPU and memory headroom, and planned maintenance state.
3. Confirm the vSAN policy is available to the cluster, compliant, and has enough capacity for control plane disks and pilot workloads.
4. Record management and workload networks, static address ranges, subnet masks, gateways, and required DNS. Check for overlap with existing networks and address pools.
5. Confirm the selected workflow and release support the intended network stack and load balancer. For the VCF 9.1.2 Quickstart, use VDS with FLB. Select the advanced workflow for the documented NSX-based case.
6. Validate the subscribed Content Library and verify that it contains node images for the intended Kubernetes release.
7. Start the activation and monitor each configuration condition. Wait for the Supervisor status to become Running and record its API server address.
8. Before creating a workload cluster, check that the library image, namespace policy, network path, and load-balancer pool are all available to the consumer.

If activation remains in Configuring, inspect the failing condition in the Supervisor summary before retrying. Map the failure to its dependency: compute zone or cluster health, storage policy, network/IP configuration, load-balancer reachability, or library/image availability. Correct the specific issue and re-run validation. Avoid changing unrelated settings because this obscures which prerequisite failed.

:::predict A developer requests a new VKS cluster and a VM in the same project namespace. Does that request require separate platform governance for each workload type?
Not necessarily. The described Supervisor model can expose Kubernetes and virtual machine resources in the same namespace and management fabric. Validate the namespace permissions, quotas, storage, and network policy for both resource types. Shared governance does not mean unrestricted access or identical resource behavior.
:::

:::warning Common pitfalls
- Starting activation before checking HA, DRS, cluster capacity, and host connectivity.
- Selecting a storage policy without validating compliance and capacity on the target cluster.
- Reusing an IP range that overlaps host, management, workload, or service networks.
- Assuming every Supervisor workflow supports the same network stack and load balancer.
- Following the VCF 9.1.2 Quickstart workflow for an NSX-based design, even though its quickstart supports VDS with FLB.
- Treating a Content Library object as ready without confirming it has synchronized node images.
- Declaring activation complete before the Supervisor reports Running and an API endpoint is available.
:::

:::exam-lens Exam focus
- Identify compute, network, storage, load-balancer, and Content Library prerequisites.
- Prepare management and workload address details before activation.
- Match the activation workflow to the product release and selected network stack.
- Validate Supervisor health and API availability after activation.
:::

## Summary

- Supervisor activation depends on a healthy cluster, HA/DRS, usable storage policy, networks, load balancing, and Kubernetes images.
- VCF release and wizard selection affect supported network and load-balancer options.
- The VCF 9.1.2 Quickstart uses VDS networking with FLB. NSX networking uses the advanced workflow.
- Verify the Supervisor reaches Running and exposes its API before creating VKS workloads.
