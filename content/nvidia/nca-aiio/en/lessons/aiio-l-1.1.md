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

:::brief Scenario
A platform ticket arrives after a training container that ran last week now fails with a library version error on a rebuilt node. The application team blames the framework, the systems team blames the driver, and neither side has recorded which layers are installed. You must produce a layer diagram for the node, name the owner of each layer, and state which reinstall or version change is safe before the next job window.
:::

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

## How it works in practice

On the rebuilt node, record the driver and device facts first, then check whether the toolkit compiler is even on this host. All four commands are read only.

```bash
nvidia-smi
nvidia-smi --query-gpu=name,driver_version,memory.total --format=csv
nvcc --version 2>/dev/null || echo toolkit-not-in-path
ctk --version 2>/dev/null || nvidia-ctk --version 2>/dev/null || echo toolkit-check-skipped
```

The first two lines separate hardware presence from driver reporting: the device name and driver version in the query output are the facts to record in the ticket. The compiler check often fails on a runtime node even when CUDA libraries are present inside a container, which is a useful reminder that the host path and the container contents are different layers. If the driver query succeeds but the job still fails, the investigation moves up to library pairing or container device injection rather than driver reinstall. If the query fails, no framework change higher in the stack will help until the driver layer is repaired. Writing those two branches into the ticket prevents a long detour into application code when the lower layer is the one that moved.

:::warning Common pitfalls
- **Blaming the framework for a driver fault.** A device that nvidia-smi cannot see will not be fixed by changing Python packages.
- **Assuming the container carries the driver.** Containers use the host driver through the toolkit, so host upgrades affect every image.
- **Checking only the Python error.** Library version errors usually name the paired CUDA or cuDNN release that must be matched.
- **Treating the compiler as the runtime.** nvcc may be absent on a node that still runs compiled workloads correctly.
- **Reinstalling everything at once.** Change one layer, rerun the same query, and record which layer moved.
:::

:::exam-lens Exam focus
A driver version describes the host. An image digest identifies packaged software. If only one image fails on that host, compare the library and framework versions the application actually loads before proposing a fleet driver change.
:::

### Incident evidence: isolate the compatibility boundary

The rebuild ticket contains three useful observations. The host reports the expected GPU model and a driver version, the image digest differs from last week, and the application log names a missing CUDA library symbol. These facts support more than one story. A host driver regression could break applications, an image rebuild could have changed the CUDA user space libraries, and a framework dependency could have selected a different extension. The GPU being visible makes a hardware disappearance less likely, but it does not prove that the loaded user space stack is compatible.

Compare the old and new image digests and inspect package or build manifests for the framework, CUDA runtime, and relevant libraries. Then compare the host driver reported by the same read only command on both nodes. If the driver is stable while only the image digest and library set changed, the image is the leading explanation. If the driver changed at the same time, reproduce with the previously approved image on a canary node before assigning cause. Do not infer the installed toolkit from `nvcc` alone. Runtime images can contain CUDA libraries without the compiler, and a host compiler version is not a complete account of container runtime compatibility.

The resolution should follow the evidence boundary. Pin the known compatible image and test the actual application path in a controlled job. If the host driver is outside the documented compatibility range, plan a host change through normal maintenance because that driver is shared by every container on that node. If the application alone loaded an incompatible extension, rebuild the image with a matched framework and library set. Record image digest, driver version, command output, and job result so the next rebuild has a comparison point. A successful `nvidia-smi` proves device discovery, not that every library call will succeed.

:::predict The rebuilt node reports the same GPU model and driver version as its peer, but only the new container image fails with an undefined CUDA library symbol; the image digest changed and the prior image still runs on the same host. Which layer should the operator investigate first, and what controlled check will distinguish it?
Investigate the image’s framework and CUDA user space library pairing first. Compare the old and new image manifests, then run the same minimal application check with the pinned prior image on that host. Stable host driver evidence and success from the prior image localize the change to the rebuilt image.
:::

## Summary

- The GPU driver: Check driver state before changing frameworks or containers.
- CUDA: Place CUDA between the driver and frameworks.
- Libraries and frameworks: Pair framework, library, and CUDA versions together.
- Containers and NVIDIA Container Toolkit: Treat the host driver as shared infrastructure for containers.
- Management and observability tools: Use management tools to read stack state before changing it.
