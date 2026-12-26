---
id: genl-l-4.1
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-4.1]
lang: en
title: "Identifying data, hardware, and software components for user needs"
summary: "Start from users, tasks, and service levels; components must trace to that profile. Data components include sources, cleaning, indexes with metadata, owners, refresh, retention, and deletion. GPU memory at peak concurrency, not at demo load, drives hardware sizing. Serving, retrieval, guardrails, observability, and recovery are all components, not afterthoughts. Present the design as requirement, component, owner, and verification in one traceable list."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/learn/certification/generative-ai-llm-associate/
    title: "NVIDIA Generative AI LLM Certification Exam (NCA-GENL) (NVIDIA)"
    checked: 2026-12-10
    expect: ["generative ai llm", "core machine learning and ai knowledge"]
  - url: https://www.nvidia.com/en-us/ai-data-science/products/nim-microservices/
    title: "AI Inference Microservices, NVIDIA NIM (NVIDIA)"
    checked: 2026-12-10
    expect: ["inference microservices"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A support team asks for a chatbot that answers from current manuals for up to 300 staff during business hours. The senior engineer asks you to list the components required before anyone buys hardware: which data must be indexed and refreshed, what serving capacity the peak load needs, and which software pieces connect users to the model. A shopping list assembled from vendor brochures will not survive the first design review.
:::

## What you need to know

### Start from the user need and the workload

Component identification begins with the task, not with a product catalogue. Write down who uses the system, what input each user gives, what output counts as success, and what response time and accuracy the task tolerates. Then profile the workload in numbers that drive sizing: expected concurrent users at peak, average and worst case prompt length, expected answer length, languages involved, and how often source material changes. A short question answering task and a long document summarizer with the same user count need very different systems. Also record constraints that act as components in their own right, such as data residency rules, permission boundaries, retention periods, and whether the service must run offline. This profile is the yardstick for every later choice. If a component cannot be tied to a line in the profile, it is probably decoration, and decoration still costs money to run and to maintain.

### Data components

The data side usually contains more pieces than teams expect. Source documents need a collection step, a cleaning step, and a store that keeps the originals beside the processed form so any result can be traced back. For retrieval, add chunking, an embedding model, a vector index with metadata, and the filters that enforce permission and currency before ranking. Operational data needs its own component: request logs, evaluation sets with known good answers, and feedback records from raters or users. Each dataset needs an owner, an update cadence, and a deletion path, because personal or restricted content must be removable from every copy, including indexes. State retention explicitly: how long raw inputs are kept, how long logs survive, and what happens to expired documents. Examiners like the sequence from requirement to data component, so practise naming the store, the refresh trigger, and the owner for each dataset in your design.

### Hardware components

Hardware sizing for LLM serving turns on memory first. The GPU memory must hold model weights, the key value cache that grows with batch size and sequence length, and working space for activations and runtime overhead. A model that fits comfortably with one request can fail at fifty concurrent requests when caches expand, so size for the peak profile, not the demo. Alongside the GPU, budget CPU memory for data loading, fast storage for models and indexes, and network bandwidth between users, application servers, and accelerators. Redundancy is a hardware decision too: a single suitable GPU is still a single point of failure if the service level requires continuity. Power and cooling limits matter on sustained load, because throttling silently converts a capable server into a slow one. Record every assumption with its source, and flag which numbers are measured and which are estimates waiting for a load test. Senior engineers approve purchases. Associates make the sizing evidence readable.

### Software components and the design checklist

Software components connect the pieces into a service that users can rely on. The serving layer hosts the model, commonly as a containerised inference microservice with a fixed version, so behaviour is reproducible. Around it sit the application API, authentication and permission checks, retrieval and reranking stages where needed, guardrails for input and output, and timeout and queue handling in front of the model. Observability completes the set: structured logs, latency and error metrics, and alerts tied to the service levels in the profile. Backup and configuration management are software components as well, since a rebuild that takes three days of archaeology is not a recovery plan. Finish with a checklist that maps each requirement line to a named component, an owner, and a way to verify it works. That trace from need to component to check is the core skill this objective examines, and it transfers to every system you will meet in this course.

### Evidence beats estimates in sizing decisions

Component lists convince senior engineers when each line carries its evidence grade. Mark which capacity figures come from measurements on the target hardware, which come from vendor documentation for equivalent workloads, and which remain assumptions waiting for a test. A measured memory figure under production shaped load deserves more weight than a catalogue claim, and saying so openly builds credibility for the whole design. Attach the test conditions beside every measured number: model artifact, precision, prompt lengths, and concurrency. Where numbers are missing, name the cheapest test that would supply them and put that test in the plan before purchase requests. Record rejected options with reasons, because design reviews often reopen settled questions when the reasoning lives only in chat history. Finish the component list with open risks stated numerically where possible, such as headroom at peak cache size or rebuild time from backups. Evidence graded honestly lets approvers distinguish a solid plan from a hopeful one at a glance.

## How it works in practice

Work the support chatbot case as a component list. First, write the profile: 300 staff users, peak concurrency during business hours, manual questions in one language, and a freshness requirement that policy changes appear within one working day. Second, name the data components: manual source store with owners, cleaning and chunking job, one embedding model for corpus and queries, a vector index carrying title, date, and permission metadata, plus a deletion path tested end to end. Third, size the hardware from the profile: measure a candidate model on the target GPU under stepped load, record memory headroom at peak cache size, and note storage and network needs for rebuilds. Fourth, list the software: versioned serving container, application API with authentication, retrieval stage, input and output checks, structured logs, and latency alerts. Fifth, present the list as a trace table where each requirement points to a component and a verification step. The senior engineer can then challenge any line of the design against the profile, which is exactly the review this objective prepares you for.

```python
# Illustrative capacity sketch for one serving target (no external calls)
params_billion = 8
bytes_per_param = 2
weights_gb = params_billion * bytes_per_param
cache_gb = 18
workspace_gb = 6
gpu_memory_gb = 80
needed_gb = weights_gb + cache_gb + workspace_gb
print('weights GB:', weights_gb)
print('needed GB:', needed_gb)
print('headroom GB:', gpu_memory_gb-needed_gb)
```

### Comparison

| Component area | Question it answers | Failure when it is missing or undersized |
| --- | --- | --- |
| Data and index | What may the system know, and how fresh is it? | Confident answers from stale or forbidden content |
| GPU memory and compute | Can peak requests run at the required latency? | Queueing, time-to-first-token spikes, out of memory errors |
| Storage and network | Can models, indexes, and requests move fast enough? | Slow start-up, retrieval stalls, timeouts under load |
| Serving software | How does a request reach the model and return? | No version control, no queueing, unreproducible behaviour |
| Observability and recovery | How will faults be seen and the service rebuilt? | Silent degradation and multi-day rebuilds |

:::warning Common pitfalls
- Starting from a product list: Brochure components may be powerful and still irrelevant. Every component must trace to a line in the workload profile.
- Sizing for the demo: One friendly user fits anywhere. Size memory and concurrency for the peak in the profile, then prove it with a load test.
- Forgetting the data lifecycle: Indexes without owners, refresh rules, and deletion paths become stale and unauditable within months.
- Treating redundancy as optional: A single accelerator with no fallback fails the service level on its first hardware fault, however fast it is.
- No verification per component: A list without a check for each line is a wish. Name how each component will be tested before purchase or build.
:::

:::exam-lens Exam focus
- Derive components from a workload profile: users, concurrency, sequence lengths, latency targets, freshness, and constraints.
- Name data components with owners, refresh triggers, metadata, retention, and deletion paths.
- Size hardware around GPU memory for weights plus key value cache at peak, with storage, network, power, and redundancy stated.
- List software components from serving container to observability, each traced to a requirement and a verification step.
:::

### Resolve the sizing disagreement with workload evidence

During a design review, the infrastructure owner argues that a single GPU server is enough because the demonstration used little memory. The service owner points to a launch plan with a fourfold increase in simultaneous users. These are competing explanations of capacity, not a disagreement that can be settled by choosing the more senior speaker. Ask for the same workload definition from both parties: model and precision, prompt and generated token lengths, retrieval payload, concurrent requests, and latency target. Then measure memory and throughput under that definition. A low-load demonstration can establish that the stack starts. It cannot establish peak capacity. If the measured peak misses the target, reduce concurrency, split workloads, or revise hardware and cost estimates before approval.

Keep the resulting trace concrete. For every requirement, record the component, its owner, the evidence, and the acceptance check. A requirement for current internal answers maps to a source collection, refresh schedule, metadata, access filter, and retrieval evaluation. A response-time objective maps to the serving configuration, expected concurrency, and a load measurement. A deletion requirement maps to retention settings and a test that follows records through indexes and caches. This structure makes a missing owner visible before the service is built. It also distinguishes a real constraint from a preferred product choice.

Do not treat GPU count as a complete hardware specification. Memory pressure depends on the selected model, serving configuration, context length, and simultaneous requests. Storage must include model artifacts, indexes, logs within their retention policy, and operational headroom. Network capacity matters when documents are ingested or model artifacts are staged. Software dependencies include drivers, containers, serving components, retrieval services, identity integration, and monitoring. Each adds an upgrade or support obligation. A component list is useful only when it describes the relationships and the team that maintains each part.

If the evidence is incomplete, state the uncertainty and set a bounded pilot. Capture a representative workload, define stop conditions, and avoid using real sensitive data unless its approved purpose and handling are documented. The pilot should compare observed latency, memory, retrieval quality, and failure recovery with the proposed service levels. A small successful test narrows uncertainty; it does not prove that a larger population will behave identically. Use the result to revise assumptions and record what remains unverified.

:::predict A team has a low-load demo that fits in GPU memory, but the approved launch estimate has four times as many simultaneous users and longer prompts. What evidence should decide whether the proposed hardware is sufficient?
Measure the documented model and serving configuration under representative peak concurrency, prompt and response lengths, and the required latency target. Compare observed GPU memory, throughput, and failure behavior with the service objective. The demo proves only that the stack starts at low load; it does not validate peak capacity.
:::

## Summary

- Start from users, tasks, and service levels; components must trace to that profile.
- Data components include sources, cleaning, indexes with metadata, owners, refresh, retention, and deletion.
- GPU memory at peak concurrency, not at demo load, drives hardware sizing.
- Serving, retrieval, guardrails, observability, and recovery are all components, not afterthoughts.
- Present the design as requirement, component, owner, and verification in one traceable list.
