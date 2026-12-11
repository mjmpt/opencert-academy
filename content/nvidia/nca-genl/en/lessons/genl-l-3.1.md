---
id: genl-l-3.1
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-3.1]
lang: en
title: "Assisting with model training and optimisation"
summary: "['Training stages build capability, format, and alignment in order, gated by held out evaluation.', 'Optimisation trades quality against time and cost through learning rate, batch, epochs, and adapters.', 'Monitoring compares observed curves with the plan and acts on pre-set escalation thresholds.', 'LoRA style methods train small adapters with frozen base weights for efficiency.', 'Supervised assistance means faithful execution, honest observation, and recorded deviations.']"
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/nemo-framework/user-guide/latest/overview.html
    title: "NVIDIA NeMo Framework Overview (NVIDIA)"
    checked: 2026-12-10
    expect: ["nemo", "customization"]
  - url: https://docs.nvidia.com/nemo/index.html
    title: "NVIDIA NeMo Documentation (NVIDIA)"
    checked: 2026-12-10
    expect: ["nemo"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A fine-tuning run for a support summarizer is scheduled overnight. The senior engineer hands you the runbook: launch the supervised fine-tuning job with the approved configuration, watch loss and evaluation metrics, and escalate if the run diverges. You are not tuning hyperparameters solo, but your monitoring decides whether a bad run wastes a night of GPU time.

## What you need to know

### Training stages in order

LLM model development proceeds through stages with different data and purposes. Pretraining on broad text builds general language capability at the largest compute cost. Supervised fine-tuning teaches instruction following and task format using labelled examples. Preference optimisation methods such as RLHF and DPO align outputs with human or rubric preferences. Evaluating between stages gates progress: a stage that degrades held out performance is rolled back, not rationalised. At associate level, assisting means executing one stage correctly under supervision: verifying data files, launching with the approved configuration, and monitoring against expected curves. Knowing the stage order prevents category errors, such as blaming alignment data for a pretraining deficiency or tuning prompts to fix a broken fine-tune.

### Optimisation levers

Training optimisation balances quality, time, and cost. Learning rate controls step size: too high destabilises training, too low crawls. Batch size shapes gradient noise and throughput. Epochs repeat the dataset: too few underfit the task, too many overfit and memorise. Sequence length determines how much context each example trains on, at rising memory cost. Parameter efficient methods such as LoRA train small adapters while freezing the base model, cutting memory and storage while retaining much of the quality gain. Full fine-tuning updates every weight and costs proportionally more. Mixed precision and gradient checkpointing trade memory against speed on large runs. The associate does not set these alone. The associate monitors their effects and recognises when observed curves contradict the approved plan.

### Monitoring a run

Monitoring watches loss curves, evaluation scores on held out data, gradient behaviour, throughput, and hardware utilisation. Healthy training shows steadily falling loss with evaluation improving alongside. Divergence shows loss spiking or turning to invalid values, usually from learning rate or data faults. Overfitting shows training loss falling while evaluation stalls or worsens. Underfitting shows both plateauing high. Data faults are common causes: duplicated examples, misformatted labels, and leaked validation records each produce distinctive curves. Log checkpoints so a good intermediate state survives a late failure. Escalation triggers belong in the runbook before launch: loss above a threshold, evaluation regression across two checks, or utilisation collapse. The monitor job is vigilance with thresholds, not watching a dashboard for entertainment.

### Assisting under supervision

Supervised training assistance has a clear boundary. You execute the approved configuration, verify the data sampling and adapters loaded correctly, and record every deviation you observe. You do not silently widen the search by changing learning rates mid run, because the resulting model then has no provenance. When metrics match the plan, your report says so with numbers. When they diverge, your report quantifies the divergence and stops the run if the runbook says to stop. The senior engineer owns optimisation choices. You own faithful execution and honest observation, which is how training runs stay reproducible and how junior engineers earn larger responsibilities. Most production incidents in training trace back to unrecorded changes, and disciplined assistance exists to prevent exactly that.

### Checkpoint discipline protects the whole run

Checkpoints convert a long training run from a gamble into a recoverable process. Save intermediate states on the runbook schedule, with the configuration, data version, and evaluation scores recorded beside each checkpoint. Evaluate on held out data at checkpoint intervals rather than only at the end, so overfitting and divergence are caught while the run can still be stopped cheaply. Keep the best checkpoint by held out score, not necessarily the last one, because late training often trades generalisation for memorisation. Test resume behaviour once on a short run, since a checkpoint that cannot be loaded is storage pretending to be insurance. Protect checkpoint storage from silent corruption with checksums or reload smoke tests where the tooling supports them. During monitoring, always know which checkpoint would be promoted if the run stopped now, and say so in status updates. That single sentence focuses the overnight conversation better than any dashboard tour. Promotion rules belong beside the checkpoint schedule, stating the held out score, safety checks, and cost limits a checkpoint must meet before it replaces the current production artifact. Rehearse the promotion conversation on a short test run, so the first real decision at hour nine follows a practised path.

## How it works in practice

Monitor the overnight run against its runbook. First, verify inputs before launch: dataset version, adapter or checkpoint reference, and the approved configuration values recorded in the run log. Second, confirm the first checkpoints show falling loss and sane samples from generated outputs. Third, track evaluation on the held out set at each checkpoint and compare against the expected curve. Fourth, watch hardware utilisation and throughput for silent stalls. Fifth, apply the escalation rules mechanically: two consecutive evaluation regressions or a loss spike stops the run and pages the senior engineer with the log attached. The example scores above show training loss still falling while evaluation regresses twice, the classic overfitting signature the runbook escalation exists to catch before more GPU hours convert into a worse model.

```python
# Escalation check on logged evaluation scores (illustrative)
checks = [
    {"step": 100, "loss": 2.41, "eval_score": 0.71},
    {"step": 200, "loss": 2.05, "eval_score": 0.78},
    {"step": 300, "loss": 1.98, "eval_score": 0.76},
    {"step": 400, "loss": 1.91, "eval_score": 0.74},
]

best = max(c["eval_score"] for c in checks)
last = checks[-1]["eval_score"]
print("evaluation regression from best:", round(best-last, 3))
```

### Comparison

| Stage | Data | Purpose |
| --- | --- | --- |
| Pretraining | Broad text corpora | General language capability |
| Supervised fine-tuning | Labelled instruction examples | Task format and instruction following |
| Preference optimisation | Ranked or rated responses | Alignment with human preferences |
| Evaluation gate | Held out task sets | Decide progress or rollback |

## Common pitfalls

- Changing settings mid run silently: Unrecorded tuning destroys provenance and reproducibility. Deviations get logged and approved, never improvised.
- Watching training loss only: Falling training loss with regressing evaluation is overfitting, not progress. Held out scores gate the run.
- Skipping input verification: Wrong dataset version or adapter invalidates the night. Verify files and config hashes before launch.
- No checkpoints: A late failure without checkpoints loses the whole run. Checkpoint on the runbook schedule.
- Ignoring data faults: Duplicates and misformatted labels produce misleading curves. Sample outputs and inputs during monitoring.

## Exam focus

- Order the stages: pretraining, supervised fine-tuning, preference optimisation, with evaluation gates between them.
- Explain optimisation levers: learning rate, batch size, epochs, sequence length, and LoRA style parameter efficient methods.
- Recognise curve signatures: divergence, overfitting, underfitting, and data fault patterns.
- State the supervised boundary: execute the approved config, monitor with thresholds, escalate, never improvise silently.

## Summary

- Training stages build capability, format, and alignment in order, gated by held out evaluation.
- Optimisation trades quality against time and cost through learning rate, batch, epochs, and adapters.
- Monitoring compares observed curves with the plan and acts on pre-set escalation thresholds.
- LoRA style methods train small adapters with frozen base weights for efficiency.
- Supervised assistance means faithful execution, honest observation, and recorded deviations.
