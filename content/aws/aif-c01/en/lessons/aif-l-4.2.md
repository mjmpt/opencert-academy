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

:::brief Scenario
A consumer lender declines a loan application online. The customer complains to the regulator that "a computer said no and nobody could tell me why". The regulator asks the lender to show how the credit model reaches decisions, what data it was trained on, how it was tested, and what customers are told. The lender's model risk team finds that the model's documentation is a slide deck from two years ago, and the customer letter says only "your application did not meet our criteria". The head of model risk must fix both the evidence and the customer experience.
:::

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

### Worked review of an explanation request

An explanation package should answer different questions for different readers. A customer needs a concise, accurate reason and a route to challenge a consequential decision. A model-risk reviewer needs the version, intended use, evaluation population, subgroup results, feature-attribution method, limitations, and approval record. An engineer needs enough detail to reproduce a particular prediction and investigate a feature that behaved unexpectedly. Putting the same raw model details in every response is not useful transparency. The team should decide which evidence is public, which is available to an affected person, and which belongs in a controlled audit record.

For an individual prediction, feature attributions can show which inputs contributed to the model's output. They describe the model's behavior on that prediction, not a causal explanation of the person's circumstances. A high attribution for one feature does not prove that changing that feature would produce the predicted outcome. The explanation also depends on the baseline, feature representation, and model version used by the tool. Keep the original prediction and attribution together, note the version and evaluation context, and have a reviewer compare the explanation with the business rule and source data. If the explanation appears to rely on an invalid proxy, treat that as a model review finding rather than rewriting the customer letter to sound more confident.

Documentation makes those checks repeatable. A Model Card can record intended use, training data sources, known limits, test results, risk rating, owner, and approvals. It should change when the model, data, or use changes. Bedrock evaluations can provide documented and repeatable results for a foundation model or knowledge base, but those results do not replace an evaluation of the application decision and its user effects. For a model trained or hosted elsewhere, record the available architecture, license, and data documentation, and state what remains unknown. Do not imply that published weights reveal all training data or internal reasoning.

The apparent performance advantage of a complex model should be weighed against the cost of explaining and governing it. Compare candidates on the same held-out data and decision objective. Ask whether the difference is meaningful for users, whether subgroup performance is acceptable, and whether a simpler model can meet the required quality. In regulated settings, human review and appeal are part of the design, not an afterthought for errors. Record who can override a result, how a challenge is handled, and whether feedback changes future evaluation. A reviewer should be able to trace a decision without exposing unrelated private information or publishing details that would weaken safeguards.

A useful review pack also distinguishes model evidence from workflow evidence. A stable benchmark score says how a model performed on a stated test set; it does not show that live inputs follow the same distribution, that the application uses the output correctly, or that a user receives an understandable notice. Keep the data split, metric definition, evaluation date, and model version with each result. If the live population or decision policy changes, compare it with the original assumptions and schedule a new evaluation. Avoid comparing a candidate's score from one dataset with a prior model's score from another and calling the difference a model improvement.

Explanations need their own quality check. Review a sample of attributions with domain experts and affected-user scenarios. Look for unstable reasons across nearly identical inputs, missing important features, or reasons that cannot be translated into a truthful and actionable explanation. A human reviewer should be able to disagree and record why. If the explanation tool is approximate, disclose that limitation where relevant and do not present a feature ranking as a causal statement. These controls let a team give meaningful reasons while preserving the distinction between an estimate, a policy decision, and a fact about the customer.

:::predict A credit model's Model Card limits its intended use to unsecured personal loans. A business team proposes using the same score to set insurance rates because its published AUC is strong and per-decision explanations are available. What should the model-risk owner require before any reuse?
Do not treat performance and explanations for the loan task as approval for a different use. Define the proposed insurance use and affected population, review legal and policy requirements, and evaluate the model on representative insurance data, including subgroup outcomes and the consequences of errors. Document the new limits, explanation and appeal path, and required human oversight in the Model Card and approval record. Keep the score out of insurance pricing until the new use passes its own review.
:::

```oca-lab
{
  "id": "aif-c01-model-explanation-review",
  "type": "branch",
  "title": "Give a useful reason and preserve review evidence",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A customer disputes a loan decline. The current record has a per-decision SHAP attribution, but the draft letter lists raw feature names and gives no appeal route. What should the team prepare?",
      "choices": [
        {
          "label": "Send the feature list as-is because the attribution is the model’s exact causal reasoning.",
          "verdict": "avoid",
          "outcome": "The customer receives jargon and a causal claim the explanation method does not establish.",
          "explain": "Feature attribution describes model behavior and is an approximation, not proof that changing a feature would cause a different result. Translate supported reasons into plain language and preserve a route for review."
        },
        {
          "label": "Translate the supported reasons into plain language, state the main limits, and provide a human appeal path.",
          "verdict": "best",
          "outcome": "The customer receives an actionable explanation and a way to challenge the decision.",
          "explain": "Human-centered explanations should be understandable and actionable. Keep the per-decision attribution and model version in the controlled record for reviewers, not as unexplained customer-facing jargon.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A regulator asks how the decision was tested and who approved the model version. Which evidence should the risk team provide?",
      "choices": [
        {
          "label": "Publish every model parameter and the complete internal training corpus to all customers.",
          "verdict": "avoid",
          "outcome": "The disclosure can expose private data or sensitive implementation details without answering the regulator’s specific questions.",
          "explain": "Transparency should match the audience. Auditors may need detailed controlled evidence; customers need clear reasons and a challenge path, not unrestricted internal data."
        },
        {
          "label": "Provide the current Model Card, evaluation and subgroup results, owner and approval record, and a sampled decision with its attribution.",
          "verdict": "best",
          "outcome": "The reviewer can connect the intended use and limitations to versioned test evidence and accountability.",
          "explain": "A Model Card documents intended use, risk, data, evaluations, owners, and approvals. Pair it with per-decision evidence while keeping sensitive details access-controlled."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming explainable means transparent.** A complex model can be explained per decision without being transparent overall.
- **Choosing the most accurate model without weighing explainability.** In regulated decisions, a small accuracy gain may not justify an opaque model.
- **Explanations full of jargon.** Customers need plain, actionable reasons.
- **No feedback path.** Users must be able to question and appeal decisions.
- **Documentation that is never updated.** Keep model cards current with each version.
:::

:::exam-lens Exam focus
- Distinguish transparent, explainable and opaque models.
- Identify tools: SageMaker Model Cards, Bedrock evaluations, Clarify, open source models, data documentation and licensing.
- Explain the tradeoffs between interpretability and performance, and between safety and transparency.
- Describe human-centered design principles: decision transparency and user-feedback mechanisms.
:::

## Summary

- Transparent models can be read directly; explainable models can give reasons for each output.
- Model Cards document purpose, data, evaluation, owners and limits in one place.
- SHAP feature attributions explain which inputs drove a prediction.
- Weigh interpretability against performance, and transparency against safety.
- Tell people when AI decides, give plain reasons, and offer a way to appeal.
