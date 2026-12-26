---
id: vcfadm-l-2.5d
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.5]
title: "Operate and troubleshoot Supervisor and VKS services"
summary: "Trace workload symptoms to Supervisor, namespace, cluster, networking, or storage layers."
scenario: "After a routine change, a VKS application cannot mount its persistent volume and the Kubernetes API responds slowly. The vSphere administrator sees the Supervisor as Running. The operations team must identify the failing layer and restore service without making unrelated platform changes."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2026/08/13/operationalizing-vmware-cloud-foundation-control-plane-for-kubernetes-workloads/
    title: "Operationalizing VMware Cloud Foundation Control Plane for Kubernetes Workloads"
    checked: 2026-12-18
    expect: ["dual-perspective visibility", "pods, services, and deployments using kubectl", "storage policies"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/16/vmware-cloud-foundation-9-0-purpose-built-for-app-modernization/
    title: "VMware Cloud Foundation 9.0: Purpose-Built for App Modernization"
    checked: 2026-12-18
    expect: ["cloud-native storage (cns)", "persistent volumes", "csi (container storage interface)"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
After a routine change, a VKS application cannot mount its persistent volume and the Kubernetes API responds slowly. The vSphere administrator sees the Supervisor as Running. The operations team must identify the failing layer and restore service without making unrelated platform changes.

Supervisor, VKS, and application health are related but separate signals. A Running Supervisor shows that its platform control plane is active. It does not prove that every VKS cluster, namespace resource, storage claim, network path, or application is healthy. Troubleshoot from the observed symptom through the relevant layer and compare vSphere-side evidence with Kubernetes-side status.
:::

## What you need to know

### Use two operational views

The vSphere administrator monitors Supervisor health, backing VM objects, namespace resource use, and infrastructure conditions. The Kubernetes operator uses `kubectl` or an approved interface to inspect cluster nodes, pods, services, events, and persistent volume claims. These views answer different questions. A healthy backing VM does not establish that the node joined Kubernetes. A Kubernetes pod error does not by itself identify a datastore failure.

Begin by recording the affected namespace, VKS cluster, node, workload, and time the symptom began. Compare that time with platform changes, cluster upgrades, storage policy changes, network changes, and application releases. Use symptoms to select the investigation layer rather than changing multiple subsystems at once.

### Diagnose API and node readiness

If the Kubernetes API is slow or unavailable, first identify whether the issue affects one workload cluster or multiple clusters. Check Supervisor status and the affected VKS control plane. Then inspect worker node readiness and recent cluster events. In vSphere, correlate each affected node with its VM health, host placement, and resource state. Check CPU and memory contention, datastore latency, host network connectivity, and recent placement or maintenance events.

If the control plane is healthy but one worker is NotReady, inspect that node's VM and host path before restarting the entire cluster. If nodes are Ready but application requests fail, examine pod state, service endpoints, DNS, policy, and the application itself. This narrows the issue to the smallest affected layer and limits unnecessary disruption.

### Diagnose storage claims and mounts

Kubernetes persistent volume claims are fulfilled through the storage integration between Kubernetes and vSphere. Cloud Native Storage (CNS) and CSI connect Kubernetes storage requests with vSphere storage. A claim may remain pending if the storage class or policy is unavailable, the namespace does not have access to the policy, capacity is insufficient, or the backing datastore is unhealthy.

Inspect the PVC status and events from Kubernetes. Verify the StorageClass, requested size, namespace permissions, and storage policy mapping. In vSphere, check policy compliance, datastore health, and available capacity. For a volume that is bound but will not mount, inspect node attachment, VM and host events, and the CSI component status. Avoid deleting a claim or volume until the data-retention and recovery implications are understood.

The data path includes several layers: application pod, PVC, CSI request, CNS provisioning, vSphere storage policy, and datastore. A Pending claim points toward provisioning, policy, or capacity. A bound claim with mount errors points toward attachment, node, or storage path. Use the event details to distinguish these conditions before making changes.

### Diagnose networking and service access

For connectivity symptoms, identify the source, destination, protocol, port, and expected route. Confirm the pod and node have the intended network configuration. Check the workload cluster's networking components and the Supervisor's selected network stack. Where VPC connectivity is used, follow the path through the VPC subnet, VPC gateway, Transit Gateway, and external connection as applicable. On a VDS design, validate the port group, VLAN, host uplinks, and upstream switch path.

For API or ingress access, check the relevant load-balancer endpoint, address pool, service health, and route advertisement. A reachable Kubernetes API does not prove that application ingress is healthy. Conversely, an application service failure may be isolated to an ingress controller or backend endpoint while nodes remain Ready. Compare service endpoints and load-balancer health with network policy and firewall evidence.

### Monitor resource boundaries and changes

Namespace quotas can prevent new nodes, pods, or volumes from being created. Inspect actual consumption and quota status before attributing a scheduling failure to a platform outage. Storage quotas and policies can affect persistent claims even when CPU and memory remain available. Track the difference between namespace limit, cluster capacity, and physical resource availability.

During a planned upgrade, establish a baseline for Supervisor, VKS cluster, nodes, storage claims, and application health. Monitor each layer while the change reconciles. If a node fails to return Ready or storage claims stop binding, pause the next operation and inspect the specific event and backing resource. Resume only after the condition is understood and service health has recovered.

| Symptom | First evidence | Likely layer to inspect |
|---|---|---|
| Supervisor not Running | Supervisor status and activation condition | Cluster prerequisites or Supervisor infrastructure |
| VKS API slow | Control plane and node conditions, resource contention | VKS control plane, host, or network |
| Worker NotReady | Kubernetes node condition and backing VM health | Node VM, host, network, or capacity |
| PVC Pending | Claim events, StorageClass, quota, policy compliance | Namespace storage, CSI/CNS, capacity |
| PVC bound but mount fails | Pod events, CSI status, node attachment | CSI, node, host, or datastore path |
| API works but app ingress fails | Service endpoints, load balancer, route and firewall | Ingress, service, network policy, or backend |

## How it works in practice

The application team reports that a database pod is pending because its claim will not bind. Other workloads remain available, and Supervisor reports Running.

1. Record the affected vSphere Namespace, VKS cluster, PVC, StorageClass, requested size, and first failure time.
2. Use Kubernetes events to determine whether the claim is waiting on provisioning, policy, quota, or capacity.
3. Check that the vSphere Namespace has the intended storage policy assigned and enough quota for the requested volume.
4. Verify the policy is compliant and the backing datastore has capacity and is healthy.
5. Inspect CSI component state and compare the PVC request with CNS and vSphere storage records.
6. Correct only the confirmed issue, such as assigning the intended namespace policy or freeing approved capacity.
7. Wait for the claim to bind, confirm the pod mounts the volume, and verify database health before closing the incident.
8. Record the root cause and evidence so the next change review can catch the same missing prerequisite.

If the claim is bound but the pod still cannot mount it, do not repeat the provisioning checks as if the claim were pending. Check node attachment and CSI events. If the mount succeeds but database requests fail, move to pod readiness, service endpoints, and application logs. Advance through the resource path one layer at a time.

:::predict After a routine change, API latency and a failed volume mount appear together. The Supervisor is Running. Should the team restart Supervisor services first?
No. Preserve the observed state and compare Kubernetes API and workload events with VKS cluster, namespace, and storage evidence. The failed mount points toward the storage path or claim, while API slowness may have another cause. Correlate timestamps and layer-specific health before making a broad control-plane change.
:::

```oca-lab
{
  "id": "vcfadm-25d-layer-health-branch",
  "title": "Triage API latency and a failed mount",
  "prompt": "Correlate the simultaneous symptoms without changing unrelated platform services.",
  "start": "symptom-scope",
  "nodes": {
    "symptom-scope": {
      "prompt": "After a routine change, a VKS application reports a failed persistent volume mount and slow Kubernetes API responses. Supervisor says Running. What is the first diagnostic action?",
      "choices": [
        {
          "label": "Capture timestamps and inspect Kubernetes events, the affected claim, and VKS health, then correlate them with Supervisor and vSphere storage evidence.",
          "verdict": "best",
          "outcome": "The symptoms are separated by layer and time",
          "explain": "A Running Supervisor is only one health signal. Claim and event evidence can isolate the mount path, while timestamp correlation helps determine whether API latency shares the same cause.",
          "next": "storage-followup"
        },
        {
          "label": "Restart Supervisor services immediately because both symptoms appeared together.",
          "verdict": "avoid",
          "outcome": "A broad restart can obscure the evidence",
          "explain": "The two symptoms may have separate causes, and the current status does not show a Supervisor failure. Preserve evidence and test the relevant layers before changing shared control-plane services."
        }
      ]
    },
    "storage-followup": {
      "prompt": "Kubernetes events show the claim is waiting for a volume, while other namespaces report normal API response times. What should the administrator examine next?",
      "choices": [
        {
          "label": "Change storage policy for every namespace and close the API issue because Supervisor is Running.",
          "verdict": "avoid",
          "outcome": "The scope is wider than the evidence supports",
          "explain": "A single affected claim does not justify changing all namespaces. Supervisor status also does not explain the API latency, which needs its own evidence and resolution."
        },
        {
          "label": "Trace the affected namespace’s storage policy and claim mapping to backing vSphere capacity and path health, keeping the API symptom separately tracked.",
          "verdict": "best",
          "outcome": "The volume evidence points to a scoped storage path",
          "explain": "The pending claim is direct evidence for the mount problem. Normal API response elsewhere weakens a platform-wide API failure explanation, so inspect the namespace storage path and retain a separate latency investigation."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- Treating Supervisor Running as proof that all VKS clusters and applications are healthy.
- Restarting the entire Supervisor or cluster before checking the affected node, claim, and events.
- Deleting a PVC or volume without checking data-retention and recovery implications.
- Assuming available CPU means storage quota and datastore capacity are also sufficient.
- Troubleshooting application ingress only from node status or Kubernetes API reachability.
- Changing network, storage, and role settings together, making the causal issue unclear.
- Continuing an upgrade while nodes or storage claims show unresolved errors.
:::

:::exam-lens Exam focus
- Use Supervisor, vSphere, and Kubernetes views to isolate the failing layer.
- Trace PVC provisioning through StorageClass, CSI/CNS, policy, and datastore.
- Distinguish control plane health, node readiness, and application service health.
- Verify quota and capacity before changing cluster or namespace configuration.
:::

## Summary

- Supervisor health does not guarantee every VKS cluster or application is healthy.
- Correlate Kubernetes events with vSphere VM, host, policy, and datastore evidence.
- PVC provisioning and volume mount failures occur at different points in the storage path.
- Trace network and ingress symptoms through the selected Supervisor network stack.
- Pause changes when the affected layer is unclear, and validate recovery before closure.
