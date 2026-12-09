---
id: aiio-l-1.1
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.1]
lang: en
title: "The NVIDIA software stack for AI environments"
summary: "Explain how CUDA, drivers, libraries, frameworks, containers, and management tools layer together in an AI environment."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/learn/certification/ai-infrastructure-operations-associate/
    title: "NVIDIA AI Infrastructure and Operations Associate certification (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "data center"]
  - url: https://docs.nvidia.com/dgx/
    title: "NVIDIA DGX Documentation (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["gpu", "training", "data center", "power"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A platform ticket arrives after a training container that ran last week now fails with a library version error on a rebuilt node. The application team blames the framework, the systems team blames the driver, and neither side has recorded which layers are installed. You must produce a layer diagram for the node, name the owner of each layer, and state which reinstall or version change is safe before the next job window.

## What you need to know

### Core ideas for this decision


**The GPU driver**: The NVIDIA driver exposes the GPU to the operating system and provides the kernel modules and user space libraries that higher layers call. It must match the kernel and the CUDA compatibility expectations of the installed software, and a mismatch usually appears low in the stack rather than inside application code. Check driver state before changing frameworks or containers.

**CUDA**: CUDA is the parallel computing platform and programming model that lets code target NVIDIA GPUs, including the runtime, compiler, and mathematical libraries. Applications rarely call the driver directly; they call CUDA libraries that sit above it, which is why a CUDA version error can look like an application error. Place CUDA between the driver and frameworks.

**Libraries and frameworks**: cuDNN, NCCL, TensorRT, and similar libraries provide optimised kernels and collective operations, while frameworks such as PyTorch and TensorFlow build models on top of them. An error naming a library usually points to version pairing in this layer rather than to hardware failure. Pair framework, library, and CUDA versions together.

| Layer | Example | Failure it usually explains |
|---|---|---|
| Driver | Host kernel driver | Device invisible or driver mismatch |
| Compute platform | CUDA runtime | Compiled extension fails to load |
| Libraries | cuDNN, NCCL, TensorRT | Wrong kernel or collective error |
| Framework | PyTorch, TensorFlow | API or model code error |
| Container toolkit | nvidia-ctk runtime | GPU not passed into container |
| Management | nvidia-smi, DCGM | State unknown or misread |

### How the pieces fit together

**Containers and NVIDIA Container Toolkit**: Containers package the application and its user space libraries, while the container toolkit connects the container to the host driver and GPU devices. The container does not carry its own kernel driver, so host and image versions must be compatible even though the image looks self contained. Treat the host driver as shared infrastructure for containers.

**Management and observability tools**: Tools such as nvidia-smi, DCGM, and cluster managers sit beside the runtime stack and report device state, health, and tenancy. They do not train models, but they prove which layers are actually present and whether a fault belongs to hardware or software. Use management tools to read stack state before changing it.

Work in a fixed order: confirm the symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because AI infrastructure reports different layers at once. A GPU can be present yet unused, a pod can be ready yet the training job can still fail, and a switch port can be up while the fabric route is wrong. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a driver setting that is not saved, a MIG profile that is not requested by the workload, or a route present only in one node will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the other GPUs in the node, the other jobs in the queue, or the other tenants on the same fabric.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

On the rebuilt node, record the driver and device facts first, then check whether the toolkit compiler is even on this host. All four commands are read only.

```bash
nvidia-smi
nvidia-smi --query-gpu=name,driver_version,memory.total --format=csv
nvcc --version 2>/dev/null || echo toolkit-not-in-path
ctk --version 2>/dev/null || nvidia-ctk --version 2>/dev/null || echo toolkit-check-skipped
```

The first two lines separate hardware presence from driver reporting: the device name and driver version in the query output are the facts to record in the ticket. The compiler check often fails on a runtime node even when CUDA libraries are present inside a container, which is a useful reminder that the host path and the container contents are different layers. If the driver query succeeds but the job still fails, the investigation moves up to library pairing or container device injection rather than driver reinstall. If the query fails, no framework change higher in the stack will help until the driver layer is repaired. Writing those two branches into the ticket prevents a long detour into application code when the lower layer is the one that moved.

## Common pitfalls

- **Blaming the framework for a driver fault.** A device that nvidia-smi cannot see will not be fixed by changing Python packages.
- **Assuming the container carries the driver.** Containers use the host driver through the toolkit, so host upgrades affect every image.
- **Checking only the Python error.** Library version errors usually name the paired CUDA or cuDNN release that must be matched.
- **Treating the compiler as the runtime.** nvcc may be absent on a node that still runs compiled workloads correctly.
- **Reinstalling everything at once.** Change one layer, rerun the same query, and record which layer moved.

## Exam focus

- For the nvidia software stack for ai environments, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- The GPU driver: Check driver state before changing frameworks or containers.
- CUDA: Place CUDA between the driver and frameworks.
- Libraries and frameworks: Pair framework, library, and CUDA versions together.
- Containers and NVIDIA Container Toolkit: Treat the host driver as shared infrastructure for containers.
- Management and observability tools: Use management tools to read stack state before changing it.
