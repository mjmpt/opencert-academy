---
id: genl-l-1.1
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-1.1]
lang: en
title: "Model scalability, performance, and reliability"
summary: "Scalability, performance, and reliability are measured together: concurrency, sequence length, and model size drive GPU memory and queueing. Latency needs percentiles. p95 and the error rate reveal failures that averages hide. Load tests compare like with like: same prompts, same model, one variable changed per run. The first bottleneck appears as queue time and memory pressure before outright errors. At associate level you gather evidence and escalate the decision to a senior engineer."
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
A support chatbot built on an LLM NIM passes a demo with five users. The product manager now expects 400 concurrent chats during a launch week, and the senior engineer asks you to help prove whether the service holds its latency and error budgets. You have no authority to change the production configuration, so your job is to set up measurements, run a controlled load test, and report what breaks first.
:::

## What you need to know

### What scalability means for an LLM service

Scalability is the ability to keep response quality and service levels as demand grows. For an LLM service, three pressures grow together. The first is concurrency: more simultaneous requests compete for GPU memory, compute, and scheduler slots. The second is sequence length: longer prompts and longer answers consume more memory for the key value cache and more compute per token. The third is model size: a larger model needs more memory before it serves anyone. A service can scale by adding replicas, by batching requests, or by routing to a smaller model for simple tasks. Each option has a different cost and a different effect on latency. Reliability is the companion concern: the service should degrade in a controlled way, return clear errors, and recover without losing requests silently.

### Performance measures that matter

Latency is usually split into time to first token, which measures how fast the answer starts, and total latency, which measures the full response. Throughput measures completed tokens or requests per second. Error rate counts timeouts, rejected requests, and failed generations. Queue time shows how long a request waited before processing began. These measures must be read together. A system can show excellent throughput while every user waits too long for the first token. It can also show low average latency while the slowest five percent of requests time out. Record percentiles, not only averages. Percentile measures such as p50 and p95 show what a typical user and an unlucky user experience. Track GPU utilisation and memory alongside request measures, because a saturated GPU explains queues that a client side report cannot.

### Assisting with load and reliability tests

Under supervision, your role is to prepare a test plan, generate repeatable load, and observe the system. Start with a small baseline run at low concurrency and record latency, throughput, and errors. Raise concurrency in steps and repeat the same prompt set so results stay comparable. Use prompts that resemble production traffic in length and shape, since short test prompts hide memory pressure. Watch for the first bottleneck: queue time rising, memory exhaustion, error spikes, or throughput flattening. A reliability test also includes failure checks, such as stopping one replica to confirm that traffic shifts and that in flight requests either complete or fail with a clear message. Write down the exact model, precision, hardware, and request mix for every run, because results without that context cannot be reproduced or defended.

### Reporting and escalation

Your report should state the load level, the measured service levels, and the point where behaviour changed. Name the suspected bottleneck and the evidence for it, but leave the production change to the senior engineer. A good report separates three things: what was observed, what it likely means, and what decision is needed. Attach the raw numbers and the test configuration so the senior engineer can rerun the test after a change. Flag risks early: a memory limit reached at moderate load, a single replica with no fallback, or a timeout setting that fires before generation completes. Reliability work is mostly disciplined measurement. The person who measures carefully protects the team from expensive guesses made after users have already felt the failure.

### Reading a load test result like an engineer

A load test report earns trust through its conditions, not through a single pass or fail verdict. State the exact model artifact, precision, hardware model, prompt mix, output length limits, and concurrency steps beside every table of numbers, because a latency figure without those conditions cannot be reproduced or compared with the next run. Look for the knee in the curve, the load level where throughput stops rising and queue time takes off, since operating beyond that knee buys waiting rather than capacity. Repeat the critical step at least once, because one lucky run can hide thermal behaviour and neighbour noise on shared machines. Segment results by prompt length as well as overall, since long documents and long conversations usually saturate memory first. End the report with the smallest change that would move the knee, such as one more replica or a lower maximum sequence length, and leave the choice to the senior engineer. That restraint is the professional signature of supervised deployment work.

## How it works in practice

Work through the example as the assisting engineer. First, freeze the test conditions: same model, same prompt set, same output length limit. Second, run a small baseline and record p50 and p95 latency, throughput, and errors. Third, raise concurrency in steps of doubling, waiting for the system to settle at each step. Fourth, compare the spread between p95 and p50. As queueing grows, that spread widens before the median moves much, which is an early sign of saturation. Fifth, check GPU memory at each step to see whether the key value cache is the limiting factor. Finally, write the report in three parts: observations with numbers, the likely bottleneck, and the decision you need from the senior engineer, such as adding a replica or lowering the maximum sequence length. Do not change production limits yourself. Your deliverable is trustworthy evidence.

```python
# Baseline comparison of two load steps (illustrative run data)
run_small = {"concurrency": 10, "p50_ms": 420, "p95_ms": 980, "errors": 0}
run_large = {"concurrency": 200, "p50_ms": 1100, "p95_ms": 4200, "errors": 14}

for name, run in [("small", run_small), ("large", run_large)]:
    print(name, "queue pressure at p95:", run["p95_ms"]-run["p50_ms"], "ms")
print("Errors appear only at high load: add replicas or reduce per request memory")
```

### Comparison

| Measure | What it tells you | Warning sign |
| --- | --- | --- |
| Time to first token | How quickly the user sees progress | Rising p95 while averages stay flat |
| Throughput | Requests or tokens completed per second | Flat throughput as concurrency rises |
| Error rate | Failed or rejected requests | Errors that start at a repeatable load level |
| GPU memory | Headroom for cache and concurrency | Memory near the limit before any error appears |

:::warning Common pitfalls
- Testing only with short prompts: Short prompts hide memory pressure from long conversations and long documents. Match the test prompt mix to production traffic.
- Reporting averages only: Averages hide the users who time out. Always report p95 latency and the error count next to the average.
- Changing several settings at once: If replicas, batching, and timeouts all change together, nobody can tell which change helped. Change one variable per run.
- Declaring success from a demo: Five friendly users prove nothing about launch load. A controlled load test with recorded conditions is the evidence that counts.
- Ignoring failure behaviour: A service that only works while every replica is healthy is not reliable. Test what happens when one replica stops.
:::

:::exam-lens Exam focus
- Distinguish latency measures: time to first token, total latency, and queue time, and know why p95 matters more than the average for user experience.
- Recognise the first bottleneck signals: widening p95 spread, flat throughput under rising concurrency, and GPU memory pressure.
- Recall that scalability work at associate level means assisting with measurement and reporting under supervision, not owning production changes.
- Connect sequence length and model size to memory use, and therefore to how many concurrent requests a replica can serve.
:::

:::predict During a controlled NIM load test, concurrency rises from 40 to 80 while the model, prompt set, output limit, and hardware stay fixed. p50 remains 1.2 seconds, p95 rises from 3.1 to 9.4 seconds, queue time grows, and errors remain below one percent. Which first response gives the team the strongest evidence?

The evidence points first to saturation or queueing under higher concurrency, not a changed model response. Repeat the run or inspect utilization and queue metrics under the same controlled conditions, then report the p95 and error budget to the senior engineer. Stable p50 does not cancel the tail-latency regression.
:::

## Summary

- Scalability, performance, and reliability are measured together: concurrency, sequence length, and model size drive GPU memory and queueing.
- Latency needs percentiles. p95 and the error rate reveal failures that averages hide.
- Load tests compare like with like: same prompts, same model, one variable changed per run.
- The first bottleneck appears as queue time and memory pressure before outright errors.
- At associate level you gather evidence and escalate the decision to a senior engineer.
