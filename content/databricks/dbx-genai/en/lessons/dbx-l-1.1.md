---
id: dbx-l-1.1
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-1.1]
lang: en
title: "Designing prompts for a specific output format"
summary: "A formatted prompt is a contract with the system that consumes the next output. Show one concrete example and enumerate the allowed values for coded fields. State the fallback for missing information instead of letting the model invent it. Validate the reply in code before any downstream system uses it. Score format compliance separately from content correctness during testing."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/large-language-models/ai-playground
    title: "AI Playground (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Playground"]
  - url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
    title: "RAG on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["retrieval-augmented generation", "Delta Lake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A support team wants a model to turn free text tickets into a fixed record for a downstream workflow. The record needs a category, a priority value from a short list, and a one sentence summary, with no extra prose. Early trials return helpful paragraphs that the workflow parser rejects, and the team asks for a prompt design that reliably produces the required shape while still letting the model use the ticket text as evidence.
:::

## What you need to know

### Start from the downstream parser, not from the model

A formatted response is a contract with whatever consumes the output next. Before writing any instruction, name the consumer, the exact fields, the allowed values, and what should happen when a field cannot be determined. In the ticket example the consumer is a workflow parser, so the prompt must ask for one JSON object with named keys and enumerated values rather than a polite explanation. This ordering matters because a model that answers fluently in the wrong shape has still failed the task. Exam stems signal this objective with phrases such as the output must be machine readable, must contain only these fields, or must match a schema the next system validates. When you see those words, your first move is to specify structure, null behaviour, and example shape, and only then choose wording that helps the model fill the structure.

### Specify structure with an example and constraints

Models follow concrete examples more reliably than abstract descriptions. Show one complete example object with realistic values, state that values for the category field must come from the listed set, and state that unknown information should be represented in the agreed way instead of invented. Keep instructions about format separate from instructions about the underlying task, because mixing them makes later edits hard to reason about. If the needed format is a table, a comma separated list, or a fixed template with headings, show that template with placeholders replaced by example values. Avoid asking for a format and then inviting the model to explain its reasoning in the same response, since explanatory prose is the most common reason a parser breaks on an otherwise correct answer.

### Separate reasoning from the returned artefact

Some tasks benefit from internal reasoning before the final answer, but the returned artefact should still match the contract. A practical pattern is to ask the model to work from the supplied evidence and then return only the structured object. In code, validate the returned text by parsing it and checking required keys and allowed values before the workflow sees it. Validation failures should trigger a repair path, such as a retry with a shorter prompt that repeats the schema, rather than passing malformed text onward. This separation also helps evaluation, because you can score field accuracy separately from format compliance. A stem that praises a long, thoughtful answer while the downstream system needs a strict record is testing whether you notice that quality in prose is not the same as compliance with a format contract.

### Test format compliance as its own metric

Format success should be measured on purpose built test inputs, including edge cases such as missing information, conflicting values in the source text, and text that mentions a field name in passing. Count how often the reply parses, how often enumerated values stay inside the allowed set, and how often required fields are present. Track those counts separately from whether the content is correct, because a prompt revision can improve content while quietly breaking the format. When a format failure appears, tighten the example, remove competing instructions, and shorten the prompt before changing the model. The disciplined answer in a design question is usually a clearer schema, a concrete example, and programmatic validation, not a more emphatic instruction such as asking the model to be careful.

## How it works in practice

The worked example builds a prompt that asks for a ticket record and then validates the reply in code before any workflow uses it. Notice that validation sits outside the model call, so a malformed reply is caught even when the wording sounds confident.

```python
import json

ALLOWED = {"billing", "access", "delivery", "other"}

def build_prompt(ticket_text):
    return (
        "Classify the ticket and return only a JSON object.\n"
        "Keys: category, priority, summary.\n"
        f"category must be one of {sorted(ALLOWED)}.\n"
        "priority must be low, medium, or high.\n"
        'Example: {"category": "billing", "priority": "high", '
        '"summary": "Customer charged twice for one order."}\n'
        f"Ticket: {ticket_text}"
    )

def validate(reply):
    record = json.loads(reply)
    assert record["category"] in ALLOWED
    assert record["priority"] in {"low", "medium", "high"}
    assert set(record) == {"category", "priority", "summary"}
    return record
```

Run the builder on a normal ticket, a ticket with no clear category, and a ticket that quotes the word category in its body. The first should parse and validate, the second should still return the agreed shape with the fallback value your design specifies, and the third tests whether the model confuses a hint in the text with an instruction. If validation fails, log the raw reply beside the prompt version so the failure can be reproduced. In a design review, point at the validation function and say that format compliance is enforced by code, while the prompt only makes compliance likely. That distinction is the heart of this objective and it transfers to any schema, from a JSON record to a fixed report template.

### Comparison

| Prompt element | Why it helps | Failure it prevents |
| --- | --- | --- |
| Named keys and allowed values | Gives the parser a fixed contract to check | Free prose that no system can consume reliably |
| One concrete example object | Shows shape better than an abstract description | Correct content returned in the wrong structure |
| Fallback rule for missing data | Prevents invented values filling empty fields | Confident guesses presented as facts |
| Code validation after the call | Catches malformed replies before downstream use | Parser crashes in the consuming workflow |

An exam option that only adds stronger wording to the prompt, without a schema, an example, or validation, leaves every one of these failures possible.

:::predict The ticket says “billing problem” but contains no priority clue; the required output allows only `low`, `normal`, or `urgent`, plus a one-sentence summary. The model instead returns a paragraph with `high`. What should the builder do before sending a record downstream?
Keep the agreed schema and allowed values explicit, define the fallback for missing priority, and validate the response in code. Reject or repair malformed output under a documented rule; stronger prompt wording alone cannot enforce the downstream contract.
:::

```oca-lab
{
  "id": "dbx-genai-1-1-output-contract",
  "type": "branch",
  "title": "Enforce the ticket record contract",
  "start": "schema",
  "nodes": {
    "schema": {
      "prompt": "A support ticket has no clear priority. The downstream record permits only low, normal, or urgent and requires one sentence of summary. What should the prompt design include?",
      "choices": [
        {
          "label": "Ask for a helpful concise answer and trust the model to infer the record structure.",
          "verdict": "avoid",
          "outcome": "The downstream parser still receives uncontrolled prose",
          "explain": "General wording does not name the keys, allowed values, or missing-data behavior. It leaves the original failure mode in place."
        },
        {
          "label": "Name the keys and allowed values, show one example object, and state a fallback for missing priority.",
          "verdict": "best",
          "outcome": "The model receives a checkable output contract",
          "explain": "A concrete shape and fallback address missing data and parser expectations. They improve the chance of compliance without replacing code validation.",
          "next": "reply"
        }
      ]
    },
    "reply": {
      "prompt": "The model returns valid JSON but sets priority to `high`, which is not an allowed value. What should happen before downstream use?",
      "choices": [
        {
          "label": "Validate the value against the schema and apply the documented fallback or reject the response for review.",
          "verdict": "best",
          "outcome": "Only contract-compliant records move downstream",
          "explain": "Code validation checks semantics after generation. A fallback or review path handles an unsupported value without silently inventing a category."
        },
        {
          "label": "Accept it because the response is syntactically valid JSON.",
          "verdict": "avoid",
          "outcome": "A structurally valid but invalid business value passes",
          "explain": "Syntax validation does not enforce the allowed-value contract. The record can still break downstream logic or misroute the ticket."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Asking for a short answer and then accepting a paragraph with an apology attached, which breaks the parser.
- Listing required fields without allowed values, so the model invents plausible new categories.
- Putting the reasoning request and the strict format request in one undifferentiated instruction block.
- Testing only happy path tickets and discovering the fallback behaviour in production.
- Treating a parse failure as a model quality problem when the schema was never shown as an example.
:::

:::exam-lens Exam focus
- Design a prompt that elicits a specifically formatted response for a named downstream consumer.
- Choose schema, example, and fallback wording when a stem describes parsing or validation failures.
- Place validation in code and keep the returned artefact separate from explanatory prose.
- Measure format compliance on edge cases, not only on representative inputs.
:::

## Summary

- A formatted prompt is a contract with the system that consumes the next output.
- Show one concrete example and enumerate the allowed values for coded fields.
- State the fallback for missing information instead of letting the model invent it.
- Validate the reply in code before any downstream system uses it.
- Score format compliance separately from content correctness during testing.
