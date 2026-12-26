---
id: aif-l-3.3
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-3.3]
lang: en
title: "Training and fine-tuning foundation models, and preparing the data"
summary: "Pre-training, fine-tuning, continued pre-training, distillation and reinforcement fine-tuning, the fine-tuning methods (instruction tuning, domain adaptation, transfer learning), and how to curate, govern, size and label data, including RLHF."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
    title: "Customize your model (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["fine-tuning", "reinforcement fine-tuning", "distillation", "labeled"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
    title: "Model distillation (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["distillation"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/how-it-works-training.html
    title: "Train a model with Amazon SageMaker AI"
    checked: 2026-11-24
    expect: ["training"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
    title: "Amazon SageMaker Ground Truth"
    checked: 2026-11-24
    expect: ["ground truth"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
    title: "AIF-C01 exam guide, Domain 3 (AWS)"
    checked: 2026-11-24
    expect: ["instruction tuning", "transfer learning"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A law firm uses a general foundation model to draft first versions of client letters. The partners like the speed but not the result: the letters do not follow the firm's structure, use American spelling for British clients, and miss the firm's standard caveats. Prompting with long examples helps but makes every call slow and expensive. The knowledge management lead proposes customizing a model and asks the IT team for a plan: "Which kind of training do we need, what data must we prepare, and what governance applies, given that the data is client correspondence?"
:::

## What you need to know

### The key elements of training an FM

- **Pre-training**: training a model from scratch on a very large, broad, mostly unlabeled dataset (web text, books, code) so it learns language in general. It needs massive compute and is done by model providers, not by most customers.
- **Fine-tuning**: taking a pre-trained model and training it further on a smaller, task-specific, usually **labeled** dataset of prompt and response pairs. The model's weights change so it performs better on that task.
- **Continued pre-training** (also called continuous pre-training): training the pre-trained model further on large amounts of **unlabeled** domain text, such as legal judgments or medical literature, so it learns the vocabulary and knowledge of that domain.
- **Distillation**: transferring knowledge from a large **teacher** model to a smaller **student** model. Amazon Bedrock generates responses from the teacher for your prompts and fine-tunes the student on them, giving a faster, cheaper model for that use case.

Amazon Bedrock currently lists supervised fine-tuning, reinforcement fine-tuning and distillation as its customization methods. Reinforcement fine-tuning learns from scores returned by reward functions you define, instead of from fixed labeled answers.

### Methods for fine-tuning

| Method | Idea | Example |
|---|---|---|
| Instruction tuning | Train on many examples of instructions and ideal responses so the model follows instructions in a set way | "Draft a letter confirming..." -> firm-style letter |
| Domain adaptation | Adapt the model to a field's language and conventions | Legal terms, British spelling, citation style |
| Transfer learning | Reuse what a model learned on one task as the starting point for another | Start from a general model, adapt to letter drafting |
| Continued pre-training | Feed unlabeled domain text to deepen domain knowledge | Thousands of anonymized past judgments |

Fine-tuning itself is a form of transfer learning: the general knowledge transfers, and the new data shapes the behavior.

### Preparing data for fine-tuning

The exam guide names the key aspects:

- **Data curation**: select high-quality, relevant examples. Remove duplicates, errors, outdated templates and anything you would not want the model to copy. Quality beats quantity.
- **Governance**: confirm you have the right to use the data, remove or mask personal and confidential information, record where data came from, control who can access it, and follow retention rules.
- **Size**: enough examples to cover the variety of the task. A few hundred to a few thousand good pairs is a common starting range for fine-tuning; continued pre-training needs far more text. Check the model's documented limits.
- **Labeling**: for supervised fine-tuning, each example needs a correct response. Experts write or approve them. Tools such as SageMaker Ground Truth can manage labeling work.
- **Representativeness**: the data should reflect real requests: all letter types, client types and edge cases. If 90 percent of examples are one letter type, the model will be weak on the rest.
- **Splits**: keep validation and test examples separate from training data.

### Reinforcement learning from human feedback (RLHF)

**RLHF** aligns a model with human preferences. People compare or rank several model responses to the same prompt. Those rankings train a reward model, and the FM is then optimized to produce responses the reward model scores highly. Model providers use RLHF to make models more helpful and safer. For customers, the same idea appears as collecting human preference data, or as reward-based reinforcement fine-tuning.

### Cost and effort compared

| Approach | Data needed | Relative cost |
|---|---|---|
| Prompting with examples | A few examples | Lowest, but adds tokens to every call |
| Fine-tuning | Hundreds to thousands of labeled pairs | Moderate: training per token processed, model storage, hosting |
| Distillation | Prompts (teacher writes responses) | Moderate training, then cheaper inference |
| Continued pre-training | Large unlabeled domain corpus | High |
| Pre-training | Huge broad corpus | Highest |

Amazon Bedrock charges model training by tokens processed (training data tokens times epochs) plus monthly storage for the custom model.

## How it works in practice

The IT team writes the customization plan.

```text
Letter drafting model: customization plan (KM-77)

Goal        Letters in firm structure, British spelling, standard caveats
Method      Supervised fine-tuning (instruction tuning) on a Bedrock base model
Why not     Continued pre-training: problem is style and format, not domain knowledge
            RAG: caveats and structure are behavior; RAG is kept for case facts later

Data
  Source      12,000 sent letters (2022-2026), DMS export
  Curation    keep partner-approved letters only -> 3,100
              drop duplicates and superseded templates -> 2,400
  Governance  client names, addresses, case numbers masked by script + manual check
              legal sign-off on use of correspondence for training
              training bucket encrypted with KMS, access: 3 named engineers
  Format      JSONL, one record per line: {"prompt": "...", "completion": "..."}
  Labels      prompt = instruction written by associates; completion = approved letter
  Balance     8 letter types, 250 to 350 examples each
  Split       2,000 train / 200 validation / 200 test (test kept untouched)

Evaluation   partners grade 100 test letters: structure, spelling, caveats, accuracy
Deployment   custom model; inference capacity per Bedrock rules for custom models
```

### What one training record looks like

```text
{"prompt": "Draft a letter to the client confirming receipt of the signed lease and
 explaining the next step (registration). Client is a UK individual.",
 "completion": "Dear [CLIENT NAME],\n\nThank you for returning the signed lease, which
 we received on [DATE]. ... This letter does not constitute advice on matters outside
 the scope of our engagement.\n\nYours sincerely,\n[FEE EARNER]"}
```

### What the partners saw

After fine-tuning, 91 of 100 test letters followed the firm structure and included the right caveats, compared with 54 from the base model with a short prompt. Prompts became much shorter because the style no longer needed long examples in every call, which cut input tokens per letter.

:::predict Should the law firm's team fine-tune its model to remember current filing deadlines?
Evidence: the proposed examples teach letter structure and caveat placement, while the firm also handles changing case details and legal deadlines. Keep changing facts in an approved retrieval source or reviewed case context, and use fine-tuning only to reinforce stable response behavior such as structure and tone. Before training, verify that each example is authorized, current for the behavior being taught, correctly labeled, and representative of the letter types. Hold out separate examples for evaluation. After training, compare the tuned model with the base model using the same prompts and review criteria. A high score on examples that were used for training does not show that the model will handle a new matter correctly. Legal staff remain responsible for reviewing substantive claims before sending a letter.
:::

:::warning Common pitfalls
- **Fine-tuning to add facts that change.** Laws and case details change; use RAG for facts and fine-tuning for behavior.
- **Training on unreviewed data.** The model copies mistakes and old templates. Curate first.
- **Skipping governance.** Client or personal data in training sets needs legal basis, masking and access control.
- **Unbalanced examples.** A model trained mostly on one letter type does poorly on the others.
- **Confusing continued pre-training with fine-tuning.** Continued pre-training uses unlabeled domain text; fine-tuning uses labeled prompt and response pairs.
:::

:::exam-lens Exam focus
- Distinguish pre-training, fine-tuning, continued pre-training and distillation.
- Describe instruction tuning, domain adaptation and transfer learning.
- Explain data preparation: curation, governance, size, labeling and representativeness.
- Describe RLHF and why it aligns models with human preferences.
:::

## Summary

- Pre-training builds general ability; fine-tuning adapts behavior with labeled examples.
- Continued pre-training adds domain knowledge from unlabeled text; distillation makes a smaller model act like a larger one.
- Good fine-tuning data is curated, governed, labeled, balanced and representative.
- RLHF uses human rankings to train a reward signal that shapes model behavior.
- Training is billed on tokens processed, and custom models add storage and hosting cost.
