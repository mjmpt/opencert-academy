---
id: cka-l-1.2b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.2]
lang: en
title: "Managing worker nodes: labels, taints, and node lifecycle"
summary: "Join, label, taint, drain, and remove worker nodes as cluster membership changes."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-23
    expect: ["the command to bootstrap the cluster"]
  - url: https://www.cncf.io/certification/expert/cka
    title: "CKA (CNCF)"
    checked: 2026-12-23
    expect: ["Cluster Architecture, Installation & Configuration", "Troubleshooting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Maintenance ticket: retiring a failing worker without dropping service
Hardware monitoring flags memory errors on `worker-3`, which currently hosts several stateless API replicas, one DaemonSet logging agent, and a single standalone maintenance Pod. A replacement node, `worker-4`, is racked and ready to join the cluster for a dedicated GPU workload pool. You need to remove `worker-3` safely while honoring PodDisruptionBudgets, clean up both the Kubernetes Node object and host state, join `worker-4`, and label and taint it so only approved GPU workloads schedule there.
:::

## Joining workers ties together host identity and API objects

Adding a worker node to a `kubeadm` cluster creates a tight link between two sides: the `Node` object stored in etcd and the kubelet configuration and client certificates stored on the Linux host under `/etc/kubernetes/` and `/var/lib/kubelet/`. When a worker runs `kubeadm join`, its kubelet contacts the API server using the bootstrap token, verifies the CA hash, generates its own client certificate, and registers its Node object with capacity, allocatable resources, container runtime version, and topology labels.

Because node membership exists on both sides, deleting the Node object alone does not reset the host. The kubelet on that machine still holds old certificates and may attempt to reconnect or conflict with a future join. Always pair `kubectl delete node <name>` from the control plane with `sudo kubeadm reset` on the retired host when you intend to repurpose or re-enrol that machine.

## Labels direct scheduling toward matching hardware pools

Labels are key-value pairs attached to Node objects to advertise placement facts such as `topology.kubernetes.io/zone`, environment tier, storage speed, or GPU hardware. Workloads reference those labels through `nodeSelector` or `nodeAffinity` rules. Consistent labeling across every member of a node pool makes scheduling predictable and keeps specialized hardware available for the jobs that need it.

Use `kubectl label nodes` to add, overwrite, or remove labels:

```bash
kubectl label nodes worker-4 pool=gpu accelerator=nvidia-a100
kubectl label nodes worker-4 pool=gpu-prod --overwrite
kubectl label nodes worker-4 accelerator-
```

A trailing hyphen removes a label key cleanly. Notice that updating a node label does not evict Pods that are already running on that node. Labels guide future scheduling decisions made by `kube-scheduler`. Always double-check spelling against the exact key and value expected by your workload's `nodeSelector` before declaring the pool ready.

## Taints and cordon control who can land on a node

Where labels attract compatible workloads, taints repel incompatible ones. A taint has three parts: a key, an optional value, and an effect. Kubernetes supports three taint effects:

| Taint effect | Effect on new Pods without matching toleration | Effect on already running Pods |
|---|---|---|
| `NoSchedule` | Blocked from scheduling on the node | Kept running undisturbed |
| `PreferNoSchedule` | Scheduler tries to avoid the node if possible | Kept running undisturbed |
| `NoExecute` | Blocked from scheduling on the node | Evicted (immediately or after `tolerationSeconds`) |

To dedicate `worker-4` strictly to GPU workloads, apply a taint such as `kubectl taint nodes worker-4 dedicated=gpu:NoSchedule`. Only Pods carrying a matching toleration can schedule there. Combining a taint with a label (`pool=gpu`) solves both sides of isolation: the taint keeps general Pods off the GPU node, and the label plus `nodeSelector` or `nodeAffinity` attracts GPU Pods onto it. Removing a taint uses the same trailing-hyphen syntax: `kubectl taint nodes worker-4 dedicated=gpu:NoSchedule-`.

Cordoning a node with `kubectl cordon worker-3` sets `spec.unschedulable: true` and causes the node controller to apply the `node.kubernetes.io/unschedulable:NoSchedule` taint. Existing Pods keep running, and new Pods stop arriving. Cordoning is the non-destructive first step for every maintenance window, hardware replacement, or OS patching cycle. When maintenance completes without retiring the node, `kubectl uncordon worker-3` clears `spec.unschedulable` and restores normal scheduling.

## Drain safely honors PodDisruptionBudgets and warns on bare Pods

After cordoning `worker-3`, evict its workloads cleanly using `kubectl drain`. Behind the scenes, `drain` ensures the node is cordoned and then calls the Kubernetes Eviction API for each Pod so voluntary disruption rules in any matching `PodDisruptionBudget` (PDB) are honored. Managed Pods owned by a `Deployment`, `StatefulSet`, or `ReplicaSet` are recreated on healthy peer nodes automatically.

Two flags appear in almost every real drain command:

- `--ignore-daemonsets` skips Pods managed by a `DaemonSet` (such as CNI agents, `kube-proxy`, or log shippers), because those Pods are pinned to every node and cannot simply move to another worker.
- `--delete-emptydir-data` allows draining Pods that mount local `emptyDir` volumes, warning you that ephemeral data inside those volumes will be discarded when the Pod terminates.

:::warning Read bare Pod warnings before passing force
If a node runs a standalone Pod not owned by any controller, `kubectl drain` refuses to evict it by default because nothing will recreate it once deleted. Passing `--force` deletes that Pod permanently. Check whether the standalone Pod is still needed or migrate it manually before proceeding.
:::

```bash
kubectl cordon worker-3
kubectl drain worker-3 --ignore-daemonsets --delete-emptydir-data
kubectl get pods -A --field-selector spec.nodeName=worker-3
kubectl delete node worker-3
```

Always check what remains on the drained node using `--field-selector spec.nodeName=worker-3`. Under normal conditions, only DaemonSet Pods (and static Pods if draining a control plane node) should still be listed there. Confirm that replacement Pods for drained Deployments and StatefulSets have reached `Ready` on healthy nodes before shutting down the retired host.

:::predict An operator runs `kubectl drain worker-3 --ignore-daemonsets` and sees the error `Cannot evict pod as it would violate the pod's disruption budget`. Should they immediately delete the Pod with `kubectl delete pod --force --grace-period=0`?
No. The PodDisruptionBudget is protecting minimum application availability while peer replicas are not yet ready. Wait for replacement replicas or investigate why available replicas are below the PDB threshold before overriding the budget.
:::

## Verify the replacement node end to end

Once `worker-3` is emptied and deleted from the API, run `sudo kubeadm reset` on that host and clean up residual CNI or `iptables` state as required by your CNI documentation if the machine will be reused. On `worker-4`, run the fresh `kubeadm join` command generated from the control plane, wait for `kubectl get nodes` to report `Ready`, apply its pool label and dedicated taint, and inspect the node summary with `kubectl describe node worker-4`.

Confirm four fields in the describe output: `Conditions` shows `Ready=True` with no memory, disk, or PID pressure; `Labels` contains your exact pool key and value; `Taints` shows your exact key, value, and effect; and `Allocatable` matches the expected CPU, memory, and GPU extended resources. A node that is `Ready` without its pool label or taint will still misplace workloads during the next scheduling wave.

As a final check, schedule a lightweight test Pod that matches the GPU node's `nodeSelector` and toleration, confirm it lands on `worker-4`, and verify a general Pod without that toleration refuses to place there. Removing the test Pod afterward leaves the cluster clean while proving both attraction and repulsion work as documented in the maintenance ticket. Record the drained Pod list, `kubectl get nodes --show-labels`, and `kubectl describe node worker-4` timestamps before closing the change record.

:::exam-lens Distinguish cordon, uncordon, drain, and taint effects
Expect live tasks asking you to mark a node unschedulable, drain workloads without deleting DaemonSets, verify Pods reschedule onto healthy nodes, or apply and remove a specific taint or label. Remember that `NoSchedule` only affects future placements, `NoExecute` evicts non-tolerating running Pods, and `kubectl drain` respects PDBs and blocks on bare Pods unless you acknowledge `--force`.
:::
