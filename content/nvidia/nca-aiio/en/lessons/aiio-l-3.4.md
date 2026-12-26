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

:::brief Scenario
A platform team wants to pack small inference services and test jobs onto training GPUs without disturbing large runs. Proposals range from simply sharing devices to hardware partitioning, each with different isolation claims. Your decision note must compare MIG, vGPU, and time sliced sharing by isolation, performance predictability, and operational fit for each workload class.
:::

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

### Worked tenancy decision: choose a sharing boundary from workload evidence

Consider two synthetic inference teams sharing one supported GPU. They are mutually untrusted, each needs a predictable resource share, and neither requires a virtual machine as its tenancy boundary. First confirm the exact device and driver expose a MIG profile that fits each request. The `nvidia-smi mig -l` result is a capability check, not proof that the platform is already configured for those instances. Platform staff must also confirm the intended profile and deployment support before scheduling the services. If the available profiles do not fit, the design must revisit the workload requirements rather than assuming arbitrary partitions exist.

MIG is the strongest match when hardware-defined compute and memory shares are the requirement and a supported profile fits. Its profile shapes are fixed, so the operator should compare the requested resource needs with available profiles and identify the remaining capacity. A profile that is too small can leave a model unable to load; one that is larger than needed can strand capacity. Record the expected workload per instance and verify the allocation after configuration. Keep a large training job on an unshared device if it needs the device's peak capacity, since partitioning changes the capacity available to that job.

Time slicing is a different tradeoff. It lets contexts take turns on a GPU and can pack trusted, light, bursty work with less configuration. It is not equivalent to a hardware memory and compute boundary. If one tenant's latency or memory pressure can disrupt another, time slicing does not meet the stated isolation requirement. Its apparent density should not be used as evidence that the services have predictable independent shares. Use it only when the tenant trust and workload sensitivity make scheduled sharing acceptable.

vGPU places the tenancy boundary at virtual machines and depends on a supported virtualization stack, profiles, and licensing. If the teams already operate separate VMs and need accelerated workloads within those VMs, vGPU may be a fit. In this case, VM tenancy is explicitly unnecessary, so introducing a hypervisor layer adds operational and entitlement checks without answering the primary request better than the fitting MIG profile. Confirm the deployment platform and license before choosing vGPU for another use case; do not assume all mechanisms share the same requirements.

A decision record can compare each candidate against the same criteria: workload trust, memory and compute predictability, latency sensitivity, required tenancy boundary, profile fit, hypervisor need, and licensing. For the two inference tenants, record why time slicing is too weak for the trust requirement and why vGPU is not needed for the tenancy model. Then state the selected MIG profile, expected allocation, owner, and verification step. Revisit the choice if either team changes its model size or service latency requirement. This keeps the mechanism tied to the evidence rather than to a generic claim that one technology is always best.

:::predict Evidence: two mutually untrusted inference tenants need predictable memory and compute shares on a supported GPU; VM tenancy is not required, and the available MIG profile fits both requests. Which sharing mechanism best matches the evidence?
Use MIG, after verifying the supported profile and platform configuration. Its hardware-defined instances provide more predictable separated resources than time slicing, while vGPU would add a VM tenancy layer the scenario does not require.
:::

:::warning Common pitfalls
- **Sharing large training devices casually.** Partitioning cuts the peak the job needs.
- **Promising isolation from scheduling.** Time sliced neighbours still contend.
- **Ignoring profile shapes.** MIG instances come in defined sizes.
- **Forgetting hypervisor fit.** vGPU needs a supported virtualization stack.
- **Skipping licence checks.** Entitlement rules differ by mechanism and use.
:::

:::exam-lens Exam focus
Translate each tenant requirement into a resource boundary. Verify the supported partition sizes, aggregate fit and deployment model. A request for predictable device resources is different from a requirement for separate guest operating systems. Check both before choosing a sharing mechanism.
:::

## Summary

- Time slicing sharing: Use time slicing for trusted light packing only.
- MIG hardware partitioning: Use MIG when isolation and predictable shares matter.
- vGPU virtualization: Use vGPU when VMs are the tenancy boundary.
- Isolation and quality of service: Match sharing strength to tenant sensitivity.
- Operational and licence fit: Check platform and licence fit per mechanism.
