---
id: aif-l-2.2
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-2.2]
lang: en
title: "What generative AI does well, where it fails, and how to pick and measure a model"
summary: "The advantages and disadvantages of GenAI (hallucinations, interpretability, inaccuracy, nondeterminism), the factors for selecting a model, and the business metrics that show value."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
    title: "AIF-C01 exam guide, Domain 2 (AWS)"
    checked: 2026-11-24
    expect: ["hallucinations", "nondeterminism"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/generative-ai-lens/generative-ai-lens.html
    title: "Generative AI Lens (AWS Well-Architected)"
    checked: 2026-11-24
    expect: ["generative ai lens"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
    title: "Inference request parameters (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["temperature"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
    title: "Contextual grounding check (Amazon Bedrock Guardrails)"
    checked: 2026-11-24
    expect: ["contextual grounding"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An online retailer's leadership team approved a GenAI budget for the year. Three teams pitch at the same meeting. Marketing wants product descriptions for 50,000 catalog items in six languages. Legal wants a tool that tells customers their exact refund entitlement under consumer law. Customer care wants a chat assistant to handle "where is my order" questions. The CFO asks the head of AI: "Which of these will actually work, what can go wrong, which model should each use, and how will we know it paid off?"
:::

## What you need to know

### Advantages of GenAI

- **Adaptability**: one FM can summarize, translate, classify, extract and write, often with only a change of prompt. No separate model per task.
- **Responsiveness**: it answers in seconds, at any hour, and scales to many users at once.
- **Conversational capability**: users ask in natural language and follow up, without learning a query language.
- **Content generation**: drafts, descriptions, code, images and summaries are produced quickly, so people edit instead of starting from a blank page.
- **Low barrier to start**: pre-trained models through an API let a small team build a prototype in days.

### Disadvantages and limitations

- **Hallucinations**: the model produces fluent, confident text that is false, such as an invented policy, citation or product feature. It predicts plausible tokens; it does not check facts.
- **Inaccuracy**: even without inventing things, answers can be outdated (knowledge stops at the training cutoff), incomplete or wrong in detail.
- **Nondeterminism**: the same prompt can give different answers on different runs, especially with higher temperature. That makes testing and auditing harder.
- **Interpretability**: it is hard to explain why a large model produced a given output. Billions of parameters do not map to human-readable reasons.
- **Other limits**: bias inherited from training data, sensitivity to prompt wording, cost and latency of large models, and limits of the context window.

Grounding answers in trusted sources (retrieval), lowering temperature, validating outputs, and keeping a human in the loop reduce these risks but do not remove them.

### Matching use cases to strengths

| Use case | Fit | Why |
|---|---|---|
| Product descriptions in six languages | Good | Content generation and translation; a reviewer spot-checks; small errors are fixable |
| Exact refund entitlement under law | Poor as stated | Needs an exact, auditable answer; hallucination risk is a legal risk. Use rules for the decision, GenAI only to explain the result |
| "Where is my order" chat | Good with grounding | Conversational; answer must come from the order system via a tool or retrieval, not from the model's memory |

### Factors for selecting a model

- **Model type and modality**: text, image, embeddings, multi-modal.
- **Capabilities**: reasoning quality, languages, tool use, context window size.
- **Performance requirements**: quality on your own test set, not only public benchmarks.
- **Latency**: time to first token and total response time; smaller models are usually faster.
- **Cost**: price per input and output token, or per image; volume matters.
- **Constraints**: maximum input and output length, Region availability, quotas.
- **Compliance**: data residency, licensing terms, provider terms, certifications needed.
- **Model complexity and size**: bigger is not always better; a smaller model may meet the bar at a fraction of the cost.
- **Customization**: whether the model can be fine-tuned if prompts are not enough.

### Business value and metrics

The exam guide lists metrics to show value:

- **Efficiency**: time saved per task, tickets handled per agent.
- **Accuracy**: share of answers judged correct by reviewers or checks.
- **Conversion rate**: share of visitors who buy after reading the new descriptions or using the assistant.
- **Average revenue per user (ARPU)**: revenue divided by active users.
- **Customer lifetime value (CLV)**: total expected revenue from a customer over the relationship.
- **Return on investment (ROI)**: benefit minus cost, divided by cost.
- **Cross-domain performance**: how well one model serves several tasks or departments, which spreads its cost.

## How it works in practice

The head of AI answers the CFO with a one-page assessment.

```text
GenAI pitches: assessment (exec meeting, Q1)

1. Product descriptions (marketing)
   Verdict: GO
   Model: mid-size text model, strong multilingual, batch inference for cost
   Controls: style template, 5% human review sample, banned-claims list
   Metrics: hours saved per 1,000 items, conversion rate on updated pages vs control

2. Refund entitlement (legal)
   Verdict: REDESIGN
   Decision logic: rules engine (exact law), not the model
   GenAI role: explain the rules engine result in plain language, grounded in that result
   Metrics: complaint rate, legal escalations

3. Order status chat (customer care)
   Verdict: GO with grounding
   Model: small fast model with tool use
   Grounding: order status always fetched from the order API, never generated
   Controls: low temperature, contextual grounding check, hand-off to human
   Metrics: containment rate, customer satisfaction, cost per conversation
```

### Testing nondeterminism before launch

For the order-status chat, the team sends the same 100 test questions five times each. With temperature at 0.8 the answers vary in wording and sometimes in facts. At a low temperature the wording varies little, and every order fact matches the API because the model only restates what the tool returned. The team keeps the low setting and adds a check that blocks any answer whose order number or date does not match the tool result.

### Measuring payoff

Marketing runs an A/B test: half the catalog pages get new descriptions, half keep the old ones. After four weeks, conversion on the new pages is compared with the control. The cost side includes model tokens, reviewer time and engineering. That gives an ROI figure the CFO can check, instead of a general claim that "AI helped".

### Worked example: separate generation from a legal decision

The retailer's product-description team can use a model to draft copy because reviewers can correct wording before publication. The team should measure reviewer time, claim accuracy and conversion against pages that keep the existing descriptions. Six-language support is a model-selection requirement, so the bake-off must grade each language instead of relying on an English score. A low-cost model that misses product attributes in one language does not meet the business need.

Refund entitlement has a different failure cost. A rules engine should determine the exact entitlement from approved inputs and current policy. The model may explain the result in plain language, but it should not infer a refund amount from a conversation. For order status, the assistant can answer conversationally after retrieving current data from the order API. A validation check should compare identifiers and dates in the draft answer with the tool response. If the check fails, the assistant should ask a human to review.

For each proposal, record a baseline before launch. Product descriptions need a control group and a defined review sample. Order support needs repeated test questions because output can vary between runs. The team should report answer accuracy, response time, cost per conversation, reviewer effort and customer outcomes together. Those measures show whether the model meets the task and whether its benefits cover model, engineering and review costs.

:::predict The order-status assistant returns an order date that differs from the order API, although its answer sounds confident. Should the team tune the wording or block the answer?
Block it and route the case for review, because the API is the source of current order facts and fluency does not establish accuracy. Keep the validation tied to returned identifiers and dates, then include this case in repeated testing to measure whether the control catches similar mismatches.
:::

:::warning Common pitfalls
- **Using GenAI for exact, auditable decisions.** Let rules or classic systems decide; let GenAI explain.
- **Trusting fluent text.** Fluency is not accuracy. Ground answers and validate facts.
- **Testing once.** Nondeterministic output needs repeated runs and a test set.
- **Choosing the biggest model by default.** Measure quality, latency and cost on your own data; a smaller model often wins.
- **Measuring only technical scores.** Leadership funds outcomes: conversion, efficiency, revenue, ROI.
:::

:::exam-lens Exam focus
- List the advantages of GenAI: adaptability, responsiveness, conversation and content generation.
- Identify disadvantages: hallucinations, interpretability, inaccuracy and nondeterminism, and how to reduce them.
- Choose a model using type, capability, performance, latency, cost, constraints, compliance and complexity.
- Pick business metrics such as efficiency, accuracy, conversion rate, ARPU, CLV and ROI.
:::

## Summary

- GenAI is flexible, fast and conversational and can draft content at scale.
- It can hallucinate, be wrong, vary between runs and resist explanation.
- Match it to tasks where a reviewed or grounded answer is acceptable; use rules for exact outcomes.
- Select models on measured quality, latency, cost and compliance, not size alone.
- Prove value with business metrics such as conversion, efficiency and ROI.
