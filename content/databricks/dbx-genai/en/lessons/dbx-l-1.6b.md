---
id: dbx-l-1.6b
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-1.6]
lang: en
title: "Agent Bricks builders in depth: supervision and extraction"
summary: "['A supervisor delegates according to subagent descriptions and instructions.', 'Each subagent is a tool with a contract and permissions sized to the caller.', 'Extraction consistency comes from schema guidance plus review of weak rows.', 'Bounded builders still require labelled routing questions and extraction examples.', 'Descriptions and schemas, not model swaps, fix most builder defects.']"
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
## Scenario

Two weeks after choosing builders, the platform team struggles with the details. The supervisor routes manual questions to the data specialist and leaves document questions unanswered, because subagent descriptions are vague. The extraction job returns supplier amounts in inconsistent formats, because the schema lacks field guidance and no human reviews low confidence rows. The team must fix descriptions, schemas, and review loops for the two builders rather than switching models.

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

Read the manuals description as a routing rule. It owns document questions, returns citations, and refuses uncovered questions, which tells the supervisor both where to send manual questions and what to expect back. The data specialist description owns structured facts and refuses wording questions, which reduces the misrouting seen in the scenario. The schema entries remove format ambiguity before extraction runs at volume. Neither artefact mentions a model. That is the lesson: builder quality lives in descriptions, schemas, permissions, and review loops that the team writes and maintains. A design note that separates the user request, the evidence the answer may use, and the action the system may take prevents most later confusion. Write those three lists before choosing any model or tool. If a requirement cannot be placed in one list, the design still has a hidden step that will surface during testing as a vague prompt or an uncontrolled tool call. Exam stems reward the candidate who names the missing input or output first, because the correct component choice usually follows from that naming step. A useful review habit for design work is to read the artefact aloud as a sequence of handoffs. Name the input a stage receives, the decision it makes, and the output the next stage inherits. Any handoff you cannot name in one sentence is a place where guesses enter, and guesses at handoffs are the defects that survive demos because the author unconsciously supplies the missing value. Writing the handoff list in the ticket, before code, turns those guesses into explicit design choices a reviewer can approve or replace. Keep the list beside prompts and tool definitions so later edits update the same artefact instead of forking it in chat threads.

### Comparison

| Symptom | Likely fault | Fix inside the builder |
| --- | --- | --- |
| Manual questions routed to the data specialist | Vague subagent descriptions | Rewrite ownership, sources, and refusal rules per subagent |
| Supervisor returns data the user cannot see | Tool permissions wider than caller rights | Constrain subagent permissions and test with a restricted user |
| Amounts extracted in mixed formats | Schema lacks format guidance | State format rules and examples per field |
| Extraction errors repeat at volume | No review of low confidence rows | Sample and review rows, correct schema by error cluster |

Model changes rarely fix routing or schema defects, because descriptions and field definitions are the inputs those behaviours read.

## Common pitfalls

- Blaming the model for misrouting when subagent descriptions never stated ownership clearly.
- Invoking specialist tools with wider permissions than the calling user holds.
- Defining extraction fields by name only, with no format or example guidance.
- Skipping human review of low confidence extractions until errors reach finance.
- Accepting a builder demo with no labelled routing questions or extraction examples.

## Exam focus

- Fix misrouting by rewriting subagent descriptions, instructions, and refusal rules.
- Treat subagents as tools with contracts and caller sized permissions.
- Improve extraction through schema guidance, examples, and confidence based review.
- Demand labelled test inputs for routing and extraction before accepting a demo.

## Summary

- A supervisor delegates according to subagent descriptions and instructions.
- Each subagent is a tool with a contract and permissions sized to the caller.
- Extraction consistency comes from schema guidance plus review of weak rows.
- Bounded builders still require labelled routing questions and extraction examples.
- Descriptions and schemas, not model swaps, fix most builder defects.
