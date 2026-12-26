---
id: genl-l-3.4
exam: nca-genl
exam_version: "not stated on the page"
objective_ids: [genl-3.4]
lang: en
title: "Evaluating technologies: cost, portability, and fit"
summary: "Technology choices are weighted scorecards agreed before trials, not deck contests. Portability prices the cost of changing your mind: interfaces, formats, and lock in points. Cost models include idle capacity and engineering time, tested at multiple volumes. Hosted wins spiky low volume; self-hosting wins steady high volume; hybrids exist. Supervised trials produce auditable evidence for a senior decision."
origin: ai-draft
sources:
  - url: https://www.nvidia.com/en-us/learn/certification/generative-ai-llm-associate/
    title: "NVIDIA Generative AI LLM Certification Exam (NCA-GENL) (NVIDIA)"
    checked: 2026-12-13
    expect: ["generative ai llm", "core machine learning and ai knowledge"]
  - url: https://docs.nvidia.com/nim/large-language-models/latest/
    title: "NVIDIA NIM for Large Language Models (NVIDIA)"
    checked: 2026-12-10
    expect: ["large language models", "inference microservice"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Three serving options compete for the support copilot: a hosted API, self-hosted NIM containers on company GPUs, and a smaller open model on existing servers. Each vendor deck claims victory on a different chart. The senior engineer asks you to build the evaluation that settles the choice on cost, portability, and measured quality.
:::

:::predict A hosted service looks cheaper at average volume, while self-hosting must reserve capacity for a monthly peak. What comparison resolves the cost claim?
Recompute both options across low, expected, and peak volume with idle capacity, retry costs, support, and engineering time included under shared assumptions.
:::

## What you need to know

### Evaluation dimensions

Technology evaluation compares options across dimensions that each veto alone can decide. Quality measures task performance on internal data with identical prompts. Cost counts per request or per thousand tokens at expected volume, plus idle capacity, licences, and engineering time. Portability asks how hard migration is: standard APIs, container packaging, model export formats, and data residency. Operability covers monitoring, scaling behaviour, upgrade paths, and failure modes known from the field. Latency and throughput constrain user experience at peak load. Compliance covers data handling, retention, and jurisdiction. A weighted scorecard with agreed weights prevents the loudest deck from winning. Weights are set with the senior engineer before trials, because weights chosen after results are rationalisations with arithmetic attached.

Compatibility and usability need separate tests. For compatibility, replay a request from the existing client and check whether it can parse the response without an adapter. For usability, ask a support agent to find a cited source and correct an answer. Record how long each step takes and where the agent needs help. A service can pass the client test while slowing down the support team.

### Portability in practice

Portability is the cost of changing your mind later. Standard interfaces such as OpenAI compatible APIs, containerised NIM microservices, and ONNX export formats lower switching costs between providers and hardware. Proprietary prompt features, fine tuned weights locked to one platform, and vector indexes built with one embedding model all raise exit costs in different currencies. Portability also includes hardware portability: a model that runs only on the largest GPU narrows future procurement. Evaluating portability means listing lock in points per option and pricing the migration each implies. Teams rarely regret choosing a portable option during a quiet quarter. They regret deep lock in during the incident, audit, or repricing that reveals what the discount really bought.

### Cost modelling

Cost models must count the whole behaviour, not the token price alone. Hosted APIs charge per token with no idle cost, which wins at spiky low volume. Self-hosting pays for GPUs around the clock plus operations time, which wins at steady high volume where utilisation stays high. Hybrid routing sends simple requests to small local models and hard ones to hosted models, paying for both systems and gaining the strengths of each. Worked arithmetic uses realistic prompt and answer lengths from production samples, expected growth, and peak to average ratios. Sensitivity checks ask how the answer changes at double volume or half utilisation. A cost claim without volume assumptions is a slogan. The evaluation report states assumptions beside every number so finance can disagree productively.

### Running the trial under supervision

Trials measure on internal data under senior supervision. Freeze the prompt set and scoring rubric, run each option through the same cases, and record quality, latency, unit cost, and operational observations such as cold starts and failure behaviour. Include the migration effort as a measured item: engineer days to port the integration counts against the option. Emerging technology trials deserve extra scepticism about documentation maturity, community support, and version churn. The report ranks options per dimension and states the recommended choice with its decisive factors and its risks. Evaluation at associate level is evidence production for a senior decision. The craft is fairness: identical inputs, declared weights, and numbers a sceptic can recompute.

### Counting total cost and exit cost

Technology evaluation fails when licence price stands in for total cost. Add the operating costs around the headline figure: accelerator hours at expected utilisation, storage for models and indexes, retrieval and reranking calls per request, and the engineering time each option demands for integration, monitoring, and upgrades. Count evaluation and retraining runs as well, since a cheap model that needs weekly tuning can cost more than a dearer stable one. Portability deserves the same ledger treatment. Note which formats, APIs, and data stores would have to change to leave the platform, what export paths exist for indexes and fine tuned artifacts, and how long a migration would realistically take. Test the exit claim on a small scale where possible, such as exporting one index and serving it elsewhere. Close the evaluation with a recommendation that prices risk explicitly, including lock in risk and support quality. Senior engineers fund evidence, not brochures, and total cost tables are evidence.

## How it works in practice

Run the three option evaluation. First, agree dimensions and weights with the senior engineer: quality, unit cost at forecast volume, portability, operability, latency at peak, and data control. Second, freeze fifty representative support cases with a scoring rubric and run each option on identical inputs. Third, compute unit costs from measured token counts at low and high volume, including idle capacity for self-hosting and engineering time for migration. Fourth, list lock in points per option: proprietary features, weight formats, and index rebuild costs. Fifth, report the scorecard with assumptions, sensitivity at double volume, and a recommendation whose decisive factors are named. The winning option may differ by volume scenario, and stating that honestly is better than forcing one answer. The senior decision then rests on evidence instead of deck quality.

```python
# Unit cost comparison at two volumes (illustrative)
def hosted_cost(requests, tokens_per_request, price_per_1k):
    return requests * tokens_per_request / 1000 * price_per_1k

def selfhosted_cost(gpu_per_hour, hours):
    return gpu_per_hour * hours

for volume in [100000, 1000000]:
    print(volume, "hosted:", round(hosted_cost(volume, 1500, 0.004), 2),
          "self-hosted flat:", selfhosted_cost(3.5, 720))
```

### Comparison

| Dimension | Hosted API tendency | Self hosted tendency |
| --- | --- | --- |
| Cost at low spiky volume | Pay per use, no idle cost | Idle GPUs dominate |
| Cost at steady high volume | Per token fees accumulate | Utilisation spreads fixed cost |
| Portability | API dependent, easy start and exit | Containers and standard formats travel well |
| Operations burden | Vendor runs the stack | Team owns scaling and upgrades |
| Data control | Data leaves the building | Data stays, compliance simplifies |

:::warning Common pitfalls
- Comparing vendor decks: Each deck chooses friendly dimensions. Internal trials on identical inputs replace brochure arithmetic.
- Token price without volume: Unit cost flips between low and high volume. Model both scenarios with measured token counts.
- Ignoring idle capacity: Self-hosted GPUs charge around the clock, including nights and weekends. Utilisation belongs in every cost model.
- Unpriced lock in: Proprietary features and locked weights bill later at migration time. List lock in points per option up front.
- Weights set after results: Post hoc weighting rationalises a preferred winner. Agree dimensions and weights before trials run.
:::

:::exam-lens Exam focus
- List evaluation dimensions: quality, cost, portability, operability, latency, and compliance, weighted in advance.
- Explain portability through interfaces, packaging, export formats, and priced lock in points.
- Describe whole cost modelling: tokens, idle capacity, licences, engineering time, and volume sensitivity.
- State trial fairness rules: identical internal inputs, declared rubric, recorded operational observations.
:::

### Vendor comparison: a workload with a quiet baseline and a sharp peak

A team must serve an internal document assistant. Traffic is low overnight, rises sharply during monthly reporting, and includes confidential material that must stay in an approved boundary. One hosted service offers a quick pilot with metered pricing. A self-managed option offers more control but needs GPU capacity, on-call coverage, upgrades, and a tested recovery plan. Do not choose from list price alone. Agree scorecard weights before the trial, then use the same representative prompts, quality rubric, request mix, and measurement window for each candidate. Include a baseline and record who operated each system so human effort is visible.

The cost model should include request volume by hour, input and output token distributions, retries, idle capacity, storage, network transfer, support, and engineering time. For self-hosting, include the capacity needed for the peak even when it sits idle for much of the month. For hosted use, include the bill under realistic peak and retry patterns, not only the average day. A claim that one choice is cheaper may be explained by excluding operations labor or by comparing different quality levels. Resolve that by publishing assumptions and recomputing both options at low, expected, and peak volumes. Do not present uncertain future traffic as a precise forecast; show a range and identify the break-even point.

Portability is also an operational cost. Check whether the application uses a documented API shape, whether prompts and evaluation assets are owned and exportable, how model-specific features are called, and whether logs and user data can be retrieved or deleted. A container image alone does not make a system portable if the application depends on proprietary extensions or inaccessible state. Conversely, an open interface does not remove the cost of validating a replacement. Run a small migration rehearsal on a non-sensitive test set and record engineering hours, behaviour differences, and missing features.

Fit includes security boundary, regional availability, latency, throughput, observability, support response, and the team's ability to operate the service. A hosted option can fit a bursty workload if data controls and costs pass review. Self-managed capacity can fit steady demand if staffing and resilience are real. A hybrid can separate sensitive tasks, but adds routing and monitoring complexity. The final recommendation should state the evidence, unresolved assumptions, sensitivity to volume, and conditions that would change the decision. The senior owner approves the choice; the evaluation record makes that approval reviewable.

```oca-lab
{
  "id": "nca-genl-platform-fit-review",
  "type": "branch",
  "title": "Compare platform fit under real workload",
  "start": "fit-scorecard",
  "nodes": {
    "fit-scorecard": {
      "prompt": "The hosted option wins on average monthly price, but its peak estimate omits retries and support. What evidence should be added?",
      "choices": [
        {
          "label": "Recalculate low, expected, and peak cases with shared cost assumptions.",
          "outcome": "Recalculate low, expected, and peak cases with shared cost assumptions.",
          "verdict": "best",
          "explain": "Use the same workload and include retries, support, and engineering effort before scoring the candidates.",
          "next": "fit-portability-check"
        },
        {
          "label": "Use the published average as the decision because it is measured.",
          "outcome": "Use the published average as the decision because it is measured.",
          "verdict": "avoid",
          "explain": "Averages hide the known reporting peak, and omitted operating costs make the options incomparable."
        }
      ]
    },
    "fit-portability-check": {
      "prompt": "The revised scorecard favors hosted service. The team has not checked export of prompts, logs, or evaluation data. What closes the review?",
      "choices": [
        {
          "label": "Treat the documented API as proof that migration is easy.",
          "outcome": "Treat the documented API as proof that migration is easy.",
          "verdict": "avoid",
          "explain": "An API does not prove that state, evaluation assets, or behaviour can be moved. Verify the actual migration path."
        },
        {
          "label": "Run a bounded migration rehearsal and record export gaps and effort.",
          "outcome": "Run a bounded migration rehearsal and record export gaps and effort.",
          "verdict": "best",
          "explain": "A small rehearsal tests practical portability and makes switching cost visible before approval."
        }
      ]
    }
  }
}
```

## Summary

- Technology choices are weighted scorecards agreed before trials, not deck contests.
- Portability prices the cost of changing your mind: interfaces, formats, and lock in points.
- Cost models include idle capacity and engineering time, tested at multiple volumes.
- Hosted wins spiky low volume; self-hosting wins steady high volume; hybrids exist.
- Supervised trials produce auditable evidence for a senior decision.
