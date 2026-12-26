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

:::brief Scenario
A model reaches production through a notebook, a manual file copy, and a server that nobody monitors, then fails silently after a data change. The review board asks for a lifecycle diagram naming the component that owns each stage and the artefact handed to the next stage. Your diagram must show where versioning, evaluation gates, and monitoring belong so a model cannot reach users without passing them.
:::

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

### Reading evidence and choosing safely

#### Case review: a model changed after deployment

A serving team reports that answer quality fell on Monday. The live endpoint still returns successful responses, request latency is near its normal range, and the container restarted during a scheduled rollout on Sunday. A data team also published a new input transformation that morning. The incident record says only “model drift,” which is a hypothesis rather than a finding.

Three explanations compete. The new data transformation may have shifted inputs outside the distribution used for evaluation. The rollout may have promoted a different checkpoint or serving configuration than the tested candidate. Or the model may be unchanged while an upstream data source began sending incomplete fields. A healthy endpoint and stable latency only show that requests are being served; they do not prove semantic quality or identify the artifact that answered them.

Resolve the incident by joining evidence across lifecycle stages. First identify the deployed package by immutable model and image versions, then compare those identifiers with the evaluation report and promotion record. Inspect the dataset and feature code versions attached to the candidate. Next compare representative input schema and quality measurements before and after the reported change. If the deployed checkpoint matches the approved record but the input contract changed, the data path is the stronger explanation. If the live image resolves to a different mutable tag target, the release record is insufficient and the deployment identity becomes the leading cause.

The safe response is to preserve the current evidence, pause further promotion, and use the established rollback path only when the prior version is known and its input compatibility is checked. A rollback to old weights cannot repair a changed or malformed upstream schema. After containment, rerun evaluation against a versioned dataset that represents the new inputs, and promote only a package whose checkpoint, preprocessing code, serving configuration, and report are linked. Monitoring should retain deployed version identifiers alongside quality signals so the next alert can separate data change from model change. This case shows why the lifecycle is a chain of traceable artefacts rather than a sequence of tools.

## How it works in practice

```oca-lab
{
  "id": "aiio-17-lifecycle-evidence-branch",
  "type": "branch",
  "title": "Trace the quality regression",
  "prompt": "Follow versioned evidence from the live service to the evaluation gate.",
  "start": "symptom",
  "nodes": {
    "symptom": {
      "prompt": "Quality fell after a Sunday rollout. Latency is steady, the endpoint is healthy, and a feature transformation also changed. What should the on-call engineer establish first?",
      "choices": [
        {"label": "Record the live model, image, configuration, and input transformation versions, then compare them with the promotion record.", "next": "compare", "verdict": "best", "outcome": "The incident has traceable candidates", "explain": "Stable latency does not establish answer quality. Version identity ties the symptom to the exact deployed artefacts and lets the team test release and data explanations."},
        {"label": "Increase serving replicas because the service may be overloaded.", "verdict": "avoid", "outcome": "Capacity is changed without matching evidence", "explain": "The reported fault is answer quality while latency remains near baseline. More replicas can raise concurrency capacity but do not identify a changed checkpoint or input transformation."}
      ]
    },
    "compare": {
      "prompt": "The live checkpoint and image match the approved evaluation record, but the feature transformation version changed before the alert. What is the next evidence-led step?",
      "choices": [
        {"label": "Compare the old and new input schema and representative quality measurements, then evaluate the candidate against a versioned dataset containing the changed inputs.", "verdict": "best", "outcome": "The data-path hypothesis is tested", "explain": "The artifact identity weakens the incorrect-promotion explanation. Comparing input contracts and evaluating representative new data tests whether preprocessing caused the regression."},
        {"label": "Replace the checkpoint with an older one immediately and close the incident if the endpoint stays healthy.", "verdict": "avoid", "outcome": "A model rollback may leave the changed input path intact", "explain": "The input transformation remains changed, and endpoint health does not measure semantic quality. Verify compatibility and preserve the incident evidence before using a rollback."}
      ]
    }
  }
}
```

The lifecycle sketch is the control diagram for the ticket. Each arrow is a handover that needs an artefact and an owner, and the gate line states the rule the failed release broke.

```bash
cat <<'EOF'
stages: data -> train -> evaluate -> package -> serve -> monitor
artefacts: dataset@v3, checkpoint+config, eval-report, engine+image, service, alerts
gate: no-promotion-without-eval-report
EOF
```

In the failed release, no single stage was sophisticated; the problem was missing handovers. The dataset that produced the model could not be identified, the evaluation report did not exist, and monitoring watched server health rather than model behaviour. Assigning an artefact to each stage fixes the ownership question the board asked. It also localises the next incident: a data drift alert points at the data stage, an accuracy drop points at evaluation or serving conversion, and a latency alert points at capacity. The lifecycle is therefore an operations tool, not only a development diagram.

:::warning Common pitfalls
- **Copying model files by hand.** Manual copies skip versioning, evaluation evidence, and rollback.
- **Keeping artefacts without config.** A checkpoint without its training configuration cannot be reproduced.
- **Promoting on notebook accuracy.** The gate must run on held out data for the exact artefact.
- **Monitoring servers only.** Model drift can grow while every host metric stays green.
- **Losing the previous version.** Rollback needs the last known good package retained.
:::

:::exam-lens Exam focus
Match the evidence to the release stage. A training run produces an artifact. Validation evaluates it on defined examples. Deployment determines which artifact serves requests. A healthy endpoint can serve the wrong checkpoint. Compare the deployed identifier with the approved record and replay inputs with known expected results. If the model matches, compare preprocessing and feature order before sending the incident back to the training team.
:::

## Summary

:::predict A quality alert follows a release, but latency and endpoint health are normal. The live checkpoint and image match the evaluation record, while the input transformation version changed just before the alert. Which evidence should be checked next?
Compare the old and new input schema and representative quality measurements, then evaluate against a versioned dataset that includes the changed inputs. Matching artifact identities weakens the incorrect-promotion explanation, while normal latency says nothing decisive about semantic quality.
:::

- Data preparation stage: Version datasets and their building code.
- Training and experiment stage: Record config and metrics with every checkpoint.
- Evaluation and promotion gate: Block promotion on failed evaluation.
- Packaging and serving stage: Package the serving format separately from training.
- Monitoring and feedback stage: Monitor the deployed version, not the notebook model.
