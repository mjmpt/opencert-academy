---
id: aiio-l-3.4
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-3.4]
lang: en
title: "Virtualizing accelerated infrastructure"
summary: "Compare MIG, vGPU, and time slicing for sharing GPUs, with isolation, performance, and licensing considerations."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/datacenter/tesla/mig-user-guide/
    title: "NVIDIA Multi-Instance GPU User Guide (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["gpu", "mig", "memory", "kubernetes"]
  - url: https://docs.nvidia.com/vgpu/
    title: "NVIDIA Virtual GPU Documentation (NVIDIA Docs)"
    checked: 2026-12-17
    expect: ["gpu", "virtual", "hypervisor", "multiple virtual machines (VMs) to have simultaneous"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A platform team wants to pack small inference services and test jobs onto training GPUs without disturbing large runs. Proposals range from simply sharing devices to hardware partitioning, each with different isolation claims. Your decision note must compare MIG, vGPU, and time sliced sharing by isolation, performance predictability, and operational fit for each workload class.

## What you need to know

### Core ideas for this decision


**Time slicing sharing**: Time slicing lets several contexts share one GPU by alternating execution, which packs small bursty work with minimal setup. It offers the weakest isolation, because neighbours still contend for memory bandwidth and can disturb latency, so it suits trusted light tenants. Use time slicing for trusted light packing only.

**MIG hardware partitioning**: Multi Instance GPU divides a supported device into instances with defined compute and memory resources and hardware enforced isolation. MIG gives predictable shares for serving and small jobs, at the price of fixed profile shapes and reduced peak capacity per tenant. Use MIG when isolation and predictable shares matter.

**vGPU virtualization**: Virtual GPU software presents accelerated graphics and compute to virtual machines, with hypervisor managed sharing profiles and live migration style operations in supported stacks. It fits desktop, VDI, and VM based AI estates where the virtual machine is the tenancy unit. Use vGPU when VMs are the tenancy boundary.

| Mechanism | Isolation | Best fit |
|---|---|---|
| Time slicing | Scheduling based | Trusted bursty small jobs |
| MIG | Hardware defined shares | Predictable serving shares |
| vGPU | VM managed profiles | Virtual machine tenancies |

### How the pieces fit together

**Isolation and quality of service**: Sharing mechanisms differ in whether memory, compute, and error domains are hardware separated or merely scheduled apart. Latency sensitive tenants need the stronger guarantees, while batch tenants can tolerate scheduling based sharing. Match sharing strength to tenant sensitivity.

**Operational and licence fit**: Each mechanism carries hypervisor, driver, and licence requirements, plus profile management in the platform. Choosing by isolation alone and discovering licence or hypervisor constraints at deployment repeats the ticket failure in a purchasing meeting. Check platform and licence fit per mechanism.

Exam questions on this topic reward sequencing. First identify what is actually visible, then choose the tool that owns that layer, then state the verification step. Distractors usually swap those steps: they reinstall a driver to fix a scheduling quota, restart a pod to fix a power cap, or check a single node to prove fabric health. If you can name the owner of each layer and the command that reads it, the correct option is usually the one that keeps those layers separate.
A second habit protects the conclusion: separate what the tool measured from what the workload experienced. Device counters, pod states, and switch ports each describe one layer, and the user visible symptom lives at the join between layers. Writing the claim at the correct layer prevents the classic overstatement where a healthy link is reported as a healthy job, or a ready pod is reported as a serving model. Exam scenarios reward that precision because distractors routinely promote evidence from the wrong layer.

### Reading evidence and choosing safely

Read output literally. Fields such as utilisation, memory used, temperature, power draw, and fault codes each answer a narrow question, and none of them answers the others. A healthy utilisation value can hide a memory shortage, a running pod can still return application errors, and a link up state proves only that one port negotiated. Match each field to the claim you are making in the ticket, and you will avoid overstating what a single command proved.
Documentation is part of the fix, not paperwork after it. The next engineer inherits the command, the before and after values, and the layer that moved, which is enough to reproduce the reasoning without repeating the incident. Keep screenshots out of the record when a field or a counter proves the point, and state the expected condition in advance so success is judged against a criterion rather than recognised by vibes after the fact.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The supported profiles command shows what this device and driver actually offer before any design debate. The criteria sketch then maps workload classes to mechanisms the platform can deliver.

```bash
nvidia-smi mig -l 2>/dev/null || echo mig-unsupported-or-disabled
cat <<'EOF'
criteria:
  trusted-bursty: time-slicing
  predictable-shares: mig
  vm-tenancy: vgpu
EOF
```

The packing goal was legitimate, but the mechanism decides whether neighbours can disturb each other. Time slicing packs easily and isolates weakly, MIG fixes shares in hardware with profile limits, and vGPU moves tenancy to the virtual machine layer with its own platform requirements. Large training jobs generally stay unshared, because partitioning gains packing at the cost of the peak capacity they were bought for. Writing the criteria by workload class prevents one mechanism being applied to tenants with opposite sensitivity needs.

## Common pitfalls

- **Sharing large training devices casually.** Partitioning cuts the peak the job needs.
- **Promising isolation from scheduling.** Time sliced neighbours still contend.
- **Ignoring profile shapes.** MIG instances come in defined sizes.
- **Forgetting hypervisor fit.** vGPU needs a supported virtualization stack.
- **Skipping licence checks.** Entitlement rules differ by mechanism and use.

## Exam focus

- For virtualizing accelerated infrastructure, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Time slicing sharing: Use time slicing for trusted light packing only.
- MIG hardware partitioning: Use MIG when isolation and predictable shares matter.
- vGPU virtualization: Use vGPU when VMs are the tenancy boundary.
- Isolation and quality of service: Match sharing strength to tenant sensitivity.
- Operational and licence fit: Check platform and licence fit per mechanism.
