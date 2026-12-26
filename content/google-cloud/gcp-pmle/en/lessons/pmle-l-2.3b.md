---
id: pmle-l-2.3b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-2.3]
lang: en
title: "Comparing runs, registering versions and keeping lineage straight"
summary: "Fair comparison needs identical evaluation data. Segment evidence belongs in promotion decisions. Registry versions freeze the promoted artefact. Lineage links dataset, run, version and endpoint. Checklists keep identifiers unbroken."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-registry/introduction
    title: "Introduction to Model Registry (Gemini platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Registry"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/experiments/intro-vertex-ai-experiments
    title: "Introduction to Gemini platform Experiments (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Gemini platform Experiments"]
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
By quarter end the insurance pricing team has forty experiment runs and three registry versions with similar names. A reviewer asks which run produced the deployed model, why it beat the runner up, and whether the runner up was ever evaluated on the same later period. The team lead uses the incident to set rules: comparisons on identical evaluation data, registry versions promoted from named runs, and lineage from dataset to endpoint recorded in one place.
:::


:::predict A candidate model version beats the incumbent on one random split, but the endpoint ticket names only a display label and the registry has no source run link; what evidence must be fixed before traffic changes?
Answer: Establish an identical evaluation against the incumbent, link the candidate registry version to its dataset and experiment run, and make the deployment ticket name that exact version and intended traffic change before proceeding.
:::

## What you need to know

### Fair comparisons need identical evaluation

Run comparisons are only meaningful when candidates face the same held out data, the same label definition and the same operating threshold. A model evaluated on an easy month will beat a stronger model evaluated on a hard month, and the leaderboard will crown the wrong winner. Freeze an evaluation set for a comparison round, score every candidate on it, and record the set identifier in each run. When the frozen set ages, introduce a new evaluation period deliberately and re-score the incumbent champion before comparing challengers against it.

Look beyond the headline metric during comparison. Check per segment errors, calibration where probabilities drive decisions, and cost at the operating threshold. A challenger that wins overall while failing badly on a major segment may still be the wrong promotion. Record that segment evidence with the comparison decision. The experiment service makes side by side review practical, but the judgement about which metric governs promotion belongs to the team and should be written down before the comparison, not invented after seeing the favourite win.

### Registry versions as promotion artefacts

Model Registry holds registered models and their versions as the controlled catalogue from which deployments choose. Registering a version freezes an artefact identity: this file, from this run, with this metadata. Promotion then means selecting a registered version for an endpoint, and rollback means selecting the previous registered version. Teams that deploy straight from notebook output paths lose that freeze, because the path can be overwritten by the next run and the deployed behaviour becomes unrepeatable.

Version naming and aliases should reflect lifecycle state clearly. A version under evaluation, a version serving a fraction of traffic and the current production version each need unambiguous identities in tickets and dashboards. Record the source experiment run beside the registry version. When production quality moves, the first questions are which version is serving and which run produced it. If those answers take an afternoon of archaeology, the lineage process has failed, whatever the model quality.

### Lineage from dataset to endpoint

Lineage connects the chain: dataset or feature table version, experiment run, registry version, endpoint deployment and monitoring configuration. Each link should be findable from the next. The dataset record names its manifest and label guide version. The run record names the dataset. The registry version names the run. The deployment ticket names the registry version and traffic split. Monitoring alerts name the endpoint and model version they watch. Reviewers, auditors and incident responders all walk this chain, usually under time pressure.

Keep the chain lightweight but unbroken. A single change record per promotion can carry the identifiers for every link, and automated pipeline steps can write them without human transcription. Manual transcription is where identifiers get mistyped and versions get confused. The exam frames lineage questions around exactly these breaks: a deployed model nobody can trace to training data, or a rollback attempted to a version that was never registered. Both are process failures with process fixes, and both are preventable with the naming discipline in this lesson.

## How it works in practice

The promotion checklist below is run at the comparison meeting. It forces the identical evaluation rule and the lineage identifiers before anyone touches the endpoint.

```text
Promotion checklist for pricing model
1. Freeze evaluation set id: eval_2026_q4 (quotes from 2026-10-01)
2. Score champion and challenger runs on eval_2026_q4
3. Record per segment errors and cost at operating threshold
4. Winner run: features-v5-threshold-12 -> registry version pricing@7
5. Deploy pricing@7 at traffic split agreed in the ticket
6. Attach run, dataset and registry ids to the change record
```

Work the checklist in order and stop at the first failure. If the champion has no score on the new evaluation set, score it before comparing. If the winning artefact exists only as a notebook output path, register it as a version first and confirm the registered artefact reproduces the run metrics. The deployment step names the registry version rather than a file path, so rollback later is a version selection from the same registry. File the completed checklist with the change ticket, because that document is what the next reviewer will ask for.

Comparison rounds need a freeze discipline that teams can feel in weekly practice. At the start of a round the lead publishes the evaluation set identifier, the operating threshold and the segment floors every candidate must report. Runs scored on older sets remain in history with their set identifiers visible, so nobody mistakes them for current evidence. When the incumbent lacks a score on the frozen set, the first task in the round is scoring the incumbent, before any challenger training begins. That ordering feels slow, yet it prevents the most common promotion error in the scenario. Segment evidence then attaches to the comparison decision: a challenger winning overall while breaching a floor on a major segment pauses for data investigation, and the pause reason is recorded beside the scores. Registration follows only for the winning artefact, with the run identifier in the registry record. Deployment tickets cite registry versions, and rollback selects the previous version. Each step is a small act of discipline, but together they make the lineage chain provable under incident pressure. Reviewers stop asking which model is live and start asking the productive question, which is whether the live version still deserves to be.

### Comparison

| Lineage link | Identifier to record | Failure it prevents |
| --- | --- | --- |
| Dataset version | Manifest and label guide ids | Training on undefined labels |
| Experiment run | Run name with data and settings | Promotion by memory |
| Evaluation set | Frozen set id per comparison | Easy period crowns wrong winner |
| Registry version | Version promoted from named run | Overwritten artefact deployed |
| Endpoint deployment | Version and traffic split | Rollback to an unregistered file |

Lineage is a chain of identifiers, each recorded once at the step that creates it. Break any link and incident response slows down exactly when speed matters. The checklist keeps the chain intact with minutes of discipline at promotion time.

:::warning Common pitfalls
- Comparing runs scored on different evaluation periods or label definitions.
- Deploying from a movable output path instead of a registered version.
- Recording the winning score without per segment evidence.
- Transcribing identifiers by hand between systems and mistyping versions.
- Letting the champion go unevaluated on a new period, then comparing unfairly.
:::

:::exam-lens Exam focus
- Freeze evaluation data before comparing candidate runs.
- Judge promotion on segment errors and operating cost.
- Register versions as frozen promotion artefacts.
- Record lineage identifiers from dataset to endpoint.
- Keep rollback as selection of a previous registered version.
:::

## Summary

- Fair comparison needs identical evaluation data.
- Segment evidence belongs in promotion decisions.
- Registry versions freeze the promoted artefact.
- Lineage links dataset, run, version and endpoint.
- Checklists keep identifiers unbroken.
