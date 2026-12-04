---
id: aif-l-4.2
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-4.2]
lang: en
title: "Transparent and explainable models: tools, tradeoffs and human-centered design"
summary: "The difference between transparent and opaque models, the tools that document and explain them (SageMaker Model Cards, Bedrock evaluations, Clarify, open models and licensing), the tradeoff between interpretability and performance, and human-centered design for explainable AI."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
    title: "Amazon SageMaker Model Cards"
    checked: 2026-11-24
    expect: ["model cards"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain4.html
    title: "AIF-C01 exam guide, Domain 4 (AWS)"
    checked: 2026-11-24
    expect: ["sagemaker model cards"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
    title: "Evaluate the performance of Amazon Bedrock resources"
    checked: 2026-11-24
    expect: ["evaluation"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-model-explainability.html
    title: "Model explainability (Amazon SageMaker Clarify)"
    checked: 2026-11-24
    expect: ["shap", "feature attribution"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A consumer lender declines a loan application online. The customer complains to the regulator that "a computer said no and nobody could tell me why". The regulator asks the lender to show how the credit model reaches decisions, what data it was trained on, how it was tested, and what customers are told. The lender's model risk team finds that the model's documentation is a slide deck from two years ago, and the customer letter says only "your application did not meet our criteria". The head of model risk must fix both the evidence and the customer experience.

## What you need to know

### Transparent and explainable versus opaque

- A **transparent** model is one whose workings can be inspected and understood: you can see how inputs lead to outputs. A short decision tree or a linear model with a few features is transparent: each weight or rule can be read.
- An **explainable** model is one for which you can give a useful reason for a particular output, even if the model itself is complex. Explanation tools estimate which inputs mattered most for a decision.
- An **opaque** (black box) model, such as a deep neural network or a large foundation model, has millions or billions of parameters. Nobody can read its reasoning directly.

Transparency also covers the **process**: what data was used, who built the model, how it was tested, what its limits are and who approved it.

### Why it matters

- **Regulation**: credit, insurance, hiring and healthcare decisions often require a reason the person can understand.
- **Trust**: customers and staff accept decisions they can understand.
- **Debugging**: explanations reveal when a model relies on a wrong or unfair feature.
- **Accountability**: documented models have owners and approvals.

### Tools for transparency and explainability

| Tool | What it provides |
|---|---|
| Amazon SageMaker Model Cards | A single place to document a model: intended use, risk rating, training details, evaluation results, owners, approvals |
| Amazon SageMaker Clarify | Feature attributions based on SHAP (Shapley values) for whole models and individual predictions, plus partial dependence plots (no longer open to new customers) |
| Amazon Bedrock evaluations | Documented, repeatable evaluation results for FMs and knowledge bases |
| Open source models | Published weights and architecture you can inspect and test |
| Open data and documentation | Published information on training data sources |
| Licensing | Clear terms on how a model and its outputs may be used |

**SHAP** is based on the Shapley value from cooperative game theory. It assigns each feature an importance value for a specific prediction, for example "debt-to-income ratio pushed this score down most".

### The tradeoffs

- **Interpretability versus performance**: simpler, transparent models are easier to explain but may be less accurate on complex data. Complex models may score higher but are harder to explain. Measure both: if a transparent model is within an acceptable margin of the complex one, the transparent one may be the better choice for a regulated decision.
- **Safety versus transparency**: publishing every detail of a model's guardrails or training data can help attackers bypass them or expose private data. Some transparency is given to auditors rather than the public.
- **Explanations are approximations**: feature attributions describe the model's behavior; they are not proof of causation.

### Human-centered design for explainable AI

- **AI decision transparency**: tell people when AI is involved and what it decided, in plain language, with the main reasons.
- **Actionable explanations**: say what would change the outcome ("a lower credit card balance would improve your result"), not a list of model internals.
- **User-feedback mechanisms**: let users question, correct or appeal a decision, and route that feedback to a human and back into model improvement.
- **Right level of detail for each audience**: customers need simple reasons; auditors need full documentation and test results.
- **Human oversight**: a person can review and override high-impact decisions.

## How it works in practice

The model risk team rebuilds the evidence and the customer letter.

```text
Credit model: transparency pack (regulator request REG-88)

SageMaker Model Card: credit-score-v7
  Intended use       Unsecured personal loans up to 25,000; not for mortgages
  Risk rating        High
  Training data      2019-2025 applications, 1.2 M rows; sources and exclusions listed
  Features           24 (no protected attributes; proxy review attached)
  Algorithm          Gradient-boosted trees
  Evaluation         AUC 0.81 on 2025 hold-out; subgroup results by age and gender
  Explainability     SHAP attributions computed per decision and stored 7 years
  Owner / approver   Credit risk modelling / Model risk committee, 2026-03-14
  Limitations        Thin credit files score less reliably; such cases go to manual review

Comparison kept on file
  Logistic regression (transparent): AUC 0.78
  Boosted trees + SHAP (chosen):     AUC 0.81
  Rationale: gain judged material; explainability met through per-decision SHAP
```

### The new customer letter

```text
We were not able to approve your loan application on 12 November.
The main reasons were:
  1. Your current credit card balances are high compared with your income.
  2. You have had two missed payments in the last 12 months.
What could help: reducing card balances or a longer record of on-time payments.
You can ask a member of our team to review this decision: reply to this letter
or call us. A person, not the computer, will review your case.
```

The reasons come from the top SHAP attributions for that application, translated into plain language. The appeal route is a user-feedback mechanism: every appeal is logged, reviewed by a person, and the outcomes feed into the quarterly model review.

### What the regulator receives

The model card, the evaluation and subgroup results, a sample of decisions with their attributions, the letter template, and the appeal statistics. Each piece answers one of the regulator's questions.

## Common pitfalls

- **Assuming explainable means transparent.** A complex model can be explained per decision without being transparent overall.
- **Choosing the most accurate model without weighing explainability.** In regulated decisions, a small accuracy gain may not justify an opaque model.
- **Explanations full of jargon.** Customers need plain, actionable reasons.
- **No feedback path.** Users must be able to question and appeal decisions.
- **Documentation that is never updated.** Keep model cards current with each version.

## Exam focus

- Distinguish transparent, explainable and opaque models.
- Identify tools: SageMaker Model Cards, Bedrock evaluations, Clarify, open source models, data documentation and licensing.
- Explain the tradeoffs between interpretability and performance, and between safety and transparency.
- Describe human-centered design principles: decision transparency and user-feedback mechanisms.

## Summary

- Transparent models can be read directly; explainable models can give reasons for each output.
- Model Cards document purpose, data, evaluation, owners and limits in one place.
- SHAP feature attributions explain which inputs drove a prediction.
- Weigh interpretability against performance, and transparency against safety.
- Tell people when AI decides, give plain reasons, and offer a way to appeal.
