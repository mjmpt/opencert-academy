---
id: cka-l-5.1b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-5.1]
lang: en
title: "Node incidents in practice: pressure, eviction, and recovery"
summary: "Handle memory and disk pressure evictions, recover nodes, and verify workloads reschedule correctly."
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/
    title: "Node-pressure Eviction (Kubernetes)"
    checked: 2026-12-23
    expect: ["node-pressure eviction", "Pod Priority"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/
    title: "Logging Architecture (Kubernetes)"
    checked: 2026-12-23
    expect: ["Log rotation"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/safely-drain-node/
    title: "Safely Drain a Node (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["--ignore-daemonsets", "kubectl uncordon"]
  - url: https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/crictl/
    title: "Debugging Kubernetes nodes with crictl (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["crictl ps -a"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Local storage on a worker is under pressure
Several report Pods disappeared from `worker-east-2` during a busy import window. New replicas started elsewhere, but the worker still reports DiskPressure. A separate service logs an `OOMKilled` restart on a different node. Identify the node-level condition, the resource signal that reached the threshold, and the recovery checks for each workload. The similar timing does not establish a common trigger.
:::

## Read the eviction signal before choosing a remedy

The kubelet monitors signals including available memory, filesystem space, free inodes and available process IDs. The [Kubernetes node-pressure eviction reference](https://v1-37.docs.kubernetes.io/docs/concepts/scheduling-eviction/node-pressure-eviction/) explains how a threshold can trigger resource reclamation and eventual Pod eviction. DiskPressure can result from low free bytes or low free inodes. A filesystem holding many small files can run short of inodes before the space report looks full. Check both readings for the filesystem that holds the relevant runtime data, logs, or local volumes. Verify its mount and use the node's approved diagnostics.

A pressure condition is different from the outcome of an individual container restart. If a container's last termination reason shows `OOMKilled`, inspect its limits and workload behavior together with node memory evidence. A container-level limit can lead to this status without a Node MemoryPressure condition. By contrast, a Pod whose status reports eviction during kubelet resource pressure was terminated as a Pod. A controller can replace it with a new Pod. The recreated Pod has its own identity, and its absence of restarts does not prove that the original problem disappeared.

| Observation | Evidence to collect | Typical owner of the remedy |
|---|---|---|
| DiskPressure and low free bytes | Filesystem, runtime storage, images, logs and volumes | Node or workload operator |
| DiskPressure and low free inodes | Mount and source of unexpected small files | Node or workload operator |
| MemoryPressure and evicted Pods | Node availability, Pod usage and requests, and eviction event | Capacity and workload owner |
| Container last state `OOMKilled` | Container limit, last state, and usage before the restart | Workload owner with node operator if other workloads are affected |
| Ready again but still unschedulable | Saved cordon state and the maintenance ticket | Administrator returning capacity to service |

The kubelet attempts reclamation before evicting user Pods where possible. Its choices depend on filesystem layout. For example, reclaiming unused images addresses a dedicated image filesystem, while Pod logs can consume storage on another filesystem. Inspect the location with evidence before choosing a cleanup or rotation change. The [Kubernetes logging architecture](https://v1-37.docs.kubernetes.io/docs/concepts/cluster-administration/logging/#log-rotation) describes kubelet log rotation. Use local configuration and measured growth to verify whether rotation is active and sufficient. Kubernetes log rotation is separate from application files written into a volume.

The kubelet uses each candidate's usage relative to requests and Pod Priority when ranking many resource evictions. Quality of Service may help predict some memory cases. It is not the selection algorithm, and disk usage follows separate filesystem accounting. For inode or PID starvation the kubelet uses relative priority because those resources have no Pod requests. Check event history for a particular Pod instead of assuming that a Guaranteed Pod can never be evicted. If node pressure persists after moving an affected workload, the workload might not be the only consumer of the resource.

Compare the values with the node's configured eviction thresholds. A soft threshold requires the eviction signal to stay beyond the threshold over a configured grace period before the kubelet acts. A hard threshold has no associated grace period and can cause immediate Pod termination. Expected thresholds can differ between environments and between signals. Read the actual kubelet configuration and record which filesystem and threshold were involved. Changing an eviction threshold does not increase storage capacity, reduce retention, or address the source of growth. Confirm the application owner and node owner agree on the cause before deciding where to make a durable change.

## Inspect the saved state and the host independently

The following read-only checks build on the [Kubernetes cluster troubleshooting task](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/) and use ticket names. Read the Pod before evicted objects or events are removed from the API. On an authorized Linux node, the example host checks report available disk bytes and inodes for the known storage paths. Use your cluster's actual paths. The `crictl ps -a` form comes from [the official CRI debugging guide](https://v1-37.docs.kubernetes.io/docs/tasks/debug/debug-cluster/crictl/), and needs the approved local runtime endpoint configured.

```bash
kubectl describe node worker-east-2
kubectl -n reporting describe pod report-worker-7d9c
kubectl get pods -A --field-selector spec.nodeName=worker-east-2 -o wide
```

```bash
df -h /var/log /var/lib/kubelet
df -i /var/log /var/lib/kubelet
sudo crictl ps -a
```

A node path and a Pod data path can be backed by different mounts. Compare the filesystem identifiers in the two `df` reports. Inspect runtime paths only after identifying where the node records image or writable-layer usage. `crictl ps -a` lists containers and their current state, including exited containers; it does not measure storage consumption. A quiet container list cannot rule out log files or data on another mount.

## Select the next check

```oca-lab
{
  "id":"cka-l-5-1b-pressure-evidence",
  "type":"branch",
  "title":"Find the resource behind DiskPressure",
  "prompt":"The report worker is under DiskPressure. Work from the failing signal to a verified recovery.",
  "trademark":"Browser simulation based on Kubernetes documentation. Kubernetes is a trademark of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "start":"pressure",
  "nodes":{
    "pressure":{
      "prompt":"The node still has free space in bytes and reports DiskPressure. What should you check next?",
      "choices":[
        {"label":"Check free inodes on the runtime and log filesystems","next":"recovery","verdict":"best","outcome":"The log filesystem is short on inodes","explain":"DiskPressure covers both available bytes and free inodes. Locate the affected filesystem and identify which workload or process creates the files."},
        {"label":"Raise the Pod memory limit","verdict":"avoid","outcome":"The node still has the same disk condition","explain":"A container memory limit does not restore filesystem capacity or free inodes."}
      ]
    },
    "recovery":{
      "prompt":"The owner fixed the file rotation on the affected filesystem. What evidence proves recovery?",
      "choices":[
        {"label":"Recheck inode pressure, scheduling status and replacement readiness","verdict":"best","outcome":"The pressure is gone and the service is available","explain":"Verify enough filesystem headroom and the original condition disappearing. A Ready replacement behind the Service restores the workload path."},
        {"label":"Close the incident as soon as the cleanup command exits","verdict":"avoid","outcome":"Node and application recovery are unverified","explain":"The command result alone does not measure the node condition or workload behavior."}
      ]
    }
  }
}
```

## Bring capacity back after the underlying condition clears

If an approved maintenance window requires moving workloads, follow the [Kubernetes drain procedure](https://v1-37.docs.kubernetes.io/docs/tasks/administer-cluster/safely-drain-node/) and review PodDisruptionBudgets, DaemonSets and data on local or ephemeral volumes first. Draining through the Eviction API is distinct from the kubelet's pressure eviction. A PodDisruptionBudget can limit voluntary drain disruption. It does not prevent an involuntary node-pressure eviction.

For the report workload, recheck free inodes and the pressure condition after the file rotation change. Observe a new sampling interval at expected load before returning the node. If it was cordoned, uncordon when authorized, then check whether replacement Pods scheduled and became Ready on suitable workers. Trace the healthy endpoint through the Service and confirm a representative request. For the memory-related restart, independently verify that the container no longer reaches its limit and confirm that the revised settings still fit the node's allocatable resources.

Recover with the smallest approved change that restores sustained capacity. If diagnostic logs occupy the pressured filesystem, confirm the required incident retention and the forwarding destination before changing rotation. If a batch application is writing disposable intermediate files, verify the paths and ownership with that team. Local temporary volumes and persistent claims have different lifecycles. Treat cleanup of data used by the current workload as an application operation, and verify any restoration outside the affected worker if it is still unstable. Capture the free-byte and inode readings both before and after the change so the ticket can show the difference under comparable load.

In this incident, the disks and the memory restart have separate completion criteria. The pressured node should stay within bounds while processing new input. The restored reporting replicas should read their dependencies and return a valid result. For the other service, use the container's new state and a representative request volume to verify that the limit and request values do not produce a repeat termination or a placement problem. This separation prevents a healthy node listing from hiding a continued failure on the second workload.

:::exam-lens Distinguish node pressure from a container limit
Identify the resource and the actual signal. Verify eviction or restart using Pod details, restore capacity under the applicable maintenance procedure and prove application readiness separately.
:::
