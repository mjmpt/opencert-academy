---
id: dbx-l-3.11
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.11]
lang: en
title: "Using MLflow and the Agent Framework for agentic systems"
summary: "['Agentic code needs tracing from the first run to be debuggable.', 'An entry contract lets one codebase serve notebooks and endpoints.', 'Evaluation scorers consume the traces development already produced.', 'Registration turns agent code into a governed deployable version.', 'Missing traces, contracts, or registration are named development faults.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/
    title: "Develop agents on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["Agent Bricks", "MLflow Tracing"]
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/tracing/overview
    title: "MLflow Tracing overview (Databricks docs)"
    checked: 2026-12-10
    expect: ["MLflow Tracing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A team builds a tool using support agent in code rather than with a low code builder. The agent calls a model, a retriever, and two Unity Catalog functions, and it must be debuggable, evaluable, and deployable. The lead asks how MLflow and the Databricks agent framework pieces fit together during development, so the agent is not a notebook demo that cannot be traced or promoted.

## What you need to know

### Development needs tracing from the first run

Agentic code branches and calls tools dynamically, so final text alone cannot explain behaviour. MLflow tracing records spans for model calls, retriever calls, and tool executions, giving the developer a step tree for every run. Enabling framework autologging, such as the LangChain integration, or instrumenting the Databricks agent framework patterns, should happen in the first working version. Retrofitting observability after behaviour is tuned means the tuning evidence was never recorded. Exam stems describing an agent that cannot be debugged point at missing tracing. The corrective habit is traces on from day one, stored in the experiment that tracks the agent versions.

### The agent framework pattern separates behaviour from serving

Databricks agent development expects an application entry point that the framework can serve, commonly a predict style function or a ResponsesAgent style interface depending on the pattern in use, wrapped so Model Serving or Agent Runtime can invoke it. Keeping business logic behind that entry contract lets the same agent run in a notebook evaluation and behind a serving endpoint without rewriting. Tool definitions, prompt templates, and model endpoint names stay as configuration the entry point reads. Stems that describe rewriting the agent for deployment are describing a missing entry contract. Name the contract first, then implement behaviour inside it.

### Evaluation consumes the same traces development produced

MLflow GenAI evaluation runs the agent on a labelled dataset, captures traces, and applies scorers to those traces. Because development tracing and evaluation tracing share a shape, a production failure trace can become an evaluation sample without translation. This continuity is why tracing discipline precedes evaluation discipline in the domain order. An agent built without tracing cannot be evaluated properly, only sampled for final text quality. Exam options that propose evaluation by prompt guessing, without traces, miss the mechanism the platform provides and the evidence it preserves. Build the trace habit, then evaluation becomes routine.

### Promotion moves registered versions, not notebooks

When the agent is ready, the code artefact is logged and registered through MLflow model mechanisms, with its signature, dependencies, and input examples, and then served from the registered version. Unity Catalog registration governs who may deploy and call it. Notebook files are development surfaces, not release artefacts. This promotion discipline mirrors domain four and is stated here because agentic systems often skip it under demo pressure. A stem describing a hand copied notebook deployed to production is missing registration, signing, and serving from a versioned artefact, and that missing chain is the assessed fault.

## How it works in practice

The example enables LangChain autologging, sets a Databricks experiment, and runs a tool calling style chain shape. A full agent adds tool definitions behind the same tracing regime.

```python
import mlflow
from langchain_openai import ChatOpenAI
from langchain_core.tools import tool
from langgraph.prebuilt import create_react_agent

mlflow.set_tracking_uri('databricks')
mlflow.set_experiment('/Shared/support-agent')
mlflow.langchain.autolog()

@tool
def lookup_warranty(serial: str) -> str:
    'Return warranty status for a serial number.'
    return 'in warranty'

agent = create_react_agent(ChatOpenAI(model='gpt-4o-mini'), [lookup_warranty])
result = agent.invoke({'messages': [{'role': 'user', 'content': 'Is AB123 covered?'}]})
```

Focus on the regime rather than the specific model name, which a Databricks deployment would replace with a platform endpoint wrapper. Autologging is switched on before the agent runs, the experiment path is explicit, and the tool is a typed function the framework can call and trace. Each run therefore leaves a span tree showing the model decision, the tool call with its arguments, and the final message. Those traces feed evaluation and incident diagnosis without new instrumentation. In design review, ask three questions of any agentic proposal: where are traces, where is the entry contract, and which registered version will serve. Missing any answer is a development plan gap the exam expects you to name. Keep the boundary between application code and model behaviour explicit. Put validation, formatting, and safety checks in code you control, and reserve the model call for the language task itself. When a requirement is deterministic, such as a date range or a required identifier, code should enforce it rather than hoping a prompt instruction does. Exam options that move a hard rule into prose instructions are usually the trap in this section. Development speed in this area hides a trap: it is easy to change prompts, models, and chunking in the same afternoon and attribute the result to whichever change felt most promising. Resist that attribution until a controlled run isolates the variable. A shared evaluation notebook where one variable changes per run, with results logged beside dataset and scorer versions, pays for itself within the first confusing regression. Skilled teams treat that notebook as infrastructure, not as a personal scratchpad, and they protect its labelled sets from casual edits. The discipline feels slow for a day and then makes every later decision faster, because evidence replaces debate in design reviews. Entry contract tests deserve a place beside agent behaviour tests. Call the serving entry point with signature shaped inputs in a notebook, confirm tool traces appear, and only then judge answer quality. Contract failures such as wrong field names or unserialisable outputs surface immediately in that call, while end to end demos built around internal functions skip the seam production will use. Keep one contract smoke test in the pipeline for every agent version. Exam stems describing agents that work in notebooks and fail at endpoints usually trace to an untested entry contract. Proving the seam early converts a deployment surprise into a development observation with a cheap fix.

### Comparison

| Development concern | Framework habit | Evidence produced |
| --- | --- | --- |
| Debugging dynamic behaviour | MLflow tracing from the first run | Span tree per agent run |
| Serving the same code | Entry contract the framework can invoke | Notebook and endpoint parity |
| Evaluating the agent | Scorers over captured traces | Labelled scores tied to versions |
| Promoting safely | Registered version served, not a notebook | Governed deployable artefact |

Tracing, entry contract, evaluation, and registration form one development regime for agentic code.

## Common pitfalls

- Building an agent with no tracing and then guessing at failures from final text.
- Rewriting agent logic for deployment instead of serving behind an entry contract.
- Evaluating final answers only, with no traces for scorers to consume.
- Promoting a notebook copy rather than a registered model version.
- Hiding tool definitions and endpoints as scattered literals instead of configuration.

## Exam focus

- Enable MLflow tracing for agentic runs from the first working version.
- Implement behaviour behind a framework entry contract that serving can invoke.
- Reuse development traces as evaluation and incident evidence.
- Promote registered versions with signatures and dependencies, not notebooks.

## Summary

- Agentic code needs tracing from the first run to be debuggable.
- An entry contract lets one codebase serve notebooks and endpoints.
- Evaluation scorers consume the traces development already produced.
- Registration turns agent code into a governed deployable version.
- Missing traces, contracts, or registration are named development faults.
