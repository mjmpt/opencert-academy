---
id: dbx-l-6.5
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-6.5]
lang: en
title: "Using Databricks features to control LLM costs"
summary: "Cost control begins with attribution by cause and identity. Context, history, and depth discipline reduce prompt tokens safely. Retry storms signal reliability defects that multiply spend. Rate limits contain bursts per identity without punishing legitimate users. Verification metrics prove each lever addressed its attributed cause."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
    title: "Databricks Foundation Model APIs (Databricks docs)"
    checked: 2026-12-10
    expect: ["Foundation Model APIs"]
  - url: https://docs.databricks.com/aws/en/ai-gateway/configure-ai-gateway-endpoints
    title: "Governance for model serving endpoints (Databricks docs)"
    checked: 2026-12-10
    expect: ["Enable inference tables", "Rate limits"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Token spend for a chat assistant triples in a month. Traffic grew modestly, but support finds long retrieved contexts, retry storms after format failures, and one notebook job hammering an expensive endpoint. Finance demands control. The engineer must use Databricks cost visibility and governing features to attribute spend correctly and apply the matching lever per cause.
:::

## What you need to know

### Attribute spend before applying levers

Cost control starts with attribution: which endpoints, workloads, users or jobs, and request shapes consumed the tokens? Usage visibility through endpoint and gateway tables, per domain six gateway lessons, separates interactive traffic from batch jobs and retries from first attempts. The scenario contains three distinct causes with three distinct levers. Long contexts point at retrieval depth and prompt discipline. Retry storms point at format reliability. The notebook job points at endpoint permission and job governance. Applying a blanket budget cut to all three would damage legitimate traffic while missing the faulty job. Exam stems plant multiple causes and expect attribution first, lever second.

### Token volume levers live in application design

Prompt token spend responds to retrieval depth, chunk size, parent context returns, conversation history management, and output length instructions. Each lever trades quality or completeness against cost, so labelled evaluation decides which trimming is safe. Summarising history, capping depth at measured need, and returning parents only when children match are application design controls with measurable quality effects. Model choice from domain three is the other application lever, priced per completed request rather than per token in isolation. A stem describing bloated contexts with unchanged traffic expects depth and prompt levers, evidenced by evaluation, not a finance memo copied to users.

### Rate limits and quotas bound abuse and accidents

Endpoint and gateway rate limiting bound queries or tokens per minute at user, group, or endpoint level, containing both malicious floods and runaway jobs. The notebook hammering episode ends with permission review plus limits scoped to the offending identity, not with service wide restrictions that punish staff. Quota visibility shows current ceilings and peak usage so limits are set from evidence rather than guesses. Exam design questions expect limits stated per identity class with the protected budget named. Rate limiting is a containment feature with operational trade offs, such as legitimate burst handling, and the design says how bursts are absorbed or rejected.

### Retries and failures are cost multipliers

Format failures that trigger application retries multiply token spend while signalling a quality defect from domain one. Fixing schema reliability often saves more than any depth trimming. Error paths that call expensive models on malformed input waste spend at the boundary, so validation in pre processing is also a cost control. Monitoring cost beside error and retry rates per endpoint reveals the multiplier. The exam plants retry storms as cost causes precisely to test whether candidates fix reliability instead of only rationing tokens. Attribute, fix the reliability defect, then tune volume levers with evaluation evidence, and bound the remainder with identity scoped limits.

## How it works in practice

The example groups spend by cause class a team would compute from usage records. Each class maps to its lever, replacing the blanket cut finance initially requested.

```python
SPEND_CAUSES = {
    'long retrieved contexts': 'trim depth and parent returns with evaluation',
    'format retry storms': 'fix schema reliability in pre and post processing',
    'uncontrolled notebook job': 'scope endpoint permission and rate limits',
}
```

Read the table against the incident. Traffic growth was modest, so volume alone cannot explain a tripling, and attribution campaigns reveal the three multipliers hiding inside ordinary looking totals. Each cause receives its own lever and its own verification metric: prompt tokens per request after trimming, retry rate after schema fixes, and queries per minute from the scoped identity after limits. Finance receives a driver based forecast instead of a percentage cut. Exam scenarios compress this into clauses about contexts, retries, and rogue jobs. Name attribution first, then the matched Databricks lever per cause, and cost control becomes engineering rather than austerity theatre.

Cost attribution needs identity hygiene to stay meaningful. Shared notebook jobs and generic service accounts blur spend ownership into an untraceable pool where every lever meets resistance. Require named workload identities for batch jobs and per team endpoint usage tags where the platform supports them, then review unattributed spend as a governance defect monthly. Attribution quality metrics, such as the share of tokens bound to a named owner, show whether control programmes are improving or decaying. Exam scenarios plant rogue jobs beside legitimate growth precisely because identity separation decides whether finance gets answers or arguments. Bind spend to owners first, and every Databricks cost lever becomes usable.

### Comparison

| Spend cause | Attribution signal | Matching lever |
| --- | --- | --- |
| Long contexts | Prompt tokens per request rising | Depth, parent, and history discipline with evaluation |
| Retry storms | Retry and format failure rates climbing | Schema reliability fixes in processing stages |
| Rogue job or burst | Queries concentrated in one identity | Permission scoping and rate limits per identity |
| Expensive model choice | Cost per completed request above peers | Model selection revisited with panel metrics |

Attribution precedes levers. Each spend cause has a different Databricks control and verification metric.

A daily bill rises while request volume stays flat. Compare input and output token counts per completed task, retry frequency and model selection by application version. A prompt change that adds examples to every request can increase input cost without changing traffic. Test a shorter version on the same evaluation cases and compare the savings with any change in quality.

:::predict Token spend tripled while traffic grew modestly; traces show long contexts, retries after format failures, and a notebook repeatedly calling an expensive endpoint. What should finance and engineering do first?
Attribute spend by request, identity, and cause before applying reductions. Then trim context with evaluation, fix format reliability to reduce retries, and scope the notebook workload with appropriate limits. Verify token use, retry rate, and query volume for each lever.
:::

```oca-lab
{
  "id": "dbx-genai-6-5-cost-attribution",
  "type": "branch",
  "title": "Attribute spend before applying cost levers",
  "start": "causes",
  "nodes": {
    "causes": {
      "prompt": "Spend tripled with modest traffic growth. The team observes long retrieved contexts, retries after format failures, and a notebook repeatedly calling an expensive endpoint. What should finance and engineering do first?",
      "choices": [
        {"label": "Attribute tokens and requests by workload identity and cause before choosing a lever for each multiplier.", "verdict": "best", "outcome": "Cost changes target measured causes instead of the whole system", "explain": "Traffic alone does not explain the increase. Attribution distinguishes context, retry, and uncontrolled workload contributions.", "next": "verify"},
        {"label": "Apply a flat endpoint-wide percentage cut to every team immediately.", "verdict": "avoid", "outcome": "The cut may damage useful workloads without addressing root causes", "explain": "A blanket limit does not identify which requests or failures drove spend and may reduce service without removing multipliers."}
      ]
    },
    "verify": {
      "prompt": "Attribution confirms all three causes. Which verification matches the targeted fixes?",
      "choices": [
        {"label": "Track tokens per request after context trimming, retry rate after schema repair, and query volume for the scoped notebook identity.", "verdict": "best", "outcome": "Each lever has a measurable result", "explain": "The verification metric should match the cause: context size, format retries, or request volume. This shows whether the intervention worked."},
        {"label": "Compare only total monthly spend after making all changes at once.", "verdict": "avoid", "outcome": "The team cannot attribute the result to a specific fix", "explain": "An aggregate total hides which intervention helped and may conceal a remaining retry or context multiplier."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- Applying a blanket usage cut before attributing spend by cause and identity.
- Trimming contexts blindly and breaking grounded quality the evaluation would catch.
- Rationing tokens while retry storms from format failures keep multiplying spend.
- Scoping rate limits to everyone instead of the identity causing the burst.
- Pricing models per token instead of cost per completed application request.
:::

:::exam-lens Exam focus
- Attribute token spend by endpoint, workload, identity, and request shape first.
- Apply prompt volume levers with evaluation evidence for safe trimming.
- Fix format reliability defects that multiply spend through retries.
- Bound abuse and accidents with identity scoped rate limits and permissions.
:::

## Summary

- Cost control begins with attribution by cause and identity.
- Context, history, and depth discipline reduce prompt tokens safely.
- Retry storms signal reliability defects that multiply spend.
- Rate limits contain bursts per identity without punishing legitimate users.
- Verification metrics prove each lever addressed its attributed cause.
