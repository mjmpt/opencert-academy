---
id: aiio-l-1.3
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.3]
lang: en
title: "Distinguishing AI, machine learning, and deep learning"
summary: "Distinguish artificial intelligence, machine learning, and deep learning and place supervised, unsupervised, and reinforcement learning correctly."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/ai/
    title: "NVIDIA AI (NVIDIA)"
    checked: 2026-12-09
    expect: ["gpu", "training", "inference", "data"]
  - url: https://www.nvidia.com/en-us/deep-learning-ai/
    title: "NVIDIA Deep Learning and AI (NVIDIA)"
    checked: 2026-12-09
    expect: ["training", "inference", "cuda", "data"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A steering group document uses AI, ML, and deep learning as if they were three competing products and asks infrastructure to budget separately for each. The cloud bill also lists three labels for what appears to be one image classification project. You must rewrite the taxonomy in plain terms, map each project in the portfolio to the correct family, and state what infrastructure consequence, if any, follows from the label.

## What you need to know

### Core ideas for this decision


**Artificial intelligence as the broad field**: Artificial intelligence covers systems that perform tasks associated with reasoning, perception, and prediction, whether or not they learn from data. Rule based expert systems are AI without being machine learning, which is why the broad label should not be used as a synonym for a neural network. Reserve AI for the broad discipline.

**Machine learning as learned patterns**: Machine learning systems learn patterns from data instead of following only hand written rules, and they improve behaviour as training data and evaluation improve. Classical methods such as decision trees and linear models are machine learning without being deep learning. Require training data and evaluation for the ML label.

**Deep learning as neural networks**: Deep learning uses multi layer neural networks that learn representations from raw or lightly processed inputs such as images, audio, and text. Its infrastructure signature is accelerator heavy training and inference, because the same operations repeat at very large scale. Expect GPU oriented infrastructure for deep learning at scale.

| Term | Needs data to learn | Typical model |
|---|---|---|
| AI | Not necessarily | Rules, search, or learned models |
| Machine learning | Yes | Trees, linear models, neural nets |
| Deep learning | Yes, usually large | Multi layer neural networks |

### How the pieces fit together

**Learning paradigms**: Supervised learning trains on labelled examples, unsupervised learning finds structure in unlabelled data, and reinforcement learning optimises actions through rewards in an environment. The paradigm describes the training signal, and it is independent of whether the model is shallow or deep. Name the training signal separately from the model family.

**Why labels matter for infrastructure**: The label alone does not size a cluster, but deep learning usually implies accelerator demand, large datasets, and checkpoint storage, while small classical models may run on general purpose servers. Budget by workload shape and data volume, not by vocabulary. Translate labels into workload shape before budgeting.

Work in a fixed order: confirm the symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because AI infrastructure reports different layers at once. A GPU can be present yet unused, a pod can be ready yet the training job can still fail, and a switch port can be up while the fabric route is wrong. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a driver setting that is not saved, a MIG profile that is not requested by the workload, or a route present only in one node will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the other GPUs in the node, the other jobs in the queue, or the other tenants on the same fabric.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The script is a documentation exercise: write the family and the training signal on separate axes so a project never gets two competing labels for the same axis.

```bash
# Portfolio mapping exercise: label by training signal, then by model family
python3 - <<'PY'
projects={
 'spam-filter-rules':'AI, rule based',
 'tabular-risk-scorer':'ML, classical',
 'image-classifier':'ML and deep learning, supervised',
}
for name,kind in projects.items(): print(name, '->', kind)
PY
```

Once the axes are separated, the steering document becomes easy to fix: the image classifier is both machine learning and deep learning, and those are nested labels rather than alternatives. The infrastructure consequence also becomes clear, because the deep learning project needs accelerator training capacity while the tabular scorer may not. Procurement should therefore fund workload shapes (training, serving, data pipelines) rather than funding vocabulary. Keeping the taxonomy in the architecture record prevents future tickets from requesting separate AI and ML clusters for the same workload.

## Common pitfalls

- **Treating nested terms as alternatives.** Deep learning is a subset of machine learning, which sits inside the broad AI field.
- **Calling every automation AI.** Hand written rules can be useful software without any learning.
- **Ignoring the training signal.** Supervised, unsupervised, and reinforcement describe data labelling, not model depth.
- **Budgeting by label.** Two projects with the same label can need very different hardware.
- **Assuming deep means large.** Small neural networks exist; scale is a workload property, not a definition.

## Exam focus

- For distinguishing ai, machine learning, and deep learning, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Artificial intelligence as the broad field: Reserve AI for the broad discipline.
- Machine learning as learned patterns: Require training data and evaluation for the ML label.
- Deep learning as neural networks: Expect GPU oriented infrastructure for deep learning at scale.
- Learning paradigms: Name the training signal separately from the model family.
- Why labels matter for infrastructure: Translate labels into workload shape before budgeting.
