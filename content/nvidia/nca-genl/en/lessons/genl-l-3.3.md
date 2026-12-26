---
id: genl-l-3.3
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-3.3]
lang: en
title: "Designing hardware and software tests for LLM applications"
summary: "LLM tests span hardware capacity, software behaviour, integration, and data quality. Hardware tests run on the production target with production like load and recorded conditions. Software tests assert properties and score distributions, not exact sampled text. Failure classification by dimension routes fixes to the right owner. The test matrix converts acceptance surprises into scheduled engineering."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/nim/large-language-models/latest/
    title: "NVIDIA NIM for Large Language Models (NVIDIA)"
    checked: 2026-12-10
    expect: ["large language models", "inference microservice"]
  - url: https://docs.nvidia.com/deeplearning/tensorrt/latest/
    title: "NVIDIA TensorRT Documentation (NVIDIA)"
    checked: 2026-12-10
    expect: ["tensorrt", "inference"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A new LLM service passes developer tests on a workstation GPU and fails acceptance on the target server. Latency doubles, memory errors appear under load, and nobody recorded the hardware configuration during development. The senior engineer asks you to design the test plan that should have existed, covering both the machines and the software behaviour.
:::

:::predict Acceptance latency grows only under concurrency while isolated requests remain correct. Which test dimension should the team investigate first?
Investigate hardware capacity and serving integration under the target concurrent workload, using memory and latency percentiles to distinguish queueing from model behaviour.
:::

## What you need to know

### Test dimensions for LLM systems

LLM application tests span more than output correctness. Hardware tests cover capacity: memory headroom for weights and key value cache, throughput under concurrency, latency percentiles, and thermal or power limits on sustained load. Software tests cover behaviour: functional correctness on fixed cases, format compliance, refusal behaviour, and regression against a golden set. Integration tests cover the serving stack: API contracts, streaming behaviour, timeout handling, and failure recovery. Data tests cover retrieval quality where RAG is involved. Naming the dimension per test prevents the classic gap where correctness is proven on hardware that production will never see. The test plan is a matrix: dimensions across the top, configurations down the side, and acceptance thresholds in every cell that matters.

### Designing hardware tests

Hardware test design starts from the production target, not the development convenience. Record GPU model and memory, driver and runtime versions, precision, batch configuration, and sequence length limits as test conditions. Load tests raise concurrency in steps with production like prompts and measure latency percentiles, throughput, errors, and memory headroom. Sustained runs catch thermal throttling and memory fragmentation that short runs miss. Failure tests remove a replica or fill memory to observe degradation behaviour. Results are reported per configuration, because a pass on a large GPU says nothing about the small target GPU. Where accelerators differ across sites, the matrix repeats. The senior engineer owns the acceptance thresholds. You own a design where physics gets a vote before users do.

### Designing software tests

Software tests for nondeterministic systems need properties instead of exact expectations. Format tests assert schema compliance. Grounding tests assert that answers cite supplied context and refuse when it is absent. Regression suites run fixed prompt sets with scored rubrics after every model, prompt, or retrieval change. Golden sets grow from production failures, each with the observed bad output preserved. Statistical tests compare score distributions rather than single outputs, since sampling varies run to run at nonzero temperature. Chaos style checks include malformed inputs, oversized prompts, and contradictory instructions. Test design under supervision means proposing cases and thresholds for senior approval, then automating execution so the suite reruns cheaply. Manual spot checks are demos. They are not a test strategy.

### Running and reporting tests

Execution discipline makes results believable. Freeze configurations, prompt sets, and scoring code per run, and log everything a reproducer needs. Report each dimension with its threshold and verdict, and separate failures by cause class: capacity, correctness, integration, or data. A failure in retrieval quality must not be reported as a model failure, because the fixes differ. Open issues carry the test evidence, the configuration, and the suspected owner. The report ends with residual risk: untested configurations, load levels beyond the plan, and known nondeterminism ranges. Hardware and software tests designed this way convert acceptance surprises into scheduled engineering. The workstation success becomes one cell in a matrix instead of a false promise made to the whole project.

### Soak, failure, and recovery tests complete the plan

Short correctness runs leave the nastiest behaviours undiscovered. Add a soak run long enough to expose thermal throttling, memory fragmentation, and slow leaks in queues or caches, because production lives at hour six rather than minute six. Add failure injection cases matched to the design: remove a replica, fill memory to the limit, send oversized and malformed prompts, and interrupt a stream mid answer. Record how the system degrades, whether errors stay honest, and how recovery proceeds without manual archaeology. Test the retrieval corpus as a component with its own version and recall figures, since a perfect model fed a broken index fails acceptance for data reasons. Finish the plan with residual risk stated plainly: configurations not tested, load levels beyond the plan, and nondeterminism ranges observed. Acceptance then becomes a matrix of evidence with known gaps, which is a far safer foundation for launch decisions than a single green demo.

## How it works in practice

Design the missing test plan as a matrix. First, fix the target configuration: GPU model and memory, runtime versions, precision, and sequence limits, and record the development workstation as a separate non-acceptance cell. Second, plan stepped load tests with production like prompts, including one sustained run long enough to expose thermal behaviour. Third, write software tests as properties: schema compliance, grounded refusal when context is absent, and golden set regression scoring. Fourth, add integration cases for streaming, timeouts, and replica loss. Fifth, set acceptance thresholds per cell with the senior engineer and schedule evidence fields for every run. When acceptance day arrives, each claim maps to a cell with numbers attached. The target server stops being a surprise because the matrix treated it as the main character from the start.

```text
Test matrix excerpt (plain text)
Config: target GPU, production precision, max sequence 8192
Load: concurrency 1, 10, 50, 100 with production-like prompts
Pass: p95 time to first token under 2 s, errors under 0.5 percent
Software: golden set 300 cases, format pass at 99 percent
Retrieval: recall at 5 at or above 0.85 on frozen questions
```

### Comparison

| Dimension | Example test | Pass evidence |
| --- | --- | --- |
| Hardware capacity | Stepped load with production prompts | Latency percentiles, memory headroom, error rate |
| Software behaviour | Golden set with rubric scoring | Format compliance, grounding, refusal checks |
| Integration | Streaming, timeouts, replica loss | Contract behaviour and recovery logs |
| Retrieval data | Frozen question set recall | Recall at k per corpus version |

:::warning Common pitfalls
- Testing only on the dev workstation: Acceptance hardware differs in memory and thermals. The production target is the test configuration that counts.
- Correctness without load: Outputs verified at concurrency one fail at concurrency fifty. Capacity tests join correctness tests in the plan.
- Exact match assertions on samples: Nondeterministic outputs need property and distribution checks. Assert schemas, grounding, and score ranges.
- Unrecorded configurations: Results without GPU, precision, and version context cannot be reproduced or compared. Log conditions per run.
- One verdict for mixed failures: Retrieval failures reported as model failures send fixes to the wrong team. Classify failures by dimension.
:::

:::exam-lens Exam focus
- Name test dimensions: hardware capacity, software behaviour, integration, and retrieval data quality.
- Explain hardware test design around the production target with stepped load and sustained runs.
- Describe property based software tests for nondeterministic outputs: format, grounding, refusal, golden regressions.
- Require recorded configurations, thresholds per dimension, and residual risk statements in reports.
:::

### Acceptance failure investigation: workstation success, server failure

A candidate service returns correct answers in a developer smoke test, then times out on the acceptance server at 30 concurrent requests. Start by capturing the exact model and engine versions, GPU type and count, available memory, precision, maximum sequence length, request mix, concurrency, and warm-up state. Compare these with the test record from the workstation. “Same model” is not a sufficient comparison when engine builds, batching, cache allocation, or hardware differ. Preserve representative request and response metadata while removing sensitive user content from the evidence bundle.

The incident has at least three plausible causes. A memory error that follows long prompts may reflect key-value cache demand, while a broad latency increase under concurrency may reflect queueing or an undersized deployment. A regression in answer format across both short and long requests may instead be software or prompt behaviour. Separate the dimensions with controlled checks: run a short and a long request at low concurrency, then repeat at the acceptance load; observe memory and p50, p95, and p99 latency. If correctness is stable at low load but tails grow sharply with concurrency, investigate capacity and scheduling before changing model instructions. If malformed structured output appears even in isolated requests, route that case to the software owner and retain the failing input class as a regression test.

Hardware acceptance should use the intended target and sustained representative load. Record warm-up separately from steady state, because startup costs and continuous throughput answer different operational questions. Software checks should assert required fields, valid citations or grounding properties where applicable, refusal behaviour, and bounded output length. Exact sampled wording is usually too brittle as the only assertion. Integration checks should cover streaming, client disconnects, timeouts, retries, and health reporting. For retrieval applications, record retrieval recall or another stage metric before generation so an empty context is not mislabeled as a model failure.

A useful test matrix identifies each configuration, workload, measurement, threshold, and owner. Mark a cell blocked if its hardware or data conditions were not reproduced. Do not average a failing high-load cell into a passing overall score. The result should distinguish a confirmed defect from a hypothesis, name the next measurement that would discriminate between causes, and state whether the launch gate is met. This makes the acceptance decision defensible and gives the next shift a clear, bounded investigation.

## Summary

- LLM tests span hardware capacity, software behaviour, integration, and data quality.
- Hardware tests run on the production target with production like load and recorded conditions.
- Software tests assert properties and score distributions, not exact sampled text.
- Failure classification by dimension routes fixes to the right owner.
- The test matrix converts acceptance surprises into scheduled engineering.
