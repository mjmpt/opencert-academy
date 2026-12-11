---
id: pmle-l-3.3b
exam: gcp-pmle
exam_version: "English exam guide PDF at professional_machine_learning_engineer_exam_guide_english.pdf (PDF metadata created 2026-06-25; no version number printed). The certification page also links an older guide, professional_machine_learning_engineer_exam_guide_english_3.1_final.pdf (PDF metadata 2024-09-20, Vertex AI wording, different weights): which one applies to the live exam is to confirm."
objective_ids: [pmle-3.3]
lang: en
title: "Training throughput, bottlenecks and cost per experiment"
summary: "['The slowest stage governs training throughput.', 'Utilisation exposes rented idle capacity.', 'Cost per experiment budgets tuning honestly.', 'Some throughput fixes leave the model unchanged.', 'Saturation at high utilisation ends tuning.']"
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/distributed-training
    title: "Distributed training (Gemini platform)"
    checked: 2026-12-10
    expect: ["Distributed training"]
  - url: https://docs.cloud.google.com/compute/docs/gpus
    title: "GPU machine types (Compute Engine)"
    checked: 2026-12-10
    expect: ["GPU machine types"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/experiments/intro-vertex-ai-experiments
    title: "Introduction to Gemini platform Experiments (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Gemini platform Experiments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Finance notices the training bill tripled while model quality barely moved. The ML lead audits recent runs: oversized shapes idling on input waits, a tuning study with hundreds of trials on the largest configuration, and checkpoints written so often they dominate step time. She needs a throughput review that ties every hardware decision to cost per experiment and a rule for when a bigger machine is simply renting idle capacity.

## What you need to know

### Find the bottleneck before buying size

Training throughput is governed by the slowest stage: data loading, host preprocessing, accelerator compute or synchronisation between workers. Step time breakdowns and device utilisation reveal the governor. A run at thirty percent device utilisation does not need a larger accelerator. It needs input throughput, fewer host side transformations, caching of repeatedly read shards or a leaner logging pattern. Buying size against the wrong bottleneck raises cost while step time stays put, which is exactly the pattern finance found.

Measure with counters the training framework already exposes where possible: samples per second, input wait share, device utilisation and time in checkpointing. Record them per run in the experiment record. Bottleneck evidence also protects good decisions. A run that is compute bound at high utilisation justifies its accelerator shape and may justify more workers. The audit habit is the lesson: profile, then spend.

### Cost per experiment as the budget unit

Teams budget naturally in experiments: a tuning study of twenty trials, a weekly retrain, a scaling trial. Convert hardware and duration into cost per experiment at the achieved utilisation, including failed runs and checkpoint overhead. That unit price lets finance compare a tuning study on mid sized shapes against the same study on the largest shape. It also exposes waste patterns, such as a weekly retrain whose data path rereads full history when an incremental window would train the same model.

Set per study budgets with the experiment owner before launch. The hyperparameter lesson applies here with money attached: trial count, shape and duration multiply into a study cost that should be approved as a number, not discovered in arrears. Archive the arithmetic beside the run record. When quality per experiment is flat while cost per experiment climbs, the review has its headline without a single anecdote.

### Throughput tuning that does not change the model

Several throughput fixes leave model mathematics untouched: parallel data loading, shard caching, mixed precision where the framework supports it without quality loss, and checkpoint intervals matched to failure rates. Each fix deserves a quality check on held out data, because throughput changes sometimes smuggle in effective batch or precision changes. Test the tuned configuration against the baseline run record, then adopt it as the standard training shape for that workload. Standard shapes simplify quota planning and make cost per experiment predictable.

Throughput tuning stops when the bottleneck moves to compute at high utilisation. Beyond that point, more speed means more hardware or a smaller model, both quality and budget decisions rather than engineering fixes. Record the stopping evidence. Teams that keep tuning throughput after compute saturation chase percentages while the study budget drains. The senior judgement is knowing which problem you currently have.

## How it works in practice

The audit snippet computes cost per experiment from recorded run fields. The team fills the fields from job logs and experiment records after each run.

```python
runs = [
    {"name": "vision-baseline", "hours": 18.0, "rate": 6.0,
     "utilisation": 0.88},
    {"name": "vision-oversized", "hours": 17.0, "rate": 14.0,
     "utilisation": 0.41},
]
for run in runs:
    billed = run["hours"] * run["rate"]
    effective = billed * run["utilisation"]
    print(run["name"], f"billed {billed:.0f}",
          f"effective {effective:.0f}")
```

The oversized run finished slightly sooner while billing far more, and its effective utilisation shows most accelerator time was idle. That pattern is the audit finding: the larger shape rented capacity the data path could not feed. The fix list writes itself from the profile fields: raise input throughput or drop to the baseline shape, then rerun the comparison. Add the effective cost per experiment to the run record so the next study budget starts from evidence. Finance gets a number, engineering gets a bottleneck, and the model gets the same quality at a defensible price.

Study budgeting becomes concrete with a small worked budget. A tuning study of twenty trials on a shape billing six units per hour, with each trial running three hours at seventy percent effective utilisation, carries a predictable study cost even before failures. The lead approves that number against the expected quality margin from prior experiments. When a realised trial instead shows thirty percent utilisation with heavy input wait, the study pauses for a data path fix rather than burning the remaining budget at inflated effective cost. Checkpoint overhead enters the same arithmetic: intervals that consume ten percent of step time raise every trial cost and should be retuned before a large study multiplies the waste. Post study, the record states realised cost per experiment, effective utilisation distribution and the shape recommendation for production retrains. Finance then sees quality per unit spend trending across studies, and engineering sees which bottlenecks recur across teams. That shared unit converts hardware arguments into measurements, and it exposes the most expensive habit in training programmes, which is repeating an unprofiled configuration at larger scale because the first run happened to finish.

Utilisation dashboards earn their keep when they split idle time by cause. Input wait, checkpoint writing, synchronisation and genuine compute each get separate counters, so a shape review can see whether money bought speed or bought waiting. Teams that track only average utilisation miss the pattern where one training stage starves devices while another saturates them. Per stage counters localise fixes to the data path, the checkpoint schedule or the parallelism pattern with evidence attached. Record the counters beside cost per experiment, and the next hardware request starts from a bottleneck profile instead of from a preference for larger shapes.

### Comparison

| Profile signal | Meaning | Spend decision |
| --- | --- | --- |
| Low device utilisation, high input wait | Data path is the governor | Fix loading before buying size |
| High utilisation, steady steps | Compute bound run | Shape spend is justified |
| Checkpoint time dominates | Intervals too frequent | Retune checkpoint cadence |
| Full history read weekly | Retrain rereads everything | Incremental window with same logic |
| Flat quality, rising cost | Tuning past saturation | Stop and redirect budget |

Throughput work is bottleneck work. Profile evidence decides whether money goes to data paths, hardware shapes or study budgets, and cost per experiment keeps the conversation in units finance and engineers share. Renting idle capacity is the failure the audit exists to prevent.

## Common pitfalls

- Buying larger shapes against an input bottleneck.
- Budgeting studies by trial count while ignoring shape cost.
- Checkpoint schedules that dominate step time.
- Throughput changes adopted without a held out quality check.
- Continuing tuning after compute saturation at high utilisation.

## Exam focus

- Profile step time breakdown before changing hardware.
- Express spend as cost per experiment at real utilisation.
- Budget studies as approved numbers before launch.
- Verify quality after throughput changes.
- Stop throughput tuning at compute saturation.

## Summary

- The slowest stage governs training throughput.
- Utilisation exposes rented idle capacity.
- Cost per experiment budgets tuning honestly.
- Some throughput fixes leave the model unchanged.
- Saturation at high utilisation ends tuning.
