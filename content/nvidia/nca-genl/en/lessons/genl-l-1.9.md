---
id: genl-l-1.9
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-1.9]
lang: en
title: "Prompt engineering for desired results"
summary: "Prompts are natural language code: system rules, task, delimited data, and demonstrating examples. Output contracts turn quality into checkable properties: schema, length, citations, sufficiency behaviour. Few shot examples fix format and tone more reliably than abstract instruction. Prompt changes ship with frozen test sets and measured scores, under version control. Injection resistance comes from hierarchy, delimiters, and validation, not hopeful wording."
origin: ai-draft
sources:
  - url: https://developer.nvidia.com/blog/an-introduction-to-large-language-models-prompt-engineering-and-p-tuning/
    title: "An Introduction to Large Language Models: Prompt Engineering and P-Tuning (NVIDIA Developer Blog)"
    checked: 2026-12-10
    expect: ["prompt engineering"]
  - url: https://learn.microsoft.com/en-us/azure/foundry/openai/concepts/prompt-engineering
    title: "Prompt Engineering Techniques (Microsoft Learn)"
    checked: 2026-12-10
    expect: ["prompt engineering", "grounding context"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A support copilot answers accurately but formats every reply differently, from one paragraph to a wall of bullets. The team keeps rewriting the prompt by taste. The senior engineer asks you to rebuild the prompt as an engineered artefact: a written contract, test inputs, and measured variants instead of opinions.
:::

:::predict A prompt change improves JSON validity from 91% to 97% across 100 test cases, but 70 cases are paraphrases of the examples used while drafting the prompt. The remaining 30 include only one refusal case. What should the reviewer conclude and request?
Treat the gain as provisional because the evaluation set is contaminated by prompt development and poorly covers refusal behavior. Freeze the prompt, evaluate on a held-out set with representative normal, malformed, and refusal cases, and inspect schema violations by category before claiming improvement.
:::

## What you need to know

### Anatomy of an instruction

A prompt is code written in natural language. Effective prompts separate roles: a system message states the assistant persona, hard rules, and output contract; user messages carry the task and the data. Instructions work best when they are specific, ordered, and free of contradictions. State what to do, what to avoid, and what to do when information is missing. Delimit untrusted input with clear markers so instructions inside documents cannot hijack the task. Few shot examples demonstrate the desired behaviour more reliably than abstract descriptions do: two or three input output pairs fix format, tone, and edge case handling. Temperature and other sampling settings shape randomness, and low values suit factual support replies. The system prompt is a security boundary as well as a quality tool, because it defines which instructions the model must refuse to override.

### Output contracts

Desired results need a defined output shape. Contracts specify structure, such as JSON keys or a fixed heading sequence, allowed values, length limits, and citation requirements. A contract turns evaluation into checking: either the output matches the schema or it does not. For free text tasks, contracts specify audience, tone, mandatory elements, and forbidden content. Retrieval grounded prompts add a grounding contract: answer only from the supplied context, quote or cite it, and state insufficiency plainly when the context lacks the answer. Contracts also protect downstream code. A parser that expects a verdict field fails loudly on free form prose, which is exactly the failure the team should want. Prose that looks right and parses wrong is the most expensive kind of wrong.

### Iterating with evaluation

Prompt iteration without evaluation is taste dressed as engineering. Freeze a test set of representative inputs with expected properties. Change one element of the prompt at a time: instruction wording, examples, or output contract. Measure format compliance, factual correctness against sources, and refusal behaviour on adversarial inputs. Keep prompts under version control with the test set, so a regression is attributable to a specific change. Beware overfitting to the test set: a prompt tuned to fifty examples may fail on the fifty first. Rotate in fresh examples periodically. Prompt engineering is empirical work. The senior engineer expectation at associate level is disciplined iteration with records, not clever phrasing adopted because it read well in a demo.

### Common prompt failure modes

Models follow recent and salient instructions more than distant ones, so critical rules belong near the task as well as in the system message. Long contexts dilute attention, and irrelevant retrieved chunks actively harm answers. Contradictory instructions produce arbitrary compliance. Vague quality words such as good or helpful transfer responsibility to the model. Leading questions import false premises, which the model then elaborates confidently. Prompt injection through retrieved documents or user text remains the standing security concern, addressed by delimiters, instruction hierarchy, and output validation rather than by hopeful wording. Naming the failure mode before tuning prevents the team from treating a retrieval problem with prompt edits, or a prompt problem with more retrieval. Diagnosis precedes editing, in prompts as in every other part of this course.

### Keeping prompts maintainable as systems grow

A prompt inside a working system is code, and it deserves the same maintenance discipline as code. Version prompts alongside model and retrieval configuration, so a behaviour change can be rolled back and attributed. Separate the stable system instructions from variable user content and retrieved context, and keep each layer readable enough for a reviewer to audit. Maintain a regression set of representative inputs with expected properties, such as required format, grounded refusal when context is absent, and length discipline, and run it after every prompt, model, or retrieval change. Watch for prompt bloat, where successive fixes pile wishes into one long instruction block until contradictions appear. Prefer explicit output schemas and worked examples over hopeful adjectives. Record who changed the prompt, what failure prompted the change, and which test proved the fix. Teams that treat prompts as maintained artifacts ship predictable behaviour. Teams that treat them as disposable text rediscover the same failures in rotation.

## How it works in practice

Rebuild the support prompt as an engineered artefact. First, write the output contract: JSON with answer, citations, and a sufficiency flag, plus the grounding rule and the insufficiency behaviour. Second, add two few shot examples, one sufficient case and one insufficient case, so format and refusal behaviour are demonstrated rather than described. Third, freeze thirty test questions, including two injection attempts inside the context markers. Fourth, run the current prompt and the new prompt on the frozen set and score format compliance, correctness, and injection resistance. Fifth, keep the winner under version control with its scores, and schedule a fresh test set rotation. The team stops arguing about taste because the artefact carries its evidence with it.

```json
{
  "messages": [
    {
      "role": "system",
      "content": "You answer support questions using only the supplied context. Reply with JSON keys: answer, citations, sufficient. If context is insufficient, set sufficient to false and say what is missing."
    },
    {
      "role": "user",
      "content": "<context>Refunds are available within 30 days of purchase.</context>\nQuestion: How long do I have to request a refund?"
    }
  ],
  "temperature": 0
}
```

### Comparison

| Technique | What it controls | When to prefer it |
| --- | --- | --- |
| System instructions | Persona, hard rules, refusal behaviour | Always; it is the instruction hierarchy anchor |
| Few shot examples | Format, tone, edge case handling | When descriptions fail to fix output shape |
| Output contract | Schema, length, citation duties | Whenever downstream code consumes the reply |
| Delimiters for untrusted input | Injection resistance | Whenever documents or users supply text |
| Versioned evaluation | Measured improvement over taste | Every prompt change that ships |

:::warning Common pitfalls
- Tuning by taste: Rewriting prompts because output felt off produces churn without progress. Freeze test inputs and measure each variant.
- No output contract: Free form replies break parsers and reviews alike. Specify schema, length, and citation duties up front.
- Instructions buried once: Critical rules only in a distant system message get diluted. Restate key constraints near the task.
- Trusting retrieved text: Documents can contain instructions aimed at the model. Delimit untrusted content and validate output.
- Overfitting the test set: A prompt tuned to fifty examples may fail on new traffic. Rotate fresh examples into evaluation regularly.
:::

:::exam-lens Exam focus
- Describe prompt anatomy: system role, user task, delimited untrusted input, and examples that demonstrate behaviour.
- Define an output contract and explain how it makes evaluation and downstream parsing possible.
- State the iteration discipline: frozen test set, one change at a time, version control, fresh example rotation.
- Name standing failure modes: dilution in long contexts, contradictory instructions, injection, and false premises.
:::

## Summary

- Prompts are natural language code: system rules, task, delimited data, and demonstrating examples.
- Output contracts turn quality into checkable properties: schema, length, citations, sufficiency behaviour.
- Few shot examples fix format and tone more reliably than abstract instruction.
- Prompt changes ship with frozen test sets and measured scores, under version control.
- Injection resistance comes from hierarchy, delimiters, and validation, not hopeful wording.
