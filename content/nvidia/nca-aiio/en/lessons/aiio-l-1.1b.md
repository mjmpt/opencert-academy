---
id: aiio-l-1.1b
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.1]
lang: en
title: "NVIDIA software stack: runtimes, containers, and compatibility"
summary: "Decide how host drivers, container images, and application runtimes must be paired so AI jobs start portably."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/learn/certification/ai-infrastructure-operations-associate/
    title: "NVIDIA AI Infrastructure and Operations Associate certification (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "data center"]
  - url: https://kubernetes.io/docs/concepts/workloads/pods/
    title: "Pods (Kubernetes Documentation)"
    checked: 2026-12-09
    expect: ["kubernetes", "gpu", "memory"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A research team promotes a container image from a developer workstation to a shared cluster and the image starts, yet GPU calls inside it return no device found. The image worked locally because the workstation injected devices through a different runtime setting. The cluster team must explain driver compatibility, image contents, and the toolkit configuration that decides whether GPUs appear inside the container, then prove the fix with a short test job.

## What you need to know

### Core ideas for this decision


**Driver compatibility model**: The host driver must be new enough for the CUDA release that the container expects, because the container brings user space libraries while the host supplies the kernel side. Compatibility is therefore a pairing decision, not a property of the image alone. Record host driver and image CUDA expectations together.

**Image contents versus host contents**: A training image typically contains the framework, Python packages, and CUDA user space libraries, but not the host kernel driver. Files copied into the running container do not change the host modules that actually drive the device. List what lives in the image and what lives on the host.

**Container toolkit injection**: The NVIDIA Container Toolkit discovers GPUs on the host and presents the selected devices and driver libraries inside the container. If the runtime is not configured, the container starts normally with no GPU visible, which makes this a silent configuration failure rather than a crash. Verify device visibility inside the container, not container startup alone.

| Object | Lives where | Changed by |
|---|---|---|
| Kernel driver | Host | Host package update |
| CUDA libraries | Image and host tools | Image build or host toolkit |
| Framework | Image | Image build |
| GPU devices | Host, injected | Toolkit and device plugin |
| Job request | Orchestrator | Pod or batch specification |

### How the pieces fit together

**Runtime selection in orchestrators**: Kubernetes device plugins and runtimes advertise GPU resources to the scheduler, so a job can request GPUs only when the node plugin is healthy. The application image, the runtime class, and the node plugin must all agree before allocation succeeds. Check node plugin health when pods stay pending.

**Version pinning and upgrades**: Pinning a known good driver, toolkit, and image combination prevents surprise breakage, and upgrades should be tested on one node before fleet rollout. A driver upgrade is a host change that affects every container on the node at once. Upgrade one node, run a test job, then roll forward.

Start from the management plane the exam expects you to name correctly. Hardware, firmware, driver, container runtime, orchestrator, and application are related but they are not interchangeable, and each layer fails in its own way. When output disagrees, trust the layer closest to the symptom: check device state for a GPU symptom, check pod state for a scheduling symptom, and check fabric counters for a network symptom. Change one layer at a time, use the native tool for that layer, and avoid editing generated configuration directly when a command is provided to manage it.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

When you verify, look for three agreements: the submitted configuration says what you intended, the running system reports the same value, and the user visible behaviour matches the ticket. Many AI settings are read once at job start, so a correct file with a stale job looks broken until the job is resubmitted, while a running setting that was never saved looks fixed until the next allocation. Naming which of those three agreements failed tells you whether to edit, resubmit, or restart, instead of repeating the same command and hoping the output changes.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

Prove visibility at each layer in order: host device list, container device list, then scheduler view of the node. Stop at the first layer that disagrees.

```bash
nvidia-smi -L
docker run --rm --gpus all ubuntu nvidia-smi -L 2>/dev/null || echo no-docker-gpu-path
kubectl describe node node-01 | grep -i -A2 gpu || true
kubectl get pods -n training | head -n 20
```

If the host list works and the container list is empty, the fault sits in runtime injection rather than in the driver or the image code. If both lists work but the scheduler shows no GPU capacity, the device plugin or node labelling is the layer to repair. A local workstation success proves only the workstation pairing, because its runtime may inject devices by default while the cluster requires explicit configuration. The ticket should therefore record three separate results instead of one claim that GPUs are broken. That split lets the image owner, the platform owner, and the scheduler owner each fix the layer they own without rebuilding the others.

## Common pitfalls

- **Declaring the image broken from one environment.** The same image can succeed locally and fail on a cluster with different injection settings.
- **Testing only container startup.** A container can start with no GPU and fail later inside the application.
- **Upgrading the fleet driver at once.** A host driver change affects every running container on each node.
- **Ignoring the device plugin.** Scheduler pending states often mean the plugin never advertised the GPU.
- **Copying libraries into a running container as a fix.** That hides the pairing fault and disappears on reschedule.

## Exam focus

- For nvidia software stack: runtimes, containers, and compatibility, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Driver compatibility model: Record host driver and image CUDA expectations together.
- Image contents versus host contents: List what lives in the image and what lives on the host.
- Container toolkit injection: Verify device visibility inside the container, not container startup alone.
- Runtime selection in orchestrators: Check node plugin health when pods stay pending.
- Version pinning and upgrades: Upgrade one node, run a test job, then roll forward.
