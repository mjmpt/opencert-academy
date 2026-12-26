---
id: aif-l-3.1
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-3.1]
lang: en
title: "Designing FM applications: model selection, inference parameters, customization cost and agents"
summary: "How to choose a foundation model, what temperature, top P and length limits do, how prompt caching helps, how pre-training, fine-tuning, in-context learning, RAG and distillation compare on cost, and where agents fit."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
    title: "Inference request parameters (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["temperature"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
    title: "Prompt caching (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["prompt caching", "cache checkpoint"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
    title: "Customize your model (Amazon Bedrock)"
    checked: 2026-11-24
    expect: ["distillation", "fine-tuning"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents.html
    title: "Amazon Bedrock Agents"
    checked: 2026-11-24
    expect: ["agents"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
    title: "AIF-C01 exam guide, Domain 3 (AWS)"
    checked: 2026-11-24
    expect: ["prompt caching", "in-context learning"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A bank's digital team is building an assistant for relationship managers. It must answer questions about internal product rules, summarize long client meeting notes, work in English and Spanish, and respond in under three seconds. The first prototype used the largest model available with default settings: answers were good but slow and expensive, and sometimes "creative" with interest rates. The tech lead receives a design review ticket: "Choose the right model and settings, decide how to customize it, and estimate the cost of each option."
:::

## What you need to know

### Selection criteria for a foundation model

The exam guide lists the main criteria:

- **Cost**: price per input and output token (or per image), at your expected volume.
- **Modality**: text only, images, audio, video, embeddings, or multi-modal.
- **Latency**: time to first token and total response time. Smaller models are usually faster.
- **Multi-lingual support**: quality in each language you need, not just "supports Spanish".
- **Model size and complexity**: more parameters often means better reasoning but higher cost and latency.
- **Customization**: whether the model supports fine-tuning or distillation if prompting is not enough.
- **Input and output length**: the context window and maximum output tokens.
- **Prompt caching**: whether the model supports caching repeated prompt prefixes to cut cost and latency.

### Inference parameters

Inference parameters change how the model picks each next token. Amazon Bedrock documents them per model; the common ones are:

| Parameter | Effect | Typical use |
|---|---|---|
| Temperature | Higher values make output more random and varied; lower values make it more focused and predictable | Low for facts and rules; higher for brainstorming |
| Top P | Limits choices to the most likely tokens whose probabilities add up to P | Lower for focused answers |
| Top K | Limits choices to the K most likely tokens | Lower for focused answers |
| Maximum length (max tokens) | Caps the number of output tokens | Control cost, latency and verbosity |
| Stop sequences | Strings that end generation when produced | Stop at the end of a field or section |

Input length matters too: a longer prompt costs more and takes longer to process. For the bank's product-rule answers, a low temperature reduces invented numbers. For meeting summaries, a cap on output length keeps summaries short and cheap.

### Prompt caching

**Prompt caching** in Amazon Bedrock lets supported models reuse a prompt prefix that repeats across requests, such as long system instructions or a reference document. It reduces latency and input token cost. You mark a **cache checkpoint** after the static part of the prompt; the cache has a time to live (many models support five minutes) that resets on each hit. Keep static content at the start of the prompt and changing content at the end.

### Customization approaches and their cost

| Approach | What changes | Cost profile | Fits when |
|---|---|---|---|
| In-context learning (prompting, few-shot examples) | Nothing in the model; examples and instructions go in the prompt | Lowest upfront cost; more input tokens per call | First choice; quick to change |
| RAG | Nothing in the model; relevant documents retrieved and added to the prompt | Moderate: embeddings, vector store, retrieval per call | Answers must use current or private documents |
| Fine-tuning | Model weights adjusted with labeled examples | Training cost per token processed, model storage, often dedicated hosting | Consistent style, format or task behavior not reachable by prompting |
| Distillation | A smaller student model is fine-tuned on responses from a larger teacher | Training cost, then cheaper and faster inference | High volume where a smaller model must match a big model on one task |
| Continued pre-training | Model trained further on large unlabeled domain text | High training cost | Specialized vocabulary or domain knowledge |
| Pre-training from scratch | A new model built on huge data | Highest by far | Rarely justified outside model providers |

The rule of thumb: start with prompting, add RAG for knowledge, consider fine-tuning or distillation for behavior and cost at scale, and leave pre-training to model providers.

### AI agents and their business applications

An **AI agent** uses an FM to plan steps and call tools to complete a task, not just answer a question. Business applications include customer service agents that change orders, IT agents that reset access or open tickets, finance agents that reconcile invoices, and research agents that gather and summarize information. Agents add value when a task needs several steps across systems. They also add risk, because they act, so they need scoped tools, approvals and logging.

## How it works in practice

The tech lead runs a small bake-off on 150 real questions and 30 meeting notes in both languages.

```text
Model bake-off (design review DR-114), same prompts, temperature 0.2

Model         Quality (graded)  ES quality  p50 latency  Cost per 1,000 requests
Large         94%               93%         6.8 s        high
Medium        92%               91%         2.1 s        medium
Small         81%               74%         0.9 s        low

Decision: Medium model
  Settings: temperature 0.2, top P 0.9, max tokens 400 (answers), 250 (summaries)
  Stop sequence: "</answer>"
  Prompt caching: cache checkpoint after the 3,500-token system prompt + product rule summary
  Knowledge: RAG over the product rule library (answers cite the rule ID)
  Customization: none for now; revisit distillation if volume passes 1 M requests/month
```

### Why not fine-tune now

The interest-rate errors came from the model guessing numbers it did not have. Fine-tuning would teach it the rules as of the training date, and every rate change would need retraining. RAG fetches the current rule document for each question, so updates are a document change, not a training job. Fine-tuning would make sense later if the team needs a fixed answer style that prompting cannot hold.

### Effect of the settings

With temperature 0.2 the model sticks closely to retrieved rules. The 400-token cap stops long, chatty answers, which cut p50 latency further and reduced output tokens per call by about a third. The cached system prompt is read from cache on most calls, so the large fixed part of each prompt costs less and processes faster.

:::predict In the bake-off, the large model scores 94% but takes 6.8 seconds, while the medium model scores 92% and responds in 2.1 seconds against a three-second target. Which should the team select for the current design?
Select the medium model because it meets the response target and is close to the large model's measured quality at a lower cost. Keep the test set and language grades, then revisit the choice if a business requirement changes or monitoring shows quality below the agreed threshold.
:::

:::warning Common pitfalls
- **Picking the biggest model by default.** Test on your own data; a medium model may meet the bar at lower cost and latency.
- **Raising temperature for factual tasks.** Higher temperature adds randomness and can increase invented details.
- **Fine-tuning to add changing facts.** Use RAG for knowledge that changes; fine-tune for behavior and format.
- **Putting variable text before static text.** Prompt caching works on a stable prefix; changing the start breaks the cache.
- **Treating agents as chatbots.** Agents act through tools and need controls on what they may do.
:::

:::exam-lens Exam focus
- Choose an FM using cost, modality, latency, languages, size, customization, input and output length, and prompt caching.
- Explain the effect of temperature, top P, top K, maximum length and stop sequences.
- Rank customization approaches by cost: in-context learning, RAG, fine-tuning, distillation, pre-training.
- Describe what AI agents are and name business applications.
:::

## Summary

- Select models on measured quality, latency and cost in your languages, not on size alone.
- Low temperature gives focused, repeatable output; max tokens controls length, cost and latency.
- Prompt caching reuses a static prompt prefix to cut cost and latency.
- Prompting and RAG are cheap and flexible; fine-tuning and distillation cost more upfront; pre-training costs most.
- Agents plan and act through tools to complete multi-step business tasks.
