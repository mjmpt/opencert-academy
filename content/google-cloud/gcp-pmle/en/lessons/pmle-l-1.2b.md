---
id: pmle-l-1.2b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-1.2]
lang: en
title: "Foundational models in Model Garden and the Gemini API"
summary: "Model Garden catalogues foundation, tunable and task specific models. The Gemini API generates content from prompts and media. Retrieval quality decides grounding quality. Start customisation at the cheapest rung that passes evaluation. Model choice trades quality against cost and latency."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini/platform/models/model-garden
    title: "Model garden overview (Gemini platform)"
    checked: 2026-12-10
    expect: ["Model garden overview"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/reference/models/inference
    title: "Generate content with the Gemini API (Gemini platform)"
    checked: 2026-12-10
    expect: ["Generate content with the Gemini API"]
  - url: https://docs.cloud.google.com/gemini/platform
    title: "Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Gemini platform"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A legal operations team wants a drafting assistant that summarises contracts and answers questions over clause libraries. Building a language model from scratch is out of scope, and a task specific API cannot summarise in the house style. The ML engineer proposes a foundational model from Model Garden through the Gemini API, with retrieved clause text in the prompt and an evaluation set of known answers. The team lead asks what Model Garden actually provides, how a model is accessed in production, and which parts of quality still belong to the application team.
:::

## What you need to know

### What Model Garden contains

Model Garden is a model library for discovering, testing, customising and deploying models and assets from Google and Google partners in one location. Its categories separate foundation models, fine tunable models and task specific solutions. Foundation models are pretrained multitask large models that can be tuned or customised for specific tasks. Fine tunable models are meant to be adapted with your data through a notebook or pipeline. Task specific solutions are prebuilt models for defined jobs, many ready to use and some customisable with your own data.

That catalogue structure is the exam point. A stem that asks for a general language capability adapted to a business task points to a foundation model, while a stem that asks for a ready made specialised solution points to the task specific category. Model Garden also provides a consistent deployment pattern across model types and built in integration with tuning, evaluation and serving on the platform. For hosted generative models the platform handles deployment and serving mechanics, which shifts your work to prompts, grounding data, evaluation and application controls rather than to operating model servers.

### Calling the Gemini API

The Gemini API surface supports generating content from prompts through methods such as generateContent and streaming variants, with request parts that can carry text and media according to the model reference. In application code the current client pattern creates a client for a project and location, then calls the model generation method with the model name and contents. Keep model selection, safety settings and generation parameters in configuration so a change of model version is a reviewed config change rather than a code hunt. Streaming matters when users read long outputs interactively, because time to first token shapes the perceived latency more than total generation time.

Grounding keeps answers tied to your sources. Supply retrieved clause text in the request, instruct the model to answer from that text, and require citations back to the supplied passages. The application still owns retrieval quality: if the wrong clause is retrieved, a fluent answer can be fluent and wrong. Log prompts, retrieved context identifiers and responses for evaluation samples, while applying data handling rules to production logs. A foundational model is a reasoning component inside your system, not a record of truth, and the surrounding retrieval and review steps decide whether its output can be trusted for a given workflow.

### Tuning, evaluation and operating cost

Customisation ranges from prompt design and retrieval, through tuning a fine tunable model on your examples, to deploying a partner or open model from the catalogue. Start at the cheapest rung that passes your evaluation set. Prompt and retrieval changes are fast to test. Tuning changes model behaviour more deeply and needs a held out evaluation set plus a regression check that general tasks did not degrade. Record which rung produced the deployed behaviour, because support questions differ: a retrieval fault and a tuning fault look similar in a user complaint and need different fixes.

Cost and latency follow token volume and model choice. Longer context, larger models and reasoning heavy settings raise both. Measure answer quality per unit of traffic on your evaluation set, then pick the smallest configuration that holds quality. Cache repeated context where the product allows it and trim retrieved passages to the sections the answer needs. The exam rewards this arithmetic habit: a bigger model that improves evaluation by a margin nobody uses, at several times the request cost, is the wrong recommendation when a smaller configuration already passes the business acceptance test.

## How it works in practice

The team builds a small evaluation harness before any tuning discussion. The snippet calls the Gemini API through the client pattern and returns the generated text for scoring against known answers.

```python
from google import genai

client = genai.Client(project="legal-ops-project", location="us-central1")

prompt = (
    "Summarise the termination clause using only the text below. "
    "Cite the passage you used.\n\n" + clause_text
)
response = client.models.generate_content(
    model="gemini-2.5-flash",
    contents=prompt,
)
print(response.text)
```

Treat the printed text as a draft artefact for the evaluation set, not as a production answer. Score each response for factual support in the supplied clause and for citation presence, then review failures by cause: missing retrieval, instruction ambiguity, or model error. Only failures that persist after retrieval and prompt fixes justify a tuning project. Keep the model identifier in configuration and log it with each evaluation run, so a later quality change can be tied to a model version change rather than discovered months later as unexplained drift in answers.

Model version change control deserves a calendar as well as a configuration file. Hosted model identifiers and catalogue listings evolve, so the team reviews available versions quarterly against the evaluation set and upgrades deliberately with regression results attached. Emergency upgrades forced by vendor deprecations follow the same gate with compressed timing, never bypassing evaluation entirely. Prompt templates version alongside models, because a prompt tuned for one model generation can misbehave on the next. The release record lists model, prompt and retrieval versions as a triple, and rollback restores the triple rather than a single component guessed during an incident.

### Comparison

| Approach | Best for | Main risk |
| --- | --- | --- |
| Hosted foundation model API | General language tasks in your app | Retrieval faults dressed as model faults |
| Fine tunable model | House style learned from examples | Overfitting to a narrow example set |
| Task specific solution | Defined specialised job | Mismatch with your label definitions |
| Partner or open model in catalogue | Portability or special capability needs | Operating and evaluation burden |

Climb the customisation ladder only as far as your evaluation results require. Most business assistants start with a hosted foundation model, good retrieval and a scored evaluation set. Tuning is a response to measured failures, not a starting ritual.

:::warning Common pitfalls
- Calling a foundation model a source of truth instead of grounding answers in retrieved text.
- Tuning before fixing retrieval, then blaming the model for missing context.
- Hard coding the model name in many places instead of keeping it in configuration.
- Ignoring token volume when comparing a large model against a smaller one.
- Deploying without an evaluation set of known answers to catch regressions.
:::

:::exam-lens Exam focus
- Name the Model Garden categories and what each is for.
- Use the Gemini API generate content pattern from application code.
- Ground answers in retrieved text and require citations.
- Start with prompt and retrieval fixes before tuning.
- Compare models on quality per cost and latency.
:::

## Summary

- Model Garden catalogues foundation, tunable and task specific models.
- The Gemini API generates content from prompts and media.
- Retrieval quality decides grounding quality.
- Start customisation at the cheapest rung that passes evaluation.
- Model choice trades quality against cost and latency.

### Case evidence and decision

The data steward finds that a product category has 18 percent missing values, while other categories have less than 2 percent. One analyst says to drop every incomplete row. A second says to fill every gap with the median. Both can erase meaning. The missingness may mark a recent product flow that never collected the field, or it may represent a failed source feed. Inspect missingness by product, date, and source system, then compare row counts against the upstream event log. If one feed stopped, repair ingestion and hold the affected period out of training. If the field is legitimately not collected for a product, represent that condition explicitly and avoid treating the imputed value as observed truth. Record the decision with the feature definition. A training-serving parity check must apply the same rule to incoming records. This evidence-based distinction prevents a convenient preprocessing default from turning an operational outage into a learned customer segment.

:::predict A feature is absent for 18 percent of one product, but upstream event counts are normal and that product never collects it. Should rows be dropped as incomplete?
Preserve them with a documented missingness representation that matches serving. The evidence indicates structural absence, not a broken feed.
:::
