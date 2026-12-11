---
id: dbx-l-1.4
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-1.4]
lang: en
title: "Translating business goals into pipeline inputs and outputs"
summary: "['Business goals become three lists: inputs, outputs, and refusal conditions.', 'Every output needs a consumer and a check that proves it correct.', 'Runtime input, knowledge input, and control data belong in separate classes.', 'The deliverable is a description another engineer could build from without reinterviewing the sponsor.', 'Tool and model choices are judged against the lists, never before them.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
    title: "RAG on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["retrieval-augmented generation", "Delta Lake"]
  - url: https://www.databricks.com/learn/certification/genai-engineer-associate
    title: "Databricks Certified Generative AI Engineer Associate (Databricks)"
    checked: 2026-12-10
    expect: ["Generative AI Engineer Associate", "Model Serving"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Product management approves a support assistant with this goal: reduce repeat questions about product manuals by answering from current documents, show the source for every answer, and refuse to guess when no source covers the question. The engineer must turn that paragraph into a design description listing the inputs the pipeline needs, the outputs it must produce, and the conditions under which it must abstain. Without that description, vendors and model choices cannot be evaluated fairly.

## What you need to know

### Translate goals into inputs, outputs, and refusals

A business goal paragraph contains three design artefacts hiding in plain sight. Inputs are everything the pipeline may use, such as the user question, the document corpus, and user context such as entitlements. Outputs are everything it must produce, such as an answer, citations, and a structured refusal. Refusals are the cases where producing an answer would be wrong, for example when retrieval finds no covering passage. Writing all three lists before selecting tools forces the hard questions early. Most failed projects skip the refusal list and discover during testing that the system answers everything, including questions it should decline.

### Outputs need owners and acceptance checks

Each required output should name its consumer and the check that proves it is right. Citations are checked against the passages actually retrieved. A refusal is checked against questions deliberately outside the corpus. An answer is checked against a labelled set with known sources. This discipline converts a goal such as answer from current documents into testable statements about freshness, grounding, and abstention. Exam stems often embed the acceptance check in one clause, such as every claim must be traceable to a passage. Treat that clause as a pipeline requirement, not as decoration, because the correct design option will usually include a component that enforces it.

### Inputs divide into user input, knowledge, and control data

User input arrives at runtime and cannot be fully predicted. Knowledge input is the corpus, tables, and documents the application may retrieve from, which the team controls and refreshes. Control data steers behaviour, such as instructions, allowed categories, and thresholds for abstention. Confusing these classes causes design errors. A team that treats knowledge as if it were a prompt instruction will update documents by editing prompts. A team that treats control thresholds as knowledge will tune them by adding passages. Keeping the classes separate tells you where each change belongs during maintenance, and exam options frequently test exactly that placement.

### Write the description so a stranger could build from it

The deliverable for this objective is a short design description that another engineer could implement without interviewing the sponsor again. It should state the question shape the system accepts, the evidence sources it may use, the answer shape it returns, the citation requirement, and the abstention conditions. It should also state what the system must never do, such as sending evidence from one user context into another. Length is not the goal; completeness of the three lists is. When a stem asks which artefact best captures a use case before development starts, choose the description with explicit inputs, outputs, and refusals over a model shortlist or a prompt draft.

## How it works in practice

The example turns the sponsor paragraph into three explicit lists in code comments that mirror a design document. Each list item becomes a later test case.

```python
# Inputs
# - user question (runtime)
# - manuals from the approved corpus (knowledge)
# - user entitlement context (control)
# Outputs
# - grounded answer text
# - citations to retrieved passages
# - structured refusal when no passage covers the question
# Refusal conditions
# - retrieval returns no covering passage
# - evidence conflicts and no source is authoritative
```

Compare this artefact with a model shortlist. The shortlist cannot be judged until the inputs and outputs are fixed, because a model that writes beautiful prose may still fail the citation and refusal requirements. The design description also gives the evaluation team its labelled set structure: covered questions, uncovered questions that must be refused, and questions whose evidence has changed recently. In the exam, stems phrase goals in business language and then offer options at different levels of abstraction. The option that restates the goal as inputs, outputs, and refusal conditions is the one this objective rewards. A design note that separates the user request, the evidence the answer may use, and the action the system may take prevents most later confusion. Write those three lists before choosing any model or tool. If a requirement cannot be placed in one list, the design still has a hidden step that will surface during testing as a vague prompt or an uncontrolled tool call. Exam stems reward the candidate who names the missing input or output first, because the correct component choice usually follows from that naming step. When requirements are still fluid, freeze a small acceptance sample before optimising anything. Pick representative requests and awkward requests, record the desired behaviour for each in plain words, and keep that sample fixed while designs change. Acceptance samples prevent a common drift where each new demo redefines success around whatever the current prototype happens to produce. They also give sponsors a concrete artefact to approve, which is faster and more honest than debating adjectives such as helpful or smart. In later evaluation the same sample grows into a labelled set without changing its purpose, so early acceptance work is never wasted effort.

### Comparison

| Goal phrase | Design artefact it creates | Test that proves it |
| --- | --- | --- |
| Answer from current documents | Knowledge input list with refresh owner | Question answered from a recently updated passage |
| Show the source for every answer | Citation output with passage identifiers | Citation matches the retrieved passage text |
| Refuse to guess outside the corpus | Abstention conditions and refusal output | Uncovered question returns a refusal |
| Respect user entitlements | Control data checked before retrieval | User receives only passages they may see |

A goal statement that produces no refusal list is incomplete, because the system will otherwise answer questions it should decline.

## Common pitfalls

- Jumping to a model shortlist before inputs, outputs, and refusals are written down.
- Treating the corpus as prompt text instead of as governed knowledge input.
- Forgetting the abstention case, so uncovered questions receive invented answers.
- Stating outputs without consumers or checks, which makes acceptance impossible to judge.
- Mixing control thresholds into the knowledge base instead of keeping them as design settings.

## Exam focus

- Translate a business goal paragraph into input, output, and refusal lists.
- Attach a consumer and an acceptance check to every required output.
- Separate runtime input, governed knowledge, and control data in the description.
- Recognise the design description as the artefact to produce before tool selection.

## Summary

- Business goals become three lists: inputs, outputs, and refusal conditions.
- Every output needs a consumer and a check that proves it correct.
- Runtime input, knowledge input, and control data belong in separate classes.
- The deliverable is a description another engineer could build from without reinterviewing the sponsor.
- Tool and model choices are judged against the lists, never before them.
