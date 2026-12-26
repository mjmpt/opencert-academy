---
id: pmle-l-6.1b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-6.1]
lang: en
title: "Responsible AI risks: fairness, explainability, privacy and safety"
summary: "Bias enters through data, labels, features and thresholds. Fairness criteria are policy choices with trade offs. Attributions explain samples, not fairness itself. Privacy covers features, logs and explanations. Findings become owned register controls."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini/platform/models/safety/responsible-ai
    title: "Responsible AI (Gemini platform)"
    checked: 2026-12-10
    expect: ["Responsible AI"]
  - url: https://docs.cloud.google.com/vertex-ai/docs/explainable-ai/overview
    title: "Introduction to Vertex Explainable AI (Google Cloud)"
    checked: 2026-12-10
    expect: ["Introduction to Vertex Explainable AI"]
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
A hiring screening model passes overall accuracy review, then an internal audit finds lower pass rates for one demographic group and recruiters cannot explain rejections to candidates. Leadership asks for a responsible AI assessment: where bias can enter, what explainability can and cannot prove, how privacy is protected in features and logs, and which safety controls apply before wider rollout. The ML lead must separate measured findings from reassuring language.
:::

## What you need to know

### Where bias enters an ML system

Bias enters through historical decisions encoded in labels, unrepresentative samples, proxy features that reconstruct protected attributes, threshold choices with uneven error costs and feedback loops where model outputs shape future labels. Each entry point needs its own check. Label audits compare outcomes across groups for similar qualifications. Sample reviews measure coverage per segment. Feature reviews hunt proxies, such as postal codes standing in for ethnicity in some contexts. Threshold reviews compute error rates per group at the operating point, because a single threshold can punish groups unevenly even with equal average scores.

Fairness metrics must be chosen with policy owners, because different fairness criteria can conflict and no single number settles the question. Document the chosen criteria, the groups measured, the sample sizes and the trade offs accepted. Small groups produce noisy estimates, so report uncertainty rather than false precision. The exam expects candidates to locate bias mechanisms concretely: in data, labels, features, thresholds or feedback, instead of treating bias as a vague property of algorithms in general.

### Explainability: useful signals, limited proof

Explainable AI provides feature based and example based explanations that help understand individual decisions and overall behaviour. Feature attributions estimate each feature contribution to a prediction, with methods based on Shapley values and related approximations depending on model type. Those attributions support debugging, sanity checks and limited candidate explanations. Their limits matter as much as their uses: a single attribution reflects one sample, attributions depend on model and training data, and attribution alone cannot prove a model is fair, unbiased or reliable. The explainability guidance states those limits plainly, and designs should quote them to stakeholders rather than overselling.

Use explanations proportionately. Aggregate attributions across a dataset to understand overall feature influence. Review example based neighbours to spot odd training patterns. Track attribution drift in monitoring to catch behaviour changes. For candidate facing reasons, generate faithful reason statements from the actual decision factors with legal review, rather than paraphrasing attribution charts into promises. Explanation tooling supports accountable decisions. It does not replace evaluation across groups or governance over harm.

### Privacy and safety controls

Privacy risk concentrates in training data, features, logs and explanations. Minimise personal data collected into features, pseudonymise identifiers where analysis allows, control access by role, and redact sensitive content from logs and explanation outputs. Retention limits apply to training snapshots, prediction logs and support samples alike. Safety controls for generative components add input and output filtering, refusal paths for disallowed content and human review for high impact outputs. Responsible AI guidance recommends fairness, interpretability, privacy and security practices together, because controls in one area create risks in another: detailed explanations can leak personal data, and aggressive filtering can silence legitimate groups.

Assess controls as a system. A fairness audit that requires joining protected attributes creates a sensitive dataset needing its own access controls and retention rules. An explanation feature that shows neighbours can disclose other people records if implemented carelessly. Record those secondary risks in the register from the previous lesson. The exam tests this systems view: responsible AI is risk management across the lifecycle, not a single debiasing step applied to training data.

## How it works in practice

The audit workflow below sequences the checks the lead runs before rollout. Each step produces evidence for the register rather than opinions for the meeting.

```text
Responsible AI assessment sequence
1. Label and sample audit by group
2. Proxy feature review with domain owners
3. Error rates by group at the operating threshold
4. Aggregate attributions with stated limits
5. Log and explanation privacy review
6. Control gaps into the risk register with owners
```

Work the sequence in order and stop at failures. A label audit that finds historical distortion changes the modelling plan before threshold debates. Proxy features found in step two need removal or justification recorded with policy owners. Group error rates at the operating point become gate floors for future promotions. Attribution review in step four is reported with its limits attached, so leadership hears what explanations cannot prove. Privacy review can block rollout independently of model quality. The completed sequence feeds the risk register, where each finding becomes a controlled, signalled and owned item.

Threshold fairness analysis deserves a worked method because aggregate metrics hide the operative harm. The audit computes false positive and false rejection rates per group at the exact operating threshold, with sample sizes and uncertainty intervals attached. Where groups are small, the audit pools periods under a stated rule rather than reporting theatrical precision from handfuls of cases. Policy owners then choose the governing fairness criterion for the decision context, recognising that equalised error rates, equal selection rates and calibration goals can conflict. The chosen criterion, rejected alternatives and residual trade offs enter the model record with approver names. Mitigation options follow the mechanism found: label remediation for historical distortion, feature removal for proxies, threshold policy by segment only where lawful and governed, or human review queues for borderline bands. Each mitigation re-enters evaluation with group metrics and utility costs stated together. Retraining on debiased data without threshold review can recreate the gap at deployment, while threshold changes without label review can conceal it. Responsible assessment therefore closes loops between data, features, thresholds and monitoring, with evidence per loop and owners per decision.

### Comparison

| Risk area | Where it enters | Evidence to collect |
| --- | --- | --- |
| Historical labels | Past human decisions as targets | Group outcome audit for similar cases |
| Sample coverage | Thin segments in training data | Coverage counts per group |
| Proxy features | Features reconstructing protected traits | Feature review with policy owners |
| Threshold harm | Uneven error costs at one cutoff | Group error rates at operating point |
| Explanation leakage | Neighbours or attributions expose data | Privacy review of explanation outputs |

Responsible AI assessment follows mechanisms, not slogans. Each bias entry point has a check, each explanation has stated limits, and privacy controls cover the artefacts the audit itself creates. Findings land in the risk register with owners, which is what makes the assessment operational rather than ceremonial.

:::predict A loan model shows similar overall approval rates across two groups, yet the false-negative rate is 14% for one group and 6% for the other on a reviewed sample of 500 cases per group. Can equal approval rates establish that the model is fair?
No. Equal aggregate approval rates can conceal different error burdens. Validate label quality and compare error rates by relevant segment, then review features and process context with domain owners. Explainability may help locate drivers, but it does not prove that the disparity is justified or harmless.

Explainability outputs can help the review team identify which inputs influenced a prediction, but they do not establish that the input is appropriate or that the outcome is fair. In the reviewed loan sample, compare false-negative rates within relevant applicant and product segments, then inspect whether missing income records, geography proxies or a label collection practice could explain the gap. A composition difference between groups is a competing explanation for a raw rate comparison, so use a documented evaluation design and disclose uncertainty. If the disparity remains after validation, pause the affected decision path or route more cases to qualified manual review while the owner investigates. Do not remove a feature solely because it appears in an explanation chart; test the effect, legal basis and service impact with accountable reviewers. Keep the decision, sample definition and follow-up date so a future team can tell whether a control worked.
:::

:::warning Common pitfalls
- Declaring a model fair from overall accuracy and one attribution chart.
- Searching for bias only in the algorithm while labels carry the distortion.
- Reporting group metrics on tiny samples with false precision.
- Explanations that disclose other individuals records.
- Fairness audits creating sensitive datasets with no access controls.
:::

:::exam-lens Exam focus
- Locate bias in labels, samples, proxies, thresholds or feedback.
- Choose fairness criteria with policy owners and report uncertainty.
- Use attributions within their stated limits.
- Minimise and protect personal data across artefacts.
- Record secondary risks created by the controls themselves.
:::

## Summary

- Bias enters through data, labels, features and thresholds.
- Fairness criteria are policy choices with trade offs.
- Attributions explain samples, not fairness itself.
- Privacy covers features, logs and explanations.
- Findings become owned register controls.
