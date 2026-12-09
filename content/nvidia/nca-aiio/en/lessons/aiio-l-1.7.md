---
id: aiio-l-1.7
exam: nca-aiio
exam_version: "not stated on the page"
objective_ids: [aiio-1.7]
lang: en
title: "Software across the AI development and deployment lifecycle"
summary: "Describe data, training, evaluation, packaging, serving, and monitoring components across the AI lifecycle."
origin: ai-draft
sources:
  - url: https://docs.nvidia.com/deeplearning/frameworks/
    title: "NVIDIA Deep Learning Frameworks (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["gpu", "inference", "tensorrt", "cuda"]
  - url: https://docs.nvidia.com/deeplearning/tensorrt/latest/index.html
    title: "NVIDIA TensorRT Documentation (NVIDIA Docs)"
    checked: 2026-12-09
    expect: ["gpu", "inference", "tensorrt", "cuda"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A model reaches production through a notebook, a manual file copy, and a server that nobody monitors, then fails silently after a data change. The review board asks for a lifecycle diagram naming the component that owns each stage and the artefact handed to the next stage. Your diagram must show where versioning, evaluation gates, and monitoring belong so a model cannot reach users without passing them.

## What you need to know

### Core ideas for this decision


**Data preparation stage**: Ingest, cleaning, labelling, and splitting create governed datasets with provenance, and feature code turns raw records into model inputs. The artefact is a versioned dataset plus the code that built it, so any result can be reproduced or audited later. Version datasets and their building code.

**Training and experiment stage**: Training code, configuration, seeds, and compute allocation produce candidate models and experiment records. The artefact is a checkpoint with its configuration and metrics, not just a weight file with an informal name. Record config and metrics with every checkpoint.

**Evaluation and promotion gate**: Held out data and task specific checks decide whether a candidate may replace the current production model. The gate artefact is an evaluation report tied to the exact checkpoint, plus a rollback candidate kept available. Block promotion on failed evaluation.

| Stage | Owner component | Artefact |
|---|---|---|
| Data | Pipelines and labels | Versioned dataset |
| Training | Jobs and frameworks | Checkpoint plus config |
| Evaluation | Test sets and gates | Promotion report |
| Serving | Converted model service | Deployable package |
| Operations | Monitors and alerts | Incident or retrain trigger |

### How the pieces fit together

**Packaging and serving stage**: Conversion, containerisation, and serving configuration turn an approved model into a runnable service with resource requests and health behaviour. The artefact is a deployable package with its serving settings recorded. Package the serving format separately from training.

**Monitoring and feedback stage**: Live monitoring watches input drift, output quality proxies, latency, and cost, and feeds incidents back into data and training work. The artefact is an alert or retraining trigger linked to the deployed version. Monitor the deployed version, not the notebook model.

Work in a fixed order: confirm the symptom, capture the current state with a read only command, make one small change, then repeat the same read only check to prove the state moved. That order matters because AI infrastructure reports different layers at once. A GPU can be present yet unused, a pod can be ready yet the training job can still fail, and a switch port can be up while the fabric route is wrong. Separating those layers prevents the common error of fixing the loudest symptom while leaving the cause untouched. Record the before and after output in the ticket, including the exact command, so a reviewer can reproduce the result without logging in again.
That discipline also applies to neighbouring systems. A change that looks local on one node can alter shared drivers, fabric settings, or scheduler policy for every job that follows, so the ticket record should name the blast radius before the change is approved. Prefer the narrowest reversible step, keep the previous values in the ticket, and re-run the identical read only check afterwards. When the result disagrees with expectation, the comparison itself becomes the evidence for the next step rather than a fresh guessing round.

### Reading evidence and choosing safely

Verification means more than seeing a zero exit code. Re-run the discovery command from the start of the ticket and compare fields, not just the headline. Check persistence where it matters: a driver setting that is not saved, a MIG profile that is not requested by the workload, or a route present only in one node will all pass a casual glance and fail later. Also check for side effects on the nearest neighbours, such as the other GPUs in the node, the other jobs in the queue, or the other tenants on the same fabric.
Capacity decisions deserve the same treatment. Record the assumption behind every number, such as batch size, precision, device draw, or request rate, so a reviewer can recompute the result when conditions change. Infrastructure that was sized for one model generation is routinely asked to carry the next, and the recorded assumptions are the only honest way to predict the impact. Put the assumption and the measurement source in the ticket together, never the bare conclusion alone.

A useful habit on a production estate is to print the current value before changing it and to keep that output with the ticket. Tools in this lesson are mostly read only while investigating, so a repeated check is cheap insurance. Where a command can modify state, state the target node, pod, device, or queue in full rather than relying on defaults, because schedulers, cron jobs, and rescue sessions often start somewhere unexpected. Prefer explicit names in scripts and job specifications, quote values that may contain spaces, and check the exit code of the previous command before chaining the next one. Those small habits prevent the classic accident where a relative assumption writes the fix to the wrong node or an untested setting reaches a healthy queue.

## How it works in practice

The lifecycle sketch is the control diagram for the ticket. Each arrow is a handover that needs an artefact and an owner, and the gate line states the rule the failed release broke.

```bash
cat <<'EOF'
stages: data -> train -> evaluate -> package -> serve -> monitor
artefacts: dataset@v3, checkpoint+config, eval-report, engine+image, service, alerts
gate: no-promotion-without-eval-report
EOF
```

In the failed release, no single stage was sophisticated; the problem was missing handovers. The dataset that produced the model could not be identified, the evaluation report did not exist, and monitoring watched server health rather than model behaviour. Assigning an artefact to each stage fixes the ownership question the board asked. It also localises the next incident: a data drift alert points at the data stage, an accuracy drop points at evaluation or serving conversion, and a latency alert points at capacity. The lifecycle is therefore an operations tool, not only a development diagram.

## Common pitfalls

- **Copying model files by hand.** Manual copies skip versioning, evaluation evidence, and rollback.
- **Keeping artefacts without config.** A checkpoint without its training configuration cannot be reproduced.
- **Promoting on notebook accuracy.** The gate must run on held out data for the exact artefact.
- **Monitoring servers only.** Model drift can grow while every host metric stays green.
- **Losing the previous version.** Rollback needs the last known good package retained.

## Exam focus

- For software across the ai development and deployment lifecycle, name the layer that owns the decision, such as hardware, driver, fabric, scheduler, or serving runtime, before choosing any tool or purchase.
- Distinguish what each metric proves on its own from the combination that supports the conclusion, and reject options that promote evidence from the wrong layer.
- Choose the mechanism that attacks the named bottleneck, whether that is device memory, fabric bandwidth, queueing, power, or model conversion, rather than the most powerful sounding option.
- State the verification command and the expected field or counter after the change, including the persistence or resubmission step where settings only apply to new work.
- Price decisions per useful outcome, such as per successful job, per served request, or per delivered training step, instead of per device or per port.

## Summary

- Data preparation stage: Version datasets and their building code.
- Training and experiment stage: Record config and metrics with every checkpoint.
- Evaluation and promotion gate: Block promotion on failed evaluation.
- Packaging and serving stage: Package the serving format separately from training.
- Monitoring and feedback stage: Monitor the deployed version, not the notebook model.
