---
id: dbx-l-1.2
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-1.2]
lang: en
title: "Matching model tasks to business requirements"
summary: "['Name the task shape and the output consumer before naming any model.', 'Generation, embedding, and extraction tasks fail in different ways and need different tests.', 'Latency and volume facts in a scenario are task selection criteria.', 'One application commonly composes several task shapes in sequence.', 'A single setting for every request usually underperforms on retrieval and extraction stages.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
    title: "Databricks Foundation Model APIs (Databricks docs)"
    checked: 2026-12-10
    expect: ["Foundation Model APIs"]
  - url: https://docs.databricks.com/aws/en/large-language-models/ai-playground
    title: "AI Playground (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Playground"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A business sponsor lists four requests for one assistant. Staff want short summaries of long policy documents, a search box that answers from internal manuals, extraction of dates and amounts from supplier emails, and a draft reply written in the company tone. The sponsor asks whether one model task setting can cover all four. The engineer must map each request to a distinct model task and explain why a single setting would underperform on at least two of them.

## What you need to know

### A model task is a job shape, not a brand name

Foundation model offerings group work into task shapes such as chat completion, embedding, and classification style requests, each with its own input and output contract. The business requirement decides the shape before any vendor or model name enters the discussion. Summarising and drafting replies are generation tasks that return text for a person to read. Answering from manuals is a retrieval task where the model receives found evidence and must stay grounded in it. Extracting dates and amounts is a transformation task where the output must be structured enough for a system to consume. Naming the task shape first prevents the common error of comparing model brands for a job that was never defined.

### Generation, embedding, and extraction fail in different ways

A chat model fails by sounding plausible while omitting a clause or shifting tone. An embedding model fails by ranking a near miss passage above the passage that actually answers the question. An extraction style task fails by returning the right value in the wrong field or by inventing a date that is not in the email. Because the failures differ, the tests differ, and so does the fix. If a stem describes wrong passages being retrieved, the remedy sits in the embedding and retrieval layers. If a stem describes fluent text with an invented amount, the remedy sits in grounding, extraction constraints, and validation. Choosing a bigger chat model for an embedding failure wastes money and time.

### Match task to output consumer and latency expectation

Ask who consumes the output and how quickly they need it. A person reading a summary tolerates a few seconds and can judge tone. A retrieval step inside a chat answer needs embeddings fast enough to keep the whole interaction responsive. A batch extraction over thousands of emails can trade latency for throughput and cost per document. These constraints often eliminate otherwise capable models. The exam encodes this reasoning in plain scenario facts such as thousands of documents overnight, answers during a live conversation, or a human reviewing every draft. Read those facts as task selection criteria, because they are planted there on purpose.

### One application often needs several task shapes

Real generative AI applications compose tasks. The manuals example needs an embedding task to find passages, a generation task to write the answer, and sometimes a classification step to route the question. Presenting this composition clearly is the skill being tested when a sponsor asks for one button that does everything. Your design should list each stage, its input, its output, and the component that performs it. When a stem offers a single model doing embedding, retrieval, and drafting with no separation, treat that as a smell. The correct option usually assigns each stage to the task shape whose contract matches that stage.

## How it works in practice

The example maps the four sponsor requests to task shapes and writes the mapping down before any model is chosen. In a notebook this mapping becomes the first cell of the design, so later experiments can be judged stage by stage.

```python
TASKS = {
    "summarise policy": "generation",
    "answer from manuals": "retrieval then generation",
    "extract dates and amounts": "structured extraction",
    "draft reply in company tone": "generation",
}

for request, shape in TASKS.items():
    print(f"{request}: {shape}")
```

Notice that two requests share the generation shape but differ in their constraints. The summary must preserve obligations from a long document, while the draft reply must match tone rules. Same shape, different evaluation. The manuals request is the only one that needs an embedding stage, and the extraction request is the only one whose output must parse as a record. When you present this table to a sponsor, the conversation moves from brand preference to job definition, which is where the money is saved. In exam terms, any stem that names a business outcome without naming a task shape is asking you to supply the shape from the outcome and the consumer. Prototyping in this area works best with one representative request and one deliberately awkward request. The representative request proves the happy path. The awkward request, such as a missing field, a conflicting instruction, or a request outside the stated scope, proves that the design fails in a controlled way. Record both runs with the exact prompt, retrieved evidence, and tool choices, so a later reviewer can see which part of the design produced the behaviour instead of guessing from the final text alone. When requirements are still fluid, freeze a small acceptance sample before optimising anything. Pick representative requests and awkward requests, record the desired behaviour for each in plain words, and keep that sample fixed while designs change. Acceptance samples prevent a common drift where each new demo redefines success around whatever the current prototype happens to produce. They also give sponsors a concrete artefact to approve, which is faster and more honest than debating adjectives such as helpful or smart. In later evaluation the same sample grows into a labelled set without changing its purpose, so early acceptance work is never wasted effort.

### Comparison

| Business request | Task shape | Main failure to test for |
| --- | --- | --- |
| Summarise a long policy | Generation | Omitted obligations or softened wording |
| Answer from internal manuals | Retrieval then generation | Correct sounding answer from the wrong passage |
| Extract dates and amounts | Structured extraction | Right value placed in the wrong field |
| Draft a reply in company tone | Generation with style rules | Factually fine text in the wrong voice |

Two requests can share a task shape and still need separate tests, while one request can require two shapes in sequence.

## Common pitfalls

- Choosing a model brand before naming the task shape and the output consumer.
- Treating retrieval quality as a generation problem and upgrading the chat model.
- Assuming one endpoint setting serves both live chat latency and overnight batch volume equally well.
- Forgetting that extraction output must parse, so fluency is the wrong success measure.
- Letting the sponsor phrase one app as one task when the design clearly has several stages.

## Exam focus

- Map a business requirement to a generation, embedding, extraction, or retrieval task shape.
- Predict the characteristic failure of each task shape and test for that failure.
- Use consumer and latency facts in a stem to eliminate otherwise capable options.
- Decompose a single application request into stages with separate task shapes.

## Summary

- Name the task shape and the output consumer before naming any model.
- Generation, embedding, and extraction tasks fail in different ways and need different tests.
- Latency and volume facts in a scenario are task selection criteria.
- One application commonly composes several task shapes in sequence.
- A single setting for every request usually underperforms on retrieval and extraction stages.
