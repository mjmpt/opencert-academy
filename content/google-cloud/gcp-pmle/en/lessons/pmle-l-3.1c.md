---
id: pmle-l-3.1c
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-3.1]
lang: en
title: "Scaling a prototype into a production model design"
summary: "Prototypes prove signal, designs prove operations. Governed data paths replace convenient extracts. Serving shape follows the caller deadline. Promotion gates protect production traffic. Owners and triggers keep the model alive."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/training/overview
    title: "Serverless training overview (Gemini platform)"
    checked: 2026-12-10
    expect: ["Serverless training overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-registry/introduction
    title: "Introduction to Model Registry (Gemini platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Registry"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/predictions/get-online-predictions
    title: "Get online inferences from a custom trained model (Google Cloud)"
    checked: 2026-12-10
    expect: ["Get online inferences from a custom trained model"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A prototype scores well in a notebook on last month data with a single flat file. The product team wants it live for every customer next week. The ML lead blocks the launch and asks for a scaling design: data refresh, training cadence, serving shape, evaluation gates and ownership. The prototype proved signal. The design task is to prove the system around the model can carry that signal at production volume without silent decay.
:::


:::predict A retraining pipeline passes offline metrics, but the latest production week shows feature freshness lag and a rising timeout count; should the team promote the candidate based on its score, and what competing cause should it investigate?
Answer: Hold promotion until the serving path is understood. Investigate stale feature delivery and endpoint capacity or timeout behavior separately from model quality, then verify the candidate through the relevant operational gates.
:::

## What you need to know

### From file to governed data path

Prototypes usually read a convenient extract. Production needs a governed path: source tables or buckets with owners, a feature definition with point in time rules, and a refresh cadence the business accepts. Decide whether scoring features arrive in batch tables, streaming events or online lookups, then build the training path to match. Training on a monthly extract while serving from live lookups invites skew. The scaling design names one feature definition used by both paths, or a store that serves both consistently.

Data volume changes the engineering as well. Prototype extracts fit in memory. Production histories need partitioned tables, incremental aggregation and sampling strategies for training reads. Test the full training query at production scale before committing to a cadence, because a job that runs in minutes on the extract can run for hours on complete history. Cost estimation for the data path belongs in the design beside model quality, following the same estimate before you run discipline used for large queries.

### Serving shape and promotion gates

Choose online endpoint, batch scoring or a hybrid from the caller. Real time decisions need an endpoint with capacity sized for peak load and a fallback when the endpoint is unavailable. Daily campaigns need batch scoring over tables with results written beside customer records. Many systems use both: batch scores for planning, online scores for interactive moments, with one model version behind each. Promotion gates connect the shapes: a candidate version passes offline evaluation, registers in the registry, deploys to a traffic slice or batch output, and only then serves everyone.

Fallback behaviour is part of serving design. If the model endpoint times out, the caller needs a safe default such as the baseline rule or a hold decision, never an exception shown to a customer. If fresh features fail to land, the system should score with the last good features while flagging staleness, or abstain according to policy. These paths decide whether a model outage becomes a degraded feature or a production incident, and they belong in the design review before launch rather than in the incident postmortem.

### Ownership, cadence and review triggers

A production model needs an owner for quality, an owner for the data path and an owner for the endpoint, even when one person wears several hats in a small team. Training cadence follows data drift and label availability: weekly, monthly or event driven, with a named trigger for out of cadence retraining. Review triggers include evaluation decay, input distribution alerts and business changes such as a new product line. Put those triggers in the operating plan with thresholds, so retraining decisions are executions of policy rather than debates during incidents.

Slim operating plans survive. One page per model covering purpose, owners, data path, training cadence, serving shape, evaluation gate, monitoring signals and rollback version is enough to run the system and to hand it over. The exam favours designs with those elements present over designs that maximise modelling sophistication. A prototype becomes production ready when its surrounding system is specified, and the specification is short enough that the team will actually maintain it.

## How it works in practice

The design review uses a compact operating plan for the prototype. The code block lists the plan fields as data so the team can version the plan beside the model configuration.

```python
operating_plan = {
    "purpose": "score failure risk at dispatch",
    "owners": ["ml-lead", "data-owner", "endpoint-owner"],
    "training_cadence": "monthly, plus drift trigger",
    "serving_shape": "online endpoint with baseline fallback",
    "promotion_gate": "offline evaluation then registry version",
    "rollback": "previous registered version",
}
for key, value in operating_plan.items():
    print(key, value)
```

Print the plan in the review and walk it field by field. The purpose field states the caller decision, which settles serving shape arguments quickly. Cadence and triggers give the team a shared retraining policy before the first drift alert. The promotion gate and rollback fields reference registry versions, so deployment and recovery both speak in versions rather than file paths. Any field the team cannot fill is a launch blocker to resolve in design, which is far cheaper than discovering the gap during the first production incident.

Ownership details decide whether the operating plan survives its first incident. The plan names a quality owner who watches evaluation decay, a data owner who watches freshness and landing times, and an endpoint owner who watches latency and error budgets. In a small team one person may hold all three roles, yet the plan still lists them separately because the failure responses differ. A freshness breach pages the data owner with validation evidence attached. A quality breach opens a retraining investigation with the model owner. A latency breach opens capacity review with the endpoint owner. Cadence fields state the schedule and the out of cycle triggers, including drift thresholds and business change events such as a new customer segment. Rollback fields name the previous registered version and the rehearsed traffic or deployment step. Versioning the plan beside model configuration keeps amendments visible, so a threshold change approved in January is not rediscovered as an unexplained alert change in June. The exam favours this specificity because production ML failures are rarely modelling failures at the moment of impact. They are ownership failures that left a known decay signal with nobody assigned to act on it.

### Comparison

| Design element | Prototype habit | Production requirement |
| --- | --- | --- |
| Data path | One convenient extract | Governed sources and refresh cadence |
| Features | Notebook transforms | One definition for training and serving |
| Serving | Single test call | Sized endpoint or batch job with fallback |
| Promotion | Copy the model file | Evaluation gate and registry version |
| Operations | Author watches metrics | Named owners, triggers and rollback |

Scaling a prototype is mostly adding the production obligations around a proven signal. Data governance, serving shape, promotion gates and ownership are the four additions that matter, and each can be specified before the first production run.

:::warning Common pitfalls
- Launching from a notebook extract with no governed refresh path.
- Training on batch extracts while serving from different live transforms.
- No fallback when the endpoint or fresh features are unavailable.
- Promotion by file copy with no evaluation gate or registered version.
- No named owners or retraining triggers for the live model.
:::

:::exam-lens Exam focus
- Replace extracts with governed data paths at scale.
- Match training and serving feature definitions.
- Choose serving shape from the caller deadline.
- Gate promotion through evaluation and registry versions.
- Specify owners, cadence, triggers and rollback.
:::

## Summary

- Prototypes prove signal, designs prove operations.
- Governed data paths replace convenient extracts.
- Serving shape follows the caller deadline.
- Promotion gates protect production traffic.
- Owners and triggers keep the model alive.
