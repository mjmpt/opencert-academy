---
id: dbx-l-1.5
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-1.5]
lang: en
title: "Defining and ordering tools for multi-stage reasoning"
summary: "Multi-stage reasoning is a set of contracted tools in dependency order. A stage that needs a value must run after the stage that produces that value. Structured handoffs preserve identifiers and prevent paraphrase drift. Drafting and acting come last, after evidence and checks are complete. One leap model call is the failure mode this design pattern avoids."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/
    title: "Develop agents on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["Agent Bricks", "MLflow Tracing"]
  - url: https://docs.databricks.com/aws/en/agents/agent-bricks/multi-agent-supervisor
    title: "Supervisor Agent for multi-agent systems (Databricks docs)"
    checked: 2026-12-10
    expect: ["Supervisor Agent", "MCP servers"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A field service assistant must answer a customer question by first checking the warranty status in a database, then finding the relevant manual section, then calculating whether a spare part fits the installed model, and only then drafting a reply. A prototype that sends the whole task to the model in one step hallucinates part numbers. The engineer must define the tools, order them, and state what information passes between stages so the model reasons in stages instead of in one leap.
:::

## What you need to know

### Multi-stage reasoning needs named tools with contracts

Each stage that gathers knowledge or takes an action should be a tool with a stated input, a stated output, and a stated side effect, if any. A warranty lookup tool accepts a serial number and returns status and dates. A manual search tool accepts a question or model name and returns passages. A compatibility calculator accepts an installed model and a candidate part and returns a yes or no with a reason. Naming the contract tells the model what it may ask for and tells the engineer what to validate. Tools without contracts invite the model to invent arguments, which is the defect in the prototype described in the scenario.

### Order follows information dependency

Tools must run in dependency order. The compatibility calculation needs the installed model, which may come from the warranty lookup or from the user. The manual search can run early, but drafting the reply must wait for warranty status, evidence, and the compatibility result. Drawing the dependency arrows first, then sequencing the tools, prevents the classic error of drafting an answer and then checking facts. Exam stems encode dependency in words such as before, after, based on the result of, and only if. Treat those words as ordering constraints. An option that performs a dependent step before its input exists cannot be correct, however capable the model sounds.

### Pass structured results between stages, not prose summaries

When one tool feeds another, pass the exact fields the next stage needs. The warranty tool should hand the model and the serial number, not a paragraph about the customer. The manual search should hand passage identifiers and text, not a paraphrase. Structured handoffs let later stages be checked, logged, and retried independently. They also limit error compounding, because a paraphrase at each stage drifts further from the source. In code, representing tool results as dictionaries with named keys embodies this rule. In an exam option, the choice that preserves identifiers and fields between stages is usually more correct than the choice that summarises intermediate results into fluent text.

### Guard the action tools hardest

Read only tools that gather knowledge carry a risk of wrong information. Action tools that place orders, send messages, or change records carry a risk of wrong consequences, so they need explicit preconditions, confirmation rules, and audit logging. A well ordered design checks evidence and compatibility before any action tool is eligible to run, and it states which user confirmations or permissions an action requires. Stems that mix a benign lookup with a consequential write are testing whether you sequence and gate the write correctly. The design answer places gathering before acting and states the gate on the action in plain words.

## How it works in practice

The example orders four tools by dependency and shows the structured result each stage hands to the next. The drafting step is deliberately last, because it depends on every earlier result.

```python
def warranty_lookup(serial):
    return {"serial": serial, "in_warranty": True, "model": "X200"}

def manual_search(model, question):
    return {"passages": ["section 4.2 check the filter"]}

def check_part(model, part):
    return {"part": part, "compatible": model == "X200"}

def stage_order(serial, question, part):
    warranty = warranty_lookup(serial)
    manual = manual_search(warranty["model"], question)
    fit = check_part(warranty["model"], part)
    return {"warranty": warranty, "manual": manual, "fit": fit}
```

Trace the data flow. The model value produced by the warranty lookup is the input to both the manual search and the compatibility check, so those stages cannot run before it. Drafting waits for all three results. If the compatibility check returns false, the design should change the reply or ask for a different part rather than drafting around the result. Notice also that no stage paraphrases another stage output. Identifiers and fields survive intact, which is what makes the final reply auditable. Exam options that reorder these stages or collapse them into one model step break the dependency arrows you just drew.

### Comparison

| Stage | Tool | Receives | Produces |
| --- | --- | --- | --- |
| 1 | Warranty lookup | Serial number | Model, status, and dates |
| 2 | Manual search | Model and question | Passage identifiers and text |
| 3 | Compatibility check | Model and candidate part | Verdict with a reason |
| 4 | Draft reply | All prior structured results | Customer visible answer |

Any stage that needs a value produced by a later stage reveals an ordering error in the design.

A purchasing assistant has tools to look up a supplier, retrieve invoices and calculate a balance. Two suppliers share the same display name. Returning the first result and continuing would produce a plausible balance for the wrong account. Require the lookup to return a stable supplier identifier and a match count. If the count is two, request the additional information needed to resolve the supplier before retrieving invoices. On a unique match, pass the identifier to the invoice tool and the returned amounts and currency to the calculator. Reject a mixed-currency total unless the workflow has an approved conversion step.

:::predict A customer asks whether a spare part fits. The assistant has a serial number, but the warranty lookup has not returned the installed model; the manual search and compatibility tool are available. Which stage should run first?
Run the warranty lookup first to obtain the verified model and status. Use that model for manual search, then pass the model and candidate part to compatibility checking. Draft only after these structured results exist; do not infer a part number from the question.
:::

```oca-lab
{
  "id": "dbx-genai-1-5-tool-order",
  "type": "branch",
  "title": "Order the field-service tools",
  "start": "warranty",
  "nodes": {
    "warranty": {
      "prompt": "A customer provides a serial number and asks whether a spare part fits. The manual search requires the installed model, but warranty lookup has not run. Which tool should run first?",
      "choices": [
        {
          "label": "Look up the serial number and pass the returned model and status to manual search.",
          "verdict": "best",
          "outcome": "The manual search receives verified product context",
          "explain": "The warranty lookup produces the model needed by the next stage. Explicit handoffs keep tool inputs grounded in returned records.",
          "next": "compatibility"
        },
        {
          "label": "Search for a likely part number from the customer's wording, then infer the installed model.",
          "verdict": "avoid",
          "outcome": "The chain begins without verified device identity",
          "explain": "The request does not establish the installed model. Guessing at the first handoff can send every later tool the wrong input."
        }
      ]
    },
    "compatibility": {
      "prompt": "Manual search returns a relevant section, but the compatibility tool has not checked the candidate part against the installed model. What can the assistant tell the customer?",
      "choices": [
        {
          "label": "Run compatibility checking with the model and part, then draft from its verdict and the earlier results.",
          "verdict": "best",
          "outcome": "The reply follows the designed tool sequence",
          "explain": "The compatibility tool produces a verdict and reason. Drafting after that step prevents a confident answer based on an unverified part number."
        },
        {
          "label": "State that the part fits because the manual section was relevant.",
          "verdict": "avoid",
          "outcome": "A search result is mistaken for a compatibility decision",
          "explain": "The manual passage is evidence for the compatibility tool, not its verdict. The required calculation and reason are still missing."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Sending the whole multi-step task to the model in one call and hoping it sequences the steps itself.
- Drafting the reply before warranty, evidence, and compatibility results exist.
- Passing prose summaries between tools so identifiers and exact fields get lost.
- Letting an action tool run before read only gathering and checks have completed.
- Defining tools by name only, with no stated input, output, or side effect contract.
:::

:::exam-lens Exam focus
- Define each tool by input, output, and side effect before sequencing the stages.
- Order tools by information dependency using the before and after clues in a stem.
- Pass structured fields and identifiers between stages instead of prose summaries.
- Gate action tools behind completed gathering, checks, and required confirmations.
:::

## Summary

- Multi-stage reasoning is a set of contracted tools in dependency order.
- A stage that needs a value must run after the stage that produces that value.
- Structured handoffs preserve identifiers and prevent paraphrase drift.
- Drafting and acting come last, after evidence and checks are complete.
- One leap model call is the failure mode this design pattern avoids.
