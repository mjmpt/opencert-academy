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

:::brief Scenario
A steering group document uses AI, ML, and deep learning as if they were three competing products and asks infrastructure to budget separately for each. The cloud bill also lists three labels for what appears to be one image classification project. You must rewrite the taxonomy in plain terms, map each project in the portfolio to the correct family, and state what infrastructure consequence, if any, follows from the label.
:::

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

:::warning Common pitfalls
- **Treating nested terms as alternatives.** Deep learning is a subset of machine learning, which sits inside the broad AI field.
- **Calling every automation AI.** Hand written rules can be useful software without any learning.
- **Ignoring the training signal.** Supervised, unsupervised, and reinforcement describe data labelling, not model depth.
- **Budgeting by label.** Two projects with the same label can need very different hardware.
- **Assuming deep means large.** Small neural networks exist; scale is a workload property, not a definition.
:::

:::exam-lens Exam focus
Start with the origin of the decision rule. An operator can adjust a threshold without training a model. A learned model derives parameters from examples, and a deep learning system uses multiple neural network layers. Ask how the team updates its predictions when new data arrives. A high request rate may justify more processing capacity even for a hand-written rule, but it does not turn that rule into a learned model.
:::

### Incident evidence: select the right learning description

A planning review compares three systems. A rules engine follows explicit thresholds written by analysts. A fraud model learns from historical labeled outcomes and is evaluated on held out cases. A deep vision model uses many neural network layers trained from image examples. The proposals use “AI” for all three and then jump straight to GPU procurement. That label is too broad to determine infrastructure. The rules engine may need ordinary application hosting, the tabular model may be CPU bound at its current scale, and the vision model may benefit from accelerators depending on data volume and training cadence.

Resolve the disagreement by describing the decision mechanism and workload evidence. Ask whether parameters are learned from examples, what the training data looks like, how often retraining occurs, and what inference latency is required. Then inspect measured training time and serving throughput on the current system. A learned model is machine learning, while deep learning identifies a neural network approach within machine learning. Neither label alone proves that a GPU is required. Size infrastructure from the actual operations, memory footprint, parallelism, and service target.

The administrative record should separate three questions: what kind of system is being built, what learning signal or model family it uses, and what resources its measured lifecycle consumes. This prevents a purchasing discussion from treating terminology as a benchmark. It also makes evaluation part of the design. Rules can be tested against explicit cases; learned systems need data quality checks and held out evaluation; deep models also need versioned artifacts and resource observations. A model that produces a score still needs an application policy to turn that score into a business action. Keep that policy and model evidence distinct so a later incident can be assigned to data, model behaviour, or serving integration with less ambiguity.

:::predict A team calls a threshold based rules engine “machine learning” and requests GPUs. The decision thresholds are manually configured, no training dataset exists, and the service runs within its current CPU latency target. What evidence based classification and infrastructure recommendation should the reviewer record?
Record it as a rules based system rather than a learned model, and retain the current CPU service while requirements are met. Reconsider accelerators only if measured workload growth or a changed objective demonstrates a need.
:::

## Summary

- Artificial intelligence as the broad field: Reserve AI for the broad discipline.
- Machine learning as learned patterns: Require training data and evaluation for the ML label.
- Deep learning as neural networks: Expect GPU oriented infrastructure for deep learning at scale.
- Learning paradigms: Name the training signal separately from the model family.
- Why labels matter for infrastructure: Translate labels into workload shape before budgeting.
