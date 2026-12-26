---
id: dbx-l-1.6
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-1.6]
lang: en
title: "Choosing Agent Bricks builders for a problem"
summary: "Knowledge Assistant answers conversationally from a corpus with citations. A supervisor coordinates specialised subagents and tools under one coordinator. Information Extraction returns structured fields against a defined schema. Output shape, coordination needs, and schema needs decide the builder. Current documentation labels some builders legacy, which planning should respect."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/concepts
    title: "What is Agent Bricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["What is Agent Bricks?", "MLflow Tracing"]
  - url: https://docs.databricks.com/aws/en/agents/agent-bricks/knowledge-assistant
    title: "Knowledge Assistant (Databricks docs)"
    checked: 2026-12-10
    expect: ["Knowledge Assistant"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A platform team reviews three requests. Support wants a chatbot that answers from a set of manuals and cites sources. Operations wants a coordinator that routes questions to a data agent, a document agent, and a search tool, then combines their results. Finance wants structured fields pulled from thousands of supplier PDFs with a defined schema. The team must decide which Agent Bricks builder fits each request and which request should not use a low code builder at all.
:::

## What you need to know

### Agent Bricks is a family of builders, not one tool

The exam names three builders with distinct jobs. Knowledge Assistant builds a chatbot over documents that answers questions from a corpus, in the retrieval augmented style. The multiagent supervisor builder coordinates specialised subagents and tools under one coordinator. Information Extraction pulls structured fields from unstructured documents against a schema the builder defines. Selecting among them starts with the shape of the output. A conversational answer with sources points to Knowledge Assistant. A combined answer assembled from specialists points to the supervisor pattern. A table of extracted fields points to Information Extraction. Brand familiarity should never override output shape.

### Current documentation labels some builders as legacy

Databricks documentation today presents some of these builders as legacy offerings and steers new work toward newer agent approaches, including code based agents and Genie Agents. The exam objective still tests the classic distinctions among Knowledge Assistant, the multiagent supervisor, and Information Extraction, so you must learn the distinctions while knowing they may be labelled legacy in current docs. In a scenario, legacy status is not by itself the deciding fact unless the stem asks about new development direction. The deciding facts remain the output shape, the need for coordination across specialists, and whether extraction against a schema is the whole job. Hold both truths at once: exam vocabulary for the distinction, current labels for real planning.

### Builders fit bounded problems with known inputs

Each builder works best when its inputs are well bounded. Knowledge Assistant needs a defined document corpus and benefits from source tables governed in Unity Catalog. A supervisor needs named subagents with clear scopes and descriptions so routing decisions are intelligible. Information Extraction needs a schema, representative documents, and a tolerance for reviewing low confidence extractions. When a request has none of these bounds, such as free form negotiation across unknown systems, custom code on an agent framework is the honest fit. Exam options that force a builder onto an unbounded problem, or that hand a bounded extraction job to a general chatbot builder, are the traps in this objective.

### Decide by output, coordination, and review needs

Three questions settle most selections. First, what artifact must exist at the end: a cited chat answer, a coordinated multi specialist answer, or a structured dataset. Second, must several specialists be coordinated, and if so who delegates to whom. Third, how will a human review borderline results, which for extraction means sampling low confidence rows and for assistants means testing uncovered questions. Answer those three and the builder choice usually makes itself. For the finance request, the output is a dataset and review by confidence is natural, so Information Extraction fits. For support, cited conversation fits Knowledge Assistant. For operations, delegation across specialists fits the supervisor pattern, provided the subagents themselves exist and are described well.

## How it works in practice

The example encodes the three-question selection as a small decision function. The function is a teaching aid, not a Databricks API, and it exists to make the output shape test explicit.

```python
def choose_builder(output_shape, needs_coordination, needs_schema):
    if needs_schema:
        return "information extraction"
    if needs_coordination:
        return "multiagent supervisor"
    if output_shape == "cited chat answer":
        return "knowledge assistant"
    return "custom code agent"
```

Run the three scenario requests through the function mentally. Finance needs a schema, so extraction wins even though chat would feel familiar. Operations needs coordination across specialists, so the supervisor pattern wins even though each specialist might itself be a Knowledge Assistant or a data agent. Support needs a cited chat answer over manuals, so Knowledge Assistant fits. The fallback matters too: an unbounded request returns custom code, which reminds you that builders are for bounded problems. In the exam, work the three questions in order and let the first yes decide, because schema and coordination needs are stronger signals than a chat interface.

The builder decision also has a maintenance dimension worth stating during selection. A low code builder still produces a governed production system with documents to refresh, prompts to own, and outputs to monitor, so assign an owner for the corpus or schema behind the builder from the first week. Teams that choose a builder to avoid ownership discover that the ownership moved rather than disappeared, usually into stale documents or unreviewed schemas. Recording the owner beside the selection decision, together with the review loop for uncovered questions and low confidence rows, turns a builder choice into an operable service plan. Exam stems occasionally encode ownership absence as nobody updates the documents after launch, which points back to this selection moment.

### Comparison

| Builder | Output shape | Best fit signal |
| --- | --- | --- |
| Knowledge Assistant | Cited conversational answers | Questions over a defined document corpus |
| Multiagent supervisor | Combined answer from specialists | Routing and delegation across distinct subagents |
| Information Extraction | Structured fields per document | A defined schema applied at volume |
| Custom code | Whatever the code defines | Unbounded logic or unusual integrations |

Output shape outranks interface familiarity. A chat window does not make an extraction job a chatbot job.

:::predict Support needs cited answers over manuals, Operations needs routing across data and document specialists, and Finance needs fields from thousands of supplier PDFs under a schema. Which builder mapping fits these distinct outputs?
Use Knowledge Assistant for cited corpus answers, a Multiagent supervisor for routing and combining specialist results, and Information Extraction for schema-bound fields at volume. Consider custom code only when requirements need logic or integrations outside those builder shapes.
:::

```oca-lab
{
  "id": "dbx-genai-1-6-builder-choice",
  "type": "branch",
  "title": "Match the builder to the answer shape",
  "start": "support",
  "nodes": {
    "support": {
      "prompt": "Support asks for conversational answers over a defined manual corpus with citations. Operations instead needs routing across data and document specialists. Which builder fits the support request?",
      "choices": [
        {
          "label": "Use Information Extraction because the manuals contain structured headings.",
          "verdict": "avoid",
          "outcome": "The selected builder does not match the cited-answer output",
          "explain": "Information Extraction targets defined fields per document. Support needs conversational answers grounded in a document corpus with citations."
        },
        {
          "label": "Choose Knowledge Assistant for the cited conversational corpus answers.",
          "verdict": "best",
          "outcome": "The builder matches the support input and output shape",
          "explain": "The request is questions over a defined corpus with cited answers. That is the Knowledge Assistant fit described for this use case.",
          "next": "operations"
        }
      ]
    },
    "operations": {
      "prompt": "Operations must route questions to distinct data and document specialists and combine their results. Which builder should the platform team evaluate?",
      "choices": [
        {
          "label": "Use Information Extraction to create a fixed set of fields from each question.",
          "verdict": "avoid",
          "outcome": "A field extraction shape cannot coordinate the requested agents",
          "explain": "Operations needs routing and combined results, not structured fields per document. The builder should follow that orchestration requirement."
        },
        {
          "label": "Use a Multiagent supervisor with clear subagent ownership, sources, and permissions.",
          "verdict": "best",
          "outcome": "The builder supports routing and delegated specialist work",
          "explain": "The request explicitly requires coordination across distinct specialists. Descriptions and access boundaries must make each delegation clear."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Choosing a builder by name recognition instead of by output shape and coordination needs.
- Using a conversational builder for a schema extraction job that must return a dataset.
- Building a supervisor before the specialist subagents and their descriptions exist.
- Forcing a low code builder onto unbounded logic that needs custom code.
- Ignoring current legacy labels while also refusing to learn the exam distinctions.
:::

:::exam-lens Exam focus
- Distinguish Knowledge Assistant, supervisor, and Information Extraction by output shape.
- Use schema needs and coordination needs as the strongest selection signals.
- Note that current docs may label these builders legacy while the exam still tests the distinctions.
- Reserve custom code for unbounded problems that no bounded builder fits.
:::

## Summary

- Knowledge Assistant answers conversationally from a corpus with citations.
- A supervisor coordinates specialised subagents and tools under one coordinator.
- Information Extraction returns structured fields against a defined schema.
- Output shape, coordination needs, and schema needs decide the builder.
- Current documentation labels some builders legacy, which planning should respect.
