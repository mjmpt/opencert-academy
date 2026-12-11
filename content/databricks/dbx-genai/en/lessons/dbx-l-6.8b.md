---
id: dbx-l-6.8b
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-6.8]
lang: en
title: "AI Gateway tracking in depth: usage questions, payload questions, and limits"
summary: "['Usage, payload, and limit questions need different gateway evidence.', 'Attribution reviews slice by service, caller, cause, and time.', 'Payload reviews are bounded, governed, and defect labelled.', 'Limit reviews use peak windows, never weekly averages.', 'Every finding leaves with an owner and a named lever.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/ai-gateway/configure-ai-gateway-endpoints
    title: "Governance for model serving endpoints (Databricks docs)"
    checked: 2026-12-10
    expect: ["Enable inference tables", "Rate limits"]
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
    title: "Set up production monitoring (Databricks docs)"
    checked: 2026-12-10
    expect: ["production monitoring"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Gateway features are enabled, yet reviews still confuse evidence types. Finance brings payload screenshots to a cost meeting, operations brings token totals to a content incident, and a rate limit breach is debated using weekly averages. The engineer must run tracking reviews that match each question to its gateway evidence and produce per service findings with owners.

## What you need to know

### Separate the three review questions before opening data

Usage questions ask who consumed what. Payload questions ask what was said. Limit questions ask whether volume breached configured bounds and when. Each question reads different gateway records with different grain and retention. Opening the wrong evidence first wastes the review and produces confident nonsense, such as attributing a content incident from token totals. The review agenda therefore starts by classifying questions, then queries the matching usage tables, inference tables, or limit signals. Exam stems encode the question type in their nouns: tokens and callers mean usage, requests and responses mean payload, breaches and caps mean limits. Classify first and the evidence path is mechanical.

### Usage reviews attribute with dimensions and time alignment

Token spend reviews slice usage records by service, caller or workload identity, model, and time window, then align spikes with releases, jobs, and traffic events. Growth decomposition separates more requests from larger requests and from retry multiplication, using the cause classes from the cost lesson. Findings name the service and identity owning each driver with the lever applied. Reader access to usage system tables follows workspace governance for those tables. A review that ends with total workspace tokens has produced a headline without an owner. Attribute to a service and a cause, or the meeting has not finished its job.

### Payload reviews sample incidents with privacy discipline

Payload investigation starts from a bounded incident window or sampled request set in inference tables, reading prompts, retrieved context where recorded, responses, and associated signals together. Sensitive content handling follows masking and retention rules, and access stays with incident responders and compliance roles. Sample selection matters: complaint shaped requests and breach windows reveal classes that random samples miss. Findings are labelled by defect class and routed to owners, echoing qualitative review discipline. Exam stems describing reviewers reading raw payloads without bounds or permissions are faulting the review method. Bound the sample, govern access, label defects, and route owners.

### Limit reviews test caps against identity class behaviour

Rate limit findings compare observed queries or tokens per minute against configured caps per service and identity class, using peak windows rather than weekly averages that hide bursts. Breach handling states whether the service throttled, queued, or errored, and which legitimate bursts the cap must absorb after tuning. Workspace quotas for managed models form a separate ceiling read from current documentation, not a substitute for configured limits. The review output is a per class limit decision with breach ownership. Stems mentioning average usage inside a burst incident are testing peak window reasoning. Gateway tracking maturity shows in reviews that keep the three evidences separate and minute level where limits demand it.

## How it works in practice

The example encodes review routing by question type. A real review binds each row to the governed usage, inference, and limit signals the workspace gateway provides.

```python
REVIEWS = [
    {'question': 'who spent the tokens', 'evidence': 'usage tables by service and caller'},
    {'question': 'what was said in the incident', 'evidence': 'bounded inference payload sample'},
    {'question': 'did a cap breach and when', 'evidence': 'per minute limit signals by identity class'},
]
```

Run leadership questions through the router. The cost meeting receives usage slices by service and caller aligned to change events, not payload screenshots. The content incident receives a bounded, access governed payload sample with labelled defects. The burst debate receives per minute evidence against per class caps, where averages are exposed as the wrong grain. Each finding leaves the room with an owner and a lever, which is what tracking exists to produce. In the exam, evidence type mismatches are the trap in nearly every gateway stem. Classify the question by its nouns, open the matching gateway records at the matching grain, and keep privacy discipline on payloads. That routing habit is the depth this split lesson adds. Cost signals belong beside quality signals, not in a separate finance report that arrives a month later. Token volume per endpoint, per user group, and per request type shows whether a quality fix, such as more retrieved context, quietly multiplied the bill. Reviewing cost and quality together turns an abstract warning about expensive prompts into a concrete trade-off you can decide on with numbers from the same period. Cost reviews belong in the same meeting as quality reviews. A quality fix that doubles prompt tokens, a latency fix that doubles model spend, and a traffic spike that looks like an outage all become clearest when quality, latency, error, and cost trends share one timeline aligned to change events. Teams that review cost quarterly in a finance forum discover multipliers months after engineers could have removed them. Teams that review weekly with builders present fix retry storms and context bloat while the evidence is warm. Put the four trend families on one page, mark every release and corpus event, and let the cheapest safe lever per break be decided by the people who own the components. Review minutes should record evidence identifiers beside findings, such as usage table query windows, inference sample identifiers, and limit breach timestamps. Those references let absent stakeholders verify conclusions and let the next review start from evidence rather than from paraphrased claims. Retention of the identifiers themselves follows the governance of the underlying records, with access matching the review audience. Deadlines for lever actions tie each finding to an owner and a date, which this lesson emphasised. Exam answers that describe thorough analysis with no recorded evidence trail miss the accountability layer. Gateway tracking is only as useful as the findings it can prove afterwards.

### Comparison

| Review question | Correct evidence | Wrong evidence trap |
| --- | --- | --- |
| Token attribution | Usage tables sliced by service, caller, and window | Payload anecdotes offered as totals |
| Incident content | Bounded inference payload sample with labels | Token totals offered as content proof |
| Cap breach timing | Per minute limit signals per identity class | Weekly averages hiding the burst |
| Cost cause decomposition | Usage aligned to releases and retries | Total spend quoted with no cause owner |

Question type selects evidence type and grain. Mixing them produces confident wrong reviews.

## Common pitfalls

- Bringing payloads to attribution meetings and token totals to content incidents.
- Judging rate caps on weekly averages that erase minute level bursts.
- Sampling payloads without bounds, labels, or reader permissions discipline.
- Ending reviews with workspace totals that name no service owner or lever.
- Confusing managed model quotas with configured per identity rate limits.

## Exam focus

- Classify tracking questions as usage, payload, or limit questions first.
- Attribute spend by service, caller, cause, and change aligned windows.
- Investigate payload incidents from bounded governed samples with defect labels.
- Judge caps on per minute peaks per identity class with breach owners.

## Summary

- Usage, payload, and limit questions need different gateway evidence.
- Attribution reviews slice by service, caller, cause, and time.
- Payload reviews are bounded, governed, and defect labelled.
- Limit reviews use peak windows, never weekly averages.
- Every finding leaves with an owner and a named lever.
