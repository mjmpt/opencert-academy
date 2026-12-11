---
id: dbx-l-3.7
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.7]
lang: en
title: "Selecting the best LLM from application attributes"
summary: "['Application attributes define the model selection before any demo is judged.', 'Hard constraints eliminate candidates before preference scoring begins.', 'Probes must be shaped like the real workload to expose failure modes.', 'Cost is measured per completed request at production prompt sizes.', 'The selection record states the trade-off that was accepted.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
    title: "Databricks Foundation Model APIs (Databricks docs)"
    checked: 2026-12-10
    expect: ["Foundation Model APIs"]
  - url: https://docs.databricks.com/aws/en/large-language-models/ai-playground
    title: "AI Playground (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Playground"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Three candidate models pass a casual demo. One is strong at long document reasoning but slow and expensive per token. One is fast and cheap with weaker instruction following on strict formats. One supports the needed languages and tool calling but has a smaller context. The application needs reliable formats, bilingual answers, tool calls, and interactive latency. The engineer must select the model from application attributes rather than from demo charm.

## What you need to know

### Attributes come from the application, not the leaderboard

Model selection starts with the attribute list the application imposes: context needs from document and prompt sizes, language coverage, tool calling support, structured output reliability, latency budget, cost per request, and deployment constraints such as region or data handling. Score each candidate against that list with tests drawn from the application itself. Leaderboard rank on unrelated tasks is weak evidence, because the application needs a particular intersection of attributes. Exam stems embed the attribute list in scenario facts, such as bilingual users, strict downstream parsing, or a two second interaction budget. Read facts as filters first and as preferences second.

### Test attributes with application shaped probes

Each attribute needs a probe from the real workload. Format reliability is probed with the actual schema and edge inputs from domain one. Tool calling is probed with the real tool list and argument validation failures. Bilingual quality is probed with representative questions in each language. Latency is probed at realistic prompt sizes, because a short demo prompt hides the cost of long evidence. Cost is computed per completed application request, including retries and retrieved context, not per thousand tokens in isolation. A candidate that wins generic probes and fails application probes loses, and stems describing demo success followed by production format failures are teaching exactly that ordering.

### Trade-offs are stated, not wished away

Strong long context reasoning at high cost may lose to a smaller model with retrieval that keeps prompts short. Fast cheap generation may lose when strict format failures create downstream incidents. The selection record should name the winning attribute trade-off in one sentence, such as format reliability was weighted above raw reasoning because the parser contract is unforgiving. That sentence is the senior engineer artefact the objective tests. It also tells future teams which attribute would reopen the decision if requirements change. Exam options often offer the model that is best on the loudest attribute while violating a hard constraint. Hard constraints eliminate first.

### Platform availability shapes the shortlist

On Databricks the candidate must be reachable through the serving path the application uses, whether a Foundation Model API option or a served custom model, with permissions and region support that match the workspace. A model that cannot be called from the chosen endpoint is not a candidate however strong its card looks. Metadata and model cards, covered in the next lessons, supply the documented attributes that probes then verify. Selection therefore moves from application attributes, to documented metadata, to empirical probes, to a recorded trade-off. Skipping the probe stage repeats the demo mistake that opened the scenario.

## How it works in practice

The example encodes attribute filters as a scorecard. Hard constraints remove candidates before weighted scoring begins, mirroring the selection habit this lesson teaches.

```python
ATTRIBUTES = ['bilingual', 'tool_calling', 'strict_format', 'interactive_latency']
CANDIDATES = {
    'model-a': {'bilingual': True, 'tool_calling': True, 'strict_format': True, 'interactive_latency': False},
    'model-b': {'bilingual': True, 'tool_calling': True, 'strict_format': True, 'interactive_latency': True},
}

def passes(model):
    return all(CANDIDATES[model].get(a, False) for a in ATTRIBUTES)
```

Model A fails the latency attribute, so it is eliminated before quality scoring starts, however impressive its reasoning demo was. Model B passes every hard attribute and only then earns comparison on cost and quality probes. That order, hard filters before preferences, is the transferable skill. In a real selection you would add measured probe results for format reliability in both languages and tool argument accuracy, plus cost per completed request at production prompt sizes. The exam compresses those measurements into scenario facts. Your job is to honour the facts as constraints and choose the candidate that survives all of them, then state the trade-off you accepted on the remaining preferences. Read failures qualitatively before you reach for a larger model. Sort a sample of bad answers into groups such as missing evidence, wrong evidence, ignored format, unsafe content, and correct content in the wrong tone. Each group points at a different component, and only some groups respond to model choice at all. This sorting step is slow for an hour and fast for the rest of the project, because it stops the team from paying for a bigger model to fix a data problem. Development speed in this area hides a trap: it is easy to change prompts, models, and chunking in the same afternoon and attribute the result to whichever change felt most promising. Resist that attribution until a controlled run isolates the variable. A shared evaluation notebook where one variable changes per run, with results logged beside dataset and scorer versions, pays for itself within the first confusing regression. Skilled teams treat that notebook as infrastructure, not as a personal scratchpad, and they protect its labelled sets from casual edits. The discipline feels slow for a day and then makes every later decision faster, because evidence replaces debate in design reviews. Probe design should include failure shaped inputs for each attribute, not only success shaped ones. Strict format probes need malformed source text, tool calling probes need ambiguous requests, and bilingual probes need questions where a careless model switches language mid answer. A model that passes polite probes and fails awkward ones will fail in production shaped ways, because production traffic is mostly awkward. Attribute scorecards should therefore report probe failure classes beside pass rates, so selection debates reference observed behaviours instead of vendor claims. The exam encodes probe quality by describing demo inputs in a stem. Workload shaped probes, including awkward ones, are the evidence standard this objective teaches.

### Comparison

| Application attribute | Probe from the workload | Failure if ignored |
| --- | --- | --- |
| Context and prompt size | Real evidence lengths through the endpoint | Strong model that cannot fit the workflow |
| Language coverage | Representative questions per language | Fluent answers that degrade for one user group |
| Tool calling and formats | Schema and tool probes with edge inputs | Parser breaks and invalid tool arguments |
| Latency and cost | End to end timing and cost per request | Demo speed that collapses at production prompt sizes |

Hard attributes eliminate candidates. Preferences are compared only among survivors.

## Common pitfalls

- Selecting by leaderboard position or demo impression instead of application attributes.
- Probing with toy prompts that hide context, language, format, and latency failures.
- Letting a preferred attribute override a violated hard constraint such as language support.
- Pricing per token in isolation instead of cost per completed application request.
- Shortlisting models the chosen serving path cannot actually call from the workspace.

## Exam focus

- Derive hard attributes from application facts before comparing candidates.
- Probe format, tool, language, latency, and cost with workload shaped tests.
- Eliminate on hard constraints and only then weigh preferences.
- Record the accepted trade-off in one sentence tied to the attribute weights.

## Summary

- Application attributes define the model selection before any demo is judged.
- Hard constraints eliminate candidates before preference scoring begins.
- Probes must be shaped like the real workload to expose failure modes.
- Cost is measured per completed request at production prompt sizes.
- The selection record states the trade-off that was accepted.
