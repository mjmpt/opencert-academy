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

:::brief Scenario
A workload review proposes replacing every CPU server with GPUs because a benchmark showed a large speedup on one model. The same review ignores the preprocessing service that spends its time waiting on disk and the scheduler that runs single threaded control logic. You must explain the architectural trade off in terms the budget holder can act on, workload by workload.
:::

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

### Reading evidence and choosing safely

#### Case review: the GPU benchmark did not predict the service

An analytics group benchmarks a matrix-heavy model on a GPU and records a large speedup. Management proposes moving a complete data pipeline to GPUs. In production, the pipeline includes file reads, parsing, irregular joins, a single-threaded scheduler, and a regular tensor operation. Only the last stage resembles the benchmark. The observed end-to-end gain is small, and the team suspects either a defective GPU or an inaccurate benchmark.

The defective-device explanation is plausible only if device telemetry or repeatable kernel results show errors or unexpected performance. The benchmark may also be accurate while answering a narrower question: how quickly a regular parallel operation runs once data is resident and prepared. A third explanation is that storage or parsing dominates elapsed time, so accelerator speed does little to total duration. Profiling stage time, host CPU use, input wait, and device utilization distinguishes these possibilities. A single aggregate duration cannot.

Suppose the GPU kernel completes quickly when supplied with prepared batches, but production traces show long input gaps and a busy CPU parser. The evidence resolves the disagreement: the GPU is doing its intended parallel work, while data preparation limits the pipeline. Moving the parser wholesale to the GPU is not automatically a remedy because branch-heavy parsing and irregular joins may map poorly to a throughput architecture. First improve the host-side input path or parallelize the suitable preparation work, then measure whether the regular tensor stage is still the dominant cost.

The CPU remains responsible for operating system work, orchestration, branching logic, and feeding devices. The GPU is a strong fit for many similar operations over data that can be processed in parallel, provided the working set and memory movement are considered. Grace-class host designs are relevant when host-to-device feeding and memory behavior are part of the node requirement, but a product name does not replace profiling. Amdahl-style reasoning gives the practical test: if the accelerated portion is only a small fraction of total runtime, even a dramatic kernel improvement has a limited end-to-end effect. Record stage timings before and after each change and retain the representative input so the next comparison is meaningful.

## How it works in practice

```oca-lab
{
  "id": "aiio-18-architecture-fit-branch",
  "type": "branch",
  "title": "Choose the stage to accelerate",
  "prompt": "Use measured stage behavior to assign work to suitable processors.",
  "start": "profile",
  "nodes": {
    "profile": {
      "prompt": "A model kernel is fast on a GPU, but production spends most elapsed time parsing files on a busy CPU. What should the change proposal target first?",
      "choices": [
        {"label": "Improve or parallelize the host input preparation, then remeasure device feeding and end-to-end stage time.", "next": "confirm", "verdict": "best", "outcome": "The measured pipeline bottleneck is addressed", "explain": "The kernel benchmark demonstrates device capability, while production traces identify parsing and input gaps as the current limit. A targeted host change tests that evidence."},
        {"label": "Move the entire pipeline to GPUs because the benchmark showed a large kernel speedup.", "verdict": "avoid", "outcome": "The proposal generalizes a narrow benchmark", "explain": "File parsing, branching, and irregular joins may not map to GPU throughput. The benchmark did not measure those stages, so a wholesale move lacks supporting evidence."}
      ]
    },
    "confirm": {
      "prompt": "After improving host preparation, device utilization rises, but the single-threaded scheduler remains a small share of total runtime. What should the team conclude?",
      "choices": [
        {"label": "Keep orchestration on the CPU, verify the end-to-end gain with the same representative input, and only investigate the scheduler if its measured share becomes material.", "verdict": "best", "outcome": "Processor roles follow the profile", "explain": "CPU control logic remains a good architectural fit, and the repeat measurement checks whether the actual pipeline improved without treating every host stage as a GPU candidate."},
        {"label": "Replace the scheduler with GPU code to eliminate all CPU work from the node.", "verdict": "avoid", "outcome": "A low-impact stage is prioritized without a case", "explain": "The scheduler is a small fraction of runtime and has sequential control behavior. Rewriting it adds complexity without evidence that it limits the service."}
      ]
    }
  }
}
```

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

:::warning Common pitfalls
- **Quoting a kernel speedup as a system speedup.** Unaccelerated stages cap the total gain.
- **Starving the accelerator.** Weak host feeding wastes expensive device capacity.
- **Forcing sequential logic onto GPUs.** Control code runs poorly on throughput oriented hardware.
- **Ignoring memory fit.** Work that thrashes device memory loses the bandwidth advantage.
- **Removing CPUs from the node design.** Orchestration, storage, and networking still need hosts.
:::

:::exam-lens Exam focus
Use the timeline to identify work that can run in parallel. A short GPU calculation followed by a long wait for the next prepared batch points to the host input path. Compare the time to decode and assemble a batch with the time to process it. Moving more arithmetic onto the GPU cannot recover time spent waiting for input. Verify the proposed change against full requests completed per second.
:::

## Summary

:::predict A GPU kernel is fast when given prepared batches, but production traces show long input gaps, saturated CPU parsing, and low device activity while waiting. Should the team move the whole pipeline to GPUs?
No. Improve or parallelize the measured host input preparation first, then repeat the same end-to-end profile. The benchmark supports GPU use for the regular kernel, but it does not show that branch-heavy parsing or irregular joins fit the GPU architecture.
:::

- CPU design goal: Keep control plane and preprocessing on CPUs.
- GPU design goal: Give regular parallel math to the accelerator.
- Memory systems: Check working set fit before expecting speedup.
- Host and device pairing: Size the host as part of the accelerator node.
- Workload fit test: Profile stages before moving work to GPUs.
