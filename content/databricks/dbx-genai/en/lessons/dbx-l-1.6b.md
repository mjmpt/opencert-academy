---
id: dbx-l-1.6b
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-1.6]
lang: en
title: "Agent Bricks builders in depth: supervision and extraction"
summary: "A supervisor delegates according to subagent descriptions and instructions. Each subagent is a tool with a contract and permissions sized to the caller. Extraction consistency comes from schema guidance plus review of weak rows. Bounded builders still require labelled routing questions and extraction examples. Descriptions and schemas, not model swaps, fix most builder defects."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/agent-bricks/multi-agent-supervisor
    title: "Supervisor Agent for multi-agent systems (Databricks docs)"
    checked: 2026-12-10
    expect: ["Supervisor Agent", "MCP servers"]
  - url: https://docs.databricks.com/aws/en/agents/agent-bricks/key-info-extraction
    title: "Information Extraction (Databricks docs)"
    checked: 2026-12-10
    expect: ["Information Extraction"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Two weeks after choosing builders, the platform team struggles with the details. The supervisor routes manual questions to the data specialist and leaves document questions unanswered, because subagent descriptions are vague. The extraction job returns supplier amounts in inconsistent formats, because the schema lacks field guidance and no human reviews low confidence rows. The team must fix descriptions, schemas, and review loops for the two builders rather than switching models.
:::

## What you need to know

### A supervisor routes on descriptions, not on wishes

The supervisor delegates by matching a user request to subagent descriptions, instructions, and available tools. Vague descriptions produce vague routing, and the model cannot coordinate specialists it cannot tell apart. Each subagent needs a description that states the questions it owns, the sources it may use, and the answers it must refuse or hand back. Instructions at the supervisor level should state how to combine specialist results and what to do on conflict. In the scenario, rewriting descriptions to own manual questions explicitly is the fix, because routing behaviour follows the text the coordinator reads. Exam stems that describe misrouting almost always point at descriptions or instructions, not at model size.

### Subagents are tools with contracts

Treat every subagent, whether a Genie Agent, a Knowledge Assistant endpoint, a Unity Catalog function, or an MCP server tool, as a tool with an input contract and an output contract. The supervisor can only reason over what the tool returns, so specialist outputs should carry the evidence or fields the final answer needs. Permissions matter as well, because a supervisor that can invoke a tool its caller cannot use becomes a privilege escalation path. When a stem describes a supervisor returning data the user should not see, the fault sits in tool permissions and delegation design, not in the prompt wording. Naming the contract and the permission for each subagent is the assessed habit here.

### Extraction quality is schema quality plus review

Information Extraction applies a schema the team defines to unstructured documents, so field definitions, format expectations, and examples decide consistency. An amount field should state whether currency symbols and thousands separators belong in the value, and a date field should state the expected format. Review closes the loop: sample rows, inspect low confidence extractions, and correct the schema or examples where errors cluster. Without review, the job scales its mistakes to thousands of rows with great efficiency. The exam encodes this as a stem where extraction volume is high and defects are systematic, which points at schema guidance and a review loop rather than at a different chat model.

### Bounded builders still need evaluation inputs

Knowing that a builder is low code does not remove the need for test inputs. For a supervisor, keep questions that belong to each specialist and questions that belong to none, because routing and refusal behaviour both need evidence. For extraction, keep labelled documents with known field values, including awkward formats. These test sets are the same discipline as evaluation datasets elsewhere in the course, applied at builder level. A stem that celebrates a builder demo with no test questions is hiding the absence of evidence. The correct response is to ask for the labelled inputs and the routing or extraction checks before accepting the demo as proof.

## How it works in practice

The example writes one useful subagent description and one extraction field definition. Both artefacts look like documentation, which is precisely why they control builder behaviour.

```python
SUBAGENTS = {
    "manuals": (
        "Owns questions about product manuals and policy documents. "
        "Returns cited passages. Refuses questions with no covering passage."
    ),
    "warranty_data": (
        "Owns warranty status and product facts from structured tables. "
        "Returns named fields. Refuses document wording questions."
    ),
}

SCHEMA = {
    "supplier_amount": "decimal amount without currency symbol or thousands separator",
    "invoice_date": "ISO calendar date as YYYY-MM-DD",
}
```

Read the manuals description as a routing rule. It owns document questions, returns citations, and refuses uncovered questions, which tells the supervisor both where to send manual questions and what to expect back. The data specialist description owns structured facts and refuses wording questions, which reduces the misrouting seen in the scenario. The schema entries remove format ambiguity before extraction runs at volume. Neither artefact mentions a model. That is the lesson: builder quality lives in descriptions, schemas, permissions, and review loops that the team writes and maintains.

### Comparison

| Symptom | Likely fault | Fix inside the builder |
| --- | --- | --- |
| Manual questions routed to the data specialist | Vague subagent descriptions | Rewrite ownership, sources, and refusal rules per subagent |
| Supervisor returns data the user cannot see | Tool permissions wider than caller rights | Constrain subagent permissions and test with a restricted user |
| Amounts extracted in mixed formats | Schema lacks format guidance | State format rules and examples per field |
| Extraction errors repeat at volume | No review of low confidence rows | Sample and review rows, correct schema by error cluster |

Model changes rarely fix routing or schema defects, because descriptions and field definitions are the inputs those behaviours read.

A service desk receives one message containing a damaged parcel report and a question about a refund. Extraction can capture the order number, delivery date and damage category in a predictable record. It cannot decide which team owns each request just by filling those fields. In a supervised design, record which specialist receives the damage evidence and which receives the refund question. Give both the same verified order identifier. A useful acceptance test drops the order number from the message. Check that the workflow asks for it before either specialist claims to have inspected the order or promises a refund. Inspect the resulting record and both handoffs separately.

:::predict The supervisor sends manual questions to a data specialist, while Finance extracts amounts in mixed formats and has no low-confidence review. What should the team correct before changing models?
Clarify each subagent’s ownership, sources, and refusal rules; constrain permissions to the caller’s rights. Add field-specific format guidance and examples to the extraction schema, then sample and review low-confidence rows by error cluster. These are builder configuration and review gaps.
:::

:::warning Common pitfalls
- Blaming the model for misrouting when subagent descriptions never stated ownership clearly.
- Invoking specialist tools with wider permissions than the calling user holds.
- Defining extraction fields by name only, with no format or example guidance.
- Skipping human review of low confidence extractions until errors reach finance.
- Accepting a builder demo with no labelled routing questions or extraction examples.
:::

:::exam-lens Exam focus
- Fix misrouting by rewriting subagent descriptions, instructions, and refusal rules.
- Treat subagents as tools with contracts and caller sized permissions.
- Improve extraction through schema guidance, examples, and confidence based review.
- Demand labelled test inputs for routing and extraction before accepting a demo.
:::

## Summary

- A supervisor delegates according to subagent descriptions and instructions.
- Each subagent is a tool with a contract and permissions sized to the caller.
- Extraction consistency comes from schema guidance plus review of weak rows.
- Bounded builders still require labelled routing questions and extraction examples.
- Descriptions and schemas, not model swaps, fix most builder defects.
