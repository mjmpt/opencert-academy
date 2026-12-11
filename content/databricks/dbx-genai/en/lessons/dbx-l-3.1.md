---
id: dbx-l-3.1
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.1]
lang: en
title: "Selecting LangChain and similar tools for a generative AI application"
summary: "['Framework selection starts from a component inventory, not familiarity.', 'Platform integration and tracing support are selection criteria on Databricks.', 'Fixed flows need chains while dynamic tool choice needs an agent runtime.', 'Dependency ownership and upgrade testing belong in the decision.', 'Hand written calls remain right for very small call surfaces.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/tracing/overview
    title: "MLflow Tracing overview (Databricks docs)"
    checked: 2026-12-10
    expect: ["MLflow Tracing"]
  - url: https://docs.databricks.com/aws/en/mlflow/
    title: "MLflow on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["MLflow", "Unity Catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A team must assemble a Databricks RAG application and debates frameworks. One developer wants hand written calls everywhere, another wants a full agent framework for a simple prompt and retrieval flow, and a third cites LangChain because prior prototypes used it. The lead asks for a selection based on the components the application actually needs, the tracing support available, and the cost of the framework dependency, rather than on familiarity.

## What you need to know

### Select the framework from the component list

A framework earns its place by supplying components the design already needs: prompt templates, model wrappers, retrievers, tools, parsers, and chain or agent runtimes. If the application is one prompt call, framework machinery adds dependency without adding capability. If the application needs retrieval tools, structured parsers, and tool calling agents, a framework that standardises those contracts saves repeated hand written glue. The selection question is therefore an inventory question. List the required components first, then ask which tool, LangChain or a similar framework such as LangGraph or LlamaIndex style libraries, supplies them with the least awkward fit. Exam options that choose by popularity or by resume familiarity fail this inventory test on purpose.

### Databricks integration is a selection criterion

On Databricks, framework choice interacts with platform services. Chat model wrappers that speak to Model Serving or Foundation Model endpoints, retriever components that query vector indexes, and automatic tracing integrations all reduce custom code when they exist and work together. MLflow tracing supports LangChain through autologging style integrations, so a chain built natively in LangChain can produce spans without manual instrumentation at every call. That observability benefit belongs in the selection table beside component fit. A framework that fits the component list but cannot trace cleanly on the platform will cost more in debugging than it saves in glue code, and stems mentioning Databricks endpoints are inviting exactly that comparison.

### Chains and agents are different runtime commitments

Some frameworks offer linear chains, where stages run in a fixed order, and agent runtimes, where a model chooses tools dynamically. The choice follows the reasoning shape from domain one. A fixed retrieve then prompt then answer flow is a chain and needs no agent loop. A task where the model must decide which tool to call next, inspect the result, and continue is an agent runtime. Paying the complexity and unpredictability cost of an agent for a fixed flow is a design error, as is hand coding branching logic that an agent runtime already structures. Name the runtime shape from the requirement before naming the framework, and the shortlist usually collapses to one honest candidate.

### Dependency cost is part of the decision

Frameworks versions move, and pinned integrations such as Databricks LangChain packages must track platform changes. The selection should state who owns upgrades, how example pins are tested, and what the exit path looks like if the framework is dropped. Hand written calls to platform endpoints have the opposite profile: more initial glue, fewer moving parts. Neither profile is universally right. Volume and team expertise decide. A small internal tool with two calls rarely justifies a framework dependency, while a growing agent product with many tools usually does. Exam stems plant team size, call count, and upgrade ownership facts to force this trade-off into the open.

## How it works in practice

The example scores three assembly styles against the same component list. The scoring table is a design artefact in miniature and can be reused in any framework debate.

```python
REQUIREMENTS = {
    'prompt template': True,
    'databricks model endpoint': True,
    'vector retriever': True,
    'automatic tracing': True,
    'dynamic tool choice': False,
}

def fits(requirements, capabilities):
    return all(capabilities.get(name, False) for name, wanted in requirements.items() if wanted)
```

Run the inventory before naming products. The needs column shows a fixed retrieval flow with tracing, which points at chain components from a framework with Databricks and MLflow integrations, and away from an agent runtime whose dynamic tool choice nobody required. If a later requirement adds genuine tool selection, the capabilities column changes and the selection is revisited on evidence. That revisiting habit matters for maintenance and it is the answer pattern the exam seeks: component inventory first, platform integration second, runtime shape third, dependency ownership always stated. Popularity never appears in the function, because popularity is not a requirement. Treat every prompt change during development as an experiment with one variable at a time. Change the instruction, or the retrieved context, or the model, then rerun the same small labelled set. Changing three things at once produces a score and no explanation, and the explanation is the part you need when the score falls in production. A short run log that names the single changed variable beside the outcome is enough discipline for most teams. Edge case hunting should be scheduled, not left to inspiration. Maintain a list of awkward inputs known to break language systems, such as instructions embedded in evidence, missing fields, conflicting sources, very long inputs, and requests in each supported language. Run that list after every material change to prompts, models, retrieval, or guardrails, even when headline metrics improve. Headline metrics average over the traffic you already handle well. Edge lists probe the traffic you handle badly. Exam scenarios are built from edge lists in prose form, which is why candidates who practise with awkward inputs recognise the planted defect in a stem before reading the options. A selection spike settles framework debates faster than opinion exchanges. Build the thinnest end to end slice, one prompt through one endpoint to one parsed answer, in each serious candidate approach, and compare diff size, tracing quality, and upgrade risk on that slice. The spike is disposable by design, so its cost is bounded and its evidence is concrete. Teams that skip spikes choose frameworks by tutorial familiarity and discover integration friction during the real build. Exam stems describing a framework that looked simple in examples but fought the platform endpoint are really describing a missing spike. Prototype the integration seam first, because seams are where framework choices succeed or fail.

### Comparison

| Selection question | Evidence in the scenario | Design consequence |
| --- | --- | --- |
| Which components are required | Templates, endpoint, retriever, tracing | Framework must supply standard contracts |
| Which runtime shape fits | Fixed flow or dynamic tool choice | Chain versus agent runtime decision |
| What platform integration exists | Databricks endpoint and MLflow tracing support | Less glue code and observable spans |
| Who owns the dependency | Upgrade owner and pin testing | Sustainable version policy or hand written calls |

A framework is selected against an inventory. Familiarity and popularity are not inventory items.

## Common pitfalls

- Choosing a framework from developer familiarity before listing required components.
- Buying an agent runtime for a fixed pipeline that never needs dynamic tool choice.
- Ignoring tracing and endpoint integration fit on the Databricks platform.
- Hand writing every call for a large tool based agent that needs standard contracts.
- Skipping upgrade ownership for pinned framework and package versions.

## Exam focus

- Inventory required components before comparing LangChain and similar tools.
- Weigh Databricks endpoint integration and MLflow tracing support.
- Match chain versus agent runtime to fixed versus dynamic reasoning needs.
- State dependency ownership and upgrade testing in the selection.

## Summary

- Framework selection starts from a component inventory, not familiarity.
- Platform integration and tracing support are selection criteria on Databricks.
- Fixed flows need chains while dynamic tool choice needs an agent runtime.
- Dependency ownership and upgrade testing belong in the decision.
- Hand written calls remain right for very small call surfaces.
