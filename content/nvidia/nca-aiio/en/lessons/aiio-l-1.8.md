---
id: aiio-l-1.8
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.8]
lang: en
title: "GPU and CPU architectures compared"
summary: "Compare CPU and GPU design goals, parallelism, memory, and appropriate workloads, including Grace and accelerator pairing."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/data-center/grace-cpu/
    title: "NVIDIA Grace CPU (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "cuda", "memory"]
  - url: https://www.nvidia.com/en-us/data-center/h100/
    title: "NVIDIA H100 Tensor Core GPU (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "memory"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A workload review proposes replacing every CPU server with GPUs because a benchmark showed a large speedup on one model. The same review ignores the preprocessing service that spends its time waiting on disk and the scheduler that runs single threaded control logic. You must explain the architectural trade off in terms the budget holder can act on, workload by workload.

## What you need to know

### Core ideas for this decision


**CPU design goal**: A CPU is optimised for low latency on general purpose sequential code, with complex control logic, deep caches, and strong single thread performance. Branchy logic, operating system work, and orchestration belong here even in an accelerator heavy cluster. Keep control plane and preprocessing on CPUs.

**GPU design goal**: A GPU is optimised for throughput on many parallel operations, with thousands of simpler cores and high memory bandwidth organised for regular data parallel work. The same design is inefficient for irregular sequential logic, which must be handed back to the host. Give regular parallel math to the accelerator.

**Memory systems**: GPUs pair compute cores with high bandwidth device memory sized for the active working set, while CPUs rely on larger cache hierarchies and system memory for capacity. Problems that fit device memory and stream predictably gain most from acceleration. Check working set fit before expecting speedup.

| Property | CPU | GPU |
|---|---|---|
| Optimised for | Latency and control | Throughput on parallel work |
| Core style | Fewer, complex cores | Many simpler cores |
| Memory strength | Capacity and cache hierarchy | Bandwidth to device memory |
| Best fit | Sequential and control logic | Regular data parallel math |

### How the pieces fit together

**Host and device pairing**: Accelerated nodes pair GPUs with capable CPUs that feed data, launch kernels, and handle networking and storage. A weak host can starve strong accelerators, which is why platforms such as Grace designs pair the host closely with the device. Size the host as part of the accelerator node.

**Workload fit test**: Amdahl style reasoning applies: accelerating one stage leaves the unaccelerated stages setting the total time. Profile the pipeline first, then accelerate the dominant parallel stage and keep the rest on suitable hardware. Profile stages before moving work to GPUs.

Good practice is to treat every change as a small experiment with a rollback thought through in advance. Note the current value before you touch it, prefer a dry run or a validation mode where the tool offers one, and keep a second terminal or session open when the change could affect running jobs. After the change, verify from a fresh shell rather than the shell that made the change, because cached environment, loaded libraries, and already open sessions can hide a mistake. Finish by confirming persistence across the expected restart path for drivers, services, and scheduled jobs.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Document the verification in plain terms that another administrator can audit. State the command, the relevant line of output, and the expected condition. Avoid copying a full screen of output into a ticket when a utilisation field, a counter, or a single log line proves the point. If verification fails, the next step is to narrow the layer again rather than widening the change. Repeated broad changes destroy the evidence you need and are a favourite trap in scenario questions.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The host commands record both sides of the node that the proposal compared as if only one side existed. The rule at the end is the decision the review needs recorded.

```bash
lscpu | grep -E 'Model name|CPU\(s\)|Thread'
nvidia-smi --query-gpu=name,memory.total,utilization.gpu --format=csv
cat <<'EOF'
rule: accelerate-the-dominant-parallel-stage-only
keep-on-cpu: scheduling, control, irregular preprocessing
EOF
```

The benchmark result in the ticket was real but scoped to one stage of one pipeline. Once the preprocessing and control stages stay on CPUs, total elapsed time improves by far less than the kernel speedup suggests. That is not an argument against GPUs; it is an argument for placing each stage on the architecture built for it. The same reasoning explains why accelerator nodes still ship with substantial CPUs and why removing the host side to save money reduces delivered accelerator throughput.

## Common pitfalls

- **Quoting a kernel speedup as a system speedup.** Unaccelerated stages cap the total gain.
- **Starving the accelerator.** Weak host feeding wastes expensive device capacity.
- **Forcing sequential logic onto GPUs.** Control code runs poorly on throughput oriented hardware.
- **Ignoring memory fit.** Work that thrashes device memory loses the bandwidth advantage.
- **Removing CPUs from the node design.** Orchestration, storage, and networking still need hosts.

## Exam focus

- For gpu and cpu architectures compared, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- CPU design goal: Keep control plane and preprocessing on CPUs.
- GPU design goal: Give regular parallel math to the accelerator.
- Memory systems: Check working set fit before expecting speedup.
- Host and device pairing: Size the host as part of the accelerator node.
- Workload fit test: Profile stages before moving work to GPUs.
