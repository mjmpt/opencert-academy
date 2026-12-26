---
id: dbx-l-4.7
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.7]
lang: en
title: "Serving LLM applications through Foundation Model APIs"
summary: "Foundation Model APIs serve managed models through governed endpoints. Custom artefacts serve through Model Serving under team ownership. Hybrid chains combine owned retrieval logic with managed generation. Selection probes still decide which managed model fronts the endpoint. Permissions and usage signals govern managed endpoints like any resource."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
    title: "Databricks Foundation Model APIs (Databricks docs)"
    checked: 2026-12-10
    expect: ["Foundation Model APIs"]
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/
    title: "Model Serving (Databricks docs)"
    checked: 2026-12-10
    expect: ["Model Serving"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A small internal assistant needs a capable chat model quickly, without operating its own model deployment. The team also operates a custom summariser that must run specific code. The engineer must decide which workloads belong on Foundation Model APIs through Model Serving endpoints and which belong on custom model serving, and state how callers authenticate and are governed in each case.
:::

## What you need to know

### Foundation Model APIs serve managed models through endpoints

Databricks Foundation Model APIs expose managed foundation models through Model Serving style endpoints that callers invoke with platform authentication. The team consumes model capability without packaging weights or operating serving infrastructure. That trade suits chat, embedding, and similar managed tasks where the platform offered model passes application probes from domain three. The application still owns prompts, retrieval, guardrails, and evaluation. Managed serving removes model operations, not application responsibility. Exam stems describing a team that needs a capable model immediately, with no custom training story, point at this consumption path rather than at building a serving stack.

### Custom serving exists for artefacts the team owns

Models trained or packaged by the team, including pyfunc chains from this domain, serve through Model Serving as custom endpoints built from registered artefacts. The team then owns packaging, dependencies, scaling behaviour, and version promotion for that artefact. The deciding question is ownership of the model behaviour. If the intelligence is a vendor model behind prompts and retrieval, managed APIs fit. If the intelligence is code and weights the team produced, custom serving fits. Mixed designs are common: a custom pyfunc chain that internally calls a managed foundation endpoint for generation. Name the owner at each layer and the serving choice follows.

### Caller governance travels with managed endpoints

Managed endpoints are still governed platform resources. Callers need query permission, usage is attributable through the logging and gateway mechanisms of domain six, and guardrails can attach at the service layer. Rate and quota behaviour belongs to the platform offering and endpoint configuration discussion, stated from current documentation rather than assumed. The design should name the endpoint the application calls, who may call it, and which usage signals will be monitored. Stems describing unmanaged direct vendor calls from notebooks, with keys in code, contrast with this governed endpoint path. The exam expects platform endpoints plus permission and observability discipline.

### Model choice probes still apply to managed models

Using a managed API does not exempt the team from domain three selection. Attribute probes for format, language, tools, latency, and cost per completed request still decide which managed model the endpoint should front. Model availability and endpoint naming are configuration the deployment records with the application version. When a managed model is replaced by a newer endpoint, the application retests probes rather than assuming equivalence. Exam options that treat any accessible foundation endpoint as interchangeable ignore the probe discipline. Managed consumption changes who operates inference, never who owns the selection evidence.

## How it works in practice

The example calls a chat style request shape against a named endpoint in pseudocode form, marking where platform client code binds the endpoint. Exact client libraries vary by language and SDK version.

```python
ENDPOINT = 'team-chat-model'  # managed foundation endpoint chosen by probes

def ask(question):
    request = {
        'messages': [
            {'role': 'user', 'content': question},
        ]
    }
    return request  # submitted through the platform endpoint client in deployment
```

The teaching point is the boundary. The application builds a standard chat request, submits it to a named governed endpoint, and receives a completion the chain then validates. Authentication, permission checks, and usage recording happen at the platform layer for that endpoint. Custom chain logic, such as retrieval before the call, stays in the teams artefact. When you review a proposal, ask which model behaviours are managed and which are owned code, then check probes, permissions, and usage signals for the managed part. Exam stems blur this boundary to test whether you can draw it. Draw it by ownership and the serving decision becomes straightforward.

Managed endpoint selection should be revisited when platform offerings change. Foundation model catalogues gain stronger or cheaper entries over time, and the endpoints fronting them change names and limits. Schedule periodic probe reruns for the managed model behind a production endpoint, comparing challengers on the application panel from domain three. Switching managed models then becomes a configuration promotion through evaluation, not a disruptive rebuild of owned artefacts. Exam stems occasionally present a newer managed option beside an entrenched choice. The correct habit is evidence based reconsideration with probes, while avoiding churn for marginal gains that do not survive production shaped measurement.

### Comparison

| Workload owner | Serving path | Team operates |
| --- | --- | --- |
| Managed foundation model | Foundation Model API endpoint | Prompts, retrieval, probes, and governance |
| Team trained or packaged model | Custom Model Serving endpoint | Artefact, dependencies, and version promotion |
| Hybrid chain | Custom endpoint calling a managed model | Retrieval logic plus managed generation call |
| Notebook experiment | Direct client from a notebook | Nothing yet, this is not a deployment |

Managed APIs remove model operations. They never remove application ownership of selection and governance.

A client moves from an interactive notebook to a scheduled application. Requests are now larger because the application includes the entire conversation history. Compare the actual request sizes and response times with the notebook sample. Record the selected endpoint, returned status and usage information without retaining sensitive message content. Test a bounded history that keeps the facts needed for a follow-up question. Check that the shorter request still resolves references to earlier messages. A reduction in input length is useful only if the resulting response meets the same task requirements. Measure the effect on both cost and the time users wait.

:::predict An internal assistant needs a hosted chat model quickly; a custom summarizer must run specific code. Which workload fits Foundation Model APIs?
Use Foundation Model APIs for the assistant if the available model meets its requirements. Keep the custom summarizer on a deployment that runs its required code. Compare task fit, control, latency, and ownership.
:::

:::warning Common pitfalls
- Building serving infrastructure for a managed model task the platform already offers.
- Calling external providers with literal keys instead of governed platform endpoints.
- Assuming managed access exempts the team from attribute probes and evaluation.
- Misclassifying a custom trained artefact as a managed endpoint workload.
- Forgetting query permissions and usage signals for managed endpoints.
:::

:::exam-lens Exam focus
- Route managed foundation tasks through Foundation Model API endpoints.
- Serve team owned artefacts through custom Model Serving endpoints.
- State ownership per layer in hybrid designs that combine both paths.
- Keep probe, permission, and usage discipline for managed consumption.
:::

## Summary

- Foundation Model APIs serve managed models through governed endpoints.
- Custom artefacts serve through Model Serving under team ownership.
- Hybrid chains combine owned retrieval logic with managed generation.
- Selection probes still decide which managed model fronts the endpoint.
- Permissions and usage signals govern managed endpoints like any resource.
