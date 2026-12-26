---
id: pmle-l-5.1c
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-5.1]
lang: en
title: "Pipeline artefacts, conditions and promotion control"
summary: "Artefact identities make pipeline flows auditable. Conditions enforce evaluation and comparability policy. Promotion consumes registry versions explicitly. Idempotency absorbs duplicate triggers. Human gates target consequence, not routine."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/pipelines/introduction
    title: "Introduction to Gemini Enterprise Agent Platform Pipelines (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Gemini Enterprise Agent Platform Pipelines"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-registry/introduction
    title: "Introduction to Model Registry (Gemini platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Registry"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/evaluation/introduction
    title: "Model evaluation in Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Model evaluation in Gemini platform"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retraining pipeline promotes a candidate whose evaluation passed on a stale test period, while the incumbent was judged on current data. Finance also finds duplicate registry versions from overlapping runs. The platform lead redesigns artefact handling: versioned datasets and models, conditionals driven by evaluation reports, and promotion steps that reference registry versions rather than files. The pipeline must prove comparability before it may promote.
:::

## What you need to know

### Artefact identity across the run

Pipeline artefacts are the typed outputs components exchange: datasets, models, evaluation reports and deployment records. Each artefact needs an identity that survives reruns, such as a dataset version, a registry model version or a report location tied to the run. Downstream components consume identities, not mutable paths. When a component reads gs://bucket/model.bin without a version, the pipeline record cannot prove which bytes trained or deployed. Versioned identities turn artefact questions into lookups.

Storage layout supports identity. Run scoped prefixes, dataset version directories and registry references keep artefacts addressable after later runs overwrite working locations. Retention policy balances audit needs against storage cost, and the promotion record should outlive the artefacts it references or point to retained copies. Teams that delete evaluation inputs after promotion cannot reconstruct a disputed decision. Keep the gate inputs and reports for the model version lifetime defined by policy.

### Conditions driven by evaluation evidence

Pipeline conditions branch execution on artefact values, most importantly the evaluation gate result. A passing report allows registration and deployment tasks. A failing report stops those tasks and emits the report to the owning team. Conditions should read structured metrics from the report artefact, not parse component logs. Thresholds live in pipeline parameters reviewed with the model change, so a threshold change is a visible decision rather than an edit inside a component at midnight.

Comparability rules belong in the condition design. Candidate and incumbent metrics must come from the same evaluation artefact generation, same data window and same threshold policy. The stale period incident happened because conditions compared numbers computed under different rules. Encode the evaluation set identifier as a gate input and require equality between candidate and incumbent reports before the pass branch can fire. Conditions are code that enforces policy, and policy deserves tests with passing, failing and incomparable reports.

### Promotion control and duplicate prevention

Promotion steps consume registry versions and write deployment records with traffic allocations. Duplicate prevention uses run identity tied to the data window: the monthly refresh for a stated feature table version promotes at most once. Overlapping triggers for the same window find the existing promotion record and stop, or rerun only failed downstream stages. Idempotency keys at promotion protect the registry and endpoint from schedule accidents, which are ordinary operational events rather than rare edge cases.

Human approval conditions slot into the same structure for high impact promotions. The pipeline pauses at the approval task with the evaluation report and lineage attached, and resumes only with a recorded decision. Approval fatigue is a design risk: if every routine refresh needs a human, teams rubber stamp. Reserve human conditions for consequence, such as traffic increases beyond a slice, new feature sources or cost shape changes. Automated conditions carry routine evidence. Humans carry judgement where evidence rules run out.

## How it works in practice

The gate condition logic is modelled as a small pure function the team unit tests. The pipeline condition calls the same rule with artefact metrics and identifiers.

```python
def gate_decision(candidate: dict, incumbent: dict,
                    eval_set_id: str, recall_floor: float) -> str:
    if candidate["eval_set_id"] != eval_set_id:
        return "block_incomparable"
    if incumbent["eval_set_id"] != eval_set_id:
        return "block_incomparable"
    if candidate["recall_at_budget"] < recall_floor:
        return "block_quality"
    return "promote"
```

The function encodes the incident lesson directly. Incomparable evaluation sets block before quality is even considered, so a stale period can never win by default. Quality failure returns a distinct reason that routes the report to the model owner with the shortfall stated. Promotion proceeds only when both reports share the frozen evaluation identifier and the candidate clears the floor. Unit tests cover all three branches with canned reports, and the pipeline condition adopts the same function so the tested rule is the enforced rule.

Artefact retention policy balances auditability against storage cost with rules stated before incidents. Evaluation inputs and reports for promoted versions retain for the model lifetime defined by policy, because disputed decisions arrive months later with questions about the gate evidence. Training artefacts retain under registry policy so rollback versions stay deployable through their evaluation windows. Working stage outputs from blocked or failed runs retain briefly for debugging, then expire by schedule. Every promotion record points to retained artefacts or registry versions that outlive the run, never to ephemeral working prefixes. Comparability control receives a concrete test in review: the gate function refuses candidate and incumbent reports with different evaluation identifiers even when both metrics look strong, and the refusal reason travels to the owners with both identifiers attached. Idempotency records join the same retention class, because duplicate trigger investigations need to prove which run promoted first. Storage lifecycle rules encode these classes per prefix, with owners named per class. Artefact governance sounds clerical until an auditor asks why a deployed model beat the incumbent in March. Retained reports and run records answer that question in minutes, while expired working files turn it into an excavation.

Artefact naming conventions quietly prevent promotion mistakes. Dataset artefacts carry business window and source version, model artefacts carry registry version after promotion, and evaluation reports carry the evaluation set identifier in their location. Operators reading a run record can predict where each artefact lives and whether it is the promoted copy or a working output. Naming collisions across teams get resolved by prefix ownership per stage, so a training output can never be mistaken for an evaluation artefact with a similar file name. Boring names, consistently applied, remove a measurable share of pipeline incidents that pure logic reviews never see coming.

### Comparison

| Control | Rule encoded | Incident prevented |
| --- | --- | --- |
| Artefact identity | Consume versions, not mutable paths | Wrong bytes deployed |
| Gate comparability | Same evaluation set for both models | Stale period beats incumbent |
| Structured conditions | Read report metrics, not logs | Gate bypass by log accident |
| Promotion idempotency | One promotion per data window | Duplicate registry versions |
| Human condition | Approval for high impact steps | Rubber stamp routine risk |

Pipeline control is policy encoded in artefact handling and conditions. Versioned identities prove which bytes flowed, comparability rules prevent unfair promotion, and idempotency absorbs trigger accidents. The design converts pipeline incidents into tested branches before production promotion depends on them.

### Incident review: resolve the competing explanations

A candidate exceeds the recall floor, but its report references a different evaluation set from the incumbent report. One reviewer argues that the higher score is enough; another points out that the candidate was measured on a newer period with a changed label policy. The scores are not comparable evidence. Read both report identities, data windows, label policy and threshold parameters before evaluating the numerical difference. If the evaluation set IDs differ, stop promotion and produce comparable reports under the approved policy. Do not repair the discrepancy by lowering the threshold or copying a metric into a new report. Once comparability is established, evaluate the candidate against the floor and inspect segment metrics required by policy. Promotion should reference the registered model version and retained report artefacts, not a mutable file path. If the run is retriggered, idempotency should prevent a second promotion for the same data window while allowing a genuinely new evaluation snapshot. Retain the decision record and block reason so an operator can distinguish quality failure from incomparable evidence. This turns the gate into an auditable policy boundary.

:::predict A candidate clears the recall floor, but the candidate and incumbent reports use different evaluation IDs. Should the pipeline promote?
No. Block as incomparable, regenerate both reports against the same approved evaluation set and policy, then assess the candidate’s quality result.
:::

:::warning Common pitfalls
- Mutable artefact paths with no version identity in downstream steps.
- Comparing candidate and incumbent metrics from different evaluation sets.
- Gate conditions that parse logs instead of structured reports.
- Overlapping triggers promoting the same window twice.
- Human approval on every routine run until approvers stop reading.
:::

:::exam-lens Exam focus
- Consume versioned artefacts across pipeline stages.
- Require identical evaluation sets for gate comparisons.
- Branch on structured evaluation metrics.
- Make promotion idempotent per data window.
- Reserve human approval for high impact steps.
:::

## Summary

- Artefact identities make pipeline flows auditable.
- Conditions enforce evaluation and comparability policy.
- Promotion consumes registry versions explicitly.
- Idempotency absorbs duplicate triggers.
- Human gates target consequence, not routine.
