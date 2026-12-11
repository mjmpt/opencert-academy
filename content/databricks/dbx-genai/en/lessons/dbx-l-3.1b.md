---
id: dbx-l-3.1b
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.1]
lang: en
title: "LangChain components on Databricks in practice"
summary: "['Platform chat wrappers call named Databricks endpoints without scattered request code.', 'Retriever components give index parameters a single owner.', 'MLflow autologging produces span evidence for chain diagnosis.', 'Prompt templates and parsers keep framework glue thin and testable.', 'Credentials belong to platform mechanisms, never notebook literals.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/tracing/overview
    title: "MLflow Tracing overview (Databricks docs)"
    checked: 2026-12-10
    expect: ["MLflow Tracing"]
  - url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
    title: "RAG on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["retrieval-augmented generation", "Delta Lake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

The team selects a LangChain based assembly for the manuals assistant. The chain must call a Databricks model endpoint, retrieve passages through a vector search tool, and emit MLflow traces so failures can be inspected span by span. A first attempt hard codes an external API key and builds prompts by string concatenation in three places. The engineer must rebuild the assembly with platform model wrappers, a retriever component, and automatic tracing.

## What you need to know

### Use platform chat wrappers for Databricks endpoints

Framework code needs a chat model component that targets the endpoint the application actually serves from. Databricks integrations provide a chat wrapper bound to a Model Serving or Foundation Model endpoint name, so the chain calls platform infrastructure without hand rolled request code. The endpoint name becomes configuration, not code scattered through prompts. Secrets and credentials belong to platform mechanisms and environment handling, never literal keys in notebook cells that get copied into documents. Stems describing a hard coded external key beside a Databricks endpoint are pointing at this wrapper and credential discipline as the correction.

### Expose retrieval as a component the chain can reuse

A retriever component wraps the vector index query behind a standard interface, returning documents the prompt stage can consume. That wrapper lets the same retrieval serve a plain chain today and an agent tool tomorrow, and it lets evaluation call retrieval alone for the ranking measurements from domain two. Building the retriever as a named component also fixes where embedding queries, filters, and top k settings live. If three notebook cells each query the index with slightly different parameters, retrieval behaviour has three owners and no owner. The component discipline from domain one applies unchanged inside the framework.

### Automatic tracing turns chain runs into evidence

MLflow autologging for LangChain records spans for chain starts, model calls, and retriever calls when tracing is enabled for the experiment. That span tree is the difference between knowing an answer was wrong and knowing which stage produced the wrong input. Enable tracing in the notebook experiment, run representative and awkward inputs, and inspect spans before tuning prompts. Tracing also creates the artefacts that later evaluation scorers consume in domain six. An exam stem that asks how to prove which stage failed in a framework chain expects the trace answer, not a guess based on final text.

### Keep framework glue thin and platform logic explicit

The healthiest assembly uses the framework for component contracts and interchange, while Databricks specific behaviour stays visible in configuration: endpoint names, index names, Unity Catalog objects, and experiment paths. Prompt text lives in templates the framework formats, so prompt changes are reviewable diffs rather than scattered concatenations. Structured output parsing belongs in a parser component whose failures can be logged. When a stem offers a choice between framework standard components and bespoke string surgery in five cells, the standard components win on testability. Thin glue also makes the eventual exit path cheaper if the framework is ever replaced.

## How it works in practice

The example wires a prompt template to a Databricks chat model and enables MLflow LangChain autologging. Endpoint and experiment names are configuration values a team replaces per environment.

```python
import mlflow
from databricks_langchain import ChatDatabricks
from langchain_core.prompts import ChatPromptTemplate
from langchain_core.output_parsers import StrOutputParser

mlflow.set_tracking_uri('databricks')
mlflow.set_experiment('/Shared/manuals-assistant')
mlflow.langchain.autolog()

prompt = ChatPromptTemplate.from_template(
    'Answer from the evidence.\nEvidence: {evidence}\nQuestion: {question}'
)
llm = ChatDatabricks(endpoint='manuals-model')
chain = prompt | llm | StrOutputParser()
result = chain.invoke({'evidence': 'passages go here', 'question': 'what changed?'})
```

Read the assembly for ownership. The template owns prompt shape, the chat wrapper owns the endpoint call, the parser owns output conversion, and autologging owns trace creation. Retrieval would slot in as a component producing the evidence value, keeping index parameters in one place. Credentials never appear, because the wrapper uses platform authentication for the named endpoint. In a design review, that separation lets each failure class be inspected in the trace: prompt spans show the formatted input, retrieval spans show documents returned, and model spans show the raw reply. Frameworks earn their keep exactly when failures become this legible. Read failures qualitatively before you reach for a larger model. Sort a sample of bad answers into groups such as missing evidence, wrong evidence, ignored format, unsafe content, and correct content in the wrong tone. Each group points at a different component, and only some groups respond to model choice at all. This sorting step is slow for an hour and fast for the rest of the project, because it stops the team from paying for a bigger model to fix a data problem. Development speed in this area hides a trap: it is easy to change prompts, models, and chunking in the same afternoon and attribute the result to whichever change felt most promising. Resist that attribution until a controlled run isolates the variable. A shared evaluation notebook where one variable changes per run, with results logged beside dataset and scorer versions, pays for itself within the first confusing regression. Skilled teams treat that notebook as infrastructure, not as a personal scratchpad, and they protect its labelled sets from casual edits. The discipline feels slow for a day and then makes every later decision faster, because evidence replaces debate in design reviews. Template discipline deserves one more pass because prompt text migrates between notebooks so easily. Keep the production template in a single reviewed location, load it into the chain by name or version as domain four teaches, and forbid local copies with small edits. Local copies drift silently until two environments run different instructions under the same chat UI. Versioned templates turn prompt changes into reviewable artefacts with evaluation records attached. The same rule protects retriever settings, which should live in one configuration object the chain reads at startup. Reviewers can then audit current behaviour by reading configuration and templates, rather than by diffing five notebooks that each claim to be the application.

### Comparison

| Component | Owns | Inspect in the trace |
| --- | --- | --- |
| Chat prompt template | Message shape and variables | Formatted prompt span input |
| Databricks chat wrapper | Endpoint call for the named model | Model span request and response |
| Retriever component | Index query, filters, and depth | Documents returned per run |
| MLflow autologging | Span creation across the chain | Chain, retrieval, and model spans |

Thin framework glue keeps endpoint, index, and experiment configuration explicit and failures inspectable.

## Common pitfalls

- Hard coding external API keys in notebooks instead of using platform endpoint wrappers.
- Concatenating prompts in several cells so no single template owns the prompt shape.
- Querying the vector index inline in multiple places with divergent parameters.
- Tuning prompts blind because autologging spans were never enabled or inspected.
- Hiding Databricks configuration inside framework code instead of naming it explicitly.

## Exam focus

- Bind the chain chat component to a named Databricks endpoint through the platform wrapper.
- Wrap vector retrieval as a reusable retriever component with one parameter owner.
- Enable MLflow LangChain autologging and inspect spans to locate failures.
- Keep prompt templates, parsers, and configuration as reviewable separate components.

## Summary

- Platform chat wrappers call named Databricks endpoints without scattered request code.
- Retriever components give index parameters a single owner.
- MLflow autologging produces span evidence for chain diagnosis.
- Prompt templates and parsers keep framework glue thin and testable.
- Credentials belong to platform mechanisms, never notebook literals.
