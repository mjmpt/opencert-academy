---
id: aiio-l-3.2b
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-3.2]
lang: en
title: "Orchestration in practice: containers, pods, and GPU allocation"
summary: "Operate GPU workloads through containers and Kubernetes: device requests, labels, probes, logs, and lifecycle troubleshooting."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/workloads/pods/
    title: "Pods (Kubernetes Documentation)"
    checked: 2026-12-09
    expect: ["kubernetes", "gpu", "memory"]
  - url: https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/
    title: "Configure Liveness, Readiness and Startup Probes (Kubernetes Documentation)"
    checked: 2026-12-09
    expect: ["kubernetes", "gpu", "memory"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A training pod stays pending with a GPU request while the node dashboard shows idle devices, and the replacement pod that finally runs cannot see the GPU it requested. The team toggles settings until one change appears to work. Your runbook must walk the allocation chain from pod specification to node plugin to container visibility, with the check that proves each link.
:::

## What you need to know

### Core ideas for this decision

**Pod as the scheduling unit**: Kubernetes schedules pods, which group one or more containers sharing a network namespace and lifecycle on one node. GPU requests belong in the pod specification for the container that needs the device, and the scheduler binds the request to a node that advertises it. Request GPUs per container in the pod spec.

**Device plugin advertisement**: The NVIDIA device plugin discovers node GPUs and advertises them as an extended resource the scheduler can allocate. A healthy dashboard with pending GPU pods usually means the plugin stopped advertising, not that devices vanished. Check plugin health when GPU pods pend.

**Container visibility**: Inside the container the toolkit presents the allocated devices, and the application uses the same nvidia-smi checks as on a bare node. Testing visibility inside the container separates scheduling success from application failure. Test device visibility inside the workload.

| Link in chain | Check | Fault it reveals |
|---|---|---|
| Advertisement | Node GPU resource | Plugin silently down |
| Allocation | Pod events | Quota or placement failure |
| Inspection | Container device list | Toolkit injection failure |
| Runtime | Application logs | Model or code failure |

### How the pieces fit together

**Probes and lifecycle**: Readiness, liveness, and startup probes tell the orchestrator when a container may receive traffic, when it is stuck, and when slow starting inference needs patience. Probe settings borrowed from web services can kill slow loading models, so thresholds must match model startup behaviour. Tune probes to model startup time.

**Logs and events as evidence**: Pod events explain scheduling and lifecycle decisions, while container logs explain application behaviour after placement succeeds. Reading events before logs prevents debugging application code for a placement fault. Read events first, then container logs.

## How it works in practice

Replace the pod placeholder with the actual pod name. The three commands walk the chain in order: scheduling evidence, device visibility inside the workload, then application output.

```bash
kubectl describe pod -n training TRAINING_POD | tail -n 40
kubectl exec -n training TRAINING_POD -- nvidia-smi -L
kubectl logs -n training TRAINING_POD --tail=50
```

The pending pod and the blind container are opposite ends of the same chain, and guessing at settings treats neither end properly. Events show whether the scheduler ever placed the pod and why, the in container device list shows whether allocation delivered a visible GPU, and logs only become relevant after both links pass. Probes join the chain at runtime, because a correctly placed but slow loading model can be restarted by thresholds tuned for fast web services. Recording which link failed assigns the fix to plugin, toolkit, specification, or application without churn.

### Worked diagnosis: follow one GPU request through the pod lifecycle

Suppose a synthetic training pod named `train-481-worker-0` remains Pending in namespace `training`. The node dashboard reports idle accelerators. Start with `kubectl describe pod` and inspect the Events section. A scheduling message about an unavailable extended resource or an unsatisfied placement requirement is evidence before the container starts. Application logs cannot explain a container that has not been placed. Check the pod specification for the GPU request on the container that performs the computation, then check whether the intended node advertises the resource through the device plugin.

If the pod is bound to a node and its container starts, move to the next link. Run `nvidia-smi -L` inside that workload context. A successful host-side listing is not enough: the container must receive the allocated device. If the in-container command returns no device, record the pod's node and device allocation and investigate the toolkit or plugin path with the platform owner. Do not increase the pod request or edit application code until the evidence shows a request or code problem. A GPU request is an allocation declaration, and visibility is a separate verification step.

Once the GPU is visible, inspect the container logs for model or training behavior. A model may take several minutes to load weights or initialize; a liveness threshold designed around a short web request could restart it during valid startup. Compare actual startup duration across representative runs with the startup and liveness probe configuration. A startup probe can allow initialization time before liveness checks begin. Readiness answers when the container should receive traffic, while liveness is about whether it should be restarted. Keep those decisions separate so a model that is not ready yet is not mistaken for a dead process.

For a concrete review, gather three pieces of evidence for the same pod: its scheduling events, the device list from inside the container, and timestamped startup logs. If Events show no placement, the scheduler, quota, node labels, and advertised resource are the likely owners. If placement succeeds but the container cannot see the requested GPU, inspect device plugin and toolkit delivery. If the device is visible and logs show a slow but progressing load before liveness restarts, tune the probe policy against measured startup behavior. If the container stays Ready and device visible but the application reports an allocation error, the job owner should inspect model size and application configuration.

After adjusting the responsible layer, resubmit or recreate the pod when the change affects its specification, and confirm the new pod's events and in-container visibility. Keep the old pod's evidence for comparison. Repeatedly deleting pods without recording their state removes the sequence needed to tell whether the failure moved from scheduling to runtime. A short incident note that names the first failed link, its proof, and the owner prevents the next operator from repeating every check.

:::predict Evidence: the pod is scheduled and Ready, `nvidia-smi -L` inside the container lists the allocated GPU, but startup logs show model loading still in progress when liveness restarts the container. What should the operator check first?
Review liveness and startup probe thresholds against measured model loading time. Scheduling and in-container GPU visibility have passed, so changing device requests or restarting the scheduler would not address the observed startup lifecycle mismatch.
:::

:::warning Common pitfalls
- **Debugging app code for pending pods.** Scheduling evidence comes first.
- **Testing devices only on the host.** The workload sees what the container receives.
- **Borrowing web probe thresholds.** Model loading needs startup patience.
- **Restarting blindly.** Events explain restarts better than superstition.
- **Requesting GPUs at the wrong level.** The container that computes must carry the request.
:::

:::exam-lens Exam focus
Placement, device access and model readiness are separate checks. If startup repeatedly ends before weights finish loading, compare probe timing with measured initialization time. Keep traffic away from the replica until it can serve the intended request.
:::

## Summary

- Pod as the scheduling unit: Request GPUs per container in the pod spec.
- Device plugin advertisement: Check plugin health when GPU pods pend.
- Container visibility: Test device visibility inside the workload.
- Probes and lifecycle: Tune probes to model startup time.
- Logs and events as evidence: Read events first, then container logs.
