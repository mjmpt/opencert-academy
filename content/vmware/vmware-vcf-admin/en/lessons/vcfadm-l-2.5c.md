---
id: vcfadm-l-2.5c
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.5]
title: "Provision and manage VKS workload clusters"
summary: "Use Supervisor services, Kubernetes images, namespace limits, and declarative cluster resources to manage VKS."
scenario: "A development team requests a three-node Kubernetes cluster for a release pipeline. The platform operator must choose an approved Kubernetes image, ensure the namespace can support the nodes, and provide a repeatable cluster definition for future updates."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/16/vmware-cloud-foundation-9-0-purpose-built-for-app-modernization/
    title: "VMware Cloud Foundation 9.0: Purpose-Built for App Modernization"
    checked: 2026-12-18
    expect: ["vks also supports csi", "standard kubernetes yaml manifests", "content libraries"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/12/11/simplifying-kubernetes-deployment-with-vmware-vsphere-kubernetes-service-quickstart/
    title: "Simplifying Kubernetes Deployment with VMware vSphere Kubernetes Service Quickstart"
    checked: 2026-12-18
    expect: ["kubernetes release images", "vks clusters use these images for their nodes", "deploy a vks cluster"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A development team requests a three-node Kubernetes cluster for a release pipeline. The platform operator must choose an approved Kubernetes image, ensure the namespace can support the nodes, and provide a repeatable cluster definition for future updates.

VKS is the Kubernetes workload service built on vSphere Supervisor. The operator provisions a workload cluster from the available Kubernetes release images and assigns it to a vSphere Namespace with configured compute, storage, and network boundaries. Developers then use standard Kubernetes APIs and tools to manage the cluster's workloads. Keep the platform provisioning lifecycle distinct from application deployment inside the resulting cluster.
:::

## What you need to know

### A workload cluster is a separate Kubernetes environment

Supervisor exposes a Kubernetes control plane through which authorized users can request VKS clusters. The Supervisor manages the underlying vSphere resources for the cluster. A VKS cluster has its own Kubernetes control plane and worker nodes. Application objects, deployments, services, and Kubernetes namespaces belong to that workload cluster, not to the Supervisor's infrastructure control plane.

This separation clarifies role ownership. The platform team selects the eligible cluster configuration, namespace quotas, network, storage policy, and Kubernetes release. The cluster administrator controls Kubernetes resources inside the cluster. A developer who can deploy a container inside the cluster does not necessarily have permission to change Supervisor configuration or vSphere infrastructure.

### Select a supported Kubernetes release image

VKS node images are provided through the Kubernetes Content Library. The subscribed library synchronizes images for Kubernetes releases, which the cluster deployment flow can use for control plane and worker nodes. Before submitting a cluster request, confirm the image is available and approved for the environment. The library's subscription and synchronization state determine what versions can be selected.

Do not treat an image tag as a complete compatibility check. Confirm the VKS release, Supervisor release, and required components according to the product release guidance. Change records should record the selected Kubernetes release and image. If the planned release is unavailable, resolve the library synchronization or approval issue instead of substituting an unreviewed image.

### Define the cluster and capacity boundary

The cluster request defines the desired Kubernetes version and cluster shape. Depending on the supported workflow, this includes control plane and worker node sizing, replica counts, network selection, and storage integration. Keep the requested shape within the vSphere Namespace quota. Include room for operations such as rolling updates or node replacement. A cluster that uses the entire quota at creation may not have enough capacity to replace a node safely.

Declarative cluster APIs allow the request to be stored, reviewed, and reapplied as code. The desired specification expresses the target state. The Supervisor and VKS controller reconcile vSphere resources to that desired state. Review the manifest before applying it, particularly the namespace, Kubernetes release, node count, and resource sizes. Changes to cluster resources should follow the same review process as infrastructure changes because they create or modify VMs and networked resources.

| Lifecycle input | What the operator confirms | Why it matters |
|---|---|---|
| Namespace | User permissions, quota, storage policies | Defines who owns the cluster and bounds resource consumption |
| Kubernetes release | Image available and release supported | Determines node software and upgrade path |
| Cluster shape | Control plane and worker sizing, replica count | Sets capacity and availability expectations |
| Network | Supervisor design and workload connectivity | Provides API, node, and application traffic paths |
| Storage | Namespace policy and persistent volume support | Enables claims for stateful applications |
| Manifest review | Target namespace and requested values | Makes changes auditable and repeatable |

### Keep the infrastructure and Kubernetes lifecycle aligned

Cluster creation is complete only when the VKS cluster reports healthy and its Kubernetes API is accessible to the authorized operator. Validate both the platform view and Kubernetes view. The vSphere administrator inspects the Supervisor and VM resources. The Kubernetes operator checks node readiness, system pods, and API responses. A control plane VM being powered on does not guarantee the Kubernetes cluster is ready.

For upgrades, identify the available target release and whether the cluster can move directly to it under supported upgrade rules. Ensure quotas and cluster capacity permit temporary or replacement resources. Review workload disruption expectations, application readiness, and persistent storage before starting. Monitor the control plane and worker nodes throughout the change. After upgrade, confirm the cluster version, node readiness, system components, and a representative application workload.

In VCF 9.1, the cited operational article describes decoupled Kubernetes lifecycle management, which can separate Kubernetes version changes from underlying platform updates. That behavior and workflow are release-specific. Do not infer the same upgrade interface or all version-skipping rules across every VCF or VKS release. Follow the compatibility and upgrade guidance for the installed version.

### Use Kubernetes integrations where workload needs require them

VKS supports the Kubernetes ecosystem and integrations such as Container Network Interface (CNI) and Container Storage Interface (CSI) plugins. CNI handles pod networking within a supported cluster design. CSI connects Kubernetes persistent volume requests to storage. The Supervisor's platform network and storage policies remain important, but application-level plugins may add separate components and lifecycle dependencies.

Before enabling an add-on or plugin, check its compatibility with the Kubernetes release and the VKS environment. Establish whether the operator or application team owns it. Record how it is installed, upgraded, and removed. Avoid installing multiple components that try to provide the same network or storage function without an approved design.

## How it works in practice

The release pipeline needs a VKS cluster with three worker nodes, an approved Kubernetes release, and persistent storage for a test database.

1. Select the development vSphere Namespace and verify that the operator has cluster provisioning permissions.
2. Check CPU, memory, and storage quotas for the control plane, three workers, and expected upgrade or replacement headroom.
3. Confirm that the subscribed Content Library has synchronized the approved Kubernetes release image.
4. Review the cluster request or manifest for the intended namespace, release, node shape, network, and storage assumptions.
5. Submit the request through the supported Supervisor workflow and monitor provisioning until the VKS API is available.
6. Use Kubernetes tooling to confirm node readiness and system workloads. Use the vSphere Client to correlate VKS nodes with their backing VM resources.
7. Create a test PersistentVolumeClaim using an approved storage class. Confirm the claim binds and that the test workload can mount the volume.
8. Save the manifest and record the release, namespace, cluster status, node state, and storage validation in the change record.

For an update, first verify the target release image and supported source-to-target path. Check quota and available capacity before editing the desired version. Apply the reviewed change, watch node replacement or rolling behavior, and verify application health after reconciliation. If a node fails to become ready, pause further updates and inspect the node condition, VM health, network path, and storage attachment before proceeding.

:::predict A VKS workload has a pending persistent volume while the Supervisor reports Running. What is the next useful diagnostic boundary?
Inspect the claim and storage class or policy from the Kubernetes side, then correlate with the Supervisor and vSphere storage evidence. A Running Supervisor only establishes a control-plane signal. It does not prove that the VKS cluster, namespace storage mapping, backing capacity, or application is healthy.
:::

:::warning Common pitfalls
- Confusing Supervisor control plane resources with the VKS cluster's own control plane and worker nodes.
- Requesting a Kubernetes release whose node image is not synchronized or approved.
- Using all namespace quota at initial creation and leaving no room for node replacement or upgrade.
- Treating a powered-on node VM as proof that Kubernetes reports the node Ready.
- Upgrading without checking release compatibility, application disruption, or persistent volume behavior.
- Installing CNI or CSI components without checking version compatibility and ownership.
- Making cluster changes manually without preserving the declarative desired state.
:::

:::exam-lens Exam focus
- Explain how Supervisor provisions VKS workload clusters from supported release images.
- Identify namespace, quota, cluster shape, network, and storage inputs.
- Validate VKS cluster health through both vSphere and Kubernetes views.
- Plan cluster updates using release compatibility, quota headroom, and workload checks.
:::

## Summary

- VKS workload clusters have Kubernetes control planes separate from the Supervisor control plane.
- Content Library availability determines which node images are available for provisioning.
- Namespace quotas and cluster shape govern resource use and lifecycle headroom.
- Validate API access, node readiness, system workloads, and storage after provisioning or upgrades.
- Treat add-on and upgrade procedures as release-specific and preserve desired cluster state.
