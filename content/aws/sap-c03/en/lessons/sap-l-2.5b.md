---
id: sap-l-2.5b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-2.5]
lang: en
title: "Responsible AI governance: evaluation, monitoring and human oversight for ML systems"
summary: "Fairness metrics belong beside accuracy metrics in approval. Drift monitoring detects world changes that health checks miss. Overrides are training signal and governance evidence, not defects. Shadow scoring proves a candidate model before it decides. Reproducibility of past decisions requires versioned models and data."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI (AWS)"
    checked: 2026-12-10
    expect: ["sagemaker"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "Amazon Bedrock overview (AWS)"
    checked: 2026-12-10
    expect: ["bedrock"]
  - url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
    title: "What is Amazon Comprehend (AWS)"
    checked: 2026-12-10
    expect: ["comprehend"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch (AWS)"
    checked: 2026-12-10
    expect: ["cloudwatch"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager (AWS)"
    checked: 2026-12-10
    expect: ["audit manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A lender uses a machine learning model to flag applications for review. Regulators ask how the model was tested for bias across protected groups, what happens when input data drifts, who can override a flag, and how an applicant can get a human decision. The data science team has notebooks and a deployed endpoint but no formal monitoring or review trail. You need governance that covers model lifecycle from training data to override behaviour.
:::

## What you need to know

### Evaluation before deployment

Responsible AI starts with training data and evaluation design. Amazon SageMaker Clarify can analyse datasets and models for bias measures and explainability information before and after deployment. Evaluation sets must represent the population the model will score, including protected groups where the regulation requires disparate impact analysis, held out from training data so metrics are honest. Performance thresholds cover accuracy style measures and fairness measures together, because a model can be accurate on average while failing a subgroup. Model cards or equivalent documentation record intended use, training data provenance, evaluation results, known limitations and prohibited uses.

For generative systems the same discipline appears as offline evaluation sets with adversarial and out of scope cases, citation checks and refusal behaviour, as covered in the previous lesson. For predictive systems, backtesting on historical periods and sensitivity analysis on input features reveal brittleness before applicants experience it. Deployment approval should require the evaluation record, not only a notebook link. The exam treats evaluation evidence as an architecture component with an owner and a location, alongside the endpoint itself.

Version reproducibility is the governance property auditors and investigators actually test. A decision challenged months later requires the exact model version, feature pipeline version, threshold configuration and input snapshot that produced it, retained under the same access controls as production data. SageMaker model registry style discipline, experiment tracking and data versioning turn that requirement into stored artefacts rather than notebook archaeology. Override outcomes belong in the same record set, because reviewer disagreement concentrated in one segment is often the first measurable signal of drift or bias that aggregate metrics miss. Retraining triggers then combine scheduled revalidation with event triggers such as drift alarms, override rate spikes and input population changes from a new channel. Each retrain repeats bias and quality evaluation before promotion, and the previous version remains deployable until the new version completes shadow comparison. Organisations that retain this chain can answer a regulator question about any historic decision precisely, while organisations that overwrite endpoints in place can only describe current behaviour and hope it matches the past.

### Monitoring drift, quality and outcomes in production

Models decay as the world changes. SageMaker Model Monitor tracks data drift, model drift and prediction quality for deployed endpoints, using baselines from the training distribution and hourly or daily statistics jobs, emitting CloudWatch metrics and alarms. Input drift, such as a new application channel with different field distributions, warns that scores may be unreliable even when the endpoint is technically healthy. Outcome monitoring compares predictions with later observed results where labels arrive, closing the loop that pure drift metrics cannot. For managed AI services, quality sampling of outputs and human review rates play the analogous role.

Monitoring needs response playbooks. A drift alarm should name the action: pause automated decisions for the affected segment, fall back to a rule based process, retrain on recent representative data, or roll back to the previous model version. Thresholds set during evaluation give the playbook numbers to act on. Versioned deployments with shadow scoring let a candidate model prove itself on live traffic without affecting decisions. Continuous monitoring without a defined response is reporting, not governance.

### Human oversight, override and appeal

High impact decisions need a human path that is real in the system design. The lender model flags applications for review rather than auto declining, reviewers see the reason codes and key factors the model used, and overrides are recorded with reviewer identity and rationale. Applicants receive adverse action reasons derived from the model factors and a route to request human reconsideration with corrected data. These flows are product and API design work: the endpoint response includes explanation fields, the case system stores override outcomes, and override patterns feed periodic bias review.

Governance assigns owners across the lifecycle. Model risk ownership sits outside the development team, periodic revalidation repeats evaluation on current data, and changes to features, thresholds or training data trigger review proportional to impact. Incident handling covers a discovered bias or quality failure: freeze automated use for the segment, notify the accountable owner, and preserve model and data versions for investigation. Access to training data in SageMaker needs the same IAM, KMS and VPC endpoint discipline as production data. The professional answer presents evaluation, monitoring, human oversight and versioned accountability as one system around the model.

## How it works in practice

Add Clarify bias analysis to the training pipeline and Model Monitor to the endpoint, with override capture in the case system. The command block lists SageMaker endpoints as the inventory to attach monitoring to.

```bash
aws sagemaker list-endpoints --region us-east-1
aws sagemaker describe-endpoint --endpoint-name lending-review --region us-east-1
```

Step 1: document intended use, prohibited uses and decision impact. Build evaluation data that represents each applicant segment, run Clarify bias and explainability analysis, and record group metrics beside accuracy metrics in the model approval record.

Step 2: deploy through a versioned endpoint with shadow scoring for candidates. Enable Model Monitor with baselines from training data and CloudWatch alarms for data drift, model drift and prediction quality deviations.

Step 3: return reason codes with every flag, require human review for declines, and store reviewer overrides with rationale in the case system. Provide the applicant appeal path with corrected data handling.

Step 4: schedule periodic revalidation and drift reviews with the model risk owner outside the development team. Rehearse the freeze path: disable automated flagging for a segment and fall back to manual review without losing applications.

### Comparison

| Governance stage | Mechanism | Output evidence |
| --- | --- | --- |
| Pre deployment evaluation | Clarify bias analysis and held out test sets | Model card with group and accuracy metrics |
| Controlled rollout | Versioned endpoint and shadow scoring | Candidate versus incumbent comparison record |
| Production monitoring | Model Monitor drift and quality alarms | Drift reports and response actions |
| Human oversight | Reason codes, reviewer override, appeal path | Override log with rationale and reviewer |
| Periodic assurance | Scheduled revalidation by an independent owner | Revalidation report and change approvals |

:::predict The lending model’s overall accuracy is stable, but Model Monitor reports a new application channel whose input distributions differ from the training baseline, and reviewer overrides are rising in that channel. What should the risk owner do before allowing automated decisions there?
Pause automated decisions for the affected channel, route cases to human review, preserve the model and input evidence, and investigate drift and override patterns. Revalidate quality and subgroup fairness on representative recent data before deciding whether a corrected model can return through shadow comparison.
:::

:::warning Common pitfalls
- Deploying on average accuracy while never measuring outcomes for protected groups.
- Monitoring server health only, so input drift degrades decisions unnoticed.
- Letting the model auto decline with no reason codes, human review or appeal path.
- Retraining on recent data without repeating bias evaluation for the new version.
- Keeping model versions and training snapshots unrecoverable for investigation.
:::

:::exam-lens Exam focus
- Evaluate bias, explainability and accuracy on representative held out data before approval.
- Monitor drift and prediction quality in production with alarmed response playbooks.
- Keep human review, reason codes and appeal paths in the decision design.
- Version models and data so any historic decision can be reproduced.
- Assign independent model risk ownership and periodic revalidation.
:::

## Summary

- Fairness metrics belong beside accuracy metrics in approval.
- Drift monitoring detects world changes that health checks miss.
- Overrides are training signal and governance evidence, not defects.
- Shadow scoring proves a candidate model before it decides.
- Reproducibility of past decisions requires versioned models and data.
